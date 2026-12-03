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

	"scripts/deploy-camunda/config"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestLocalPresetKindDisablesServiceMonitorIngressAndOptimize(t *testing.T) {
	var doc struct {
		ServiceMonitor struct {
			Enabled *bool `yaml:"enabled"`
		} `yaml:"prometheusServiceMonitor"`
		Global struct {
			Ingress struct {
				Enabled *bool `yaml:"enabled"`
			} `yaml:"ingress"`
		} `yaml:"global"`
		Orchestration struct {
			Ingress struct {
				GRPC struct {
					Enabled *bool `yaml:"enabled"`
				} `yaml:"grpc"`
			} `yaml:"ingress"`
		} `yaml:"orchestration"`
		Optimize struct {
			Enabled *bool `yaml:"enabled"`
		} `yaml:"optimize"`
	}
	require.NoError(t, yaml.Unmarshal(localPresets["kind"], &doc))
	for name, v := range map[string]*bool{
		"prometheusServiceMonitor.enabled":   doc.ServiceMonitor.Enabled,
		"global.ingress.enabled":             doc.Global.Ingress.Enabled,
		"orchestration.ingress.grpc.enabled": doc.Orchestration.Ingress.GRPC.Enabled,
		"optimize.enabled":                   doc.Optimize.Enabled,
	} {
		require.NotNil(t, v, name)
		require.False(t, *v, name)
	}
	scenario := []byte("prometheusServiceMonitor:\n  enabled: true\n")
	require.True(t, scenarioClusterNeedsFromDocs([][]byte{scenario}, nil, false).ServiceMonitor)
	require.True(t, scenarioClusterNeedsFromDocs([][]byte{scenario, localPresets["kind"]}, nil, false).empty())
}

func TestLocalPresetUnknown(t *testing.T) {
	_, err := localPresetFile("minikube", t.TempDir())
	require.ErrorContains(t, err, `unknown --local-preset "minikube"`)
}

func TestExtraValuesWithLocalPreset(t *testing.T) {
	dir := t.TempDir()
	flags := &config.RuntimeFlags{Deployment: config.DeploymentFlags{ExtraValues: []string{"mine.yaml"}}}
	got, err := extraValuesWithLocalPreset(flags, dir)
	require.NoError(t, err)
	require.Equal(t, []string{"mine.yaml"}, got)
	require.NoFileExists(t, filepath.Join(dir, "local-preset-kind.yaml"))

	flags.Deployment.LocalPreset = "kind"
	got, err = extraValuesWithLocalPreset(flags, dir)
	require.NoError(t, err)
	require.Equal(t, []string{filepath.Join(dir, "local-preset-kind.yaml"), "mine.yaml"}, got)
}

func TestLocalPresetKindValuesChain810ElasticsearchBasic(t *testing.T) {
	chartPath, err := filepath.Abs("../../../charts/camunda-platform-8.10")
	require.NoError(t, err)
	scenarioDir := filepath.Join(chartPath, "test/integration/scenarios/chart-full-setup")
	if _, err := os.Stat(scenarioDir); err != nil {
		t.Skipf("chart scenarios not found: %v", err)
	}
	for _, preset := range []string{"", "kind"} {
		t.Run("preset="+preset, func(t *testing.T) {
			flags := &config.RuntimeFlags{
				Chart:      config.ChartFlags{ChartPath: chartPath},
				Deployment: config.DeploymentFlags{ScenarioPath: scenarioDir, Platform: "gke", LocalPreset: preset},
				EnvFile:    filepath.Join(t.TempDir(), "absent.env"),
			}
			prepared, err := prepareScenarioValues(context.Background(), &ScenarioContext{ScenarioName: "elasticsearch-basic", Namespace: "test", Release: "integration", IngressHost: "camunda.local"}, flags)
			require.NoError(t, err)
			t.Cleanup(prepared.Cleanup)
			require.Equal(t, []string{
				"values/base.yaml",
				"values/identity/basic.yaml",
				"values/persistence/elasticsearch.yaml",
				"values/platform/gke.yaml",
			}, prepared.LayeredFiles)
			var names []string
			for _, f := range prepared.ValuesFiles {
				rel, err := filepath.Rel(prepared.TempDir, f)
				require.NoError(t, err)
				names = append(names, rel)
			}
			want := []string{"merged-scenario-values.yaml"}
			if preset != "" {
				want = append(want, "local-preset-kind.yaml")
			}
			require.Equal(t, want, names)
		})
	}
}
