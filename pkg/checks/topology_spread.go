package checks

import (
	"context"
)

// TopologySpread warns when the pod template has neither
// topologySpreadConstraints nor pod anti-affinity, meaning nothing stops the
// scheduler from placing every replica on the same node or zone.
type TopologySpread struct{}

var _ Check = TopologySpread{}

const whySpread = "Why: without spread constraints or anti-affinity, all replicas can land on one node or AZ and fail together."

func (TopologySpread) ID() string         { return "topology-spread" }
func (TopologySpread) Severity() Severity { return SeverityWarn }
func (TopologySpread) Description() string {
	return "Replicas are spread across failure domains (topologySpreadConstraints or pod anti-affinity)"
}

func (c TopologySpread) Run(_ context.Context, t *Target) Result {
	spec := podSpec(t)
	if len(spec.TopologySpreadConstraints) > 0 {
		return newResult(c, StatusPass, "topologySpreadConstraints are set", whySpread)
	}
	if spec.Affinity != nil && spec.Affinity.PodAntiAffinity != nil {
		anti := spec.Affinity.PodAntiAffinity
		if len(anti.RequiredDuringSchedulingIgnoredDuringExecution) > 0 ||
			len(anti.PreferredDuringSchedulingIgnoredDuringExecution) > 0 {
			return newResult(c, StatusPass, "pod anti-affinity is set", whySpread)
		}
	}
	return newResult(c, StatusWarn,
		"no topologySpreadConstraints and no pod anti-affinity", whySpread)
}
