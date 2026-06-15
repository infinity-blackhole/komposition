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

package engine

import (
	"strings"
	"testing"
)

func TestGoTemplateEngine_Name(t *testing.T) {
	g := GoTemplate{}
	if g.Name() != GoTemplateEngineName {
		t.Errorf("expected %q, got %q", GoTemplateEngineName, g.Name())
	}
}

func TestGoTemplateEngine_Render(t *testing.T) {
	g := GoTemplate{}
	data := TemplateData{
		Name:         "test-resource",
		Namespace:    "default",
		TemplateKind: "Database",
	}

	source := `apiVersion: v1
kind: ConfigMap
metadata:
  name: "{{ .Name }}-config"
  namespace: "{{ .Namespace }}"
data:
  kind: "{{ .TemplateKind }}"
`
	result, err := g.Render(source, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "test-resource-config") {
		t.Errorf("expected name in output, got: %s", result)
	}
	if !strings.Contains(result, "Database") {
		t.Errorf("expected template kind in output, got: %s", result)
	}
}

func TestGoTemplateEngine_RenderMissingKey(t *testing.T) {
	g := GoTemplate{}
	data := TemplateData{Name: "test"}

	_, err := g.Render("{{ .MissingKey }}", data)
	if err == nil {
		t.Fatal("expected error for missing key, got nil")
	}
}

func TestCUEEngine_Name(t *testing.T) {
	c := CUE{}
	if c.Name() != CUEEngineName {
		t.Errorf("expected %q, got %q", CUEEngineName, c.Name())
	}
}

func TestCUEEngine_Render(t *testing.T) {
	c := CUE{}
	data := TemplateData{
		Name:         "test-resource",
		Namespace:    "default",
		TemplateKind: "Database",
	}

	source := `
apiVersion: "v1"
kind: "ConfigMap"
metadata: name: #Data.name + "-config"
data: {
	"templateKind": #Data.templateKind
}
`
	result, err := c.Render(source, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "test-resource-config") {
		t.Errorf("expected name in output, got: %s", result)
	}
	if !strings.Contains(result, "Database") {
		t.Errorf("expected template kind in output, got: %s", result)
	}
}

func TestJsonnetEngine_Name(t *testing.T) {
	j := Jsonnet{}
	if j.Name() != JsonnetEngineName {
		t.Errorf("expected %q, got %q", JsonnetEngineName, j.Name())
	}
}

func TestJsonnetEngine_Render(t *testing.T) {
	j := Jsonnet{}
	data := TemplateData{
		Name:         "test-resource",
		Namespace:    "default",
		TemplateKind: "Database",
	}

	source := `{
  apiVersion: "v1",
  kind: "ConfigMap",
  metadata: {
    name: std.extVar("name") + "-config",
  },
  data: {
    templateKind: std.extVar("templateKind"),
  },
}`
	result, err := j.Render(source, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "test-resource-config") {
		t.Errorf("expected name in output, got: %s", result)
	}
	if !strings.Contains(result, "Database") {
		t.Errorf("expected template kind in output, got: %s", result)
	}
}

func TestRegistry(t *testing.T) {
	r := NewRegistry(GoTemplate{}, CUE{}, Jsonnet{})

	// Test Get for each engine.
	for _, name := range []string{GoTemplateEngineName, CUEEngineName, JsonnetEngineName} {
		eng, err := r.Get(name)
		if err != nil {
			t.Errorf("unexpected error for engine %q: %v", name, err)
		}
		if eng.Name() != name {
			t.Errorf("expected engine name %q, got %q", name, eng.Name())
		}
	}

	// Test Get for unknown engine.
	_, err := r.Get("UnknownEngine")
	if err == nil {
		t.Fatal("expected error for unknown engine, got nil")
	}
}
