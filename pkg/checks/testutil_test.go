package checks

import (
	"context"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
)

var testLabels = map[string]string{"app": "payments-api"}

// goodDeployment returns a deployment that passes every check (given a
// matching HPA and PDB on the target). Tests mutate it to produce findings.
func goodDeployment() *appsv1.Deployment {
	probe := &corev1.Probe{ProbeHandler: corev1.ProbeHandler{
		HTTPGet: &corev1.HTTPGetAction{Path: "/healthz", Port: intstr.FromInt32(8080)},
	}}
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Namespace: "prod", Labels: testLabels},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To[int32](3),
			Selector: &metav1.LabelSelector{MatchLabels: testLabels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: testLabels},
				Spec: corev1.PodSpec{
					ServiceAccountName: "payments-api",
					PriorityClassName:  "production",
					TopologySpreadConstraints: []corev1.TopologySpreadConstraint{{
						MaxSkew:           1,
						TopologyKey:       "topology.kubernetes.io/zone",
						WhenUnsatisfiable: corev1.ScheduleAnyway,
						LabelSelector:     &metav1.LabelSelector{MatchLabels: testLabels},
					}},
					Containers: []corev1.Container{{
						Name:            "api",
						Image:           "registry.example.com/payments-api:1.4.2",
						ImagePullPolicy: corev1.PullIfNotPresent,
						LivenessProbe:   probe.DeepCopy(),
						ReadinessProbe:  probe.DeepCopy(),
						StartupProbe:    probe.DeepCopy(),
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("100m"),
								corev1.ResourceMemory: resource.MustParse("128Mi"),
							},
							Limits: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("500m"),
								corev1.ResourceMemory: resource.MustParse("256Mi"),
							},
						},
						SecurityContext: &corev1.SecurityContext{
							RunAsNonRoot:           ptr.To(true),
							ReadOnlyRootFilesystem: ptr.To(true),
						},
					}},
				},
			},
		},
	}
}

func newTarget(d *appsv1.Deployment) *Target {
	return &Target{Deployment: d, Thresholds: DefaultThresholds()}
}

func testHPA(minReplicas int32) *autoscalingv2.HorizontalPodAutoscaler {
	return &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Namespace: "prod"},
		Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				APIVersion: "apps/v1", Kind: "Deployment", Name: "payments-api",
			},
			MinReplicas: ptr.To(minReplicas),
			MaxReplicas: 10,
		},
	}
}

func testPDB(minAvailable, maxUnavailable *intstr.IntOrString) policyv1.PodDisruptionBudget {
	return policyv1.PodDisruptionBudget{
		ObjectMeta: metav1.ObjectMeta{Name: "payments-api-pdb", Namespace: "prod"},
		Spec: policyv1.PodDisruptionBudgetSpec{
			Selector:       &metav1.LabelSelector{MatchLabels: testLabels},
			MinAvailable:   minAvailable,
			MaxUnavailable: maxUnavailable,
		},
	}
}

func intstrPtr(v intstr.IntOrString) *intstr.IntOrString { return &v }

// runCheck executes the check and asserts the invariants every result must
// hold: matching ID and severity, and non-empty message and rationale.
func runCheck(t *testing.T, c Check, target *Target) Result {
	t.Helper()
	res := c.Run(context.Background(), target)
	if res.CheckID != c.ID() {
		t.Errorf("result CheckID = %q, want %q", res.CheckID, c.ID())
	}
	if res.Severity != c.Severity() {
		t.Errorf("result Severity = %q, want %q", res.Severity, c.Severity())
	}
	if res.Message == "" {
		t.Error("result Message is empty")
	}
	if !strings.HasPrefix(res.Why, "Why: ") {
		t.Errorf("result Why = %q, want it to start with \"Why: \"", res.Why)
	}
	return res
}

// assertResult is the shared assertion for table-driven check tests.
func assertResult(t *testing.T, res Result, wantStatus Status, wantInMessage string) {
	t.Helper()
	if res.Status != wantStatus {
		t.Errorf("status = %q, want %q (message: %s)", res.Status, wantStatus, res.Message)
	}
	if wantInMessage != "" && !strings.Contains(res.Message, wantInMessage) {
		t.Errorf("message %q does not contain %q", res.Message, wantInMessage)
	}
}
