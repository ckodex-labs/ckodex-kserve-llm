#![forbid(unsafe_code)]

//! Deterministic Dagger 1.0 GraphQL pipeline builder backed by `dagger_client::v1`.

use dagger_client::v1::{
    CacheSharingMode, WithExecOpts, WorkspaceDirectoryOpts,
};

use crate::constants::{GO_BUILDER_IMAGE, SOURCE_EXCLUDES};

#[derive(Debug, Clone)]
pub struct ReleaseGateGraph {
    pub abi_version: u32,
    pub queries: Vec<(&'static str, String)>,
}

fn workspace_opts() -> WorkspaceDirectoryOpts {
    WorkspaceDirectoryOpts {
        exclude: SOURCE_EXCLUDES.iter().map(|s| (*s).to_string()).collect(),
        include: Vec::new(),
        gitignore: Some(true),
    }
}

fn hardened_exec_opts() -> WithExecOpts {
    WithExecOpts {
        disable_dagger_in_dagger: Some(true),
        insecure_root_capabilities: Some(false),
        expand: Some(false),
    }
}

fn format_args(args: &[&str]) -> String {
    let items: Vec<String> = args.iter().map(|a| format!("\"{a}\"")).collect();
    format!("[{}]", items.join(","))
}

fn build_go_step_query(cmd: &[&str]) -> String {
    let opts = workspace_opts();
    let exec_opts = hardened_exec_opts();
    let excl = opts
        .exclude
        .iter()
        .map(|s| format!("\"{s}\""))
        .collect::<Vec<_>>()
        .join(",");
    let dind = exec_opts.disable_dagger_in_dagger.unwrap_or(true);
    let root_caps = exec_opts.insecure_root_capabilities.unwrap_or(false);
    let cache_mode = CacheSharingMode::Locked.as_gql_enum();
    format!(
        "{{container{{from(address:\"{GO_BUILDER_IMAGE}\")\
        {{withMountedCache(path:\"/go/pkg/mod\",cache:{{id:\"go-mod-v035\"}},sharing:{cache_mode})\
        {{withMountedDirectory(path:\"/src\",source:{{exclude:[{excl}],gitignore:true}})\
        {{withWorkdir(path:\"/src\")\
        {{withExec(args:{},disableDaggerInDagger:{dind},insecureRootCapabilities:{root_caps})\
        {{stdout}}}}}}}}}}}}",
        format_args(cmd)
    )
}

/// Builds deterministic, hardened GraphQL queries for the vLLM 0.35 release gates.
pub fn build_release_gate_graph(abi_version: u32) -> ReleaseGateGraph {
    let queries = vec![
        ("go_mod_verify", build_go_step_query(&["go", "mod", "verify"])),
        (
            "vllm_and_gateway_tests",
            build_go_step_query(&[
                "go",
                "test",
                "-race",
                "-count=1",
                "./internal/runtime/vllm/...",
                "./internal/controller/deployment/...",
                "./internal/validation/...",
                "./internal/gateway/...",
                "./internal/compatibility/...",
            ]),
        ),
        (
            "helm_contract",
            build_go_step_query(&["go", "run", "./hack/helm-contract"]),
        ),
        (
            "public_release_contract",
            build_go_step_query(&["go", "test", "-count=1", "./hack/public-release-contract/..."]),
        ),
    ];
    ReleaseGateGraph { abi_version, queries }
}
