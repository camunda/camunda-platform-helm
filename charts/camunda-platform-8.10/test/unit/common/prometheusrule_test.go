// Copyright 2022 Camunda Services GmbH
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

package camunda

import (
	"camunda-platform/test/unit/testhelpers"
	"camunda-platform/test/unit/utils"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"sigs.k8s.io/yaml"
)

const prometheusRuleTemplate = "templates/prometheus-rule/orchestration-prometheus-rule.yaml"

func TestGoldenPrometheusRuleOrchestrationDefaults(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &utils.TemplateGoldenTest{
		ChartPath:      chartPath,
		Release:        "camunda-platform-test",
		Namespace:      "camunda-platform-test",
		GoldenFileName: "orchestration-prometheus-rule",
		Templates:      []string{prometheusRuleTemplate},
		SetValues:      map[string]string{"prometheusRule.enabled": "true"},
	})
}

func TestGoldenPrometheusRuleOrchestrationAllAlerts(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &utils.TemplateGoldenTest{
		ChartPath:      chartPath,
		Release:        "camunda-platform-test",
		Namespace:      "camunda-platform-test",
		GoldenFileName: "orchestration-prometheus-rule-all-alerts",
		Templates:      []string{prometheusRuleTemplate},
		SetValues: map[string]string{
			"prometheusRule.enabled":                             "true",
			"prometheusRule.alerts.pendingIncidents.enabled":     "true",
			"prometheusRule.alerts.pendingIncidents.severity":    "info",
			"prometheusRule.alerts.exporterLag.thresholdSeconds": "8",
		},
	})
}

func TestPrometheusRuleRendering(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	notRendered := func(t *testing.T, output string, err error) {
		require.ErrorContains(t, err, "could not find template "+prometheusRuleTemplate+" in chart")
	}

	testhelpers.RunTestCasesE(t, chartPath, "camunda-platform-test", "camunda-platform-prometheusrule", []string{prometheusRuleTemplate}, []testhelpers.TestCase{
		{
			Name:     "TestNotRenderedByDefault",
			Values:   map[string]string{},
			Verifier: notRendered,
		},
		{
			Name: "TestNotRenderedWithoutOrchestration",
			Values: map[string]string{
				"prometheusRule.enabled":       "true",
				"orchestration.enabled":        "false",
				"identity.enabled":             "true",
				"global.identity.auth.enabled": "true",
			},
			Verifier: notRendered,
		},
		{
			Name:   "TestPendingIncidentsOffByDefault",
			Values: map[string]string{"prometheusRule.enabled": "true"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "alert: CamundaPartitionUnhealthy")
				require.NotContains(t, output, "alert: CamundaPendingIncidents")
			},
		},
		{
			Name: "TestPendingIncidentsQueriesTheExposedGaugeName",
			Values: map[string]string{
				"prometheusRule.enabled":                         "true",
				"prometheusRule.alerts.pendingIncidents.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				// The broker registers the gauge zeebe.pending.incidents.total, and the Prometheus
				// registry strips the reserved _total suffix, so the exposed series has no suffix.
				require.Contains(t, output, "(zeebe_pending_incidents{")
				require.NotContains(t, output, "zeebe_pending_incidents_total")
			},
		},
		{
			Name:   "TestSeverityIsAlwaysAString",
			Values: map[string]string{"prometheusRule.enabled": "true"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				// PrometheusRule labels must be strings; quoting keeps a value such as "1" a string.
				require.Contains(t, output, `severity: "critical"`)
				require.NotContains(t, output, "severity: critical")
			},
		},
		{
			Name: "TestSingleAlertDisabled",
			Values: map[string]string{
				"prometheusRule.enabled":                    "true",
				"prometheusRule.alerts.exporterLag.enabled": "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "alert: CamundaExporterLagHigh")
				require.Contains(t, output, "alert: CamundaExporterNotExporting")
			},
		},
		{
			Name:   "TestSelectorFollowsTheZoneAwareStatefulSetName",
			Values: zoneAwareValues(map[string]string{}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, `pod=~"camunda-platform-test-zeebe-zone-a-[0-9]+"`)
				require.NotContains(t, output, `pod=~"camunda-platform-test-zeebe-[0-9]+"`)
			},
		},
		{
			Name:   "TestSelectorIncludesTheRetainedUnzonedBrokers",
			Values: zoneAwareValues(map[string]string{"orchestration.partitioning.keepUnzonedBrokers": "true"}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, `pod=~"(camunda-platform-test-zeebe-zone-a|camunda-platform-test-zeebe)-[0-9]+"`)
			},
		},
		{
			Name: "TestEveryAlertNamesItsRelease",
			Values: map[string]string{
				"prometheusRule.enabled":                         "true",
				"prometheusRule.alerts.pendingIncidents.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, 4, strings.Count(output, `camunda_release: "camunda-platform-test"`))
			},
		},
		{
			Name:   "TestLatencyQuantileKeepsThePhysicalTenant",
			Values: map[string]string{"prometheusRule.enabled": "true"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "sum by (le, namespace, pod, physicalTenant, partition)")
			},
		},
		{
			Name: "TestCustomLabelsAreRenderedWithTpl",
			Values: map[string]string{
				"prometheusRule.enabled":     "true",
				"prometheusRule.labels.team": `for-{{ .Release.Name }}`,
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "team: for-camunda-platform-test")
				require.NotContains(t, output, "{{ .Release.Name }}")
			},
		},
		{
			Name: "TestDurationsAndThresholdFollowTheValues",
			Values: map[string]string{
				"prometheusRule.enabled":                           "true",
				"prometheusRule.alerts.partitionHealth.for":        "1h",
				"prometheusRule.alerts.exporterState.for":          "2h",
				"prometheusRule.alerts.exporterLag.for":            "3h",
				"prometheusRule.alerts.pendingIncidents.enabled":   "true",
				"prometheusRule.alerts.pendingIncidents.for":       "4h",
				"prometheusRule.alerts.pendingIncidents.threshold": "7",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				for _, d := range []string{"for: 1h", "for: 2h", "for: 3h", "for: 4h"} {
					require.Contains(t, output, d)
				}
				require.Contains(t, output, `[0-9]+"}) > 7`)
			},
		},
		{
			Name: "TestPartitionHealthAndExporterStateCanBeTurnedOff",
			Values: map[string]string{
				"prometheusRule.enabled":                        "true",
				"prometheusRule.alerts.partitionHealth.enabled": "false",
				"prometheusRule.alerts.exporterState.enabled":   "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "alert: CamundaPartitionUnhealthy")
				require.NotContains(t, output, "alert: CamundaExporterNotExporting")
				require.Contains(t, output, "alert: CamundaExporterLagHigh")
			},
		},
		{
			Name:   "TestSelectorStaysPlainWithRoundRobin",
			Values: map[string]string{"prometheusRule.enabled": "true"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, `pod=~"camunda-platform-test-zeebe-[0-9]+"`)
			},
		},
	})
}

// zoneAwareValues renders this release as zone "zone-a" of a zone-aware cluster of two zones.
func zoneAwareValues(extra map[string]string) map[string]string {
	values := map[string]string{
		"prometheusRule.enabled":                               "true",
		"orchestration.profiles.broker":                        "true",
		"orchestration.partitioning.scheme":                    "zone-aware",
		"orchestration.partitioning.zone":                      "zone-a",
		"orchestration.partitioning.zones[0].name":             "zone-a",
		"orchestration.partitioning.zones[0].numberOfBrokers":  "1",
		"orchestration.partitioning.zones[0].numberOfReplicas": "1",
		"orchestration.partitioning.zones[0].priority":         "100",
		"orchestration.partitioning.zones[1].name":             "zone-b",
		"orchestration.partitioning.zones[1].numberOfBrokers":  "1",
		"orchestration.partitioning.zones[1].numberOfReplicas": "1",
		"orchestration.partitioning.zones[1].priority":         "50",
	}
	for k, v := range extra {
		values[k] = v
	}
	return values
}

const promtoolTests = `
evaluation_interval: 1m
rule_files:
  - rules.yaml
tests:
  - interval: 1m
    input_series:
      - series: 'zeebe_health{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1"}'
        values: '1 1 0 0 0 0 0 0 0'
      - series: 'zeebe_health{namespace="NS", pod="camunda-platform-test-zeebe-1", partition="1"}'
        values: '1 1 1 1 1 1 1 1 1'
      - series: 'zeebe_health{namespace="other", pod="camunda-platform-test-zeebe-0", partition="1"}'
        values: '0 0 0 0 0 0 0 0 0'
      - series: 'zeebe_health{namespace="NS", pod="camunda-platform-test-zeebe-2", partition="1"}'
        values: '2 2 2 2 2 2 2 2 2'
    alert_rule_test:
      - eval_time: 3m
        alertname: CamundaPartitionUnhealthy
        exp_alerts: []
      - eval_time: 8m
        alertname: CamundaPartitionUnhealthy
        exp_alerts:
          - exp_labels:
              severity: critical
              camunda_release: camunda-platform-test
              namespace: NS
              pod: camunda-platform-test-zeebe-0
              partition: "1"
            exp_annotations:
              summary: Partition 1 is unhealthy on camunda-platform-test-zeebe-0
              description: The health of partition 1 on camunda-platform-test-zeebe-0 has not been healthy for 5m.
  - interval: 1m
    input_series:
      - series: 'zeebe_exporter_state{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1"}'
        values: '0+0x5 1+0x20'
    alert_rule_test:
      - eval_time: 5m
        alertname: CamundaExporterNotExporting
        exp_alerts: []
      - eval_time: 25m
        alertname: CamundaExporterNotExporting
        exp_alerts:
          - exp_labels:
              severity: warning
              camunda_release: camunda-platform-test
              namespace: NS
              pod: camunda-platform-test-zeebe-0
              partition: "1"
            exp_annotations:
              summary: An exporter on partition 1 is not exporting on camunda-platform-test-zeebe-0
              description: An exporter on partition 1 of camunda-platform-test-zeebe-0 has not been in the exporting state for 15m.
  - interval: 1m
    input_series:
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="0.005"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="0.01"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="0.025"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="0.05"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="0.075"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="0.1"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="0.25"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="0.5"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="0.75"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="1"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="2.5"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="5"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="7.5"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="10"}'
        values: '0+0x30'
      - series: 'zeebe_exporting_latency_seconds_bucket{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1", le="+Inf"}'
        values: '0+10x30'
    alert_rule_test:
      - eval_time: 5m
        alertname: CamundaExporterLagHigh
        exp_alerts: []
      - eval_time: 25m
        alertname: CamundaExporterLagHigh
        exp_alerts:
          - exp_labels:
              severity: warning
              camunda_release: camunda-platform-test
              namespace: NS
              pod: camunda-platform-test-zeebe-0
              partition: "1"
            exp_annotations:
              summary: Exporting lag is high on partition 1 of camunda-platform-test-zeebe-0
              description: The P99 time between writing a record and exporting it on partition 1 of camunda-platform-test-zeebe-0 has been above 5s for 10m.
  - interval: 1m
    input_series:
      - series: 'zeebe_pending_incidents{namespace="NS", pod="camunda-platform-test-zeebe-0", partition="1"}'
        values: '0+0x10 3+0x60'
    alert_rule_test:
      - eval_time: 20m
        alertname: CamundaPendingIncidents
        exp_alerts: []
      - eval_time: 50m
        alertname: CamundaPendingIncidents
        exp_alerts:
          - exp_labels:
              severity: warning
              camunda_release: camunda-platform-test
              namespace: NS
            exp_annotations:
              summary: Process instances have unresolved incidents in NS
              description: More than 0 incidents have been pending for 30m.
`

// latencyBuckets are the finite bucket boundaries of the exporting latency timer.
var latencyBuckets = []string{"0.005", "0.01", "0.025", "0.05", "0.075", "0.1", "0.25", "0.5", "0.75", "1", "2.5", "5", "7.5", "10"}

// tenantLatencySeries renders the buckets of one physical tenant: perMinuteWithin finished exports
// a minute land in the finite buckets (all of them, as the buckets are cumulative), perMinuteSlow
// ones only in +Inf.
func tenantLatencySeries(tenant string, perMinuteWithin, perMinuteSlow int) string {
	var b strings.Builder
	for _, le := range append(append([]string{}, latencyBuckets...), "+Inf") {
		rate := perMinuteWithin
		if le == "+Inf" {
			rate = perMinuteWithin + perMinuteSlow
		}
		fmt.Fprintf(&b, "      - series: 'zeebe_exporting_latency_seconds_bucket{namespace=\"NS\", pod=\"camunda-platform-test-zeebe-0\", physicalTenant=\"%s\", partition=\"1\", le=\"%s\"}'\n        values: '0+%dx30'\n", tenant, le, rate)
	}
	return b.String()
}

// A busy tenant with fast exports shares the pod and the partition number with a quiet tenant
// whose exports are all slow: summed together the quiet tenant would not move the P99.
func tenantPromtoolTests() string {
	return `
evaluation_interval: 1m
rule_files:
  - rules.yaml
tests:
  - interval: 1m
    input_series:
` + tenantLatencySeries("fast", 1000, 0) + tenantLatencySeries("slow", 0, 10) + `    alert_rule_test:
      - eval_time: 25m
        alertname: CamundaExporterLagHigh
        exp_alerts:
          - exp_labels:
              severity: warning
              camunda_release: camunda-platform-test
              namespace: NS
              pod: camunda-platform-test-zeebe-0
              physicalTenant: slow
              partition: "1"
            exp_annotations:
              summary: Exporting lag is high on partition 1 of camunda-platform-test-zeebe-0
              description: The P99 time between writing a record and exporting it on partition 1 of camunda-platform-test-zeebe-0 has been above 5s for 10m.
`
}

func promtoolBinary(t *testing.T) string {
	t.Helper()

	if path := os.Getenv("PROMTOOL"); path != "" {
		return path
	}
	path, err := exec.LookPath("promtool")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("promtool not found on PATH; run `make tools.promtool-install`")
		}
		t.Skip("promtool not found on PATH or in $PROMTOOL; run `make tools.promtool-install`")
	}
	return path
}

func TestPrometheusRulePromtool(t *testing.T) {
	t.Parallel()

	promtool := promtoolBinary(t)
	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	namespace := "NS"
	output, err := testhelpers.RenderTestCaseE(t, chartPath, "camunda-platform-test", namespace, []string{prometheusRuleTemplate}, testhelpers.TestCase{
		Name: "promtool",
		Values: map[string]string{
			"prometheusRule.enabled":                         "true",
			"prometheusRule.alerts.pendingIncidents.enabled": "true",
		},
	})
	require.NoError(t, err)

	var rule struct {
		Spec map[string]any `json:"spec"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(output), &rule))
	rules, err := yaml.Marshal(rule.Spec)
	require.NoError(t, err)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rules.yaml"), rules, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rules_test.yaml"), []byte(strings.ReplaceAll(promtoolTests, "NS", namespace)), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tenants_test.yaml"), []byte(strings.ReplaceAll(tenantPromtoolTests(), "NS", namespace)), 0o600))

	for _, args := range [][]string{{"check", "rules", "rules.yaml"}, {"test", "rules", "rules_test.yaml"}, {"test", "rules", "tenants_test.yaml"}} {
		cmd := exec.Command(promtool, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "promtool %s:\n%s", strings.Join(args, " "), out)
	}
}
