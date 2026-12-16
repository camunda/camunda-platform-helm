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
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"scripts/deploy-camunda/config"

	"github.com/stretchr/testify/require"
)

type fakeClusterProbe struct {
	labels map[string]bool
	crds   map[string]bool
	err    error
}

func (f fakeClusterProbe) HasNodeWithLabel(_ context.Context, key, value string) (bool, error) {
	return f.labels[key+"="+value], f.err
}

func (f fakeClusterProbe) HasCRD(_ context.Context, group, kind string) (bool, error) {
	return f.crds[kind+"."+group], f.err
}

func useClusterProbe(t *testing.T, probe clusterProbe, err error) {
	t.Helper()
	original := newClusterProbe
	newClusterProbe = func(string) (clusterProbe, error) { return probe, err }
	t.Cleanup(func() { newClusterProbe = original })
}

var allCRDs = map[string]bool{
	"ServiceMonitor.monitoring.coreos.com": true,
	"ExternalSecret.external-secrets.io":   true,
}

func checkByName(t *testing.T, checks []Check, name string) Check {
	t.Helper()
	for _, c := range checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no check %q in %+v", name, checks)
	return Check{}
}

func TestScenarioClusterNeeds(t *testing.T) {
	dir := t.TempDir()
	infra := writeTempYAML(t, dir, "infra.yaml", "operate:\n  nodeSelector:\n    workload: distroci\nlist:\n- nodeSelector: {workload: distroci}\n")
	smOn := writeTempYAML(t, dir, "on.yaml", "prometheusServiceMonitor: {enabled: true}\n")
	smOff := writeTempYAML(t, dir, "off.yaml", "prometheusServiceMonitor: {enabled: false}\n")

	needs := scenarioClusterNeeds([]string{infra, smOn, "/nonexistent.yaml"}, nil, true)
	require.Equal(t, [][2]string{{"workload", "distroci"}}, needs.NodeLabels)
	require.True(t, needs.ServiceMonitor)
	require.True(t, needs.ExternalSecret)

	require.False(t, scenarioClusterNeeds([]string{smOn, smOff}, nil, false).ServiceMonitor, "last file wins")
	require.False(t, scenarioClusterNeeds([]string{smOn}, map[string]string{"prometheusServiceMonitor.enabled": "false"}, false).ServiceMonitor, "--set wins")
	require.True(t, scenarioClusterNeeds(nil, nil, false).empty())
}

func TestCheckClusterPrereqs(t *testing.T) {
	ctx := context.Background()
	needs := clusterNeeds{NodeLabels: [][2]string{{"workload", "distroci"}}, ServiceMonitor: true, ExternalSecret: true}
	const (
		label = clusterCheckPrefix + "node label workload=distroci"
		sm    = clusterCheckPrefix + "CRD ServiceMonitor"
		eso   = clusterCheckPrefix + "CRD ExternalSecret"
	)

	t.Run("all present pass", func(t *testing.T) {
		useClusterProbe(t, fakeClusterProbe{labels: map[string]bool{"workload=distroci": true}, crds: allCRDs}, nil)
		checks := checkClusterPrereqs(ctx, "ctx", needs)
		require.Len(t, checks, 3)
		for _, c := range checks {
			require.Equal(t, StatusOK, c.Status, c.Name)
		}
	})

	t.Run("missing node label warns and names it", func(t *testing.T) {
		useClusterProbe(t, fakeClusterProbe{crds: allCRDs}, nil)
		c := checkByName(t, checkClusterPrereqs(ctx, "ctx", needs), label)
		require.Equal(t, StatusWarn, c.Status)
		require.Contains(t, c.Detail, "workload=distroci")
		require.Contains(t, c.Remediation, "kubectl label node <node> workload=distroci")
	})

	t.Run("missing ServiceMonitor CRD fails and names it", func(t *testing.T) {
		useClusterProbe(t, fakeClusterProbe{labels: map[string]bool{"workload=distroci": true}, crds: map[string]bool{"ExternalSecret.external-secrets.io": true}}, nil)
		c := checkByName(t, checkClusterPrereqs(ctx, "ctx", needs), sm)
		require.Equal(t, StatusFail, c.Status)
		require.Contains(t, c.Detail, "ServiceMonitor.monitoring.coreos.com")
		require.Contains(t, c.Remediation, "prometheusServiceMonitor.enabled: false")
	})

	t.Run("missing ExternalSecret CRD warns and names it", func(t *testing.T) {
		useClusterProbe(t, fakeClusterProbe{labels: map[string]bool{"workload=distroci": true}, crds: map[string]bool{"ServiceMonitor.monitoring.coreos.com": true}}, nil)
		c := checkByName(t, checkClusterPrereqs(ctx, "ctx", needs), eso)
		require.Equal(t, StatusWarn, c.Status)
		require.Contains(t, c.Detail, "ExternalSecret.external-secrets.io")
		require.Contains(t, c.Remediation, "External Secrets Operator")
	})

	t.Run("cluster errors only warn", func(t *testing.T) {
		useClusterProbe(t, fakeClusterProbe{err: errors.New("forbidden")}, nil)
		for _, c := range checkClusterPrereqs(ctx, "ctx", needs) {
			require.Equal(t, StatusWarn, c.Status, c.Name)
		}
		useClusterProbe(t, nil, errors.New("no context"))
		checks := checkClusterPrereqs(ctx, "ctx", needs)
		require.Len(t, checks, 1)
		require.Equal(t, StatusWarn, checks[0].Status)
	})

	t.Run("nothing needed makes no cluster call", func(t *testing.T) {
		useClusterProbe(t, nil, errors.New("must not be called"))
		require.Empty(t, checkClusterPrereqs(ctx, "ctx", clusterNeeds{}))
	})
}

// A CI-shaped run (8.10 chart-full-setup, gke, distroci infra, ESO on) on a
// cluster that has the label and both CRDs produces only OK cluster checks.
func TestClusterPrereqsCIRunUnchanged(t *testing.T) {
	scenarioDir, err := filepath.Abs("../../../charts/camunda-platform-8.10/test/integration/scenarios/chart-full-setup")
	require.NoError(t, err)
	require.DirExists(t, scenarioDir)
	flags := &config.RuntimeFlags{
		Chart:             config.ChartFlags{ChartPath: filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(scenarioDir))))},
		Deployment:        config.DeploymentFlags{ScenarioPath: scenarioDir, Platform: "gke", Scenarios: []string{"elasticsearch"}},
		Selection:         config.SelectionFlags{Identity: "keycloak", Persistence: "elasticsearch", InfraType: "distroci"},
		SelectionResolved: true,
		Secrets:           config.SecretsFlags{ExternalSecrets: true},
	}
	files := resolvedScenarioValues(flags)
	require.NotEmpty(t, files)
	needs := scenarioClusterNeeds(files, nil, flags.Secrets.ExternalSecrets)
	require.Contains(t, needs.NodeLabels, [2]string{"workload", "distroci"})
	require.True(t, needs.ServiceMonitor)
	require.True(t, needs.ExternalSecret)

	useClusterProbe(t, fakeClusterProbe{labels: map[string]bool{"workload=distroci": true}, crds: allCRDs}, nil)
	r := &Report{Checks: checkClusterPrereqs(context.Background(), "gke-ci", needs)}
	require.True(t, r.OK())
	require.Empty(t, r.clusterWarnings())
	for _, c := range r.Checks {
		require.Equal(t, StatusOK, c.Status, c.Name)
		require.True(t, strings.HasPrefix(c.Name, clusterCheckPrefix))
	}
}

func TestPreflightWiresServiceMonitorCheck(t *testing.T) {
	const sm = clusterCheckPrefix + "CRD ServiceMonitor"
	extra := writeTempYAML(t, t.TempDir(), "sm.yaml", "prometheusServiceMonitor: {enabled: true}\n")
	run := func(t *testing.T, opts PreflightOptions, mutate func(*config.RuntimeFlags)) *Report {
		t.Helper()
		flags := &config.RuntimeFlags{}
		flags.Test.KubeContext = "test-ctx"
		flags.Deployment.ExtraValues = []string{extra}
		if mutate != nil {
			mutate(flags)
		}
		opts.SkipKubeReachability = true
		opts.SkipImageManifests = true
		return Preflight(context.Background(), flags, opts)
	}

	t.Run("missing CRD fails the report", func(t *testing.T) {
		useClusterProbe(t, fakeClusterProbe{}, nil)
		r := run(t, PreflightOptions{}, nil)
		require.Equal(t, StatusFail, checkByName(t, r.Checks, sm).Status)
		require.False(t, r.OK())
	})

	t.Run("present CRD passes", func(t *testing.T) {
		useClusterProbe(t, fakeClusterProbe{crds: allCRDs}, nil)
		r := run(t, PreflightOptions{}, nil)
		require.Equal(t, StatusOK, checkByName(t, r.Checks, sm).Status)
		require.True(t, r.OK())
	})

	t.Run("--set disables the check", func(t *testing.T) {
		useClusterProbe(t, nil, errors.New("must not be called"))
		r := run(t, PreflightOptions{}, func(f *config.RuntimeFlags) {
			f.Deployment.ExtraHelmSets = map[string]string{"prometheusServiceMonitor.enabled": "false"}
		})
		require.True(t, r.OK())
	})

	t.Run("SkipClusterPrereqs and render-only skip the cluster", func(t *testing.T) {
		useClusterProbe(t, nil, errors.New("must not be called"))
		require.True(t, run(t, PreflightOptions{SkipClusterPrereqs: true}, nil).OK())
		require.True(t, run(t, PreflightOptions{}, func(f *config.RuntimeFlags) { f.Deployment.RenderTemplates = true }).OK())
	})
}
