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

package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"scripts/deploy-camunda/catalogue"
	"scripts/deploy-camunda/config"
)

func repoRootForTest(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	return root
}

func resetRootState(t *testing.T) {
	t.Helper()
	origFlags, origConfig, origDebug := flags, configFile, debugFlagsRaw
	t.Cleanup(func() { flags, configFile, debugFlagsRaw = origFlags, origConfig, origDebug })
	flags, configFile, debugFlagsRaw = config.RuntimeFlags{}, "", nil
}

func TestRecipeFlagArgs(t *testing.T) {
	recipe := func(requires ...catalogue.SlotConstraint) catalogue.Recipe {
		return catalogue.Recipe{
			Metadata: catalogue.RecipeMetadata{Name: "r"},
			Spec:     catalogue.RecipeSpec{Chart: catalogue.ChartRef{Version: "8.11", Path: "charts/camunda-platform-8.11"}, Requires: requires},
		}
	}
	gkeInstall := []catalogue.SlotConstraint{{Slot: "platform", OneOf: []string{"gke"}}, {Slot: "flow", OneOf: []string{"install"}}}

	t.Run("defaults are not re-set", func(t *testing.T) {
		got, err := recipeFlagArgs(recipe(gkeInstall...), "regName", "/repo", "", "")
		require.NoError(t, err)
		assert.Equal(t, map[string]string{"chart-path": "/repo/charts/camunda-platform-8.11", "scenario": "regName"}, got)
	})
	t.Run("single non-default value is set", func(t *testing.T) {
		got, err := recipeFlagArgs(recipe(
			catalogue.SlotConstraint{Slot: "platform", OneOf: []string{"eks"}},
			catalogue.SlotConstraint{Slot: "flow", OneOf: []string{"upgrade-patch"}}), "n", "/repo", "", "")
		require.NoError(t, err)
		assert.Equal(t, "eks", got["platform"])
		assert.Equal(t, "upgrade-patch", got["flow"])
	})
	t.Run("several values without default need a flag", func(t *testing.T) {
		_, err := recipeFlagArgs(recipe(catalogue.SlotConstraint{Slot: "flow", OneOf: []string{"upgrade-patch", "upgrade-minor"}}), "n", "/repo", "", "")
		require.ErrorContains(t, err, "pass --flow")
	})
	t.Run("user value must be declared", func(t *testing.T) {
		_, err := recipeFlagArgs(recipe(gkeInstall...), "n", "/repo", "", "eks")
		require.ErrorContains(t, err, `does not support --platform "eks"`)
	})
}

func TestDeployScenarioUnknownNameFailsBeforePrepareDeploy(t *testing.T) {
	resetRootState(t)
	repoRoot := repoRootForTest(t)
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "absent"))
	t.Chdir(t.TempDir())
	root := NewRootCommand()
	root.AddCommand(newDeployCommand(root))
	root.SetArgs([]string{"deploy", "scenario", "elasticserch", "--repo-root", repoRoot})
	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), `unknown scenario "elasticserch"`)
	assert.Contains(t, err.Error(), "elasticsearch (8.10)")
	assert.Contains(t, err.Error(), "elasticsearch (8.11)")
	assert.Contains(t, err.Error(), "list scenarios")
	assert.Nil(t, flags.ChangedFlags, "prepareDeploy must not have run")
	_, statErr := os.Stat(".env")
	assert.True(t, os.IsNotExist(statErr), "nothing may be written before the lookup fails")
}

func runDeployScenario(t *testing.T, args ...string) error {
	t.Helper()
	resetRootState(t)
	repoRoot := repoRootForTest(t)
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "absent"))
	t.Chdir(t.TempDir())
	root := NewRootCommand()
	root.AddCommand(newDeployCommand(root))
	root.SetArgs(append([]string{"deploy", "scenario"}, append(args, "--repo-root", repoRoot)...))
	return root.Execute()
}

func TestDeployScenarioRefusesKeycloakOriginal(t *testing.T) {
	err := runDeployScenario(t, "8.11/keycloak-original-install-tier1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "legacy alias")
	assert.Contains(t, err.Error(), "deploy-camunda matrix run")
	assert.Nil(t, flags.ChangedFlags, "prepareDeploy must not have run")
}

func TestDeployScenarioRejectsRecipeOwnedFlags(t *testing.T) {
	for _, tc := range []struct{ flag, value string }{
		{"scenario", "elasticsearch"},
		{"chart-path", "charts/camunda-platform-8.11"},
	} {
		t.Run("--"+tc.flag, func(t *testing.T) {
			err := runDeployScenario(t, "8.11/elasticsearch", "--"+tc.flag, tc.value)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "--"+tc.flag+" is set by the recipe and cannot be combined with 'deploy scenario'")
			assert.Nil(t, flags.ChangedFlags, "prepareDeploy must not have run")
		})
	}
}

const fakeHelm = `#!/bin/sh
prev=""
i=0
for a in "$@"; do
  echo "$a" >> "$HELM_RECORD/args"
  if [ "$prev" = "-f" ]; then
    i=$((i+1))
    cp "$a" "$HELM_RECORD/values-$i.yaml"
  fi
  prev="$a"
done
`

type renderRecord struct {
	args   []string
	values []string
}

// renderChain runs the root command with --render-templates against a fake
// helm and returns the helm arguments (values files reduced to their base
// names) and the content of every -f file, in order.
func renderChain(t *testing.T, repoRoot, workdir string, args []string) renderRecord {
	t.Helper()
	resetRootState(t)
	record := t.TempDir()
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, "helm"), []byte(fakeHelm), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HELM_RECORD", record)
	t.Chdir(workdir)

	root := NewRootCommand()
	root.AddCommand(newDeployCommand(root))
	common := []string{
		"--render-templates", "--render-output-dir", filepath.Join(workdir, "rendered"),
		"--skip-preflight", "--interactive=false", "-n", "chain", "-r", "chain",
		"--auto-generate-secrets", "--keycloak-realm", "chain", "--ingress-hostname", "chain.example.com",
		"--log-level", "error", "--repo-root", repoRoot, "--skip-dependency-update",
	}
	root.SetArgs(append(args, common...))
	require.NoError(t, root.Execute())

	data, err := os.ReadFile(filepath.Join(record, "args"))
	require.NoError(t, err)
	var rec renderRecord
	prev := ""
	for a := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		if prev == "-f" {
			a = filepath.Base(a)
		}
		rec.args = append(rec.args, a)
		prev = a
	}
	for i := 1; ; i++ {
		content, err := os.ReadFile(filepath.Join(record, fmt.Sprintf("values-%d.yaml", i)))
		if os.IsNotExist(err) {
			break
		}
		require.NoError(t, err)
		rec.values = append(rec.values, string(content))
	}
	return rec
}

func TestDeployScenarioRenderChainMatchesFlagInvocation(t *testing.T) {
	repoRoot := repoRootForTest(t)
	t.Setenv("RDBMS_POSTGRESQL_USERNAME", "u")
	t.Setenv("RDBMS_POSTGRESQL_PASSWORD", "p")
	for _, tc := range []struct{ version, id, registryName string }{
		{"8.10", "elasticsearch", "elasticsearch"},
		{"8.11", "elasticsearch", "elasticsearch"},
		{"8.11", "no-secondary-storage", "noSecondaryStorage"},
	} {
		t.Run(tc.version+"/"+tc.id, func(t *testing.T) {
			workdir := t.TempDir()
			byFlags := renderChain(t, repoRoot, workdir, []string{
				"--chart-path", filepath.Join(repoRoot, "charts", "camunda-platform-"+tc.version),
				"--scenario", tc.registryName,
			})
			byRecipe := renderChain(t, repoRoot, workdir, []string{"deploy", "scenario", tc.version + "/" + tc.id})
			require.NotEmpty(t, byFlags.values)
			assert.Equal(t, byFlags.args, byRecipe.args, "helm arguments incl. ordered -f chain")
			assert.Equal(t, byFlags.values, byRecipe.values, "content of every values file, in order")
		})
	}
}

func TestDeployScenarioDependencyUpdateDefault(t *testing.T) {
	repoRoot := repoRootForTest(t)
	t.Setenv("RDBMS_POSTGRESQL_USERNAME", "u")
	t.Setenv("RDBMS_POSTGRESQL_PASSWORD", "p")
	t.Setenv("CAMUNDA_SKIP_DEPENDENCY_UPDATE", "")
	chartPath := filepath.Join(repoRoot, "charts", "camunda-platform-8.11")
	scenario := []string{"deploy", "scenario", "8.11/elasticsearch"}
	rootDeploy := []string{"--chart-path", chartPath, "--scenario", "elasticsearch"}

	for _, tc := range []struct {
		name     string
		args     []string
		config   string
		wantSkip bool
	}{
		{name: "scenario updates by default", args: scenario, wantSkip: false},
		{name: "scenario respects explicit flag", args: append(slices.Clone(scenario), "--skip-dependency-update"), wantSkip: true},
		{name: "scenario respects config file", args: scenario, config: "skipDependencyUpdate: true\n", wantSkip: true},
		{name: "root default still skips", args: rootDeploy, wantSkip: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetRootState(t)
			workdir, record, bin := t.TempDir(), t.TempDir(), t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(bin, "helm"), []byte(fakeHelm), 0o755))
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("HELM_RECORD", record)
			t.Chdir(workdir)
			args := slices.Clone(tc.args)
			if tc.config != "" {
				cfg := filepath.Join(workdir, "deploy.yaml")
				require.NoError(t, os.WriteFile(cfg, []byte(tc.config), 0o600))
				args = append(args, "--config", cfg)
			}
			root := NewRootCommand()
			root.AddCommand(newDeployCommand(root))
			root.SetArgs(append(args,
				"--render-templates", "--render-output-dir", filepath.Join(workdir, "rendered"),
				"--skip-preflight", "--interactive=false", "-n", "dep", "-r", "dep",
				"--auto-generate-secrets", "--keycloak-realm", "dep", "--ingress-hostname", "dep.example.com",
				"--log-level", "error", "--repo-root", repoRoot,
			))
			require.NoError(t, root.Execute())
			assert.Equal(t, tc.wantSkip, flags.Chart.SkipDependencyUpdate)
		})
	}
}

func renderStdoutWithoutRelease(t *testing.T, repoRoot string, args []string) string {
	t.Helper()
	resetRootState(t)
	workdir := t.TempDir()
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, "helm"), []byte(fakeHelm), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HELM_RECORD", t.TempDir())
	t.Setenv("RDBMS_POSTGRESQL_USERNAME", "u")
	t.Setenv("RDBMS_POSTGRESQL_PASSWORD", "p")
	t.Chdir(workdir)

	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	require.NoError(t, err)
	origStdout := os.Stdout
	os.Stdout = out
	t.Cleanup(func() { os.Stdout = origStdout })

	root := NewRootCommand()
	root.AddCommand(newDeployCommand(root))
	root.SetArgs(append(args,
		"--render-templates", "--render-output-dir", filepath.Join(workdir, "rendered"),
		"--skip-preflight", "--interactive=false", "-n", "chain",
		"--auto-generate-secrets", "--keycloak-realm", "chain", "--ingress-hostname", "chain.example.com",
		"--log-level", "warn", "--repo-root", repoRoot,
	))
	require.NoError(t, root.Execute())
	os.Stdout = origStdout
	require.NoError(t, out.Close())
	data, err := os.ReadFile(out.Name())
	require.NoError(t, err)
	return string(data)
}

func TestDeployScenarioDoesNotWarnAboutRelease(t *testing.T) {
	repoRoot := repoRootForTest(t)
	logs := renderStdoutWithoutRelease(t, repoRoot, []string{"deploy", "scenario", "8.11/elasticsearch"})
	assert.NotContains(t, logs, "--release not set")
	assert.Equal(t, config.DefaultRelease, flags.Deployment.Release)
}

func TestRootDeployStillWarnsAboutRelease(t *testing.T) {
	repoRoot := repoRootForTest(t)
	logs := renderStdoutWithoutRelease(t, repoRoot, []string{
		"--chart-path", filepath.Join(repoRoot, "charts", "camunda-platform-8.11"),
		"--scenario", "elasticsearch",
	})
	assert.Contains(t, logs, "-r/--release not set; the release is named integration")
}
