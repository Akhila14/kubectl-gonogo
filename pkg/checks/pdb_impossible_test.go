package checks

import (
	"testing"

	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
)

func TestPDBImpossible(t *testing.T) {
	tests := []struct {
		name       string
		replicas   int32
		pdbs       []policyv1.PodDisruptionBudget
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "no PDB is not this check's problem",
			replicas:   3,
			pdbs:       nil,
			wantStatus: StatusPass,
		},
		{
			name:       "maxUnavailable 1 permits evictions",
			replicas:   3,
			pdbs:       []policyv1.PodDisruptionBudget{testPDB(nil, intstrPtr(intstr.FromInt32(1)))},
			wantStatus: StatusPass,
		},
		{
			name:       "maxUnavailable 0 blocks all evictions",
			replicas:   3,
			pdbs:       []policyv1.PodDisruptionBudget{testPDB(nil, intstrPtr(intstr.FromInt32(0)))},
			wantStatus: StatusFail,
			wantIn:     "zero disruptions",
		},
		{
			name:       "maxUnavailable 0% blocks all evictions",
			replicas:   3,
			pdbs:       []policyv1.PodDisruptionBudget{testPDB(nil, intstrPtr(intstr.FromString("0%")))},
			wantStatus: StatusFail,
			wantIn:     "zero disruptions",
		},
		{
			name:       "minAvailable below replicas permits evictions",
			replicas:   3,
			pdbs:       []policyv1.PodDisruptionBudget{testPDB(intstrPtr(intstr.FromInt32(2)), nil)},
			wantStatus: StatusPass,
		},
		{
			name:       "minAvailable equal to replicas blocks evictions",
			replicas:   3,
			pdbs:       []policyv1.PodDisruptionBudget{testPDB(intstrPtr(intstr.FromInt32(3)), nil)},
			wantStatus: StatusFail,
			wantIn:     "no room for eviction",
		},
		{
			name:       "minAvailable above replicas blocks evictions",
			replicas:   3,
			pdbs:       []policyv1.PodDisruptionBudget{testPDB(intstrPtr(intstr.FromInt32(5)), nil)},
			wantStatus: StatusFail,
		},
		{
			name:       "minAvailable 100 percent blocks evictions",
			replicas:   3,
			pdbs:       []policyv1.PodDisruptionBudget{testPDB(intstrPtr(intstr.FromString("100%")), nil)},
			wantStatus: StatusFail,
		},
		{
			name:       "minAvailable 50 percent permits evictions",
			replicas:   4,
			pdbs:       []policyv1.PodDisruptionBudget{testPDB(intstrPtr(intstr.FromString("50%")), nil)},
			wantStatus: StatusPass,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			target.Deployment.Spec.Replicas = ptr.To(tt.replicas)
			target.PDBs = tt.pdbs
			res := runCheck(t, PDBImpossible{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
