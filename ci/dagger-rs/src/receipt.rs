#![forbid(unsafe_code)]

//! RFC 9162 SHA-384 Merkle + local ML-DSA-87 receipt emitter for gate evaluations.

use libdagger_adapters::receipt::{MlDsa87Signer, OFFLINE_BUNDLE_CONTEXT};
use libdagger_domain::{
    Coherence, EvidenceStatus, LifecycleState, MerkleFlightRecorder, Presence, StateVector,
    Valence, sha384_hex, verify_merkle_inclusion_proof,
};
use serde::{Deserialize, Serialize};

use crate::constants::{DAGGER_STACK_REV, OPERATOR_TARGET_REV};
use crate::gates::{GateDecision, GateEvaluation};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ReleaseEvidenceReceipt {
    pub schema: String,
    pub attestation_class: String,
    pub ephemeral_local_key: bool,
    pub operator_head_sha: String,
    pub dagger_stack_rev: String,
    pub overall_decision: GateDecision,
    pub state_vector: String,
    pub merkle_root_sha384: String,
    pub merkle_leaf_count: usize,
    pub inclusion_proof_verified: bool,
    pub signature_algorithm: String,
    pub signature_hex_len: usize,
    pub signature_verified: bool,
    pub verifying_key_hex_len: usize,
    pub payload_sha384: String,
}

fn state_for_decision(overall: GateDecision) -> StateVector {
    match overall {
        GateDecision::Go => StateVector {
            presence: Presence::Present,
            valence: Valence::Positive,
            coherence: Coherence::Coherent,
            evidence_status: EvidenceStatus::Verified,
            lifecycle: LifecycleState::SignedCandidate,
            epoch: 1,
            anti_relations: Vec::new(),
        },
        GateDecision::Hold => StateVector {
            presence: Presence::Present,
            valence: Valence::Negative,
            coherence: Coherence::Decoherent,
            evidence_status: EvidenceStatus::Unverified,
            lifecycle: LifecycleState::Quarantined,
            epoch: 1,
            anti_relations: Vec::new(),
        },
    }
}

fn decode_hex(hex_str: &str) -> Result<Vec<u8>, String> {
    if !hex_str.len().is_multiple_of(2) {
        return Err("verifying key hex has odd length".to_string());
    }
    let bytes = hex_str.as_bytes();
    let mut out = Vec::with_capacity(bytes.len() / 2);
    for pair in bytes.as_chunks::<2>().0 {
        let hi = (pair[0] as char).to_digit(16).ok_or("invalid hex nibble")?;
        let lo = (pair[1] as char).to_digit(16).ok_or("invalid hex nibble")?;
        out.push(((hi << 4) | lo) as u8);
    }
    Ok(out)
}

fn anchor_merkle_root(eval: &GateEvaluation) -> Result<(String, bool), String> {
    let mut recorder = MerkleFlightRecorder::new();
    for res in &eval.results {
        let leaf = serde_json::to_vec(res).map_err(|e| format!("serialize leaf: {e}"))?;
        recorder.append(&leaf);
    }
    let root = recorder.root_hex();
    let proof = recorder
        .inclusion_proof(0)
        .map_err(|e| format!("missing Merkle inclusion proof for leaf 0: {e}"))?;
    let first_leaf = serde_json::to_vec(&eval.results[0]).map_err(|e| e.to_string())?;
    let inclusion_ok = verify_merkle_inclusion_proof(&first_leaf, &proof).is_ok();
    Ok((root, inclusion_ok))
}

fn sign_and_verify_payload(payload_bytes: &[u8]) -> Result<(usize, usize, bool), String> {
    let signer = MlDsa87Signer::generate_random().map_err(|e| format!("ml-dsa keygen: {e}"))?;
    let sig = signer
        .sign_with_context(payload_bytes, OFFLINE_BUNDLE_CONTEXT)
        .map_err(|e| format!("ml-dsa sign: {e}"))?;
    let pk_hex = signer.verifying_key_hex();
    let pk_bytes = decode_hex(&pk_hex)?;
    let sig_ok = MlDsa87Signer::verify_with_context(
        &pk_bytes,
        payload_bytes,
        OFFLINE_BUNDLE_CONTEXT,
        &sig,
    )
    .is_ok();
    Ok((sig.len() * 2, pk_hex.len(), sig_ok))
}

/// Anchors gate verdicts in an RFC 9162 SHA-384 Merkle tree and signs locally
/// with FIPS 204 ML-DSA-87. Explicitly labeled `LOCAL_DEV_ATTESTATION`.
pub fn build_local_evidence_receipt(eval: &GateEvaluation) -> Result<ReleaseEvidenceReceipt, String> {
    if eval.results.is_empty() {
        return Err("cannot emit receipt for empty gate results".to_string());
    }
    let (root, inclusion_ok) = anchor_merkle_root(eval)?;
    let payload = serde_json::json!({
        "operator_head_sha": OPERATOR_TARGET_REV,
        "dagger_stack_rev": DAGGER_STACK_REV,
        "overall": eval.overall,
        "merkle_root_sha384": root,
    });
    let payload_bytes = serde_json::to_vec(&payload).map_err(|e| e.to_string())?;
    let (sig_hex_len, pk_hex_len, sig_ok) = sign_and_verify_payload(&payload_bytes)?;

    Ok(ReleaseEvidenceReceipt {
        schema: "ckodex.kserve.vllm035.release-evidence.v1".to_string(),
        attestation_class: "LOCAL_DEV_ATTESTATION".to_string(),
        ephemeral_local_key: true,
        operator_head_sha: OPERATOR_TARGET_REV.to_string(),
        dagger_stack_rev: DAGGER_STACK_REV.to_string(),
        overall_decision: eval.overall,
        state_vector: format!("{:?}", state_for_decision(eval.overall)),
        merkle_root_sha384: root,
        merkle_leaf_count: eval.results.len(),
        inclusion_proof_verified: inclusion_ok,
        signature_algorithm: "ML-DSA-87".to_string(),
        signature_hex_len: sig_hex_len,
        signature_verified: sig_ok,
        verifying_key_hex_len: pk_hex_len,
        payload_sha384: sha384_hex(&payload_bytes),
    })
}
