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
| C-01 | Add AGENTS.md to repo | Required by org standards. Must document project structure, commit style, stack conventions |
| C-02 | Fix CRD schema mismatch | CRD YAML has `targets` required field but types use `resources`. Controller only handles `GoTemplate` engine |

## 🟡 In Progress

| ID | Task | Notes |
|----|------|-------|
| I-01 | Deploy to rancher-desktop | Build image, load into rancher-desktop, apply CRDs, deploy controller, smoke test |

## 🟢 Ready / Next Up

| ID | Task | Notes |
|----|------|-------|
| R-01 | Implement CUE template engine | Second engine alongside GoTemplate. Use `cuelang.org/go` |
| R-02 | Implement Jsonnet template engine | Use `github.com/google/go-jsonnet` |
| R-03 | Add template-facing CRD generation | Auto-generate CRDs for the kinds declared in `spec.crd.spec.names.kind` |
| R-04 | Add validation webhook | Validate CompositionTemplate on create/update. Reject invalid schemas before reconcile |
| R-05 | Add conversion webhook | Support v1alpha1 → v1beta1 migration path |
| R-06 | Helm chart for distribution | `kubebuilder edit --plugins=helm/v1-alpha` |
| R-07 | Multi-engine e2e tests | Test each engine with real resources in rancher-desktop |
| R-08 | Metrics: reconcile success/failure counters | Extend beyond default controller-runtime metrics |
| R-09 | Add Composition status subresource with detailed per-resource status | Currently only tracks applied resources list |
| R-10 | Garbage collection for orphaned resources | When template removes a resource, GC it from the cluster |
| R-11 | Support for cross-namespace resource generation | Currently rejects resources in different namespace |
| R-12 | Add `spec.targets` or rename to `spec.resources` consistently | Align CRD, types, and controller |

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
