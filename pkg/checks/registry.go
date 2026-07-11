package checks

import "fmt"

// All returns every registered check in display order: FAIL-severity checks
// first, then WARN-severity checks. Adding a new check means appending its
// type here.
func All() []Check {
	return []Check{
		ProbesLiveness{},
		ProbesReadiness{},
		ResourcesRequests{},
		ResourcesLimits{},
		ReplicasSingle{},
		ImageLatestTag{},
		PDBMissing{},
		PDBImpossible{},
		ProbesStartup{},
		TopologySpread{},
		HPAMissing{},
		HPAConflict{},
		SecurityRunAsNonRoot{},
		SecurityReadOnlyRootFS{},
		StrategyRolling{},
		PriorityClassMissing{},
		ImagePullPolicy{},
		SADefault{},
	}
}

// ByID returns the check with the given ID, or an error listing it as unknown.
func ByID(id string) (Check, error) {
	for _, c := range All() {
		if c.ID() == id {
			return c, nil
		}
	}
	return nil, fmt.Errorf("unknown check %q (run `kubectl gonogo checks` to list valid IDs)", id)
}
