package deployment

import (
	"context"
	"os"
	"testing"

	servingv1 "github.com/ckodex-labs/kserve-llm-operator/api/v1"
	servingv1alpha2 "github.com/ckodex-labs/kserve-llm-operator/api/v1alpha2"
	"github.com/ckodex-labs/kserve-llm-operator/internal/controller/api"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"
)

func TestBuildVLLM035CandidateAndKeepDefault(t *testing.T) {
	data, err := os.ReadFile("../../../config/samples/llminferenceservice_vllm_035_qualification.yaml")
	require.NoError(t, err)
	var hub servingv1.LLMInferenceService
	require.NoError(t, yaml.UnmarshalStrict(data, &hub))
	var svc servingv1alpha2.LLMInferenceService
	require.NoError(t, svc.ConvertFrom(&hub))

	base := &Builder{Client: fake.NewClientBuilder().Build()}
	dep := base.Build(context.Background(), &svc, 1, HardwareNVIDIA, nil)
	container := dep.Spec.Template.Spec.Containers[0]
	const candidate = "vllm/vllm-openai:v0.35.0@sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56"
	require.Equal(t, candidate, container.Image)
	require.Empty(t, container.Command)
	require.Equal(t, []string{"--model", api.ModelMountPath}, container.Args[:2])
	require.Contains(t, container.Args, "--disable-fastapi-docs")
	require.NotContains(t, container.Args, "--grpc")
	require.NotContains(t, container.Args, "--kv-transfer-config")
	foundSecret := false
	for _, env := range container.Env {
		if env.Name == "VLLM_API_KEY" {
			require.NotNil(t, env.ValueFrom)
			require.NotNil(t, env.ValueFrom.SecretKeyRef)
			require.Equal(t, "vllm-api-credentials", env.ValueFrom.SecretKeyRef.Name)
			foundSecret = true
		}
	}
	require.True(t, foundSecret)

	mirror := &Builder{Client: base.Client, AirGappedMode: true, LocalRegistry: "registry.local"}
	dep = mirror.Build(context.Background(), &svc, 1, HardwareNVIDIA, nil)
	require.Equal(t, "registry.local/"+candidate, dep.Spec.Template.Spec.Containers[0].Image)

	ordinary := newDefaultBuildService()
	dep = base.Build(context.Background(), ordinary, 1, HardwareNVIDIA, nil)
	require.Equal(t, api.VLLMImage, dep.Spec.Template.Spec.Containers[0].Image)
}
