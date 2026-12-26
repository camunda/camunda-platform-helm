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

package deploy

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestProcessCommonValuesResolvesSiblingCommonDir(t *testing.T) {
	t.Parallel()

	scenariosDir := filepath.Join(t.TempDir(), "scenarios")
	scenarioDir := filepath.Join(scenariosDir, "chart-full-setup")
	commonDir := filepath.Join(scenariosDir, "common")
	for _, dir := range []string{scenarioDir, commonDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(commonDir, "values-integration-test.yaml"), []byte("global: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{scenarioDir, scenarioDir + string(filepath.Separator)} {
		got, err := processCommonValues(context.Background(), path, t.TempDir(), "", "", nil)
		if err != nil {
			t.Fatalf("processCommonValues(%q): %v", path, err)
		}
		if len(got) != 1 || filepath.Base(got[0]) != "values-integration-test.yaml" {
			t.Errorf("processCommonValues(%q) = %v, want the common values file", path, got)
		}
	}
}

func TestCommonValuesSourceFilesSkipsAlpha7(t *testing.T) {
	t.Parallel()

	commonDir := t.TempDir()
	for _, name := range []string{"values-integration-test.yaml", "values-integration-test-alpha7.yaml"} {
		if err := os.WriteFile(filepath.Join(commonDir, name), []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := commonValuesSourceFiles(commonDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || filepath.Base(got[0]) != "values-integration-test.yaml" {
		t.Errorf("commonValuesSourceFiles() = %v, want only values-integration-test.yaml", got)
	}
}
