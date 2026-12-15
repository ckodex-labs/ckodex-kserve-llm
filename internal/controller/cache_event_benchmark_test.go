// Copyright 2026 CKodex Authors.
// Licensed under the Apache License, Version 2.0.

package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	serving "github.com/ckodex-labs/kserve-llm-operator/api/v1alpha2"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type eventReader struct {
	client.Client
	reader client.Reader
	scan   bool
}

func (r eventReader) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if r.scan {
		return r.reader.List(ctx, list)
	}
	return r.reader.List(ctx, list, opts...)
}

func warmServiceCache(b *testing.B, size int) cache.Cache {
	gv := serving.SchemeGroupVersion
	list := serving.LLMInferenceServiceList{}
	list.APIVersion = gv.String()
	list.Kind = "LLMInferenceServiceList"
	list.ResourceVersion = "1"
	for i := 0; i < size; i++ {
		svc := makeLLMInferenceService(fmt.Sprintf("svc-%d", i), fmt.Sprintf("ns-%d", i%7))
		svc.Spec.Model.URI = fmt.Sprintf("hf://org/model-%d", i%100)
		svc.ResourceVersion = "1"
		list.Items = append(list.Items, *svc)
	}
	body, err := json.Marshal(list)
	require.NoError(b, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if req.URL.Query().Get("watch") == "true" {
			if req.URL.Query().Get("sendInitialEvents") == "true" {
				http.Error(w, "unsupported", http.StatusBadRequest)
				return
			}
			w.(http.Flusher).Flush()
			<-req.Context().Done()
			return
		}
		if _, err := w.Write(body); err != nil {
			b.Log(err)
		}
	}))
	b.Cleanup(server.Close)
	scheme := runtime.NewScheme()
	require.NoError(b, serving.AddToScheme(scheme))
	mapper := meta.NewDefaultRESTMapper([]schema.GroupVersion{gv})
	mapper.Add(gv.WithKind("LLMInferenceService"), meta.RESTScopeNamespace)
	c, err := cache.New(&rest.Config{Host: server.URL}, cache.Options{Scheme: scheme, Mapper: mapper})
	require.NoError(b, err)
	startServiceCache(b, c)
	return c
}

func startServiceCache(b *testing.B, c cache.Cache) {
	ctx, cancel := context.WithCancel(b.Context())
	b.Cleanup(cancel)
	err := c.IndexField(ctx, &serving.LLMInferenceService{}, serviceModelURIField, serviceModelURI)
	require.NoError(b, err)
	done := make(chan error, 1)
	go func() { done <- c.Start(ctx) }()
	b.Cleanup(func() { cancel(); require.NoError(b, <-done) })
	deadline, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	require.True(b, c.WaitForCacheSync(deadline))
}

func BenchmarkCacheEvent(b *testing.B) {
	c := warmServiceCache(b, 1000)
	event := &serving.LocalModelCache{}
	event.Spec.SourceModelURI = "hf://org/model-0"
	for _, mode := range []string{"scan", "current"} {
		b.Run(mode, func(b *testing.B) {
			r := LLMInferenceServiceReconciler{Client: eventReader{reader: c, scan: mode == "scan"}}
			ctx := b.Context()
			b.ReportAllocs()
			for b.Loop() {
				if got := len(r.mapLocalModelCacheToInferenceServices(ctx, event)); got != 10 {
					b.Fatalf("got %d requests", got)
				}
			}
		})
	}
}
