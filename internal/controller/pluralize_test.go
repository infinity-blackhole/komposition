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

import "testing"

func TestPluralize(t *testing.T) {
	tests := []struct {
		word   string
		expect string
	}{
		// Regular: add "s".
		{"database", "databases"},
		{"service", "services"},
		{"configmap", "configmaps"},
		// Already ends in "s" — don't double.
		{"appsettings", "appsettings"},
		{"status", "status"},
		// Consonant + "y" → "ies".
		{"category", "categories"},
		{"policy", "policies"},
		{"proxy", "proxies"},
		// Vowel + "y" → "ys".
		{"key", "keys"},
		{"gateway", "gateways"},
		{"endpoint", "endpoints"}, // ends in 't', not 'y'
		// "ch" → "es".
		{"match", "matches"},
		{"switch", "switches"}, // ends in 'h' but not 'ch'/'sh'
		// "sh" → "es".
		{"wish", "wishes"},
		{"dashboard", "dashboards"}, // ends in 'd', not 'sh'
		// "ss" → "es".
		{"class", "classes"},
		{"address", "addresses"}, // ends in 's' already
		// "x" → "es".
		{"box", "boxes"},
		{"proxy", "proxies"}, // ends in 'y', not 'x'
		// "z" → "es".
		{"quiz", "quizes"},
		// Single char.
		{"a", "as"},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			got := pluralize(tt.word)
			if got != tt.expect {
				t.Errorf("pluralize(%q) = %q, want %q", tt.word, got, tt.expect)
			}
		})
	}
}

func TestCrdNameForKind(t *testing.T) {
	tests := []struct {
		kind   string
		expect string
	}{
		// Regular.
		{"Database", "databases.komposition.io"},
		{"AppSettings", "appsettings.komposition.io"},
		// Consonant + "y" → "ies".
		{"Category", "categories.komposition.io"},
		{"Policy", "policies.komposition.io"},
		// Vowel + "y" → "ys".
		{"Key", "keys.komposition.io"},
		{"Gateway", "gateways.komposition.io"},
		// "ch" → "es".
		{"Match", "matches.komposition.io"},
		// "sh" → "es".
		{"Wish", "wishes.komposition.io"},
		// "ss" → "es".
		{"Class", "classes.komposition.io"},
		// "x" → "es".
		{"Box", "boxes.komposition.io"},
		// "z" → "es".
		{"Quiz", "quizes.komposition.io"},
		// Already ends in "s".
		{"Status", "status.komposition.io"},
		// Single word.
		{"WebApp", "webapps.komposition.io"},
		{"ApiService", "apiservices.komposition.io"},
	}

	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			got := crdNameForKind(tt.kind)
			if got != tt.expect {
				t.Errorf("crdNameForKind(%q) = %q, want %q", tt.kind, got, tt.expect)
			}
		})
	}
}
