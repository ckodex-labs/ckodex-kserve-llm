/*
Copyright 2026 CKodex Authors.
Licensed under the Apache License, Version 2.0.
*/

package gateway

import (
	"fmt"
	"testing"

	servingv1alpha2 "github.com/ckodex-labs/kserve-llm-operator/api/v1alpha2"
)

func benchmarkSandboxAdapters(count int) []servingv1alpha2.LLMLoraAdapter {
	adapters := make([]servingv1alpha2.LLMLoraAdapter, 0, count)
	for i := range count {
		adapters = append(adapters, servingv1alpha2.LLMLoraAdapter{
			Spec: servingv1alpha2.LLMLoraAdapterSpec{
				Sandbox: &servingv1alpha2.SandboxConfig{
					Enable:      true,
					HeaderValue: fmt.Sprintf("adapter-%d", i),
				},
			},
		})
	}
	return adapters
}

func BenchmarkBuildHTTPRoute(b *testing.B) {
	svc := baseLLMSvc("bench-model")
	adapters := benchmarkSandboxAdapters(5)

	b.Run("no_adapters", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := len(BuildHTTPRoute(svc, nil).Spec.Rules); got != 9 {
				b.Fatalf("got %d rules, want 9", got)
			}
		}
	})

	b.Run("five_sandbox_adapters", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := len(BuildHTTPRoute(svc, adapters).Spec.Rules); got != 54 {
				b.Fatalf("got %d rules, want 54", got)
			}
		}
	})
}

func BenchmarkBuildCanaryHTTPRoute(b *testing.B) {
	svc := baseLLMSvc("canary-model")
	svc.Spec.Canary = &servingv1alpha2.CanarySpec{
		Weight:    20,
		BaseModel: "stable-model",
	}
	b.ReportAllocs()
	for b.Loop() {
		if got := len(BuildCanaryHTTPRoute(svc, nil).Spec.Rules); got != 9 {
			b.Fatalf("got %d rules, want 9", got)
		}
	}
}
