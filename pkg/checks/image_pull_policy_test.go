package checks

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestImagePullPolicy(t *testing.T) {
	const digestImage = "registry.example.com/payments-api@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	tests := []struct {
		name       string
		image      string
		policy     corev1.PullPolicy
		nodeCount  int
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "IfNotPresent with a tag passes",
			image:      "registry.example.com/payments-api:1.4.2",
			policy:     corev1.PullIfNotPresent,
			nodeCount:  5,
			wantStatus: StatusPass,
		},
		{
			name:       "Always with a mutable tag passes",
			image:      "registry.example.com/payments-api:1.4.2",
			policy:     corev1.PullAlways,
			nodeCount:  5,
			wantStatus: StatusPass,
		},
		{
			name:       "Always with a pinned digest warns",
			image:      digestImage,
			policy:     corev1.PullAlways,
			nodeCount:  5,
			wantStatus: StatusWarn,
			wantIn:     "digest-pinned",
		},
		{
			name:       "Never in a multi-node cluster warns",
			image:      "registry.example.com/payments-api:1.4.2",
			policy:     corev1.PullNever,
			nodeCount:  5,
			wantStatus: StatusWarn,
			wantIn:     "Never",
		},
		{
			name:       "Never on a single node passes",
			image:      "registry.example.com/payments-api:1.4.2",
			policy:     corev1.PullNever,
			nodeCount:  1,
			wantStatus: StatusPass,
		},
		{
			name:       "Never with unknown node count passes",
			image:      "registry.example.com/payments-api:1.4.2",
			policy:     corev1.PullNever,
			nodeCount:  0,
			wantStatus: StatusPass,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			target.NodeCount = tt.nodeCount
			podSpec(target).Containers[0].Image = tt.image
			podSpec(target).Containers[0].ImagePullPolicy = tt.policy
			res := runCheck(t, ImagePullPolicy{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
