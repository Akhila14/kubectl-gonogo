package checks

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func TestStrategyRolling(t *testing.T) {
	tests := []struct {
		name       string
		strategy   appsv1.DeploymentStrategy
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "empty strategy defaults to RollingUpdate and passes",
			strategy:   appsv1.DeploymentStrategy{},
			wantStatus: StatusPass,
		},
		{
			name: "standard RollingUpdate passes",
			strategy: appsv1.DeploymentStrategy{
				Type: appsv1.RollingUpdateDeploymentStrategyType,
				RollingUpdate: &appsv1.RollingUpdateDeployment{
					MaxUnavailable: intstrPtr(intstr.FromString("25%")),
					MaxSurge:       intstrPtr(intstr.FromString("25%")),
				},
			},
			wantStatus: StatusPass,
		},
		{
			name:       "Recreate warns",
			strategy:   appsv1.DeploymentStrategy{Type: appsv1.RecreateDeploymentStrategyType},
			wantStatus: StatusWarn,
			wantIn:     "Recreate",
		},
		{
			name: "maxUnavailable 100% warns",
			strategy: appsv1.DeploymentStrategy{
				Type: appsv1.RollingUpdateDeploymentStrategyType,
				RollingUpdate: &appsv1.RollingUpdateDeployment{
					MaxUnavailable: intstrPtr(intstr.FromString("100%")),
				},
			},
			wantStatus: StatusWarn,
			wantIn:     "100%",
		},
		{
			name: "maxUnavailable equal to replica count warns",
			strategy: appsv1.DeploymentStrategy{
				Type: appsv1.RollingUpdateDeploymentStrategyType,
				RollingUpdate: &appsv1.RollingUpdateDeployment{
					MaxUnavailable: intstrPtr(intstr.FromInt32(3)),
				},
			},
			wantStatus: StatusWarn,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			target.Deployment.Spec.Strategy = tt.strategy
			res := runCheck(t, StrategyRolling{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
