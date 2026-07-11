package checks

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestResourcesLimits(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "limits fully set",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "memory limit missing fails",
			mutate: func(tg *Target) {
				delete(podSpec(tg).Containers[0].Resources.Limits, corev1.ResourceMemory)
			},
			wantStatus: StatusFail,
			wantIn:     "no memory limit",
		},
		{
			name: "cpu limit missing only warns",
			mutate: func(tg *Target) {
				delete(podSpec(tg).Containers[0].Resources.Limits, corev1.ResourceCPU)
			},
			wantStatus: StatusWarn,
			wantIn:     "no CPU limit",
		},
		{
			name: "both missing reports the memory failure",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].Resources.Limits = nil
			},
			wantStatus: StatusFail,
			wantIn:     "no memory limit",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, ResourcesLimits{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
