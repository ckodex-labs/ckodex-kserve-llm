#![forbid(unsafe_code)]

//! Fail-closed release-gate evaluator for the vLLM v0.35.0/v0.36.0 promotion decision.

use serde::{Deserialize, Serialize};

use crate::constants::{
    ALLOWED_REKOR_ISSUERS, ALLOWED_UPSTREAM_SERVING_DIGESTS, DAGGER_STACK_REV,
    EXPECTED_UPSTREAM_VLLM_REPO, OPERATOR_TARGET_REV, VLLM_033_ROLLBACK_CUDA,
};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "UPPERCASE")]
pub enum GateDecision {
    Go,
    Hold,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GateInputs {
    pub operator_head_sha: String,
    pub dagger_stack_rev: String,
    pub provenance: ProvenanceEvidence,
    pub sbom: SbomEvidence,
    pub gpu_qualification: QualificationEvidence,
    pub rollback: RollbackEvidence,
    pub grpc_cutover_requested: bool,
    pub grpc_qualified: bool,
    pub two_node_ray_nccl_separate: bool,
    pub pr65_kept_separate: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ProvenanceEvidence {
    pub image_ref: String,
    pub oci_referrer_count: usize,
    pub cosign_signature_verified: bool,
    pub attestation_verified: bool,
    pub rekor_oidc_issuer: Option<String>,
    pub rekor_source_repo: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SbomEvidence {
    pub subject_image_ref: String,
    pub format: String,
    pub spec_version: String,
    pub component_count: usize,
    pub sbom_tools_score: u32,
    pub fixed_critical_count: usize,
    pub fixed_high_count: usize,
    pub unfixed_critical_count: usize,
    pub unfixed_high_count: usize,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QualificationEvidence {
    pub executed_on_native_linux_gpu: bool,
    pub image_ref: String,
    pub gateway_streaming_ok: bool,
    pub auth_refusal_ok: bool,
    pub worker_cancel_observed: bool,
    pub worker_running_dropped_to_zero: bool,
    pub worker_abort_counter_incremented: bool,
    #[serde(default)]
    pub worker_kv_cache_released: bool,
    pub worker_tokens_stopped_advancing: bool,
    pub capacity_reuse_ok: bool,
    pub model_digest_recorded: bool,
    pub driver_compatible: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RollbackEvidence {
    pub image_ref: String,
    pub gateway_verified: bool,
    pub auth_refusal_verified: bool,
    pub streaming_verified: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GateResult {
    pub gate: String,
    pub decision: GateDecision,
    pub reason: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GateEvaluation {
    pub overall: GateDecision,
    pub results: Vec<GateResult>,
    pub blocking_reasons: Vec<String>,
}

fn check_revision_binding(inputs: &GateInputs) -> GateResult {
    let op_ok = inputs.operator_head_sha == OPERATOR_TARGET_REV;
    let sdk_ok = inputs.dagger_stack_rev == DAGGER_STACK_REV;
    if op_ok && sdk_ok {
        return ok("revision_binding", "operator and dagger-stack commits match exact pins");
    }
    hold(
        "revision_binding",
        format!(
            "revision mismatch: operator={}, dagger_stack={}",
            inputs.operator_head_sha, inputs.dagger_stack_rev
        ),
    )
}

fn check_serving_provenance(prov: &ProvenanceEvidence) -> GateResult {
    if !ALLOWED_UPSTREAM_SERVING_DIGESTS.contains(&prov.image_ref.as_str()) {
        return hold("serving_provenance", "image is not an approved upstream v0.35.0/v0.36.0 digest");
    }
    let issuer_ok = prov
        .rekor_oidc_issuer
        .as_deref()
        .is_some_and(|i| ALLOWED_REKOR_ISSUERS.contains(&i));
    let repo_ok = prov.rekor_source_repo.as_deref() == Some(EXPECTED_UPSTREAM_VLLM_REPO);
    if prov.cosign_signature_verified && prov.attestation_verified && issuer_ok && repo_ok {
        return ok("serving_provenance", "upstream vllm-project/vllm signature and attestation verified");
    }
    let repo = prov.rekor_source_repo.as_deref().unwrap_or("none");
    hold(
        "serving_provenance",
        format!("missing verified upstream attestation (observed source_repo={repo}, referrers={})", prov.oci_referrer_count),
    )
}

fn check_serving_sbom(sbom: &SbomEvidence) -> GateResult {
    if !ALLOWED_UPSTREAM_SERVING_DIGESTS.contains(&sbom.subject_image_ref.as_str()) {
        return hold("serving_sbom", "SBOM subject is not the upstream v0.35.0/v0.36.0 serving image");
    }
    if sbom.format != "CycloneDX" || sbom.component_count == 0 {
        return hold("serving_sbom", "serving SBOM must be non-empty CycloneDX");
    }
    if sbom.fixed_critical_count > 0 || sbom.fixed_high_count > 0 {
        return hold(
            "serving_sbom",
            format!(
                "policy-blocking fixed CVEs present: critical={}, high={}",
                sbom.fixed_critical_count, sbom.fixed_high_count
            ),
        );
    }
    if sbom.sbom_tools_score < 80 {
        return hold("serving_sbom", format!("SBOM quality score {} < 80", sbom.sbom_tools_score));
    }
    ok("serving_sbom", "serving image CycloneDX SBOM meets quality and CVE gates")
}

fn check_gpu_qualification(q: &QualificationEvidence) -> GateResult {
    if !q.executed_on_native_linux_gpu {
        return hold("native_gpu_qualification", "native Linux GPU run not completed");
    }
    if !ALLOWED_UPSTREAM_SERVING_DIGESTS.contains(&q.image_ref.as_str()) {
        return hold("native_gpu_qualification", "non-upstream image substitute rejected");
    }
    if !q.driver_compatible {
        return hold("native_gpu_qualification", "host driver failed CUDA 13.2.1 initialization");
    }
    let abort_or_kv_released = q.worker_abort_counter_incremented || q.worker_kv_cache_released;
    let worker_retired = q.worker_cancel_observed
        && q.worker_running_dropped_to_zero
        && abort_or_kv_released
        && q.worker_tokens_stopped_advancing
        && q.capacity_reuse_ok;
    if q.gateway_streaming_ok && q.auth_refusal_ok && q.model_digest_recorded && worker_retired {
        return ok("native_gpu_qualification", "native GPU streaming, refusal, cancellation, and reuse verified");
    }
    hold("native_gpu_qualification", "incomplete Gateway or worker-side cancellation/reuse evidence")
}

fn check_rollback(rb: &RollbackEvidence) -> GateResult {
    if rb.image_ref != VLLM_033_ROLLBACK_CUDA {
        return hold("v033_rollback", "rollback image does not match pinned v0.33.0 digest");
    }
    if rb.gateway_verified && rb.auth_refusal_verified && rb.streaming_verified {
        return ok("v033_rollback", "v0.33.0 rollback verified through Gateway");
    }
    hold("v033_rollback", "v0.33.0 rollback Gateway checks incomplete")
}

fn check_transport_and_scope(inputs: &GateInputs) -> GateResult {
    if inputs.grpc_cutover_requested && !inputs.grpc_qualified {
        return hold("transport_and_scope", "gRPC cutover requested without separate qualification");
    }
    if !inputs.two_node_ray_nccl_separate || !inputs.pr65_kept_separate {
        return hold("transport_and_scope", "issue #42 and PR #65 must remain separate from this gate");
    }
    ok("transport_and_scope", "HTTP/SSE preserved; gRPC, #42, and PR #65 kept separate")
}

fn ok(gate: &str, reason: impl Into<String>) -> GateResult {
    GateResult { gate: gate.to_string(), decision: GateDecision::Go, reason: reason.into() }
}

fn hold(gate: &str, reason: impl Into<String>) -> GateResult {
    GateResult { gate: gate.to_string(), decision: GateDecision::Hold, reason: reason.into() }
}

pub fn evaluate_release_gates(inputs: &GateInputs) -> GateEvaluation {
    let results = vec![
        check_revision_binding(inputs),
        check_serving_provenance(&inputs.provenance),
        check_serving_sbom(&inputs.sbom),
        check_gpu_qualification(&inputs.gpu_qualification),
        check_rollback(&inputs.rollback),
        check_transport_and_scope(inputs),
    ];
    let blocking_reasons: Vec<String> = results
        .iter()
        .filter(|r| r.decision == GateDecision::Hold)
        .map(|r| format!("{}: {}", r.gate, r.reason))
        .collect();
    let overall = if blocking_reasons.is_empty() { GateDecision::Go } else { GateDecision::Hold };
    GateEvaluation { overall, results, blocking_reasons }
}
