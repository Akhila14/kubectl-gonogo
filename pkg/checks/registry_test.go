package checks

import "testing"

func TestRegistryIDsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range All() {
		if seen[c.ID()] {
			t.Errorf("duplicate check ID %q", c.ID())
		}
		seen[c.ID()] = true
		if c.Description() == "" {
			t.Errorf("check %q has an empty description", c.ID())
		}
		if c.Severity() != SeverityFail && c.Severity() != SeverityWarn {
			t.Errorf("check %q has invalid severity %q", c.ID(), c.Severity())
		}
	}
	if len(seen) != 18 {
		t.Errorf("expected 18 registered checks, got %d", len(seen))
	}
}

func TestByID(t *testing.T) {
	if _, err := ByID("probes-liveness"); err != nil {
		t.Errorf("ByID(probes-liveness) = %v, want nil", err)
	}
	if _, err := ByID("no-such-check"); err == nil {
		t.Error("ByID(no-such-check) succeeded, want error")
	}
}
