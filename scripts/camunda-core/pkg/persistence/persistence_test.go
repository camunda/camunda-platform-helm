// Copyright 2026 Camunda Services GmbH
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package persistence

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"scripts/camunda-core/pkg/provider"
)

func TestValuesFileProviderRegistered(t *testing.T) {
	p, err := provider.New(provider.SlotPersistence, ValuesFileProviderName)
	if err != nil {
		t.Fatalf("provider.New: %v", err)
	}
	if p.Slot() != provider.SlotPersistence || p.Name() != ValuesFileProviderName {
		t.Errorf("got slot %q name %q", p.Slot(), p.Name())
	}
	if err := p.Prepare(context.Background(), provider.Env{}); err != nil {
		t.Errorf("Prepare: %v", err)
	}
	if got := p.Describe()["name"]; got != ValuesFileProviderName {
		t.Errorf("Describe name = %v", got)
	}
}

func TestValuesFileProviderValues(t *testing.T) {
	valuesDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(valuesDir, Dir), 0o755); err != nil {
		t.Fatal(err)
	}
	esPath := filepath.Join(valuesDir, Dir, "elasticsearch.yaml")
	if err := os.WriteFile(esPath, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		selection string
		files     []string
		ok        bool
	}{
		{name: "existing file", selection: "elasticsearch", files: []string{esPath}, ok: true},
		{name: "missing file", selection: "rdbms", files: nil, ok: false},
		{name: "unset", selection: "", files: nil, ok: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := provider.Env{Settings: map[string]string{SettingValuesDir: valuesDir, SettingName: tc.selection}}
			p := &ValuesFileProvider{}
			layer, err := p.Values(context.Background(), env)
			if err != nil {
				t.Fatalf("Values: %v", err)
			}
			if !reflect.DeepEqual(layer.Files, tc.files) || len(layer.Values) != 0 {
				t.Errorf("Values = %+v, want files %v", layer, tc.files)
			}
			findings := p.Preflight(context.Background(), env)
			if len(findings) != 1 || findings[0].OK != tc.ok {
				t.Errorf("Preflight = %+v, want one finding with OK=%v", findings, tc.ok)
			}
		})
	}
}
