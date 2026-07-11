package checks

import (
	"context"
	"fmt"
)

// ProbesLiveness fails when any container is missing a liveness probe.
type ProbesLiveness struct{}

var _ Check = ProbesLiveness{}

const whyLiveness = "Why: without a liveness probe, a deadlocked or hung container is never restarted and keeps failing silently."

func (ProbesLiveness) ID() string         { return "probes-liveness" }
func (ProbesLiveness) Severity() Severity { return SeverityFail }
func (ProbesLiveness) Description() string {
	return "Every container defines a liveness probe"
}

func (c ProbesLiveness) Run(_ context.Context, t *Target) Result {
	var missing []string
	for _, ctr := range podSpec(t).Containers {
		if ctr.LivenessProbe == nil {
			missing = append(missing, ctr.Name)
		}
	}
	if len(missing) > 0 {
		msg := fmt.Sprintf("%s %s no liveness probe", quoteJoin(missing),
			plural(len(missing), "container has", "containers have"))
		return newResult(c, StatusFail, msg, whyLiveness)
	}
	return newResult(c, StatusPass, "all containers define a liveness probe", whyLiveness)
}
