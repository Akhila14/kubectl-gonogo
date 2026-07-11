package checks

import (
	"context"
	"fmt"
)

// ReplicasSingle fails when the deployment is guaranteed fewer replicas than
// the configured minimum (default 2). When an HPA manages scaling, the HPA's
// minReplicas is what counts; otherwise spec.replicas (defaulted to 1).
type ReplicasSingle struct{}

var _ Check = ReplicasSingle{}

const whyReplicas = "Why: a single replica means every deploy, eviction, or node failure is a full outage."

func (ReplicasSingle) ID() string         { return "replicas-single" }
func (ReplicasSingle) Severity() Severity { return SeverityFail }
func (ReplicasSingle) Description() string {
	return "At least 2 replicas guaranteed (spec.replicas, or HPA minReplicas)"
}

func (c ReplicasSingle) Run(_ context.Context, t *Target) Result {
	minWanted := t.Thresholds.MinReplicas
	got := effectiveReplicas(t)
	source := "spec.replicas"
	if t.HPA != nil {
		source = fmt.Sprintf("HPA %q minReplicas", t.HPA.Name)
	}
	if got < minWanted {
		msg := fmt.Sprintf("%s guarantees only %d %s (minimum: %d)",
			source, got, plural(int(got), "replica", "replicas"), minWanted)
		return newResult(c, StatusFail, msg, whyReplicas)
	}
	msg := fmt.Sprintf("%s guarantees %d replicas", source, got)
	return newResult(c, StatusPass, msg, whyReplicas)
}
