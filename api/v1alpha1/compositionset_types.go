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
	"k8s.io/apimachinery/pkg/runtime"
)

// CompositionSetSpec defines the desired state of CompositionSet.
type CompositionSetSpec struct {
	// Templates is the list of CompositionTemplate specs managed by this set.
	// Each entry is created as a CompositionTemplate resource owned by the set.
	// +kubebuilder:validation:MinItems=1
	Templates []CompositionSetTemplateEntry `json:"templates"`

	// Parameters are shared across all templates in the set.
	// These are available to all template engines as the top-level params.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Parameters *runtime.RawExtension `json:"parameters,omitempty"`
}

// CompositionSetTemplateEntry defines a single CompositionTemplate to create.
type CompositionSetTemplateEntry struct {
	// Name is the name of the CompositionTemplate resource to create.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// CompositionTemplateSpec is the spec of the CompositionTemplate to create.
	// This is a full CompositionTemplateSpec, not a reference.
	CompositionTemplateSpec `json:",inline"`
}

// CompositionSetStatus defines the observed state of CompositionSet.
type CompositionSetStatus struct {
	// ObservedGeneration is the last generation reconciled by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Templates records the CompositionTemplate resources created by this set.
	// +optional
	Templates []CompositionSetTemplateStatus `json:"templates,omitempty"`

	// Conditions describe the current reconciliation state.
	// +optional
	// +patchMergeKey=type
	// +patchStrategy=merge
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type" protobuf:"bytes,1,rep,name=conditions"`
}

// CompositionSetTemplateStatus tracks a single template created by a CompositionSet.
type CompositionSetTemplateStatus struct {
	// Name is the name of the created CompositionTemplate.
	Name string `json:"name"`

	// UID is the UID of the created CompositionTemplate.
	// +optional
	UID string `json:"uid,omitempty"`

	// Condition is the latest condition for this template.
	// +optional
	Condition CompositionSetTemplateCondition `json:"condition,omitempty"`
}

// CompositionSetTemplateCondition describes the state of a template in a set.
type CompositionSetTemplateCondition string

const (
	// CompositionSetTemplateConditionReady means the template was created successfully.
	CompositionSetTemplateConditionReady CompositionSetTemplateCondition = "Ready"

	// CompositionSetTemplateConditionError means the template failed to be created.
	CompositionSetTemplateConditionError CompositionSetTemplateCondition = "Error"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// CompositionSet is the Schema for the compositionsets API.
type CompositionSet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   CompositionSetSpec   `json:"spec,omitempty"`
	Status CompositionSetStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// CompositionSetList contains a list of CompositionSet.
type CompositionSetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CompositionSet `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CompositionSet{}, &CompositionSetList{})
}
