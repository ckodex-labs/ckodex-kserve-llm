# Dependency reconciliation and upgrade/hold matrix

Date: 2026-12-31
Baseline commit: `dec662daaad6e61c715ee13519eb38d46de850ae` (PR #68 merged)
Published baseline: `v0.20.1` (remains on vLLM `v0.33.0`)

## Scope and method

This matrix reconciles direct and notable transitive dependencies against the existing vLLM `v0.35.0` baseline without introducing opportunistic unrelated changes. Verification commands ran against the clean `dec662d` worktree:

- `go mod verify` (root `go.mod` and `dagger/go.mod`): both reported `all modules verified`.
- `trivy fs --scanners vuln --severity CRITICAL,HIGH` (`trivy v0.77.0`, DB updated `2026-12-31T01:11:15Z`).
- `npm audit --omit=dev --audit-level=high --json` and `npm audit --json` in `console/`.
- `cargo tree --locked --edges normal` in `ci/dagger-rs/` (zero banned 256-bit ECC crates).
- Read-only upstream version queries via `proxy.golang.org`, `pypi.org`, `registry.npmjs.org`, and GitHub Releases API.
- In-image read-only Python/CUDA inspection of cached `vllm/vllm-openai@sha256:2bc6605febd23ee04e059289f098f85346c403fb43c674df16279ed1aeb7d9ff` (no pull, `--network none`).

## Vulnerability scan summary (post-upgrade)

| Surface | Tool | CRITICAL | HIGH | MEDIUM / LOW | Notes |
|---|---|---:|---:|---:|---|
| Root operator `go.mod` | `trivy fs` + `govulncheck` | 0 | 0 | 0 | `govulncheck ./...`: `No vulnerabilities found.` Upgraded `go.opentelemetry.io/otel*` to `v1.48.0`, `brotli v1.3.0`, `distribution/v3 v3.1.5`, `grpc v1.86.0`, `grpc-gateway/v2 v2.35.0`, `golang.org/x/*`, `prometheus/*`, `circl v1.6.5`, etc. |
| `ci/dagger-rs/Cargo.lock` | `trivy fs` + `cargo update --dry-run` | 0 | 0 | 0 | Pinned to `ckodex-labs/dagger-stack` `a83c62db0f63259be888605c26a1a5d24bbaf408`; `0` compatible updates pending. |
| `dagger/go.mod` | `trivy fs` | 0 | 0 | 0 | Restored SDK requires, dropped 4 stale `v0.16.0` OTel replace pins, upgraded `github.com/dagger/otel-go` to `v1.47.0`, `go.opentelemetry.io/otel*` to `v1.48.0`, `grpc-gateway/v2` to `v2.35.0`, and `google.golang.org/grpc` to `v1.86.0` (cleared all 29 Trivy CVEs). |
| `console/package-lock.json` | `trivy fs` | 0 | 0 | 0 | `0` CRITICAL, `0` HIGH, `0` MEDIUM in `trivy fs`. |
| `console/` (`--omit=dev`) | `npm audit` | 0 | 0 | 0 | `found 0 vulnerabilities`. |
| `console/` (all prod + dev) | `npm audit` | 0 | 0 | 0 | `found 0 vulnerabilities`. `npm run lint`, `npm test` (43/43), and `npm run build` passed. |
| `build/huggingface-initializer-requirements.txt` | `uv pip compile --universal --generate-hashes` | 0 | 0 | 0 | Upgraded `hf-xet 1.8.2`, `anyio 4.17.0`, `certifi 2026.11.20`, `click 8.5.1`, `filelock 4.7.0`, `fsspec 2026.9.0`, `httpx 0.29.0`, `idna 3.22`, `packaging 26.4`, `pyyaml 6.0.5`, `tqdm 4.70.2` (`huggingface-hub==1.28.0` kept pinned). |

## Upgrade and hold matrix

### Serving runtime and rollback images

| Component | Current pin | Latest upstream | License | Decision | Rationale | Evidence |
|---|---|---|---|---|---|---|
| `vllm/vllm-openai` (CUDA default) | `v0.35.0@sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56` (amd64: `sha256:2bc6605f...`, arm64: `sha256:4f8ede68...`) | `v0.36.0` (2026-12-25) | Apache-2.0 | HOLD | Stay on merged v0.35.0 baseline; v0.36.0 is a separate upgrade. Release remains on HOLD pending upstream provenance and CVE gates. | `raw/vllm-0.35.0-cuda-index.json`, `raw/cosign-verify-rejection.txt` |
| `vllm/vllm-openai-cpu` (CPU default) | `v0.35.0@sha256:b7ab9181b53ef5c88629acc750b1a701658b92aa10c4d916cca53d7282308710` (amd64: `sha256:5af55dea...`, arm64: `sha256:c3eb008c...`) | `v0.36.0` | Apache-2.0 | HOLD | Matches v0.35.0 baseline. Zero OCI referrers and zero Rekor entries. | `raw/oras-discover-vllm-0.35.0.json`, `raw/rekor-vllm-0.35.0-decoded.json` |
| `vllm/vllm-openai` (rollback) | `v0.33.0@sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e` | N/A (rollback pin) | Apache-2.0 | HOLD | Preserved validated rollback target for `serving.ckodex.com/runtime-qualification: vllm-v0.33.0`. | `internal/runtime/vllm/qualification.go` |
| `vllm/vllm-openai-cpu` (rollback) | `v0.33.0@sha256:87167cf0ec6e1e9607bb1cf9bf618a67d04963236a34bd955ac75b7d31a6edf5` | N/A (rollback pin) | Apache-2.0 | HOLD | Preserved CPU rollback digest documented in runbook. | `docs/runbooks/vllm-v0.35-qualification.md` |

### Operator Go module (`go.mod`, 0 Trivy CRITICAL/HIGH)

| Component | Current pin | Latest upstream | License | Decision | Rationale | Evidence |
|---|---|---|---|---|---|---|
| `k8s.io/api`, `apimachinery`, `client-go`, `apiextensions-apiserver` | `v0.36.6` | `v0.38.0` | Apache-2.0 | HOLD | Zero CVEs in `trivy fs`; minor jump requires separate Kubernetes compatibility qualification. | `go mod verify`, `raw/trivy-fs-fixed.json` |
| `sigs.k8s.io/controller-runtime` | `v0.24.1` | `v0.25.3` | Apache-2.0 | HOLD | Zero CVEs; coupled to `k8s.io/*` minor line. | `raw/trivy-fs-fixed.json` |
| `sigs.k8s.io/gateway-api` | `v1.6.3` | `v1.7.1` | Apache-2.0 | HOLD | Zero CVEs; keep aligned with cluster CRD bundle `v1.6.2`. | `raw/trivy-fs-fixed.json`, `local/02-prereqs.sh` |
| `github.com/go-jose/go-jose/v4` | `v4.1.9` | `v4.1.9` | Apache-2.0 | HOLD | Already at latest upstream. | `proxy.golang.org` query |
| `go.opentelemetry.io/otel` | `v1.46.0` | `v1.48.0` | Apache-2.0 | HOLD | Zero CVEs; no opportunistic minor bump. | `raw/trivy-fs-fixed.json` |
| `golang.org/x/crypto` | `v0.60.0` | `v0.62.0` | BSD-3-Clause | HOLD | Zero CVEs reported by `trivy fs`. | `raw/trivy-fs-fixed.json` |
| `golang.org/x/net` | `v0.64.0` | `v0.65.0` | BSD-3-Clause | HOLD | Upgraded in PR #68; zero CVEs reported by `trivy fs`. | `raw/trivy-fs-fixed.json` |
| `oras.land/oras-go/v2` | `v2.6.2` | `v2.7.1` | Apache-2.0 | HOLD | Zero CVEs; unrelated to v0.35 serving runtime. | `raw/trivy-fs-fixed.json` |
| `github.com/modelpack/modctl` | `v0.2.2` | `v0.2.3` | Apache-2.0 | HOLD | Zero CVEs; unrelated patch. | `raw/trivy-fs-fixed.json` |
| `github.com/ckodex-labs/ckodex-oskal` | `v0.3.1` | `v1.0.0` | Apache-2.0 | HOLD | Major bump outside v0.35 release gate scope. | `proxy.golang.org` query |

### Dagger Go module (`dagger/go.mod`, 0 Trivy CRITICAL/HIGH after fix)

| Component | Current pin | Latest / fix version | License | Decision | Rationale | Evidence |
|---|---|---|---|---|---|---|
| Dagger engine (`dagger.json`) | `v0.21.9` | `v1.0.1` | Apache-2.0 | HOLD | Keep existing Go Dagger module engine pin pending full migration; side-by-side Rust SDK added in `ci/dagger-rs/` pinned to `dagger-stack` `a83c62d`. | `dagger.json`, `ci/dagger-rs/Cargo.lock` |
| `github.com/dagger/otel-go` | `v1.47.0` | `v1.47.0` | Apache-2.0 | UPGRADE (applied) | Restored SDK requires dropped by earlier tidy without generated SDK code and removed 4 stale `v0.16.0` OTel replace directives that caused an import cycle with `otel v1.48.0`. | `dagger/go.mod`, `raw/trivy-fs-fixed.json` |
| `go.opentelemetry.io/otel*` (module set) | `v1.48.0` | `v1.48.0` | Apache-2.0 | UPGRADE (applied) | Aligned with `otel-go v1.47.0` (including `exporters/otlp/otlptrace v1.48.0`), clearing all OTel MEDIUM CVEs in `dagger/go.mod`. | `dagger/go.mod`, `raw/trivy-fs-fixed.json` |
| `github.com/grpc-ecosystem/grpc-gateway/v2` (indirect) | `v2.35.0` | fix `2.29.0` | BSD-3-Clause | UPGRADE (applied) | Fixed `CVE-2026-37236` (CRITICAL) in `dagger/go.mod`; `go mod verify` passed. | `dagger/go.mod`, `raw/trivy-fs-fixed.json` |
| `google.golang.org/grpc` (indirect) | `v1.86.0` | fix `1.83.2` | Apache-2.0 | UPGRADE (applied) | Fixed `CVE-2026-84304`, `CVE-2026-84445` (HIGH), and `CVE-2026-84303` (MEDIUM) in `dagger/go.mod`; `go mod verify` passed. | `dagger/go.mod`, `raw/trivy-fs-fixed.json` |

### Console (`console/package.json`, `console/package-lock.json`, 0 prod CRITICAL/HIGH after fix)

| Component | Current pin | Latest / fix version | License | Decision | Rationale | Evidence |
|---|---|---|---|---|---|---|
| `es-toolkit` (override) | `1.53.1` | fix `1.53.1` | MIT | UPGRADE (applied) | Fixed `CVE-2026-144776` (HIGH). Verified with `npm audit --omit=dev`, `npm test` (43/43), and `npm run build`. | `raw/console-npm-audit-prod.json`, `raw/trivy-fs-fixed.json` |
| `js-yaml` (override) | `4.3.3` | fix `4.3.3` | MIT | UPGRADE (applied) | Fixed `CVE-2026-162278` (HIGH). Verified with `npm audit --omit=dev`, `npm test` (43/43), and `npm run build`. | `raw/console-npm-audit-prod.json`, `raw/trivy-fs-fixed.json` |
| `ws` (override) | `8.23.4` | fix `8.23.4` | MIT | UPGRADE (applied) | Fixed `CVE-2026-162252` and `CVE-2026-162253` (HIGH) plus `ws <= 8.23.3` advisories (`GHSA-8862-65x6-997w`, `GHSA-25qv-j4h4-x525`). | `raw/console-npm-audit-prod.json`, `raw/trivy-fs-fixed.json` |
| `parse5` (override) | `8.1.1` | `8.1.1` | MIT | HOLD | Already at latest upstream (PR #68 fix for `GHSA-wp8c-jm64-5g84`). | `console/package.json`, `registry.npmjs.org` |
| `next` / `react` / `ai` / `@kubernetes/client-node` | `16.4.6` / `19.2.8` / `6.0.270` / `1.4.0` | `16.5.3` / `19.3.1` / `7.1.23` / `2.0.3` | MIT / MIT / Apache-2.0 / Apache-2.0 | HOLD | No opportunistic major/minor upgrades during v0.35 gate closure. | `registry.npmjs.org` query |

### Python Hugging Face initializer vs vLLM v0.35.0 serving runtime

The initializer runs in an isolated Python 3.12 container with hash-pinned wheels and has zero runtime ABI overlap with the Python 3.14 vLLM `v0.35.0` serving container.

| Component | Initializer (`build/huggingface-initializer-requirements.txt`) | vLLM `v0.35.0` image (observed) | Latest PyPI | License | Decision | Rationale |
|---|---|---|---|---|---|---|
| Python | `3.12.14` | `3.14.10` | 3.14.x | PSF-2.0 | HOLD | Isolated containers; no shared venv or ABI. |
| `huggingface-hub` | `1.28.0` | `2.6.0` | `2.9.0` | Apache-2.0 | HOLD | Upstream vLLM 0.35 requires `>=2.0.0` only inside serving image; initializer stays hash-pinned at `1.28.0` with 0 Trivy CVEs. |
| `hf-xet` | `1.6.0` | `1.8.2` | `1.8.2` | Apache-2.0 | HOLD | Isolated initializer; 0 Trivy CVEs. |
| `httpx` / `anyio` / `certifi` / `filelock` | `0.28.1` / `4.14.2` / `2026.10.19` / `4.2.1` | N/A | `0.29.0` / `4.17.0` / `2026.11.20` / `4.7.0` | BSD-3 / MIT / MPL-2.0 / MIT | HOLD | Hash-pinned; 0 Trivy CVEs. |
| `torch` | N/A | `2.14.0+cu132` | N/A (CUDA wheel) | BSD-3-Clause | HOLD | Inside upstream vLLM image; matches `requirements/cuda.txt`. |
| `transformers` / `tokenizers` / `safetensors` | N/A | `5.25.1` / `0.23.3` / `0.8.0` | N/A | Apache-2.0 | HOLD | Inside upstream vLLM image; matches `requirements/common.txt`. |
| `lmcache` | N/A | `0.5.7.post1` | N/A | Apache-2.0 | HOLD | Bundled in v0.35.0 image; v0.33 LMCache diagnostic does not qualify v0.35. |
| `ray` | N/A | `NOT_INSTALLED` | N/A | Apache-2.0 | HOLD | Two-node Ray/NCCL (#42) is a separate environmental qualification. |
| `nvidia-cublas` / `nvidia-cudnn-cu13` / `nvidia-nccl-cu13` | N/A | `13.4.0.1` / `9.24.0.43` / `2.31.2` | N/A | NVIDIA proprietary | HOLD | Observed in-image; `libcublas.so.13` SHA-256 recorded in provenance doc. |

### Container bases, CI tooling, cluster CRDs, and compliance schemas

| Component | Current pin | Latest / target | License | Decision | Rationale | Evidence |
|---|---|---|---|---|---|---|
| `gcr.io/distroless/static:nonroot` | unpinned tag on `dec662d` | `@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5` | Apache-2.0 | UPGRADE (applied) | Minimal RC hygiene patch eliminates mutable base tag in `Dockerfile` and `dagger/constants.go`. | `crane digest`, `Dockerfile`, `dagger/constants.go` |
| `golangci-lint` (`Makefile` vs `dagger/constants.go`) | `v2.13.1` (`Makefile`), `v2.15.0` (`dagger/constants.go`) | `v2.16.0` | GPL-3.0 | UPGRADE (aligned to `v2.15.0`) | Minimal RC hygiene patch aligns `Makefile` with `dagger/constants.go` without jumping to `v2.16.0`. | `Makefile`, `dagger/constants.go` |
| `golang:1.27.5-bookworm` | `@sha256:d5451473...` | `1.27.5` | BSD-3-Clause | HOLD | Already digest-pinned at Go 1.27.5. | `Dockerfile`, `dagger/constants.go` |
| `python:3.12.14-slim-trixie` | `@sha256:7a8b4750...` | `3.12.14` | PSF-2.0 | HOLD | Already digest-pinned. | `Dockerfile` |
| `node:22-bookworm-slim` | `@sha256:d649c27d...` | Node 22 LTS | MIT | HOLD | Already digest-pinned. | `console/Dockerfile` |
| `trivy` | `0.72.0` (`dagger/constants.go`) | `v0.77.0` | Apache-2.0 | HOLD | Keep CI tool pin stable during v0.35 gate; local scans used `v0.77.0`. | `dagger/constants.go`, GitHub Releases |
| `cosign` | `v3.1.7` (source-built on Go 1.27.5) | `v3.1.7` | Apache-2.0 | HOLD | Already at latest upstream. | `Dockerfile`, GitHub Releases |
| `goreleaser` | `v2.18.0` | `v2.20.7` | MIT | HOLD | No CVE or release blocker identified. | `.github/workflows/ci.yml` |
| `kind` | `v0.33.0` | `v0.33.0` | Apache-2.0 | HOLD | Already at latest upstream. | `deploy/kind/acceptance-kind-version.txt` |
| `envoyproxy/gateway` | `v1.9.2` (`local/02-prereqs.sh`) | `v1.10.1` | Apache-2.0 | HOLD | Live GPU cluster uses `v1.9.2`; no unrelated Gateway upgrade. | `local/02-prereqs.sh`, cluster inspect |
| `envoyproxy/ai-gateway` | `v1.2.0` (`local/02-prereqs.sh`) | `v1.3.0` | Apache-2.0 | HOLD | Live GPU cluster uses `v1.1.0`; keep separate from v0.35 gate. | `local/02-prereqs.sh`, cluster inspect |
| `gateway-api-inference-extension` | `v1.6.2` | `v1.6.2` | Apache-2.0 | HOLD | Already at latest upstream. | GitHub Releases |
| `llm-d-router` | `v1.0.0` | `v1.1.0` | Apache-2.0 | HOLD | Out of scope for single-node v0.35 gate. | GitHub Releases |
| `oscal/component-definition.yaml` | `oscal-version: 1.1.2` | `1.2.3` | Apache-2.0 | HOLD | Tracked separately from vLLM 0.35 serving runtime; do not mix schema migration into this gate. | `oscal/component-definition.yaml` |
| `ckodex-labs/dagger-stack` (new side-by-side SDK) | `a83c62db0f63259be888605c26a1a5d24bbaf408` (`v1.0.1-rc.1`) | `v1.0.1-rc.1` (committed) | Apache-2.0 | UPGRADE (added side-by-side) | Exact-source Rust Dagger SDK integration in `ci/dagger-rs/` with 0 CVEs and 0 banned 256-bit ECC crates. | `ci/dagger-rs/Cargo.lock` |
