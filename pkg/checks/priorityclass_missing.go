package checks

import (
	"context"
	"fmt"
)

// PriorityClassMissing warns when no priorityClassName is set on the pod
// template.
type PriorityClassMissing struct{}

var _ Check = PriorityClassMissing{}

const whyPriorityClass = "Why: without a priority class, the scheduler may evict this workload before less important ones under resource pressure."

func (PriorityClassMissing) ID() string         { return "priorityclass-missing" }
func (PriorityClassMissing) Severity() Severity { return SeverityWarn }
func (PriorityClassMissing) Description() string {
	return "A priorityClassName is set on the pod template"
}

func (c PriorityClassMissing) Run(_ context.Context, t *Target) Result {
	name := podSpec(t).PriorityClassName
	if name == "" {
		return newResult(c, StatusWarn, "no priorityClassName is set", whyPriorityClass)
	}
	return newResult(c, StatusPass, fmt.Sprintf("priorityClassName is %q", name), whyPriorityClass)
}
