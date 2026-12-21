package validation

import (
	"os"
	"testing"

	servingv1 "github.com/ckodex-labs/kserve-llm-operator/api/v1"
	servingv1alpha2 "github.com/ckodex-labs/kserve-llm-operator/api/v1alpha2"
	inferenceruntime "github.com/ckodex-labs/kserve-llm-operator/internal/runtime"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestVLLM035QualificationSample(t *testing.T) {
	data, err := os.ReadFile("../../config/samples/llminferenceservice_vllm_035_qualification.yaml")
	require.NoError(t, err)
	var hub servingv1.LLMInferenceService
	require.NoError(t, yaml.UnmarshalStrict(data, &hub))
	var base servingv1alpha2.LLMInferenceService
	require.NoError(t, base.ConvertFrom(&hub))
	require.Empty(t, ValidateLLMInferenceServiceSurface(&base))

	for _, tc := range []struct {
		name, image, arg, fieldPath string
	}{
		{name: "tag only", image: "vllm/vllm-openai:v0.35.0", fieldPath: "spec.template.spec.containers[0].image"},
		{name: "wrong digest", image: "vllm/vllm-openai:v0.35.0@sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e", fieldPath: "spec.template.spec.containers[0].image"},
		{name: "removed flag", arg: "--disable-cascade-attn", fieldPath: "spec.template.spec.containers[0].args[0]"},
		{name: "removed flag alias", arg: "--log_config_file=local.json", fieldPath: "spec.template.spec.containers[0].args[0]"},
		{name: "removed indexer setting", arg: "--indexer-tp-shard-min-rows=10", fieldPath: "spec.template.spec.containers[0].args[0]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := base.DeepCopy()
			c := &svc.Spec.Template.Spec.Containers[0]
			if tc.image != "" {
				c.Image = tc.image
			}
			if tc.arg != "" {
				svc.Annotations = nil
				c.Image = ""
				c.Args = []string{tc.arg}
			}
			require.True(t, containsFieldPath(ValidateLLMInferenceServiceSurface(svc), tc.fieldPath))
		})
	}

	t.Run("previous profile cannot qualify new digest", func(t *testing.T) {
		svc := base.DeepCopy()
		svc.Annotations[inferenceruntime.RuntimeQualificationAnnotation] = "vllm-v0.33.0"
		errs := ValidateLLMInferenceServiceSurface(svc)
		require.True(t, containsFieldPath(errs, "spec.template.spec.containers[0].image"))
	})
}
