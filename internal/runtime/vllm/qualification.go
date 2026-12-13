/*
Copyright 2026 CKodex Authors.
Licensed under the Apache License, Version 2.0.
*/
package vllm

import (
	"strings"

	inferenceruntime "github.com/ckodex-labs/kserve-llm-operator/internal/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

// RuntimeCandidateVersion opts a single workload into the v0.35 CUDA candidate.
// The ordinary adapter image and the v0.33 qualification profile stay unchanged.
const RuntimeCandidateVersion = "vllm-v0.35.0"

// QualificationImage resolves the immutable image for an explicit qualification profile.
func QualificationImage(profile string) (inferenceruntime.ImageContract, bool) {
	switch profile {
	case RuntimeAcceptanceVersion:
		return (Adapter{}).Image(), true
	case RuntimeCandidateVersion:
		return inferenceruntime.ImageContract{
			Repository: "vllm/vllm-openai",
			Tag:        "v0.35.0",
			Digest:     "sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56",
		}, true
	default:
		return inferenceruntime.ImageContract{}, false
	}
}

// MatchesQualificationImage accepts the exact tag and digest, including a
// registry mirror that preserves the full upstream repository path.
func MatchesQualificationImage(actual string, image inferenceruntime.ImageContract) bool {
	expected := image.Reference()
	return image.Valid() && (actual == expected || strings.HasSuffix(actual, "/"+expected))
}

func validateCandidateArgs(args []string, index int) field.ErrorList {
	var errs field.ErrorList
	for i, arg := range args {
		for _, removed := range []string{"--disable-cascade-attn", "--log-config-file", "--indexer-tp-shard-min-rows"} {
			if matchesLongOption(arg, removed) {
				path := field.NewPath("spec", "template", "spec", "containers").Index(index).Child("args").Index(i)
				errs = append(errs, field.Forbidden(path, removed+" was removed in vLLM v0.35.0"))
				break
			}
		}
	}
	return errs
}
