# Independent release review

Reviewer role: fresh-context read-only `Independent Release Reviewer` subagent (`939ef472-bd53-4f99-9e3e-9b88413af7b3`).
Date: 2026-12-31
Target worktree: `<worktree-root>`
Evidence directory: `docs/evidence/vllm-035-release-gates-20261231/`
Reviewer verdict: `APPROVED_AS_HOLD_PACKAGE`

## Scope

Independent read-only release review of the vLLM `v0.35.0` release-gate closure package. No files were modified by the reviewer.

## Findings

### Blocking

None. No fabricated evidence, provenance bypass, simulated GPU pass, banned cryptography, leaked secret, or opportunistic unrelated dependency upgrade was found.

### Non-blocking

1. **Function length in `ci/dagger-rs/src/receipt.rs`:** `build_local_evidence_receipt` spanned lines 73-127 (55 lines), over the 50-line limit in `AGENTS.md`. All `.rs` files were under the 500-line file limit (`src/constants.rs` 50, `src/lib.rs` 24, `src/main.rs` 58, `src/pipeline.rs` 89, `src/receipt.rs` 127, `src/gates.rs` 214, `tests/revision_bound_gates.rs` 187). **Disposition: resolved** by extracting `anchor_merkle_root` and `sign_and_verify_payload`; `cargo test --locked` and `clippy -D warnings` re-verified.
2. **Line-count wording in `rust-dagger-integration.md`:** Line 12 stated "under 200 lines each", while `src/gates.rs` is 214 lines. **Disposition: resolved** (updated to "under 250 lines each").
3. **Global gitignore hides evidence directory:** `<local-workspace>/.gitignore_global:32` (`**/evidence/`) ignores `docs/evidence/vllm-035-release-gates-20261231/`. Force-adding or updating the ignore rule will be needed before committing so links in `docs/beta/readiness-ledger.md` and `docs/runbooks/vllm-v0.35-qualification.md` resolve on GitHub. **Disposition: noted for commit step** (no commit was authorized here).
4. **Tool log prefixes in two raw JSON files:** `raw/console-npm-audit-prod.json` starts with 2 `npm warn` lines and `raw/trivy-fs-fixed.json` starts with 8 Trivy log lines. Parsing from the first `{` yields the exact documented counts. **Disposition: retained verbatim** as original tool output.
5. **Unwritten self-reference in `README.md`:** Listed `[independent-review.md](independent-review.md)` before this file was written. **Disposition: resolved** by saving this file.

### Verified

1. **Base and scope integrity:** `HEAD` is `dec662daaad6e61c715ee13519eb38d46de850ae` with no new commits or tags. Modified tracked files are only `Dockerfile`, `Makefile`, `dagger/constants.go`, `docs/beta/readiness-ledger.md`, and `docs/runbooks/vllm-v0.35-qualification.md`. Untracked additions are `ci/dagger-rs/` (plus gitignored `docs/evidence/vllm-035-release-gates-20261231/`). Zero unrelated dependency upgrades.
2. **Serving-image provenance and SBOM truthfulness:** Cross-checked against `raw/rekor-vllm-0.35.0-decoded.json`, `raw/cosign-verify-rejection.txt`, `raw/oras-discover-vllm-0.35.0.json`, `raw/serving-sbom-quality.txt`, `raw/serving-sbom-trivy-summary.json`, and `raw/operator-repo-sbom-quality.txt`. Zero OCI referrers, cosign rejections confirmed, both `ops-forgeai/ragaas` Rekor entries rejected, serving-image SBOM (`18,046` components, `64.6/100` Grade `D`, `NON-COMPLIANT`, `28` fixed CRITICAL/HIGH) strictly separated from operator repo SBOM (`918` components, `55.8/100` Grade `F`, `COMPLIANT`). No `-hardened` or `-sovereign-wheel` substitute used.
3. **Native GPU and rollback honesty:** Cross-checked against `raw/linux-dev-gpu-attempt.txt`. Zero simulated GPU pass claimed. `kind-budget-enforcer.service` `4 GiB` cgroup v2 cap documented honestly as the blocker (`~4.80 GiB` required vs `4.00 GiB` cap). Turnkey `>= 8 GiB` qualification and `v0.33.0` rollback runbook present. gRPC, Issue #42, and PR #65 remain separated.
4. **Dependency matrix accuracy:** Exact match against `raw/trivy-fs-fixed.json` and `raw/console-npm-audit-prod.json`.
5. **Rust Dagger SDK integration (`ci/dagger-rs/`):** `Cargo.lock` pins all 4 `dagger-stack` entries to `a83c62db0f63259be888605c26a1a5d24bbaf408`. Zero `unsafe` code, zero banned 256-bit ECC / TLS 1.2 strings. `rust-dagger-release-evidence.json` matches `gate-inputs.json` (`overall: "HOLD"`, `LOCAL_DEV_ATTESTATION`, `ML-DSA-87`, `inclusion_proof_verified: true`, `signature_verified: true`).
6. **`AGENTS.md` unslop and secret hygiene:** Zero buzzwords, zero em dashes, zero smart quotes, zero AI self-attribution, zero leaked secrets.
7. **Truthful final disposition:** `README.md`, `docs/beta/readiness-ledger.md`, and `docs/runbooks/vllm-v0.35-qualification.md` all agree on **HOLD** / **BLOCKED**.
