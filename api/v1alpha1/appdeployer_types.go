/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// AppDeployerSpec defines the desired state of AppDeployer
type AppDeployerSpec struct {
	// Image is the container image to run in the managed Deployment.
	// +kubebuilder:validation:MinLength=1
	Image string `json:"image"`

	// Replicas is the desired number of replicas for the managed Deployment.
	// +kubebuilder:default=1
	// +optional
	Replicas int32 `json:"replicas,omitempty"`

	// Port is the container port exposed by the app and Service.
	// +kubebuilder:default=80
	// +optional
	Port int32 `json:"port,omitempty"`
}

// AppDeployerStatus defines the observed state of AppDeployer.
type AppDeployerStatus struct {
	// Ready is true when available replicas match the desired replicas.
	Ready bool `json:"ready,omitempty"`

	// AvailableReplicas is the Deployment status.availableReplicas observed by the controller.
	AvailableReplicas int32 `json:"availableReplicas,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=appdeployers,scope=Namespaced,singular=appdeployer,shortName=ad

// AppDeployer is the Schema for the appdeployers API
type AppDeployer struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of AppDeployer
	// +required
	Spec AppDeployerSpec `json:"spec"`

	// status defines the observed state of AppDeployer
	// +optional
	Status AppDeployerStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// AppDeployerList contains a list of AppDeployer
type AppDeployerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []AppDeployer `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AppDeployer{}, &AppDeployerList{})
}
