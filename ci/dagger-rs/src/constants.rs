#![forbid(unsafe_code)]

//! Exact-source revision and immutable image-digest constants.

pub const EXPECTED_ABI_VERSION: u32 = 0x0001_0200;
pub const OPERATOR_TARGET_REV: &str = "dec662daaad6e61c715ee13519eb38d46de850ae";
pub const DAGGER_STACK_REV: &str = "a83c62db0f63259be888605c26a1a5d24bbaf408";
pub const EXPECTED_UPSTREAM_VLLM_REPO: &str = "vllm-project/vllm";

pub const VLLM_035_CUDA_INDEX: &str =
    "vllm/vllm-openai:v0.35.0@sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56";
pub const VLLM_035_CUDA_AMD64: &str =
    "vllm/vllm-openai:v0.35.0@sha256:2bc6605febd23ee04e059289f098f85346c403fb43c674df16279ed1aeb7d9ff";
pub const VLLM_035_CUDA_ARM64: &str =
    "vllm/vllm-openai:v0.35.0@sha256:4f8ede6850009b356bbc25ef0844dbde8fe2583d2b754968ce9776eb4b16e55b";
pub const VLLM_035_CPU_INDEX: &str =
    "vllm/vllm-openai-cpu:v0.35.0@sha256:b7ab9181b53ef5c88629acc750b1a701658b92aa10c4d916cca53d7282308710";
pub const VLLM_035_CPU_AMD64: &str =
    "vllm/vllm-openai-cpu:v0.35.0@sha256:5af55dea0e78377c16e1c54d328e6a39134d62ea6c88374fd6bebe2918977a35";
pub const VLLM_036_CUDA_INDEX: &str =
    "vllm/vllm-openai:v0.36.0@sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2";
pub const VLLM_036_CUDA_AMD64: &str =
    "vllm/vllm-openai:v0.36.0@sha256:c2e25b009b8319d13555ef770547208444d6d5d8ab6eed6ef407871863a32ec1";
pub const VLLM_036_CUDA_ARM64: &str =
    "vllm/vllm-openai:v0.36.0@sha256:9007d5ec6d68eaa46ce396b0c69fa260e970a7ac16be78e89d74c07ebba42fea";
pub const VLLM_036_CPU_INDEX: &str =
    "vllm/vllm-openai-cpu:v0.36.0@sha256:f68ab4301af46098e1127e47b6d8349eb677b587fc5d9a3f67838d77159f9620";
pub const VLLM_036_CPU_AMD64: &str =
    "vllm/vllm-openai-cpu:v0.36.0@sha256:453d726453697120c4cb337f75b51252e8e65134163cc2d06fe215edf907c4eb";
pub const VLLM_036_CPU_ARM64: &str =
    "vllm/vllm-openai-cpu:v0.36.0@sha256:285fc0a44769c35eb97b5e8f024fd3d7226fa3a59c7fff2a3cfdad77e7838d12";

pub const VLLM_035_CPU_ARM64: &str =
    "vllm/vllm-openai-cpu:v0.35.0@sha256:c3eb008c0ff31c675c057face076405c7a678fb29bb4fe27846c938b984c0511";

pub const VLLM_033_ROLLBACK_CUDA: &str =
    "vllm/vllm-openai:v0.33.0@sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e";
pub const VLLM_033_ROLLBACK_CPU: &str =
    "vllm/vllm-openai-cpu:v0.33.0@sha256:87167cf0ec6e1e9607bb1cf9bf618a67d04963236a34bd955ac75b7d31a6edf5";

pub const ALLOWED_UPSTREAM_SERVING_DIGESTS: &[&str] = &[
    VLLM_036_CUDA_INDEX,
    VLLM_036_CUDA_AMD64,
    VLLM_036_CUDA_ARM64,
    VLLM_035_CUDA_INDEX,
    VLLM_035_CUDA_AMD64,
    VLLM_035_CUDA_ARM64,
];

pub const ALLOWED_REKOR_ISSUERS: &[&str] = &["https://token.actions.githubusercontent.com"];

pub const GO_BUILDER_IMAGE: &str =
    "golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e";

pub const SOURCE_EXCLUDES: &[&str] = &[
    ".git/",
    ".dagger/",
    ".cache/",
    "bin/",
    "dist/",
    "target/",
    "node_modules/",
    "console/.next/",
    "console/node_modules/",
    "*.log",
];
