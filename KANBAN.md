# Komposition Development Kanban

## Project Vision

Kubernetes operator enabling platform teams to create reusable infrastructure
templates (e.g. `apiVersion: mycompany.com/v1 kind: Database`) without heavy
Helm or GitOps. Gatekeeper-inspired CRD shape with pluggable template engines
(CUE, GoTemplate, Jsonnet, etc.) to generate Kubernetes resources.

**Repo:** `github.com/infinity-blackhole/komposition`
**Domain:** `komposition.io`
**Stack:** Go 1.23, Kubebuilder v4, controller-runtime v0.20.2
**Standards:** AGENTS.md, conventional commits, signed commits, ghstack, CoC

---

## 🔴 Critical / Blocked

| ID | Task | Notes |
|----|------|-------|
| (none) | — | — |

## 🟡 In Progress

| ID | Task | Notes |
|----|------|-------|
| I-02 | Multi-engine smoke test on rancher-desktop | Deploy and verify CUE + Jsonnet engines alongside GoTemplate |

## 🟢 Ready / Next Up

| ID | Task | Notes |
|----|------|-------|
| R-06 | Metrics: reconcile success/failure counters | Extend beyond default controller-runtime metrics |
| R-07 | Add Composition status subresource with detailed per-resource status | Currently only tracks applied resources list |
| R-08 | Garbage collection for orphaned resources | When template removes a resource, GC it from the cluster |
| R-09 | Support for cross-namespace resource generation | Currently rejects resources in different namespace |

## 🔵 Backlog / Future

| ID | Task | Notes |
|----|------|-------|
| B-01 | Support for CEL-based parameter validation at reconcile time | Gatekeeper-style constraint validation |
| B-02 | CompositionSet CRD for batch operations | Manage multiple Compositions as a unit |
| B-03 | OCI-based template distribution | Pull templates from OCI registries |
| B-04 | Webhook for template dry-run | Validate templates without applying |
| B-05 | CLI tool (`komposition` binary) | Local template rendering without cluster |
| B-06 | Support for `text/template` functions (sprig, custom) | Extend template function library |
| B-07 | Admission policy integration | Work with OPA/Gatekeeper for policy-gated compositions |
| B-08 | Multi-tenant namespace isolation | RBAC per CompositionTemplate |

## ✅ Done

| ID | Task | Notes |
|----|------|-------|
| D-01 | Scaffold Kubebuilder v4 project | `CompositionTemplate` CRD + controller |
| D-02 | GoTemplate engine with text/template | Basic rendering with `.Name`, `.Namespace`, `.Labels`, `.Annotations`, `.TemplateKind` |
| D-03 | Server-side apply with field ownership | `komposition-controller` field owner |
| D-04 | Owner references on rendered resources | Cascade delete from CompositionTemplate |
| D-05 | Status subresource with conditions | `Ready` condition, `ObservedGeneration`, applied resources list |
| D-06 | Unit tests with envtest | Single test: create CompositionTemplate, verify ConfigMap rendered |
| D-07 | E2e test scaffold | Controller health + metrics endpoint checks |
| D-08 | Nix flake with devenv | Go, kubebuilder, git, shell, shikanime-studio modules |
| D-09 | CI/CD workflows | Integration (nix), release, cleanup, triage, commands |
| D-10 | RBAC configuration | Manager role with wildcard resource access |
| D-11 | Kustomize deployment config | Standard kubebuilder layout with metrics |
| D-12 | AGENTS.md | Org-standard project documentation |
| D-13 | CUE template engine | `cuelang.org/go` with `#Data` definition injection |
| D-14 | Jsonnet template engine | `github.com/google/go-jsonnet` with `std.extVar` injection |
| D-15 | Pluggable engine registry | `engine.Registry` with `Get(name)` interface |
| D-16 | CRD schema consistency | Confirmed `resources` field consistent across types/CRD/controller |
| D-17 | Initial rancher-desktop deployment | Smoke test passed: GoTemplate → ConfigMap |
| D-18 | Template-facing CRD generation | Controller creates CRDs from `spec.crd` (e.g. `databases.komposition.io`) |
| D-19 | Validation webhook | Validates kind, engine, resources, schema size, built-in kind conflicts |
| D-20 | Helm chart | Chart.yaml, values.yaml, CRD, RBAC, deployment templates |
| D-21 | Metrics/observability | Reconcile total/duration/errors counters, resources applied histogram |
| D-22 | Per-resource status | ResourceApplied condition, hash, timestamps, error tracking |
| D-23 | Garbage collection | Delete orphaned resources when template changes |
| D-24 | v1beta1 conversion | v1beta1 API version, deepcopy, scheme registration |

---

## Deployment Plan (rancher-desktop)

1. Switch kubectl context to `rancher-desktop`
2. Build Go binary: `make build`
3. Build Docker image: `make docker-build IMG=komposition:local`
4. Load image into rancher-desktop: `docker save komposition:local | nerdctl -n k8s.io load`
5. Install CRDs: `make install`
6. Deploy controller: `make deploy IMG=komposition:local`
7. Apply sample: `kubectl apply -k config/samples/`
8. Verify: Check ConfigMap created, CompositionTemplate status Ready
