package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
	"github.com/akhila14/kubectl-gonogo/pkg/runner"
)

func sampleReports() []runner.Report {
	return []runner.Report{
		{
			Namespace:  "prod",
			Deployment: "payments-api",
			Mode:       runner.ModeGate,
			Verdict:    runner.VerdictNoGo,
			BlockingIssues: 1,
			Passed:     1,
			Warnings:   1,
			Failures:   1,
			Results: []checks.Result{
				{CheckID: "probes-liveness", Severity: checks.SeverityFail, Status: checks.StatusPass,
					Message: "all containers define a liveness probe", Why: "Why: it matters."},
				{CheckID: "probes-readiness", Severity: checks.SeverityFail, Status: checks.StatusFail,
					Message: `"api" container has no readiness probe`, Why: "Why: it matters."},
				{CheckID: "hpa-missing", Severity: checks.SeverityWarn, Status: checks.StatusWarn,
					Message: "no HorizontalPodAutoscaler targets this deployment", Why: "Why: it matters."},
			},
		},
		{
			Namespace:  "prod",
			Deployment: "checkout",
			Mode:       runner.ModeGate,
			Verdict:    runner.VerdictGo,
			Passed:     3,
		},
	}
}

func auditReports() []runner.Report {
	reports := sampleReports()
	for i := range reports {
		reports[i].Mode = runner.ModeAudit
		if runner.Blocked(reports[i].Verdict) {
			reports[i].Verdict = runner.VerdictAtRisk
		} else {
			reports[i].Verdict = runner.VerdictHealthy
		}
	}
	return reports
}

func TestRenderReportsASCII(t *testing.T) {
	var buf bytes.Buffer
	RenderReports(&buf, sampleReports(), TableOptions{ASCII: true})
	out := buf.String()

	for _, want := range []string{
		"payments-api", "[FAIL]", "[WARN]", "[PASS]",
		"Why: it matters.",
		"SUMMARY",
		"VERDICT: NO-GO",
		"(1 blocking issue in 1 of 2 deployments)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("ASCII output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "✅") || strings.Contains(out, "\033[") {
		t.Error("ASCII output must contain no emoji and no ANSI escapes")
	}
}

func TestRenderReportsAuditBanner(t *testing.T) {
	var buf bytes.Buffer
	RenderReports(&buf, auditReports(), TableOptions{ASCII: true})
	out := buf.String()
	if !strings.Contains(out, "AUDIT: AT RISK") {
		t.Errorf("audit output missing AT RISK banner:\n%s", out)
	}
	if !strings.Contains(out, "(1 critical issue, 1 warning across 1 of 2 deployments)") {
		t.Errorf("audit banner missing issue detail:\n%s", out)
	}
	if strings.Contains(out, "NO-GO") {
		t.Error("audit output must not use gate language")
	}

	buf.Reset()
	RenderReports(&buf, auditReports()[1:], TableOptions{ASCII: true})
	if out := buf.String(); !strings.Contains(out, "AUDIT: HEALTHY") {
		t.Errorf("audit output missing HEALTHY banner:\n%s", out)
	}
}

func TestRenderReportsGoBanner(t *testing.T) {
	var buf bytes.Buffer
	reports := sampleReports()[1:]
	RenderReports(&buf, reports, TableOptions{})
	out := buf.String()
	if !strings.Contains(out, "VERDICT: GO ✅") {
		t.Errorf("output missing GO banner:\n%s", out)
	}
	if strings.Contains(out, "SUMMARY") {
		t.Error("single-deployment output must not include the summary table")
	}
}

func TestRenderJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderJSON(&buf, sampleReports()); err != nil {
		t.Fatal(err)
	}
	var doc Document
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if doc.Verdict != runner.VerdictNoGo || len(doc.Reports) != 2 {
		t.Errorf("decoded doc = verdict %s with %d reports, want NO-GO with 2", doc.Verdict, len(doc.Reports))
	}
}

func TestRenderYAML(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderYAML(&buf, sampleReports()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "verdict: NO-GO") {
		t.Errorf("YAML output missing verdict:\n%s", out)
	}
}

func TestRenderChecksList(t *testing.T) {
	var buf bytes.Buffer
	RenderChecksList(&buf, checks.All())
	out := buf.String()
	for _, c := range checks.All() {
		if !strings.Contains(out, c.ID()) {
			t.Errorf("checks list missing %q", c.ID())
		}
	}
	if !strings.Contains(out, "ID") || !strings.Contains(out, "SEVERITY") {
		t.Error("checks list missing header")
	}
}
