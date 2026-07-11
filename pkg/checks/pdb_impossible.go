package checks

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/util/intstr"
)

// PDBImpossible fails when a PodDisruptionBudget covering the pods is
// configured so that it never allows a voluntary eviction, e.g.
// minAvailable >= replicas or maxUnavailable of 0.
type PDBImpossible struct{}

var _ Check = PDBImpossible{}

const whyPDBImpossible = "Why: a PDB that never allows eviction blocks node drains and cluster upgrades indefinitely."

func (PDBImpossible) ID() string         { return "pdb-impossible" }
func (PDBImpossible) Severity() Severity { return SeverityFail }
func (PDBImpossible) Description() string {
	return "The covering PodDisruptionBudget actually permits evictions"
}

func (c PDBImpossible) Run(_ context.Context, t *Target) Result {
	pdbs := matchingPDBs(t)
	if len(pdbs) == 0 {
		return newResult(c, StatusPass,
			"no PodDisruptionBudget selects these pods (see pdb-missing)", whyPDBImpossible)
	}
	replicas := int(effectiveReplicas(t))
	for _, pdb := range pdbs {
		switch {
		case pdb.Spec.MaxUnavailable != nil:
			allowed, err := intstr.GetScaledValueFromIntOrPercent(pdb.Spec.MaxUnavailable, replicas, false)
			if err == nil && allowed < 1 {
				msg := fmt.Sprintf("PDB %q allows zero disruptions (maxUnavailable: %s)",
					pdb.Name, pdb.Spec.MaxUnavailable.String())
				return newResult(c, StatusFail, msg, whyPDBImpossible)
			}
		case pdb.Spec.MinAvailable != nil:
			if replicas < 1 {
				continue
			}
			required, err := intstr.GetScaledValueFromIntOrPercent(pdb.Spec.MinAvailable, replicas, true)
			if err == nil && required >= replicas {
				msg := fmt.Sprintf("PDB %q requires %s of %d replicas available, leaving no room for eviction",
					pdb.Name, pdb.Spec.MinAvailable.String(), replicas)
				return newResult(c, StatusFail, msg, whyPDBImpossible)
			}
		}
	}
	return newResult(c, StatusPass, "the covering PDB permits voluntary evictions", whyPDBImpossible)
}
