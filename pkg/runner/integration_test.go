package runner_test

// An end-to-end test of the full pipeline against a fake cluster: gather the
// live objects with the fake clientset, run every check, and grade.

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/utils/ptr"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
	"github.com/akhila14/kubectl-gonogo/pkg/kube"
	"github.com/akhila14/kubectl-gonogo/pkg/runner"
)

// riskyDeployment is a realistic "not ready for prod" deployment: one replica,
// a :latest image, no readiness probe, no memory limit thought given, no PDB.
func riskyDeployment() *appsv1.Deployment {
	labels := map[string]string{"app": "checkout"}
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "checkout", Namespace: "prod"},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To[int32](1),
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  "checkout",
						Image: "registry.example.com/checkout:latest",
						LivenessProbe: &corev1.Probe{ProbeHandler: corev1.ProbeHandler{
							HTTPGet: &corev1.HTTPGetAction{Path: "/healthz", Port: intstr.FromInt32(8080)},
						}},
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("100m"),
								corev1.ResourceMemory: resource.MustParse("128Mi"),
							},
							Limits: corev1.ResourceList{
								corev1.ResourceMemory: resource.MustParse("256Mi"),
							},
						},
					}},
				},
			},
		},
	}
}

// healthyDeployment passes every FAIL-severity check, with its HPA, PDB, and
// ServiceAccount alongside.
func healthyDeployment() (*appsv1.Deployment, []runtime.Object) {
	labels := map[string]string{"app": "payments-api"}
	probe := &corev1.Probe{ProbeHandler: corev1.ProbeHandler{
		HTTPGet: &corev1.HTTPGetAction{Path: "/healthz", Port: intstr.FromInt32(8080)},
	}}
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Namespace: "prod"},
		Spec: appsv1.DeploymentSpec{
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					ServiceAccountName: "payments-api",
					PriorityClassName:  "production",
					TopologySpreadConstraints: []corev1.TopologySpreadConstraint{{
						MaxSkew:           1,
						TopologyKey:       "topology.kubernetes.io/zone",
						WhenUnsatisfiable: corev1.ScheduleAnyway,
						LabelSelector:     &metav1.LabelSelector{MatchLabels: labels},
					}},
					Containers: []corev1.Container{{
						Name:           "api",
						Image:          "registry.example.com/payments-api:1.4.2",
						LivenessProbe:  probe.DeepCopy(),
						ReadinessProbe: probe.DeepCopy(),
						StartupProbe:   probe.DeepCopy(),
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
	related := []runtime.Object{
		&autoscalingv2.HorizontalPodAutoscaler{
			ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Namespace: "prod"},
			Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
				ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
					APIVersion: "apps/v1", Kind: "Deployment", Name: "payments-api",
				},
				MinReplicas: ptr.To[int32](3),
				MaxReplicas: 10,
			},
		},
		&policyv1.PodDisruptionBudget{
			ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Namespace: "prod"},
			Spec: policyv1.PodDisruptionBudgetSpec{
				Selector:       &metav1.LabelSelector{MatchLabels: labels},
				MaxUnavailable: ptr.To(intstr.FromInt32(1)),
			},
		},
		&corev1.ServiceAccount{
			ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Namespace: "prod"},
		},
	}
	return deploy, related
}

func gradeAll(t *testing.T, client *fake.Clientset, opts runner.Options) []runner.Report {
	t.Helper()
	ctx := context.Background()
	gatherer := kube.NewGatherer(client)
	selected, err := runner.SelectChecks(opts)
	if err != nil {
		t.Fatalf("SelectChecks: %v", err)
	}
	deployments, err := gatherer.Deployments(ctx, "prod")
	if err != nil {
		t.Fatalf("Deployments: %v", err)
	}
	var reports []runner.Report
	for i := range deployments {
		target, err := gatherer.BuildTarget(ctx, &deployments[i], checks.DefaultThresholds())
		if err != nil {
			t.Fatalf("BuildTarget: %v", err)
		}
		reports = append(reports, runner.Run(ctx, target, selected, opts))
	}
	return reports
}

func resultByID(t *testing.T, report runner.Report, id string) checks.Result {
	t.Helper()
	for _, res := range report.Results {
		if res.CheckID == id {
			return res
		}
	}
	t.Fatalf("no result for check %q in report for %s", id, report.Deployment)
	return checks.Result{}
}

func TestEndToEndRiskyDeploymentIsNoGo(t *testing.T) {
	client := fake.NewClientset(riskyDeployment())
	reports := gradeAll(t, client, runner.Options{})
	if len(reports) != 1 {
		t.Fatalf("got %d reports, want 1", len(reports))
	}
	report := reports[0]

	if report.Verdict != runner.VerdictNoGo {
		t.Errorf("verdict = %s, want NO-GO", report.Verdict)
	}
	wantFailing := []string{
		"probes-readiness", "replicas-single", "image-latest-tag", "pdb-missing",
	}
	for _, id := range wantFailing {
		if res := resultByID(t, report, id); res.Status != checks.StatusFail {
			t.Errorf("check %s = %s, want FAIL", id, res.Status)
		}
	}
	if res := resultByID(t, report, "probes-liveness"); res.Status != checks.StatusPass {
		t.Errorf("probes-liveness = %s, want PASS", res.Status)
	}
	if res := resultByID(t, report, "resources-limits"); res.Status != checks.StatusWarn {
		t.Errorf("resources-limits = %s, want WARN (memory set, CPU missing)", res.Status)
	}
}

func TestEndToEndHealthyDeploymentIsGo(t *testing.T) {
	deploy, related := healthyDeployment()
	objects := append([]runtime.Object{deploy}, related...)
	client := fake.NewClientset(objects...)

	reports := gradeAll(t, client, runner.Options{})
	if len(reports) != 1 {
		t.Fatalf("got %d reports, want 1", len(reports))
	}
	report := reports[0]

	if report.Verdict != runner.VerdictGo {
		var failing []string
		for _, res := range report.Results {
			if res.Status == checks.StatusFail {
				failing = append(failing, res.CheckID+": "+res.Message)
			}
		}
		t.Errorf("verdict = %s, want GO; failing checks: %v", report.Verdict, failing)
	}
	if report.Failures != 0 {
		t.Errorf("failures = %d, want 0", report.Failures)
	}
}

func TestEndToEndWholeNamespace(t *testing.T) {
	healthy, related := healthyDeployment()
	objects := append([]runtime.Object{healthy, riskyDeployment()}, related...)
	client := fake.NewClientset(objects...)

	reports := gradeAll(t, client, runner.Options{})
	if len(reports) != 2 {
		t.Fatalf("got %d reports, want 2", len(reports))
	}
	if got := runner.OverallVerdict(reports); got != runner.VerdictNoGo {
		t.Errorf("overall verdict = %s, want NO-GO (one deployment is risky)", got)
	}
	verdicts := map[string]runner.Verdict{}
	for _, r := range reports {
		verdicts[r.Deployment] = r.Verdict
	}
	if verdicts["payments-api"] != runner.VerdictGo || verdicts["checkout"] != runner.VerdictNoGo {
		t.Errorf("per-deployment verdicts = %v, want payments-api GO and checkout NO-GO", verdicts)
	}
}
