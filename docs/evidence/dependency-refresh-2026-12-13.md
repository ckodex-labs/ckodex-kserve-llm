# Dependency refresh: December 13, 2026

This review branch refreshes source and build inputs. It does not promote an
operator, model runtime, or cluster release. The [maintenance rule](../dependency-freshness.md)
applies to both direct and transitive dependencies. Roll back the batch by
reverting its commit; for a deployed artifact, restore the prior verified digest.

## Updated inputs

- Operator Go module graph, including gRPC, OpenTelemetry, go-jose, cloud
  storage clients, and their transitive updates. ModelPack moved to 0.2.3
  with mpb 8.15.1: mpb 8.16 introduced a second return value on an API used
  by ModelPack. Do not bypass the build break with a replacement fork.
- Console dependency and override pins and the nested lockfile. Tests bind
  the console server to loopback so they do not depend on runner interface
  discovery or listen on non-loopback interfaces.
- Python initializer's hash-locked wheel set for Linux amd64 and arm64.
  Only the verified Python 3.12 wheel hashes for these two build targets
  are admitted. No platform was added and no source build is permitted.
- Go 1.27.5, Node 22.24.0, and Python 3.12.16 container indexes were resolved
  from exact Docker Hub tags and checked for both target architectures.
  The Go builder pin remains aligned between Docker and Dagger.
- Same-major GitHub Actions updates. Static workflow validation does not
  establish hosted releases, signing or artifact promotion.

## Deferred, not waived

All dates below are review targets, not automatic approvals. Operator
maintainers own the dispositions until individually reassigned.

| Surface | Current → candidate | Why held / proof required | Review by |
| --- | --- | --- | --- |
| Kubernetes libraries, controller-runtime and Gateway API | 0.36.4 / 0.24.1 / 1.6.2 → 0.37.4 / 0.25.3 / 1.7.0 | Run API, envtest, CRD generation/parity, Gateway and existing-cluster compatibility together. | 2026-12-20 |
| Dagger engine and generated SDK | 0.21.9 → 0.21.12 | Generated bindings and module lock need regeneration, then Dagger lint, test, build and scan on a qualified engine. | 2026-12-20 |
| ORAS Go | 2.6.2 → 2.7.1 | Exact containment-version regression stopped promotion. Retain the current guard; independently review and requalify the new dependency before changing the expected version. | 2026-12-20 |
| ModelPack progress library | mpb 8.15.1 → 8.17.0 | ModelPack 0.2.3 still uses the one-result API. Wait for a compatible parent or a separately reviewed migration. | 2026-12-20 |
| Hub initializer | huggingface-hub 1.33.0 → 2.7.0 | Major CLI change. Qualify authenticated, pinned-revision Xet downloads and error recovery on both architectures. | 2026-12-27 |
| Console majors | Kubernetes client 1 → 2; AI SDK 6 → 7; ESLint 9 → 10; TypeScript 5 → 7; other majors | Test each compatible group independently. Current Next.js lint configuration requires TypeScript below 6.1. ESLint 9 is out of upstream support and needs priority migration, not a permanent pin. | 2026-12-20 |
| Release artifact evidence | Mature the existing Dagger/Trivy path | SBOM calls still take mutable tags, and initializer publication rebuilds per-platform images after separate scans. Match each shipped child manifest to its own SBOM and scan, and hold if only arm64 changes beneath the same tag and Git revision. No observed wrong-image release is inferred. | 2026-12-20 |
| Deployed inference images and cache connectors | vLLM 0.33.0 default; 0.35.0 opt-in on separate migration branch | Keep the deployed default, GPU/driver, llm-d, and connector contracts stable until HTTPS and cross-node KV acceptance. Transitive packages inside an upstream inference image are not governed by the operator's Go lockfile. | 2026-12-20 |

The npm production audit had no high or critical findings, and reported three
low package entries involving KaTeX and the Mermaid dependency chain. These
are not three independent vulnerability findings. Keep them in the next
review; do not remove Mermaid rendering or bypass the audit.

## Local qualification of code commit `2acfa59`

- Go 1.27.5: `go mod verify` and `go test -p 6 -count=1 ./...` exited
  successfully with the runner's injected trace sampler unset. The default
  invocation does not exercise the control plane or multi-node GPU workloads.
- Twenty envtest tests passed using the repo-pinned Kubernetes 1.36.2 assets.
  The sandbox lacks a default route, so the local test launcher explicitly
  set the API server advertise address to loopback. No checked-in Kubernetes
  flags changed.
- Node 22.24.0: 43 console tests, lint, type checking, production build, eight
  SSR routes plus 404 and health checks, and nine populated-state checks passed.
- Python 3.12.16: the wheel lock resolved and installed offline with
  `--require-hashes` for both target architectures. Native amd64 imports and
  `hf download --help` passed; no native arm64 execution or live Hub download
  was performed.
- GitHub workflow actionlint passed. Full Dagger CI, hosted signing,
  platform image scans, and production or multi-node GPU rollout were not run.
