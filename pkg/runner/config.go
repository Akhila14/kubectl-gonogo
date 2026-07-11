package runner

import (
	"fmt"
	"os"

	"sigs.k8s.io/yaml"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
)

// FileConfig is the schema of the optional --config gonogo.yaml file.
//
//	checks:
//	  hpa-missing:
//	    enabled: false
//	thresholds:
//	  minReplicas: 3
type FileConfig struct {
	Checks     map[string]CheckSettings `json:"checks,omitempty"`
	Thresholds *ThresholdSettings       `json:"thresholds,omitempty"`
}

// CheckSettings holds per-check configuration.
type CheckSettings struct {
	Enabled *bool `json:"enabled,omitempty"`
}

// ThresholdSettings holds tunable check thresholds.
type ThresholdSettings struct {
	MinReplicas *int32 `json:"minReplicas,omitempty"`
}

// LoadConfig reads and validates a config file. An empty path returns a nil
// config, on which all methods behave as defaults.
func LoadConfig(path string) (*FileConfig, error) {
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}
	var cfg FileConfig
	if err := yaml.UnmarshalStrict(raw, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file %s: %w", path, err)
	}
	for id := range cfg.Checks {
		if _, err := checks.ByID(id); err != nil {
			return nil, fmt.Errorf("config file %s: %w", path, err)
		}
	}
	if cfg.Thresholds != nil && cfg.Thresholds.MinReplicas != nil && *cfg.Thresholds.MinReplicas < 1 {
		return nil, fmt.Errorf("config file %s: thresholds.minReplicas must be >= 1", path)
	}
	return &cfg, nil
}

// DisabledChecks returns the IDs disabled via `enabled: false`.
func (c *FileConfig) DisabledChecks() map[string]bool {
	disabled := map[string]bool{}
	if c == nil {
		return disabled
	}
	for id, settings := range c.Checks {
		if settings.Enabled != nil && !*settings.Enabled {
			disabled[id] = true
		}
	}
	return disabled
}

// ResolveThresholds merges the config file over the built-in defaults.
func (c *FileConfig) ResolveThresholds() checks.Thresholds {
	thresholds := checks.DefaultThresholds()
	if c != nil && c.Thresholds != nil && c.Thresholds.MinReplicas != nil {
		thresholds.MinReplicas = *c.Thresholds.MinReplicas
	}
	return thresholds
}
