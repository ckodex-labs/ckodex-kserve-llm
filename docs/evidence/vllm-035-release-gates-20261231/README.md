# vLLM v0.35.0 release gate evidence package (`dec662d`)

Date: 2026-12-31
Target operator commit: `dec662daaad6e61c715ee13519eb38d46de850ae` (PR #68 merged)
Published release baseline: `v0.20.1` (still defaults to vLLM `v0.33.0`)
Release recommendation: **HOLD**
Execution verdict: **BLOCKED**

Do not promote a new release defaulting to upstream `vllm/vllm-openai:v0.35.0` until the four blocking gates below are closed.

## Gate-by-gate disposition

| Gate | Requirement | Disposition | Key evidence |
|---|---|---|---|
| 1 | Recover Linux GPU/Gateway evidence, hardware/driver, digests, and eligibility | VERIFIED | `linux-dev` (`<home-lan-gpu-host>`): RTX 3500 Ada (`12282 MiB`, `sm_89`), Driver `580.196.07` (CUDA 13.0), Toolkit `1.20.1`, Docker `29.9.3`, local model hashes, Nightly `52953841551` (5 passed, 2 skipped). |
| 2 | Dependency reconciliation and transitive upgrades | VERIFIED (0 repo vulns) | `trivy fs` reports `0` CRITICAL/HIGH/MEDIUM across `go.mod`, `dagger/go.mod`, `ci/dagger-rs/Cargo.lock`, and `console/package-lock.json`. `govulncheck ./...` reports `No vulnerabilities found.` (fixed `GO-2026-6974`, `GO-2026-6975`, `GO-2026-6888`, `GO-2026-6778` via OTel `v1.48.0`, `brotli v1.3.0`, `distribution/v3 v3.1.5`). Both `npm audit --omit=dev` and `npm audit` (all prod + dev) report `found 0 vulnerabilities`; `npm run lint`, `npm test` (43/43), and `npm run build` passed. Python initializer hashed transitives upgraded with `uv pip compile --universal --generate-hashes`. See [dependency-reconciliation.md](dependency-reconciliation.md). |
| 3 | Serving-image provenance and SBOM | HOLD | Zero upstream signatures, zero OCI referrers, zero GitHub attestations, zero upstream SBOM. Two Rekor entries on `sha256:626d4b15...` belong to unrelated repo `ops-forgeai/ragaas` (rejected). Syft CycloneDX 1.7 SBOM (`18,046` components) scored `64.6/100` Grade `D` (`NON-COMPLIANT`), with `28` fixed CRITICAL/HIGH (`1` CRITICAL, `27` HIGH) and `31` total (`2` CRITICAL, `29` HIGH). See [serving-image-provenance-sbom.md](serving-image-provenance-sbom.md). |
| 4 | Isolated native Linux GPU qualification through authenticated Gateway | HOLD | Ordinary CR reconciled to `vllm/vllm-openai:v0.35.0@sha256:626d4b15...` with zero `GRPCRoute`, Guaranteed QoS enforced, and `1,565 MiB` GPU VRAM allocated on Driver `580.196.07`. Gateway streaming, auth refusal, worker-observed cancellation, retirement, capacity reuse, and restart recovery were blocked by `linux-dev`'s `kind-budget-enforcer.service` `4 GiB` cgroup v2 cap. Turnkey runbook provided. See [native-gpu-and-rollback-evidence.md](native-gpu-and-rollback-evidence.md). |
| 5 | Preserve HTTP/SSE, `v0.33.0` rollback, and separate scopes (gRPC, #42, PR #65) | HOLD (live rollback pending) | HTTP/SSE and `v0.33.0` rollback remain intact in code and published `v0.20.1`. gRPC (`inference.GRPCInferenceService:8001` vs `vllm.Inference/GenerateStream`), Issue #42, and PR #65 remain separate. Live `v0.33.0` rollback through Gateway awaits a `>= 8 GiB` cluster run. |
| 6 | Exact-source Rust Dagger SDK integration and revision-bound review | VERIFIED (`LOCAL_DEV_ATTESTATION`) | Added side-by-side `ci/dagger-rs/` pinned to `ckodex-labs/dagger-stack` `a83c62db0f63259be888605c26a1a5d24bbaf408` (`v1.0.1-rc.1`). `cargo test --locked` (4/4), `clippy -D warnings`, 0 banned 256-bit ECC crates, 0 Trivy CVEs. Signed local `ML-DSA-87` + SHA-384 Merkle receipt evaluated `overall: HOLD`. See [rust-dagger-integration.md](rust-dagger-integration.md). |

## Minimal RC hygiene patch (no unrelated upgrades)

Modified on branch `release/vllm-035-gates` based on `dec662d`:

- `Dockerfile` (lines 106, 117) and `dagger/constants.go` (line 8): pinned mutable `gcr.io/distroless/static:nonroot` to `@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5`.
- `Makefile`: aligned `GOLANGCI_LINT_VERSION` from `v2.13.1` to `v2.15.0` (matching `dagger/constants.go`).

## Negative-case dispositions

| Case | Result | Disposition |
|---|---|---|
| Third-party Rekor entries (`ops-forgeai/ragaas`, log indexes `4341712155` and `4368040267`) | Rejected (`matches_upstream_vllm: false`) | Hard provenance blocker (`HOLD`). |
| Operator repository SBOM (`918` components, `55.8/100` Grade `F`) | Kept strictly separate from serving-image SBOM (`18,046` components, `64.6/100` Grade `D`) | Never substituted. |
| Non-upstream serving image substitutes (`-hardened`, `-sovereign-wheel`) | Not used; rejected in `ci/dagger-rs` unit tests | Upstream digest only. |
| Client-only stream disconnect | Rejected in `ci/dagger-rs` unit tests | Worker metrics + logs required. |
| Unqualified gRPC cutover | Rejected in `ci/dagger-rs` unit tests | Separate compatibility gate. |
| Nightly KIND `52953841551` passing 5 tests | Treated as controller recovery only | Does not qualify live GPU inference. |
| Host `kind-budget-enforcer.service` `4 GiB` cgroup cap | Not modified, stopped, or bypassed | Recorded honestly as `HOLD`. |
| Mismatched GPU CPU request/limit (`2` vs `4`) | Rejected live by `vllminferenceservice-v1.kb.io` | Fixed to Guaranteed QoS (`2`/`2`). |
| Stale `CKODEX_RUNTIME_IMAGE` in reused cluster Deployment | Silently overrode `dec662d` default until unset | Documented in runbook. |

## Deliverables in this directory

- [README.md](README.md): this executive release gate dossier.
- [dependency-reconciliation.md](dependency-reconciliation.md): direct/transitive upgrade/hold matrix with pins, licenses, and CVE scans.
- [serving-image-provenance-sbom.md](serving-image-provenance-sbom.md): immutable digests, build commit delta, cosign/ORAS/Rekor verification, in-image runtime versions, and CycloneDX 1.7 SBOM + Trivy findings.
- [native-gpu-and-rollback-evidence.md](native-gpu-and-rollback-evidence.md): hardware/driver/model inventory, live `linux-dev` observations, restoration record, and reproducible `>= 8 GiB` qualification and rollback runbook.
- [rust-dagger-integration.md](rust-dagger-integration.md): side-by-side Rust Dagger SDK integration, negative-case matrix, and CLI receipt summary.
- [gate-inputs.json](gate-inputs.json) and [rust-dagger-release-evidence.json](rust-dagger-release-evidence.json): revision-bound CLI input and signed `LOCAL_DEV_ATTESTATION` (`ML-DSA-87` + SHA-384 Merkle) output.
- [independent-review.md](independent-review.md): fresh-context independent review audit.
- `raw/`: raw manifests, `oras discover`, `cosign` rejections, decoded Rekor certs, `trivy fs`, `npm audit`, `sbom-tools` reports, `serving-sbom-trivy-summary.json`, `vllm-0.36.0-in-image-audit.json`, `colab-l4-vllm-0.36.0-baseline.json`, and `linux-dev-gpu-attempt.txt`.
- `compliance/` (repository root): `ckx-compliance-bom` CycloneDX 1.7 SBOM (`89.3/100` Grade `B`, `ML-DSA-87` signed, `0` errors across Standard, CISA 2026, NTIA, and NIST SSDF, `sbomqs 9.9/10` Grade `A`) and all 5 OSCAL `1.2.3` artifacts (`component-definition.json`, `system-security-plan.json`, `assessment-plan.json`, `sbom-assessment-results.json`, `plan-of-action-and-milestones.json`), verified by `ckx-compliance-bom --check-only --min-score 80`.

## Prioritized path to unblock

1. **Serving-image provenance & CVEs:** Either obtain upstream-signed `vllm-project/vllm` attestations/SBOM and a remediated image free of the `28` fixed CRITICAL/HIGH CVEs (notably `pyjwt 2.7.0` `CVE-2026-102268`), or formally approve a signed internally rebuilt serving image with a documented exception policy for unfixed `orjson 3.13.0` (`CVE-2026-120506`).
2. **Live GPU qualification & `v0.33.0` rollback:** Execute the runbook in [native-gpu-and-rollback-evidence.md](native-gpu-and-rollback-evidence.md) on an authorized Linux GPU cluster with `>= 8 GiB` memory budget.
3. **Separate tracks:** Keep gRPC route alignment, Issue #42 (two-node Ray/NCCL), and PR #65 (redacted KIND crash evidence) separate from this release gate.
4. **Dagger Go migration:** Repo CVEs in `dagger/go.mod` are patched (`0` Trivy CRITICAL/HIGH); plan cutover to `ci/dagger-rs/` when ready.

## Remaining risks

- Unverified upstream `vllm/vllm-openai:v0.35.0` image provenance (`VLLM_BUILD_COMMIT=e16080dbff` is 3 commits ahead of tag `v0.35.0`).
- `28` fixed and `3` unfixed CRITICAL/HIGH CVEs in the serving image, plus `sbom-tools` `NON-COMPLIANT` Grade `D` (`64.6/100`).
- Driver `580.196.07` (CUDA 13.0) satisfies the R580 minor-compatibility floor only; native CUDA 13.2.1 driver (`595.58.03`) and NVFP4 numerical equivalence remain untested.
- `rust-dagger-release-evidence.json` carries `LOCAL_DEV_ATTESTATION` signed with an ephemeral local `ML-DSA-87` key, not production custody/KMS signing.
