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
	"fmt"
	"strings"

	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/encoding/yaml"
)

const CUEEngineName = "CUE"

// CUE implements the Engine interface using CUE.
//
// The template source is expected to be a YAML document that will be
// converted to CUE. Template data is injected as a #Data definition
// that the template can reference.
//
// The template should use CUE-style syntax for nested structures:
//
//	apiVersion: "v1"
//	kind: "ConfigMap"
//	metadata: name: #Data.name + "-config"
//	data: {
//	    kind: #Data.templateKind
//	}
//
// Note: Use braces {} for nested maps. YAML-style indentation alone
// does not create nested scopes in CUE.
type CUE struct{}

func (c CUE) Name() string {
	return CUEEngineName
}

func (c CUE) Render(source string, data TemplateData) (string, error) {
	ctx := cuecontext.New()

	labels := formatMapCUE(data.Labels)
	annotations := formatMapCUE(data.Annotations)

	// Build the CUE program with data as a definition and the
	// template source appended.
	program := fmt.Sprintf(`#Data: {
	name:         %q
	namespace:    %q
	labels:       %s
	annotations:  %s
	templateKind: %q
}

%s`, data.Name, data.Namespace, labels, annotations, data.TemplateKind, source)

	v := ctx.CompileString(program)
	if v.Err() != nil {
		return "", fmt.Errorf("compile CUE program: %w", v.Err())
	}

	out, err := yaml.Encode(v)
	if err != nil {
		return "", fmt.Errorf("encode CUE output as YAML: %w", err)
	}

	result := strings.TrimSpace(string(out))
	if result == "" || result == "null" {
		return "", fmt.Errorf("CUE template produced no output")
	}

	return result, nil
}

func formatMapCUE(m map[string]string) string {
	if len(m) == 0 {
		return "{}"
	}
	parts := make([]string, 0, len(m))
	for k, v := range m {
		parts = append(parts, fmt.Sprintf("%q: %q", k, v))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
