package checks

import "testing"

func TestImageLatestTag(t *testing.T) {
	tests := []struct {
		name       string
		image      string
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "pinned tag passes",
			image:      "registry.example.com/payments-api:1.4.2",
			wantStatus: StatusPass,
		},
		{
			name:       "digest-pinned image passes",
			image:      "registry.example.com/payments-api@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			wantStatus: StatusPass,
		},
		{
			name:       "latest tag fails",
			image:      "registry.example.com/payments-api:latest",
			wantStatus: StatusFail,
			wantIn:     "latest",
		},
		{
			name:       "untagged image fails",
			image:      "registry.example.com/payments-api",
			wantStatus: StatusFail,
			wantIn:     "untagged",
		},
		{
			name:       "registry with port and no tag fails",
			image:      "registry.example.com:5000/payments-api",
			wantStatus: StatusFail,
			wantIn:     "untagged",
		},
		{
			name:       "registry with port and pinned tag passes",
			image:      "registry.example.com:5000/payments-api:1.4.2",
			wantStatus: StatusPass,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			podSpec(target).Containers[0].Image = tt.image
			res := runCheck(t, ImageLatestTag{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
