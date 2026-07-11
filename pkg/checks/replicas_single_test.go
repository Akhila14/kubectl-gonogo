package checks

import (
	"testing"

	"k8s.io/utils/ptr"
)

func TestReplicasSingle(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "three replicas pass",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "single replica fails",
			mutate: func(tg *Target) {
				tg.Deployment.Spec.Replicas = ptr.To[int32](1)
			},
			wantStatus: StatusFail,
			wantIn:     "only 1 replica",
		},
		{
			name: "nil replicas defaults to 1 and fails",
			mutate: func(tg *Target) {
				tg.Deployment.Spec.Replicas = nil
			},
			wantStatus: StatusFail,
		},
		{
			name: "HPA minReplicas overrides a low spec.replicas",
			mutate: func(tg *Target) {
				tg.Deployment.Spec.Replicas = ptr.To[int32](1)
				tg.HPA = testHPA(3)
			},
			wantStatus: StatusPass,
			wantIn:     "HPA",
		},
		{
			name: "HPA minReplicas of 1 fails despite high spec.replicas",
			mutate: func(tg *Target) {
				tg.HPA = testHPA(1)
			},
			wantStatus: StatusFail,
			wantIn:     "HPA",
		},
		{
			name: "custom threshold from config",
			mutate: func(tg *Target) {
				tg.Thresholds.MinReplicas = 5
			},
			wantStatus: StatusFail,
			wantIn:     "minimum: 5",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, ReplicasSingle{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
