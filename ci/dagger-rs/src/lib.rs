#![forbid(unsafe_code)]

//! Revision-bound Rust Dagger 1.0 SDK release-gate evaluator for vLLM v0.35.0.
//!
//! Preserves the existing Go `dagger/` module and CI workflows while adding a
//! typed, CNSA 2.0-aligned release-gate verifier pinned to exact-source
//! `ckodex-labs/dagger-stack` commit `a83c62db0f63259be888605c26a1a5d24bbaf408`.

pub mod constants;
pub mod gates;
pub mod pipeline;
pub mod receipt;

pub use constants::{
    DAGGER_STACK_REV, EXPECTED_ABI_VERSION, EXPECTED_UPSTREAM_VLLM_REPO, OPERATOR_TARGET_REV,
    VLLM_033_ROLLBACK_CPU, VLLM_033_ROLLBACK_CUDA, VLLM_035_CPU_INDEX, VLLM_035_CUDA_AMD64,
    VLLM_035_CUDA_ARM64, VLLM_035_CUDA_INDEX, VLLM_036_CPU_INDEX, VLLM_036_CUDA_AMD64,
    VLLM_036_CUDA_ARM64, VLLM_036_CUDA_INDEX,
};
pub use gates::{
    GateDecision, GateEvaluation, GateInputs, GateResult, ProvenanceEvidence,
    QualificationEvidence, RollbackEvidence, SbomEvidence, evaluate_release_gates,
};
pub use pipeline::{ReleaseGateGraph, build_release_gate_graph};
pub use receipt::{ReleaseEvidenceReceipt, build_local_evidence_receipt};
