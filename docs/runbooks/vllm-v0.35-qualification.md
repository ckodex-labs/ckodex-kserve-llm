# vLLM v0.36.0 runtime qualification

The [upstream release](https://github.com/vllm-project/vllm/releases/tag/v0.36.0)
uses Python 3.14 and CUDA 13.2.1 for the default CUDA build. Release
`v0.21.0` selects v0.36.0 without a qualification annotation. Live Gate 4
(`v0.36.0`) and Gate 5 (`v0.33.0` rollback) passed on `linux-dev` (see the
[2027-01-02 live GPU qualification evidence](../evidence/vllm-036-live-gpu-qualification-20270102/README.md)).
The upstream serving image is shipped under the explicit accepted-risk policy in
[docs/releases/v0.21.0-serving-image-policy.md](../releases/v0.21.0-serving-image-policy.md).
Existing explicit image overrides survive upgrades. Inspect reused Helm values
and stored workload templates before comparing defaults. See the
[2026-12-31 release gate evidence package](../evidence/vllm-035-release-gates-20261231/README.md)
for the serving-image SBOM/provenance audit, dependency reconciliation, and
reproducible `>= 8 GiB` qualification baseline.

## Immutable Linux images

Both indexes use the tag v0.36.0. The CPU index for vllm/vllm-openai-cpu is
`sha256:f68ab4301af46098e1127e47b6d8349eb677b587fc5d9a3f67838d77159f9620`.
The CUDA index for vllm/vllm-openai is
`sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2`.
The worker resolves the index when its architecture is unknown at render
time. A kubernetes.io/arch node selector narrows built-in defaults to the
matching platform manifest. Record the runtime manifest separately from
the image config ID. Registry metadata alone cannot establish execution.

| Image | Platform | Docker Hub manifest |
|---|---|---|
| vllm-openai | amd64 | [sha256:c2e25b009b8319d13555ef770547208444d6d5d8ab6eed6ef407871863a32ec1](https://hub.docker.com/layers/vllm/vllm-openai/v0.36.0/images/sha256-c2e25b009b8319d13555ef770547208444d6d5d8ab6eed6ef407871863a32ec1) |
| vllm-openai | arm64 | [sha256:9007d5ec6d68eaa46ce396b0c69fa260e970a7ac16be78e89d74c07ebba42fea](https://hub.docker.com/layers/vllm/vllm-openai/v0.36.0/images/sha256-9007d5ec6d68eaa46ce396b0c69fa260e970a7ac16be78e89d74c07ebba42fea) |
| vllm-openai-cpu | amd64 | [sha256:453d726453697120c4cb337f75b51252e8e65134163cc2d06fe215edf907c4eb](https://hub.docker.com/layers/vllm/vllm-openai-cpu/v0.36.0/images/sha256-453d726453697120c4cb337f75b51252e8e65134163cc2d06fe215edf907c4eb) |
| vllm-openai-cpu | arm64/v8 | [sha256:285fc0a44769c35eb97b5e8f024fd3d7226fa3a59c7fff2a3cfdad77e7838d12](https://hub.docker.com/layers/vllm/vllm-openai-cpu/v0.36.0/images/sha256-285fc0a44769c35eb97b5e8f024fd3d7226fa3a59c7fff2a3cfdad77e7838d12) |

## Native gates

- Start with the [CUDA fixture](../../config/samples/llminferenceservice_vllm_035_qualification.yaml)
  without labels, annotations or image. Keep its model revision, API key
  reference and existing TLS Gateway. Repeat with the explicit profile.
  Record node OS, architecture, GPU, driver, toolkit, operator revision,
  image index and resolved manifest separately. Repeat CPU smoke with
  CPU resources and its own image on each supported platform.
- [NVIDIA release notes, Tables 2 and 3](https://docs.nvidia.com/cuda/archive/13.2.2/cuda-toolkit-release-notes/index.html)
  pair CUDA 13.2 Update 1 with Linux driver 595.58.03. Branch 580 is only
  the conditional minor compatibility floor. Keep CUDA checks enabled.
  Update 2 documents an NVFP4 scaling defect in Update 1 and a compiler
  correctness fix. Verify actual cuBLAS and compiler provenance, then
  compare numerical outputs to a known-good reference before admitting
  affected workloads. A successful HTTP response cannot clear this gate.
- Require current-generation Gateway Accepted and Programmed, listener
  attachment, HTTPRoute Accepted and ResolvedRefs for the intended parent,
  and ready endpoints. Check authenticated JSON and SSE completion, no
  retry after partial output, worker cancellation and zero-ready behavior.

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
   targets `inference.GRPCInferenceService` on port 8001. The [vLLM Rust frontend proto](https://github.com/vllm-project/vllm/blob/v0.36.0/rust/proto/inference.proto)
   exposes `vllm.Inference/GenerateStream` instead. Qualify service names,
   streaming, authentication, deadlines, and cancellation before enabling them.
   HTTP remains available; do not replay a partially streamed request silently.
5. If baseline parity passes, use a separate candidate deployment and move a
   small amount of traffic after approval. On failure, stop new candidate
   requests, drain or cancel active streams, route back to the previous healthy
   digest, and verify through the Gateway. Do not restore candidate KV into
   the baseline. Keep publication blocked until live acceptance is recorded.

The Go checks cover sample conversion, validation and deployment rendering.
They do not start a container, make a Gateway request, or prove KV handoff.

For rollback restore v0.20.1 and its saved values, or explicitly select
`vllm-v0.33.0` with the [pinned CUDA profile](../../config/samples/llminferenceservice_vllm_033_qualification.yaml).
The old CPU override is
`vllm/vllm-openai-cpu:v0.33.0@sha256:87167cf0ec6e1e9607bb1cf9bf618a67d04963236a34bd955ac75b7d31a6edf5`.
Recheck the resolved image, model revision and both response modes.

## Dependency decisions

- Operator Go modules advance Kubernetes 0.36.4 to 0.36.6, Gateway API
  1.6.2 to 1.6.3, go-jose 4.1.6 to 4.1.9 and compress 1.20.2 to 1.20.3.
  Compare both Go module graphs and run module verification and tests.
  Keep the cluster CRD and Inference Extension bundles at 1.6.2 pending
  live conformance. The Gateway library patch includes test changes.
- Console overrides follow the two locked Undici majors. Run offline npm
  lock checks with and without development dependencies, then build and
  audit in Dagger. No installed-package audit follows from lock validation.
- Keep the isolated Python 3.12 initializer with its hashed huggingface-hub
  1.28.0 CLI. Test a revision-pinned download and model load. The serving
  [common requirements](https://github.com/vllm-project/vllm/blob/v0.36.0/requirements/common.txt)
  require huggingface-hub >=2.0.0 in a separate environment. Check the
  [CUDA requirements](https://github.com/vllm-project/vllm/blob/v0.36.0/requirements/cuda.txt)
  including torch 2.14.0 against each actual image SBOM. Verify Ray, NCCL,
  Python ABI and KV connector wheels before distributed tests. The 0.33
  LMCache diagnostic cannot qualify 0.35.
- Retain Dagger engine 0.21.9 and its four OpenTelemetry replacements
  pending SDK generation and module tests. Verify workflow pins, mutable
  base tags, initializer and runtime SBOMs with release scans before shipping.
