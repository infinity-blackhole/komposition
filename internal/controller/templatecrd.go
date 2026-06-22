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

package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"

	templatesv1alpha1 "github.com/infinity-blackhole/komposition/api/v1alpha1"
)

// TemplateGroup is the API group for template-facing CRDs.
const TemplateGroup = "komposition.io"

// crdNameForKind converts a CamelCase kind to a lowercase plural CRD name.
// e.g. "Database" -> "databases.komposition.io", "Category" -> "categories.komposition.io"
func crdNameForKind(kind string) string {
	lower := strings.ToLower(kind)
	plural := pluralize(lower)
	return plural + "." + TemplateGroup
}

// pluralize returns the lowercase plural of a word.
func pluralize(word string) string {
	// Words ending in "ch", "sh", "ss", "x", "z" → "es"
	if strings.HasSuffix(word, "ch") || strings.HasSuffix(word, "sh") ||
		strings.HasSuffix(word, "ss") || strings.HasSuffix(word, "x") ||
		strings.HasSuffix(word, "z") {
		return word + "es"
	}
	// Words ending in "y" preceded by a consonant → "ies"
	if strings.HasSuffix(word, "y") && len(word) > 1 {
		before := word[len(word)-2]
		if !strings.ContainsRune("aeiou", rune(before)) {
			return word[:len(word)-1] + "ies"
		}
	}
	// If the word already ends in "s" (but not "ss" which was handled above), don't double it.
	if strings.HasSuffix(word, "s") {
		return word
	}
	return word + "s"
}

// templateCRDName returns the CRD name for a CompositionTemplate's template-facing kind.
func templateCRDName(ct *templatesv1alpha1.CompositionTemplate) string {
	return crdNameForKind(ct.Spec.CRD.Spec.Names.Kind)
}

// templateFacingGVK returns the GVK for the template-facing kind.
func templateFacingGVK(ct *templatesv1alpha1.CompositionTemplate) schema.GroupVersionKind {
	return schema.GroupVersionKind{
		Group:   TemplateGroup,
		Version: "v1alpha1",
		Kind:    ct.Spec.CRD.Spec.Names.Kind,
	}
}

// ensureTemplateCRD creates or updates the template-facing CRD for a CompositionTemplate.
func (r *CompositionTemplateReconciler) ensureTemplateCRD(
	ctx context.Context,
	ct *templatesv1alpha1.CompositionTemplate,
) error {
	kind := ct.Spec.CRD.Spec.Names.Kind
	crdName := crdNameForKind(kind)
	plural := crdNameForKind(kind)
	// Remove the group suffix for the plural name.
	plural = strings.SplitN(plural, ".", 2)[0]
	singular := strings.ToLower(kind)
	listKind := kind + "List"

	// Build the schema.
	properties := map[string]apiextensionsv1.JSONSchemaProps{
		"apiVersion": {
			Type:        "string",
			Description: "APIVersion defines the versioned schema.",
		},
		"kind": {
			Type:        "string",
			Description: "Kind is a string value representing the REST resource.",
		},
		"metadata": {
			Type: "object",
		},
		"spec": {
			Type:        "object",
			Description: "Spec defines the template parameters.",
		},
	}

	// Merge validation schema if present.
	// The validation schema is an OpenAPI v3 schema object. We extract
	// its properties and merge them into the CRD's spec properties.
	if ct.Spec.CRD.Spec.Validation != nil && ct.Spec.CRD.Spec.Validation.OpenAPIV3Schema.Raw != nil {
		var customSchema map[string]interface{}
		if err := json.Unmarshal(ct.Spec.CRD.Spec.Validation.OpenAPIV3Schema.Raw, &customSchema); err == nil {
			// Extract the "properties" object from the validation schema.
			if propsRaw, ok := customSchema["properties"].(map[string]interface{}); ok {
				for pk, pv := range propsRaw {
					if pMap, ok := pv.(map[string]interface{}); ok {
						pSchema := apiextensionsv1.JSONSchemaProps{}
						if pt, ok := pMap["type"].(string); ok {
							pSchema.Type = pt
						}
						if pDesc, ok := pMap["description"].(string); ok {
							pSchema.Description = pDesc
						}
						properties[pk] = pSchema
					}
				}
			}
		}
	}

	// Ensure spec has properties.
	if specProp, ok := properties["spec"]; ok {
		if specProp.Properties == nil {
			specProp.Properties = make(map[string]apiextensionsv1.JSONSchemaProps)
		}
	}

	crd := &apiextensionsv1.CustomResourceDefinition{}
	err := r.Get(ctx, types.NamespacedName{Name: crdName}, crd)

	if errors.IsNotFound(err) {
		// Create new CRD.
		crd = &apiextensionsv1.CustomResourceDefinition{
			ObjectMeta: metav1.ObjectMeta{
				Name: crdName,
				Labels: map[string]string{
					"app.kubernetes.io/managed-by": "komposition",
					"komposition.io/template-name": ct.Name,
					"komposition.io/template-uid":  string(ct.UID),
				},
				Annotations: map[string]string{
					"komposition.io/template-namespace": ct.Namespace,
				},
			},
			Spec: apiextensionsv1.CustomResourceDefinitionSpec{
				Group: TemplateGroup,
				Names: apiextensionsv1.CustomResourceDefinitionNames{
					Plural:     plural,
					Singular:   singular,
					Kind:       kind,
					ListKind:   listKind,
					Categories: []string{"komposition"},
				},
				Scope: apiextensionsv1.NamespaceScoped,
				Versions: []apiextensionsv1.CustomResourceDefinitionVersion{
					{
						Name:    "v1alpha1",
						Served:  true,
						Storage: true,
						Schema: &apiextensionsv1.CustomResourceValidation{
							OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
								Type:                   "object",
								XPreserveUnknownFields: boolPtr(true),
								Properties:             properties,
							},
						},
					},
				},
			},
		}

		if err := r.Create(ctx, crd); err != nil {
			return fmt.Errorf("create template CRD %q: %w", crdName, err)
		}
		return nil
	}

	if err != nil {
		return fmt.Errorf("get template CRD %q: %w", crdName, err)
	}

	// Update existing CRD: reconcile labels, annotations, schema, and versions.
	if crd.Labels == nil {
		crd.Labels = make(map[string]string)
	}
	crd.Labels["komposition.io/template-name"] = ct.Name
	crd.Labels["komposition.io/template-uid"] = string(ct.UID)
	if crd.Annotations == nil {
		crd.Annotations = make(map[string]string)
	}
	crd.Annotations["komposition.io/template-namespace"] = ct.Namespace

	// Reconcile the schema for the storage version.
	desiredSchema := &apiextensionsv1.CustomResourceValidation{
		OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
			Type:                   "object",
			XPreserveUnknownFields: boolPtr(true),
			Properties:             properties,
		},
	}

	updated := false
	for i := range crd.Spec.Versions {
		if crd.Spec.Versions[i].Storage {
			if !schemasEqual(crd.Spec.Versions[i].Schema, desiredSchema) {
				crd.Spec.Versions[i].Schema = desiredSchema
				updated = true
			}
		}
	}
	// If no storage version found, set one.
	if len(crd.Spec.Versions) > 0 && !updated {
		hasStorage := false
		for i := range crd.Spec.Versions {
			if crd.Spec.Versions[i].Storage {
				hasStorage = true
				break
			}
		}
		if !hasStorage {
			crd.Spec.Versions[0].Storage = true
			crd.Spec.Versions[0].Schema = desiredSchema
			updated = true
		}
	}

	if updated {
		if err := r.Update(ctx, crd); err != nil {
			return fmt.Errorf("update template CRD %q: %w", crdName, err)
		}
	}

	return nil
}

// schemasEqual performs a shallow comparison of two CRD validation schemas.
func schemasEqual(a, b *apiextensionsv1.CustomResourceValidation) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.OpenAPIV3Schema == nil && b.OpenAPIV3Schema == nil {
		return true
	}
	if a.OpenAPIV3Schema == nil || b.OpenAPIV3Schema == nil {
		return false
	}
	// Compare the raw JSON of the schemas for a deep-ish check.
	aJSON, aErr := json.Marshal(a.OpenAPIV3Schema.Properties)
	bJSON, bErr := json.Marshal(b.OpenAPIV3Schema.Properties)
	if aErr != nil || bErr != nil {
		return false
	}
	return string(aJSON) == string(bJSON)
}

// findTemplateForGVK finds the CompositionTemplate that matches a template-facing GVK.
func (r *CompositionTemplateReconciler) findTemplateForGVK(
	ctx context.Context,
	gvk schema.GroupVersionKind,
	namespace string,
) (*templatesv1alpha1.CompositionTemplate, error) {
	// List CompositionTemplates and match by kind label.
	templates := &templatesv1alpha1.CompositionTemplateList{}
	if err := r.List(ctx, templates); err != nil {
		return nil, fmt.Errorf("list CompositionTemplates: %w", err)
	}

	for i := range templates.Items {
		if templates.Items[i].Spec.CRD.Spec.Names.Kind == gvk.Kind &&
			templates.Items[i].Namespace == namespace {
			return &templates.Items[i], nil
		}
	}

	return nil, fmt.Errorf("no CompositionTemplate found for kind %q in namespace %q",
		gvk.Kind, namespace)
}

func boolPtr(b bool) *bool {
	return &b
}
