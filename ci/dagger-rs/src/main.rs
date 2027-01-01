#![forbid(unsafe_code)]

use std::env;
use std::fs;
use std::path::PathBuf;
use std::process;

use ckodex_kserve_release_gate::{
    GateInputs, build_local_evidence_receipt, build_release_gate_graph, evaluate_release_gates,
};
use dagger_client::{CryptoProfile, DaggerRuntime};

fn parse_arg(args: &[String], flag: &str) -> Result<PathBuf, String> {
    let idx = args
        .iter()
        .position(|a| a == flag)
        .ok_or_else(|| format!("missing required flag {flag}"))?;
    let val = args
        .get(idx + 1)
        .ok_or_else(|| format!("missing value for flag {flag}"))?;
    Ok(PathBuf::from(val))
}

fn run() -> Result<(), String> {
    let args: Vec<String> = env::args().collect();
    let input_path = parse_arg(&args, "--input")?;
    let out_path = parse_arg(&args, "--out")?;

    DaggerRuntime::init_with_fips(CryptoProfile::Cnsa2Strict, cfg!(feature = "fips"))
        .map_err(|e| format!("init DaggerRuntime: {e}"))?;
    let abi_version = DaggerRuntime::abi_version();
    let graph = build_release_gate_graph(abi_version);

    let raw = fs::read_to_string(&input_path)
        .map_err(|e| format!("read {}: {e}", input_path.display()))?;
    let inputs: GateInputs = serde_json::from_str(&raw)
        .map_err(|e| format!("parse {}: {e}", input_path.display()))?;

    let evaluation = evaluate_release_gates(&inputs);
    let receipt = build_local_evidence_receipt(&evaluation)?;
    let bundle = serde_json::json!({
        "abi_version": format!("0x{abi_version:08x}"),
        "pipeline_queries": graph.queries.iter().map(|(k, _)| *k).collect::<Vec<_>>(),
        "evaluation": evaluation,
        "receipt": receipt,
    });
    let pretty = serde_json::to_string_pretty(&bundle).map_err(|e| e.to_string())?;
    fs::write(&out_path, pretty).map_err(|e| format!("write {}: {e}", out_path.display()))?;
    println!("RELEASE_GATE_VERDICT={:?}", evaluation.overall);
    Ok(())
}

fn main() {
    if let Err(err) = run() {
        eprintln!("ERROR: {err}");
        process::exit(1);
    }
}
