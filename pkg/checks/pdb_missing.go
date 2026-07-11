package checks

import (
	"context"
	"fmt"
)

// PDBMissing fails when no PodDisruptionBudget selects the deployment's pods.
type PDBMissing struct{}

var _ Check = PDBMissing{}

const whyPDBMissing = "Why: without a PodDisruptionBudget, a node drain or cluster upgrade can evict every replica at once."

func (PDBMissing) ID() string         { return "pdb-missing" }
func (PDBMissing) Severity() Severity { return SeverityFail }
func (PDBMissing) Description() string {
	return "A PodDisruptionBudget covers the deployment's pods"
}

func (c PDBMissing) Run(_ context.Context, t *Target) Result {
	pdbs := matchingPDBs(t)
	if len(pdbs) == 0 {
		return newResult(c, StatusFail,
			"no PodDisruptionBudget selects these pods", whyPDBMissing)
	}
	names := make([]string, len(pdbs))
	for i, pdb := range pdbs {
		names[i] = pdb.Name
	}
	msg := fmt.Sprintf("covered by %s %s", plural(len(pdbs), "PodDisruptionBudget", "PodDisruptionBudgets"), quoteJoin(names))
	return newResult(c, StatusPass, msg, whyPDBMissing)
}
