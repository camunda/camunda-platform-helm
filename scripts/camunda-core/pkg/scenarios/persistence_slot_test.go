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

package scenarios

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"scripts/camunda-core/pkg/persistence"
	"scripts/camunda-core/pkg/provider"
)

func TestResolvePathsPersistenceSlotMatchesBuiltin(t *testing.T) {
	scenarioDirs, err := filepath.Glob("../../../../charts/camunda-platform-*/test/integration/scenarios/chart-full-setup")
	if err != nil {
		t.Fatal(err)
	}
	if len(scenarioDirs) == 0 {
		t.Fatal("no chart-full-setup scenario directories found")
	}
	for _, dir := range scenarioDirs {
		names, err := ListPersistence(dir)
		if err != nil {
			t.Fatalf("ListPersistence(%s): %v", dir, err)
		}
		for _, name := range append(names, "does-not-exist") {
			t.Run(filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(dir)))))+"/"+name, func(t *testing.T) {
				cfg := DeploymentConfig{Identity: "keycloak", Persistence: name, Platform: "gke", QA: true}
				builtin, err := cfg.ResolvePaths(dir)
				if err != nil {
					t.Fatalf("builtin ResolvePaths: %v", err)
				}
				cfg.PersistenceProvider = persistence.ValuesFileProviderName
				slot, err := cfg.ResolvePaths(dir)
				if err != nil {
					t.Fatalf("slot ResolvePaths: %v", err)
				}
				if !reflect.DeepEqual(builtin, slot) {
					t.Errorf("slot path differs from builtin path\nbuiltin: %v\nslot:    %v", builtin, slot)
				}
			})
		}
	}
}

func TestResolvePathsUnknownPersistenceProvider(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ValuesDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ValuesDir, "base.yaml"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := DeploymentConfig{Persistence: "elasticsearch", PersistenceProvider: "nope"}
	if _, err := cfg.ResolvePaths(dir); !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("ResolvePaths error = %v, want provider.ErrNotFound", err)
	}
}
