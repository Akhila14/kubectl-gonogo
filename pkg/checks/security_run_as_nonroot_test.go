package checks

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
)

func TestSecurityRunAsNonRoot(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
	}{
		{
			name:       "container-level runAsNonRoot passes",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "pod-level runAsNonRoot passes",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].SecurityContext = nil
				podSpec(tg).SecurityContext = &corev1.PodSecurityContext{RunAsNonRoot: ptr.To(true)}
			},
			wantStatus: StatusPass,
		},
		{
			name: "pod-level runAsUser > 0 passes",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].SecurityContext = nil
				podSpec(tg).SecurityContext = &corev1.PodSecurityContext{RunAsUser: ptr.To[int64](1000)}
			},
			wantStatus: StatusPass,
		},
		{
			name: "no security context warns",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].SecurityContext = nil
			},
			wantStatus: StatusWarn,
		},
		{
			name: "runAsUser 0 warns",
			mutate: func(tg *Target) {
				podSpec(tg).Containers[0].SecurityContext = &corev1.SecurityContext{RunAsUser: ptr.To[int64](0)}
			},
			wantStatus: StatusWarn,
		},
		{
			name: "container overrides pod-level runAsNonRoot",
			mutate: func(tg *Target) {
				podSpec(tg).SecurityContext = &corev1.PodSecurityContext{RunAsNonRoot: ptr.To(true)}
				podSpec(tg).Containers[0].SecurityContext = &corev1.SecurityContext{RunAsNonRoot: ptr.To(false)}
			},
			wantStatus: StatusWarn,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, SecurityRunAsNonRoot{}, target)
			assertResult(t, res, tt.wantStatus, "")
		})
	}
}
