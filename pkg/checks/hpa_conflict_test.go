package checks

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func managedField(manager, subresource string, ownsReplicas bool) metav1.ManagedFieldsEntry {
	raw := `{"f:spec":{"f:template":{}}}`
	if ownsReplicas {
		raw = `{"f:spec":{"f:replicas":{},"f:template":{}}}`
	}
	return metav1.ManagedFieldsEntry{
		Manager:     manager,
		Operation:   metav1.ManagedFieldsOperationUpdate,
		Subresource: subresource,
		FieldsV1:    &metav1.FieldsV1{Raw: []byte(raw)},
	}
}

func TestHPAConflict(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "no HPA means no conflict",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
		},
		{
			name: "HPA with spec.replicas unset passes",
			mutate: func(tg *Target) {
				tg.HPA = testHPA(2)
				tg.Deployment.Spec.Replicas = nil
			},
			wantStatus: StatusPass,
		},
		{
			name: "replicas owned only by the scale subresource passes",
			mutate: func(tg *Target) {
				tg.HPA = testHPA(2)
				tg.Deployment.ManagedFields = []metav1.ManagedFieldsEntry{
					managedField("kubectl-client-side-apply", "", false),
					managedField("kube-controller-manager", "scale", true),
				}
			},
			wantStatus: StatusPass,
			wantIn:     "scale subresource",
		},
		{
			name: "status.replicas ownership is not spec.replicas ownership",
			mutate: func(tg *Target) {
				tg.HPA = testHPA(2)
				statusEntry := metav1.ManagedFieldsEntry{
					Manager:     "kube-controller-manager",
					Operation:   metav1.ManagedFieldsOperationUpdate,
					Subresource: "status",
					FieldsV1:    &metav1.FieldsV1{Raw: []byte(`{"f:status":{"f:replicas":{}}}`)},
				}
				tg.Deployment.ManagedFields = []metav1.ManagedFieldsEntry{
					statusEntry,
					managedField("kube-controller-manager", "scale", true),
				}
			},
			wantStatus: StatusPass,
			wantIn:     "scale subresource",
		},
		{
			name: "replicas owned by an apply manager warns",
			mutate: func(tg *Target) {
				tg.HPA = testHPA(2)
				tg.Deployment.ManagedFields = []metav1.ManagedFieldsEntry{
					managedField("kubectl-client-side-apply", "", true),
					managedField("kube-controller-manager", "scale", true),
				}
			},
			wantStatus: StatusWarn,
			wantIn:     `"kubectl-client-side-apply"`,
		},
		{
			name: "last-applied manifest with replicas warns",
			mutate: func(tg *Target) {
				tg.HPA = testHPA(2)
				tg.Deployment.Annotations = map[string]string{
					"kubectl.kubernetes.io/last-applied-configuration": `{"spec":{"replicas":3}}`,
				}
			},
			wantStatus: StatusWarn,
			wantIn:     "last applied manifest",
		},
		{
			name: "no ownership info at all stays conservative and warns",
			mutate: func(tg *Target) {
				tg.HPA = testHPA(2)
			},
			wantStatus: StatusWarn,
			wantIn:     "spec.replicas is set to 3",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, HPAConflict{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
