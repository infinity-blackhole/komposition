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

package webhook

import (
	"testing"

	templatesv1alpha1 "github.com/infinity-blackhole/komposition/api/v1alpha1"
	"github.com/infinity-blackhole/komposition/internal/engine"
)

func newTestWebhook() *CompositionTemplateWebhook {
	return &CompositionTemplateWebhook{
		Engines: engine.NewRegistry(
			engine.GoTemplate{},
			engine.CUE{},
			engine.Jsonnet{},
		),
	}
}

func TestValidateCEL_Empty(t *testing.T) {
	w := newTestWebhook()
	errs := w.validateCEL(nil)
	if len(errs) != 0 {
		t.Errorf("expected no errors for nil CEL rules, got: %v", errs)
	}
}

func TestValidateCEL_ValidExpression(t *testing.T) {
	w := newTestWebhook()
	rules := []templatesv1alpha1.CompositionTemplateCEL{
		{Expression: "params.replicas > 0", Message: "replicas must be positive"},
	}
	errs := w.validateCEL(rules)
	if len(errs) != 0 {
		t.Errorf("expected no errors for valid CEL, got: %v", errs)
	}
}

func TestValidateCEL_InvalidSyntax(t *testing.T) {
	w := newTestWebhook()
	rules := []templatesv1alpha1.CompositionTemplateCEL{
		{Expression: "!!!invalid!!!", Message: "bad syntax"},
	}
	errs := w.validateCEL(rules)
	if len(errs) == 0 {
		t.Error("expected errors for invalid CEL syntax, got none")
	}
}

func TestValidateCEL_WrongReturnType(t *testing.T) {
	w := newTestWebhook()
	rules := []templatesv1alpha1.CompositionTemplateCEL{
		{Expression: "params.name", Message: "must return bool"},
	}
	errs := w.validateCEL(rules)
	if len(errs) == 0 {
		t.Error("expected errors for non-bool return type, got none")
	}
}

func TestValidateCEL_EmptyExpression(t *testing.T) {
	w := newTestWebhook()
	rules := []templatesv1alpha1.CompositionTemplateCEL{
		{Expression: "", Message: "empty expression"},
	}
	errs := w.validateCEL(rules)
	if len(errs) == 0 {
		t.Error("expected errors for empty expression, got none")
	}
}

func TestValidateCEL_MultipleRules(t *testing.T) {
	w := newTestWebhook()
	rules := []templatesv1alpha1.CompositionTemplateCEL{
		{Expression: "params.replicas > 0", Message: "replicas must be positive"},
		{Expression: "params.replicas <= 100", Message: "replicas must be <= 100"},
	}
	errs := w.validateCEL(rules)
	if len(errs) != 0 {
		t.Errorf("expected no errors for valid rules, got: %v", errs)
	}
}

func TestValidateCEL_MixedValidAndInvalid(t *testing.T) {
	w := newTestWebhook()
	rules := []templatesv1alpha1.CompositionTemplateCEL{
		{Expression: "params.replicas > 0", Message: "valid"},
		{Expression: "!!!invalid!!!", Message: "invalid"},
	}
	errs := w.validateCEL(rules)
	if len(errs) != 1 {
		t.Errorf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
}

func TestValidate_KindFormat(t *testing.T) {
	w := newTestWebhook()

	tests := []struct {
		name    string
		kind    string
		wantErr bool
	}{
		{name: "valid kind", kind: "Database", wantErr: false},
		{name: "empty kind", kind: "", wantErr: true},
		{name: "lowercase kind", kind: "database", wantErr: false},
		{name: "with numbers", kind: "Database2", wantErr: false},
		{name: "with special chars", kind: "Data-base", wantErr: true},
		{name: "too long kind", kind: "A" + makeString('B', 63), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ct := &templatesv1alpha1.CompositionTemplate{
				Spec: templatesv1alpha1.CompositionTemplateSpec{
					CRD: templatesv1alpha1.CompositionTemplateCRD{
						Spec: templatesv1alpha1.CompositionTemplateCRDSpec{
							Names: templatesv1alpha1.CompositionTemplateCRDNames{
								Kind: tt.kind,
							},
						},
					},
					Resources: []templatesv1alpha1.CompositionTemplateResource{
						{Engine: "GoTemplate", Source: templatesv1alpha1.CompositionTemplateSource{Template: "test"}},
					},
				},
			}
			errs := w.validate(ct)
			hasKindErr := false
			for _, e := range errs {
				if contains(e, "kind") {
					hasKindErr = true
					break
				}
			}
			if tt.wantErr && !hasKindErr {
				t.Errorf("expected kind error for %q, got: %v", tt.kind, errs)
			}
			if !tt.wantErr && hasKindErr {
				t.Errorf("unexpected kind error for %q: %v", tt.kind, errs)
			}
		})
	}
}

func TestValidate_BuiltInKindConflict(t *testing.T) {
	w := newTestWebhook()

	builtInKinds := []string{"Pod", "Service", "ConfigMap", "Secret", "Deployment"}
	for _, kind := range builtInKinds {
		t.Run(kind, func(t *testing.T) {
			ct := &templatesv1alpha1.CompositionTemplate{
				Spec: templatesv1alpha1.CompositionTemplateSpec{
					CRD: templatesv1alpha1.CompositionTemplateCRD{
						Spec: templatesv1alpha1.CompositionTemplateCRDSpec{
							Names: templatesv1alpha1.CompositionTemplateCRDNames{
								Kind: kind,
							},
						},
					},
					Resources: []templatesv1alpha1.CompositionTemplateResource{
						{Engine: "GoTemplate", Source: templatesv1alpha1.CompositionTemplateSource{Template: "test"}},
					},
				},
			}
			errs := w.validate(ct)
			hasConflict := false
			for _, e := range errs {
				if contains(e, "built-in") {
					hasConflict = true
					break
				}
			}
			if !hasConflict {
				t.Errorf("expected built-in kind conflict for %q, got: %v", kind, errs)
			}
		})
	}
}

func TestValidate_EngineSupport(t *testing.T) {
	w := newTestWebhook()

	tests := []struct {
		name    string
		engine  string
		wantErr bool
	}{
		{name: "GoTemplate", engine: "GoTemplate", wantErr: false},
		{name: "CUE", engine: "CUE", wantErr: false},
		{name: "Jsonnet", engine: "Jsonnet", wantErr: false},
		{name: "gotemplate lowercase", engine: "gotemplate", wantErr: false},
		{name: "unknown engine", engine: "UnknownEngine", wantErr: true},
		{name: "empty engine", engine: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ct := &templatesv1alpha1.CompositionTemplate{
				Spec: templatesv1alpha1.CompositionTemplateSpec{
					CRD: templatesv1alpha1.CompositionTemplateCRD{
						Spec: templatesv1alpha1.CompositionTemplateCRDSpec{
							Names: templatesv1alpha1.CompositionTemplateCRDNames{
								Kind: "TestKind",
							},
						},
					},
					Resources: []templatesv1alpha1.CompositionTemplateResource{
						{Engine: tt.engine, Source: templatesv1alpha1.CompositionTemplateSource{Template: "test"}},
					},
				},
			}
			errs := w.validate(ct)
			hasEngineErr := false
			for _, e := range errs {
				if contains(e, "engine") {
					hasEngineErr = true
					break
				}
			}
			if tt.wantErr && !hasEngineErr {
				t.Errorf("expected engine error for %q, got: %v", tt.engine, errs)
			}
			if !tt.wantErr && hasEngineErr {
				t.Errorf("unexpected engine error for %q: %v", tt.engine, errs)
			}
		})
	}
}

func TestValidate_ResourcePresence(t *testing.T) {
	w := newTestWebhook()

	// No resources.
	ct := &templatesv1alpha1.CompositionTemplate{
		Spec: templatesv1alpha1.CompositionTemplateSpec{
			CRD: templatesv1alpha1.CompositionTemplateCRD{
				Spec: templatesv1alpha1.CompositionTemplateCRDSpec{
					Names: templatesv1alpha1.CompositionTemplateCRDNames{
						Kind: "TestKind",
					},
				},
			},
			Resources: []templatesv1alpha1.CompositionTemplateResource{},
		},
	}
	errs := w.validate(ct)
	if len(errs) == 0 {
		t.Error("expected error for empty resources, got none")
	}

	// Empty template source.
	ct.Spec.Resources = []templatesv1alpha1.CompositionTemplateResource{
		{Engine: "GoTemplate", Source: templatesv1alpha1.CompositionTemplateSource{Template: ""}},
	}
	errs = w.validate(ct)
	hasTemplateErr := false
	for _, e := range errs {
		if contains(e, "template") {
			hasTemplateErr = true
			break
		}
	}
	if !hasTemplateErr {
		t.Errorf("expected template error for empty source, got: %v", errs)
	}
}

func makeString(c byte, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = c
	}
	return string(b)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
