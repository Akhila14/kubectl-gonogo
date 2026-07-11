package output

import (
	"encoding/json"
	"fmt"
	"io"

	"sigs.k8s.io/yaml"

	"github.com/akhila14/kubectl-gonogo/pkg/runner"
)

// Document is the machine-readable envelope for -o json / -o yaml: an overall
// verdict plus one report per graded deployment.
type Document struct {
	Verdict runner.Verdict  `json:"verdict"`
	Reports []runner.Report `json:"reports"`
}

func newDocument(reports []runner.Report) Document {
	return Document{Verdict: runner.OverallVerdict(reports), Reports: reports}
}

// RenderJSON writes the reports as indented JSON.
func RenderJSON(w io.Writer, reports []runner.Report) error {
	raw, err := json.MarshalIndent(newDocument(reports), "", "  ")
	if err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}
	_, err = fmt.Fprintln(w, string(raw))
	return err
}

// RenderYAML writes the reports as YAML.
func RenderYAML(w io.Writer, reports []runner.Report) error {
	raw, err := yaml.Marshal(newDocument(reports))
	if err != nil {
		return fmt.Errorf("encoding YAML: %w", err)
	}
	_, err = w.Write(raw)
	return err
}
