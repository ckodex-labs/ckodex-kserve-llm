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

// RuntimeRollbackVersion requires an explicitly pinned previous image.
const RuntimeRollbackVersion = "vllm-v0.33.0"

// QualificationImage resolves the immutable image for an explicit qualification profile.
func QualificationImage(profile string) (inferenceruntime.ImageContract, bool) {
	switch profile {
	case RuntimeAcceptanceVersion:
		return (Adapter{}).Image(), true
	case RuntimeRollbackVersion:
		return inferenceruntime.ImageContract{
			Repository: "vllm/vllm-openai",
			Tag:        "v0.33.0",
			Digest:     "sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e",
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

func validateRemovedArgs(args []string, index int) field.ErrorList {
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
