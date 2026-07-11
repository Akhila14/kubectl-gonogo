package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gonogo.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfig(t *testing.T) {
	t.Run("empty path returns nil config with defaults", func(t *testing.T) {
		cfg, err := LoadConfig("")
		if err != nil || cfg != nil {
			t.Fatalf("LoadConfig(\"\") = (%v, %v), want (nil, nil)", cfg, err)
		}
		if len(cfg.DisabledChecks()) != 0 {
			t.Error("nil config must disable nothing")
		}
		if got := cfg.ResolveThresholds().MinReplicas; got != 2 {
			t.Errorf("default minReplicas = %d, want 2", got)
		}
	})

	t.Run("disables checks and tunes thresholds", func(t *testing.T) {
		path := writeConfig(t, `
checks:
  hpa-missing:
    enabled: false
  probes-liveness:
    enabled: true
thresholds:
  minReplicas: 3
`)
		cfg, err := LoadConfig(path)
		if err != nil {
			t.Fatal(err)
		}
		disabled := cfg.DisabledChecks()
		if !disabled["hpa-missing"] || disabled["probes-liveness"] {
			t.Errorf("disabled = %v, want only hpa-missing", disabled)
		}
		if got := cfg.ResolveThresholds().MinReplicas; got != 3 {
			t.Errorf("minReplicas = %d, want 3", got)
		}
	})

	t.Run("unknown check ID is rejected", func(t *testing.T) {
		path := writeConfig(t, "checks:\n  bogus-check:\n    enabled: false\n")
		if _, err := LoadConfig(path); err == nil {
			t.Error("expected error for unknown check ID")
		}
	})

	t.Run("unknown top-level key is rejected", func(t *testing.T) {
		path := writeConfig(t, "cheks:\n  hpa-missing:\n    enabled: false\n")
		if _, err := LoadConfig(path); err == nil {
			t.Error("expected error for misspelled key")
		}
	})

	t.Run("minReplicas below 1 is rejected", func(t *testing.T) {
		path := writeConfig(t, "thresholds:\n  minReplicas: 0\n")
		if _, err := LoadConfig(path); err == nil {
			t.Error("expected error for minReplicas 0")
		}
	})

	t.Run("missing file errors", func(t *testing.T) {
		if _, err := LoadConfig("/does/not/exist.yaml"); err == nil {
			t.Error("expected error for missing file")
		}
	})
}
