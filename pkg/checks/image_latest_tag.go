package checks

import (
	"context"
	"fmt"
)

// ImageLatestTag fails when any container image uses the :latest tag or no
// tag at all. Digest-pinned images pass.
type ImageLatestTag struct{}

var _ Check = ImageLatestTag{}

const whyLatestTag = "Why: mutable tags like :latest make rollbacks impossible and let nodes silently run different code."

func (ImageLatestTag) ID() string         { return "image-latest-tag" }
func (ImageLatestTag) Severity() Severity { return SeverityFail }
func (ImageLatestTag) Description() string {
	return "No container image uses :latest or is untagged"
}

func (c ImageLatestTag) Run(_ context.Context, t *Target) Result {
	var bad []string
	for _, ctr := range podSpec(t).Containers {
		tag, hasDigest := imageRef(ctr.Image)
		if hasDigest {
			continue
		}
		switch tag {
		case "":
			bad = append(bad, fmt.Sprintf("%q uses untagged image %q (implies :latest)", ctr.Name, ctr.Image))
		case "latest":
			bad = append(bad, fmt.Sprintf("%q uses image %q", ctr.Name, ctr.Image))
		}
	}
	if len(bad) > 0 {
		return newResult(c, StatusFail, "container "+join(bad), whyLatestTag)
	}
	return newResult(c, StatusPass, "all container images are pinned to a tag or digest", whyLatestTag)
}
