package checks

import (
	"context"
	"fmt"
)

// SecurityRunAsNonRoot warns when containers may run as root: neither the pod
// nor the container security context establishes a non-root user.
type SecurityRunAsNonRoot struct{}

var _ Check = SecurityRunAsNonRoot{}

const whyNonRoot = "Why: containers running as root turn any container escape into a much bigger blast radius."

func (SecurityRunAsNonRoot) ID() string         { return "security-run-as-nonroot" }
func (SecurityRunAsNonRoot) Severity() Severity { return SeverityWarn }
func (SecurityRunAsNonRoot) Description() string {
	return "Containers run as a non-root user (runAsNonRoot or runAsUser > 0)"
}

func (c SecurityRunAsNonRoot) Run(_ context.Context, t *Target) Result {
	spec := podSpec(t)

	var podNonRoot *bool
	var podUser *int64
	if spec.SecurityContext != nil {
		podNonRoot = spec.SecurityContext.RunAsNonRoot
		podUser = spec.SecurityContext.RunAsUser
	}

	var asRoot []string
	for _, ctr := range spec.Containers {
		nonRoot, user := podNonRoot, podUser
		if ctr.SecurityContext != nil {
			if ctr.SecurityContext.RunAsNonRoot != nil {
				nonRoot = ctr.SecurityContext.RunAsNonRoot
			}
			if ctr.SecurityContext.RunAsUser != nil {
				user = ctr.SecurityContext.RunAsUser
			}
		}
		ok := (nonRoot != nil && *nonRoot) || (user != nil && *user > 0)
		if !ok {
			asRoot = append(asRoot, ctr.Name)
		}
	}
	if len(asRoot) > 0 {
		msg := fmt.Sprintf("%s %s run as root (runAsNonRoot not enforced)", quoteJoin(asRoot),
			plural(len(asRoot), "container may", "containers may"))
		return newResult(c, StatusWarn, msg, whyNonRoot)
	}
	return newResult(c, StatusPass, "all containers are enforced to run as non-root", whyNonRoot)
}
