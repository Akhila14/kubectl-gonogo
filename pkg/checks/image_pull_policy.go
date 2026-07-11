package checks

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
)

// ImagePullPolicy warns about pull policies that hurt in production:
// Always on a digest-pinned image (a registry round-trip on every pod start
// for an image that cannot change), and Never in a multi-node cluster (pods
// crash-loop on any node that doesn't already have the image).
type ImagePullPolicy struct{}

var _ Check = ImagePullPolicy{}

const whyPullPolicy = "Why: Always on a pinned digest adds a registry dependency to every pod start; Never breaks pods on nodes missing the image."

func (ImagePullPolicy) ID() string         { return "image-pull-policy" }
func (ImagePullPolicy) Severity() Severity { return SeverityWarn }
func (ImagePullPolicy) Description() string {
	return "imagePullPolicy is sensible (no Always with a digest, no Never on multi-node clusters)"
}

func (c ImagePullPolicy) Run(_ context.Context, t *Target) Result {
	var findings []string
	for _, ctr := range podSpec(t).Containers {
		_, hasDigest := imageRef(ctr.Image)
		switch {
		case ctr.ImagePullPolicy == corev1.PullAlways && hasDigest:
			findings = append(findings,
				fmt.Sprintf("%q pulls a digest-pinned image with policy Always (wasteful)", ctr.Name))
		case ctr.ImagePullPolicy == corev1.PullNever && t.NodeCount > 1:
			findings = append(findings,
				fmt.Sprintf("%q uses policy Never in a %d-node cluster", ctr.Name, t.NodeCount))
		}
	}
	if len(findings) > 0 {
		return newResult(c, StatusWarn, "container "+join(findings), whyPullPolicy)
	}
	return newResult(c, StatusPass, "image pull policies look sensible", whyPullPolicy)
}
