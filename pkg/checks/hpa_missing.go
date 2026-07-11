package checks

import (
	"context"
	"fmt"
)

// HPAMissing warns when no HorizontalPodAutoscaler targets the deployment.
type HPAMissing struct{}

var _ Check = HPAMissing{}

const whyHPAMissing = "Why: without an HPA, traffic spikes can only be absorbed by manual scaling — usually during the incident."

func (HPAMissing) ID() string         { return "hpa-missing" }
func (HPAMissing) Severity() Severity { return SeverityWarn }
func (HPAMissing) Description() string {
	return "A HorizontalPodAutoscaler targets the deployment"
}

func (c HPAMissing) Run(_ context.Context, t *Target) Result {
	if t.HPA == nil {
		return newResult(c, StatusWarn,
			"no HorizontalPodAutoscaler targets this deployment", whyHPAMissing)
	}
	msg := fmt.Sprintf("targeted by HPA %q", t.HPA.Name)
	return newResult(c, StatusPass, msg, whyHPAMissing)
}
