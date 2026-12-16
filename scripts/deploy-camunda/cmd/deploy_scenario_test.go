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
		"--log-level", "error", "--repo-root", repoRoot,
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

func TestDeployScenarioRejectsChartAndVersionFlags(t *testing.T) {
	repoRoot := repoRootForTest(t)
	for _, extra := range [][]string{{"--chart", "camunda/camunda-platform"}, {"--version", "13.0.0"}} {
		t.Run(extra[0], func(t *testing.T) {
			resetRootState(t)
			t.Chdir(t.TempDir())
			root := NewRootCommand()
			root.AddCommand(newDeployCommand(root))
			root.SetArgs(append([]string{"deploy", "scenario", "8.11/elasticsearch", "--repo-root", repoRoot}, extra...))
			err := root.Execute()
			require.ErrorContains(t, err, extra[0]+" is set by the recipe")
		})
	}
}

func TestDeployScenarioIgnoresChartAndVersionFromConfig(t *testing.T) {
	repoRoot := repoRootForTest(t)
	t.Setenv("RDBMS_POSTGRESQL_USERNAME", "u")
	t.Setenv("RDBMS_POSTGRESQL_PASSWORD", "p")
	workdir := t.TempDir()
	cfg := filepath.Join(workdir, "deploy.yaml")
	require.NoError(t, os.WriteFile(cfg, []byte("chart: camunda/camunda-platform\nversion: 13.0.0\n"), 0o644))
	byFlags := renderChain(t, repoRoot, workdir, []string{
		"--chart-path", filepath.Join(repoRoot, "charts", "camunda-platform-8.11"),
		"--scenario", "elasticsearch",
	})
	byRecipe := renderChain(t, repoRoot, workdir, []string{"deploy", "scenario", "8.11/elasticsearch", "--config", cfg})
	assert.Equal(t, byFlags.args, byRecipe.args)
}

func TestDeployScenarioRepoRootFromConfigAndEnv(t *testing.T) {
	repoRoot := repoRootForTest(t)
	t.Setenv("RDBMS_POSTGRESQL_USERNAME", "u")
	t.Setenv("RDBMS_POSTGRESQL_PASSWORD", "p")
	t.Setenv("CAMUNDA_REPO_ROOT", "")
	common := []string{
		"--render-templates", "--skip-preflight", "--interactive=false", "-n", "chain", "-r", "chain",
		"--auto-generate-secrets", "--keycloak-realm", "chain", "--ingress-hostname", "chain.example.com",
		"--log-level", "error",
	}
	run := func(t *testing.T, args ...string) error {
		t.Helper()
		resetRootState(t)
		bin := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(bin, "helm"), []byte("#!/bin/sh\n"), 0o755))
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		workdir := t.TempDir()
		t.Chdir(workdir)
		root := NewRootCommand()
		root.AddCommand(newDeployCommand(root))
		root.SetArgs(append(append([]string{"deploy", "scenario", "8.11/elasticsearch", "--render-output-dir", filepath.Join(workdir, "out")}, args...), common...))
		return root.Execute()
	}
	t.Run("config repoRoot", func(t *testing.T) {
		cfg := filepath.Join(t.TempDir(), "deploy.yaml")
		require.NoError(t, os.WriteFile(cfg, []byte("repoRoot: "+repoRoot+"\n"), 0o644))
		require.NoError(t, run(t, "--config", cfg))
	})
	t.Run("CAMUNDA_REPO_ROOT", func(t *testing.T) {
		t.Setenv("CAMUNDA_REPO_ROOT", repoRoot)
		require.NoError(t, run(t, "--config", filepath.Join(t.TempDir(), "absent.yaml")))
	})
}

func TestDeployScenarioValidatesEffectiveFlowAndPlatform(t *testing.T) {
	repoRoot := repoRootForTest(t)
	run := func(t *testing.T, args ...string) error {
		t.Helper()
		resetRootState(t)
		t.Chdir(t.TempDir())
		root := NewRootCommand()
		root.AddCommand(newDeployCommand(root))
		root.SetArgs(append([]string{"deploy", "scenario", "8.11/elasticsearch", "--repo-root", repoRoot}, args...))
		return root.Execute()
	}
	writeConfig := func(t *testing.T, content string) string {
		t.Helper()
		cfg := filepath.Join(t.TempDir(), "deploy.yaml")
		require.NoError(t, os.WriteFile(cfg, []byte(content), 0o644))
		return cfg
	}
	t.Run("--test-platform", func(t *testing.T) {
		require.ErrorContains(t, run(t, "--test-platform", "eks"), `does not support --test-platform "eks"`)
	})
	t.Run("--test-platform wins over --platform", func(t *testing.T) {
		require.ErrorContains(t, run(t, "--platform", "gke", "--test-platform", "eks"), `does not support --test-platform "eks"`)
	})
	t.Run("config testPlatform", func(t *testing.T) {
		require.ErrorContains(t, run(t, "--config", writeConfig(t, "testPlatform: eks\n")), `does not support --test-platform "eks"`)
	})
	t.Run("config flow", func(t *testing.T) {
		require.ErrorContains(t, run(t, "--config", writeConfig(t, "flow: upgrade-minor\n")), `does not support --flow "upgrade-minor"`)
	})
}
