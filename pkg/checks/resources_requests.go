package checks

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
)

// ResourcesRequests fails when any container is missing a CPU or memory request.
type ResourcesRequests struct{}

var _ Check = ResourcesRequests{}

const whyRequests = "Why: without resource requests, the scheduler packs pods onto already-starved nodes and evicts them first under pressure."

func (ResourcesRequests) ID() string         { return "resources-requests" }
func (ResourcesRequests) Severity() Severity { return SeverityFail }
func (ResourcesRequests) Description() string {
	return "Every container sets CPU and memory requests"
}

func (c ResourcesRequests) Run(_ context.Context, t *Target) Result {
	var missing []string
	for _, ctr := range podSpec(t).Containers {
		_, hasCPU := ctr.Resources.Requests[corev1.ResourceCPU]
		_, hasMem := ctr.Resources.Requests[corev1.ResourceMemory]
		switch {
		case !hasCPU && !hasMem:
			missing = append(missing, fmt.Sprintf("%q (cpu, memory)", ctr.Name))
		case !hasCPU:
			missing = append(missing, fmt.Sprintf("%q (cpu)", ctr.Name))
		case !hasMem:
			missing = append(missing, fmt.Sprintf("%q (memory)", ctr.Name))
		}
	}
	if len(missing) > 0 {
		msg := "containers missing resource requests: " + join(missing)
		return newResult(c, StatusFail, msg, whyRequests)
	}
	return newResult(c, StatusPass, "all containers set CPU and memory requests", whyRequests)
}
