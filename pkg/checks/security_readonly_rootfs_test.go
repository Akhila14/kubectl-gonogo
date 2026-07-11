package checks

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
)

func TestSecurityReadOnlyRootFS(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
	}{
		{
			name:       "read-only root filesystem passes",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "explicit false warns",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].SecurityContext = &corev1.SecurityContext{
					ReadOnlyRootFilesystem: ptr.To(false),
				}
			},
			wantStatus: StatusWarn,
		},
		{
			name: "unset warns",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].SecurityContext = nil
			},
			wantStatus: StatusWarn,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, SecurityReadOnlyRootFS{}, target)
			assertResult(t, res, tt.wantStatus, "")
		})
	}
}
