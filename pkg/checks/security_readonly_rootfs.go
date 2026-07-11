package checks

import (
	"context"
	"fmt"
)

// SecurityReadOnlyRootFS warns when containers don't mount their root
// filesystem read-only.
type SecurityReadOnlyRootFS struct{}

var _ Check = SecurityReadOnlyRootFS{}

const whyReadOnlyRootFS = "Why: a writable root filesystem lets a compromised process modify binaries and persist inside the container."

func (SecurityReadOnlyRootFS) ID() string         { return "security-readonly-rootfs" }
func (SecurityReadOnlyRootFS) Severity() Severity { return SeverityWarn }
func (SecurityReadOnlyRootFS) Description() string {
	return "Containers use a read-only root filesystem"
}

func (c SecurityReadOnlyRootFS) Run(_ context.Context, t *Target) Result {
	var writable []string
	for _, ctr := range podSpec(t).Containers {
		readOnly := ctr.SecurityContext != nil &&
			ctr.SecurityContext.ReadOnlyRootFilesystem != nil &&
			*ctr.SecurityContext.ReadOnlyRootFilesystem
		if !readOnly {
			writable = append(writable, ctr.Name)
		}
	}
	if len(writable) > 0 {
		msg := fmt.Sprintf("%s %s a writable root filesystem", quoteJoin(writable),
			plural(len(writable), "container has", "containers have"))
		return newResult(c, StatusWarn, msg, whyReadOnlyRootFS)
	}
	return newResult(c, StatusPass, "all containers use a read-only root filesystem", whyReadOnlyRootFS)
}
