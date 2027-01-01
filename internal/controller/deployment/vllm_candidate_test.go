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
	const candidate = "vllm/vllm-openai:v0.36.0@sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2"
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
		{HardwareNVIDIA, "amd64", "vllm/vllm-openai:v0.36.0@sha256:c2e25b009b8319d13555ef770547208444d6d5d8ab6eed6ef407871863a32ec1"},
		{HardwareNVIDIA, "arm64", "vllm/vllm-openai:v0.36.0@sha256:9007d5ec6d68eaa46ce396b0c69fa260e970a7ac16be78e89d74c07ebba42fea"},
		{HardwareGenericX86, "amd64", "vllm/vllm-openai-cpu:v0.36.0@sha256:453d726453697120c4cb337f75b51252e8e65134163cc2d06fe215edf907c4eb"},
		{HardwareAppleSilicon, "arm64", "vllm/vllm-openai-cpu:v0.36.0@sha256:285fc0a44769c35eb97b5e8f024fd3d7226fa3a59c7fff2a3cfdad77e7838d12"},
		{HardwareGenericX86, "", "vllm/vllm-openai-cpu:v0.36.0@sha256:f68ab4301af46098e1127e47b6d8349eb677b587fc5d9a3f67838d77159f9620"},
	} {
		svc := newDefaultBuildService()
		if tc.arch != "" {
			svc.Spec.Template.Spec.NodeSelector = map[string]string{"kubernetes.io/arch": tc.arch}
		}
		dep := base.Build(context.Background(), svc, 1, tc.hw, nil)
		require.Equal(t, tc.image, dep.Spec.Template.Spec.Containers[0].Image)
	}
}
