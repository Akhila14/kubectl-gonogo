// Package cli wires the kubectl-gonogo command line together.
package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/term"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/cli-runtime/pkg/genericclioptions"

	"github.com/akhila14/kubectl-gonogo/pkg/kube"
	"github.com/akhila14/kubectl-gonogo/pkg/output"
	"github.com/akhila14/kubectl-gonogo/pkg/runner"
)

// Exit codes, chosen so `gate` works as a CI release gate. `audit` is a
// report, not a gate: it exits 0 whenever the audit itself succeeded.
const (
	ExitGo    = 0
	ExitNoGo  = 1
	ExitError = 2
)

// exitError carries a specific process exit code out of cobra.
type exitError struct{ code int }

func (e *exitError) Error() string { return fmt.Sprintf("exit code %d", e.code) }

// Execute runs the CLI and returns the process exit code.
func Execute(version string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	root := NewRootCmd(version)
	if err := root.ExecuteContext(ctx); err != nil {
		var exitErr *exitError
		if errors.As(err, &exitErr) {
			return exitErr.code
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return ExitError
	}
	return ExitGo
}

type options struct {
	configFlags *genericclioptions.ConfigFlags
	output      string
	ci          bool
	minSeverity string
	skip        []string
	only        []string
	configPath  string
}

// NewRootCmd builds the kubectl-gonogo root command.
func NewRootCmd(version string) *cobra.Command {
	o := &options{configFlags: genericclioptions.NewConfigFlags(true)}

	cmd := &cobra.Command{
		Use:   "kubectl-gonogo",
		Short: "Production readiness for live Deployments: a release gate and a drift audit",
		Long: `kubectl-gonogo runs production-readiness checks against live Deployments —
the state actually running in the cluster, not YAML files — and it does two
jobs with the same checks:

  gate    The pre-flight checklist. Ask "is this cleared for the next
          release?" and get a GO / NO-GO verdict with CI exit codes
          (0 = GO, 1 = NO-GO, 2 = error). Point it at staging before
          promoting, or at prod before the next rollout.

  audit   The drift detector. Ask "is what's already running still in good
          shape?" and get a HEALTHY / AT RISK report — the PDB somebody
          deleted, the replicas somebody scaled down mid-incident. Always
          exits 0 unless the audit itself fails, so it's safe in cron.

With a deployment argument either mode grades that deployment; without one
it grades every deployment in the namespace.`,
		Example: `  # Gate a release: GO or NO-GO, with the exit code to match
  kubectl gonogo gate -n staging deploy/payments-api

  # Gate in CI: no colors or emoji
  kubectl gonogo gate --ci -n staging deploy/payments-api

  # Audit everything already running in prod
  kubectl gonogo audit -n prod

  # Machine-readable output
  kubectl gonogo audit -n prod -o json

  # List every check with its ID, severity, and description
  kubectl gonogo checks`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	persistent := cmd.PersistentFlags()
	o.configFlags.AddFlags(persistent)
	persistent.StringVarP(&o.output, "output", "o", "text", "Output format: text, json, or yaml")
	persistent.BoolVar(&o.ci, "ci", false, "CI mode: no colors or emoji")
	persistent.StringVar(&o.minSeverity, "min-severity", "fail", "Lowest severity that blocks the verdict: fail or warn")
	persistent.StringSliceVar(&o.skip, "skip", nil, "Check IDs to skip (comma-separated)")
	persistent.StringSliceVar(&o.only, "only", nil, "Run only these check IDs (comma-separated)")
	persistent.StringVar(&o.configPath, "config", "", "Path to a gonogo.yaml config file")

	cmd.AddCommand(newGateCmd(o), newAuditCmd(o), newChecksCmd())
	return cmd
}

func newGateCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "gate [deployment/NAME]",
		Short: "Release gate: GO / NO-GO verdict with CI exit codes",
		Long: `Grade a live Deployment (or every deployment in the namespace) as a release
gate: any FAIL-severity finding means NO-GO.

Exit codes: 0 = GO, 1 = NO-GO, 2 = error — designed to sit in a release
pipeline between "tests passed" and "promote".`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(cmd, args, runner.ModeGate)
		},
	}
}

func newAuditCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "audit [deployment/NAME]",
		Short: "Live audit: HEALTHY / AT RISK report for what's already running",
		Long: `Audit what is already running: the same checks as the gate, phrased as an
operational report. Catches drift — the PDB that was deleted, the deployment
scaled to 1 replica during an incident and never scaled back, the :latest
image that slipped in.

Always exits 0 when the audit ran (2 on errors), so it is safe to run from
cron or a scheduled CI job; enforcement is the gate's job.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(cmd, args, runner.ModeAudit)
		},
	}
}

func (o *options) run(cmd *cobra.Command, args []string, mode runner.Mode) error {
	ctx := cmd.Context()

	blockOnWarn, err := parseMinSeverity(o.minSeverity)
	if err != nil {
		return err
	}
	switch o.output {
	case "text", "json", "yaml":
	default:
		return fmt.Errorf("invalid --output %q: must be text, json, or yaml", o.output)
	}

	cfg, err := runner.LoadConfig(o.configPath)
	if err != nil {
		return err
	}
	opts := runner.Options{
		Mode:        mode,
		Skip:        o.skip,
		Only:        o.only,
		Disabled:    cfg.DisabledChecks(),
		BlockOnWarn: blockOnWarn,
	}
	selected, err := runner.SelectChecks(opts)
	if err != nil {
		return err
	}

	client, err := kube.NewClient(o.configFlags)
	if err != nil {
		return err
	}
	gatherer := kube.NewGatherer(client.Clientset)

	var deployments []appsv1.Deployment
	if len(args) == 1 {
		name, err := parseDeploymentArg(args[0])
		if err != nil {
			return err
		}
		deploy, err := gatherer.Deployment(ctx, client.Namespace, name)
		if err != nil {
			return err
		}
		deployments = []appsv1.Deployment{*deploy}
	} else {
		deployments, err = gatherer.Deployments(ctx, client.Namespace)
		if err != nil {
			return err
		}
		if len(deployments) == 0 {
			return fmt.Errorf("no deployments found in namespace %q", client.Namespace)
		}
	}

	thresholds := cfg.ResolveThresholds()
	reports := make([]runner.Report, 0, len(deployments))
	for i := range deployments {
		target, err := gatherer.BuildTarget(ctx, &deployments[i], thresholds)
		if err != nil {
			return err
		}
		reports = append(reports, runner.Run(ctx, target, selected, opts))
	}

	out := cmd.OutOrStdout()
	switch o.output {
	case "json":
		if err := output.RenderJSON(out, reports); err != nil {
			return err
		}
	case "yaml":
		if err := output.RenderYAML(out, reports); err != nil {
			return err
		}
	default:
		output.RenderReports(out, reports, output.TableOptions{
			Color: !o.ci && useColor(),
			ASCII: o.ci,
		})
	}

	if mode == runner.ModeGate && runner.Blocked(runner.OverallVerdict(reports)) {
		return &exitError{code: ExitNoGo}
	}
	return nil
}

func parseMinSeverity(value string) (blockOnWarn bool, err error) {
	switch value {
	case "fail":
		return false, nil
	case "warn":
		return true, nil
	default:
		return false, fmt.Errorf("invalid --min-severity %q: must be fail or warn", value)
	}
}

// parseDeploymentArg accepts NAME, deploy/NAME, deployment/NAME, and the other
// spellings kubectl accepts for deployments.
func parseDeploymentArg(arg string) (string, error) {
	parts := strings.SplitN(arg, "/", 2)
	if len(parts) == 1 {
		return arg, nil
	}
	switch strings.ToLower(parts[0]) {
	case "deploy", "deployment", "deployments", "deployment.apps", "deployments.apps":
		if parts[1] == "" {
			return "", fmt.Errorf("missing deployment name in %q", arg)
		}
		return parts[1], nil
	}
	return "", fmt.Errorf("unsupported resource type %q: kubectl-gonogo grades deployments only", parts[0])
}

func useColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return term.IsTerminal(int(os.Stdout.Fd()))
}
