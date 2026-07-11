package checks

import (
	"testing"

	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func TestPDBMissing(t *testing.T) {
	tests := []struct {
		name       string
		pdbs       []policyv1.PodDisruptionBudget
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "no PDBs in namespace",
			pdbs:       nil,
			wantStatus: StatusFail,
			wantIn:     "no PodDisruptionBudget",
		},
		{
			name:       "matching PDB passes",
			pdbs:       []policyv1.PodDisruptionBudget{testPDB(nil, intstrPtr(intstr.FromInt32(1)))},
			wantStatus: StatusPass,
			wantIn:     `"payments-api-pdb"`,
		},
		{
			name: "PDB selecting different pods fails",
			pdbs: []policyv1.PodDisruptionBudget{{
				ObjectMeta: metav1.ObjectMeta{Name: "other-pdb", Namespace: "prod"},
				Spec: policyv1.PodDisruptionBudgetSpec{
					Selector:     &metav1.LabelSelector{MatchLabels: map[string]string{"app": "other"}},
					MinAvailable: intstrPtr(intstr.FromInt32(1)),
				},
			}},
			wantStatus: StatusFail,
			wantIn:     "no PodDisruptionBudget",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			target.PDBs = tt.pdbs
			res := runCheck(t, PDBMissing{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
