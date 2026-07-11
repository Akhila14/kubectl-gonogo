package checks

import "testing"

func TestProbesStartup(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "all containers have startup probes",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "container missing startup probe",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].StartupProbe = nil
			},
			wantStatus: StatusWarn,
			wantIn:     `"api"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, ProbesStartup{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
