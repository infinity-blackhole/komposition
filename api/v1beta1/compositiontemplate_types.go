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
)

// CompositionTemplateSpec defines the desired state of CompositionTemplate.
type CompositionTemplateSpec struct {
	// CRD declares the kind and parameter schema associated with this template.
	CRD CompositionTemplateCRD `json:"crd"`

	// Resources contains Kubernetes manifest templates evaluated by the controller.
	// +kubebuilder:validation:MinItems=1
	Resources []CompositionTemplateResource `json:"resources"`
}

// CompositionTemplateCRD mirrors the Gatekeeper ConstraintTemplate CRD block.
type CompositionTemplateCRD struct {
	// Spec describes the generated template-facing kind.
	Spec CompositionTemplateCRDSpec `json:"spec"`
}

// CompositionTemplateCRDSpec describes the template-facing resource shape.
type CompositionTemplateCRDSpec struct {
	// Names declares the Kubernetes kind represented by this template.
	Names CompositionTemplateCRDNames `json:"names"`

	// Validation declares the OpenAPI schema for parameters.
	// +optional
	Validation *CompositionTemplateValidation `json:"validation,omitempty"`
}

// CompositionTemplateCRDNames declares names for the template-facing kind.
type CompositionTemplateCRDNames struct {
	// Kind is the CamelCase kind represented by this template.
	// +kubebuilder:validation:MinLength:1
	Kind string `json:"kind"`
}

// CompositionTemplateValidation declares the parameter schema.
type CompositionTemplateValidation struct {
	// OpenAPIV3Schema is the schema for the parameters field.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	OpenAPIV3Schema runtime.RawExtension `json:"openAPIV3Schema,omitempty"`

	// CEL expressions that validate the template parameters.
	// Each expression is evaluated against the parameters.
	// If any expression fails, the CompositionTemplate is rejected.
	// +optional
	// +listType=map
	// +listMapKey=expression
	CEL []CompositionTemplateCEL `json:"cel,omitempty"`
}

// CompositionTemplateCEL defines a CEL validation expression.
type CompositionTemplateCEL struct {
	// Expression is the CEL expression to evaluate.
	// Must return a boolean. The expression has access to:
	//   - `params`: the template parameters (map<string, dynamic>)
	// +kubebuilder:validation:MinLength=1
	Expression string `json:"expression"`

	// Message is the error message returned when the expression fails.
	// +optional
	Message string `json:"message,omitempty"`
}

// CompositionTemplateResource defines one rendered Kubernetes resource template.
type CompositionTemplateResource struct {
	// Engine identifies the template language.
	// +kubebuilder:validation:MinLength:1
	Engine string `json:"engine"`

	// Source contains the template source for this code entry.
	Source CompositionTemplateSource `json:"source"`
}

// CompositionTemplateSource contains source code for a template entry.
type CompositionTemplateSource struct {
	// Version identifies the source format version.
	// +optional
	Version string `json:"version,omitempty"`

	// Template is a YAML or JSON Kubernetes manifest rendered with template engines.
	// +kubebuilder:validation:MinLength:1
	Template string `json:"template"`
}

// CompositionTemplateStatus defines the observed state of CompositionTemplate.
type CompositionTemplateStatus struct {
	// ObservedGeneration is the last generation reconciled by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Resources records the rendered resources last applied by the controller.
	// +optional
	Resources []AppliedResource `json:"resources,omitempty"`

	// Conditions describe the current reconciliation state.
	// +optional
	// +patchMergeKey=type
	// +patchStrategy=merge
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type" protobuf:"bytes,1,rep,name=conditions"`
}

// AppliedResource identifies a Kubernetes object applied from a template.
type AppliedResource struct {
	// Template is the resource template entry that produced this object.
	Template string `json:"template"`

	// APIVersion is the rendered object's API version.
	APIVersion string `json:"apiVersion"`

	// Kind is the rendered object's kind.
	Kind string `json:"kind"`

	// Namespace is the rendered object's namespace, when namespaced.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Name is the rendered object's name.
	Name string `json:"name"`

	// UID is the rendered object's Kubernetes UID, set after successful apply.
	// +optional
	UID string `json:"uid,omitempty"`

	// Generation is the observed generation of the rendered object.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// ResourceApplied provides detailed per-resource apply status.
	// +optional
	ResourceApplied `json:"appliedStatus,omitempty"`
}

// ResourceApplied provides detailed per-resource apply status.
type ResourceApplied struct {
	// Condition is the latest condition for this resource during the most recent reconcile.
	Condition ResourceCondition `json:"condition"`

	// LastAppliedTime is the time the resource was last applied.
	// +optional
	LastAppliedTime metav1.Time `json:"lastAppliedTime,omitempty"`

	// LastAppliedHash is a hash of the rendered template that was last applied.
	// +optional
	LastAppliedHash string `json:"lastAppliedHash,omitempty"`

	// Error is the error message, if any, from the last reconcile of this resource.
	Error string `json:"error,omitempty"`
}

// ResourceCondition describes the current state of a resource from a template.
type ResourceCondition string

const (
	ResourceConditionReady       ResourceCondition = "Ready"
	ResourceConditionProgressing ResourceCondition = "Progressing"
	ResourceConditionDegraded    ResourceCondition = "Degraded"
	ResourceConditionPending     ResourceCondition = "Pending"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion

// CompositionTemplate is the Schema for the compositiontemplates API.
type CompositionTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   CompositionTemplateSpec   `json:"spec,omitempty"`
	Status CompositionTemplateStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// CompositionTemplateList contains a list of CompositionTemplate.
type CompositionTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CompositionTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CompositionTemplate{}, &CompositionTemplateList{})
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *CompositionTemplateSpec) DeepCopyInto(out *CompositionTemplateSpec) {
	*out = *in
	in.CRD.DeepCopyInto(&out.CRD)
	if in.Resources != nil {
		in, out := &in.Resources, &out.Resources
		*out = make([]CompositionTemplateResource, len(*in))
		for i := range *in {
			(*in)[i].DeepCopyInto(&(*out)[i])
		}
	}
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new CompositionTemplateSpec.
func (in *CompositionTemplateSpec) DeepCopy() *CompositionTemplateSpec {
	if in == nil {
		return nil
	}
	out := new(CompositionTemplateSpec)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *CompositionTemplateStatus) DeepCopyInto(out *CompositionTemplateStatus) {
	*out = *in
	if in.Resources != nil {
		in, out := &in.Resources, &out.Resources
		*out = make([]AppliedResource, len(*in))
		for i := range *in {
			(*in)[i].DeepCopyInto(&(*out)[i])
		}
	}
	if in.Conditions != nil {
		in, out := &in.Conditions, &out.Conditions
		*out = make([]metav1.Condition, len(*in))
		for i := range *in {
			(*in)[i].DeepCopyInto(&(*out)[i])
		}
	}
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new CompositionTemplateStatus.
func (in *CompositionTemplateStatus) DeepCopy() *CompositionTemplateStatus {
	if in == nil {
		return nil
	}
	out := new(CompositionTemplateStatus)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *CompositionTemplateCRD) DeepCopyInto(out *CompositionTemplateCRD) {
	*out = *in
	in.Spec.DeepCopyInto(&out.Spec)
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new CompositionTemplateCRD.
func (in *CompositionTemplateCRD) DeepCopy() *CompositionTemplateCRD {
	if in == nil {
		return nil
	}
	out := new(CompositionTemplateCRD)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *CompositionTemplateCRDSpec) DeepCopyInto(out *CompositionTemplateCRDSpec) {
	*out = *in
	in.Names.DeepCopyInto(&out.Names)
	if in.Validation != nil {
		in, out := &in.Validation, &out.Validation
		*out = new(CompositionTemplateValidation)
		(*in).DeepCopyInto(*out)
	}
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new CompositionTemplateCRDSpec.
func (in *CompositionTemplateCRDSpec) DeepCopy() *CompositionTemplateCRDSpec {
	if in == nil {
		return nil
	}
	out := new(CompositionTemplateCRDSpec)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *CompositionTemplateCRDNames) DeepCopyInto(out *CompositionTemplateCRDNames) {
	*out = *in
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new CompositionTemplateCRDNames.
func (in *CompositionTemplateCRDNames) DeepCopy() *CompositionTemplateCRDNames {
	if in == nil {
		return nil
	}
	out := new(CompositionTemplateCRDNames)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *CompositionTemplateValidation) DeepCopyInto(out *CompositionTemplateValidation) {
	*out = *in
	in.OpenAPIV3Schema.DeepCopyInto(&out.OpenAPIV3Schema)
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new CompositionTemplateValidation.
func (in *CompositionTemplateValidation) DeepCopy() *CompositionTemplateValidation {
	if in == nil {
		return nil
	}
	out := new(CompositionTemplateValidation)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *CompositionTemplateResource) DeepCopyInto(out *CompositionTemplateResource) {
	*out = *in
	in.Source.DeepCopyInto(&out.Source)
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new CompositionTemplateResource.
func (in *CompositionTemplateResource) DeepCopy() *CompositionTemplateResource {
	if in == nil {
		return nil
	}
	out := new(CompositionTemplateResource)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *CompositionTemplateSource) DeepCopyInto(out *CompositionTemplateSource) {
	*out = *in
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new CompositionTemplateSource.
func (in *CompositionTemplateSource) DeepCopy() *CompositionTemplateSource {
	if in == nil {
		return nil
	}
	out := new(CompositionTemplateSource)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *AppliedResource) DeepCopyInto(out *AppliedResource) {
	*out = *in
	out.ResourceApplied = in.ResourceApplied
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new AppliedResource.
func (in *AppliedResource) DeepCopy() *AppliedResource {
	if in == nil {
		return nil
	}
	out := new(AppliedResource)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto is an autogenerated deepcopy function, copying the receiver, writing into out. in must be non-nil.
func (in *ResourceApplied) DeepCopyInto(out *ResourceApplied) {
	*out = *in
	out.LastAppliedTime = in.LastAppliedTime
}

// DeepCopy is an autogenerated deepcopy function, copying the receiver, creating a new ResourceApplied.
func (in *ResourceApplied) DeepCopy() *ResourceApplied {
	if in == nil {
		return nil
	}
	out := new(ResourceApplied)
	in.DeepCopyInto(out)
	return out
}
