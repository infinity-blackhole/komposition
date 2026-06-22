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
)

// TemplateData is the data available to all template engines.
type TemplateData struct {
	Name         string
	Namespace    string
	Labels       map[string]string
	Annotations  map[string]string
	TemplateKind string
}

// Engine renders a template source into Kubernetes resource YAML.
type Engine interface {
	// Name returns the engine identifier (e.g. "GoTemplate", "CUE").
	Name() string
	// Render evaluates the template with the given data and returns YAML.
	Render(source string, data TemplateData) (string, error)
}

// Registry holds the available template engines.
type Registry struct {
	engines map[string]Engine
}

// NewRegistry creates a registry with the given engines.
func NewRegistry(engines ...Engine) *Registry {
	r := &Registry{engines: make(map[string]Engine, len(engines))}
	for _, e := range engines {
		r.engines[e.Name()] = e
	}
	return r
}

// Get returns the engine by name (case-insensitive), or an error if not found.
func (r *Registry) Get(name string) (Engine, error) {
	// Try exact match first.
	if e, ok := r.engines[name]; ok {
		return e, nil
	}
	// Fall back to case-insensitive match.
	for n, e := range r.engines {
		if strings.EqualFold(n, name) {
			return e, nil
		}
	}
	names := make([]string, 0, len(r.engines))
	for n := range r.engines {
		names = append(names, n)
	}
	return nil, fmt.Errorf("unsupported template engine %q; available: %v", name, names)
}
