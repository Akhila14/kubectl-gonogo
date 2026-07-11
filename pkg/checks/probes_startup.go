package checks

import (
	"context"
	"fmt"
)

// ProbesStartup warns when containers define no startup probe. This mostly
// matters for slow-starting applications (JVMs, big caches), where the
// liveness probe can kill the container before it finishes booting.
type ProbesStartup struct{}

var _ Check = ProbesStartup{}

const whyStartup = "Why: slow-starting apps without a startup probe get killed by the liveness probe before they finish booting."

func (ProbesStartup) ID() string         { return "probes-startup" }
func (ProbesStartup) Severity() Severity { return SeverityWarn }
func (ProbesStartup) Description() string {
	return "Containers define a startup probe (relevant for slow starters)"
}

func (c ProbesStartup) Run(_ context.Context, t *Target) Result {
	var missing []string
	for _, ctr := range podSpec(t).Containers {
		if ctr.StartupProbe == nil {
			missing = append(missing, ctr.Name)
		}
	}
	if len(missing) > 0 {
		msg := fmt.Sprintf("%s %s no startup probe", quoteJoin(missing),
			plural(len(missing), "container has", "containers have"))
		return newResult(c, StatusWarn, msg, whyStartup)
	}
	return newResult(c, StatusPass, "all containers define a startup probe", whyStartup)
}
