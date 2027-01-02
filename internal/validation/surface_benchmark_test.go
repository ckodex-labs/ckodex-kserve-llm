/*
Copyright 2026 CKodex Authors.
Licensed under the Apache License, Version 2.0.
*/

package validation

import (
	"testing"

	servingv1alpha2 "github.com/ckodex-labs/kserve-llm-operator/api/v1alpha2"
	corev1 "k8s.io/api/core/v1"
)

func benchmarkValidVLLMService() *servingv1alpha2.LLMInferenceService {
	svc := &servingv1alpha2.LLMInferenceService{}
	svc.Spec.Engine = "vllm"
	svc.Spec.Model.Name = "bench-model"
	svc.Spec.Model.URI = "pvc://model"
	return svc
}

func BenchmarkValidateLLMInferenceServiceSurface(b *testing.B) {
	valid := benchmarkValidVLLMService()
	invalid := benchmarkValidVLLMService()
	invalid.Spec.Template.Spec.Containers = []corev1.Container{
		{Name: "main", Args: []string{"--disable-cascade-attn"}},
	}

	b.Run("valid_v036", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if errs := ValidateLLMInferenceServiceSurface(valid); len(errs) != 0 {
				b.Fatalf("unexpected surface errors: %v", errs)
			}
		}
	})

	b.Run("removed_flag", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if len(ValidateLLMInferenceServiceSurface(invalid)) == 0 {
				b.Fatal("expected surface validation error")
			}
		}
	})
}

func BenchmarkValidateInferenceRuntime(b *testing.B) {
	valid := benchmarkValidVLLMService()
	b.ReportAllocs()
	for b.Loop() {
		if errs := ValidateInferenceRuntime(valid); len(errs) != 0 {
			b.Fatalf("unexpected runtime errors: %v", errs)
		}
	}
}
