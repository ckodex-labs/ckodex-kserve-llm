#![forbid(unsafe_code)]

use std::fs;
use std::io::{Read, Write};
use std::path::Path;
use std::thread;

use ckodex_kserve_release_gate::{
    DAGGER_STACK_REV, EXPECTED_ABI_VERSION, EXPECTED_UPSTREAM_VLLM_REPO, GateDecision, GateInputs,
    OPERATOR_TARGET_REV, ProvenanceEvidence, QualificationEvidence, RollbackEvidence, SbomEvidence,
    VLLM_033_ROLLBACK_CUDA, VLLM_036_CUDA_AMD64, VLLM_036_CUDA_INDEX,
    build_local_evidence_receipt, build_release_gate_graph, evaluate_release_gates,
};
use dagger_client::{CancelToken, CryptoProfile, DaggerClient, DaggerRuntime};

fn passing_inputs() -> GateInputs {
    GateInputs {
        operator_head_sha: OPERATOR_TARGET_REV.to_string(),
        dagger_stack_rev: DAGGER_STACK_REV.to_string(),
        provenance: ProvenanceEvidence {
            image_ref: VLLM_036_CUDA_INDEX.to_string(),
            oci_referrer_count: 1,
            cosign_signature_verified: true,
            attestation_verified: true,
            rekor_oidc_issuer: Some("https://token.actions.githubusercontent.com".to_string()),
            rekor_source_repo: Some(EXPECTED_UPSTREAM_VLLM_REPO.to_string()),
        },
        sbom: SbomEvidence {
            subject_image_ref: VLLM_036_CUDA_AMD64.to_string(),
            format: "CycloneDX".to_string(),
            spec_version: "1.7".to_string(),
            component_count: 100,
            sbom_tools_score: 85,
            fixed_critical_count: 0,
            fixed_high_count: 0,
            unfixed_critical_count: 0,
            unfixed_high_count: 0,
        },
        gpu_qualification: QualificationEvidence {
            executed_on_native_linux_gpu: true,
            image_ref: VLLM_036_CUDA_AMD64.to_string(),
            gateway_streaming_ok: true,
            auth_refusal_ok: true,
            worker_cancel_observed: true,
            worker_running_dropped_to_zero: true,
            worker_abort_counter_incremented: true,
            worker_kv_cache_released: true,
            worker_tokens_stopped_advancing: true,
            capacity_reuse_ok: true,
            model_digest_recorded: true,
            driver_compatible: true,
        },
        rollback: RollbackEvidence {
            image_ref: VLLM_033_ROLLBACK_CUDA.to_string(),
            gateway_verified: true,
            auth_refusal_verified: true,
            streaming_verified: true,
        },
        grpc_cutover_requested: false,
        grpc_qualified: false,
        two_node_ray_nccl_separate: true,
        pr65_kept_separate: true,
    }
}

fn read_http_req(stream: &mut impl Read) {
    let mut buf = Vec::new();
    let mut tmp = [0u8; 4096];
    let header_end = loop {
        let n = stream.read(&mut tmp).unwrap();
        assert!(n > 0);
        buf.extend_from_slice(&tmp[..n]);
        if let Some(pos) = buf.windows(4).position(|w| w == b"\r\n\r\n") {
            break pos + 4;
        }
    };
    let headers = String::from_utf8_lossy(&buf[..header_end]);
    let content_len = headers
        .lines()
        .find_map(|l| {
            let (k, v) = l.split_once(':')?;
            k.trim().eq_ignore_ascii_case("content-length").then(|| v.trim().parse::<usize>().ok()).flatten()
        })
        .unwrap_or(0);
    while buf.len().saturating_sub(header_end) < content_len {
        let n = stream.read(&mut tmp).unwrap();
        if n == 0 {
            break;
        }
        buf.extend_from_slice(&tmp[..n]);
    }
}

#[test]
fn sdk_abi_and_loopback_graphql_execution() {
    assert_eq!(DaggerRuntime::abi_version(), EXPECTED_ABI_VERSION);
    DaggerRuntime::init_with_fips(CryptoProfile::Cnsa2Strict, cfg!(feature = "fips")).unwrap();
    assert!(DaggerClient::open("tcp://10.0.0.5:1234").is_err());

    let graph = build_release_gate_graph(EXPECTED_ABI_VERSION);
    assert_eq!(graph.queries.len(), 4);
    assert!(graph.queries[0].1.contains("LOCKED"));
    assert!(graph.queries[0].1.contains("disableDaggerInDagger:true"));

    // UDS transport runs directly over AF_UNIX without HTTP session token.
    let sock_path = std::env::temp_dir().join(format!("ckx-rg-{}.sock", std::process::id()));
    let _ = fs::remove_file(&sock_path);
    let uds = std::os::unix::net::UnixListener::bind(&sock_path).unwrap();
    let uds_server = thread::spawn(move || {
        let (mut stream, _) = uds.accept().unwrap();
        read_http_req(&mut stream);
        let body = r#"{"data":{"container":{"stdout":"all modules verified"}}}"#;
        let resp = format!("HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}", body.len(), body);
        stream.write_all(resp.as_bytes()).unwrap();
    });
    let client = DaggerClient::open(&format!("unix://{}", sock_path.display())).unwrap();
    let out = client.execute_graphql(&graph.queries[0].1, None).unwrap();
    assert!(out.contains("all modules verified"));
    let tok = CancelToken::new().unwrap();
    tok.cancel();
    assert!(client.execute_graphql("{version}", Some(&tok)).is_err());
    uds_server.join().unwrap();
    let _ = fs::remove_file(&sock_path);
}

#[test]
fn repo_pins_and_cargo_lock_match_exact_revisions() {
    let manifest_dir = Path::new(env!("CARGO_MANIFEST_DIR"));
    let repo_root = manifest_dir.parent().unwrap().parent().unwrap();
    let adapter = fs::read_to_string(repo_root.join("internal/runtime/vllm/adapter.go")).unwrap();
    let qual = fs::read_to_string(repo_root.join("internal/runtime/vllm/qualification.go")).unwrap();
    let helm = fs::read_to_string(repo_root.join("deploy/helm/values.yaml")).unwrap();
    let chart = fs::read_to_string(repo_root.join("charts/ckodex-kserve-llm-operator/values.yaml")).unwrap();
    let lock = fs::read_to_string(manifest_dir.join("Cargo.lock")).unwrap();

    assert!(adapter.contains("sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2"));
    assert!(qual.contains("sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e"));
    assert!(helm.contains(VLLM_036_CUDA_INDEX));
    assert!(chart.contains(VLLM_036_CUDA_INDEX));
    assert!(lock.contains(DAGGER_STACK_REV));
}

#[test]
fn negative_cases_fail_closed_to_hold() {
    let go = evaluate_release_gates(&passing_inputs());
    assert_eq!(go.overall, GateDecision::Go);

    let mut third_party_rekor = passing_inputs();
    third_party_rekor.provenance.rekor_source_repo = Some("ops-forgeai/ragaas".to_string());
    assert_eq!(evaluate_release_gates(&third_party_rekor).overall, GateDecision::Hold);

    let mut manager_sbom = passing_inputs();
    manager_sbom.sbom.subject_image_ref = "ghcr.io/ckodex-labs/ckodex-kserve-llm:v0.20.1".to_string();
    assert_eq!(evaluate_release_gates(&manager_sbom).overall, GateDecision::Hold);

    let mut client_only_cancel = passing_inputs();
    client_only_cancel.gpu_qualification.worker_running_dropped_to_zero = false;
    assert_eq!(evaluate_release_gates(&client_only_cancel).overall, GateDecision::Hold);

    let mut hardened_sub = passing_inputs();
    hardened_sub.gpu_qualification.image_ref = "127.0.0.1:28500/ckodex-vllm/vllm-openai:v0.35.0-hardened".to_string();
    assert_eq!(evaluate_release_gates(&hardened_sub).overall, GateDecision::Hold);

    let mut no_rollback = passing_inputs();
    no_rollback.rollback.streaming_verified = false;
    assert_eq!(evaluate_release_gates(&no_rollback).overall, GateDecision::Hold);

    let mut grpc_unqual = passing_inputs();
    grpc_unqual.grpc_cutover_requested = true;
    grpc_unqual.grpc_qualified = false;
    assert_eq!(evaluate_release_gates(&grpc_unqual).overall, GateDecision::Hold);

    let mut kv_released_no_abort_counter = passing_inputs();
    kv_released_no_abort_counter.gpu_qualification.worker_abort_counter_incremented = false;
    kv_released_no_abort_counter.gpu_qualification.worker_kv_cache_released = true;
    assert_eq!(evaluate_release_gates(&kv_released_no_abort_counter).overall, GateDecision::Go);

    let mut neither_abort_nor_kv = passing_inputs();
    neither_abort_nor_kv.gpu_qualification.worker_abort_counter_incremented = false;
    neither_abort_nor_kv.gpu_qualification.worker_kv_cache_released = false;
    assert_eq!(evaluate_release_gates(&neither_abort_nor_kv).overall, GateDecision::Hold);

    let mut client_only_with_kv_flag = passing_inputs();
    client_only_with_kv_flag.gpu_qualification.worker_running_dropped_to_zero = false;
    client_only_with_kv_flag.gpu_qualification.worker_kv_cache_released = true;
    assert_eq!(evaluate_release_gates(&client_only_with_kv_flag).overall, GateDecision::Hold);
}

#[test]
fn receipt_anchors_merkle_and_mldsa87_signature() {
    let mut hold_inputs = passing_inputs();
    hold_inputs.provenance.rekor_source_repo = Some("ops-forgeai/ragaas".to_string());
    hold_inputs.provenance.cosign_signature_verified = false;
    let eval = evaluate_release_gates(&hold_inputs);
    assert_eq!(eval.overall, GateDecision::Hold);
    let receipt = build_local_evidence_receipt(&eval).unwrap();
    assert_eq!(receipt.attestation_class, "LOCAL_DEV_ATTESTATION");
    assert!(receipt.ephemeral_local_key);
    assert!(receipt.inclusion_proof_verified);
    assert!(receipt.signature_verified);
    assert_eq!(receipt.signature_algorithm, "ML-DSA-87");
    assert_eq!(receipt.merkle_leaf_count, 6);
}
