package checks

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestProbesLiveness(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "all containers have liveness probes",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "one container missing liveness probe",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].LivenessProbe = nil
			},
			wantStatus: StatusFail,
			wantIn:     `"api"`,
		},
		{
			name: "sidecar missing liveness probe",
			mutate: func(tg *Target) {
				podSpec(tg).Containers = append(podSpec(tg).Containers,
					corev1.Container{Name: "sidecar", Image: "envoy:1.30"})
			},
			wantStatus: StatusFail,
			wantIn:     `"sidecar"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, ProbesLiveness{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
