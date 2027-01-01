# Serving image provenance, runtime inspection, and SBOM

Date: 2026-12-31
Target operator commit: `dec662daaad6e61c715ee13519eb38d46de850ae`
Policy disposition: **HOLD** (upstream serving image lacks cryptographic signature, SLSA provenance, and upstream SBOM; the only two Rekor entries belong to an unrelated third-party repository).

## Immutable image digests

| Image | Role | Index / manifest digest | Status |
|---|---|---|---|
| `vllm/vllm-openai:v0.35.0` | CUDA multi-arch index | `sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56` | Verified via `crane manifest` |
| `vllm/vllm-openai:v0.35.0` | CUDA `linux/amd64` | `sha256:2bc6605febd23ee04e059289f098f85346c403fb43c674df16279ed1aeb7d9ff` | Verified via `crane manifest`; cached locally on `linux-dev` |
| `vllm/vllm-openai:v0.35.0` | CUDA `linux/arm64` | `sha256:4f8ede6850009b356bbc25ef0844dbde8fe2583d2b754968ce9776eb4b16e55b` | Verified via `crane manifest` |
| `vllm/vllm-openai-cpu:v0.35.0` | CPU multi-arch index | `sha256:b7ab9181b53ef5c88629acc750b1a701658b92aa10c4d916cca53d7282308710` | Verified via `crane manifest` |
| `vllm/vllm-openai-cpu:v0.35.0` | CPU `linux/amd64` | `sha256:5af55dea0e78377c16e1c54d328e6a39134d62ea6c88374fd6bebe2918977a35` | Verified via `crane manifest` |
| `vllm/vllm-openai-cpu:v0.35.0` | CPU `linux/arm64/v8` | `sha256:c3eb008c0ff31c675c057face076405c7a678fb29bb4fe27846c938b984c0511` | Verified via `crane manifest` |
| `vllm/vllm-openai:v0.33.0` | Rollback CUDA index | `sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e` | Verified via `crane digest`; cached locally on `linux-dev` |
| `vllm/vllm-openai-cpu:v0.33.0` | Rollback CPU index | `sha256:87167cf0ec6e1e9607bb1cf9bf618a67d04963236a34bd955ac75b7d31a6edf5` | Reference rollback digest in runbook |

Raw manifests: `raw/vllm-0.35.0-cuda-index.json`, `raw/vllm-0.35.0-cpu-index.json`, `raw/vllm-0.35.0-cuda-amd64-config.json`.

No rebuilt or local substitute images (such as `ckodex-vllm/vllm-openai:v0.35.0-hardened` or `-sovereign-wheel`) were substituted for the upstream serving image.

## Upstream tag vs image build commit

The OCI labels on both `linux/amd64` and `linux/arm64` CUDA manifests report:

- `VLLM_BUILD_COMMIT` / `org.opencontainers.image.revision`: `e16080dbffc222034c85eb8cc0bcce00a2ef0463`
- `VLLM_BUILD_URL`: `https://buildkite.com/vllm/release-v2/builds/12635`
- `CUDA_VERSION`: `13.2.1`
- `NV_CUDA_CUDART_VERSION`: `13.2.75-1`
- `VLLM_ENABLE_CUDA_COMPATIBILITY`: `0`
- `TORCH_CUDA_ARCH_LIST` (amd64): `7.5 8.0 8.6 8.9 9.0 10.0 12.0`
- `TORCH_CUDA_ARCH_LIST` (arm64): `8.0 8.7 8.9 9.0 10.0 11.0 12.0`

Comparing the Git tag `v0.35.0` (`4cc0dd4cb95e7cbe783e2532778520cfda95b914`) against `e16080dbffc222034c85eb8cc0bcce00a2ef0463` shows the image was built 3 commits ahead of the tag:

1. `11661e6b80`: `[Build] Search the CUDA PyTorch index before PyPI in Docker installs (#72916)`
2. `07cf640ad6`: `[CI/Build] Lock cuda-bindings and cuda-python to the CUDA 13 image's versions (#72956)`
3. `e16080dbff`: `[Release][Temp] Rebuild v0.35.0 CUDA 13.2 Docker images only (version=0.35.0)`

## Independent signature, attestation, and Rekor verification

| Check | Target | Result | Evidence |
|---|---|---|---|
| `oras discover` | All 6 v0.35.0 digests (CUDA/CPU indexes + children) | 0 OCI referrers on every digest | `raw/oras-discover-vllm-0.35.0.json` |
| Docker Hub cosign tags (`.sig`, `.att`, `.sbom`) | `sha256:626d4b15...`, `sha256:2bc6605f...` | `MANIFEST_UNKNOWN` (404) on all 6 lookups | Live `crane digest` output |
| GitHub artifact attestations API | `repos/vllm-project/vllm/attestations/<digest>` | HTTP `404 Not Found` on all checked digests | Live `gh api` output |
| `cosign verify` (fresh TUF root) | CUDA index `sha256:626d4b15...` | Rejected: `no signatures found` (`EXIT_CODE=10`) | `raw/cosign-verify-rejection.txt` |
| `cosign verify` (fresh TUF root) | CUDA amd64 `sha256:2bc6605f...` | Rejected: `no signatures found` (`EXIT_CODE=10`) | `raw/cosign-verify-rejection.txt` |
| `cosign verify-attestation` (fresh TUF root) | CUDA index `sha256:626d4b15...` | Rejected: `no matching attestations` (`EXIT_CODE=1`) | `raw/cosign-verify-rejection.txt` |
| Rekor transparency log | CUDA index `sha256:626d4b15...` | **2 entries found; BOTH rejected** (`matches_upstream_vllm: false`) | `raw/rekor-vllm-0.35.0-decoded.json` |
| Rekor transparency log | amd64, arm64, CPU index/amd64/arm64 | 0 entries on all 5 digests | `raw/rekor-vllm-0.35.0-decoded.json` |

### Rejected third-party Rekor entries

Decoding the Fulcio X.509 certificates for the two Rekor entries indexed under `sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56` proves neither entry originates from `vllm-project/vllm`:

- Log index `4341712155` (`108e9186...`): signed by `https://github.com/ops-forgeai/ragaas/.github/workflows/release.yaml@refs/tags/v0.9.92-rc1` (private repo, `source_repo: ops-forgeai/ragaas`).
- Log index `4368040267` (`3f28651b...`): signed by `https://github.com/ops-forgeai/ragaas/.github/workflows/release.yaml@refs/tags/v0.9.92` (private repo, `source_repo: ops-forgeai/ragaas`).

Both are excluded from upstream provenance trust.

## In-image runtime provenance (`linux/amd64`, `--network none`, no GPU)

Inspected directly from cached `vllm/vllm-openai@sha256:2bc6605febd23ee04e059289f098f85346c403fb43c674df16279ed1aeb7d9ff`:

- Base OS: `Ubuntu 24.04.4 LTS`
- Python: `3.14.10`
- `vllm`: `0.35.0`
- `torch`: `2.14.0+cu132`, `torchaudio`: `2.11.1+cu132`, `torchvision`: `0.29.2+cu132`
- `transformers`: `5.25.1`, `huggingface-hub`: `2.6.0`, `tokenizers`: `0.23.3`, `safetensors`: `0.8.0`
- `fastapi`: `0.136.3`, `uvicorn`: `0.56.0`, `pydantic`: `2.14.4`, `protobuf`: `6.33.6`, `grpcio`: `1.78.0`
- `flashinfer-python`: `0.7.6.post1`, `apache-tvm-ffi`: `0.1.11`, `tilelang`: `0.1.12`, `triton`: `3.8.0`
- `nvidia-cudnn-frontend`: `1.34.0`, `nvidia-cutlass-dsl`: `4.8.0`, `quack-kernels`: `0.6.5`, `humming-kernels`: `0.1.20`
- `lmcache`: `0.5.7.post1`, `hf-xet`: `1.8.2`, `numba`: `0.65.0`, `ray`: `NOT_INSTALLED`
- `nvcc`: `release 13.2, V13.2.86` (`Build cuda_13.2.r13.2/compiler.37953736_0`)
- `nvidia-cublas`: `13.4.0.1`, `nvidia-cudnn-cu13`: `9.24.0.43`, `nvidia-nccl-cu13`: `2.31.2`, `cuda-bindings`: `13.4.4`, `cuda-python`: `13.4.4`
- `/usr/local/lib/python3.14/dist-packages/nvidia/cu13/lib/libcublas.so.13` SHA-256: `5589b43e2aae4790ccb2abd22733eae0b6d4fe9503dcc4dbfe219fd857ddac41`
- gRPC entrypoints present in image: `vllm/entrypoints/grpc_server.py`, `vllm/entrypoints/launchers/grpc_server.py`.

## Operator repository SBOM (distinct from serving image SBOM)

Generated on macOS from `$WT` (`dec662d`, excluding `.git/` and `docs/evidence/`) using `syft 1.58.0` (`cyclonedx-json@1.7`):

- SHA-256: `b4b71dc32fa3791b70c49f32013d41b67184a9526c9d9b3d38e44f27abff7e3c`
- SHA-384: `2fbb65df627c4f5c8f6e4edc439b01b20452a31471213399b55116e2d0676217717e6a8964bc60e8c5825ea60c2b96c9`
- Components: `918` (`sbom-tools 0.5.0` parsed `894`, `25` canonical ID collisions)
- `sbom-tools 0.5.0` quality score (Standard profile): `55.8/100` (Grade: `F`, `COMPLIANT`: 0 errors, 383 warnings; `sbomqs` avg `7.8/10`, grade `C`). Evidence: `raw/operator-repo-sbom-quality.txt`.

This repository SBOM is NOT the serving image SBOM.

## Serving image SBOM and vulnerability scan (`linux/amd64`)

Generated on `linux-dev` from the cached local Docker image `vllm/vllm-openai@sha256:2bc6605febd23ee04e059289f098f85346c403fb43c674df16279ed1aeb7d9ff` using `syft 1.51.1` (`cyclonedx-json@1.7`, zero pull):

- Size: `8,810 KB` (`8.7 MiB`)
- SHA-256: `941dead992ba5b00b9961bf450810fdb106f2d95560be74caa4fdb03467f0aa9`
- SHA-384: `234b386e6c3590322b0d7a9902f947071b581d4149ff5017d21973205709655d180eb24d046534368a7bc42bd5cf6f0f`
- Format / spec version: `CycloneDX 1.7`
- Components: `18,046` (`sbom-tools 0.5.0` parsed `17,508`, `539` canonical ID collisions across `535` duplicated components)
- `sbom-tools 0.5.0` quality score (Standard profile): `64.6/100` (Grade: `D`, `NON-COMPLIANT`: `10` errors, `591` warnings; `sbomqs` avg `6.2/10`, grade `D`). Evidence: `raw/serving-sbom-quality.txt`.

### `trivy sbom` v0.77.0 vulnerability scan (`CRITICAL`, `HIGH`)

| Scan scope | Total | `CRITICAL` | `HIGH` | By ecosystem |
|---|---:|---:|---:|---|
| Fixed only (`--ignore-unfixed`) | `28` | `1` | `27` | `ubuntu: 3`, `gobinary: 6`, `python-pkg: 19` |
| All (fixed + unfixed) | `31` | `2` | `29` | `ubuntu: 3`, `gobinary: 6`, `python-pkg: 22` |

Key policy-blocking findings (`raw/serving-sbom-trivy-summary.json`):

- Fixed `CRITICAL` (`1`): `CVE-2026-102268` (`pyjwt 2.7.0` -> `2.14.0`, authentication bypass via improper public key validation).
- Unfixed `CRITICAL` (`1`): `CVE-2026-120506` (`orjson 3.13.0`, heap buffer overflow during JSON serialization).
- Notable fixed `HIGH` (`27`): `apt` (`CVE-2026-109518`), `openssl 3.0.13-0ubuntu3.9` (`CVE-2026-45447`, `CVE-2026-84782`), `cryptography 41.0.7` (4 findings including `GHSA-537c-gmf6-5ccf`), `pyjwt 2.7.0` (4 findings), `urllib3 1.26.13` (4+ findings), `httplib2 0.20.4`, `oauthlib 3.2.2`, embedded Go `stdlib 1.26.10` (4 findings, fixed in `1.26.12` / `1.27.5`), and `golang.org/x/net v0.60.0` (2 findings).
- Unfixed `HIGH` (`2`): `orjson 3.13.0` (`CVE-2026-111182`, `CVE-2026-111186`).

Note: `trivy sbom` emitted two `python constraint error` warnings on Ubuntu-suffixed Python version strings and skipped one `machine-learning-model` component type; these do not clear the 28 fixed CRITICAL/HIGH findings above.

Policy disposition remains **HOLD**: zero upstream signatures/attestations/SBOM, `sbom-tools` score `64.6/100` (`NON-COMPLIANT`), and `28` fixed `CRITICAL`/`HIGH` CVEs (`1` CRITICAL, `27` HIGH).

## Enriched repository compliance BOM (`compliance/`)

Generated via `ckx-compliance-bom --repo <worktree-root> --min-score 80 --name ckodex-kserve-llm --version v0.20.2-rc.1`:

- `compliance/sbom/ckodex-kserve-llm.cdx.json`: CycloneDX `1.7`, `851` components, in-document FIPS 204 `ML-DSA-87` signature (JSF).
- `sbom-tools 0.5.0` Standard score: `81.2/100` (Grade `B`, `COMPLIANT`: `0` errors, `5` warnings); NTIA Minimum Elements `COMPLIANT` (`0` errors, `0` warnings); `sbomqs` avg `9.7/10` (Grade `A`).
- `compliance/oscal/sbom-assessment-results.json`: native OSCAL `1.2.3` assessment results.
- Strictly distinct from the serving-image SBOM above.

## vLLM `v0.36.0` baseline comparison (read-only audit)

Published `2026-12-25T10:21:27Z`, Buildkite commit `770a0d5eab903ce8c34f7fd24334cb190dabae94` (`https://buildkite.com/vllm/release-v2/builds/13912`). Raw audit: `raw/vllm-0.36.0-in-image-audit.json`.

| Image | Platform | Digest |
|---|---|---|
| `vllm/vllm-openai:v0.36.0` | CUDA multi-arch index | `sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2` |
| `vllm/vllm-openai:v0.36.0` | CUDA `linux/amd64` | `sha256:c2e25b009b8319d13555ef770547208444d6d5d8ab6eed6ef407871863a32ec1` |
| `vllm/vllm-openai:v0.36.0` | CUDA `linux/arm64` | `sha256:9007d5ec6d68eaa46ce396b0c69fa260e970a7ac16be78e89d74c07ebba42fea` |
| `vllm/vllm-openai-cpu:v0.36.0` | CPU multi-arch index | `sha256:f68ab4301af46098e1127e47b6d8349eb677b587fc5d9a3f67838d77159f9620` |
| `vllm/vllm-openai-cpu:v0.36.0` | CPU `linux/amd64` | `sha256:453d726453697120c4cb337f75b51252e8e65134163cc2d06fe215edf907c4eb` |
| `vllm/vllm-openai-cpu:v0.36.0` | CPU `linux/arm64/v8` | `sha256:285fc0a44769c35eb97b5e8f024fd3d7226fa3a59c7fff2a3cfdad77e7838d12` |

Provenance check: still **HOLD** (`0` OCI referrers, `0` cosign signatures, `0` attestations, HTTP `404` on GitHub Attestations API, `0` Rekor entries).

Package CVE delta vs `v0.35.0`:

- Resolved in `v0.36.0`: `PyJWT 2.7.0 -> 2.15.1` (fixes `CVE-2026-102268` CRITICAL + 4 HIGH), `orjson 3.13.0 -> NOT_INSTALLED` (removes unfixed `CVE-2026-120506` CRITICAL + 2 HIGH), `cryptography 41.0.7 -> 50.0.1` (fixes 4 HIGH), `urllib3 1.26.13 -> 2.8.0` (fixes 4+ HIGH).
- Runtime bumps in `v0.36.0`: `Python 3.14.11`, `transformers 5.27.0`, `lmcache 0.5.8`, `nvidia-cublas 13.8.2.12`, `nvidia-nccl-cu13 2.32.3`.
- Still present in `v0.36.0`: `apt 2.8.3` (`CVE-2026-109518` HIGH), `openssl 3.0.13-0ubuntu3.9` (`CVE-2026-45447`, `CVE-2026-84782` HIGH), `httplib2 0.20.4` (`CVE-2026-59939` HIGH), `oauthlib 3.2.2` (`CVE-2026-118669` HIGH).
