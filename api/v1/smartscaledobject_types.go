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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// SmartScaledObjectSpec defines the desired state of SmartScaledObject
type SmartScaledObjectSpec struct {
	ScaleTarget ScaleTarget `json:"scaleTarget"`

	Formula string `json:"formula"`

	MinReplicas int32 `json:"minReplicas"`
	MaxReplicas int32 `json:"maxReplicas"`

	Triggers []Trigger `json:"triggers"`

	Predicted *Predicted `json:"predicted,omitempty"`
}

type ScaleTarget struct {
	Name string `json:"name"`
}

type Trigger struct {
	Type     string            `json:"type"`
	Name     string            `json:"name"`
	Metadata map[string]string `json:"metadata"`
}

type Predicted struct {
	Type     string     `json:"type"`
	Schedule []Schedule `json:"schedule"`
}

type Schedule struct {
	Hours    string `json:"hours"`
	Replicas int32  `json:"replicas"`
}

// SmartScaledObjectStatus defines the observed state of SmartScaledObject.
type SmartScaledObjectStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the SmartScaledObject resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// SmartScaledObject is the Schema for the smartscaledobjects API
type SmartScaledObject struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of SmartScaledObject
	// +required
	Spec SmartScaledObjectSpec `json:"spec"`

	// status defines the observed state of SmartScaledObject
	// +optional
	Status SmartScaledObjectStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// SmartScaledObjectList contains a list of SmartScaledObject
type SmartScaledObjectList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []SmartScaledObject `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SmartScaledObject{}, &SmartScaledObjectList{})
}
