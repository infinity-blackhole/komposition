# Komposition

Kubernetes operator for applying templated groups of Kubernetes resources from
a single custom resource. Gatekeeper-inspired CRD shape with pluggable template
engines (CUE, GoTemplate, Jsonnet, etc.) to generate Kubernetes resources.

**Language:** Go 1.23
**Framework:** Kubebuilder v4, controller-runtime v0.20.2
**Domain:** `komposition.io`
**Repo:** `github.com/infinity-blackhole/komposition`

## Structure

```
cmd/                          # Entrypoint (manager binary)
  main.go                     # Manager setup, controller registration
api/v1alpha1/                 # CRD types
  compositiontemplate_types.go
  zz_generated.deepcopy.go
internal/controller/          # Reconciliation logic
  compositiontemplate_controller.go
  compositiontemplate_controller_test.go
  suite_test.go
config/crd/bases/             # Generated CRD YAML
config/samples/               # Example resources (kustomize)
config/default/               # Deployment kustomization
config/rbac/                  # RBAC roles/clusterroles
hack/                         # Build scripts & boilerplate
  boilerplate.go.txt
test/e2e/                     # End-to-end tests
vendor/                       # Vendored Go dependencies
flake.nix                     # Nix development environment
Makefile                      # Build, test, deploy targets
Dockerfile                    # Multi-stage build (GCR mirrors)
PROJECT                       # Kubebuilder project config
```

## Commit Style

- Conventional commits: `feat`, `fix`, `chore`, `refactor`, `docs`, `ci`, `perf`
- Imperative mood, no trailing periods
- Body wrapped at 80 columns
- GPG-sign all commits (ed25519 key: `F702AA3827B641B52D6C3469522B3C77D81A6366`)

## Stack

- 1 commit == 1 PR via ghstack
- Amend + `ghstack` to resubmit
- `ghstack land` on head PR to land the entire stack
- Never `gh pr merge` (creates poisoned commits)
- Never force-push ghstack branches

## Protect `main`

- Require 1 approving review
- Require linear history (no merge commits)
- Require signed commits
- Squash+rebase merge only

## Build & Test

```bash
export PATH="/opt/local/bin:$HOME/.rd/bin:$HOME/bin:$PATH"

# Generate code + manifests
make generate manifests

# Build binary
make build

# Run unit tests (requires envtest binaries)
make setup-envtest
make test

# Build Docker image (uses GCR mirrors)
make docker-build IMG=komposition:local

# Install CRDs into cluster
make install

# Deploy controller
make deploy IMG=komposition:local

# Run e2e tests (requires kind cluster)
make test-e2e
```

## Template Engines

Engines are selected per-resource via `spec.resources[].engine`:

| Engine | Status | Package |
|--------|--------|---------|
| GoTemplate | ✅ Implemented | `text/template` |
| CUE | 🟡 Planned | `cuelang.org/go` |
| Jsonnet | 🟡 Planned | `github.com/google/go-jsonnet` |

## CRD Group

- Group: `templates.komposition.io`
- Version: `v1alpha1`
- Kind: `CompositionTemplate` (namespaced)

## Deployment Targets

- **dev:** rancher-desktop (k3s v1.36.1, context `rancher-desktop`)
- **prod:** RKE2 cluster (context `nishir-k8s-operator.taila659a.ts.net`)
