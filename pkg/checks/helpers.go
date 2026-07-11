package checks

import (
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

func podSpec(t *Target) *corev1.PodSpec {
	return &t.Deployment.Spec.Template.Spec
}

// effectiveReplicas is the replica count the deployment is guaranteed to run
// at: the HPA's minReplicas when an HPA manages scaling, otherwise
// spec.replicas (defaulting to 1, as the API server does).
func effectiveReplicas(t *Target) int32 {
	if t.HPA != nil {
		if t.HPA.Spec.MinReplicas != nil {
			return *t.HPA.Spec.MinReplicas
		}
		return 1
	}
	if t.Deployment.Spec.Replicas != nil {
		return *t.Deployment.Spec.Replicas
	}
	return 1
}

// matchingPDBs returns the PodDisruptionBudgets whose selector matches the
// deployment's pod template labels.
func matchingPDBs(t *Target) []policyv1.PodDisruptionBudget {
	podLabels := labels.Set(t.Deployment.Spec.Template.Labels)
	var out []policyv1.PodDisruptionBudget
	for _, pdb := range t.PDBs {
		if pdb.Spec.Selector == nil {
			continue
		}
		sel, err := metav1.LabelSelectorAsSelector(pdb.Spec.Selector)
		if err != nil {
			continue
		}
		if sel.Matches(podLabels) {
			out = append(out, pdb)
		}
	}
	return out
}

// imageRef splits a container image reference into its tag, reporting whether
// the image is pinned by digest instead.
func imageRef(image string) (tag string, hasDigest bool) {
	if strings.Contains(image, "@") {
		return "", true
	}
	slash := strings.LastIndex(image, "/")
	colon := strings.LastIndex(image, ":")
	if colon > slash {
		return image[colon+1:], false
	}
	return "", false
}

func quoteJoin(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = fmt.Sprintf("%q", s)
	}
	return strings.Join(quoted, ", ")
}

func join(items []string) string {
	return strings.Join(items, ", ")
}

func plural(n int, singular, pluralForm string) string {
	if n == 1 {
		return singular
	}
	return pluralForm
}
