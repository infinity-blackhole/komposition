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
	"text/template"
)

const GoTemplateEngineName = "GoTemplate"

// GoTemplate implements the Engine interface using Go text/template.
type GoTemplate struct{}

func (g GoTemplate) Name() string {
	return GoTemplateEngineName
}

func (g GoTemplate) Render(source string, data TemplateData) (string, error) {
	parsed, err := template.New("template").
		Option("missingkey=error").
		Parse(source)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}

	var rendered strings.Builder
	if err := parsed.Execute(&rendered, data); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}

	return rendered.String(), nil
}
