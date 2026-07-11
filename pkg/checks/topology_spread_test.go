package checks

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestTopologySpread(t *testing.T) {
	antiAffinity := &corev1.Affinity{PodAntiAffinity: &corev1.PodAntiAffinity{
		PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{{
			Weight: 100,
			PodAffinityTerm: corev1.PodAffinityTerm{
				TopologyKey:   "kubernetes.io/hostname",
				LabelSelector: &metav1.LabelSelector{MatchLabels: testLabels},
			},
		}},
	}}

	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
	}{
		{
			name:       "topologySpreadConstraints pass",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "pod anti-affinity passes",
			mutate: func(tg *Target) {
				podSpec(tg).TopologySpreadConstraints = nil
				podSpec(tg).Affinity = antiAffinity
			},
			wantStatus: StatusPass,
		},
		{
			name: "neither warns",
			mutate: func(tg *Target) {
				podSpec(tg).TopologySpreadConstraints = nil
			},
			wantStatus: StatusWarn,
		},
		{
			name: "empty anti-affinity struct still warns",
			mutate: func(tg *Target) {
				podSpec(tg).TopologySpreadConstraints = nil
				podSpec(tg).Affinity = &corev1.Affinity{PodAntiAffinity: &corev1.PodAntiAffinity{}}
			},
			wantStatus: StatusWarn,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, TopologySpread{}, target)
			assertResult(t, res, tt.wantStatus, "")
		})
	}
}
