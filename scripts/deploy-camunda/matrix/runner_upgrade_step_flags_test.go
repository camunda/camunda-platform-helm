// Copyright 2026 Camunda Services GmbH
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package matrix

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"scripts/camunda-core/pkg/versionmatrix"
	"scripts/deploy-camunda/config"
)

func noopHook(context.Context) error { return nil }

func parentUpgradeFlags(chartPath string) *config.RuntimeFlags {
	f := &config.RuntimeFlags{}
	f.Chart.ChartPath = chartPath
	f.Chart.Chart = "local"
	f.Chart.ChartRootOverlays = []string{"overlay.yaml"}
	f.Deployment.Flow = "upgrade-patch"
	f.Deployment.ScenarioPath = filepath.Join(chartPath, "test/integration/scenarios/chart-full-setup")
	f.Deployment.ExtraValues = []string{"extra.yaml"}
	f.Deployment.WaitIngressReady = true
	f.Deployment.IngressReadyTimeoutMinutes = 7
	f.Deployment.DeleteNamespaceFirst = true
	f.Test.RunE2ETests = true
	f.Test.RunAllTests = true
	f.Selection.UpgradeFlow = true
	pre := make([]func(context.Context) error, 1, 4)
	pre[0] = noopHook
	post := make([]func(context.Context) error, 1, 4)
	post[0] = noopHook
	f.PreInstallHooks = pre
	f.PostDeployHooks = post
	return f
}

func writeCredentialsManifest(t *testing.T, chartDir string) string {
	t.Helper()
	dir := filepath.Join(chartDir, "test", "integration", "external-secrets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "external-secret-integration-test-credentials.yaml")
	if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBuildStep1Flags(t *testing.T) {
	repoRoot := t.TempDir()
	curChart := filepath.Join(repoRoot, "charts", "camunda-platform-8.10")
	prevChart := filepath.Join(repoRoot, "charts", "camunda-platform-8.9")
	curCreds := writeCredentialsManifest(t, curChart)
	prevCreds := writeCredentialsManifest(t, prevChart)

	tests := []struct {
		name           string
		entry          Entry
		wantAppVersion string
		wantScenario   string
		wantCreds      string
		wantErr        bool
	}{
		{
			name:           "upgrade-patch keeps current version and scenario dir",
			entry:          Entry{Version: "8.10", Flow: "upgrade-patch"},
			wantAppVersion: "8.10",
			wantScenario:   filepath.Join(curChart, "test/integration/scenarios/chart-full-setup"),
			wantCreds:      curCreds,
		},
		{
			name:           "upgrade-minor switches to the previous version",
			entry:          Entry{Version: "8.10", Flow: "upgrade-minor"},
			wantAppVersion: "8.9",
			wantScenario:   filepath.Join(prevChart, "test/integration/scenarios/chart-full-setup"),
			wantCreds:      prevCreds,
		},
		{
			name:    "upgrade-minor with unparsable version fails",
			entry:   Entry{Version: "not-a-version", Flow: "upgrade-minor"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parent := parentUpgradeFlags(curChart)
			snapshot := *parent

			got, appVersion, err := buildStep1Flags(tc.entry, parent, RunOptions{RepoRoot: repoRoot}, "13.4.0")
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got flags %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("buildStep1Flags: %v", err)
			}

			if appVersion != tc.wantAppVersion {
				t.Errorf("app version = %q, want %q", appVersion, tc.wantAppVersion)
			}
			if got.Deployment.ScenarioPath != tc.wantScenario {
				t.Errorf("ScenarioPath = %q, want %q", got.Deployment.ScenarioPath, tc.wantScenario)
			}
			if got.Secrets.CredentialsManifest != tc.wantCreds {
				t.Errorf("CredentialsManifest = %q, want %q", got.Secrets.CredentialsManifest, tc.wantCreds)
			}
			if got.Chart.Chart != versionmatrix.DefaultHelmChartRef || got.Chart.ChartVersion != "13.4.0" || got.Chart.ChartPath != "" {
				t.Errorf("chart = %q@%q path %q, want repo chart %q@13.4.0 without path",
					got.Chart.Chart, got.Chart.ChartVersion, got.Chart.ChartPath, versionmatrix.DefaultHelmChartRef)
			}
			if !got.Chart.SkipDependencyUpdate || got.Chart.ChartRootOverlays != nil {
				t.Errorf("SkipDependencyUpdate = %v, ChartRootOverlays = %v; want true, nil",
					got.Chart.SkipDependencyUpdate, got.Chart.ChartRootOverlays)
			}
			if got.Deployment.Flow != "install" || got.Selection.UpgradeFlow {
				t.Errorf("Flow = %q, UpgradeFlow = %v; want install, false", got.Deployment.Flow, got.Selection.UpgradeFlow)
			}
			if got.Deployment.ExtraValues != nil || got.Deployment.ImageOverrides != nil {
				t.Errorf("ExtraValues = %v, ImageOverrides = %v; want nil", got.Deployment.ExtraValues, got.Deployment.ImageOverrides)
			}
			if got.Test.RunE2ETests || got.Test.RunAllTests {
				t.Errorf("RunE2ETests = %v, RunAllTests = %v; want false", got.Test.RunE2ETests, got.Test.RunAllTests)
			}
			if got.Deployment.WaitIngressReady || got.Deployment.IngressReadyTimeoutMinutes != 0 {
				t.Errorf("WaitIngressReady = %v, IngressReadyTimeoutMinutes = %d; want false, 0",
					got.Deployment.WaitIngressReady, got.Deployment.IngressReadyTimeoutMinutes)
			}
			if !got.Deployment.DeleteNamespaceFirst {
				t.Error("DeleteNamespaceFirst = false, want the parent's true")
			}

			got.PreInstallHooks = append(got.PreInstallHooks, noopHook)
			got.PostDeployHooks = append(got.PostDeployHooks, noopHook)
			assertParentUnchanged(t, parent, &snapshot)
		})
	}
}

func TestBuildStep2Flags(t *testing.T) {
	const preRelease = "orchestration.upgrade.allowPreReleaseImages"

	tests := []struct {
		name    string
		sets    map[string]string
		wantSet map[string]string
	}{
		{
			name:    "nil helm sets",
			wantSet: map[string]string{preRelease: "true"},
		},
		{
			name:    "existing helm sets are kept",
			sets:    map[string]string{"a.b": "c"},
			wantSet: map[string]string{"a.b": "c", preRelease: "true"},
		},
		{
			name:    "explicit false is overridden",
			sets:    map[string]string{preRelease: "false"},
			wantSet: map[string]string{preRelease: "true"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parent := parentUpgradeFlags(t.TempDir())
			parent.Selection.UpgradeFlow = false
			parent.Deployment.ExtraHelmSets = maps.Clone(tc.sets)
			snapshot := *parent

			got := buildStep2Flags(parent)

			if !maps.Equal(got.Deployment.ExtraHelmSets, tc.wantSet) {
				t.Errorf("ExtraHelmSets = %v, want %v", got.Deployment.ExtraHelmSets, tc.wantSet)
			}
			if !maps.Equal(parent.Deployment.ExtraHelmSets, tc.sets) {
				t.Errorf("parent ExtraHelmSets mutated: %v, want %v", parent.Deployment.ExtraHelmSets, tc.sets)
			}
			if !got.Selection.UpgradeFlow || got.Deployment.DeleteNamespaceFirst || got.Deployment.Flow != "install" {
				t.Errorf("UpgradeFlow = %v, DeleteNamespaceFirst = %v, Flow = %q; want true, false, install",
					got.Selection.UpgradeFlow, got.Deployment.DeleteNamespaceFirst, got.Deployment.Flow)
			}
			if got.Chart.ChartPath != parent.Chart.ChartPath || len(got.Deployment.ExtraValues) != 1 {
				t.Errorf("ChartPath = %q, ExtraValues = %v; want parent's local chart and extra values",
					got.Chart.ChartPath, got.Deployment.ExtraValues)
			}

			got.PreInstallHooks = append(got.PreInstallHooks, noopHook)
			got.PostDeployHooks = append(got.PostDeployHooks, noopHook)
			assertParentUnchanged(t, parent, &snapshot)
		})
	}
}

func assertParentUnchanged(t *testing.T, parent, snapshot *config.RuntimeFlags) {
	t.Helper()
	if len(parent.PreInstallHooks) != 1 || len(parent.PostDeployHooks) != 1 {
		t.Errorf("parent hooks = %d pre, %d post; want 1, 1", len(parent.PreInstallHooks), len(parent.PostDeployHooks))
	}
	if cap(parent.PreInstallHooks) > 1 && parent.PreInstallHooks[:2][1] != nil {
		t.Error("appending to the step's PreInstallHooks wrote into the parent's backing array")
	}
	if cap(parent.PostDeployHooks) > 1 && parent.PostDeployHooks[:2][1] != nil {
		t.Error("appending to the step's PostDeployHooks wrote into the parent's backing array")
	}
	if parent.Chart.ChartPath != snapshot.Chart.ChartPath || parent.Chart.Chart != snapshot.Chart.Chart ||
		len(parent.Chart.ChartRootOverlays) != 1 || len(parent.Deployment.ExtraValues) != 1 {
		t.Errorf("parent chart flags changed: %+v", parent.Chart)
	}
	if parent.Deployment.Flow != snapshot.Deployment.Flow ||
		parent.Deployment.ScenarioPath != snapshot.Deployment.ScenarioPath ||
		parent.Deployment.DeleteNamespaceFirst != snapshot.Deployment.DeleteNamespaceFirst ||
		parent.Selection.UpgradeFlow != snapshot.Selection.UpgradeFlow ||
		parent.Test.RunE2ETests != snapshot.Test.RunE2ETests ||
		parent.Secrets.CredentialsManifest != snapshot.Secrets.CredentialsManifest {
		t.Error("parent flags were mutated")
	}
}
