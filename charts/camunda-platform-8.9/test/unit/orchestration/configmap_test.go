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

package orchestration

import (
	camunda "camunda-platform/test/unit/common"
	"camunda-platform/test/unit/testhelpers"
	"camunda-platform/test/unit/utils"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type ConfigmapLegacyTemplateTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestConfigmapTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &ConfigmapLegacyTemplateTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/orchestration/configmap.yaml"},
	})
}

func TestGoldenConfigmapWithLog4j2(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &utils.TemplateGoldenTest{
		ChartPath:      chartPath,
		Release:        "camunda-platform-test",
		Namespace:      "camunda-platform-" + strings.ToLower(random.UniqueId()),
		GoldenFileName: "configmap-log4j2",
		Templates:      []string{"templates/orchestration/configmap.yaml"},
		SetValues:      map[string]string{"orchestration.log4j2": "<xml>\n</xml>"},
	})
}

func TestGoldenConfigmapWithAuthorizationsEnabled(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &utils.TemplateGoldenTest{
		ChartPath:      chartPath,
		Release:        "camunda-platform-test",
		Namespace:      "camunda-platform-" + strings.ToLower(random.UniqueId()),
		GoldenFileName: "configmap-authorizations",
		Templates:      []string{"templates/orchestration/configmap.yaml"},
		SetValues:      map[string]string{"global.authorizations.enabled": "true"},
	})
}

func TestGoldenConfigmapWithHistoryRetentionEnabled(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &utils.TemplateGoldenTest{
		ChartPath:      chartPath,
		Release:        "camunda-platform-test",
		Namespace:      "camunda-platform-" + strings.ToLower(random.UniqueId()),
		GoldenFileName: "configmap-retention",
		Templates:      []string{"templates/orchestration/configmap.yaml"},
		SetValues:      map[string]string{"orchestration.history.retention.enabled": "true"},
	})
}

func TestGoldenConfigmapWithRDBMSEnabled(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &utils.TemplateGoldenTest{
		ChartPath:      chartPath,
		Release:        "camunda-platform-test",
		Namespace:      "camunda-platform-" + strings.ToLower(random.UniqueId()),
		GoldenFileName: "configmap-rdbms",
		Templates:      []string{"templates/orchestration/configmap.yaml"},
		SetValues: map[string]string{
			"global.elasticsearch.enabled":                                       "false",
			"elasticsearch.enabled":                                              "false",
			"orchestration.exporters.rdbms.enabled":                              "true",
			"orchestration.data.secondaryStorage.type":                           "rdbms",
			"orchestration.data.secondaryStorage.rdbms.url":                      "jdbc:postgresql://rdbms:5432/camunda",
			"orchestration.data.secondaryStorage.rdbms.username":                 "camunda",
			"orchestration.data.secondaryStorage.rdbms.aws.enabled":              "true",
			"orchestration.data.secondaryStorage.rdbms.secret.existingSecret":    "camunda-rdbms-credentials",
			"orchestration.data.secondaryStorage.rdbms.secret.existingSecretKey": "password",
		},
	})
}

func (s *ConfigmapLegacyTemplateTest) TestAzureDocumentStoreDoesNotRenderSpringProperties() {
	testCases := []testhelpers.TestCase{
		{
			Name: "existing Azure secret",
			Values: map[string]string{
				"global.documentStore.activeStoreId":                                     "azure",
				"global.documentStore.type.azure.connectionString.secret.existingSecret": "azure-credentials",
			},
		},
		{
			Name: "inline Azure secret with a custom store ID",
			Values: map[string]string{
				"global.documentStore.activeStoreId":                                   "az1",
				"global.documentStore.type.azure.connectionString.secret.inlineSecret": "test-connection-string",
			},
		},
		{
			Name: "no Azure secret",
			Values: map[string]string{
				"global.documentStore.activeStoreId": "azure",
			},
		},
	}
	for caseIndex := range testCases {
		testCases[caseIndex].Verifier = func(t *testing.T, output string, err error) {
			s.Require().NoError(err)
			var configmap corev1.ConfigMap
			helm.UnmarshalK8SYaml(t, output, &configmap)
			s.Require().Contains(configmap.Data, "application.yaml")
			var configuration map[string]map[string]any
			s.Require().NoError(yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configuration))
			s.Require().Contains(configuration, "camunda")
			s.Require().Contains(configuration["camunda"], "license")
			s.Require().NotContains(configuration["camunda"], "document")
		}
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapLegacyTemplateTest) TestDifferentValuesInputs() {
	testCases := []testhelpers.TestCase{
		{
			// Regression: helm#7028.
			Name:   "TestContainerShouldContainExporterClassPerDefault",
			Values: map[string]string{},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication camunda.OrchestrationApplicationYAML
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				helm.UnmarshalK8SYaml(s.T(), configmap.Data["application.yaml"], &configmapApplication)

				s.Require().Equal("io.camunda.exporter.CamundaExporter", configmapApplication.Zeebe.Broker.Exporters.CamundaExporter.ClassName)

				s.Require().NotContains(configmap.Data["application.yaml"], "exporters: {}")
			},
		},
		{
			// Regression: helm#7028.
			Name: "TestExporterClassIsRenderedAlongsideLegacyArgsOverride",
			Values: map[string]string{
				"orchestration.env[0].name":  "ZEEBE_BROKER_EXPORTERS_CAMUNDAEXPORTER_ARGS_HISTORY_ELSROLLOVERDATEFORMAT",
				"orchestration.env[0].value": "yyyy-MM",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configmap corev1.ConfigMap
				var configmapApplication camunda.OrchestrationApplicationYAML
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				helm.UnmarshalK8SYaml(s.T(), configmap.Data["application.yaml"], &configmapApplication)

				s.Require().Equal("io.camunda.exporter.CamundaExporter", configmapApplication.Zeebe.Broker.Exporters.CamundaExporter.ClassName)
			},
		},
		{
			Name:   "TestCustomHistorySettingsUseLegacyExporterArgsWithElasticsearch",
			Values: customHistoryValues("elasticsearch"),
			Verifier: func(t *testing.T, output string, err error) {
				assertCustomHistorySettings(t, output)
			},
		},
		{
			Name:   "TestCustomHistorySettingsUseLegacyExporterArgsWithOpenSearch",
			Values: customHistoryValues("opensearch"),
			Verifier: func(t *testing.T, output string, err error) {
				assertCustomHistorySettings(t, output)
			},
		},
		{
			Name: "TestUnifiedHistoryCarriesOnlyRetentionPolicyName",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":    "elasticsearch",
				"orchestration.history.retention.enabled":     "true",
				"orchestration.history.retention.policyName":  "custom-policy",
				"orchestration.history.elsRolloverDateFormat": "yyyy-MM",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configmap corev1.ConfigMap
				var application camunda.OrchestrationApplicationYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)
				applicationYaml := configmap.Data["application.yaml"]
				require.NoError(t, yaml.Unmarshal([]byte(applicationYaml), &application))

				require.Equal(t, "custom-policy", application.Camunda.Data.SecondaryStorage.Elasticsearch.History.PolicyName)
				require.NotContains(t, applicationYaml, "els-rollover-date-format:")
				require.NotContains(t, applicationYaml, "rollover-batch-size:")
			},
		},
		{
			Name:   "TestCamundaExporterAutoconfigurationEnabledByDefault",
			Values: map[string]string{},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				assertCamundaExporterAutoconfiguration(t, output, true)
			},
		},
		{
			Name: "TestCamundaExporterAutoconfigurationCanBeDisabled",
			Values: map[string]string{
				"orchestration.exporters.camunda.enabled": "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				assertCamundaExporterAutoconfiguration(t, output, false)
			},
		},
		{
			Name: "TestCamundaExporterAwsModeFollowsElasticsearchSecondaryStorage",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                      "elasticsearch",
				"orchestration.data.secondaryStorage.elasticsearch.aws.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				assertCamundaExporterConnect(t, output, true)
			},
		},
		{
			Name: "TestCamundaExporterAwsModeFollowsOpenSearchSecondaryStorage",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "opensearch",
				"global.opensearch.aws.enabled":            "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				assertCamundaExporterConnect(t, output, true)
			},
		},
		{
			// Regression: SUPPORT-34757. connect.type is a legacy alias of
			// camunda.data.secondary-storage.type; rendering both makes
			// UnifiedConfigurationHelper log a deprecation WARN on every REST request.
			Name: "TestCamundaExporterOmitsLegacyConnectTypeButKeepsClassName",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configmap corev1.ConfigMap
				var application camunda.OrchestrationApplicationYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)
				applicationYaml := configmap.Data["application.yaml"]
				require.NoError(t, yaml.Unmarshal([]byte(applicationYaml), &application))

				exporter := application.Zeebe.Broker.Exporters.CamundaExporter
				require.Equal(t, "io.camunda.exporter.CamundaExporter", exporter.ClassName)
				require.Empty(t, exporter.Args.Connect.Type)
				// The sole remaining occurrence is the unified
				// camunda.data.secondary-storage.type. A second one means the legacy
				// exporter alias is back.
				require.Equal(t, 1, strings.Count(applicationYaml, "type: \"elasticsearch\""))
			},
		},
		{
			Name: "TestCamundaExporterIsConfiguredForElasticsearchWithRDBMSExporterEnabled",
			Values: map[string]string{
				"orchestration.exporters.rdbms.enabled":    "true",
				"orchestration.data.secondaryStorage.type": "elasticsearch",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				assertCamundaExporterConfigured(t, output)
			},
		},
		{
			Name: "TestCamundaExporterIsConfiguredForOpenSearchWithRDBMSExporterEnabled",
			Values: map[string]string{
				"orchestration.exporters.rdbms.enabled":    "true",
				"orchestration.data.secondaryStorage.type": "opensearch",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				assertCamundaExporterConfigured(t, output)
			},
		},
		{
			Name: "TestCamundaExporterIsNotRegisteredForRDBMSSecondaryStorage",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "rdbms",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				require.NotContains(t, configmap.Data["application.yaml"], "camundaexporter:")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func customHistoryValues(secondaryStorageType string) map[string]string {
	return map[string]string{
		"orchestration.data.secondaryStorage.type":        secondaryStorageType,
		"orchestration.history.elsRolloverDateFormat":     "yyyy-MM",
		"orchestration.history.rolloverInterval":          "2d",
		"orchestration.history.rolloverBatchSize":         "321",
		"orchestration.history.waitPeriodBeforeArchiving": "3h",
		"orchestration.history.delayBetweenRuns":          "4000",
		"orchestration.history.maxDelayBetweenRuns":       "12000",
	}
}

func assertCamundaExporterAutoconfiguration(t *testing.T, output string, expected bool) {
	var configmap corev1.ConfigMap
	var application camunda.OrchestrationApplicationYAML
	helm.UnmarshalK8SYaml(t, output, &configmap)
	applicationYaml := configmap.Data["application.yaml"]
	require.NoError(t, yaml.Unmarshal([]byte(applicationYaml), &application))

	require.Contains(t, applicationYaml, fmt.Sprintf("autoconfigure-camunda-exporter: %t", expected))
	require.Equal(t, expected, application.Camunda.Data.SecondaryStorage.AutoconfigureCamundaExporter)
}

func assertCamundaExporterConfigured(t *testing.T, output string) {
	assertCamundaExporterAutoconfiguration(t, output, true)

	var configmap corev1.ConfigMap
	var application camunda.OrchestrationApplicationYAML
	helm.UnmarshalK8SYaml(t, output, &configmap)
	require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &application))

	require.Equal(t, "io.camunda.exporter.CamundaExporter", application.Zeebe.Broker.Exporters.CamundaExporter.ClassName)
}

func assertCamundaExporterConnect(t *testing.T, output string, expectedAwsEnabled bool) {
	var configmap corev1.ConfigMap
	var application camunda.OrchestrationApplicationYAML
	helm.UnmarshalK8SYaml(t, output, &configmap)
	require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &application))

	connect := application.Zeebe.Broker.Exporters.CamundaExporter.Args.Connect
	require.Empty(t, connect.Type, "legacy connect.type must stay unrendered, see SUPPORT-34757")
	require.Equal(t, expectedAwsEnabled, connect.AwsEnabled)
}

func assertCustomHistorySettings(t *testing.T, output string) {
	var configmap corev1.ConfigMap
	var application camunda.OrchestrationApplicationYAML
	helm.UnmarshalK8SYaml(t, output, &configmap)
	require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &application))

	exporter := application.Zeebe.Broker.Exporters.CamundaExporter
	require.Equal(t, "io.camunda.exporter.CamundaExporter", exporter.ClassName)
	require.Empty(t, exporter.Args.Connect.Type, "legacy connect.type must stay unrendered, see SUPPORT-34757")

	history := exporter.Args.History
	require.Equal(t, "yyyy-MM", history.ElsRolloverDateFormat)
	require.Equal(t, "2d", history.RolloverInterval)
	require.Equal(t, 321, history.RolloverBatchSize)
	require.Equal(t, "3h", history.WaitPeriodBeforeArchiving)
	require.Equal(t, 4000, history.DelayBetweenRuns)
	require.Equal(t, 12000, history.MaximumDelayBetweenRuns)
}

func (s *ConfigmapLegacyTemplateTest) TestRequestBodySizeConfiguresUploadLimits() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestRequestBodySizeConfiguresUploadLimits",
			Values: map[string]string{
				"global.config.requestBodySize": "50MB",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				applicationYaml := configmap.Data["application.yaml"]

				require.Contains(t, applicationYaml, "max-http-form-post-size: \"50MB\"")
				require.Contains(t, applicationYaml, "max-file-size: \"50MB\"")
				require.Contains(t, applicationYaml, "max-request-size: \"50MB\"")
				require.NotContains(t, applicationYaml, "max-message-size: \"50MB\"")
				require.NotContains(t, applicationYaml, "maxMessageSize: \"50MB\"")
				require.Equal(t, 0, strings.Count(applicationYaml, "max-message-size:"))
				require.Equal(t, 0, strings.Count(applicationYaml, "maxMessageSize:"))
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapLegacyTemplateTest) TestZeebeMaxMessageSizeUsesEngineDefault() {
	testCases := []testhelpers.TestCase{
		{
			Name:   "TestZeebeMaxMessageSizeUsesEngineDefaultWithDefaultValues",
			Values: map[string]string{},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				applicationYaml := configmap.Data["application.yaml"]

				// the chart must never render a Zeebe message-size key, keeping the engine's 4MB default
				require.Equal(t, 0, strings.Count(applicationYaml, "max-message-size:"))
				require.Equal(t, 0, strings.Count(applicationYaml, "maxMessageSize:"))
			},
		},
		{
			Name: "TestZeebeMaxMessageSizeUsesEngineDefaultWithRequestBodySizeOverride",
			Values: map[string]string{
				"global.config.requestBodySize": "50MB",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				applicationYaml := configmap.Data["application.yaml"]

				// requestBodySize must not leak into a Zeebe message-size key
				require.Equal(t, 0, strings.Count(applicationYaml, "max-message-size:"))
				require.Equal(t, 0, strings.Count(applicationYaml, "maxMessageSize:"))
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapLegacyTemplateTest) TestExtraConfigurationSpringImport() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestExtraConfigWithSpringImportDefault",
			Values: map[string]string{
				"orchestration.extraConfiguration[0].file":    "custom-spring.yaml",
				"orchestration.extraConfiguration[0].content": "some: config",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]
				// spring.config.import should include the file
				s.Require().Contains(applicationYaml, "optional:file:/usr/local/camunda/config/custom-spring.yaml",
					"File without springImport should be included in spring.config.import")
				// File content should be in ConfigMap
				s.Require().Contains(configmap.Data["custom-spring.yaml"], "some: config",
					"File content should be present in ConfigMap")
			},
		},
		{
			Name: "TestExtraConfigWithSpringImportFalse",
			Values: map[string]string{
				"orchestration.extraConfiguration[0].file":         "log4j2-spring.xml",
				"orchestration.extraConfiguration[0].springImport": "false",
				"orchestration.extraConfiguration[0].content":      "<Configuration/>",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]
				// spring.config.import should NOT include the file
				s.Require().NotContains(applicationYaml, "log4j2-spring.xml",
					"File with springImport: false should not be in spring.config.import")
				// spring.config.import block should not be rendered
				s.Require().NotContains(applicationYaml, "optional:file:",
					"spring.config.import block should not be rendered when all entries have springImport: false")
				// File content should still be in ConfigMap
				s.Require().Contains(configmap.Data["log4j2-spring.xml"], "<Configuration/>",
					"File content should be present in ConfigMap even with springImport: false")
			},
		},
		{
			Name: "TestExtraConfigMixedSpringImport",
			Values: map[string]string{
				"orchestration.extraConfiguration[0].file":         "custom-spring.yaml",
				"orchestration.extraConfiguration[0].content":      "some: config",
				"orchestration.extraConfiguration[1].file":         "log4j2-spring.xml",
				"orchestration.extraConfiguration[1].springImport": "false",
				"orchestration.extraConfiguration[1].content":      "<Configuration/>",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]
				// Only custom-spring.yaml should be in spring.config.import
				s.Require().Contains(applicationYaml, "optional:file:/usr/local/camunda/config/custom-spring.yaml",
					"File without springImport should be included in spring.config.import")
				s.Require().NotContains(applicationYaml, "log4j2-spring.xml",
					"File with springImport: false should not be in spring.config.import")
				// Both files should be in ConfigMap
				s.Require().Contains(configmap.Data["custom-spring.yaml"], "some: config",
					"First file content should be present in ConfigMap")
				s.Require().Contains(configmap.Data["log4j2-spring.xml"], "<Configuration/>",
					"Second file content should be present in ConfigMap even with springImport: false")
			},
		},
		{
			Name:   "TestLog4j2KeyEmittedOnceWhenUnset",
			Values: map[string]string{},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().Equal(1, strings.Count(output, "log4j2.xml: |"),
					"log4j2.xml should be emitted once when orchestration.log4j2 is unset")
			},
		},
		{
			Name: "TestLog4j2KeyEmittedOnceFromLog4j2Value",
			Values: map[string]string{
				"orchestration.log4j2": "<Configuration>log4j2-value</Configuration>",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().Equal(1, strings.Count(output, "log4j2.xml: |"),
					"log4j2.xml should be emitted exactly once")

				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["log4j2.xml"], "<Configuration>log4j2-value</Configuration>",
					"orchestration.log4j2 content should be used when extraConfiguration does not supply the file")
			},
		},
		{
			Name: "TestLog4j2KeyEmittedOnceFromExtraConfiguration",
			Values: map[string]string{
				"orchestration.extraConfiguration[0].file":         "log4j2.xml",
				"orchestration.extraConfiguration[0].springImport": "false",
				"orchestration.extraConfiguration[0].content":      "<Configuration>operator</Configuration>",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().Equal(1, strings.Count(output, "log4j2.xml: |"),
					"log4j2.xml must not be defined twice in ConfigMap data")

				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["log4j2.xml"], "<Configuration>operator</Configuration>",
					"extraConfiguration content should be used")
			},
		},
		{
			Name: "TestLog4j2ExtraConfigurationWinsOverLog4j2Value",
			Values: map[string]string{
				"orchestration.log4j2":                             "<Configuration>log4j2-value</Configuration>",
				"orchestration.extraConfiguration[0].file":         "log4j2.xml",
				"orchestration.extraConfiguration[0].springImport": "false",
				"orchestration.extraConfiguration[0].content":      "<Configuration>operator</Configuration>",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().Equal(1, strings.Count(output, "log4j2.xml: |"),
					"log4j2.xml must not be defined twice when both sources set it")

				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["log4j2.xml"], "<Configuration>operator</Configuration>",
					"extraConfiguration should win over the orchestration.log4j2 value")
				s.Require().NotContains(configmap.Data["log4j2.xml"], "log4j2-value",
					"orchestration.log4j2 content should be suppressed")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapLegacyTemplateTest) TestQuickInstallValuesFile() {
	testCases := []testhelpers.TestCase{
		{
			Name:        "TestQuickInstallValuesFileUsesSingleBrokerEmbeddedH2",
			ValuesFiles: []string{filepath.Join(s.chartPath, "values-quick-install.yaml")},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				applicationYaml := configmap.Data["application.yaml"]
				require.Contains(t, applicationYaml, `type: "rdbms"`)
				require.Contains(t, applicationYaml, `url: "jdbc:h2:file:/usr/local/camunda/data/h2db"`)
				require.Contains(t, applicationYaml, `size: "1"`)
				require.Contains(t, applicationYaml, `replication-factor: "1"`)
				require.Contains(t, applicationYaml, `partition-count: "1"`)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}
