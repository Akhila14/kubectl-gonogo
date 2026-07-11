// Package output renders reports as a human terminal scorecard or as
// machine-readable JSON/YAML.
package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
	"github.com/akhila14/kubectl-gonogo/pkg/runner"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiDim    = "\033[2m"
	ansiRed    = "\033[31m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
)

// TableOptions control terminal rendering.
type TableOptions struct {
	// Color enables ANSI colors.
	Color bool
	// ASCII replaces emoji with plain [PASS]/[WARN]/[FAIL] markers (CI mode).
	ASCII bool
}

func (o TableOptions) paint(s, color string) string {
	if !o.Color {
		return s
	}
	return color + s + ansiReset
}

// statusCell renders a fixed-width (7 display columns) status marker.
func (o TableOptions) statusCell(status checks.Status) string {
	if o.ASCII {
		switch status {
		case checks.StatusPass:
			return "[PASS] "
		case checks.StatusWarn:
			return o.paint("[WARN] ", ansiYellow)
		default:
			return o.paint("[FAIL] ", ansiRed)
		}
	}
	switch status {
	case checks.StatusPass:
		return "✅ " + o.paint("PASS", ansiGreen)
	case checks.StatusWarn:
		return "⚠️  " + o.paint("WARN", ansiYellow)
	default:
		return "❌ " + o.paint("FAIL", ansiRed)
	}
}

// RenderReports prints one scorecard per report, a summary table when grading
// multiple deployments, and the final verdict banner.
func RenderReports(w io.Writer, reports []runner.Report, o TableOptions) {
	for _, report := range reports {
		renderReport(w, report, o)
	}
	if len(reports) > 1 {
		renderSummary(w, reports, o)
	}
	renderBanner(w, reports, o)
}

func renderReport(w io.Writer, r runner.Report, o TableOptions) {
	fmt.Fprintf(w, "%s  (namespace: %s)\n\n", o.paint(r.Deployment, ansiBold), r.Namespace)

	idWidth := 0
	for _, res := range r.Results {
		if len(res.CheckID) > idWidth {
			idWidth = len(res.CheckID)
		}
	}
	whyIndent := strings.Repeat(" ", 2+7+2) // margin + status cell + gap
	for _, res := range r.Results {
		fmt.Fprintf(w, "  %s  %-*s  %s\n", o.statusCell(res.Status), idWidth, res.CheckID, res.Message)
		if res.Status != checks.StatusPass {
			fmt.Fprintf(w, "%s%s\n", whyIndent, o.paint(res.Why, ansiDim))
		}
	}
	total := r.Passed + r.Warnings + r.Failures
	fmt.Fprintf(w, "\n  %d checks: %d passed, %d warnings, %d failed\n\n",
		total, r.Passed, r.Warnings, r.Failures)
}

func renderSummary(w io.Writer, reports []runner.Report, o TableOptions) {
	fmt.Fprintln(w, o.paint("SUMMARY", ansiBold))
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "  DEPLOYMENT\tPASS\tWARN\tFAIL\tVERDICT")
	for _, r := range reports {
		fmt.Fprintf(tw, "  %s\t%d\t%d\t%d\t%s\n",
			r.Deployment, r.Passed, r.Warnings, r.Failures, string(r.Verdict))
	}
	tw.Flush()
	fmt.Fprintln(w)
}

func renderBanner(w io.Writer, reports []runner.Report, o TableOptions) {
	blocking := 0
	blocked := 0
	warnings := 0
	for _, r := range reports {
		blocking += r.BlockingIssues
		warnings += r.Warnings
		if runner.Blocked(r.Verdict) {
			blocked++
		}
	}

	var text string
	switch runner.OverallVerdict(reports) {
	case runner.VerdictGo:
		text = markBanner("VERDICT: GO", "✅", o)
		text = o.paint(text, ansiBold+ansiGreen)
	case runner.VerdictNoGo:
		text = markBanner("VERDICT: NO-GO", "❌", o)
		detail := fmt.Sprintf("(%d blocking %s", blocking, plural(blocking, "issue", "issues"))
		if len(reports) > 1 {
			detail += fmt.Sprintf(" in %d of %d deployments", blocked, len(reports))
		}
		detail += ")"
		text = o.paint(text, ansiBold+ansiRed) + "  " + detail
	case runner.VerdictHealthy:
		text = markBanner("AUDIT: HEALTHY", "✅", o)
		text = o.paint(text, ansiBold+ansiGreen)
		if warnings > 0 {
			text += fmt.Sprintf("  (no critical issues, %d %s)",
				warnings, plural(warnings, "warning", "warnings"))
		}
	case runner.VerdictAtRisk:
		text = markBanner("AUDIT: AT RISK", "❌", o)
		detail := fmt.Sprintf("(%d critical %s, %d %s",
			blocking, plural(blocking, "issue", "issues"),
			warnings, plural(warnings, "warning", "warnings"))
		if len(reports) > 1 {
			detail += fmt.Sprintf(" across %d of %d deployments", blocked, len(reports))
		}
		detail += ")"
		text = o.paint(text, ansiBold+ansiRed) + "  " + detail
	}

	rule := strings.Repeat("─", 60)
	if o.ASCII {
		rule = strings.Repeat("-", 60)
	}
	fmt.Fprintln(w, rule)
	fmt.Fprintf(w, "  %s\n", text)
	fmt.Fprintln(w, rule)
}

func markBanner(text, emoji string, o TableOptions) string {
	if o.ASCII {
		return text
	}
	return text + " " + emoji
}

// RenderChecksList prints the `kubectl gonogo checks` table.
func RenderChecksList(w io.Writer, all []checks.Check) {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "ID\tSEVERITY\tDESCRIPTION")
	for _, c := range all {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", c.ID(), c.Severity(), c.Description())
	}
	tw.Flush()
}

func plural(n int, singular, pluralForm string) string {
	if n == 1 {
		return singular
	}
	return pluralForm
}
