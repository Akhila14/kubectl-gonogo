package checks

import (
	"context"

	corev1 "k8s.io/api/core/v1"
)

// ResourcesLimits fails when a memory limit is missing on any container.
// A missing CPU limit only warns: CPU is compressible, and CPU limits are a
// known source of unnecessary throttling, so many teams omit them on purpose.
type ResourcesLimits struct{}

var _ Check = ResourcesLimits{}

const (
	whyMemLimit = "Why: without a memory limit, one leaking pod can eat the node's memory and OOM-kill its neighbors."
	whyCPULimit = "Why: CPU limits are debated — they cause throttling — but leaving them unset should be a deliberate choice, not an accident."
)

func (ResourcesLimits) ID() string         { return "resources-limits" }
func (ResourcesLimits) Severity() Severity { return SeverityFail }
func (ResourcesLimits) Description() string {
	return "Every container sets a memory limit (missing CPU limit is warn-only)"
}

func (c ResourcesLimits) Run(_ context.Context, t *Target) Result {
	var missingMem, missingCPU []string
	for _, ctr := range podSpec(t).Containers {
		if _, ok := ctr.Resources.Limits[corev1.ResourceMemory]; !ok {
			missingMem = append(missingMem, ctr.Name)
		}
		if _, ok := ctr.Resources.Limits[corev1.ResourceCPU]; !ok {
			missingCPU = append(missingCPU, ctr.Name)
		}
	}
	if len(missingMem) > 0 {
		msg := quoteJoin(missingMem) + " " + plural(len(missingMem), "container has", "containers have") + " no memory limit"
		return newResult(c, StatusFail, msg, whyMemLimit)
	}
	if len(missingCPU) > 0 {
		msg := quoteJoin(missingCPU) + " " + plural(len(missingCPU), "container has", "containers have") + " no CPU limit (often intentional)"
		return newResult(c, StatusWarn, msg, whyCPULimit)
	}
	return newResult(c, StatusPass, "all containers set memory and CPU limits", whyMemLimit)
}
