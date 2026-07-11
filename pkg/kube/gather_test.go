package kube

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/utils/ptr"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
)

func testDeployment(name string) *appsv1.Deployment {
	labels := map[string]string{"app": name}
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "prod"},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To[int32](3),
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					ServiceAccountName: name,
					Containers:         []corev1.Container{{Name: "app", Image: name + ":1.0.0"}},
				},
			},
		},
	}
}

func TestGatherer(t *testing.T) {
	ctx := context.Background()
	deploy := testDeployment("payments-api")

	hpa := &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Namespace: "prod"},
		Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				APIVersion: "apps/v1", Kind: "Deployment", Name: "payments-api",
			},
			MinReplicas: ptr.To[int32](3),
			MaxReplicas: 10,
		},
	}
	otherHPA := &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{Name: "other", Namespace: "prod"},
		Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				APIVersion: "apps/v1", Kind: "Deployment", Name: "other",
			},
			MaxReplicas: 5,
		},
	}
	pdb := &policyv1.PodDisruptionBudget{
		ObjectMeta: metav1.ObjectMeta{Name: "payments-api-pdb", Namespace: "prod"},
		Spec: policyv1.PodDisruptionBudgetSpec{
			Selector:       &metav1.LabelSelector{MatchLabels: map[string]string{"app": "payments-api"}},
			MaxUnavailable: ptr.To(intstr.FromInt32(1)),
		},
	}
	sa := &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Namespace: "prod"},
	}
	nodes := []*corev1.Node{
		{ObjectMeta: metav1.ObjectMeta{Name: "node-a"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "node-b"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "node-c"}},
	}

	client := fake.NewClientset(deploy, hpa, otherHPA, pdb, sa,
		nodes[0], nodes[1], nodes[2])
	g := NewGatherer(client)

	got, err := g.Deployment(ctx, "prod", "payments-api")
	if err != nil {
		t.Fatalf("Deployment: %v", err)
	}
	target, err := g.BuildTarget(ctx, got, checks.DefaultThresholds())
	if err != nil {
		t.Fatalf("BuildTarget: %v", err)
	}

	if target.HPA == nil || target.HPA.Name != "payments-api" {
		t.Errorf("HPA = %+v, want the HPA targeting payments-api", target.HPA)
	}
	if len(target.PDBs) != 1 || target.PDBs[0].Name != "payments-api-pdb" {
		t.Errorf("PDBs = %+v, want the namespace's one PDB", target.PDBs)
	}
	if target.ServiceAccount == nil || target.ServiceAccount.Name != "payments-api" {
		t.Errorf("ServiceAccount = %+v, want payments-api", target.ServiceAccount)
	}
	if target.NodeCount != 3 {
		t.Errorf("NodeCount = %d, want 3", target.NodeCount)
	}
}

func TestGathererDeploymentNotFound(t *testing.T) {
	g := NewGatherer(fake.NewClientset())
	_, err := g.Deployment(context.Background(), "prod", "missing")
	if err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestGathererMissingServiceAccountDegradesToNil(t *testing.T) {
	deploy := testDeployment("payments-api")
	g := NewGatherer(fake.NewClientset(deploy))
	target, err := g.BuildTarget(context.Background(), deploy, checks.DefaultThresholds())
	if err != nil {
		t.Fatalf("BuildTarget: %v", err)
	}
	if target.ServiceAccount != nil {
		t.Errorf("ServiceAccount = %+v, want nil when unreadable", target.ServiceAccount)
	}
	if target.HPA != nil {
		t.Errorf("HPA = %+v, want nil when none targets the deployment", target.HPA)
	}
}

func TestGathererDeploymentsList(t *testing.T) {
	g := NewGatherer(fake.NewClientset(testDeployment("a"), testDeployment("b")))
	deployments, err := g.Deployments(context.Background(), "prod")
	if err != nil {
		t.Fatalf("Deployments: %v", err)
	}
	if len(deployments) != 2 {
		t.Errorf("got %d deployments, want 2", len(deployments))
	}
}
