package checks

import "testing"

func TestPriorityClassMissing(t *testing.T) {
	tests := []struct {
		name       string
		className  string
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "priority class set passes",
			className:  "production",
			wantStatus: StatusPass,
			wantIn:     `"production"`,
		},
		{
			name:       "no priority class warns",
			className:  "",
			wantStatus: StatusWarn,
			wantIn:     "no priorityClassName",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			podSpec(target).PriorityClassName = tt.className
			res := runCheck(t, PriorityClassMissing{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
