/*
Copyright 2026 CKodex Authors.
Licensed under the Apache License, Version 2.0.
*/

package vllm

import (
	"testing"

	servingv1alpha2 "github.com/ckodex-labs/kserve-llm-operator/api/v1alpha2"
	inferenceruntime "github.com/ckodex-labs/kserve-llm-operator/internal/runtime"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
)

func benchmarkFullVLLMService() *servingv1alpha2.LLMInferenceService {
	svc := &servingv1alpha2.LLMInferenceService{}
	svc.Spec.Engine = "vllm"
	svc.Spec.Model.Name = "bench-model"
	svc.Spec.Parallelism = &servingv1alpha2.ParallelismSpec{
		Tensor: ptr.To(int32(4)), Data: ptr.To(int32(2)), DataLocal: ptr.To(int32(1)),
		Pipeline: ptr.To(int32(2)), Expert: true, EPLBEnabled: true,
	}
	svc.Spec.KVCache = &servingv1alpha2.KVCacheSpec{Dtype: "fp8", SwapSpaceGB: ptr.To(int32(8))}
	svc.Spec.SpeculativeDecoding = &servingv1alpha2.SpeculativeDecodingSpec{
		Method: "mtp", NumTokens: ptr.To(int32(5)), DraftModel: "draft/model",
	}
	svc.Spec.Quantization = &servingv1alpha2.QuantizationSpec{Method: "awq"}
	return svc
}

func BenchmarkAdapterRender(b *testing.B) {
	adapter := Adapter{}
	minimal := inferenceruntime.RenderRequest{
		Service:   &servingv1alpha2.LLMInferenceService{},
		ModelPath: "/mnt/models",
	}
	full := inferenceruntime.RenderRequest{
		Service:      benchmarkFullVLLMService(),
		ModelPath:    "/mnt/models",
		ExistingArgs: []string{"--max-model-len", "8192", "--max-num-seqs", "16"},
	}

	b.Run("minimal", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if len(adapter.Render(minimal).Args) == 0 {
				b.Fatal("expected rendered args")
			}
		}
	})

	b.Run("full_features", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if len(adapter.Render(full).Args) == 0 {
				b.Fatal("expected rendered args")
			}
		}
	})
}

func BenchmarkAdapterValidate(b *testing.B) {
	adapter := Adapter{}
	valid := benchmarkFullVLLMService()
	removed := benchmarkFullVLLMService()
	removed.Spec.Template.Spec.Containers = []corev1.Container{
		{Name: "main", Args: []string{"--disable-cascade-attn"}},
	}

	b.Run("valid_v036", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if errs := adapter.Validate(valid); len(errs) != 0 {
				b.Fatalf("unexpected validation errors: %v", errs)
			}
		}
	})

	b.Run("removed_flag_rejected", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if len(adapter.Validate(removed)) == 0 {
				b.Fatal("expected validation error for removed flag")
			}
		}
	})
}
