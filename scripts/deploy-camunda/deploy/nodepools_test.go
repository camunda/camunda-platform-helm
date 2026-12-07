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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"scripts/deploy-camunda/config"
)

type nodePoolsCase struct {
	platform, infraType, nodePools, preset string
}

func nodePoolsTestFlags(t *testing.T, chartPath string, c nodePoolsCase) *config.RuntimeFlags {
	t.Helper()
	return &config.RuntimeFlags{
		Chart: config.ChartFlags{ChartPath: chartPath},
		Deployment: config.DeploymentFlags{
			ScenarioPath: filepath.Join(chartPath, "test/integration/scenarios/chart-full-setup"),
			Platform:     c.platform, LocalPreset: c.preset, NodePools: c.nodePools,
		},
		Selection: config.SelectionFlags{InfraType: c.infraType},
		EnvFile:   filepath.Join(t.TempDir(), "absent.env"),
	}
}

type preparedFiles struct {
	layers []string
	files  map[string]string
}

func prepareForNodePools(t *testing.T, flags *config.RuntimeFlags) preparedFiles {
	t.Helper()
	scenarioCtx := &ScenarioContext{ScenarioName: "elasticsearch-basic", Namespace: "test", Release: "integration", IngressHost: "camunda.local"}
	prepared, err := prepareScenarioValues(context.Background(), scenarioCtx, flags)
	require.NoError(t, err)
	t.Cleanup(prepared.Cleanup)
	out := preparedFiles{layers: prepared.LayeredFiles, files: map[string]string{}}
	for _, f := range prepared.ValuesFiles {
		rel, err := filepath.Rel(prepared.TempDir, f)
		require.NoError(t, err)
		data, err := os.ReadFile(f)
		require.NoError(t, err)
		out.files[rel] = string(data)
	}
	return out
}

func TestNodePoolsInfraParity(t *testing.T) {
	chartPath, err := filepath.Abs("../../../charts/camunda-platform-8.10")
	require.NoError(t, err)
	infraDir := filepath.Join(chartPath, "test/integration/scenarios/infra")
	entries, err := os.ReadDir(infraDir)
	if err != nil {
		t.Skipf("chart infra values not found: %v", err)
	}
	for _, e := range entries {
		name := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "values-infra-"), ".yaml")
		platform := "gke"
		if rest, ok := strings.CutPrefix(name, "eks-"); ok {
			platform, name = "eks", rest
		}
		t.Run(platform+"/"+name, func(t *testing.T) {
			t.Setenv("CAMUNDA_HOSTNAME", "")
			want := prepareForNodePools(t, nodePoolsTestFlags(t, chartPath, nodePoolsCase{platform, name, "", ""}))
			got := prepareForNodePools(t, nodePoolsTestFlags(t, chartPath, nodePoolsCase{platform, name, "infra", ""}))
			require.Contains(t, want.layers, "../infra/"+e.Name())
			require.Equal(t, want, got)
		})
	}
}

func TestNodePoolsNone(t *testing.T) {
	chartPath, err := filepath.Abs("../../../charts/camunda-platform-8.10")
	require.NoError(t, err)
	if _, err := os.Stat(filepath.Join(chartPath, "test/integration/scenarios/infra")); err != nil {
		t.Skipf("chart infra values not found: %v", err)
	}
	t.Setenv("CAMUNDA_HOSTNAME", "")
	got := prepareForNodePools(t, nodePoolsTestFlags(t, chartPath, nodePoolsCase{"gke", "distroci", "none", ""}))
	require.Equal(t, []string{
		"values/base.yaml",
		"values/identity/basic.yaml",
		"values/persistence/elasticsearch.yaml",
		"values/platform/gke.yaml",
	}, got.layers)
	require.NotContains(t, got.files["merged-scenario-values.yaml"], "nodeSelector")

	for _, nodePools := range []string{"", "none", "infra"} {
		t.Run("kind/"+nodePools, func(t *testing.T) {
			kind := prepareForNodePools(t, nodePoolsTestFlags(t, chartPath, nodePoolsCase{"gke", "", nodePools, "kind"}))
			require.Equal(t, got.layers, kind.layers)
			require.Contains(t, kind.files, "local-preset-kind.yaml")
		})
	}
}

func TestNodePoolsUnknown(t *testing.T) {
	chartPath, err := filepath.Abs("../../../charts/camunda-platform-8.10")
	require.NoError(t, err)
	flags := nodePoolsTestFlags(t, chartPath, nodePoolsCase{"gke", "distroci", "bogus", ""})
	scenarioCtx := &ScenarioContext{ScenarioName: "elasticsearch-basic", Namespace: "test", Release: "integration", IngressHost: "camunda.local"}
	_, err = prepareScenarioValues(context.Background(), scenarioCtx, flags)
	require.ErrorContains(t, err, `--node-pools "bogus"`)
}

func TestNodePoolsPreflightLabels(t *testing.T) {
	chartPath, err := filepath.Abs("../../../charts/camunda-platform-8.10")
	require.NoError(t, err)
	scenarioDir := filepath.Join(chartPath, "test/integration/scenarios/chart-full-setup")
	if _, err := os.Stat(filepath.Join(scenarioDir, "..", "infra")); err != nil {
		t.Skipf("chart infra values not found: %v", err)
	}
	for _, tc := range []struct {
		nodePools string
		want      [][2]string
	}{
		{"", [][2]string{{"workload", "distroci"}}},
		{"infra", [][2]string{{"workload", "distroci"}}},
		{"none", nil},
	} {
		t.Run(tc.nodePools, func(t *testing.T) {
			flags := nodePoolsTestFlags(t, chartPath, nodePoolsCase{"gke", "distroci", tc.nodePools, ""})
			files, err := scenarioLayerFiles(flags, scenarioDir, "elasticsearch-basic")
			require.NoError(t, err)
			require.Equal(t, tc.want, scenarioClusterNeeds(files, nil, false).NodeLabels)
		})
	}
}
