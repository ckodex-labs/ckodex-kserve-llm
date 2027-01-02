/*
Copyright 2026 CKodex Authors.
Licensed under the Apache License, Version 2.0.
*/

package reconciler

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func benchmarkMainContainer(image string) corev1.Container {
	return corev1.Container{
		Name:            "main",
		Image:           image,
		ImagePullPolicy: corev1.PullIfNotPresent,
		Args:            []string{"--model", "/mnt/models", "--served-model-name", "bench-llm", "--port", "8000"},
		Env: []corev1.EnvVar{
			{Name: "HF_HUB_OFFLINE", Value: "1"},
			{Name: "TRANSFORMERS_OFFLINE", Value: "1"},
			{Name: "VLLM_LOGGING_LEVEL", Value: "INFO"},
			{Name: "NCCL_DEBUG", Value: "WARN"},
		},
		Ports: []corev1.ContainerPort{{Name: "http", ContainerPort: 8000, Protocol: corev1.ProtocolTCP}},
		ReadinessProbe: &corev1.Probe{
			ProbeHandler: corev1.ProbeHandler{
				HTTPGet: &corev1.HTTPGetAction{Path: "/health", Port: intstr.FromInt32(8000)},
			},
			PeriodSeconds: 10,
		},
		VolumeMounts: []corev1.VolumeMount{{Name: "model-store", MountPath: "/mnt/models", ReadOnly: true}},
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("2"), corev1.ResourceMemory: resource.MustParse("4Gi")},
			Limits:   corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("2"), corev1.ResourceMemory: resource.MustParse("4Gi")},
		},
	}
}

func benchmarkDeployment(image string) *appsv1.Deployment {
	replicas := int32(1)
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "bench-llm",
			Namespace:   "default",
			Labels:      map[string]string{"app.kubernetes.io/managed-by": "ckodex", "app.kubernetes.io/name": "bench-llm"},
			Annotations: map[string]string{"serving.ckodex.com/profile": "default"},
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "bench-llm"}},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						benchmarkMainContainer(image),
						{Name: "vector", Image: "timberio/vector:0.58.0-distroless-static", ImagePullPolicy: corev1.PullIfNotPresent},
					},
					Volumes: []corev1.Volume{
						{Name: "model-store", VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "model", ReadOnly: true}}},
					},
				},
			},
		},
	}
}

func BenchmarkSyncDeployment(b *testing.B) {
	const (
		oldImage = "vllm/vllm-openai:v0.33.0@sha256:d825baf9ce4b1b6bfc5ecc7b79880c7e6748c65a72d697ce3d47607aafa84c6e"
		newImage = "vllm/vllm-openai:v0.36.0@sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2"
	)
	ctx := context.Background()

	b.Run("unchanged", func(b *testing.B) {
		existing := benchmarkDeployment(newImage)
		desired := benchmarkDeployment(newImage)
		b.ReportAllocs()
		for b.Loop() {
			if SyncDeployment(ctx, existing, desired, 1, false) {
				b.Fatal("expected unchanged deployment")
			}
		}
	})

	b.Run("image_changed", func(b *testing.B) {
		existing := benchmarkDeployment(oldImage)
		desired := benchmarkDeployment(newImage)
		oldContainers := existing.Spec.Template.Spec.Containers
		b.ReportAllocs()
		for b.Loop() {
			if !SyncDeployment(ctx, existing, desired, 1, false) {
				b.Fatal("expected changed deployment")
			}
			b.StopTimer()
			existing.Spec.Template.Spec.Containers = oldContainers
			b.StartTimer()
		}
	})
}

func BenchmarkContainersEqual(b *testing.B) {
	const img = "vllm/vllm-openai:v0.36.0@sha256:690e6f539ad5745f0637f6eb0aff180733778e80c3a15fbed66952b131456aa2"
	left := []corev1.Container{benchmarkMainContainer(img)}
	same := []corev1.Container{benchmarkMainContainer(img)}
	diff := []corev1.Container{benchmarkMainContainer(img)}
	diff[0].Env[3].Value = "INFO"

	b.Run("equal", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if !ContainersEqual(left, same) {
				b.Fatal("expected equal containers")
			}
		}
	})

	b.Run("env_diff", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if ContainersEqual(left, diff) {
				b.Fatal("expected container diff")
			}
		}
	})
}
