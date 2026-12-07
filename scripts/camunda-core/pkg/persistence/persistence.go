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

// Package persistence fills the provider.SlotPersistence slot. The values-file
// provider selects a scenario's storage backend (elasticsearch, opensearch,
// rdbms, ...) from the values/persistence/<name>.yaml layer of a scenario
// directory.
package persistence

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"scripts/camunda-core/pkg/provider"
)

// ValuesFileProviderName is the registered name of the values-file provider.
const ValuesFileProviderName = "values-file"

// Env.Settings keys read by the values-file provider.
const (
	SettingValuesDir = "valuesDir"
	SettingName      = "persistence"
)

// Dir is the directory under a scenario's values/ that holds persistence layers.
const Dir = "persistence"

func init() {
	provider.MustRegister(provider.SlotPersistence, ValuesFileProviderName, func() provider.Provider {
		return &ValuesFileProvider{}
	})
}

// ValuesFileProvider resolves values/<Dir>/<name>.yaml under Settings[SettingValuesDir].
type ValuesFileProvider struct{}

// Slot implements provider.Provider.
func (*ValuesFileProvider) Slot() provider.Slot { return provider.SlotPersistence }

// Name implements provider.Provider.
func (*ValuesFileProvider) Name() string { return ValuesFileProviderName }

// Path returns the persistence layer path for env, or "" when no name is set.
func Path(env provider.Env) string {
	name := env.Settings[SettingName]
	if name == "" {
		return ""
	}
	return filepath.Join(env.Settings[SettingValuesDir], Dir, name+".yaml")
}

// Preflight implements provider.Provider.
func (*ValuesFileProvider) Preflight(_ context.Context, env provider.Env) []provider.Finding {
	p := Path(env)
	if p == "" {
		return []provider.Finding{{OK: true, Code: "persistence.unset", Message: "no persistence selected"}}
	}
	if _, err := os.Stat(p); err != nil {
		return []provider.Finding{{
			Code:        "persistence.values-file-missing",
			Message:     fmt.Sprintf("persistence values file not found: %s", p),
			Remediation: "pick a --persistence name that has a file under values/persistence/",
		}}
	}
	return []provider.Finding{{OK: true, Code: "persistence.values-file", Message: p}}
}

// Values implements provider.Provider. A missing file yields an empty layer.
func (*ValuesFileProvider) Values(_ context.Context, env provider.Env) (provider.ValuesLayer, error) {
	p := Path(env)
	if p == "" {
		return provider.ValuesLayer{}, nil
	}
	if _, err := os.Stat(p); err != nil {
		return provider.ValuesLayer{}, nil
	}
	return provider.ValuesLayer{Files: []string{p}}, nil
}

// Prepare implements provider.Provider; the values-file provider has no cluster side effects.
func (*ValuesFileProvider) Prepare(context.Context, provider.Env) error { return nil }

// Describe implements provider.Provider.
func (*ValuesFileProvider) Describe() map[string]any {
	return map[string]any{"slot": string(provider.SlotPersistence), "name": ValuesFileProviderName}
}
