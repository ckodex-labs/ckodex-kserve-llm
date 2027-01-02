# Live native GPU qualification and v0.33.0 rollback evidence (2027-01-02)

This package archives live Gate 4 (`vLLM v0.36.0`) and Gate 5 (`vLLM v0.33.0` rollback) qualification results for `v0.21.0-rc.1` (`5f1f6b03f18f32ed5023cb7350e2d55178735718`). It closes Derogation 2 in [docs/releases/v0.21.0-rc.1-derogation.md](../../releases/v0.21.0-rc.1-derogation.md). Derogation 1 (unsigned upstream `v0.36.0` serving image and four remaining HIGH packages) remains **OPEN** pending owner GA policy disposition.

## Environment and workload

- **Host:** Isolated Linux GPU host (`linux-dev`), NVIDIA RTX 3500 Ada (`12282 MiB` VRAM, driver `580.196.11`).
- **Cluster:** KinD `ckodex-gpu-validation` (`v1.35.8`) operating inside the existing `8 GiB` memory cap (`kind-budget-enforcer.service`, drivers, and SSH policy were not modified).
- **Operator image:** `ghcr.io/ckodex-labs/ckodex-kserve-llm:v0.21.0-rc.1@sha256:6696570b0407f0d26f609568714bbd9763e97e3f452fbd77b1132950a5307179` (`replicas=1`, stale `CKODEX_RUNTIME_IMAGE` unset).
- **Ordinary workload:** `LLMInferenceService/vllm-036-qual` in namespace `ckodex-gpu-smoke`, with no qualification annotation, no profile label, no explicit `container.image`, no `nodeSelector`, Guaranteed QoS (`cpu: "2"/"2"`, `memory: "4Gi"/"4Gi"`, `nvidia.com/gpu: "1"/"1"`), and `--max-num-seqs 1`.
- **Local model (zero downloads):** `pvc://model` (`/var/ckodex-test-model`, `josiefied-qwen2-0.5b`).
- **Gateway:** Existing TLS Envoy Gateway `gpu-test-gateway` on hostname `gpu.ckodex.test` (CA-verified SNI). Zero `GRPCRoute` resources were created for `vllm-036-qual`.

## Gate 4 and Gate 5 results

| Check | Status | Evidence |
|---|---|---|
| Ordinary CR reconciliation (`v0.36.0`) | VERIFIED | `main` resolved to `vllm/vllm-openai:v0.36.0@sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2` (`IfNotPresent`). `Gateway` `Accepted=True`/`Programmed=True`, `HTTPRoute` `Accepted=True`/`ResolvedRefs=True`, zero `GRPCRoute`. |
| TLS Gateway negative auth and hardening | VERIFIED | Unauthenticated `POST`: `401`. Invalid Bearer: `401`. Forbidden paths (`/version`, `/server_info`, `/pause`, `/collective_rpc`): `404`. Forbidden methods (`PUT`, `TRACE`): `404`. Cross-origin `OPTIONS` (`Origin: https://evil.example.test`): `400`, `access-control-allow-origin: null`. Headers observed: `x-content-type-options: nosniff`, `cache-control: no-store`, `referrer-policy: no-referrer`. |
| `v0.36.0` JSON and SSE inference | VERIFIED | `GET /v1/models`: `200` (`["josiefied-qwen2-0.5b"]`). JSON (`qual-036-json-01`): `200`, `chatcmpl-e7272159-22d7-4034-899a-30c719127baf`, `0.518s`. SSE (`qual-036-sse-01`): `200`, `chatcmpl-ba952e4b-b0c5-48eb-a02b-01d1a8c5abe2`, `20` chunks, `[DONE]`, TTFT `0.202s`, elapsed `0.346s`, `+21.0` tokens. |
| Worker cancellation, retirement, and reuse | VERIFIED | Baseline: `running=0.0`, `kv_cache_perc=0.0`, `gen_tokens_total=23.0`. Mid-stream at chunk 8 (`qual-036-cancel-01`, `chatcmpl-f35d4315-d2c7-4539-bfd0-fc2c1813c40d`, closed early): `running=1.0`, `kv_cache_perc=0.0002766`, `gen_tokens_total=31.0`. At T+1s, T+3s, T+5s: `running=0.0`, `kv_cache_perc=0.0`, `gen_tokens_total=36.0` (`tokens_delta_t3_to_t5=0.0`). Immediate single-slot reuse (`qual-036-reuse-01`): `200`, `chatcmpl-19ced0c5-f5d3-41d8-82ef-b7d2e53442b1`, `19` chunks, `[DONE]`, TTFT `0.233s`, elapsed `0.357s`. |
| `v0.36.0` pod restart recovery | VERIFIED | Deleted `vllm-036-qual-64967f55b4-8l9tw`; replacement `vllm-036-qual-64967f55b4-wbrxv` became Ready. `qual-036-restart-01`: `200`, `chatcmpl-5efb9049-0b47-47e7-8d6a-aac1dcd3d3cb`, `10` chunks, `[DONE]`, TTFT `0.39s`, elapsed `0.818s`. |
| Live `v0.33.0` rollback (Gate 5) | VERIFIED | Patched annotation `serving.ckodex.com/runtime-qualification: vllm-v0.33.0` and pinned `v0.33.0` digest; rolled out `vllm-036-qual-6fb6bcd469-sgnk6`. Unauthenticated `POST`: `401`. JSON (`qual-033-rollback-json-01`): `200`, `chatcmpl-da940aef-4989-47a1-8c45-bce34442cc58`, `0.659s`. SSE (`qual-033-rollback-sse-01`): `200`, `chatcmpl-5245f6ce-1e15-4336-a6f1-a88b0944b75b`, `13` chunks, `[DONE]`, TTFT `0.18s`, elapsed `0.714s`. |

## Headroom measurements

| Phase | GPU memory / temp | Host and KinD memory |
|---|---|---|
| `v0.36.0` Ready | `7164 MiB` used / `4711 MiB` free / `12282 MiB` total (`48 C`) | KinD cgroup `anon 4.75 GiB` / `total 6.83 GiB` / `8.00 GiB`; host `11 GiB` available, `21 MiB` swap used |
| `v0.33.0` rollback Ready | `7304 MiB` used / `4571 MiB` free / `12282 MiB` total (`49 C`) | Same `8 GiB` KinD cap |
| Post-cleanup idle | `245 MiB` used / `11630 MiB` free / `12282 MiB` total (`48 C`, `0%` util) | Host `16 GiB` available, `44 KiB` swap used; KinD container stopped (`Exited (137)`) |

## Observed pods and resolved container digests

| Phase | Pod name | Container `imageID` |
|---|---|---|
| `v0.36.0` initial | `vllm-036-qual-64967f55b4-8l9tw` | `docker.io/vllm/vllm-openai@sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2` |
| `v0.36.0` restart | `vllm-036-qual-64967f55b4-wbrxv` | `docker.io/vllm/vllm-openai@sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2` |
| `v0.33.0` rollback | `vllm-036-qual-6fb6bcd469-sgnk6` | `docker.io/vllm/vllm-openai@sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e` |

The verbatim files `raw/vllm-036-restart-probe.json` and `raw/vllm-033-rollback-probes.json` contain empty strings for `old_pod`, `new_pod`, and `pod` because of shell escaping in the probe wrapper. The actual pod names and container `imageID` digests above were recorded directly from `kubectl` rollout output during the same run.

## Transparent notes

- **Missing HSTS header during run:** `strict-transport-security` returned `null` in Gateway responses during this run. This PR adds `Strict-Transport-Security: max-age=31536000; includeSubDomains` directly in `internal/gateway/httproute_builder.go` and verifies it in `internal/gateway/gateway_test.go`.
- **`v0.36.0` abort counter:** `vllm:request_success_total{finished_reason="abort"}` remained `0.0` on client disconnect, matching the standalone Colab L4 `v0.36.0` run. Physical worker retirement was verified directly through `running` (`1.0 -> 0.0`), `kv_cache_usage_perc` (`0.0002766 -> 0.0`), flat `generation_tokens_total` between T+3s and T+5s (`tokens_delta_t3_to_t5=0.0`), and immediate single-slot reuse under `--max-num-seqs 1`.
- **`--model` deprecation warning:** `raw/vllm-036-startup-snippet.txt` records vLLM's notice that `--model` will be removed in a future release. It is intentionally retained in this release to preserve `v0.33.0` rollback compatibility and custom entrypoint contracts; track positional-argument migration for `v0.37+`.
- **Host restoration:** `vllm-036-qual` and `vllm-036-qual-creds` were deleted, `gpu-smoke` and the `v0.20.0` operator were restored, temporary `/tmp` files were removed, and `ckodex-gpu-validation-control-plane` was stopped.

## Files in this package

- [gate-inputs.json](gate-inputs.json): revision-bound input for `ci/dagger-rs`.
- [rust-dagger-release-evidence.json](rust-dagger-release-evidence.json): `ML-DSA-87` and SHA-384 Merkle receipt (`LOCAL_DEV_ATTESTATION`). Gate 4, Gate 5, revision binding, and scope evaluate to `GO`; Derogation 1 (`serving_provenance` and `serving_sbom`) evaluates honestly to `HOLD`.
- [raw/vllm-036-qual-probes.json](raw/vllm-036-qual-probes.json): auth, hardening, JSON/SSE, cancellation, and reuse probe output.
- [raw/vllm-036-restart-probe.json](raw/vllm-036-restart-probe.json): post-restart SSE probe output.
- [raw/vllm-033-rollback-probes.json](raw/vllm-033-rollback-probes.json): `v0.33.0` rollback auth, JSON, and SSE probe output.
- [raw/vllm-036-startup-snippet.txt](raw/vllm-036-startup-snippet.txt): redacted `v0.36.0` startup banner and engine initialization lines.
