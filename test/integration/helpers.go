package integration

import (
	corev1 "k8s.io/api/core/v1"
)

// NewTestServiceAccount creates a ServiceAccount for testing.
func NewTestServiceAccount(name, namespace string, annotations map[string]string) *corev1.ServiceAccount {
	return &corev1.ServiceAccount{
		Name:        name,
		Namespace:   namespace,
		Annotations: annotations,
	}
}

// NewTestPod creates a Pod for testing.
func NewTestPod(name, namespace, saName string, annotations map[string]string) *corev1.Pod {
	return &corev1.Pod{
		Name:        name,
		Namespace:   namespace,
		Annotations: annotations,
		Spec: corev1.PodSpec{
			ServiceAccountName: saName,
			Containers: []corev1.Container{
				{
					Name:  "test-container",
					Image: "nginx",
				},
			},
		},
	}
}
