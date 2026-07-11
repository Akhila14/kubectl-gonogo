package checks

import "testing"

func TestHPAMissing(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "HPA targets the deployment",
			mutate:     func(tg *Target) { tg.HPA = testHPA(2) },
			wantStatus: StatusPass,
			wantIn:     `"payments-api"`,
		},
		{
			name:       "no HPA warns",
			mutate:     func(*Target) {},
			wantStatus: StatusWarn,
			wantIn:     "no HorizontalPodAutoscaler",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, HPAMissing{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
