# Native GPU qualification, rollback disposition, and reproducible runbook

Date: 2026-12-31
Operator baseline: `dec662daaad6e61c715ee13519eb38d46de850ae` (PR #68 merged)
Published baseline: `v0.20.1` (remains on vLLM `v0.33.0`)
Disposition: **HOLD** (blocked by host `kind-budget-enforcer.service` `4 GiB` cgroup v2 ceiling on `linux-dev`). Zero simulated GPU pass is claimed.

## Nightly KIND recovery vs live GPU qualification

Nightly workflow run `52953841551` (2026-12-31, head `dec662d`, `success`) passed five E2E tests:

- `TestE2E_Chaos_ControllerPodRestartRecovers`
- `TestE2E_LLMInferenceService_BasicLifecycle`
- `TestE2E_LLMInferenceService_StatusConditions`
- `TestE2E_LLMInferenceService_FinaliserAdded`
- `TestE2E_ModelOnboarding_BasicCreate`

It skipped two tests: `TestE2E_LLMInferenceService_LiveInference` and `TestKServeMultiNodeOpenAIRequest`. That run proves controller restart recovery, not live inference, Gateway auth refusal, worker-side cancellation, physical request retirement, or `v0.33.0` rollback.

A standalone Google Colab L4 `vllm==0.36.0` baseline smoke run (`STANDALONE_COLAB_L4_SMOKE (NO_KUBERNETES_GATEWAY)`, saved at `raw/colab-l4-vllm-0.36.0-baseline.json`) completed on `NVIDIA L4` (driver `580.82.07`, `23034 MiB` VRAM, `Qwen/Qwen2.5-0.5B-Instruct`, `--max-num-seqs 1`, `torch 2.14.0`, `transformers 5.24.1`, `huggingface-hub 2.9.0`, `nvidia-cublas 13.1.1.3`, `nvidia-nccl-cu13 2.30.7`): startup ready in `94.0s` (`21120 MiB` VRAM allocated), unauthenticated and invalid-bearer `POST /v1/chat/completions` both returned `401`, authenticated SSE smoke (`colab-036-sse-01`) returned `200` with `20` chunks, `[DONE]`, TTFT `0.361s`, and `+21` generated tokens. On early socket close after `8` chunks (`colab-036-cancel-01`), `/metrics` showed `running: 1.0 -> 0.0`, `waiting: 0.0`, `kv_cache_perc: 3.78e-05 -> 0.0`, and `generation_tokens_total` plateaued at `30.0` (`0.0` delta between T+3s and T+5s; `request_success_total{finished_reason="abort"}` remained `0.0`). Follow-up SSE stream (`colab-036-reuse-01`) returned `200` with `24` chunks, `[DONE]`, and TTFT `0.026s`. Post-stop GPU memory returned to `0 MiB`, and the Colab runtime was deleted and verified absent (`0` active runtimes). This standalone run is baseline telemetry only and does not close Gate 4 or Gate 5 Kubernetes/Gateway qualification.

## Recovered target hardware, driver, and local model inventory

Inspected read-only on Home LAN host `linux-dev` (`<linux-gpu-host>`, `<home-lan-gpu-host>`) without changing its driver or SSH policy:

| Property | Observed value |
|---|---|
| OS / kernel | `Ubuntu 24.04.5 LTS`, kernel `7.0.0-44-generic` x86_64 |
| GPU | `NVIDIA RTX 3500 Ada Generation Laptop GPU`, `12282 MiB` VRAM, compute cap `8.9`, VBIOS `95.04.3C.40.84` |
| NVIDIA driver | `580.196.07` (`CUDA Version: 13.0`) |
| Container toolkit / Docker | NVIDIA Container Toolkit `1.20.1`, Docker `29.9.3` (systemd cgroup v2) |
| KinD cluster | `ckodex-gpu-validation` (control-plane container capped at `4 GiB` RAM / `512 MiB` swap / `4` CPUs by `kind-budget-enforcer.service`) |
| Approved local model | `<linux-user-home>/ckodex-inference-gme-001/models/Josiefied-Qwen2-0.5B-Instruct-abliterated` (`Qwen2ForCausalLM`, bind-mounted read-only at `/var/ckodex-test-model` as PVC `ckodex-gpu-smoke/model`) |
| `model.safetensors` SHA-256 | `8741f6ae8b48c6566466bac576d3bd9f7ec46e1086c0a5dc7330c3ccf64a57c4` |
| `config.json` SHA-256 | `eeae7f12055d44ecf9f6ad682de7661e67e06c5e272abb23e3b441a5afae97f1` |

Driver compatibility note: `vllm/vllm-openai:v0.35.0` ships `CUDA_VERSION=13.2.1` (`NV_CUDA_CUDART_VERSION=13.2.75-1`, `VLLM_ENABLE_CUDA_COMPATIBILITY=0`, `TORCH_CUDA_ARCH_LIST` includes `8.9`), and `NVIDIA_REQUIRE_CUDA` permits `driver>=580,driver<581`. Native CUDA 13.2.1 driver (`595.58.03`) and Blackwell/NVFP4 numerical equivalence remain out of scope for RTX 3500 Ada (`sm_89`).

## Empirical observations from `linux-dev` (`raw/linux-dev-gpu-attempt.txt`)

- Operator image built from clean `dec662d`: `ckodex-operator:v035-dec662d` (`sha256:3daa4971d0ba74e884416a01dfe3c3c7971cb10dceb815c1a4f95f7dd505c485`, binary SHA-256 `6c2250e12c8b862ca57f101c256af574c89fe8853a9f3676bf31c6f5cb5550b8`).
- Operational catch on reused cluster: the pre-existing `ckodex-operator-controller-manager` Deployment carried a stale `CKODEX_RUNTIME_IMAGE=vllm/vllm-openai:v0.33.0@sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e` env var, which silently overrode the `dec662d` v0.35.0 default until unset.
- Guaranteed QoS admission check: `vllminferenceservice-v1.kb.io` rejected `requests.cpu: "2"` with `limits.cpu: "4"` (`CPU requests (2) must match limits (4) for GPU workloads to ensure Guaranteed QoS`).
- Ordinary CR reconciliation (no `runtime-qualification` annotation, no `profile` label, no explicit `container.image`, no `nodeSelector`, `cpu: "2"`, `memory: 12Gi`, `nvidia.com/gpu: "1"`): reconciled at check 1 to `vllm/vllm-openai:v0.35.0@sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56` (`IfNotPresent`).
- Gateway & routes: `Gateway/gpu-test-gateway` reported `Accepted=True` and `Programmed=True`; `HTTPRoute/vllm-035-qual-httproute` reported `Accepted=True` and `ResolvedRefs=True`; no `GRPCRoute` was created for `vllm-035-qual`.
- GPU VRAM allocation: `vllm/vllm-openai:v0.35.0` initialized on RTX 3500 Ada + Driver `580.196.07` and allocated `1,565 MiB / 12,282 MiB` VRAM.
- Blocking resource limit: `kind-budget-enforcer.service` enforced `MemoryMax=4294967296` (`4 GiB`) and `MemorySwapMax=536870912` (`512 MiB`). The cluster baseline (`2.114 GiB`) plus `vllm serve` V1 two-process minimum (`vllm` `1.32 GiB` + `VLLM::EngineCore` `1.37 GiB` = `2.69 GiB`) totals `~4.80 GiB`, pinning the cgroup at `3.998 GiB / 4 GiB` (`99.94%`) and stalling `kube-apiserver`. `kind-budget-enforcer.service` was not modified, stopped, or bypassed.
- Source check inside cached `v0.35.0` image: `VLLM_ENABLE_V1_MULTIPROCESSING=0` only applies to offline `LLMEngine` (`vllm/v1/engine/llm_engine.py:174`); `vllm serve` (`AsyncLLM`) unconditionally spawns `VLLM::EngineCore`.

### Clean restoration status

`ckodex-gpu-validation` was restored to its pre-session settings:

- `ckodex-operator-controller-manager`: `replicas=2`, `ghcr.io/ckodex-labs/ckodex-kserve-llm:v0.20.0`, `imagePullPolicy=IfNotPresent`, `CKODEX_RUNTIME_IMAGE=vllm/vllm-openai:v0.33.0@sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e`.
- `gpu-smoke` CR hostname restored to `["gpu.ckodex.test"]`.
- `ckodex-lmcache-smoke/shared-kv` DaemonSet `nodeSelector` cleared and `lmcache-operator-controller-manager` scaled back to `1`.
- Secret `vllm-035-qual-creds` deleted; `vllm-035-qual` pod force-deleted; `LLMInferenceService/vllm-035-qual` deletion initiated (finalizer cleanup completes when cluster is next started).
- `ckodex-gpu-validation-control-plane` stopped (returned to initial `Exited` state); temporary `/tmp` files deleted; `nvidia-smi` confirmed idle (`101 MiB / 12282 MiB, 0%`).

## Transport and scope boundaries

- HTTP/SSE compatibility is preserved in operator source and contracts (`internal/runtime/vllm`, `internal/gateway`, Helm charts).
- Rollback to `v0.33.0` (`sha256:d825baf9...` CUDA, `sha256:87167cf0...` CPU) and published `v0.20.1` remain preserved. Live rollback traffic verification through Gateway remains **HOLD** until executed on a `>= 8 GiB` cluster.
- gRPC transport remains a separate qualification gate: the operator route targets `inference.GRPCInferenceService` on port `8001`, while vLLM `v0.35.0` exposes `vllm.Inference/GenerateStream` (`rust/proto/inference.proto`). Do not enable gRPC cutover or silently replay partially streamed requests.
- Issue #42 (two-node Ray/NCCL) remains a separate environmental qualification (`ray` is not installed in the base `v0.35.0` image).
- PR #65 (redacted KIND crash evidence remediation) remains separate.

## Reproducible qualification and rollback runbook (`>= 8 GiB` cluster memory budget)

Prerequisites: authorized isolated Linux GPU host with `>= 8 GiB` available cluster memory budget (for `~2.1 GiB` Kubernetes/Gateway control plane + `~2.7 GiB` vLLM V1 two-process worker + headroom), NVIDIA driver compatible with CUDA 13.2.1 (prefer `>= 595.58.03`; document R580 minor-compat floor explicitly if used), cached `vllm/vllm-openai:v0.35.0@sha256:626d4b15...` and `v0.33.0@sha256:d825baf9...`, and an approved local model mounted at `pvc://model`.

1. Verify operator Deployment does not carry a stale `CKODEX_RUNTIME_IMAGE` env override (`kubectl -n ckodex-system set env deploy/ckodex-operator-controller-manager CKODEX_RUNTIME_IMAGE-`).
2. Create ephemeral API key Secret `vllm-035-qual-creds` (`key: api-key`) without printing the value. Extract the Gateway TLS public cert to `/tmp/gw-ca.crt`.
3. Ensure no other `HTTPRoute` claims the test hostname (`gpu.ckodex.test`) so `RouteRulesOverlap` is absent.
4. Apply the ordinary `LLMInferenceService` (no `runtime-qualification` annotation, no `profile` label, no explicit `container.image`, no `nodeSelector`, Guaranteed QoS `cpu` request == limit, `--max-num-seqs 1`, `HF_HUB_OFFLINE=1`, `TRANSFORMERS_OFFLINE=1`).
5. Confirm reconciled Deployment image equals `vllm/vllm-openai:v0.35.0@sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56`, `Gateway` is `Accepted=True` and `Programmed=True`, `HTTPRoute` is `Accepted=True` and `ResolvedRefs=True`, and no `GRPCRoute` is created.
6. Wait for pod `Ready=True`. Capture `imageID`, startup banner (`version 0.35.0`), CUDA/PyTorch/cuBLAS init log, and `nvidia-smi`.
7. Through a verified TLS Gateway port-forward (`--cacert /tmp/gw-ca.crt`, SNI `gpu.ckodex.test`) plus a pod `/metrics` port-forward:
   - Run unauthenticated `POST /v1/chat/completions` (`401`/`403`), invalid Bearer (`401`/`403`), forbidden paths (`/version`, `/server_info`, `/pause`, `/collective_rpc`), forbidden methods (`PUT`, `TRACE`), cross-origin `OPTIONS` (`Origin: https://evil.example.test`), and check security headers (`x-content-type-options`, `cache-control`, `referrer-policy`).
   - Run authenticated `GET /v1/models`, JSON `POST /v1/chat/completions`, and SSE `stream: true` (verify `data:` chunks ending with `data: [DONE]`, record TTFT, TPOT, `chatcmpl-...`, and `/metrics` token delta).
   - Run worker-observed cancellation under `--max-num-seqs 1`: record baseline `/metrics` (`running=0, waiting=0`); open long SSE stream (`max_tokens: 1024`); after `>= 8` content chunks while socket is open, scrape `/metrics` proving `vllm:num_requests_running == 1` and KV cache `> 0`; abruptly close TCP socket (zero retry); scrape `/metrics` at T+1s, T+3s, T+5s plus worker logs confirming `running: 1 -> 0`, `waiting == 0`, abort counter `+1` (or worker abort log line), KV cache `-> 0.0`, and `generation_tokens_total` delta `== 0` between T+3s and T+5s; immediately send a follow-up SSE stream (`max_tokens: 24`) confirming HTTP `200`, chunks, and `[DONE]`.
   - Delete the pod once, wait for replacement `Ready=True`, and repeat an authenticated SSE stream through the Gateway.
8. Patch `LLMInferenceService` to annotation `serving.ckodex.com/runtime-qualification: vllm-v0.33.0` and image `vllm/vllm-openai:v0.33.0@sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e`; wait for `Ready=True`; repeat unauthenticated `401`/`403`, authenticated JSON, and authenticated SSE streaming through the same TLS Gateway.
9. Archive sanitized probe outputs and redacted logs, delete the test CR/secret/temp files, and restore the cluster.
