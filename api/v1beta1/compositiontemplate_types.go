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

package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	v1alpha1 "github.com/infinity-blackhole/komposition/api/v1alpha1"
)

// CompositionTemplate is the v1beta1 version of CompositionTemplate.
// It uses the same types as v1alpha1.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
type CompositionTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   v1alpha1.CompositionTemplateSpec   `json:"spec,omitempty"`
	Status v1alpha1.CompositionTemplateStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type CompositionTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CompositionTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CompositionTemplate{}, &CompositionTemplateList{})
}

// Ensure CompositionTemplate implements runtime.Object.
var _ runtime.Object = &CompositionTemplate{}
