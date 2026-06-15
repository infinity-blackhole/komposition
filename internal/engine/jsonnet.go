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

	jsonnet "github.com/google/go-jsonnet"
)

const JsonnetEngineName = "Jsonnet"

// Jsonnet implements the Engine interface using Jsonnet.
type Jsonnet struct{}

func (j Jsonnet) Name() string {
	return JsonnetEngineName
}

func (j Jsonnet) Render(source string, data TemplateData) (string, error) {
	vm := jsonnet.MakeVM()

	// Inject template data as external variables.
	vm.ExtVar("name", data.Name)
	vm.ExtVar("namespace", data.Namespace)
	vm.ExtVar("templateKind", data.TemplateKind)

	// Build labels/annotations as JSON strings.
	labelsJSON := mapToJSON(data.Labels)
	annotationsJSON := mapToJSON(data.Annotations)
	vm.ExtVar("labels", labelsJSON)
	vm.ExtVar("annotations", annotationsJSON)

	output, err := vm.EvaluateAnonymousSnippet("template", source)
	if err != nil {
		return "", fmt.Errorf("evaluate jsonnet template: %w", err)
	}

	return strings.TrimSpace(output), nil
}

func mapToJSON(m map[string]string) string {
	if len(m) == 0 {
		return "{}"
	}
	var b strings.Builder
	b.WriteString("{")
	first := true
	for k, v := range m {
		if !first {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%q: %q", k, v)
		first = false
	}
	b.WriteString("}")
	return b.String()
}
