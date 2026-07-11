// Package checks defines the production-readiness checks that kubectl-gonogo
// runs against a live Deployment and the objects related to it.
package checks

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
)

// Severity classifies how a check's findings affect the verdict.
type Severity string

const (
	// SeverityFail findings block a GO verdict.
	SeverityFail Severity = "FAIL"
	// SeverityWarn findings are reported but only block with --min-severity=warn.
	SeverityWarn Severity = "WARN"
)

// Status is the outcome of a single check run.
type Status string

const (
	StatusPass Status = "PASS"
	StatusWarn Status = "WARN"
	StatusFail Status = "FAIL"
)

// Thresholds holds tunable values used by checks, overridable via config file.
type Thresholds struct {
	// MinReplicas is the minimum acceptable replica count (default 2).
	MinReplicas int32
}

// DefaultThresholds returns the thresholds used when no config file is given.
func DefaultThresholds() Thresholds {
	return Thresholds{MinReplicas: 2}
}

// Target is the live state a check runs against: the Deployment plus the
// related objects gathered from the cluster.
type Target struct {
	Deployment *appsv1.Deployment
	// HPA is the HorizontalPodAutoscaler targeting this Deployment, or nil.
	HPA *autoscalingv2.HorizontalPodAutoscaler
	// PDBs are all PodDisruptionBudgets in the Deployment's namespace.
	PDBs []policyv1.PodDisruptionBudget
	// ServiceAccount is the ServiceAccount the pods run as, or nil if it
	// could not be read.
	ServiceAccount *corev1.ServiceAccount
	// NodeCount is the number of nodes in the cluster, or 0 if unknown
	// (e.g. the caller lacks permission to list nodes).
	NodeCount  int
	Thresholds Thresholds
}

// Result is the outcome of one check against one Deployment.
type Result struct {
	CheckID  string   `json:"id"`
	Severity Severity `json:"severity"`
	Status   Status   `json:"status"`
	// Message describes what was found in this specific Deployment.
	Message string `json:"message"`
	// Why is a fixed one-line rationale for why the check matters in production.
	Why string `json:"why"`
}

// Check is a single production-readiness check. Implementations live in this
// package, one file per check; adding a check means writing one small file
// and appending it to All() in registry.go.
type Check interface {
	// ID is the stable identifier used by --skip, --only, and the config file.
	ID() string
	// Severity is the check's base severity when it finds a problem.
	Severity() Severity
	// Description is a one-line summary shown by `kubectl gonogo checks`.
	Description() string
	// Run evaluates the target. It must not mutate it and must not call the API.
	Run(ctx context.Context, t *Target) Result
}

func newResult(c Check, status Status, message, why string) Result {
	return Result{
		CheckID:  c.ID(),
		Severity: c.Severity(),
		Status:   status,
		Message:  message,
		Why:      why,
	}
}
