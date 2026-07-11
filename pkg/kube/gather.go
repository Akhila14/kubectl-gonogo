package kube

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
)

// Gatherer reads deployments and their related objects. Namespace-level lists
// (HPAs, PDBs) and the node count are cached, so grading a whole namespace
// costs one list per resource type, not one per deployment.
type Gatherer struct {
	client    kubernetes.Interface
	hpaCache  map[string][]autoscalingv2.HorizontalPodAutoscaler
	pdbCache  map[string][]policyv1.PodDisruptionBudget
	nodeCount *int
}

func NewGatherer(client kubernetes.Interface) *Gatherer {
	return &Gatherer{
		client:   client,
		hpaCache: map[string][]autoscalingv2.HorizontalPodAutoscaler{},
		pdbCache: map[string][]policyv1.PodDisruptionBudget{},
	}
}

// Deployment fetches a single deployment by name.
func (g *Gatherer) Deployment(ctx context.Context, namespace, name string) (*appsv1.Deployment, error) {
	deploy, err := g.client.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil, fmt.Errorf("deployment %q not found in namespace %q", name, namespace)
	}
	if err != nil {
		return nil, fmt.Errorf("reading deployment %s/%s: %w", namespace, name, err)
	}
	return deploy, nil
}

// Deployments lists all deployments in a namespace.
func (g *Gatherer) Deployments(ctx context.Context, namespace string) ([]appsv1.Deployment, error) {
	list, err := g.client.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing deployments in namespace %q: %w", namespace, err)
	}
	return list.Items, nil
}

// BuildTarget assembles the live state the checks run against: the deployment
// plus its HPA, the namespace's PDBs, its ServiceAccount, and the node count.
func (g *Gatherer) BuildTarget(ctx context.Context, deploy *appsv1.Deployment, thresholds checks.Thresholds) (*checks.Target, error) {
	namespace := deploy.Namespace

	hpas, err := g.hpas(ctx, namespace)
	if err != nil {
		return nil, err
	}
	pdbs, err := g.pdbs(ctx, namespace)
	if err != nil {
		return nil, err
	}

	return &checks.Target{
		Deployment:     deploy,
		HPA:            hpaFor(deploy, hpas),
		PDBs:           pdbs,
		ServiceAccount: g.serviceAccount(ctx, deploy),
		NodeCount:      g.nodes(ctx),
		Thresholds:     thresholds,
	}, nil
}

func (g *Gatherer) hpas(ctx context.Context, namespace string) ([]autoscalingv2.HorizontalPodAutoscaler, error) {
	if cached, ok := g.hpaCache[namespace]; ok {
		return cached, nil
	}
	list, err := g.client.AutoscalingV2().HorizontalPodAutoscalers(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing HPAs in namespace %q: %w", namespace, err)
	}
	g.hpaCache[namespace] = list.Items
	return list.Items, nil
}

func (g *Gatherer) pdbs(ctx context.Context, namespace string) ([]policyv1.PodDisruptionBudget, error) {
	if cached, ok := g.pdbCache[namespace]; ok {
		return cached, nil
	}
	list, err := g.client.PolicyV1().PodDisruptionBudgets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing PodDisruptionBudgets in namespace %q: %w", namespace, err)
	}
	g.pdbCache[namespace] = list.Items
	return list.Items, nil
}

// serviceAccount reads the ServiceAccount the pods run as. Failures degrade to
// nil rather than aborting the run: the sa-default check then errs on the side
// of warning.
func (g *Gatherer) serviceAccount(ctx context.Context, deploy *appsv1.Deployment) *corev1.ServiceAccount {
	name := deploy.Spec.Template.Spec.ServiceAccountName
	if name == "" {
		name = "default"
	}
	sa, err := g.client.CoreV1().ServiceAccounts(deploy.Namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil
	}
	return sa
}

// nodes counts cluster nodes, degrading to 0 (unknown) when the caller may
// not list nodes; only the image-pull-policy check consumes this.
func (g *Gatherer) nodes(ctx context.Context) int {
	if g.nodeCount != nil {
		return *g.nodeCount
	}
	count := 0
	if list, err := g.client.CoreV1().Nodes().List(ctx, metav1.ListOptions{}); err == nil {
		count = len(list.Items)
	}
	g.nodeCount = &count
	return count
}

// hpaFor finds the HPA whose scaleTargetRef points at the deployment.
func hpaFor(deploy *appsv1.Deployment, hpas []autoscalingv2.HorizontalPodAutoscaler) *autoscalingv2.HorizontalPodAutoscaler {
	for i := range hpas {
		ref := hpas[i].Spec.ScaleTargetRef
		if ref.Kind != "Deployment" || ref.Name != deploy.Name {
			continue
		}
		if ref.APIVersion != "" && ref.APIVersion != "apps/v1" {
			continue
		}
		return &hpas[i]
	}
	return nil
}
