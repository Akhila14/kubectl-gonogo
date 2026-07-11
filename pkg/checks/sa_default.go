package checks

import (
	"context"
	"fmt"
)

// SADefault warns when pods run as the namespace's default ServiceAccount
// without disabling token automount: every process in the pod then holds
// cluster API credentials it almost certainly doesn't need.
type SADefault struct{}

var _ Check = SADefault{}

const whySADefault = "Why: the default ServiceAccount with an auto-mounted token hands every process in the pod cluster API credentials it probably doesn't need."

func (SADefault) ID() string         { return "sa-default" }
func (SADefault) Severity() Severity { return SeverityWarn }
func (SADefault) Description() string {
	return "Pods don't run as the default ServiceAccount with an auto-mounted API token"
}

func (c SADefault) Run(_ context.Context, t *Target) Result {
	spec := podSpec(t)
	name := spec.ServiceAccountName
	if name != "" && name != "default" {
		return newResult(c, StatusPass,
			fmt.Sprintf("pods run as dedicated ServiceAccount %q", name), whySADefault)
	}
	if spec.AutomountServiceAccountToken != nil && !*spec.AutomountServiceAccountToken {
		return newResult(c, StatusPass,
			"default ServiceAccount, but token automount is disabled on the pod spec", whySADefault)
	}
	if t.ServiceAccount != nil &&
		t.ServiceAccount.AutomountServiceAccountToken != nil &&
		!*t.ServiceAccount.AutomountServiceAccountToken {
		return newResult(c, StatusPass,
			"default ServiceAccount, but token automount is disabled on the ServiceAccount", whySADefault)
	}
	return newResult(c, StatusWarn,
		"pods run as the default ServiceAccount with the API token auto-mounted", whySADefault)
}
