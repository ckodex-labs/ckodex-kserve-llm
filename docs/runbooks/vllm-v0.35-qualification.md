# vLLM v0.35.0 runtime qualification

The [upstream release](https://github.com/vllm-project/vllm/releases/tag/v0.35.0)
changes the default container to Python 3.14 and CUDA 13.2.1. Qualify the new
image separately. The operator's default CUDA and CPU images and existing
v0.33.0 profile do not change.

## Scope and inputs

- Evaluate the [opt-in CUDA sample](../../config/samples/llminferenceservice_vllm_035_qualification.yaml)
  in a disposable environment with the gRPC feature disabled. It uses one NVIDIA
  GPU, the existing HTTP streaming path over HTTPS and no external KV transfer.
  The annotation selects configuration for testing. It grants no release approval.
- The Docker Hub index digest is
  `sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56`.
  Verify the running container's platform manifest against this index. The
  linux/amd64 configuration uses the upstream `vllm serve` entrypoint. Registry
  metadata is not binary, node-driver or runtime verification.
- Retain the exact operator revision, model revision, GPU/driver and container
  toolkit versions, and the existing TLS Gateway and Secret references. Check
  the driver against the candidate image on the target node. Do not bypass its
  CUDA compatibility check.

## Rollout and rollback

1. Rehearse on an isolated Gateway hostname, with no production DNS or shared
   runtime cache. Confirm successful model load and authenticated HTTPS streaming,
   rejection without credentials, normal cancellation, and recovery after
   a restart. Exercise the actual application endpoint through the Gateway;
   readiness alone is not sufficient.
2. Compare the same model revision and request mix with v0.33.0. Record p95
   time to first token and time per output token, error and timeout rates,
   GPU memory, and restart behavior. Record thresholds before the run.
3. Before enabling prefill/decode, pin the connector and both worker images.
   Test a positive KV handoff and failure/recovery on two GPU nodes. Keep
   old and new cache pools separate and do not assume cross-version KV reuse.
   Do not change the llm-d or cache connector versions in the first comparison.
4. Treat gRPC as a separate compatibility gate. The operator's existing route
   targets `inference.GRPCInferenceService` on port 8001. The [vLLM Rust frontend proto](https://github.com/vllm-project/vllm/blob/v0.35.0/rust/proto/inference.proto)
   exposes `vllm.Inference/GenerateStream` instead. Qualify service names,
   streaming, authentication, deadlines, and cancellation before enabling them.
   HTTP remains available; do not replay a partially streamed request silently.
5. If baseline parity passes, use a separate candidate deployment and move a
   small amount of traffic after approval. On failure, stop new candidate
   requests, drain or cancel active streams, route back to the previous healthy
   digest, and verify through the Gateway. Do not restore candidate KV into
   the baseline. Leave defaults unchanged until live acceptance is recorded.

The Go checks cover sample conversion, validation and deployment rendering.
They do not start a container, make a Gateway request, or prove KV handoff.
