# Contributing to kubectl-gonogo

Thanks for helping make deployments safer to ship. Bug reports, new checks,
and doc fixes are all welcome.

## Development

```bash
make build    # builds bin/kubectl-gonogo
make test     # go test -race ./...
make lint     # golangci-lint run
make cover    # coverage summary
```

## Adding a new check in 5 steps

1. **Propose it first** (optional but appreciated): open an issue with the
   "New check proposal" template so we can agree on the ID and severity.
2. **Create one file** in `pkg/checks/`, e.g. `pkg/checks/my_check.go`.
   Implement the `Check` interface: `ID()`, `Severity()`, `Description()`,
   and `Run(ctx, target)`. Keep the ID kebab-case, return a `Result` with a
   concrete message about what was found, and a one-line `Why:` rationale.
   Checks must be read-only: everything you need is already on
   `checks.Target` — never call the Kubernetes API from a check. If you need
   a new related object, extend `Target` and `pkg/kube.Gatherer.BuildTarget`.
3. **Register it** by appending your type to `All()` in
   `pkg/checks/registry.go` (FAIL checks before WARN checks).
4. **Write a table-driven test** in `pkg/checks/my_check_test.go` covering
   the pass case and every finding, using the `goodDeployment()` /
   `runCheck()` helpers from `testutil_test.go`.
5. **Document it**: add a row to the checks table in `README.md`, then run
   `make test lint` and open a PR.

## Releases (maintainers)

Tag `vX.Y.Z` on `main`. GitHub Actions runs goreleaser (binaries + Homebrew
formula in `Formula/`) and, once the plugin is in the krew index, the
krew-release-bot opens the version-bump PR from `.krew.yaml`.
