// Package runner selects checks, executes them against a target, and turns
// the results into a verdict.
package runner

import (
	"context"
	"fmt"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
)

// Mode is what the run is for. The checks are identical in both modes; what
// changes is the question being answered and how the outcome is phrased.
type Mode string

const (
	// ModeGate asks "is this cleared for the next release?" and answers
	// GO / NO-GO, with exit codes for CI.
	ModeGate Mode = "gate"
	// ModeAudit asks "is what's already running still in good shape?" and
	// answers HEALTHY / AT RISK, as a report rather than a gate.
	ModeAudit Mode = "audit"
)

// Verdict is the graded outcome for one deployment: GO/NO-GO in gate mode,
// HEALTHY/AT-RISK in audit mode.
type Verdict string

const (
	VerdictGo      Verdict = "GO"
	VerdictNoGo    Verdict = "NO-GO"
	VerdictHealthy Verdict = "HEALTHY"
	VerdictAtRisk  Verdict = "AT-RISK"
)

// Blocked reports whether a verdict is the failing one of its mode.
func Blocked(v Verdict) bool {
	return v == VerdictNoGo || v == VerdictAtRisk
}

// Options control which checks run and what blocks the verdict.
type Options struct {
	// Mode selects gate (default) or audit phrasing for verdicts.
	Mode Mode
	// Skip removes checks by ID. Mutually exclusive with Only.
	Skip []string
	// Only runs just these checks by ID. Mutually exclusive with Skip.
	Only []string
	// Disabled holds check IDs disabled via the config file.
	Disabled map[string]bool
	// BlockOnWarn makes WARN results block the verdict too (--min-severity=warn).
	BlockOnWarn bool
}

// Report is the graded scorecard for one deployment.
type Report struct {
	Namespace      string          `json:"namespace"`
	Deployment     string          `json:"deployment"`
	Mode           Mode            `json:"mode"`
	Verdict        Verdict         `json:"verdict"`
	BlockingIssues int             `json:"blockingIssues"`
	Passed         int             `json:"passed"`
	Warnings       int             `json:"warnings"`
	Failures       int             `json:"failures"`
	Results        []checks.Result `json:"results"`
}

// SelectChecks resolves Skip/Only/Disabled into the concrete list of checks to
// run, validating every referenced check ID.
func SelectChecks(opts Options) ([]checks.Check, error) {
	if len(opts.Skip) > 0 && len(opts.Only) > 0 {
		return nil, fmt.Errorf("--skip and --only are mutually exclusive")
	}
	for _, id := range append(append([]string{}, opts.Skip...), opts.Only...) {
		if _, err := checks.ByID(id); err != nil {
			return nil, err
		}
	}

	only := map[string]bool{}
	for _, id := range opts.Only {
		only[id] = true
	}
	skip := map[string]bool{}
	for _, id := range opts.Skip {
		skip[id] = true
	}

	var selected []checks.Check
	for _, c := range checks.All() {
		switch {
		case len(only) > 0:
			// An explicit --only overrides config-file disables.
			if only[c.ID()] {
				selected = append(selected, c)
			}
		case skip[c.ID()] || opts.Disabled[c.ID()]:
			// Skipped.
		default:
			selected = append(selected, c)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("no checks selected: every check is skipped or disabled")
	}
	return selected, nil
}

// Run executes the checks against one target and grades the outcome.
func Run(ctx context.Context, target *checks.Target, selected []checks.Check, opts Options) Report {
	mode := opts.Mode
	if mode == "" {
		mode = ModeGate
	}
	report := Report{
		Namespace:  target.Deployment.Namespace,
		Deployment: target.Deployment.Name,
		Mode:       mode,
		Results:    make([]checks.Result, 0, len(selected)),
	}
	for _, c := range selected {
		result := c.Run(ctx, target)
		report.Results = append(report.Results, result)
		switch result.Status {
		case checks.StatusPass:
			report.Passed++
		case checks.StatusWarn:
			report.Warnings++
			if opts.BlockOnWarn {
				report.BlockingIssues++
			}
		case checks.StatusFail:
			report.Failures++
			report.BlockingIssues++
		}
	}
	blocked := report.BlockingIssues > 0
	switch {
	case mode == ModeAudit && blocked:
		report.Verdict = VerdictAtRisk
	case mode == ModeAudit:
		report.Verdict = VerdictHealthy
	case blocked:
		report.Verdict = VerdictNoGo
	default:
		report.Verdict = VerdictGo
	}
	return report
}

// OverallVerdict aggregates reports into a single verdict in the reports'
// mode: failing when any single deployment fails.
func OverallVerdict(reports []Report) Verdict {
	audit := len(reports) > 0 && reports[0].Mode == ModeAudit
	anyBlocked := false
	for _, r := range reports {
		if Blocked(r.Verdict) {
			anyBlocked = true
		}
	}
	switch {
	case audit && anyBlocked:
		return VerdictAtRisk
	case audit:
		return VerdictHealthy
	case anyBlocked:
		return VerdictNoGo
	default:
		return VerdictGo
	}
}
