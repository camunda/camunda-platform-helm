// Copyright 2025 Camunda Services GmbH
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
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"scripts/camunda-core/pkg/logging"
	"scripts/camunda-core/pkg/scenarios"
	"scripts/deploy-camunda/config"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const registryGoodChartDir = "testdata/registry-good/charts/camunda-platform-99.99"

func TestChart88HelmCompatibilityMatrix(t *testing.T) {
	repoRoot, err := filepath.Abs("../../..")
	require.NoError(t, err)
	entries, err := Generate(repoRoot, GenerateOptions{Versions: []string{"8.8"}})
	require.NoError(t, err)
	for _, tc := range []struct {
		shortname string
		helmMajor string
		tier      int
	}{
		{"eske", "4", 1},
		{"estls", "3", 2},
	} {
		t.Run(tc.shortname, func(t *testing.T) {
			selected := Filter(entries, FilterOptions{ShortnameFilter: tc.shortname, FlowFilter: "install", Platform: "gke", Tier: tc.tier})
			require.Len(t, selected, 1)
			require.Empty(t, Filter(entries, FilterOptions{ShortnameFilter: tc.shortname, FlowFilter: "install", Platform: "gke", Tier: 3 - tc.tier}))
			entry := selected[0]
			helmVersion := entry.HelmVersion
			if helmVersion == "" {
				tools, err := os.ReadFile(filepath.Join(repoRoot, ".tool-versions"))
				require.NoError(t, err)
				for line := range strings.SplitSeq(string(tools), "\n") {
					fields := strings.Fields(line)
					if len(fields) >= 2 && fields[0] == "helm" {
						helmVersion = fields[1]
					}
				}
			}
			require.True(t, strings.HasPrefix(helmVersion, tc.helmMajor+"."), "Helm version: %s", helmVersion)
			require.Equal(t, "keycloak", entry.Identity)
			require.Equal(t, "elasticsearch", entry.Persistence)
			require.False(t, entry.SkipE2E)
		})
	}
}

func TestResolveScenarioLegacyRegistryCompatibility(t *testing.T) {
	repoRoot, err := filepath.Abs("../../..")
	require.NoError(t, err)
	t.Run("keycloak-original", func(t *testing.T) {
		var output bytes.Buffer
		previous := logging.Logger
		logging.Logger = previous.Output(&output)
		t.Cleanup(func() { logging.Logger = previous })
		flags := config.RuntimeFlags{
			Chart:      config.ChartFlags{ChartPath: filepath.Join(repoRoot, "charts", "camunda-platform-8.10")},
			Deployment: config.DeploymentFlags{Scenarios: []string{"keycloak-original"}, Flow: "install", Platform: "gke"},
		}
		before := flags
		require.NoError(t, ResolveScenario(&flags, nil))
		require.Equal(t, before, flags)
		require.Contains(t, output.String(), "hub-ping")
		require.Contains(t, output.String(), "elasticsearch")
		require.Contains(t, output.String(), "registry values are not applied")
	})
	for _, flow := range []string{"install", "upgrade-patch"} {
		t.Run("oidc/"+flow, func(t *testing.T) {
			flags := config.RuntimeFlags{
				Chart:      config.ChartFlags{ChartPath: filepath.Join(repoRoot, "charts", "camunda-platform-8.7")},
				Deployment: config.DeploymentFlags{Scenarios: []string{"oidc"}, Flow: flow, Platform: "gke"},
			}
			require.NoError(t, ResolveScenario(&flags, nil))
			require.True(t, flags.SelectionResolved)
			require.Equal(t, "oidc", flags.Selection.Identity)
			require.Equal(t, "elasticsearch", flags.Selection.Persistence)
			require.Empty(t, flags.Selection.Features)
			_, err := scenarios.BuildDeploymentConfig(flags.Deployment.ScenarioPath, "oidc", scenarios.BuilderOverrides{
				Resolved: true, Identity: flags.Selection.Identity, Persistence: flags.Selection.Persistence,
				Platform: "gke", Flow: flow,
			})
			require.NoError(t, err)
		})
	}
}

func TestResolveScenarioFallback(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		chart     string
		scenarios []string
	}{
		{"no registry", t.TempDir(), []string{"keycloak-original"}},
		{"legacy alias", absChartDir(t), []string{"keycloak-original"}},
		{"free form", absChartDir(t), []string{"custom-rba"}},
		{"parallel unchanged", absChartDir(t), []string{"alpha", "beta"}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			flags := config.RuntimeFlags{
				Chart:      config.ChartFlags{ChartPath: testCase.chart},
				Deployment: config.DeploymentFlags{Scenarios: testCase.scenarios},
				Selection:  config.SelectionFlags{Features: []string{"custom"}},
			}
			before := flags
			require.NoError(t, ResolveScenario(&flags, nil))
			require.Equal(t, before, flags)
		})
	}
}

func TestResolveScenarioDisabledAndAmbiguous(t *testing.T) {
	flags := &config.RuntimeFlags{
		Chart:      config.ChartFlags{ChartPath: absChartDir(t)},
		Deployment: config.DeploymentFlags{Scenarios: []string{"gamma"}, Platform: "gke", Flow: "install"},
	}
	require.NoError(t, ResolveScenario(flags, nil))
	require.True(t, flags.SelectionResolved)
	repoRoot := t.TempDir()
	require.NoError(t, os.CopyFS(repoRoot, os.DirFS("testdata/registry-good")))
	chart := filepath.Join(repoRoot, "charts", "camunda-platform-99.99")
	manifestPath := filepath.Join(chart, "test", RegistryDirName, "manifest.yaml")
	data, err := os.ReadFile(manifestPath)
	require.NoError(t, err)
	var manifest registryManifest
	require.NoError(t, yaml.Unmarshal(data, &manifest))
	manifest.Integration.Scenarios = append(manifest.Integration.Scenarios, registryManifestEntry{ID: "alpha", Shortname: "other", Enabled: true, Tier: 1})
	data, err = yaml.Marshal(manifest)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(manifestPath, data, 0644))
	flags = &config.RuntimeFlags{
		Chart:      config.ChartFlags{ChartPath: chart},
		Deployment: config.DeploymentFlags{Scenarios: []string{"alpha"}, Platform: "gke", Flow: "install"},
	}
	require.ErrorContains(t, ResolveScenario(flags, nil), "ambiguous")
}

func TestResolveScenarioInvalidMatch(t *testing.T) {
	for _, testCase := range []struct{ name, scenario, flow, platform, want string }{
		{"flow", "alpha", "upgrade-patch", "gke", "no registry entry"},
		{"platform", "alpha", "install", "eks", "no registry entry"},
		{"matrix lifecycle", "beta", "install", "gke", "use matrix run"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			flags := &config.RuntimeFlags{
				Chart:      config.ChartFlags{ChartPath: absChartDir(t)},
				Deployment: config.DeploymentFlags{Scenarios: []string{testCase.scenario}, Flow: testCase.flow, Platform: testCase.platform},
			}
			require.ErrorContains(t, ResolveScenario(flags, nil), testCase.want)
			require.False(t, flags.SelectionResolved)
		})
	}
	chart := filepath.Join(t.TempDir(), "charts", "camunda-platform-99.99")
	manifest := filepath.Join(chart, "test", RegistryDirName, "manifest.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(manifest), 0755))
	require.NoError(t, os.WriteFile(manifest, []byte("invalid: ["), 0644))
	require.ErrorContains(t, ResolveScenario(&config.RuntimeFlags{
		Chart:      config.ChartFlags{ChartPath: chart},
		Deployment: config.DeploymentFlags{Scenarios: []string{"arbitrary"}},
	}, nil), "parse manifest")
}

func TestResolveScenarioRejectsQAEntra(t *testing.T) {
	chart, err := filepath.Abs("../../../charts/camunda-platform-8.10")
	require.NoError(t, err)
	flags := &config.RuntimeFlags{
		Chart:      config.ChartFlags{ChartPath: chart},
		Deployment: config.DeploymentFlags{Scenarios: []string{"qa-entra"}, Flow: "install", Platform: "gke"},
	}
	require.NoError(t, ResolveScenario(flags, nil))
	require.ErrorContains(t, RejectDirectQAEntra(flags), "use matrix run")

	explicit := &config.RuntimeFlags{
		Selection: config.SelectionFlags{Identity: "oidc-qa", Persistence: "elasticsearch"},
	}
	require.ErrorContains(t, RejectDirectQAEntra(explicit), "use matrix run")
	require.NoError(t, RejectDirectQAEntra(&config.RuntimeFlags{
		Selection: config.SelectionFlags{Identity: "oidc"},
	}))
}

func TestResolveScenarioDeclaredFeatureAndScript(t *testing.T) {
	repoRoot := t.TempDir()
	require.NoError(t, os.CopyFS(repoRoot, os.DirFS("testdata/registry-good")))
	chart := filepath.Join(repoRoot, "charts", "camunda-platform-99.99")
	registryDir := filepath.Join(chart, "test", RegistryDirName)
	scenarioFile := filepath.Join(registryDir, "scenarios", "alpha.yaml")
	data, err := os.ReadFile(scenarioFile)
	require.NoError(t, err)
	var scenario registryScenario
	require.NoError(t, yaml.Unmarshal(data, &scenario))
	scenario.Features = []string{"synthetic-feature"}
	scenario.ExtraValues = []string{"extra.yaml"}
	scenario.Identity = ""
	scenario.Persistence = ""
	scenario.PreInstallID = "observe"
	data, err = yaml.Marshal(scenario)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(scenarioFile, data, 0644))
	extraValues := filepath.Join(chart, "test/integration/scenarios/chart-full-setup/extra.yaml")
	require.NoError(t, os.WriteFile(extraValues, []byte("{}\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(registryDir, "hooks", "observe.yaml"), []byte("script: observe.sh\ndescription: Record hook invocation\n"), 0644))
	marker := filepath.Join(repoRoot, "observed")
	script := "printf '%s\\n' \"$TEST_NAMESPACE\" \"$NAMESPACE\" \"$RELEASE_NAME\" \"$KUBE_CONTEXT\" > \"" + marker + "\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(chart, "test/integration/scenarios/pre-setup-scripts/observe.sh"), []byte(script), 0644))
	flags := &config.RuntimeFlags{
		Chart:      config.ChartFlags{ChartPath: chart},
		Deployment: config.DeploymentFlags{Scenarios: []string{"alpha"}, Namespace: "test", NamespacePrefix: "prefix", Release: "integration", ExtraValues: []string{"user.yaml"}},
		Test:       config.TestFlags{KubeContext: "test-context"},
	}
	require.NoError(t, ResolveScenario(flags, nil))
	require.Equal(t, []string{"synthetic-feature"}, flags.Selection.Features)
	require.Equal(t, "keycloak", flags.Selection.Identity)
	require.Equal(t, "elasticsearch", flags.Selection.Persistence)
	require.Equal(t, []string{"user.yaml", extraValues}, flags.Deployment.ExtraValues)
	require.Len(t, flags.CompanionCharts, 2)
	require.Len(t, flags.PreInstallHooks, 1)
	_, err = os.Stat(marker)
	require.True(t, os.IsNotExist(err), "resolution must not run the hook")
	require.NoError(t, flags.PreInstallHooks[0](context.Background()))
	data, err = os.ReadFile(marker)
	require.NoError(t, err)
	require.Equal(t, "prefix-test\nprefix-test\nintegration\ntest-context\n", string(data))
}

func TestResolveScenarioOverrideWarning(t *testing.T) {
	var output bytes.Buffer
	previous := logging.Logger
	logging.Logger = previous.Output(&output)
	t.Cleanup(func() { logging.Logger = previous })
	flags := &config.RuntimeFlags{
		Chart:        config.ChartFlags{ChartPath: absChartDir(t)},
		Deployment:   config.DeploymentFlags{Scenarios: []string{"alpha"}},
		Selection:    config.SelectionFlags{Persistence: "custom-persistence"},
		ChangedFlags: map[string]bool{"persistence": true},
	}
	require.NoError(t, ResolveScenario(flags, nil))
	require.Contains(t, output.String(), `persistence: registry=\"elasticsearch\" effective=\"custom-persistence\"`)
	flags.Selection.Persistence = "elasticsearch"
	output.Reset()
	require.NoError(t, ResolveScenario(flags, nil))
	require.Empty(t, output.String())
}

func TestResolveScenarioOptimizeTLS(t *testing.T) {
	repoRoot, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := Generate(repoRoot, GenerateOptions{Versions: []string{"8.10"}})
	if err != nil {
		t.Fatal(err)
	}
	entries = Filter(entries, FilterOptions{ShortnameFilter: "optls", ShortnameExact: true, FlowFilter: "install", Platform: "gke"})
	if len(entries) != 1 {
		t.Fatalf("expected one optimize-tls entry, got %d", len(entries))
	}
	entry := entries[0]
	matrixFlags, _, _, _, err := BuildEntryFlags(entry, RunOptions{RepoRoot: repoRoot})
	if err != nil {
		t.Fatal(err)
	}
	flags := &config.RuntimeFlags{
		Chart:      config.ChartFlags{ChartPath: entry.ChartPath},
		Deployment: config.DeploymentFlags{Scenario: entry.Scenario, Scenarios: []string{entry.Scenario}, Platform: "gke", Flow: "install"},
	}
	if err := ResolveScenario(flags, nil); err != nil {
		t.Fatal(err)
	}
	if !flags.SelectionResolved || !reflect.DeepEqual(flags.Selection, matrixFlags.Selection) {
		t.Fatalf("plain selection %+v differs from matrix %+v", flags.Selection, matrixFlags.Selection)
	}
	require.Equal(t, matrixFlags.Deployment.ScenarioPath, flags.Deployment.ScenarioPath)
	if len(flags.CompanionCharts) != 3 || !reflect.DeepEqual(flags.CompanionCharts, matrixFlags.CompanionCharts) {
		t.Fatalf("plain companions %+v differ from matrix %+v", flags.CompanionCharts, matrixFlags.CompanionCharts)
	}
	if entry.PreInstall == nil || entry.PreInstall.Script != "pre-install-optimize-tls.sh" || len(flags.PreInstallHooks) != 1 {
		t.Fatal("optimize-tls pre-install script was not registered")
	}
	scenarioDir := filepath.Join(entry.ChartPath, "test/integration/scenarios/chart-full-setup")
	resolved, err := scenarios.BuildDeploymentConfig(scenarioDir, entry.Scenario, scenarios.BuilderOverrides{
		Resolved: flags.SelectionResolved, Identity: flags.Selection.Identity,
		Persistence: flags.Selection.Persistence, Features: flags.Selection.Features,
		Platform: flags.Deployment.Platform, InfraType: flags.Selection.InfraType,
	})
	if err != nil {
		t.Fatal(err)
	}
	files, err := resolved.ResolvePaths(scenarioDir)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, filename := range files {
		found = found || strings.HasSuffix(filename, "values/features/optimize-tls.yaml")
	}
	if !found {
		t.Fatalf("TLS layer missing: %v", files)
	}
}

// absChartDir resolves the testdata chart directory once per test.
func absChartDir(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(registryGoodChartDir)
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	return abs
}

// TestHasRegistry: presence of manifest.yaml controls the dispatch decision.
func TestHasRegistry(t *testing.T) {
	if !HasRegistry(absChartDir(t)) {
		t.Fatal("should detect testdata registry")
	}
	missing, err := filepath.Abs("testdata/registry-good/charts/does-not-exist")
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	if HasRegistry(missing) {
		t.Fatal("must not detect missing registry")
	}
}

// TestLoadRegistryAssembly: loader emits the legacy CITestConfig shape with
// plural flows fanned out, hooks/deps resolved by ID, manifest order preserved.
func TestLoadRegistryAssembly(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}

	// vars round-trip
	if got, want := cfg.Integration.Vars.TasksBaseDir, "../../../test/integration/scenarios"; got != want {
		t.Errorf("vars.tasksBaseDir = %q, want %q", got, want)
	}
	if got, want := cfg.Integration.Vars.ValuesBaseDir, "integration/scenarios"; got != want {
		t.Errorf("vars.valuesBaseDir = %q, want %q", got, want)
	}
	if got, want := cfg.Integration.Vars.ChartsBaseDir, "../../../.."; got != want {
		t.Errorf("vars.chartsBaseDir = %q, want %q", got, want)
	}

	// flow hooks round-trip
	fh, ok := cfg.Integration.Flows["upgrade-minor"]
	if !ok || fh == nil || fh.PreUpgrade == nil {
		t.Fatalf("flows.upgrade-minor.pre-upgrade missing: %+v", cfg.Integration.Flows)
	}
	if got, want := fh.PreUpgrade.Script, "pre-upgrade.sh"; got != want {
		t.Errorf("pre-upgrade.script = %q, want %q", got, want)
	}

	// scenarios: 1 + 1 + 2 = 4 post-fan-out entries in manifest order
	scns := cfg.Integration.Case.PR.Scenarios
	if len(scns) != 4 {
		t.Fatalf("scenarios len = %d, want 4 (alpha + beta + gamma×2)", len(scns))
	}

	// alpha
	a := scns[0]
	if a.Name != "alpha" || a.Flow != "install" || a.Tier != 1 || !a.Enabled {
		t.Errorf("alpha = %+v", a)
	}
	if a.PreInstall == nil || !reflect.DeepEqual(a.PreInstall.Fixtures, []string{"postgresql-cluster.yaml"}) {
		t.Errorf("alpha.PreInstall = %+v", a.PreInstall)
	}
	if len(a.Dependencies) != 2 || a.Dependencies[0].ReleaseName != "keycloak" || a.Dependencies[1].ReleaseName != "elasticsearch" {
		t.Errorf("alpha deps = %+v", a.Dependencies)
	}

	// beta carries post-deploy and a feature
	b := scns[1]
	if b.Name != "beta" || b.PostDeploy == nil || b.PostDeploy.Script != "post-deploy-beta.sh" {
		t.Errorf("beta = %+v post=%+v", b, b.PostDeploy)
	}
	if !reflect.DeepEqual(b.Features, []string{"synthetic-feature"}) {
		t.Errorf("beta.Features = %v", b.Features)
	}
	// beta opts into the full suite and inverts both blocking defaults.
	if !b.E2EFullSuite {
		t.Errorf("beta.E2EFullSuite = %v, want true", b.E2EFullSuite)
	}
	if b.E2ESmokeBlocking == nil || *b.E2ESmokeBlocking {
		t.Errorf("beta.E2ESmokeBlocking = %v, want an explicit false", b.E2ESmokeBlocking)
	}
	if b.E2EFullSuiteBlocking == nil || !*b.E2EFullSuiteBlocking {
		t.Errorf("beta.E2EFullSuiteBlocking = %v, want an explicit true", b.E2EFullSuiteBlocking)
	}
	if !b.E2EAPISuite {
		t.Errorf("beta.E2EAPISuite = %v, want true", b.E2EAPISuite)
	}
	if b.E2EAPISuiteBlocking == nil || !*b.E2EAPISuiteBlocking {
		t.Errorf("beta.E2EAPISuiteBlocking = %v, want an explicit true", b.E2EAPISuiteBlocking)
	}

	// alpha declares nothing, so the blocking pointers stay nil and the
	// defaults apply — an absent key must not read as an explicit false.
	if a.E2EFullSuite || a.E2ESmokeBlocking != nil || a.E2EFullSuiteBlocking != nil ||
		a.E2EAPISuite || a.E2EAPISuiteBlocking != nil {
		t.Errorf("alpha e2e = full-suite:%v smoke-blocking:%v full-blocking:%v api-suite:%v api-blocking:%v, want unset",
			a.E2EFullSuite, a.E2ESmokeBlocking, a.E2EFullSuiteBlocking, a.E2EAPISuite, a.E2EAPISuiteBlocking)
	}

	// gamma fans out across two flows; enabled propagates from manifest (false)
	if scns[2].Name != "gamma" || scns[2].Flow != "install" || scns[2].Enabled {
		t.Errorf("gamma[0] = %+v", scns[2])
	}
	if scns[3].Name != "gamma" || scns[3].Flow != "upgrade-minor" || scns[3].Enabled {
		t.Errorf("gamma[1] = %+v", scns[3])
	}
	if !scns[2].E2EFullSuite || !scns[3].E2EFullSuite {
		t.Errorf("gamma e2e-full-suite must survive flow fan-out, got %v / %v", scns[2].E2EFullSuite, scns[3].E2EFullSuite)
	}
	if !scns[2].E2EAPISuite || !scns[3].E2EAPISuite {
		t.Errorf("gamma e2e-api-suite must survive flow fan-out, got %v / %v", scns[2].E2EAPISuite, scns[3].E2EAPISuite)
	}
}

// TestRegistryValidatorAcceptsGood: validator is silent on a well-formed registry.
func TestRegistryValidatorAcceptsGood(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	if err := (&RegistryValidator{ChartDir: abs}).Validate(cfg); err != nil {
		t.Fatalf("validator should accept good registry: %v", err)
	}
}

func TestRegistryValidatorAggregatesAndResets(t *testing.T) {
	dir := absChartDir(t)
	cfg, err := LoadRegistry(dir)
	if err != nil {
		t.Fatal(err)
	}
	scn := &cfg.Integration.Case.PR.Scenarios[0]
	features := scn.Features
	scn.Features = append(append([]string{}, features...), "zzz-missing", "aaa-missing")
	validator := &RegistryValidator{ChartDir: dir}
	err = validator.Validate(cfg)
	if err == nil {
		t.Fatal("expected both missing features to be reported")
	}
	problems := strings.Split(err.Error(), "\n  - ")
	if len(problems) != 3 || problems[0] != "registry validation failed:" {
		t.Fatalf("unexpected aggregate error: %v", err)
	}
	label := fmt.Sprintf("scenario %q (shortname %q, flow %q)", scn.Name, scn.Shortname, scn.Flow)
	for i, id := range []string{"aaa-missing", "zzz-missing"} {
		want := fmt.Sprintf("%s: feature %q: missing values file at %s", label, id, filepath.Join(chartFullSetup(dir), "values", "features", id+".yaml"))
		if problems[i+1] != want {
			t.Fatalf("problem[%d] = %q, want %q", i, problems[i+1], want)
		}
	}
	scn.Features = features
	if err := validator.Validate(cfg); err != nil {
		t.Fatalf("validator retained errors from the previous call: %v", err)
	}
}

// TestRegistryValidatorRejectsDuplicatePlatformFlow: a fabricated config with
// two CIScenarios colliding on (Shortname, Flow, Platform) is rejected.
func TestRegistryValidatorRejectsDuplicatePlatformFlow(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	cfg.Integration.Case.PR.Scenarios = append(cfg.Integration.Case.PR.Scenarios, cfg.Integration.Case.PR.Scenarios[0])
	err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("want duplicate-tuple error, got: %v", err)
	}
}

// TestRegistryValidatorRejectsFullSuiteBlockingWithoutFullSuite: the blocking
// override is dead config when the full-suite leg is not enabled.
func TestRegistryValidatorRejectsFullSuiteBlockingWithoutFullSuite(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	scn := &cfg.Integration.Case.PR.Scenarios[0]
	scn.E2EFullSuite = false
	scn.E2EFullSuiteBlocking = new(true)
	err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "e2e-full-suite-blocking is set but e2e-full-suite is not enabled") {
		t.Fatalf("want full-suite-blocking-without-full-suite error, got: %v", err)
	}
}

// TestRegistryValidatorRejectsAPISuiteBlockingWithoutAPISuite: the blocking
// override is dead config when the API leg is not enabled.
func TestRegistryValidatorRejectsAPISuiteBlockingWithoutAPISuite(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	scn := &cfg.Integration.Case.PR.Scenarios[0]
	scn.E2EAPISuite = false
	scn.E2EAPISuiteBlocking = new(true)
	err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "e2e-api-suite-blocking is set but e2e-api-suite is not enabled") {
		t.Fatalf("want api-suite-blocking-without-api-suite error, got: %v", err)
	}
}

// TestRegistryValidatorRejectsE2EFlagsWithSkipE2E: the e2e leg declarations
// are dead config when skip-e2e disables e2e altogether.
func TestRegistryValidatorRejectsE2EFlagsWithSkipE2E(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*CIScenario)
		want string
	}{
		{"full-suite", func(s *CIScenario) { s.E2EFullSuite = true }, "e2e-full-suite is set but skip-e2e"},
		{"smoke-blocking", func(s *CIScenario) { s.E2ESmokeBlocking = new(false) }, "e2e-smoke-blocking is set but skip-e2e"},
		{"full-suite-blocking", func(s *CIScenario) {
			s.E2EFullSuite = true
			s.E2EFullSuiteBlocking = new(true)
		}, "e2e-full-suite is set but skip-e2e"},
		{"api-suite", func(s *CIScenario) { s.E2EAPISuite = true }, "e2e-api-suite is set but skip-e2e"},
		{"api-suite-blocking", func(s *CIScenario) {
			s.E2EAPISuite = true
			s.E2EAPISuiteBlocking = new(true)
		}, "e2e-api-suite-blocking is set but skip-e2e"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			abs := absChartDir(t)
			cfg, err := LoadRegistry(abs)
			if err != nil {
				t.Fatalf("LoadRegistry: %v", err)
			}
			scn := &cfg.Integration.Case.PR.Scenarios[0]
			scn.SkipE2E = true
			scn.E2EFullSuite = false
			scn.E2ESmokeBlocking = nil
			scn.E2EFullSuiteBlocking = nil
			scn.E2EAPISuite = false
			scn.E2EAPISuiteBlocking = nil
			tc.set(scn)
			err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q error, got: %v", tc.want, err)
			}
		})
	}
}

// TestRegistryValidatorRejectsMissingFixture: hook references a fixture file
// that doesn't exist on disk.
func TestRegistryValidatorRejectsMissingFixture(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	cfg.Integration.Case.PR.Scenarios[0].PreInstall = &LifecycleHook{
		Fixtures:    []string{"never-exists.yaml"},
		Description: "synthetic missing fixture",
	}
	err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "never-exists.yaml") {
		t.Fatalf("want missing-fixture error, got: %v", err)
	}
}

// TestRegistryValidatorRejectsOrphanScript: a .sh file in pre-setup-scripts/
// that no LifecycleHook references, is not invoked by any sibling script, and
// carries no "# orphan-ok:" marker must be flagged. Guards against the
// coverage gap raised on #6318: this validator is the only place orphan
// scripts are caught at load time.
func TestRegistryValidatorRejectsOrphanScript(t *testing.T) {
	abs := absChartDir(t)
	orphanPath := filepath.Join(abs, "test", "integration", "scenarios", "pre-setup-scripts", "orphan-test.sh")
	if err := os.WriteFile(orphanPath, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatalf("write orphan: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(orphanPath) })

	_, err := LoadRegistry(abs)
	if err == nil {
		t.Fatal("expected LoadRegistry to reject orphan script via tail-validator")
	}
	if !strings.Contains(err.Error(), "orphan script") || !strings.Contains(err.Error(), "orphan-test.sh") {
		t.Fatalf("want orphan script error mentioning orphan-test.sh, got: %v", err)
	}
}

// TestRegistryValidatorRejectsOrphanFixture: a .yaml/.yml file in
// common/resources/ that no LifecycleHook references and carries no
// "# orphan-ok:" marker must be flagged.
func TestRegistryValidatorRejectsOrphanFixture(t *testing.T) {
	abs := absChartDir(t)
	orphanPath := filepath.Join(abs, "test", "integration", "scenarios", "common", "resources", "orphan-test.yaml")
	if err := os.WriteFile(orphanPath, []byte("kind: Test\n"), 0o644); err != nil {
		t.Fatalf("write orphan: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(orphanPath) })

	_, err := LoadRegistry(abs)
	if err == nil {
		t.Fatal("expected LoadRegistry to reject orphan fixture via tail-validator")
	}
	if !strings.Contains(err.Error(), "orphan fixture") || !strings.Contains(err.Error(), "orphan-test.yaml") {
		t.Fatalf("want orphan fixture error mentioning orphan-test.yaml, got: %v", err)
	}
}

// TestRegistryValidatorExemptsOrphanOkMarker: a file carrying
// "# orphan-ok: <reason>" is permitted to exist without a hook reference.
// Also guards that an empty reason is rejected.
func TestRegistryValidatorExemptsOrphanOkMarker(t *testing.T) {
	abs := absChartDir(t)
	scriptsDir := filepath.Join(abs, "test", "integration", "scenarios", "pre-setup-scripts")
	resourcesDir := filepath.Join(abs, "test", "integration", "scenarios", "common", "resources")

	t.Run("script with marker and reason passes", func(t *testing.T) {
		p := filepath.Join(scriptsDir, "orphan-marked.sh")
		if err := os.WriteFile(p, []byte("#!/bin/sh\n# orphan-ok: intentional sed-target marker\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Remove(p) })
		if _, err := LoadRegistry(abs); err != nil {
			t.Fatalf("LoadRegistry should accept orphan-ok script: %v", err)
		}
	})

	t.Run("fixture with marker and reason passes", func(t *testing.T) {
		p := filepath.Join(resourcesDir, "orphan-marked.yaml")
		if err := os.WriteFile(p, []byte("# orphan-ok: staged for disabled scenario\nkind: Test\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Remove(p) })
		if _, err := LoadRegistry(abs); err != nil {
			t.Fatalf("LoadRegistry should accept orphan-ok fixture: %v", err)
		}
	})

	t.Run("script with empty reason is rejected", func(t *testing.T) {
		p := filepath.Join(scriptsDir, "orphan-empty-reason.sh")
		if err := os.WriteFile(p, []byte("#!/bin/sh\n# orphan-ok:\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Remove(p) })
		_, err := LoadRegistry(abs)
		if err == nil || !strings.Contains(err.Error(), "reason is empty") {
			t.Fatalf("want empty-reason error, got: %v", err)
		}
	})
}

// TestRegistryValidatorExemptsSiblingInvokedHelper: a .sh file that is called
// by another script in pre-setup-scripts/ via bash "${SCRIPT_DIR}/<name>" is
// exempt from the orphan check without any marker.
func TestRegistryValidatorExemptsSiblingInvokedHelper(t *testing.T) {
	abs := absChartDir(t)
	scriptsDir := filepath.Join(abs, "test", "integration", "scenarios", "pre-setup-scripts")

	helper := filepath.Join(scriptsDir, "create-test-helper.sh")
	caller := filepath.Join(scriptsDir, "orphan-caller.sh")
	// orphan-caller.sh is itself orphan (no hook reference, no marker) but
	// invokes the helper — only the helper is under test here.
	// Actually: orphan-caller.sh has no hook ref either. We need the caller to
	// be referenced by a hook OR have a marker so it doesn't also fail.
	// Use an orphan-ok marker on the caller and no marker on the helper.
	if err := os.WriteFile(caller, []byte("#!/bin/sh\n# orphan-ok: test caller\nbash \"${SCRIPT_DIR}/create-test-helper.sh\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(caller) })
	if err := os.WriteFile(helper, []byte("#!/bin/sh\n# no orphan-ok marker needed — sibling invokes it\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(helper) })

	if _, err := LoadRegistry(abs); err != nil {
		t.Fatalf("LoadRegistry should exempt sibling-invoked helper: %v", err)
	}
}

// TestLoadRegistryRejectsPathTraversalHookID exercises the isPlainFilename
// guard in LoadRegistry. A manifest scenario referencing a hook ID with a
// path separator (`../evil`) must be rejected before the file read, so a
// hostile or malformed registry cannot escape <chartDir>/test/ci/registry/
// via filepath.Join.
func TestLoadRegistryRejectsPathTraversalHookID(t *testing.T) {
	_, chartDir, regDir := syntheticChart(t)
	writeManifest(t, regDir, "    - id: bad\n      shortname: bad\n      tier: 1\n      enabled: true\n")
	writeFile(t, filepath.Join(regDir, "scenarios", "bad.yaml"),
		"name: bad\nflows: [install]\npre-install: ../evil\n")

	_, err := LoadRegistry(chartDir)
	if err == nil || !strings.Contains(err.Error(), "plain filename") {
		t.Fatalf("want plain-filename rejection error, got: %v", err)
	}
}

// TestRegistryValidatorRejectsDeniedFlow exercises the permitted-flows denial
// path. A scenario whose flow is denied by the version's permitted-flows
// rules must be flagged by the validator even when all other invariants hold.
func TestRegistryValidatorRejectsDeniedFlow(t *testing.T) {
	dir, chartDir, regDir := syntheticChart(t)
	writePermittedFlows(t, dir, "rules:\n  - match: ==99.99\n    deny: [install]\n")
	writeManifest(t, regDir, "    - id: a\n      shortname: a\n      tier: 1\n      enabled: true\n")
	writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"),
		"name: a\nflows: [install]\nplatforms: [gke]\n")

	_, err := LoadRegistry(chartDir)
	if err == nil || !strings.Contains(err.Error(), "denied by permitted-flows") {
		t.Fatalf("want denied-flow error, got: %v", err)
	}
}

// TestLoadRegistryRejectsPathTraversalDepID mirrors the hook traversal guard
// for dependency IDs. Same `isPlainFilename` helper, separate call site in
// the loader; covered independently so a future refactor that drops the
// guard from one branch is caught.
func TestLoadRegistryRejectsPathTraversalDepID(t *testing.T) {
	_, chartDir, regDir := syntheticChart(t)
	writeManifest(t, regDir, "    - id: bad\n      shortname: bad\n      tier: 1\n      enabled: true\n")
	writeFile(t, filepath.Join(regDir, "scenarios", "bad.yaml"),
		"name: bad\nflows: [install]\ndependencies:\n  - ../evil\n")

	_, err := LoadRegistry(chartDir)
	if err == nil || !strings.Contains(err.Error(), "plain filename") {
		t.Fatalf("want plain-filename rejection on dep ID, got: %v", err)
	}
}

// TestLoadRegistryRejectsPathTraversalManifestID covers the third call site
// of isPlainFilename: a manifest scenario entry whose ID escapes the
// scenarios/ directory.
func TestLoadRegistryRejectsPathTraversalManifestID(t *testing.T) {
	_, chartDir, regDir := syntheticChart(t)
	writeManifest(t, regDir, "    - id: ../evil\n      tier: 1\n      enabled: true\n")

	_, err := LoadRegistry(chartDir)
	if err == nil || !strings.Contains(err.Error(), "plain filename") {
		t.Fatalf("want plain-filename rejection on manifest ID, got: %v", err)
	}
}

// TestLoadRegistryRejectsUnusableTier covers the tier invariant the strict
// --tier filter depends on. An enabled entry with no tier, or any entry whose
// tier is outside {1,2}, is unreachable through tier-scoped selection, so the
// loader rejects it instead of letting it drop out of the PR gate silently.
func TestLoadRegistryRejectsUnusableTier(t *testing.T) {
	scenarioYAML := "name: a\nauth: keycloak\nflows: [install]\nidentity: keycloak\npersistence: elasticsearch\nplatforms: [gke]\n"

	cases := []struct {
		name     string
		entry    string
		wantErr  bool
		wantText string
	}{
		{
			name:     "enabled without tier",
			entry:    "    - id: a\n      shortname: a\n      enabled: true\n",
			wantErr:  true,
			wantText: "enabled but declares no tier",
		},
		{
			name:     "tier above the supported range",
			entry:    "    - id: a\n      shortname: a\n      tier: 3\n      enabled: true\n",
			wantErr:  true,
			wantText: "declares tier 3",
		},
		{
			name:     "negative tier",
			entry:    "    - id: a\n      shortname: a\n      tier: -1\n      enabled: false\n",
			wantErr:  true,
			wantText: "declares tier -1",
		},
		{
			name:  "disabled entries may omit the tier",
			entry: "    - id: a\n      shortname: a\n      enabled: false\n",
		},
		{
			name:  "tier 2 accepted",
			entry: "    - id: a\n      shortname: a\n      tier: 2\n      enabled: true\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, chartDir, regDir := syntheticChart(t)
			writeManifest(t, regDir, tc.entry)
			writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"), scenarioYAML)

			_, err := LoadRegistry(chartDir)
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), tc.wantText) {
					t.Fatalf("want error containing %q, got: %v", tc.wantText, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("LoadRegistry: %v", err)
			}
		})
	}
}

// TestLoadRegistryCarriesExtraValues pins the #6312 loader plumbing: a
// scenario's `extra-values` list must flow from scenarios/<id>.yaml into the
// assembled CIScenario so it can be threaded into the deploy values chain.
func TestLoadRegistryCarriesExtraValues(t *testing.T) {
	_, chartDir, regDir := syntheticChart(t)
	writeManifest(t, regDir, "    - id: alpha\n      shortname: alph\n      tier: 1\n      enabled: true\n")
	writeFile(t, filepath.Join(regDir, "scenarios", "alpha.yaml"),
		"name: alpha\nauth: keycloak\nflows: [install]\nidentity: keycloak\npersistence: elasticsearch\nplatforms: [gke]\nextra-values:\n  - values/extra/image.yaml\n  - values/extra/tuning.yaml\n")
	// The validator (run inside LoadRegistry) resolves relative extra-values
	// against chart-full-setup, so the referenced files must exist.
	extraDir := filepath.Join(chartDir, "test", "integration", "scenarios", "chart-full-setup", "values", "extra")
	if err := os.MkdirAll(extraDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(extraDir, "image.yaml"), "{}\n")
	writeFile(t, filepath.Join(extraDir, "tuning.yaml"), "{}\n")

	cfg, err := LoadRegistry(chartDir)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	scns := cfg.Integration.Case.PR.Scenarios
	if len(scns) != 1 {
		t.Fatalf("want 1 scenario, got %d", len(scns))
	}
	got := scns[0].ExtraValues
	want := []string{"values/extra/image.yaml", "values/extra/tuning.yaml"}
	if len(got) != len(want) {
		t.Fatalf("ExtraValues = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ExtraValues[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestGenerate_PropagatesExtraValues pins hop 2 of the #6312 chain: the
// CIScenario→Entry copy in Generate. A regression deleting that copy would
// leave the loader test green while silently dropping the field before deploy.
func TestGenerate_PropagatesExtraValues(t *testing.T) {
	dir, chartDir, regDir := syntheticChart(t)
	writeFile(t, filepath.Join(dir, "charts", "chart-versions.yaml"),
		"chartAutomation: {routineVersions: [\"99.99\"]}\ncamundaSupportLifecycle: {\"99.99\": {}}\n")
	writeManifest(t, regDir, "    - id: alpha\n      shortname: alph\n      tier: 1\n      enabled: true\n")
	writeFile(t, filepath.Join(regDir, "scenarios", "alpha.yaml"),
		"name: alpha\nauth: keycloak\nflows: [install]\nidentity: keycloak\npersistence: elasticsearch\nplatforms: [gke]\nextra-values:\n  - values/extra/image.yaml\n")
	extraDir := filepath.Join(chartDir, "test", "integration", "scenarios", "chart-full-setup", "values", "extra")
	if err := os.MkdirAll(extraDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(extraDir, "image.yaml"), "{}\n")

	entries, err := Generate(dir, GenerateOptions{Versions: []string{"99.99"}})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("want 1 entry, got %d: %+v", len(entries), entries)
	}
	if !reflect.DeepEqual(entries[0].ExtraValues, []string{"values/extra/image.yaml"}) {
		t.Errorf("Entry.ExtraValues = %v, want [values/extra/image.yaml]", entries[0].ExtraValues)
	}
}

// TestLoadRegistryRejectsMalformedManifest surfaces YAML parse failures at
// load time with the manifest path in the error so authors can locate the
// broken file.
func TestLoadRegistryRejectsMalformedManifest(t *testing.T) {
	_, chartDir, regDir := syntheticChart(t)
	writeFile(t, filepath.Join(regDir, "manifest.yaml"), "integration: [: not yaml\n")

	_, err := LoadRegistry(chartDir)
	if err == nil || !strings.Contains(err.Error(), "parse manifest") {
		t.Fatalf("want parse-manifest error, got: %v", err)
	}
}

// TestLoadRegistryRejectsMissingScenarioFile covers the dangling-reference
// case: manifest names a scenario ID that has no corresponding
// scenarios/<id>.yaml file.
func TestLoadRegistryRejectsMissingScenarioFile(t *testing.T) {
	_, chartDir, regDir := syntheticChart(t)
	writeManifest(t, regDir, "    - id: missing\n      tier: 1\n      enabled: true\n")

	_, err := LoadRegistry(chartDir)
	if err == nil || !strings.Contains(err.Error(), "read scenario") {
		t.Fatalf("want read-scenario error, got: %v", err)
	}
}

// TestRegistryValidatorRejectsMissingScript exercises checkHook's script
// branch — symmetric to the existing fixture coverage but a separate code
// path in registry_validator.go.
func TestRegistryValidatorRejectsMissingScript(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	cfg.Integration.Case.PR.Scenarios[0].PreInstall = &LifecycleHook{
		Script:      "never-exists.sh",
		Description: "synthetic missing script",
	}
	err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "never-exists.sh") {
		t.Fatalf("want missing-script error, got: %v", err)
	}
}

const (
	depsWithoutElasticsearch = "  - name: common\n    version: 2.x.x\n"
	depsWithElasticsearch    = "  - name: elasticsearch\n    version: 21.6.3\n    condition: \"elasticsearch.enabled\"\n  - name: common\n    version: 2.x.x\n"
)

func TestRegistryValidatorRejectsUnmitigatedBitnamiPersistenceDrop(t *testing.T) {
	for _, tc := range []struct {
		name string
		flow string
	}{
		{"two-step upgrade", "upgrade-minor"},
		{"modular upgrade", "modular-upgrade-minor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chartDir, regDir, _ := syntheticChartWithPrevious(t, depsWithoutElasticsearch)
			writeManifest(t, regDir, "    - id: a\n      shortname: a\n      tier: 1\n      enabled: true\n")
			writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"),
				"name: a\nflows: ["+tc.flow+"]\nplatforms: [gke]\npersistence: elasticsearch\n")

			_, err := LoadRegistry(chartDir)
			if err == nil || !strings.Contains(err.Error(), "this chart no longer bundles") {
				t.Fatalf("want dropped-subchart persistence error, got: %v", err)
			}
		})
	}
}

func TestRegistryValidatorExemptsMitigatedBitnamiPersistenceDrop(t *testing.T) {
	for _, tc := range []struct {
		name     string
		scenario string
		withHook bool
	}{
		{
			name:     "companion persistence layer",
			scenario: "name: a\nflows: [upgrade-minor]\nplatforms: [gke]\npersistence: elasticsearch-companion\n",
		},
		{
			name:     "migration hook declared",
			scenario: "name: a\nflows: [upgrade-minor]\nplatforms: [gke]\npersistence: elasticsearch\npost-infra: mig\n",
			withHook: true,
		},
		{
			name:     "install flow",
			scenario: "name: a\nflows: [install]\nplatforms: [gke]\npersistence: elasticsearch\n",
		},
		{
			name:     "upgrade-patch flow",
			scenario: "name: a\nflows: [upgrade-patch]\nplatforms: [gke]\npersistence: elasticsearch\n",
		},
		{
			name:     "no persistence field",
			scenario: "name: a\nflows: [upgrade-minor]\nplatforms: [gke]\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chartDir, regDir, _ := syntheticChartWithPrevious(t, depsWithoutElasticsearch)
			writeManifest(t, regDir, "    - id: a\n      shortname: a\n      tier: 1\n      enabled: true\n")
			writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"), tc.scenario)
			if tc.withHook {
				writeFile(t, filepath.Join(regDir, "hooks", "mig.yaml"),
					"description: migrate off the dropped subchart\nscript: "+bitnamiMigrationHookScript+"\n")
				writeFile(t, filepath.Join(chartDir, "test", "integration", "scenarios", "pre-setup-scripts", bitnamiMigrationHookScript),
					"#!/usr/bin/env bash\n")
			}

			if _, err := LoadRegistry(chartDir); err != nil {
				t.Fatalf("want no error, got: %v", err)
			}
		})
	}
}

func TestRegistryValidatorAcceptsUpgradePersistenceWhenStillBundled(t *testing.T) {
	chartDir, regDir, _ := syntheticChartWithPrevious(t, depsWithElasticsearch)
	writeManifest(t, regDir, "    - id: a\n      shortname: a\n      tier: 1\n      enabled: true\n")
	writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"),
		"name: a\nflows: [upgrade-minor]\nplatforms: [gke]\npersistence: elasticsearch\n")

	if _, err := LoadRegistry(chartDir); err != nil {
		t.Fatalf("want no error, got: %v", err)
	}
}

func TestRegistryValidatorRejectsUpgradePersistenceMissingFromPreviousVersion(t *testing.T) {
	chartDir, regDir, _ := syntheticChartWithPrevious(t, depsWithElasticsearch)
	writePersistence(t, chartDir, "rdbms-self-signed", "")
	writeManifest(t, regDir, "    - id: a\n      shortname: a\n      tier: 1\n      enabled: true\n")
	writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"),
		"name: a\nflows: [upgrade-minor]\nplatforms: [gke]\npersistence: rdbms-self-signed\n")

	_, err := LoadRegistry(chartDir)
	if err == nil || !strings.Contains(err.Error(), "does not resolve in chart version") {
		t.Fatalf("want missing previous-version persistence error, got: %v", err)
	}
}

func TestRegistryValidatorExemptsModularUpgradePersistenceMissingFromPreviousVersion(t *testing.T) {
	chartDir, regDir, _ := syntheticChartWithPrevious(t, depsWithElasticsearch)
	writePersistence(t, chartDir, "rdbms-self-signed", "")
	writeManifest(t, regDir, "    - id: a\n      shortname: a\n      tier: 1\n      enabled: true\n")
	writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"),
		"name: a\nflows: [modular-upgrade-minor]\nplatforms: [gke]\npersistence: rdbms-self-signed\n")

	if _, err := LoadRegistry(chartDir); err != nil {
		t.Fatalf("want no error, got: %v", err)
	}
}

func TestRegistryValidatorAcceptsUpgradePersistenceWithoutPreviousVersion(t *testing.T) {
	_, chartDir, regDir := syntheticChart(t)
	writeManifest(t, regDir, "    - id: a\n      shortname: a\n      tier: 1\n      enabled: true\n")
	writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"),
		"name: a\nflows: [upgrade-minor]\nplatforms: [gke]\npersistence: elasticsearch\n")

	if _, err := LoadRegistry(chartDir); err != nil {
		t.Fatalf("want no error, got: %v", err)
	}
}

const (
	credentialsFile      = "external-secret-integration-test-credentials.yaml"
	credentialsVaultFile = "external-secret-integration-test-credentials-vault.yaml"
	templateCredentials  = "spec:\n  target:\n    template:\n      data:\n        kept: x\n        dropped: y\n"
	dataCredentialsKept  = "spec:\n  data:\n    - secretKey: kept\n"
	dataCredentialsBoth  = "spec:\n  data:\n    - secretKey: kept\n    - secretKey: dropped\n"
)

func writeCredentials(t *testing.T, chartDir, name, body string) {
	t.Helper()
	dir := filepath.Join(chartDir, "test", "integration", "external-secrets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, name), body)
}

func writeIdentityValues(t *testing.T, chartDir, secretKey string) {
	t.Helper()
	writeFile(t, filepath.Join(chartDir, "test", "integration", "scenarios", "chart-full-setup", "values-identity.yaml"),
		"identity:\n  existingSecret:\n    name: integration-test-credentials\n  existingSecretKey: \""+secretKey+"\"\n")
}

func TestRegistryValidatorRejectsUpgradeCredentialKeysMissingFromCurrentVersion(t *testing.T) {
	for _, tc := range []struct {
		name  string
		flows string
		file  string
	}{
		{"upgrade-minor", "[upgrade-minor]", credentialsFile},
		{"install and upgrade-minor", "[install, upgrade-minor]", credentialsFile},
		{"vault manifest", "[upgrade-minor]", credentialsVaultFile},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chartDir, regDir, prevChartDir := syntheticChartWithPrevious(t, depsWithElasticsearch)
			writeCredentials(t, prevChartDir, tc.file, templateCredentials)
			writeCredentials(t, chartDir, tc.file, dataCredentialsKept)
			writeIdentityValues(t, prevChartDir, "dropped")
			writeManifest(t, regDir, "    - id: a\n      shortname: a\n      tier: 1\n      enabled: true\n")
			writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"),
				"name: a\nflows: "+tc.flows+"\nplatforms: [gke]\n")

			_, err := LoadRegistry(chartDir)
			if err == nil || !strings.Contains(err.Error(), tc.file+": dropped") {
				t.Fatalf("want missing credential key error, got: %v", err)
			}
		})
	}
}

func TestRegistryValidatorAcceptsUpgradeCredentialKeys(t *testing.T) {
	for _, tc := range []struct {
		name      string
		flows     string
		current   string
		prevReads string
	}{
		{"current version keeps every key", "[upgrade-minor]", dataCredentialsBoth, "dropped"},
		{"previous version does not read the dropped key", "[upgrade-minor]", dataCredentialsKept, "kept"},
		{"previous version reads a longer key name", "[upgrade-minor]", dataCredentialsKept, "legacy-dropped"},
		{"install flow", "[install]", dataCredentialsKept, "dropped"},
		{"upgrade-patch flow", "[upgrade-patch]", dataCredentialsKept, "dropped"},
		{"current version has no manifest", "[upgrade-minor]", "", "dropped"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chartDir, regDir, prevChartDir := syntheticChartWithPrevious(t, depsWithElasticsearch)
			writeCredentials(t, prevChartDir, credentialsFile, templateCredentials)
			writeIdentityValues(t, prevChartDir, tc.prevReads)
			if tc.current != "" {
				writeCredentials(t, chartDir, credentialsFile, tc.current)
			}
			writeManifest(t, regDir, "    - id: a\n      shortname: a\n      tier: 1\n      enabled: true\n")
			writeFile(t, filepath.Join(regDir, "scenarios", "a.yaml"),
				"name: a\nflows: "+tc.flows+"\nplatforms: [gke]\n")

			if _, err := LoadRegistry(chartDir); err != nil {
				t.Fatalf("want no error, got: %v", err)
			}
		})
	}
}

// TestRegistryValidatorRejectsMissingExtraValues exercises checkExtraValues:
// a scenario's relative extra-values path must resolve under chart-full-setup;
// a dangling reference is caught at validation, not at deploy time. Absolute
// paths are runtime-supplied and intentionally skipped.
func TestRegistryValidatorRejectsMissingExtraValues(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	cfg.Integration.Case.PR.Scenarios[0].ExtraValues = []string{"values/extra/nope.yaml"}
	err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "nope.yaml") {
		t.Fatalf("want missing-extra-values error, got: %v", err)
	}

	// An absolute path is not validated (runtime-supplied).
	cfg.Integration.Case.PR.Scenarios[0].ExtraValues = []string{"/tmp/runtime-supplied.yaml"}
	if err := (&RegistryValidator{ChartDir: abs}).Validate(cfg); err != nil {
		t.Fatalf("absolute extra-values must skip validation, got: %v", err)
	}
}

// TestRegistryValidatorRejectsExtraValuesPathTraversal pins the traversal
// guard in checkExtraValues: a relative path that escapes chart-full-setup
// via `..` must be rejected even if the target file exists on disk.
func TestRegistryValidatorRejectsExtraValuesPathTraversal(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	cfg.Integration.Case.PR.Scenarios[0].ExtraValues = []string{"../../etc/passwd"}
	err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "escapes chart-full-setup") {
		t.Fatalf("want path-traversal rejection, got: %v", err)
	}
}

// TestRegistryValidatorRejectsMissingDepValuesFile exercises checkDep.
// values-file paths are repo-root-relative (matching runner.go:1742); a
// dangling reference must be caught at validation, not at deploy time.
func TestRegistryValidatorRejectsMissingDepValuesFile(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	cfg.Integration.Case.PR.Scenarios[0].Dependencies = []ChartDependency{{
		ReleaseName: "synthetic-dep",
		ValuesFile:  "does/not/exist.yaml",
	}}
	err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "does/not/exist.yaml") {
		t.Fatalf("want missing-dep-values error, got: %v", err)
	}
}

// TestRegistryValidatorRejectsHookValidateFailure covers the upstream
// LifecycleHook.Validate rejection path. The validator delegates to
// LifecycleHook.Validate for cross-field invariants (description present,
// exactly one of fixtures/script). A hook with both set must be flagged
// even though both basenames individually resolve.
func TestRegistryValidatorRejectsHookValidateFailure(t *testing.T) {
	abs := absChartDir(t)
	cfg, err := LoadRegistry(abs)
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	cfg.Integration.Case.PR.Scenarios[0].PreInstall = &LifecycleHook{
		Fixtures:    []string{"postgresql-cluster.yaml"},
		Script:      "pre-upgrade.sh",
		Description: "both set — must be rejected",
	}
	err = (&RegistryValidator{ChartDir: abs}).Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "exactly one of fixtures or script") {
		t.Fatalf("want hook-validate error, got: %v", err)
	}
}

// TestLoadRegistryCachesHooksAndDepsByID asserts the per-ID caches in
// LoadRegistry return identical content across scenarios that reference
// the same ID. alpha and beta in testdata/registry-good both reference
// `cnpg-default` (hook) and `keycloak-26` + `elasticsearch-8.5.1` (deps);
// a cache miscompute would silently swap content between scenarios.
func TestLoadRegistryCachesHooksAndDepsByID(t *testing.T) {
	cfg, err := LoadRegistry(absChartDir(t))
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	scns := cfg.Integration.Case.PR.Scenarios
	if len(scns) < 2 || scns[0].Name != "alpha" || scns[1].Name != "beta" {
		t.Fatalf("expected alpha + beta as first two scenarios, got %+v", scns)
	}
	// Same hook ID → cached pointer is reused.
	if scns[0].PreInstall != scns[1].PreInstall {
		t.Errorf("hook cache: alpha.PreInstall (%p) != beta.PreInstall (%p)", scns[0].PreInstall, scns[1].PreInstall)
	}
	// Same dep IDs → cached values identical (deps are stored by value, not pointer).
	if len(scns[0].Dependencies) < 2 || len(scns[1].Dependencies) < 2 {
		t.Fatalf("expected ≥2 deps on alpha and beta, got %d/%d", len(scns[0].Dependencies), len(scns[1].Dependencies))
	}
	if !reflect.DeepEqual(scns[0].Dependencies[0], scns[1].Dependencies[0]) {
		t.Errorf("dep cache: alpha[0] != beta[0]\nalpha: %+v\nbeta:  %+v", scns[0].Dependencies[0], scns[1].Dependencies[0])
	}
	if !reflect.DeepEqual(scns[0].Dependencies[1], scns[1].Dependencies[1]) {
		t.Errorf("dep cache: alpha[1] != beta[1]\nalpha: %+v\nbeta:  %+v", scns[0].Dependencies[1], scns[1].Dependencies[1])
	}
}

// syntheticChart sets up a throwaway charts/camunda-platform-99.99 layout
// under t.TempDir() with the registry + basename-resolution directories
// the validator stats. Returns (repoRoot, chartDir, registryDir).
func syntheticChart(t *testing.T) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	chartDir := filepath.Join(dir, "charts", "camunda-platform-99.99")
	regDir := filepath.Join(chartDir, "test", "ci", "registry")
	dirs := []string{
		filepath.Join(regDir, "scenarios"),
		filepath.Join(regDir, "hooks"),
		filepath.Join(regDir, "dependencies"),
		filepath.Join(chartDir, "test", "integration", "scenarios", "common", "resources"),
		filepath.Join(chartDir, "test", "integration", "scenarios", "pre-setup-scripts"),
		filepath.Join(chartDir, "test", "integration", "scenarios", "chart-full-setup", "values", "features"),
		filepath.Join(chartDir, "test", "integration", "scenarios", "chart-full-setup", "values", "persistence"),
		filepath.Join(dir, ".github", "config"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Permissive default so tests that don't care about permitted-flows pass.
	writePermittedFlows(t, dir, "rules: []\n")
	writePersistence(t, chartDir, "elasticsearch", "")
	return dir, chartDir, regDir
}

func writePersistence(t *testing.T, chartDir, name, body string) {
	t.Helper()
	dir := filepath.Join(chartDir, "test", "integration", "scenarios", "chart-full-setup", "values", "persistence")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, name+".yaml"), body)
}

func syntheticChartWithPrevious(t *testing.T, currentDeps string) (string, string, string) {
	t.Helper()
	repoRoot, chartDir, regDir := syntheticChart(t)
	writeFile(t, filepath.Join(chartDir, "Chart.yaml"), "name: camunda-platform\ndependencies:\n"+currentDeps)
	writePersistence(t, chartDir, "elasticsearch-companion", "")

	prevChartDir := filepath.Join(repoRoot, "charts", "camunda-platform-99.98")
	if err := os.MkdirAll(prevChartDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(prevChartDir, "Chart.yaml"), "name: camunda-platform\ndependencies:\n"+depsWithElasticsearch)
	writePersistence(t, prevChartDir, "elasticsearch", "elasticsearch:\n  enabled: true\n")
	writePersistence(t, prevChartDir, "elasticsearch-companion", "elasticsearch:\n  enabled: false\n")
	return chartDir, regDir, prevChartDir
}

// writeManifest writes a minimal manifest.yaml whose scenarios block is the
// caller-supplied YAML fragment (must be properly indented under `scenarios:`).
func writeManifest(t *testing.T, regDir, scenariosFragment string) {
	t.Helper()
	manifest := "integration:\n  vars:\n    tasksBaseDir: x\n    valuesBaseDir: x\n    chartsBaseDir: x\n  scenarios:\n" + scenariosFragment
	writeFile(t, filepath.Join(regDir, "manifest.yaml"), manifest)
}

func writePermittedFlows(t *testing.T, repoRoot, body string) {
	t.Helper()
	writeFile(t, filepath.Join(repoRoot, ".github", "config", "permitted-flows.yaml"), "defaults:\n  flows: []\n"+body)
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestRegistryValidatorValuesLayers(t *testing.T) {
	for _, tc := range []struct{ name, persistence, feature, want string }{
		{"valid", "elasticsearch", "multitenancy", ""},
		{"missing feature", "elasticsearch", "nonexistent-feature", `feature "nonexistent-feature": missing values file`},
		{"missing persistence", "nonexistent-persistence", "multitenancy", `persistence "nonexistent-persistence": missing values file`},
		{"feature traversal", "elasticsearch", "../persistence/elasticsearch", `feature reference "../persistence/elasticsearch" must be a plain filename`},
		{"persistence traversal", "../features/multitenancy", "multitenancy", `persistence reference "../features/multitenancy" must be a plain filename`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, chartDir, regDir := syntheticChart(t)
			writeFile(t, filepath.Join(chartFullSetup(chartDir), "values", "features", "multitenancy.yaml"), "{}\n")
			writeManifest(t, regDir, "    - id: test\n      shortname: test\n      tier: 1\n      enabled: true\n")
			writeFile(t, filepath.Join(regDir, "scenarios", "test.yaml"),
				fmt.Sprintf("name: test\nauth: keycloak\nflows: [install]\nplatforms: [gke]\npersistence: %s\nfeatures: [%s]\n", tc.persistence, tc.feature))
			_, err := LoadRegistry(chartDir)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestResolveScenarioLocalPresetDropsInfraLayer(t *testing.T) {
	repoRoot, err := filepath.Abs("../../..")
	require.NoError(t, err)
	for _, tc := range []struct {
		preset    string
		infraType string
	}{{"", "distroci"}, {"kind", ""}} {
		t.Run("preset="+tc.preset, func(t *testing.T) {
			flags := config.RuntimeFlags{
				Chart: config.ChartFlags{ChartPath: filepath.Join(repoRoot, "charts", "camunda-platform-8.10")},
				Deployment: config.DeploymentFlags{
					Scenarios: []string{"orchestration-tls"}, Flow: "install", Platform: "gke", LocalPreset: tc.preset,
				},
			}
			require.NoError(t, ResolveScenario(&flags, nil))
			require.Equal(t, tc.infraType, flags.Selection.InfraType)
			cfg, err := scenarios.BuildDeploymentConfig(flags.Deployment.ScenarioPath, "orchestration-tls", scenarios.BuilderOverrides{
				Resolved: true, Identity: flags.Selection.Identity, Persistence: flags.Selection.Persistence,
				Platform: "gke", Features: flags.Selection.Features, InfraType: flags.Selection.InfraType, Flow: "install",
			})
			require.NoError(t, err)
			files, err := cfg.ResolvePaths(flags.Deployment.ScenarioPath)
			require.NoError(t, err)
			hasInfra := false
			for _, f := range files {
				hasInfra = hasInfra || strings.HasSuffix(f, "values-infra-distroci.yaml")
			}
			require.Equal(t, tc.preset == "", hasInfra)
		})
	}
}
