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

package nodepools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"scripts/camunda-core/pkg/provider"
	"scripts/camunda-core/pkg/scenarios"
)

func chartScenarioDirs(t *testing.T) []string {
	t.Helper()
	dirs, err := filepath.Glob("../../../../charts/camunda-platform-*/test/integration/scenarios/chart-full-setup")
	must(t, err)
	var layered []string
	for _, d := range dirs {
		if scenarios.HasLayeredValues(d) {
			layered = append(layered, d)
		}
	}
	if len(layered) == 0 {
		t.Skip("no layered chart scenarios found")
	}
	return layered
}

func infraTypes(t *testing.T, scenarioDir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(scenarioDir, "..", scenarios.InfraDir))
	must(t, err)
	var types []string
	for _, e := range entries {
		name := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "values-infra-"), ".yaml")
		types = append(types, strings.TrimPrefix(name, "eks-"))
	}
	return types
}

func TestRegistered(t *testing.T) {
	equal(t, []string{NameInfra, NameNone}, provider.Names(provider.SlotNodePools))
	for _, name := range []string{NameInfra, NameNone} {
		p, err := provider.New(provider.SlotNodePools, name)
		must(t, err)
		equal(t, provider.SlotNodePools, p.Slot())
		equal(t, name, p.Name())
		must(t, p.Prepare(context.Background(), provider.Env{}))
		equal(t, any(name), p.Describe()["name"])
	}
}

func TestFilesUnknown(t *testing.T) {
	_, err := Files(context.Background(), "bogus", provider.Env{})
	if !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestNoneHasNoFiles(t *testing.T) {
	files, err := Files(context.Background(), NameNone, provider.Env{Settings: map[string]string{SettingInfraType: "distroci"}})
	must(t, err)
	equal(t, 0, len(files))
}

// The slot path (InfraType cleared, NodePoolFiles from the infra provider)
// resolves the same files as the InfraType path for every infra type.
func TestInfraSlotParity(t *testing.T) {
	ctx := context.Background()
	for _, dir := range chartScenarioDirs(t) {
		for _, platform := range []string{"gke", "eks"} {
			for _, infra := range append(infraTypes(t, dir), "", "does-not-exist") {
				t.Run(filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(dir))))+"/"+platform+"/"+infra, func(t *testing.T) {
					old := scenarios.DeploymentConfig{Identity: "keycloak", Persistence: "elasticsearch", Platform: platform, InfraType: infra}
					want, err := old.ResolvePaths(dir)
					must(t, err)

					files, err := Files(ctx, NameInfra, provider.Env{Settings: map[string]string{
						SettingScenarioDir: dir, SettingPlatform: platform, SettingInfraType: infra,
					}})
					must(t, err)
					slot := old
					slot.InfraType = ""
					slot.NodePoolFiles = files
					got, err := slot.ResolvePaths(dir)
					must(t, err)
					equal(t, want, got)
				})
			}
		}
	}
}

func TestInfraPreflight(t *testing.T) {
	dir := chartScenarioDirs(t)[0]
	p, err := provider.New(provider.SlotNodePools, NameInfra)
	must(t, err)
	env := func(infra string) provider.Env {
		return provider.Env{Settings: map[string]string{SettingScenarioDir: dir, SettingPlatform: "gke", SettingInfraType: infra}}
	}
	equal(t, true, p.Preflight(context.Background(), env(""))[0].OK)
	equal(t, true, p.Preflight(context.Background(), env("distroci"))[0].OK)
	f := p.Preflight(context.Background(), env("does-not-exist"))[0]
	if f.OK || f.Remediation == "" {
		t.Fatalf("want a failing finding with remediation, got %+v", f)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func equal[T any](t *testing.T, want, got T) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
