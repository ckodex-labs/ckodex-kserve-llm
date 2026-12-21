package deployment

import (
	"fmt"
	"strings"

	servingv1alpha2 "github.com/ckodex-labs/kserve-llm-operator/api/v1alpha2"
	"github.com/ckodex-labs/kserve-llm-operator/internal/controller/api"
	inferenceruntime "github.com/ckodex-labs/kserve-llm-operator/internal/runtime"
	runtimeregistry "github.com/ckodex-labs/kserve-llm-operator/internal/runtime/registry"
	vllmruntime "github.com/ckodex-labs/kserve-llm-operator/internal/runtime/vllm"
	"github.com/ckodex-labs/kserve-llm-operator/internal/storage"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
)

func (b *Builder) applyLoraAdapters(loras []servingv1alpha2.LLMLoraAdapter, podSpec *corev1.PodSpec) {
	if len(podSpec.Containers) == 0 {
		return
	}
	c := &podSpec.Containers[0]
	if !hasArg(c.Args, "--enable-lora") {
		c.Args = append(c.Args, "--enable-lora")
	}
	for _, lora := range loras {
		b.addLoraMount(lora, c, podSpec)
	}
}

func (b *Builder) addLoraMount(lora servingv1alpha2.LLMLoraAdapter, c *corev1.Container, podSpec *corev1.PodSpec) {
	name := fmt.Sprintf("lora-%s", lora.Name)
	podSpec.Volumes = append(podSpec.Volumes, corev1.Volume{
		Name: name,
		VolumeSource: corev1.VolumeSource{HostPath: &corev1.HostPathVolumeSource{
			Path: fmt.Sprintf("/tmp/ckodex/models/%s", name), Type: ptr.To(corev1.HostPathDirectoryOrCreate),
		}},
	})
	c.VolumeMounts = append(c.VolumeMounts, corev1.VolumeMount{
		Name: name, MountPath: fmt.Sprintf("%s/lora-%s", api.ModelMountPath, lora.Name), ReadOnly: true,
	})
}

func (b *Builder) applyEngineSelection(llmSvc *servingv1alpha2.LLMInferenceService, podSpec *corev1.PodSpec, hw HardwareType) {
	if len(podSpec.Containers) == 0 {
		return
	}
	c := &podSpec.Containers[0]
	adapter, ok := runtimeregistry.Resolve(llmSvc.Spec.Engine)
	if !ok || len(adapter.Validate(llmSvc)) > 0 || !adapter.Image().Valid() {
		c.Image = ""
		c.Command = nil
		c.Args = nil
		return
	}
	if qualification, requested := llmSvc.Annotations[inferenceruntime.RuntimeQualificationAnnotation]; requested {
		image, supported := vllmruntime.QualificationImage(qualification)
		if adapter.Name() != runtimeregistry.DefaultEngine || !supported || !vllmruntime.MatchesQualificationImage(c.Image, image) {
			c.Image = ""
			c.Command = nil
			c.Args = nil
			return
		}
	}
	if adapter.Name() != runtimeregistry.DefaultEngine {
		// Non-default engines are admitted only against their verified manifest;
		// a vLLM operator default must not leak across the engine boundary.
		c.Image = adapter.Image().Reference()
	} else if c.Image == "" {
		c.Image = b.RuntimeImage
		if c.Image == "" {
			c.Image = api.VLLMImage
		}
	}
	if len(llmSvc.Spec.Template.Spec.Containers) > 0 && llmSvc.Spec.Template.Spec.Containers[0].Image == "" {
		c.Image = platformDefault(c.Image, hw, podSpec.NodeSelector[corev1.LabelArchStable])
	}
	if b.AirGappedMode && b.LocalRegistry != "" {
		c.Image = b.rewriteImage(c.Image)
	}
	rendered := adapter.Render(inferenceruntime.RenderRequest{Service: llmSvc, ExistingArgs: c.Args, ModelPath: api.ModelMountPath})
	c.Args = rendered.Args
}

func (b *Builder) rewriteImage(image string) string {
	if b.LocalRegistry == "" || strings.HasPrefix(image, b.LocalRegistry+"/") {
		return image
	}
	return fmt.Sprintf("%s/%s", b.LocalRegistry, strings.Join(strings.Split(image, "/"), "/"))
}

func (b *Builder) storageResolveAirGap(uri string) string {
	return storage.ResolveAirGappedURI(uri, b.LocalRegistry)
}

// Only narrow built-in indexes when scheduling fixes the target architecture.
// The manager's architecture is independent of the worker's.
func platformDefault(image string, hw HardwareType, arch string) string {
	var digest string
	switch {
	case hw == HardwareNVIDIA && image == api.VLLMImage:
		digest = map[string]string{
			"amd64": "2bc6605febd23ee04e059289f098f85346c403fb43c674df16279ed1aeb7d9ff",
			"arm64": "4f8ede6850009b356bbc25ef0844dbde8fe2583d2b754968ce9776eb4b16e55b",
		}[arch]
	case image == VLLMGenericImage && (hw == HardwareGenericX86 || hw == HardwareAppleSilicon):
		digest = map[string]string{
			"amd64": "5af55dea0e78377c16e1c54d328e6a39134d62ea6c88374fd6bebe2918977a35",
			"arm64": "c3eb008c0ff31c675c057face076405c7a678fb29bb4fe27846c938b984c0511",
		}[arch]
	}
	if digest == "" {
		return image
	}
	tag, _, _ := strings.Cut(image, "@")
	return tag + "@sha256:" + digest
}
