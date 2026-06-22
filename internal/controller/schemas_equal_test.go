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
	"testing"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

func TestSchemasEqual(t *testing.T) {
	tests := []struct {
		name string
		a    *apiextensionsv1.CustomResourceValidation
		b    *apiextensionsv1.CustomResourceValidation
		want bool
	}{
		{
			name: "both nil",
			a:    nil,
			b:    nil,
			want: true,
		},
		{
			name: "a nil b not",
			a:    nil,
			b:    &apiextensionsv1.CustomResourceValidation{},
			want: false,
		},
		{
			name: "b nil a not",
			a:    &apiextensionsv1.CustomResourceValidation{},
			b:    nil,
			want: false,
		},
		{
			name: "both empty",
			a:    &apiextensionsv1.CustomResourceValidation{},
			b:    &apiextensionsv1.CustomResourceValidation{},
			want: true,
		},
		{
			name: "same properties",
			a: &apiextensionsv1.CustomResourceValidation{
				OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
					Properties: map[string]apiextensionsv1.JSONSchemaProps{
						"replicas": {Type: "integer"},
					},
				},
			},
			b: &apiextensionsv1.CustomResourceValidation{
				OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
					Properties: map[string]apiextensionsv1.JSONSchemaProps{
						"replicas": {Type: "integer"},
					},
				},
			},
			want: true,
		},
		{
			name: "different properties",
			a: &apiextensionsv1.CustomResourceValidation{
				OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
					Properties: map[string]apiextensionsv1.JSONSchemaProps{
						"replicas": {Type: "integer"},
					},
				},
			},
			b: &apiextensionsv1.CustomResourceValidation{
				OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
					Properties: map[string]apiextensionsv1.JSONSchemaProps{
						"replicas": {Type: "string"},
					},
				},
			},
			want: false,
		},
		{
			name: "different number of properties",
			a: &apiextensionsv1.CustomResourceValidation{
				OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
					Properties: map[string]apiextensionsv1.JSONSchemaProps{
						"replicas": {Type: "integer"},
						"storage":  {Type: "string"},
					},
				},
			},
			b: &apiextensionsv1.CustomResourceValidation{
				OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
					Properties: map[string]apiextensionsv1.JSONSchemaProps{
						"replicas": {Type: "integer"},
					},
				},
			},
			want: false,
		},
		{
			name: "a has schema b nil inner",
			a: &apiextensionsv1.CustomResourceValidation{
				OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{},
			},
			b: &apiextensionsv1.CustomResourceValidation{
				OpenAPIV3Schema: nil,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := schemasEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("schemasEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}
