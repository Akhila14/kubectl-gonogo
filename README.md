# kubectl-gonogo

> The pre-flight checklist and the drift detector for your Kubernetes deployments: a GO/NO-GO gate before you ship, a HEALTHY/AT-RISK audit for what's already running.

[![CI](https://github.com/akhila14/kubectl-gonogo/actions/workflows/ci.yaml/badge.svg)](https://github.com/akhila14/kubectl-gonogo/actions/workflows/ci.yaml)
[![Go Report Card](https://goreportcard.com/badge/github.com/akhila14/kubectl-gonogo)](https://goreportcard.com/report/github.com/akhila14/kubectl-gonogo)
[![Latest release](https://img.shields.io/github/v/release/akhila14/kubectl-gonogo)](https://github.com/akhila14/kubectl-gonogo/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`kubectl gonogo` runs 18 production-readiness checks against **live**
Deployments — the state actually running in the cluster, not the YAML you
hoped got applied — and does two jobs with them:

- **`gate`** — the release gate. *"Is this cleared for the next rollout?"*
  Run it against staging before promoting, or against prod right before a
  deploy. Verdict: **GO / NO-GO**, with exit codes built for CI
  (`0` GO, `1` NO-GO, `2` error).
- **`audit`** — the drift detector. *"Is what's already running still in
  good shape?"* Run it on a schedule against prod. Verdict:
  **HEALTHY / AT RISK**. Always exits `0` when the audit ran, so it's safe
  in cron — enforcement is the gate's job.

Same checks, two questions. Most of what these checks catch only hurts at the
**next disruption** — a missing readiness probe bites during the next rollout,
a missing PDB during the next node drain, a single replica during the next
eviction. The gate stops you from shipping into that state; the audit tells
you when you've drifted into it.

```console
$ kubectl gonogo gate -n prod deploy/checkout

checkout  (namespace: prod)

  ✅ PASS  probes-liveness           all containers define a liveness probe
  ❌ FAIL  probes-readiness          "checkout" container has no readiness probe
           Why: without a readiness probe, traffic is routed to pods that aren't ready, causing 5xx during deploys.
  ✅ PASS  resources-requests        all containers set CPU and memory requests
  ⚠️  WARN  resources-limits          "checkout" container has no CPU limit (often intentional)
           Why: CPU limits are debated — they cause throttling — but leaving them unset should be a deliberate choice, not an accident.
  ❌ FAIL  replicas-single           spec.replicas guarantees only 1 replica (minimum: 2)
           Why: a single replica means every deploy, eviction, or node failure is a full outage.
  ✅ PASS  image-latest-tag          all container images are pinned to a tag or digest
  ❌ FAIL  pdb-missing               no PodDisruptionBudget selects these pods
           Why: without a PodDisruptionBudget, a node drain or cluster upgrade can evict every replica at once.
  ✅ PASS  pdb-impossible            no PodDisruptionBudget selects these pods (see pdb-missing)
  ⚠️  WARN  probes-startup            "checkout" container has no startup probe
           Why: slow-starting apps without a startup probe get killed by the liveness probe before they finish booting.
  ⚠️  WARN  topology-spread           no topologySpreadConstraints and no pod anti-affinity
           Why: without spread constraints or anti-affinity, all replicas can land on one node or AZ and fail together.
  ⚠️  WARN  hpa-missing               no HorizontalPodAutoscaler targets this deployment
           Why: without an HPA, traffic spikes can only be absorbed by manual scaling — usually during the incident.
  ✅ PASS  hpa-conflict              no HPA present, nothing to conflict with
  ⚠️  WARN  security-run-as-nonroot   "checkout" container may run as root (runAsNonRoot not enforced)
           Why: containers running as root turn any container escape into a much bigger blast radius.
  ⚠️  WARN  security-readonly-rootfs  "checkout" container has a writable root filesystem
           Why: a writable root filesystem lets a compromised process modify binaries and persist inside the container.
  ✅ PASS  strategy-rolling          RollingUpdate strategy keeps replicas available during deploys
  ⚠️  WARN  priorityclass-missing     no priorityClassName is set
           Why: without a priority class, the scheduler may evict this workload before less important ones under resource pressure.
  ✅ PASS  image-pull-policy         image pull policies look sensible
  ⚠️  WARN  sa-default                pods run as the default ServiceAccount with the API token auto-mounted
           Why: the default ServiceAccount with an auto-mounted token hands every process in the pod cluster API credentials it probably doesn't need.

  18 checks: 7 passed, 8 warnings, 3 failed

────────────────────────────────────────────────────────────
  VERDICT: NO-GO ❌  (3 blocking issues)
────────────────────────────────────────────────────────────
```

And the same cluster, as an operational report:

```console
$ kubectl gonogo audit -n prod
...
────────────────────────────────────────────────────────────
  AUDIT: AT RISK ❌  (3 critical issues, 8 warnings across 1 of 4 deployments)
────────────────────────────────────────────────────────────
```

## Origin

This tool was born as an internal Go/No-Go production-readiness framework
used to gate releases at a payments company, where "the deploy took the
service down" is not an acceptable Monday. The checklist that engineers ran
before every ship — probes, replicas, budgets, autoscaling, drift — turned
out to be the same for almost every service, so it was generalized and
open-sourced as a kubectl plugin.

## Why not kube-score or polaris?

Those are great tools — for **linting manifests**. `kubectl gonogo` grades
the **live cluster state**, which is what actually pages you:

- **Drift**: the YAML in git had 3 replicas; someone `kubectl scale`d it to 1
  during an incident and never scaled it back. Linters can't see that.
  `audit` exists exactly for this.
- **Related objects**: a Deployment can be individually perfect and still be
  one node drain away from an outage because nobody created the PDB, or the
  HPA targets a deployment that was renamed. gonogo cross-checks the
  Deployment against the HPAs, PDBs, and ServiceAccounts that actually exist
  in the namespace.
- **A binary verdict**: not a score out of 100 — a GO/NO-GO release gate with
  CI-friendly exit codes.

Use a manifest linter in code review, `gonogo gate` in the release pipeline,
and `gonogo audit` on a schedule.

## Install

**krew**

```bash
kubectl krew install gonogo
```

**Homebrew**

```bash
brew install akhila14/kubectl-gonogo/kubectl-gonogo
```

**go install**

```bash
go install github.com/akhila14/kubectl-gonogo/cmd/kubectl-gonogo@latest
```

**Raw binary**

Download the archive for your platform from the
[latest release](https://github.com/akhila14/kubectl-gonogo/releases/latest),
extract it, and put `kubectl-gonogo` on your `PATH`.

Any of these gives you both `kubectl-gonogo` and — because kubectl discovers
plugins by binary name — `kubectl gonogo`.

## Usage

```bash
# Gate one deployment before promoting (uses your current kubeconfig context)
kubectl gonogo gate -n staging deploy/payments-api

# Audit everything already running in a namespace:
# per-deployment scorecards + summary table
kubectl gonogo audit -n prod

# List every check with its ID, severity, and description
kubectl gonogo checks

# Machine-readable output
kubectl gonogo audit -n prod -o json
kubectl gonogo gate -n prod deploy/payments-api -o yaml

# Skip checks, or run only specific ones
kubectl gonogo gate -n prod deploy/payments-api --skip hpa-missing,priorityclass-missing
kubectl gonogo gate -n prod deploy/payments-api --only probes-liveness,probes-readiness

# Make warnings block the verdict too
kubectl gonogo gate -n prod deploy/payments-api --min-severity=warn

# Tune thresholds / disable checks via config file (see gonogo.example.yaml)
kubectl gonogo gate -n prod deploy/payments-api --config gonogo.yaml
```

All the standard kubectl connection flags work: `--context`, `--kubeconfig`,
`-n/--namespace`, and the `KUBECONFIG` environment variable.

## Try it locally

[examples/demo.yaml](examples/demo.yaml) ships a healthy deployment and the
deployment every cluster has one of, ready for a [kind](https://kind.sigs.k8s.io/)
cluster:

```bash
kind create cluster
kubectl apply -f examples/demo.yaml
kubectl gonogo gate  -n gonogo-demo deploy/payments-api     # GO, exit 0
kubectl gonogo gate  -n gonogo-demo deploy/legacy-checkout  # NO-GO, exit 1
kubectl gonogo audit -n gonogo-demo                         # AT RISK report, exit 0

# Watch the audit catch drift:
kubectl -n gonogo-demo delete pdb payments-api
kubectl gonogo audit -n gonogo-demo deploy/payments-api     # now AT RISK
```

## CI release gate

`--ci` turns off colors and emoji; the exit code carries the verdict
(`0` GO, `1` NO-GO, `2` connection or usage error).

**GitHub Actions**

```yaml
- name: Production readiness gate
  run: |
    kubectl krew install gonogo
    kubectl gonogo gate --ci -n prod deploy/payments-api
```

**Plain shell**

```bash
if ! kubectl gonogo gate --ci -n prod deploy/payments-api; then
  echo "NO-GO: fix the blocking issues before shipping" >&2
  exit 1
fi
```

**Scheduled audit** (report, never blocks — exit code is 0 unless the audit
itself fails):

```yaml
- name: Nightly production readiness audit
  run: kubectl gonogo audit --ci -n prod -o json > audit.json
```

## The checks

Severity **FAIL** blocks a GO verdict (and marks the audit AT RISK).
Severity **WARN** is reported but only blocks with `--min-severity=warn`.
Run `kubectl gonogo checks` for this list from the binary itself.

| ID | Severity | What it catches |
|---|---|---|
| `probes-liveness` | FAIL | A container without a liveness probe — hung processes are never restarted. |
| `probes-readiness` | FAIL | A container without a readiness probe — traffic hits unready pods, 5xx on deploy. |
| `resources-requests` | FAIL | Missing CPU/memory requests — unschedulable-in-practice pods, first evicted. |
| `resources-limits` | FAIL | Missing memory limit (missing CPU limit is warn-only — throttling debate acknowledged). |
| `replicas-single` | FAIL | Fewer than 2 guaranteed replicas (via `spec.replicas`, or HPA `minReplicas`). |
| `image-latest-tag` | FAIL | `:latest` or untagged images — unrollbackable, drift-prone. |
| `pdb-missing` | FAIL | No PodDisruptionBudget selects the pods — node drains can take out every replica. |
| `pdb-impossible` | FAIL | A PDB that never permits eviction (`minAvailable` >= replicas, or `maxUnavailable: 0`) — blocks cluster upgrades. |
| `probes-startup` | WARN | No startup probe — slow starters get liveness-killed while booting. |
| `topology-spread` | WARN | No topologySpreadConstraints and no pod anti-affinity — all replicas on one node/AZ. |
| `hpa-missing` | WARN | No HPA targets the deployment — manual scaling during the spike. |
| `hpa-conflict` | WARN | HPA present **and** `spec.replicas` set — GitOps syncs fight the autoscaler. |
| `security-run-as-nonroot` | WARN | Containers not enforced to run as non-root. |
| `security-readonly-rootfs` | WARN | Writable root filesystem. |
| `strategy-rolling` | WARN | `Recreate` strategy, or `maxUnavailable` that allows 100% of replicas down. |
| `priorityclass-missing` | WARN | No `priorityClassName` — evicted before less important workloads. |
| `image-pull-policy` | WARN | `Always` on a digest-pinned image (wasteful), or `Never` on a multi-node cluster (crash-loops). |
| `sa-default` | WARN | Pods run as the `default` ServiceAccount with the API token auto-mounted. |

## RBAC

`kubectl gonogo` is strictly **read-only**: it only ever issues `get` and
`list` requests, and it never talks to anything but your cluster's API server
(no telemetry, no external services). A minimal ClusterRole:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: gonogo-readonly
rules:
  - apiGroups: ["apps"]
    resources: ["deployments"]
    verbs: ["get", "list"]
  - apiGroups: ["autoscaling"]
    resources: ["horizontalpodautoscalers"]
    verbs: ["get", "list"]
  - apiGroups: ["policy"]
    resources: ["poddisruptionbudgets"]
    verbs: ["get", "list"]
  - apiGroups: [""]
    resources: ["serviceaccounts"]
    verbs: ["get", "list"]
  # Optional: only used by the image-pull-policy check to detect multi-node
  # clusters. Without it, that aspect of the check is skipped gracefully.
  - apiGroups: [""]
    resources: ["nodes"]
    verbs: ["list"]
```

## Configuration file

Disable checks or tune thresholds with `--config gonogo.yaml`
(see [gonogo.example.yaml](gonogo.example.yaml)):

```yaml
checks:
  hpa-missing:
    enabled: false
thresholds:
  minReplicas: 3
```

## Contributing

Adding a check is one small file plus a table-driven test — see
[CONTRIBUTING.md](CONTRIBUTING.md) for the 5-step guide.

## License

[MIT](LICENSE)
