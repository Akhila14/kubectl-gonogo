package runner

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
)

func minimalTarget() *checks.Target {
	return &checks.Target{
		Deployment: &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "prod"},
		},
		Thresholds: checks.DefaultThresholds(),
	}
}

func TestSelectChecks(t *testing.T) {
	total := len(checks.All())

	tests := []struct {
		name    string
		opts    Options
		wantLen int
		wantErr bool
	}{
		{name: "defaults run everything", opts: Options{}, wantLen: total},
		{name: "skip removes one", opts: Options{Skip: []string{"hpa-missing"}}, wantLen: total - 1},
		{name: "only keeps two", opts: Options{Only: []string{"probes-liveness", "pdb-missing"}}, wantLen: 2},
		{name: "config disable removes one", opts: Options{Disabled: map[string]bool{"sa-default": true}}, wantLen: total - 1},
		{name: "only overrides config disable", opts: Options{Only: []string{"sa-default"}, Disabled: map[string]bool{"sa-default": true}}, wantLen: 1},
		{name: "skip and only conflict", opts: Options{Skip: []string{"hpa-missing"}, Only: []string{"pdb-missing"}}, wantErr: true},
		{name: "unknown skip ID errors", opts: Options{Skip: []string{"nope"}}, wantErr: true},
		{name: "unknown only ID errors", opts: Options{Only: []string{"nope"}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			selected, err := SelectChecks(tt.opts)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(selected) != tt.wantLen {
				t.Errorf("selected %d checks, want %d", len(selected), tt.wantLen)
			}
		})
	}
}

func TestRunVerdicts(t *testing.T) {
	ctx := context.Background()

	// The minimal target fails several FAIL checks (no probes, no PDB, ...).
	t.Run("failures produce NO-GO", func(t *testing.T) {
		selected, _ := SelectChecks(Options{})
		report := Run(ctx, minimalTarget(), selected, Options{})
		if report.Verdict != VerdictNoGo {
			t.Errorf("verdict = %s, want NO-GO", report.Verdict)
		}
		if report.Failures == 0 || report.BlockingIssues != report.Failures {
			t.Errorf("failures = %d, blocking = %d: blocking must equal failures by default",
				report.Failures, report.BlockingIssues)
		}
		if got := report.Passed + report.Warnings + report.Failures; got != len(report.Results) {
			t.Errorf("counters sum to %d, want %d", got, len(report.Results))
		}
	})

	t.Run("warn-only checks give GO by default", func(t *testing.T) {
		opts := Options{Only: []string{"hpa-missing", "priorityclass-missing"}}
		selected, _ := SelectChecks(opts)
		report := Run(ctx, minimalTarget(), selected, opts)
		if report.Verdict != VerdictGo {
			t.Errorf("verdict = %s, want GO (warnings don't block by default)", report.Verdict)
		}
		if report.Warnings != 2 {
			t.Errorf("warnings = %d, want 2", report.Warnings)
		}
	})

	t.Run("min-severity warn makes warnings block", func(t *testing.T) {
		opts := Options{Only: []string{"hpa-missing"}, BlockOnWarn: true}
		selected, _ := SelectChecks(opts)
		report := Run(ctx, minimalTarget(), selected, opts)
		if report.Verdict != VerdictNoGo {
			t.Errorf("verdict = %s, want NO-GO with --min-severity=warn", report.Verdict)
		}
	})

	t.Run("audit mode phrases failures as AT-RISK", func(t *testing.T) {
		opts := Options{Mode: ModeAudit}
		selected, _ := SelectChecks(opts)
		report := Run(ctx, minimalTarget(), selected, opts)
		if report.Verdict != VerdictAtRisk {
			t.Errorf("verdict = %s, want AT-RISK in audit mode", report.Verdict)
		}
		if report.Mode != ModeAudit {
			t.Errorf("mode = %s, want audit", report.Mode)
		}
	})

	t.Run("audit mode phrases warnings-only as HEALTHY", func(t *testing.T) {
		opts := Options{Mode: ModeAudit, Only: []string{"hpa-missing"}}
		selected, _ := SelectChecks(opts)
		report := Run(ctx, minimalTarget(), selected, opts)
		if report.Verdict != VerdictHealthy {
			t.Errorf("verdict = %s, want HEALTHY in audit mode", report.Verdict)
		}
	})

	t.Run("default mode is gate", func(t *testing.T) {
		selected, _ := SelectChecks(Options{})
		report := Run(ctx, minimalTarget(), selected, Options{})
		if report.Mode != ModeGate {
			t.Errorf("mode = %s, want gate by default", report.Mode)
		}
	})
}

func TestOverallVerdict(t *testing.T) {
	tests := []struct {
		name    string
		reports []Report
		want    Verdict
	}{
		{name: "gate with a NO-GO", reports: []Report{{Mode: ModeGate, Verdict: VerdictGo}, {Mode: ModeGate, Verdict: VerdictNoGo}}, want: VerdictNoGo},
		{name: "gate all GO", reports: []Report{{Mode: ModeGate, Verdict: VerdictGo}}, want: VerdictGo},
		{name: "audit with an AT-RISK", reports: []Report{{Mode: ModeAudit, Verdict: VerdictHealthy}, {Mode: ModeAudit, Verdict: VerdictAtRisk}}, want: VerdictAtRisk},
		{name: "audit all HEALTHY", reports: []Report{{Mode: ModeAudit, Verdict: VerdictHealthy}}, want: VerdictHealthy},
		{name: "no reports", reports: nil, want: VerdictGo},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OverallVerdict(tt.reports); got != tt.want {
				t.Errorf("OverallVerdict = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestBlocked(t *testing.T) {
	for verdict, want := range map[Verdict]bool{
		VerdictGo: false, VerdictHealthy: false, VerdictNoGo: true, VerdictAtRisk: true,
	} {
		if got := Blocked(verdict); got != want {
			t.Errorf("Blocked(%s) = %v, want %v", verdict, got, want)
		}
	}
}
