package checks

import "testing"

func TestProbesReadiness(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "all containers have readiness probes",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "container missing readiness probe",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].ReadinessProbe = nil
			},
			wantStatus: StatusFail,
			wantIn:     `"api"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, ProbesReadiness{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
