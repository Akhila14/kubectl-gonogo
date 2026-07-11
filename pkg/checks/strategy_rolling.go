package checks

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// StrategyRolling warns when the deployment strategy is Recreate, or when a
// RollingUpdate is configured so that all replicas can be unavailable at once.
type StrategyRolling struct{}

var _ Check = StrategyRolling{}

const whyStrategy = "Why: Recreate (or 100% maxUnavailable) takes every replica down before new ones come up — guaranteed downtime on deploy."

func (StrategyRolling) ID() string         { return "strategy-rolling" }
func (StrategyRolling) Severity() Severity { return SeverityWarn }
func (StrategyRolling) Description() string {
	return "RollingUpdate strategy that keeps replicas available during deploys"
}

func (c StrategyRolling) Run(_ context.Context, t *Target) Result {
	strategy := t.Deployment.Spec.Strategy
	if strategy.Type == appsv1.RecreateDeploymentStrategyType {
		return newResult(c, StatusWarn, "strategy is Recreate", whyStrategy)
	}
	// Type is RollingUpdate (or empty, which the API defaults to RollingUpdate).
	if strategy.RollingUpdate != nil && strategy.RollingUpdate.MaxUnavailable != nil {
		mu := strategy.RollingUpdate.MaxUnavailable
		replicas := int(effectiveReplicas(t))
		if replicas > 0 {
			allowed, err := intstr.GetScaledValueFromIntOrPercent(mu, replicas, false)
			if err == nil && allowed >= replicas {
				msg := fmt.Sprintf("RollingUpdate allows all replicas to be unavailable (maxUnavailable: %s)", mu.String())
				return newResult(c, StatusWarn, msg, whyStrategy)
			}
		}
	}
	return newResult(c, StatusPass, "RollingUpdate strategy keeps replicas available during deploys", whyStrategy)
}
