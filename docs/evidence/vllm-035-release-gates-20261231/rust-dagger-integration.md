# Exact-source Rust Dagger SDK integration

Date: 2026-12-31
Operator baseline: `dec662daaad6e61c715ee13519eb38d46de850ae`
Dagger stack source: `https://github.com/ckodex-labs/dagger-stack.git` at exact commit `a83c62db0f63259be888605c26a1a5d24bbaf408` (`v1.0.1-rc.1`)
Toolchain: Rust `1.100.1` (`ci/dagger-rs/rust-toolchain.toml`)

## Design

The new crate at `ci/dagger-rs/` (`ckodex-kserve-release-gate`) runs side-by-side with the existing Go `dagger/` module and GitHub Actions workflows. It makes zero modifications to `dagger/`, `dagger.json`, `.github/workflows/ci.yml`, or `.github/workflows/release.yml`.

Source layout (all files `#![forbid(unsafe_code)]`, under 250 lines each):

- `ci/dagger-rs/src/constants.rs`: exact Git commit SHAs and immutable vLLM `v0.35.0` / `v0.33.0` image digests.
- `ci/dagger-rs/src/pipeline.rs`: deterministic Dagger 1.0 GraphQL query builder using `CacheSharingMode::Locked`, `WorkspaceDirectoryOpts` excludes, `disableDaggerInDagger: true`, and `insecureRootCapabilities: false`.
- `ci/dagger-rs/src/gates.rs`: fail-closed evaluator covering revision binding, upstream serving-image provenance, serving-image SBOM quality/CVE policy, native GPU + worker-side cancellation/reuse, `v0.33.0` rollback, and transport/scope separation (gRPC, Issue #42, PR #65).
- `ci/dagger-rs/src/receipt.rs`: anchors gate verdicts in `libdagger_domain::MerkleFlightRecorder` (RFC 9162 SHA-384 Merkle root + inclusion proof) and signs a local receipt with `libdagger_adapters::receipt::MlDsa87Signer` (FIPS 204 `ML-DSA-87`). Every receipt is explicitly labeled `LOCAL_DEV_ATTESTATION` (`ephemeral_local_key: true`).
- `ci/dagger-rs/src/main.rs`: CLI accepting `--input <gate-inputs.json> --out <rust-dagger-release-evidence.json>`.
- `ci/dagger-rs/tests/revision_bound_gates.rs`: 4 revision-bound and negative-case tests.

## Verification results

- `cargo test --locked`: 4 passed, 0 failed (`sdk_abi_and_loopback_graphql_execution`, `repo_pins_and_cargo_lock_match_exact_revisions`, `negative_cases_fail_closed_to_hold`, `receipt_anchors_merkle_and_mldsa87_signature`).
- `cargo clippy --locked --all-targets -- -D warnings`: 0 warnings.
- `cargo tree --locked --edges normal | grep -iE 'ed25519|curve25519|x25519|p256|x-wing|\bring\b'`: zero banned 256-bit ECC crates.
- `trivy fs` on `ci/dagger-rs/Cargo.lock`: 0 CRITICAL/HIGH vulnerabilities.

## Verified negative cases

| Negative case | Expected | Observed |
|---|---|---|
| Third-party Rekor entry (`ops-forgeai/ragaas`) | `HOLD` | `HOLD` |
| Manager image SBOM supplied as serving image SBOM | `HOLD` | `HOLD` |
| Client-only cancellation (`worker_running_dropped_to_zero: false`) | `HOLD` | `HOLD` |
| Non-upstream substitute (`vllm-openai:v0.35.0-hardened`) | `HOLD` | `HOLD` |
| Incomplete `v0.33.0` rollback streaming proof | `HOLD` | `HOLD` |
| Unqualified gRPC cutover requested | `HOLD` | `HOLD` |
| `tcp://` engine URI rejected by `DaggerClient::open` | Error | Error |
| Cancelled `CancelToken` passed to `execute_graphql` | Error | Error |

## Executed release-gate CLI receipt

Command run from `ci/dagger-rs/`:

```bash
cargo run --locked -- \
  --input ../../docs/evidence/vllm-035-release-gates-20261231/gate-inputs.json \
  --out ../../docs/evidence/vllm-035-release-gates-20261231/rust-dagger-release-evidence.json
```

Observed output (`rust-dagger-release-evidence.json`):

- Stdout: `RELEASE_GATE_VERDICT=Hold`
- `abi_version`: `0x00010200`
- `overall`: `HOLD`
- `revision_binding`: `GO`
- `serving_provenance`: `HOLD` (`missing verified upstream attestation (observed source_repo=ops-forgeai/ragaas, referrers=0)`)
- `serving_sbom`: `HOLD` (`policy-blocking fixed CVEs present: critical=1, high=27`)
- `native_gpu_qualification`: `HOLD` (`incomplete Gateway or worker-side cancellation/reuse evidence`)
- `v033_rollback`: `HOLD` (`v0.33.0 rollback Gateway checks incomplete`)
- `transport_and_scope`: `GO` (`HTTP/SSE preserved; gRPC, #42, and PR #65 kept separate`)
- `attestation_class`: `LOCAL_DEV_ATTESTATION` (`ephemeral_local_key: true`)
- `signature_algorithm`: `ML-DSA-87` (`signature_verified: true`)
- `merkle_root_sha384`: `2639856ddbf63135e23533de1c890997d7cd9ea3ced9f0560b986185534e630139e43f4abdf38c7888102b718c20a6c4` (`inclusion_proof_verified: true`, `merkle_leaf_count: 6`)
- `payload_sha384`: `9b79397cf3bec8b0539e7a5dcd958ea2ebfc7ba8ea0cb9023d49773fbea65bff729ec6923a34bbe8ed6a703a5a4c91f2`

Note on `driver_compatible`: `gate-inputs.json` records `driver_compatible: true` because `vllm/vllm-openai:v0.35.0` allocated `1,565 MiB` GPU VRAM on Driver `580.196.07` without a CUDA driver failure. End-to-end CUDA 13.2.1 inference and numerical parity on RTX 3500 Ada remain unqualified until Gateway streaming completes on a cluster with `>= 8 GiB` memory budget.
