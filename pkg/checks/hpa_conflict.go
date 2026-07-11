package checks

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// HPAConflict warns when an HPA targets the deployment while a manifest
// manager (kubectl apply, Helm, Argo CD, ...) still owns spec.replicas: any
// GitOps sync or re-apply then resets whatever the HPA scaled to.
//
// On live state, spec.replicas being set is NOT enough evidence: the HPA
// controller itself writes spec.replicas through the scale subresource. What
// matters is who owns the field, which managedFields records.
type HPAConflict struct{}

var _ Check = HPAConflict{}

const whyHPAConflict = "Why: when both the HPA and the applied manifest set spec.replicas, every GitOps sync or re-apply resets what the HPA scaled."

func (HPAConflict) ID() string         { return "hpa-conflict" }
func (HPAConflict) Severity() Severity { return SeverityWarn }
func (HPAConflict) Description() string {
	return "No manifest manager owns spec.replicas while an HPA manages scaling"
}

func (c HPAConflict) Run(_ context.Context, t *Target) Result {
	if t.HPA == nil {
		return newResult(c, StatusPass, "no HPA present, nothing to conflict with", whyHPAConflict)
	}
	if t.Deployment.Spec.Replicas == nil {
		msg := fmt.Sprintf("HPA %q manages scaling and spec.replicas is unset", t.HPA.Name)
		return newResult(c, StatusPass, msg, whyHPAConflict)
	}

	manifestOwners, scaleOwned := replicasOwners(t)
	switch {
	case len(manifestOwners) > 0:
		msg := fmt.Sprintf("HPA %q manages scaling but %s still owns spec.replicas",
			t.HPA.Name, quoteJoin(manifestOwners))
		return newResult(c, StatusWarn, msg, whyHPAConflict)
	case scaleOwned:
		msg := fmt.Sprintf("HPA %q manages scaling; spec.replicas is only written via the scale subresource", t.HPA.Name)
		return newResult(c, StatusPass, msg, whyHPAConflict)
	case lastAppliedSetsReplicas(t):
		msg := fmt.Sprintf("HPA %q manages scaling but the last applied manifest sets spec.replicas", t.HPA.Name)
		return newResult(c, StatusWarn, msg, whyHPAConflict)
	default:
		// No field ownership information at all (unusual on live clusters):
		// stay conservative about a set spec.replicas.
		msg := fmt.Sprintf("HPA %q manages scaling but spec.replicas is set to %d",
			t.HPA.Name, *t.Deployment.Spec.Replicas)
		return newResult(c, StatusWarn, msg, whyHPAConflict)
	}
}

// replicasOwners inspects managedFields for owners of spec.replicas,
// returning the non-scale (manifest) managers and whether a scale-subresource
// writer owns the field.
func replicasOwners(t *Target) (manifestOwners []string, scaleOwned bool) {
	for _, entry := range t.Deployment.ManagedFields {
		if entry.Subresource == "status" || !ownsSpecReplicas(entry) {
			continue
		}
		if entry.Subresource == "scale" {
			scaleOwned = true
			continue
		}
		manifestOwners = append(manifestOwners, entry.Manager)
	}
	return manifestOwners, scaleOwned
}

// ownsSpecReplicas parses a managedFields entry and reports whether it owns
// spec.replicas specifically — status.replicas exists too, so a raw
// containment check would misattribute status writers.
func ownsSpecReplicas(entry metav1.ManagedFieldsEntry) bool {
	if entry.FieldsV1 == nil {
		return false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(entry.FieldsV1.GetRawBytes(), &fields); err != nil {
		return false
	}
	specRaw, ok := fields["f:spec"]
	if !ok {
		return false
	}
	var spec map[string]json.RawMessage
	if err := json.Unmarshal(specRaw, &spec); err != nil {
		return false
	}
	_, ok = spec["f:replicas"]
	return ok
}

func lastAppliedSetsReplicas(t *Target) bool {
	lastApplied, ok := t.Deployment.Annotations["kubectl.kubernetes.io/last-applied-configuration"]
	return ok && strings.Contains(lastApplied, `"replicas"`)
}
