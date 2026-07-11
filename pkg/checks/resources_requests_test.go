package checks

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestResourcesRequests(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "requests fully set",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "cpu request missing",
			mutate: func(tg *Target) {
				delete(podSpec(tg).Containers[0].Resources.Requests, corev1.ResourceCPU)
			},
			wantStatus: StatusFail,
			wantIn:     `"api" (cpu)`,
		},
		{
			name: "memory request missing",
			mutate: func(tg *Target) {
				delete(podSpec(tg).Containers[0].Resources.Requests, corev1.ResourceMemory)
			},
			wantStatus: StatusFail,
			wantIn:     `"api" (memory)`,
		},
		{
			name: "no requests at all",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].Resources.Requests = nil
			},
			wantStatus: StatusFail,
			wantIn:     `"api" (cpu, memory)`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, ResourcesRequests{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
