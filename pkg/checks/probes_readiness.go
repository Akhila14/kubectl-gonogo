package checks

import (
	"context"
	"fmt"
)

// ProbesReadiness fails when any container is missing a readiness probe.
type ProbesReadiness struct{}

var _ Check = ProbesReadiness{}

const whyReadiness = "Why: without a readiness probe, traffic is routed to pods that aren't ready, causing 5xx during deploys."

func (ProbesReadiness) ID() string         { return "probes-readiness" }
func (ProbesReadiness) Severity() Severity { return SeverityFail }
func (ProbesReadiness) Description() string {
	return "Every container defines a readiness probe"
}

func (c ProbesReadiness) Run(_ context.Context, t *Target) Result {
	var missing []string
	for _, ctr := range podSpec(t).Containers {
		if ctr.ReadinessProbe == nil {
			missing = append(missing, ctr.Name)
		}
	}
	if len(missing) > 0 {
		msg := fmt.Sprintf("%s %s no readiness probe", quoteJoin(missing),
			plural(len(missing), "container has", "containers have"))
		return newResult(c, StatusFail, msg, whyReadiness)
	}
	return newResult(c, StatusPass, "all containers define a readiness probe", whyReadiness)
}
