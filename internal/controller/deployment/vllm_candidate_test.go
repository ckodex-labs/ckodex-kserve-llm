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

func TestBuildVLLM035QualificationAndDefault(t *testing.T) {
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
	require.Equal(t, candidate, dep.Spec.Template.Spec.Containers[0].Image)
}

func TestRollbackAnnotationCannotSupplyAnImage(t *testing.T) {
	svc := newDefaultBuildService()
	svc.Annotations = map[string]string{"serving.ckodex.com/runtime-qualification": "vllm-v0.33.0"}
	base := &Builder{Client: fake.NewClientBuilder().Build()}
	dep := base.Build(context.Background(), svc, 1, HardwareNVIDIA, nil)
	require.Empty(t, dep.Spec.Template.Spec.Containers[0].Image)
}

func TestUnannotatedPlatformDefaults(t *testing.T) {
	base := &Builder{Client: fake.NewClientBuilder().Build(), RuntimeImage: api.VLLMImage}
	for _, tc := range []struct {
		hw          HardwareType
		arch, image string
	}{
		{HardwareNVIDIA, "amd64", "vllm/vllm-openai:v0.35.0@sha256:2bc6605febd23ee04e059289f098f85346c403fb43c674df16279ed1aeb7d9ff"},
		{HardwareNVIDIA, "arm64", "vllm/vllm-openai:v0.35.0@sha256:4f8ede6850009b356bbc25ef0844dbde8fe2583d2b754968ce9776eb4b16e55b"},
		{HardwareGenericX86, "amd64", "vllm/vllm-openai-cpu:v0.35.0@sha256:5af55dea0e78377c16e1c54d328e6a39134d62ea6c88374fd6bebe2918977a35"},
		{HardwareAppleSilicon, "arm64", "vllm/vllm-openai-cpu:v0.35.0@sha256:c3eb008c0ff31c675c057face076405c7a678fb29bb4fe27846c938b984c0511"},
		{HardwareGenericX86, "", "vllm/vllm-openai-cpu:v0.35.0@sha256:b7ab9181b53ef5c88629acc750b1a701658b92aa10c4d916cca53d7282308710"},
	} {
		svc := newDefaultBuildService()
		if tc.arch != "" {
			svc.Spec.Template.Spec.NodeSelector = map[string]string{"kubernetes.io/arch": tc.arch}
		}
		dep := base.Build(context.Background(), svc, 1, tc.hw, nil)
		require.Equal(t, tc.image, dep.Spec.Template.Spec.Containers[0].Image)
	}
}
