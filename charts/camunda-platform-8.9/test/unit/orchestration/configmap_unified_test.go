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
	"camunda-platform/test/unit/testhelpers"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gopkg.in/yaml.v3"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

type orchestrationApplication struct {
	Camunda struct {
		Security struct {
			Authentication struct {
				OIDC struct {
					GroupsClaim string   `yaml:"groups-claim"`
					Audiences   []string `yaml:"audiences"`
				} `yaml:"oidc"`
				Basic struct {
					AllowUnauthenticatedAPIAccess bool `yaml:"allow-unauthenticated-api-access"`
				} `yaml:"basic"`
			} `yaml:"authentication"`
		} `yaml:"security"`
	} `yaml:"camunda"`
}

type ConfigmapTemplateTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestConfigmapUnifiedTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &ConfigmapTemplateTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/orchestration/configmap.yaml"},
	})
}

func (s *ConfigmapTemplateTest) TestDifferentValuesInputsUnified() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainEnabledProfilesBroker",
			Values: map[string]string{
				"orchestration.profiles.broker": "false",
			},
			Expected: map[string]string{
				"configmapApplication.spring.profiles.active": "admin,operate,tasklist,consolidated-auth",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainEnabledProfilesOperate",
			Values: map[string]string{
				"orchestration.profiles.operate": "false",
			},
			Expected: map[string]string{
				"configmapApplication.spring.profiles.active": "admin,broker,tasklist,consolidated-auth",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainEnabledProfilesTasklist",
			Values: map[string]string{
				"orchestration.profiles.tasklist": "false",
			},
			Expected: map[string]string{
				"configmapApplication.spring.profiles.active": "admin,broker,operate,consolidated-auth",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainContextPath",
			Values: map[string]string{
				"orchestration.contextPath": "/custom",
			},
			Expected: map[string]string{
				"configmapApplication.server.servlet.context-path": "/custom",
				"configmapApplication.management.server.base-path": "/custom",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainSecondaryStorageOpenSearchEnabled",
			Values: map[string]string{
				"global.opensearch.enabled":  "true",
				"global.opensearch.url.host": "opensearch.example.com",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.opensearch.url": "https://opensearch.example.com:443",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainAuthOIDCClientId",
			Values: map[string]string{
				"orchestration.security.authentication.method": "oidc",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.oidc.client-id": "orchestration",
			},
		},
		{
			Name: "TestApplicationYamlShouldInheritAuthMethodFromGlobal",
			Values: map[string]string{
				"global.security.authentication.method": "oidc",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.method":         "oidc",
				"configmapApplication.camunda.security.authentication.oidc.client-id": "orchestration",
			},
		},
		{
			Name: "TestApplicationYamlComponentMethodShouldOverrideGlobal",
			Values: map[string]string{
				"global.security.authentication.method":        "basic",
				"orchestration.security.authentication.method": "oidc",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.method": "oidc",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainEnabledProfilesWithDeprecatedIdentityProfile",
			Values: map[string]string{
				"orchestration.profiles.identity": "true",
				"orchestration.profiles.admin":    "false",
			},
			Expected: map[string]string{
				"configmapApplication.spring.profiles.active": "broker,operate,tasklist,consolidated-auth",
			},
		},
		{
			Name: "TestApplicationYamlShouldMigrateDeprecatedIdentityProfileWhenAdminNotSet",
			Values: map[string]string{
				"orchestration.profiles.identity": "true",
			},
			Expected: map[string]string{
				"configmapApplication.spring.profiles.active": "admin,broker,operate,tasklist,consolidated-auth",
			},
		},
		{
			Name: "TestApplicationYamlNoWebAppProfilesWhenNoSecondaryStorageEnabled",
			Values: map[string]string{
				"global.noSecondaryStorage":                    "true",
				"global.elasticsearch.enabled":                 "false",
				"elasticsearch.enabled":                        "false",
				"orchestration.security.authentication.method": "oidc",
			},
			Expected: map[string]string{
				"configmapApplication.spring.profiles.active": "admin,broker,consolidated-auth",
			},
		},
	}

	testhelpers.RunTestCases(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestDifferentValuesInputsUnifiedOpenSearchAWS() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainOpenSearchAwsEnabledFalseByDefault",
			Values: map[string]string{
				"global.opensearch.enabled":  "true",
				"global.opensearch.url.host": "opensearch.example.com",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.opensearch.aws-enabled": "false",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainOpenSearchAwsEnabledViaSecondaryStorage",
			Values: map[string]string{
				"global.opensearch.enabled":                                  "true",
				"global.opensearch.url.host":                                 "opensearch.example.com",
				"orchestration.data.secondaryStorage.opensearch.aws.enabled": "true",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.opensearch.aws-enabled": "true",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainOpenSearchAwsEnabledViaDeprecatedGlobal",
			Values: map[string]string{
				"global.opensearch.enabled":     "true",
				"global.opensearch.url.host":    "opensearch.example.com",
				"global.opensearch.aws.enabled": "true",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.opensearch.aws-enabled": "true",
			},
		},
	}

	testhelpers.RunTestCases(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestLegacyExporterDatastoreSourceAlignment() {
	distinctOpenSearchSources := map[string]string{
		"optimize.enabled":                                                        "true",
		"optimize.database.elasticsearch.enabled":                                 "false",
		"optimize.database.opensearch.enabled":                                    "true",
		"optimize.database.opensearch.url.protocol":                               "https",
		"optimize.database.opensearch.url.host":                                   "optimize-host",
		"optimize.database.opensearch.url.port":                                   "9555",
		"optimize.database.opensearch.auth.username":                              "optimize-user",
		"optimize.database.opensearch.auth.secret.inlineSecret":                   "optimize-password",
		"orchestration.data.secondaryStorage.type":                                "opensearch",
		"orchestration.data.secondaryStorage.opensearch.url":                      "https://secondary-host:9443",
		"orchestration.data.secondaryStorage.opensearch.auth.username":            "secondary-user",
		"orchestration.data.secondaryStorage.opensearch.auth.secret.inlineSecret": "secondary-password",
	}

	testCases := []testhelpers.TestCase{
		{
			Name:   "TestLegacyOpenSearchExporterUsesOptimizeSource",
			Values: distinctOpenSearchSources,
			Expected: map[string]string{
				"configmapApplication.zeebe.broker.exporters.opensearch.args.url":                     "https://optimize-host:9555",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.username": "optimize-user",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.password": "${VALUES_OPTIMIZE_DATABASE_OPENSEARCH_PASSWORD:}",
				"configmapApplication.camunda.data.secondary-storage.opensearch.url":                  "https://secondary-host:9443",
				"configmapApplication.camunda.data.secondary-storage.opensearch.username":             "secondary-user",
				"configmapApplication.camunda.data.secondary-storage.opensearch.password":             "${VALUES_OPENSEARCH_PASSWORD:}",
			},
		},
		{
			Name: "TestLegacyOpenSearchExporterUsesOptimizePasswordOnSharedEndpoint",
			Values: map[string]string{
				"optimize.enabled":                                      "true",
				"optimize.database.elasticsearch.enabled":               "false",
				"optimize.database.opensearch.enabled":                  "true",
				"optimize.database.opensearch.url.protocol":             "https",
				"optimize.database.opensearch.url.host":                 "opensearch.example.com",
				"optimize.database.opensearch.url.port":                 "443",
				"optimize.database.opensearch.auth.username":            "optimize-user",
				"optimize.database.opensearch.auth.secret.inlineSecret": "optimize-password",
				"orchestration.data.secondaryStorage.type":              "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url":    "https://opensearch.example.com:443",
			},
			Expected: map[string]string{
				"configmapApplication.zeebe.broker.exporters.opensearch.args.url":                     "https://opensearch.example.com:443",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.password": "${VALUES_OPTIMIZE_DATABASE_OPENSEARCH_PASSWORD:}",
			},
		},
		{
			Name: "TestLegacyOpenSearchExporterFallsBackToSecondaryStorageSource",
			Values: map[string]string{
				"optimize.enabled":                                                        "true",
				"optimize.database.elasticsearch.enabled":                                 "false",
				"optimize.database.opensearch.enabled":                                    "true",
				"orchestration.data.secondaryStorage.type":                                "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url":                      "https://secondary-host:9443",
				"orchestration.data.secondaryStorage.opensearch.auth.username":            "secondary-user",
				"orchestration.data.secondaryStorage.opensearch.auth.secret.inlineSecret": "secondary-password",
			},
			Expected: map[string]string{
				"configmapApplication.zeebe.broker.exporters.opensearch.args.url":                     "https://secondary-host:9443",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.username": "secondary-user",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.password": "${VALUES_OPENSEARCH_PASSWORD:}",
			},
		},
		{
			Name: "TestLegacyOpenSearchExporterUsesInheritedGlobalOptimizeSource",
			Values: map[string]string{
				"optimize.enabled":                                   "true",
				"global.opensearch.enabled":                          "true",
				"global.opensearch.url.host":                         "global-opensearch-host",
				"orchestration.data.secondaryStorage.type":           "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url": "https://secondary-host:9443",
			},
			Expected: map[string]string{
				"configmapApplication.zeebe.broker.exporters.opensearch.args.url":    "https://global-opensearch-host:443",
				"configmapApplication.camunda.data.secondary-storage.opensearch.url": "https://secondary-host:9443",
			},
		},
		{
			Name: "TestLegacyElasticsearchExporterUsesInheritedGlobalOptimizeSource",
			Values: map[string]string{
				"optimize.enabled":                                      "true",
				"global.elasticsearch.enabled":                          "true",
				"global.elasticsearch.url.host":                         "global-elasticsearch-host",
				"orchestration.data.secondaryStorage.type":              "elasticsearch",
				"orchestration.data.secondaryStorage.elasticsearch.url": "https://secondary-host:9443",
			},
			Expected: map[string]string{
				"configmapApplication.zeebe.broker.exporters.elasticsearch.args.url":    "http://global-elasticsearch-host:9200",
				"configmapApplication.camunda.data.secondary-storage.elasticsearch.url": "https://secondary-host:9443",
			},
		},
		{
			Name: "TestLegacyOpenSearchExporterGlobalFallbackRemainsIsolatedFromSecondaryPassword",
			Values: map[string]string{
				"optimize.enabled":                                                        "true",
				"global.opensearch.enabled":                                               "true",
				"global.opensearch.url.host":                                              "global-opensearch-host",
				"global.opensearch.auth.username":                                         "global-user",
				"global.opensearch.auth.secret.inlineSecret":                              "global-password",
				"orchestration.data.secondaryStorage.type":                                "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url":                      "https://secondary-host:9443",
				"orchestration.data.secondaryStorage.opensearch.auth.username":            "secondary-user",
				"orchestration.data.secondaryStorage.opensearch.auth.secret.inlineSecret": "secondary-password",
			},
			Expected: map[string]string{
				"configmapApplication.zeebe.broker.exporters.opensearch.args.url":                     "https://global-opensearch-host:443",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.username": "global-user",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.password": "${VALUES_OPTIMIZE_DATABASE_OPENSEARCH_PASSWORD:}",
				"configmapApplication.camunda.data.secondary-storage.opensearch.username":             "secondary-user",
				"configmapApplication.camunda.data.secondary-storage.opensearch.password":             "${VALUES_OPENSEARCH_PASSWORD:}",
			},
		},
		{
			Name: "TestLegacyOpenSearchExporterRetainsSecondaryStorageCompatibilitySource",
			Values: map[string]string{
				"optimize.enabled":                                                        "false",
				"global.opensearch.enabled":                                               "true",
				"global.opensearch.url.host":                                              "global-opensearch-host",
				"orchestration.exporters.zeebe.enabled":                                   "true",
				"orchestration.data.secondaryStorage.type":                                "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url":                      "https://secondary-host:9443",
				"orchestration.data.secondaryStorage.opensearch.auth.username":            "secondary-user",
				"orchestration.data.secondaryStorage.opensearch.auth.secret.inlineSecret": "secondary-password",
			},
			Expected: map[string]string{
				"configmapApplication.zeebe.broker.exporters.opensearch.args.url":                     "https://secondary-host:9443",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.username": "secondary-user",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.password": "${VALUES_OPENSEARCH_PASSWORD:}",
			},
		},
		{
			Name: "TestLegacyElasticsearchExporterUsesOptimizeSource",
			Values: map[string]string{
				"optimize.enabled":                                         "true",
				"optimize.database.opensearch.enabled":                     "false",
				"optimize.database.elasticsearch.enabled":                  "true",
				"optimize.database.elasticsearch.external":                 "true",
				"optimize.database.elasticsearch.url.protocol":             "https",
				"optimize.database.elasticsearch.url.host":                 "optimize-host",
				"optimize.database.elasticsearch.url.port":                 "9555",
				"optimize.database.elasticsearch.auth.username":            "optimize-user",
				"optimize.database.elasticsearch.auth.secret.inlineSecret": "optimize-password",
				"orchestration.data.secondaryStorage.type":                 "elasticsearch",
				"orchestration.data.secondaryStorage.elasticsearch.url":    "https://secondary-host:9443",
			},
			Expected: map[string]string{
				"configmapApplication.zeebe.broker.exporters.elasticsearch.args.url":                     "https://optimize-host:9555",
				"configmapApplication.zeebe.broker.exporters.elasticsearch.args.authentication.username": "optimize-user",
				"configmapApplication.zeebe.broker.exporters.elasticsearch.args.authentication.password": "${VALUES_OPTIMIZE_DATABASE_ELASTICSEARCH_PASSWORD:}",
				"configmapApplication.camunda.data.secondary-storage.elasticsearch.url":                  "https://secondary-host:9443",
			},
		},
	}

	testhelpers.RunTestCases(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

type legacyOpenSearchExporterArgs struct {
	Authentication *struct {
		Username string `yaml:"username"`
		Password string `yaml:"password"`
	} `yaml:"authentication"`
	URL string `yaml:"url"`
	AWS *struct {
		Enabled bool `yaml:"enabled"`
	} `yaml:"aws"`
}

type legacyExporterApplicationConfig struct {
	Zeebe struct {
		Broker struct {
			Exporters struct {
				OpenSearch struct {
					Args legacyOpenSearchExporterArgs `yaml:"args"`
				} `yaml:"opensearch"`
			} `yaml:"exporters"`
		} `yaml:"broker"`
	} `yaml:"zeebe"`
	Camunda struct {
		Data struct {
			SecondaryStorage struct {
				OpenSearch struct {
					AwsEnabled bool `yaml:"aws-enabled"`
				} `yaml:"opensearch"`
			} `yaml:"secondary-storage"`
		} `yaml:"data"`
	} `yaml:"camunda"`
}

func verifyLegacyExporterApplication(verify func(t *testing.T, application legacyExporterApplicationConfig)) func(t *testing.T, output string, err error) {
	return func(t *testing.T, output string, err error) {
		require.NoError(t, err)

		var configMap corev1.ConfigMap
		helm.UnmarshalK8SYaml(t, output, &configMap)

		var application legacyExporterApplicationConfig
		require.NoError(t, yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))
		verify(t, application)
	}
}

func (s *ConfigmapTemplateTest) TestLegacyOpenSearchExporterAwsSourceAlignment() {
	distinctOpenSearchSources := map[string]string{
		"optimize.enabled":                                                        "true",
		"optimize.database.elasticsearch.enabled":                                 "false",
		"optimize.database.opensearch.enabled":                                    "true",
		"optimize.database.opensearch.url.protocol":                               "https",
		"optimize.database.opensearch.url.host":                                   "optimize-host",
		"optimize.database.opensearch.url.port":                                   "9555",
		"optimize.database.opensearch.auth.username":                              "optimize-user",
		"optimize.database.opensearch.auth.secret.inlineSecret":                   "optimize-password",
		"orchestration.data.secondaryStorage.type":                                "opensearch",
		"orchestration.data.secondaryStorage.opensearch.url":                      "https://secondary-host:9443",
		"orchestration.data.secondaryStorage.opensearch.auth.username":            "secondary-user",
		"orchestration.data.secondaryStorage.opensearch.auth.secret.inlineSecret": "secondary-password",
	}

	testCases := []testhelpers.TestCase{
		{
			Name: "Optimize AWS mode drops exporter authentication",
			Values: mergeValues(distinctOpenSearchSources, map[string]string{
				"optimize.database.opensearch.aws.enabled":                   "true",
				"orchestration.data.secondaryStorage.opensearch.aws.enabled": "false",
			}),
			Verifier: verifyLegacyExporterApplication(func(t *testing.T, application legacyExporterApplicationConfig) {
				args := application.Zeebe.Broker.Exporters.OpenSearch.Args
				require.Equal(t, "https://optimize-host:9555", args.URL)
				require.Nil(t, args.Authentication)
				require.NotNil(t, args.AWS)
				require.True(t, args.AWS.Enabled)
				require.False(t, application.Camunda.Data.SecondaryStorage.OpenSearch.AwsEnabled)
			}),
		},
		{
			Name: "Secondary AWS mode does not cross to the Optimize source",
			Values: mergeValues(distinctOpenSearchSources, map[string]string{
				"optimize.database.opensearch.aws.enabled":                   "false",
				"orchestration.data.secondaryStorage.opensearch.aws.enabled": "true",
			}),
			Verifier: verifyLegacyExporterApplication(func(t *testing.T, application legacyExporterApplicationConfig) {
				args := application.Zeebe.Broker.Exporters.OpenSearch.Args
				require.Equal(t, "https://optimize-host:9555", args.URL)
				require.Nil(t, args.AWS)
				require.NotNil(t, args.Authentication)
				require.Equal(t, "optimize-user", args.Authentication.Username)
				require.Equal(t, "${VALUES_OPTIMIZE_DATABASE_OPENSEARCH_PASSWORD:}", args.Authentication.Password)
				require.True(t, application.Camunda.Data.SecondaryStorage.OpenSearch.AwsEnabled)
			}),
		},
		{
			Name: "Global AWS fallback applies to the Optimize source",
			Values: mergeValues(distinctOpenSearchSources, map[string]string{
				"global.opensearch.aws.enabled":                              "true",
				"orchestration.data.secondaryStorage.opensearch.aws.enabled": "false",
			}),
			Verifier: verifyLegacyExporterApplication(func(t *testing.T, application legacyExporterApplicationConfig) {
				args := application.Zeebe.Broker.Exporters.OpenSearch.Args
				require.Equal(t, "https://optimize-host:9555", args.URL)
				require.Nil(t, args.Authentication)
				require.NotNil(t, args.AWS)
				require.True(t, args.AWS.Enabled)
			}),
		},
		{
			Name: "Optimize AWS does not cross explicit secondary source",
			Values: map[string]string{
				"optimize.enabled":                                                        "true",
				"optimize.database.elasticsearch.enabled":                                 "false",
				"optimize.database.opensearch.enabled":                                    "true",
				"optimize.database.opensearch.aws.enabled":                                "true",
				"orchestration.data.secondaryStorage.type":                                "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url":                      "https://secondary-host:9443",
				"orchestration.data.secondaryStorage.opensearch.aws.enabled":              "false",
				"orchestration.data.secondaryStorage.opensearch.auth.username":            "secondary-user",
				"orchestration.data.secondaryStorage.opensearch.auth.secret.inlineSecret": "secondary-password",
			},
			Verifier: verifyLegacyExporterApplication(func(t *testing.T, application legacyExporterApplicationConfig) {
				args := application.Zeebe.Broker.Exporters.OpenSearch.Args
				require.Equal(t, "https://secondary-host:9443", args.URL)
				require.NotNil(t, args.Authentication)
				require.Equal(t, "secondary-user", args.Authentication.Username)
				require.Equal(t, "${VALUES_OPENSEARCH_PASSWORD:}", args.Authentication.Password)
				require.Nil(t, args.AWS)
			}),
		},
		{
			Name: "Optimize AWS does not apply to the compatibility source when Optimize is disabled",
			Values: map[string]string{
				"optimize.enabled":                                                        "false",
				"global.opensearch.enabled":                                               "true",
				"global.opensearch.url.host":                                              "global-opensearch-host",
				"orchestration.exporters.zeebe.enabled":                                   "true",
				"optimize.database.opensearch.aws.enabled":                                "true",
				"orchestration.data.secondaryStorage.type":                                "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url":                      "https://secondary-host:9443",
				"orchestration.data.secondaryStorage.opensearch.auth.username":            "secondary-user",
				"orchestration.data.secondaryStorage.opensearch.auth.secret.inlineSecret": "secondary-password",
			},
			Verifier: verifyLegacyExporterApplication(func(t *testing.T, application legacyExporterApplicationConfig) {
				args := application.Zeebe.Broker.Exporters.OpenSearch.Args
				require.Equal(t, "https://secondary-host:9443", args.URL)
				require.Nil(t, args.AWS)
				require.NotNil(t, args.Authentication)
				require.Equal(t, "secondary-user", args.Authentication.Username)
				require.Equal(t, "${VALUES_OPENSEARCH_PASSWORD:}", args.Authentication.Password)
			}),
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func mergeValues(base map[string]string, overrides map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(overrides))
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range overrides {
		merged[key] = value
	}
	return merged
}

func (s *ConfigmapTemplateTest) TestDifferentValuesInputsUnifiedElasticsearchAWS() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainElasticsearchAwsEnabledFalseByDefault",
			Values: map[string]string{
				"global.elasticsearch.enabled": "true",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.elasticsearch.aws-enabled": "false",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainElasticsearchAwsEnabledViaSecondaryStorage",
			Values: map[string]string{
				"global.elasticsearch.enabled":                                  "true",
				"orchestration.data.secondaryStorage.elasticsearch.aws.enabled": "true",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.elasticsearch.aws-enabled": "true",
			},
		},
	}

	testhelpers.RunTestCases(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestDifferentValuesInputsUnifiedRDBMSAWS() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainRDBMSAwsEnabledFalseByDefault",
			Values: map[string]string{
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.rdbms.aws-enabled": "false",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainRDBMSAwsEnabledViaSecondaryStorage",
			Values: map[string]string{
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.aws.enabled":         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.rdbms.aws-enabled": "true",
			},
		},
	}

	testhelpers.RunTestCases(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestDifferentValuesInputsUnifiedAuthOIDC() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainAuthOIDCClientId",
			Values: map[string]string{
				"orchestration.security.authentication.method": "oidc",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.oidc.client-id":     "orchestration",
				"configmapApplication.camunda.security.authentication.oidc.client-secret": "${VALUES_ORCHESTRATION_CLIENT_SECRET:}",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainAuthOIDCWithIssuerAndKeycloakEnabled",
			Values: map[string]string{
				"identity.enabled":                                       "true",
				"identityKeycloak.enabled":                               "true",
				"global.identity.auth.enabled":                           "true",
				"global.identity.auth.publicIssuerUrl":                   "https://public-issuer-url.com/realms/camunda",
				"orchestration.security.authentication.method":           "oidc",
				"orchestration.security.authentication.oidc.redirectUrl": "https://redirect.com/orchestration",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.oidc.authorization-uri": "https://public-issuer-url.com/realms/camunda/protocol/openid-connect/auth",
				"configmapApplication.camunda.security.authentication.oidc.jwk-set-uri":       "http://camunda-platform-test-keycloak/auth/realms/camunda-platform/protocol/openid-connect/certs",
				"configmapApplication.camunda.security.authentication.oidc.token-uri":         "http://camunda-platform-test-keycloak/auth/realms/camunda-platform/protocol/openid-connect/token",
				"configmapApplication.camunda.security.authentication.oidc.redirect-uri":      "https://redirect.com/orchestration/sso-callback",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainAuthOIDCWithIssuerUrlAndKeycloakDisabled",
			Values: map[string]string{
				"identity.enabled":                                       "false",
				"identityKeycloak.enabled":                               "false",
				"global.identity.auth.enabled":                           "false",
				"global.identity.auth.issuer":                            "https://public-issuer-url.com/realms/camunda",
				"orchestration.security.authentication.method":           "oidc",
				"orchestration.security.authentication.oidc.redirectUrl": "https://redirect-url.com/orchestration",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.oidc.issuer-uri": "https://public-issuer-url.com/realms/camunda",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainAuthOIDCWithIssuerUrlUnUsedAndKeycloakDisabled",
			Values: map[string]string{
				"identity.enabled":                                       "false",
				"identityKeycloak.enabled":                               "false",
				"global.identity.auth.enabled":                           "false",
				"global.identity.auth.issuer":                            "",
				"global.identity.auth.authUrl":                           "https://public-issuer-url.com/auth",
				"global.identity.auth.tokenUrl":                          "https://public-issuer-url.com/token",
				"global.identity.auth.jwksUrl":                           "https://public-issuer-url.com/certs",
				"orchestration.security.authentication.method":           "oidc",
				"orchestration.security.authentication.oidc.redirectUrl": "https://redirect-url.com/orchestration",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.oidc.authorization-uri": "https://public-issuer-url.com/auth",
				"configmapApplication.camunda.security.authentication.oidc.jwk-set-uri":       "https://public-issuer-url.com/certs",
				"configmapApplication.camunda.security.authentication.oidc.token-uri":         "https://public-issuer-url.com/token",
				"configmapApplication.camunda.security.authentication.oidc.redirect-uri":      "https://redirect-url.com/orchestration/sso-callback",
			},
		},
		{
			Name: "TestApplicationYamlShouldRenderTemplatedAuthUrls",
			Values: map[string]string{
				"identity.enabled":                                       "false",
				"identityKeycloak.enabled":                               "false",
				"global.identity.auth.enabled":                           "false",
				"global.identity.auth.issuer":                            "",
				"global.identity.auth.authUrl":                           "https://{{ .Release.Name }}.example.com/auth",
				"global.identity.auth.tokenUrl":                          "https://{{ .Release.Name }}.example.com/token",
				"global.identity.auth.jwksUrl":                           "https://{{ .Release.Name }}.example.com/certs",
				"orchestration.security.authentication.method":           "oidc",
				"orchestration.security.authentication.oidc.redirectUrl": "https://redirect-url.com/orchestration",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.oidc.authorization-uri": "https://camunda-platform-test.example.com/auth",
				"configmapApplication.camunda.security.authentication.oidc.jwk-set-uri":       "https://camunda-platform-test.example.com/certs",
				"configmapApplication.camunda.security.authentication.oidc.token-uri":         "https://camunda-platform-test.example.com/token",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainAuthOIDCWithIssuerUrlUnUsedAndKeycloakExternal",
			Values: map[string]string{
				"identity.enabled":                                       "false",
				"identityKeycloak.enabled":                               "false",
				"global.identity.auth.enabled":                           "false",
				"global.identity.auth.publicIssuerUrl":                   "https://my-keycloak.com:8080/authz/realms/camunda-platform",
				"global.identity.keycloak.contextPath":                   "/authz",
				"global.identity.keycloak.url.protocol":                  "https",
				"global.identity.keycloak.url.host":                      "my-keycloak.com",
				"global.identity.keycloak.url.port":                      "8080",
				"orchestration.security.authentication.method":           "oidc",
				"orchestration.security.authentication.oidc.redirectUrl": "https://redirect-url.com/orchestration",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.oidc.authorization-uri": "https://my-keycloak.com:8080/authz/realms/camunda-platform/protocol/openid-connect/auth",
				"configmapApplication.camunda.security.authentication.oidc.jwk-set-uri":       "https://my-keycloak.com:8080/authz/realms/camunda-platform/protocol/openid-connect/certs",
				"configmapApplication.camunda.security.authentication.oidc.token-uri":         "https://my-keycloak.com:8080/authz/realms/camunda-platform/protocol/openid-connect/token",
				"configmapApplication.camunda.security.authentication.oidc.redirect-uri":      "https://redirect-url.com/orchestration/sso-callback",
			},
		},
	}

	testhelpers.RunTestCases(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestOIDCAudiencesIncludeWebModelerOnlyWhenEffectivelyEnabled() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldNotContainWebModelerAudienceWhenTopologySuppressesIt",
			Values: map[string]string{
				"global.identity.auth.enabled":                 "true",
				"global.identity.service.url":                  "http://identity.example.com",
				"global.topology.mode":                         "orchestration",
				"orchestration.security.authentication.method": "oidc",
				"webModeler.enabled":                           "true",
				"webModeler.restapi.mail.fromAddress":          "noreply@example.com",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				authConfig := configmap.Data["application.yaml"]
				require.Contains(t, authConfig, `- "orchestration-api"`)
				require.NotContains(t, authConfig, `- "web-modeler-api"`)
			},
		},
		{
			Name: "TestApplicationYamlShouldContainWebModelerAudienceWhenEffectivelyEnabled",
			Values: map[string]string{
				"global.identity.auth.enabled":                 "true",
				"identity.enabled":                             "true",
				"orchestration.security.authentication.method": "oidc",
				"webModeler.enabled":                           "true",
				"webModeler.restapi.mail.fromAddress":          "noreply@example.com",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				authConfig := configmap.Data["application.yaml"]
				require.Contains(t, authConfig, `- "orchestration-api"`)
				require.Contains(t, authConfig, `- "web-modeler-api"`)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) verifyOIDCAudiences(expected ...string) func(t *testing.T, output string, err error) {
	return func(t *testing.T, output string, err error) {
		s.Require().NoError(err)
		var configMap corev1.ConfigMap
		helm.UnmarshalK8SYaml(t, output, &configMap)
		var application orchestrationApplication
		s.Require().NoError(yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))
		s.Require().Equal(expected, application.Camunda.Security.Authentication.OIDC.Audiences)
	}
}

func (s *ConfigmapTemplateTest) TestOIDCAudiencesIncludeConsoleOnlyWhenEffectivelyEnabled() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainConsoleAudienceWhenConsoleEnabled",
			Values: map[string]string{
				"global.identity.auth.enabled":                 "true",
				"identity.enabled":                             "true",
				"orchestration.security.authentication.method": "oidc",
				"console.enabled":                              "true",
			},
			Verifier: s.verifyOIDCAudiences("orchestration", "orchestration-api", "console-api"),
		},
		{
			Name: "TestApplicationYamlShouldContainConfiguredConsoleAudience",
			Values: map[string]string{
				"global.identity.auth.enabled":                 "true",
				"identity.enabled":                             "true",
				"orchestration.security.authentication.method": "oidc",
				"console.enabled":                              "true",
				"global.identity.auth.console.audience":        "custom-console-api",
			},
			Verifier: s.verifyOIDCAudiences("orchestration", "orchestration-api", "custom-console-api"),
		},
		{
			Name: "TestApplicationYamlShouldNotContainConsoleAudienceWhenConsoleDisabled",
			Values: map[string]string{
				"global.identity.auth.enabled":                 "true",
				"identity.enabled":                             "true",
				"orchestration.security.authentication.method": "oidc",
				"console.enabled":                              "false",
			},
			Verifier: s.verifyOIDCAudiences("orchestration", "orchestration-api"),
		},
		{
			Name: "TestApplicationYamlShouldNotContainConsoleAudienceWhenTopologySuppressesIt",
			Values: map[string]string{
				"global.identity.auth.enabled":                 "true",
				"global.identity.service.url":                  "http://identity.example.com",
				"global.topology.mode":                         "orchestration",
				"orchestration.security.authentication.method": "oidc",
				"console.enabled":                              "true",
			},
			Verifier: s.verifyOIDCAudiences("orchestration", "orchestration-api"),
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func renderedOIDCSettings(t *testing.T, output string) map[string]any {
	t.Helper()
	var configMap corev1.ConfigMap
	helm.UnmarshalK8SYaml(t, output, &configMap)
	var application struct {
		Camunda struct {
			Security struct {
				Authentication struct {
					OIDC map[string]any `yaml:"oidc"`
				} `yaml:"authentication"`
			} `yaml:"security"`
		} `yaml:"camunda"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))
	return application.Camunda.Security.Authentication.OIDC
}

func (s *ConfigmapTemplateTest) TestOIDCEndSessionEndpointUriRendering() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestEndSessionEndpointUriDerivedFromKeycloakIssuer",
			Values: map[string]string{
				"identity.enabled":                             "true",
				"identityKeycloak.enabled":                     "true",
				"global.identity.auth.enabled":                 "true",
				"global.identity.auth.publicIssuerUrl":         "https://public-issuer-url.com/realms/camunda",
				"orchestration.security.authentication.method": "oidc",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				oidc := renderedOIDCSettings(t, output)
				require.Equal(t, "https://public-issuer-url.com/realms/camunda/protocol/openid-connect/auth", oidc["authorization-uri"])
				require.Equal(t, "https://public-issuer-url.com/realms/camunda/protocol/openid-connect/logout", oidc["end-session-endpoint-uri"])
			},
		},
		{
			Name: "TestEndSessionEndpointUriOmittedWithIssuerDiscovery",
			Values: map[string]string{
				"identity.enabled":                             "true",
				"identityKeycloak.enabled":                     "true",
				"global.identity.auth.enabled":                 "true",
				"global.identity.auth.issuer":                  "https://public-issuer-url.com/realms/camunda",
				"orchestration.security.authentication.method": "oidc",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				oidc := renderedOIDCSettings(t, output)
				require.Equal(t, "https://public-issuer-url.com/realms/camunda", oidc["issuer-uri"])
				require.NotContains(t, oidc, "end-session-endpoint-uri")
			},
		},
		{
			Name: "TestEndSessionEndpointUriOmittedWhenAuthUrlIsOverridden",
			Values: map[string]string{
				"identity.enabled":                                   "true",
				"identityKeycloak.enabled":                           "true",
				"global.identity.auth.enabled":                       "true",
				"global.identity.auth.publicIssuerUrl":               "https://public-issuer-url.com/realms/camunda",
				"orchestration.security.authentication.method":       "oidc",
				"orchestration.security.authentication.oidc.authUrl": "https://other-idp.example.com/authorize",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				oidc := renderedOIDCSettings(t, output)
				require.Equal(t, "https://other-idp.example.com/authorize", oidc["authorization-uri"])
				require.NotContains(t, oidc, "end-session-endpoint-uri")
			},
		},
		{
			Name: "TestEndSessionEndpointUriDerivedInOrchestrationTopologyMode",
			Values: map[string]string{
				"global.topology.mode":                         "orchestration",
				"identity.enabled":                             "false",
				"global.identity.service.url":                  "http://identity.hub.svc.cluster.local:80/identity",
				"global.identity.auth.enabled":                 "true",
				"global.identity.auth.publicIssuerUrl":         "https://hub.example.com/auth/realms/camunda-platform",
				"orchestration.security.authentication.method": "oidc",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				oidc := renderedOIDCSettings(t, output)
				require.Equal(t, "https://hub.example.com/auth/realms/camunda-platform/protocol/openid-connect/auth", oidc["authorization-uri"])
				require.Equal(t, "https://hub.example.com/auth/realms/camunda-platform/protocol/openid-connect/logout", oidc["end-session-endpoint-uri"])
			},
		},
		{
			Name: "TestEndSessionEndpointUriOmittedWithoutManagementIdentity",
			Values: map[string]string{
				"identity.enabled":                             "false",
				"global.identity.auth.publicIssuerUrl":         "https://public-issuer-url.com/realms/camunda",
				"orchestration.security.authentication.method": "oidc",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				oidc := renderedOIDCSettings(t, output)
				require.Equal(t, "https://public-issuer-url.com/realms/camunda/protocol/openid-connect/auth", oidc["authorization-uri"])
				require.NotContains(t, oidc, "end-session-endpoint-uri")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestGroupsClaimConditionalRendering() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldNotContainGroupsClaimWhenDefault",
			Values: map[string]string{
				"orchestration.security.authentication.method": "oidc",
				"orchestration.data.secondaryStorage.type":     "elasticsearch",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "groups-claim")
			},
		},
		{
			Name: "TestApplicationYamlShouldNotContainGroupsClaimWhenExplicitlyEmpty",
			Values: map[string]string{
				"orchestration.security.authentication.method":           "oidc",
				"orchestration.security.authentication.oidc.groupsClaim": "",
				"orchestration.data.secondaryStorage.type":               "elasticsearch",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "groups-claim")
			},
		},
		{
			Name: "TestApplicationYamlShouldContainGroupsClaimWhenSet",
			Values: map[string]string{
				"orchestration.security.authentication.method":           "oidc",
				"orchestration.security.authentication.oidc.groupsClaim": "custom-groups",
				"orchestration.data.secondaryStorage.type":               "elasticsearch",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configMap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configMap)
				var application orchestrationApplication
				require.NoError(t, yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))
				require.Equal(t, "custom-groups", application.Camunda.Security.Authentication.OIDC.GroupsClaim)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestMappingRulesConditionalRendering() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldNotContainMappingRulesWhenDefault",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "mapping-rules")
			},
		},
		{
			Name: "TestApplicationYamlShouldContainMappingRulesWhenSet",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                            "elasticsearch",
				"orchestration.security.initialization.mappingRules[0].mappingRuleID": "demo-user-mapping-rule",
				"orchestration.security.initialization.mappingRules[0].claimName":     "preferred_username",
				"orchestration.security.initialization.mappingRules[0].claimValue":    "demo",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "mapping-rules")
				require.Contains(t, output, "demo-user-mapping-rule")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestDefaultRolesMappingRulesRendering() {
	type defaultRolesApplication struct {
		Camunda struct {
			Security struct {
				Initialization struct {
					DefaultRoles map[string]struct {
						MappingRules []string `yaml:"mappingRules"`
					} `yaml:"default-roles"`
				} `yaml:"initialization"`
			} `yaml:"security"`
		} `yaml:"camunda"`
	}

	decode := func(t *testing.T, output string) defaultRolesApplication {
		var configMap corev1.ConfigMap
		helm.UnmarshalK8SYaml(t, output, &configMap)
		var application defaultRolesApplication
		require.NoError(t, yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))
		return application
	}

	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldNotRenderDefaultRolesMappingRulesByDefault",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				roles := decode(t, output).Camunda.Security.Initialization.DefaultRoles
				require.Contains(t, roles, "admin")
				require.Contains(t, roles, "connectors")
				require.Empty(t, roles["admin"].MappingRules)
				require.Empty(t, roles["connectors"].MappingRules)
			},
		},
		{
			Name: "TestApplicationYamlShouldRenderDefaultRolesMappingRulesWhenSet",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                                      "elasticsearch",
				"orchestration.security.initialization.defaultRoles.admin.mappingRules[0]":      "admin-rule",
				"orchestration.security.initialization.defaultRoles.connectors.mappingRules[0]": "connectors-rule",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				roles := decode(t, output).Camunda.Security.Initialization.DefaultRoles
				require.Equal(t, []string{"admin-rule"}, roles["admin"].MappingRules)
				require.Equal(t, []string{"connectors-rule"}, roles["connectors"].MappingRules)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestUnprotectedApiConditionalRendering() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainAllowUnauthenticatedApiAccessWhenBasicAuthAndUnprotectedApiTrue",
			Values: map[string]string{
				"orchestration.security.authentication.method":         "basic",
				"orchestration.security.authentication.unprotectedApi": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configMap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configMap)
				var application orchestrationApplication
				require.NoError(t, yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))
				require.True(t, application.Camunda.Security.Authentication.Basic.AllowUnauthenticatedAPIAccess)
			},
		},
		{
			Name: "TestApplicationYamlShouldNotContainAllowUnauthenticatedApiAccessWhenBasicAuthAndUnprotectedApiFalse",
			Values: map[string]string{
				"orchestration.security.authentication.method":         "basic",
				"orchestration.security.authentication.unprotectedApi": "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "allow-unauthenticated-api-access")
			},
		},
		{
			Name: "TestApplicationYamlShouldNotContainAllowUnauthenticatedApiAccessWhenOidcAuthAndUnprotectedApiTrue",
			Values: map[string]string{
				"orchestration.security.authentication.method":         "oidc",
				"orchestration.security.authentication.unprotectedApi": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "allow-unauthenticated-api-access")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestDifferentValuesInputsUnifiedRDBMS() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainRDBMSBasicConfig",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.rdbms.enabled":             "true",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.rdbms.url":      "jdbc:postgresql://localhost:5432/camunda",
				"configmapApplication.camunda.data.secondary-storage.rdbms.username": "camunda",
				"configmapApplication.camunda.data.secondary-storage.rdbms.password": "${VALUES_ORCHESTRATION_DATA_SECONDARYSTORAGE_RDBMS_PASSWORD:}",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainRDBMSPasswordWithExistingSecret",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.rdbms.enabled":                  "true",
				"orchestration.exporters.rdbms.enabled":                              "true",
				"orchestration.data.secondaryStorage.rdbms.url":                      "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":                 "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.existingSecret":    "my-secret",
				"orchestration.data.secondaryStorage.rdbms.secret.existingSecretKey": "password",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.rdbms.password": "${VALUES_ORCHESTRATION_DATA_SECONDARYSTORAGE_RDBMS_PASSWORD:}",
			},
		},
	}

	testhelpers.RunTestCases(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

// requireNestedKeyAbsent walks a decoded YAML document by key path and fails the
// test if the full path resolves to a present key, regardless of indentation/formatting.
func requireNestedKeyAbsent(t *testing.T, root map[string]any, path ...string) {
	current := root
	for i, key := range path {
		value, ok := current[key]
		if !ok {
			return
		}
		if i == len(path)-1 {
			require.Failf(t, "unexpected property present", "path %q should not be set, got: %#v", strings.Join(path, "."), value)
			return
		}
		nested, ok := value.(map[string]any)
		if !ok {
			return
		}
		current = nested
	}
}

func (s *ConfigmapTemplateTest) TestRDBMSDoesNotUseExporterProperties() {
	rdbmsValues := map[string]string{
		"global.elasticsearch.enabled":                                       "false",
		"elasticsearch.enabled":                                              "false",
		"orchestration.exporters.rdbms.enabled":                              "true",
		"orchestration.data.secondaryStorage.rdbms.url":                      "jdbc:postgresql://localhost:5432/camunda",
		"orchestration.data.secondaryStorage.rdbms.username":                 "camunda",
		"orchestration.data.secondaryStorage.rdbms.secret.existingSecret":    "camunda-rdbms-credentials",
		"orchestration.data.secondaryStorage.rdbms.secret.existingSecretKey": "password",
	}

	testCases := []testhelpers.TestCase{
		{
			Name:   "TestConfigmapShouldNotUseRDBMSExporterProperties",
			Values: rdbmsValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				var applicationYaml map[string]any
				require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &applicationYaml))

				requireNestedKeyAbsent(t, applicationYaml, "zeebe", "broker", "exporters", "rdbms")
				requireNestedKeyAbsent(t, applicationYaml, "camunda", "data", "exporters", "rdbms")
			},
		},
		{
			Name:     "TestStatefulSetShouldNotUseRDBMSExporterEnvVarNames",
			Template: "templates/orchestration/statefulset.yaml",
			Values:   rdbmsValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "ZEEBE_BROKER_EXPORTERS_RDBMS_",
					"the RDBMS password must be injected as VALUES_ORCHESTRATION_DATA_SECONDARYSTORAGE_RDBMS_PASSWORD, not a ZEEBE_BROKER_EXPORTERS_RDBMS_* env var")
				require.NotContains(t, output, "CAMUNDA_DATA_EXPORTERS_RDBMS_",
					"the RDBMS password must be injected as VALUES_ORCHESTRATION_DATA_SECONDARYSTORAGE_RDBMS_PASSWORD, not a CAMUNDA_DATA_EXPORTERS_RDBMS_* env var")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestRDBMSConnectionFollowsStorageType() {
	const passwordEnv = "VALUES_ORCHESTRATION_DATA_SECONDARYSTORAGE_RDBMS_PASSWORD"
	testCases := []testhelpers.TestCase{}
	for _, storageType := range []string{"rdbms", "elasticsearch"} {
		values := map[string]string{
			"orchestration.data.secondaryStorage.type":                      storageType,
			"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://pg:5432/camunda",
			"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
			"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
		}
		rendered := storageType == "rdbms"
		testCases = append(testCases,
			testhelpers.TestCase{
				Name:   "TestApplicationYamlWithoutExporterFlag_" + storageType,
				Values: values,
				Verifier: func(t *testing.T, output string, err error) {
					require.NoError(t, err)
					var configmap corev1.ConfigMap
					helm.UnmarshalK8SYaml(t, output, &configmap)
					var application struct {
						Camunda struct {
							Data struct {
								SecondaryStorage map[string]any `yaml:"secondary-storage"`
							} `yaml:"data"`
						} `yaml:"camunda"`
					}
					require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &application))
					storage := application.Camunda.Data.SecondaryStorage
					require.Equal(t, storageType, storage["type"])
					if rendered {
						require.Equal(t, map[string]any{
							"aws-enabled": false,
							"url":         "jdbc:postgresql://pg:5432/camunda",
							"username":    "camunda",
							"password":    "${" + passwordEnv + ":}",
						}, storage["rdbms"])
					} else {
						require.Contains(t, storage, "elasticsearch")
						require.NotContains(t, storage, "rdbms")
					}
				},
			},
			testhelpers.TestCase{
				Name:     "TestStatefulSetPasswordEnvWithoutExporterFlag_" + storageType,
				Template: "templates/orchestration/statefulset.yaml",
				Values:   values,
				Verifier: func(t *testing.T, output string, err error) {
					require.NoError(t, err)
					var statefulSet appsv1.StatefulSet
					helm.UnmarshalK8SYaml(t, output, &statefulSet)
					envNames := []string{}
					for _, env := range statefulSet.Spec.Template.Spec.Containers[0].Env {
						envNames = append(envNames, env.Name)
					}
					require.Contains(t, envNames, "JAVA_TOOL_OPTIONS")
					if rendered {
						require.Contains(t, envNames, passwordEnv)
					} else {
						require.NotContains(t, envNames, passwordEnv)
					}
				},
			},
		)
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestHasLegacyElasticsearchExporter() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestLegacyESExporterAbsentWhenRdbmsAndOptimizeButNoElasticsearch",
			Values: map[string]string{
				"global.elasticsearch.enabled":                                  "false",
				"elasticsearch.enabled":                                         "false",
				"global.opensearch.enabled":                                     "true",
				"global.opensearch.url.host":                                    "opensearch.example.com",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                                              "true",
				"optimize.database.opensearch.enabled":                          "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter",
					"rdbms+optimize without elasticsearch must not render legacy ES exporter")
			},
		},
		{
			Name: "TestDeprecatedGlobalElasticsearchCompatibilityRendersLegacyExporterWithRdbmsAndOptimize",
			Values: map[string]string{
				"global.elasticsearch.enabled":                                  "true",
				"elasticsearch.enabled":                                         "false",
				"global.opensearch.enabled":                                     "false",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                                              "true",
				"optimize.database.elasticsearch.enabled":                       "false",
				"optimize.database.opensearch.enabled":                          "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter",
					"rdbms+optimize with global.elasticsearch.enabled must render legacy ES exporter")
			},
		},
		{
			Name: "TestLegacyESExporterPresentWhenRdbmsAndOptimizeDatabaseElasticsearchOnly",
			Values: map[string]string{
				"global.elasticsearch.enabled":                                  "false",
				"elasticsearch.enabled":                                         "false",
				"global.opensearch.enabled":                                     "true",
				"global.opensearch.url.host":                                    "opensearch.example.com",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                                              "true",
				"optimize.database.elasticsearch.enabled":                       "true",
				"optimize.database.elasticsearch.external":                      "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter",
					"rdbms+optimize with optimize.database.elasticsearch.enabled must render legacy ES exporter")
			},
		},
		{
			Name: "TestLegacyESExporterAbsentForSupport32901CustomerConfig",
			Values: map[string]string{
				"global.elasticsearch.enabled":                                  "false",
				"elasticsearch.enabled":                                         "false",
				"global.opensearch.enabled":                                     "true",
				"global.opensearch.url.host":                                    "opensearch.example.com",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.exporters.zeebe.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                                              "true",
				"optimize.database.opensearch.enabled":                          "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter",
					"SUPPORT-32901: rdbms+optimize+zeebe with OpenSearch must not render legacy ES exporter")
				require.Contains(t, output, "io.camunda.zeebe.exporter.opensearch.OpensearchExporter",
					"SUPPORT-32901: OS exporter must still render to feed Optimize")
			},
		},
		{
			Name: "TestLegacyESExporterAbsentWhenOnlyRdbmsNoOptimize",
			Values: map[string]string{
				"global.elasticsearch.enabled":                                  "false",
				"elasticsearch.enabled":                                         "false",
				"global.opensearch.enabled":                                     "true",
				"global.opensearch.url.host":                                    "opensearch.example.com",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter",
					"rdbms without optimize must not render legacy ES exporter")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestLegacyZeebeExporterReplicas() {
	testCases := []testhelpers.TestCase{
		{
			Name: "ESExporterReplicasInheritIndexReplicasByDefault",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled": "true",
				"global.elasticsearch.enabled":          "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter")
				require.Contains(t, output, "numberOfReplicas: \"1\"",
					"legacy ES exporter replicas must default to orchestration.index.replicas (1)")
			},
		},
		{
			Name: "ESExporterReplicasInheritCustomIndexReplicas",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled": "true",
				"global.elasticsearch.enabled":          "true",
				"orchestration.index.replicas":          "3",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "numberOfReplicas: \"3\"",
					"legacy ES exporter replicas must inherit a custom orchestration.index.replicas")
			},
		},
		{
			Name: "ESExporterReplicasIndependentOverride",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled":  "true",
				"global.elasticsearch.enabled":           "true",
				"orchestration.index.replicas":           "3",
				"orchestration.exporters.zeebe.replicas": "2",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "numberOfReplicas: \"2\"",
					"orchestration.exporters.zeebe.replicas must override the inherited value")
			},
		},
		{
			Name: "ESExporterReplicasExplicitZero",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled":  "true",
				"global.elasticsearch.enabled":           "true",
				"orchestration.exporters.zeebe.replicas": "0",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "numberOfReplicas: \"0\"",
					"an explicit orchestration.exporters.zeebe.replicas of 0 must be honored")
			},
		},
		{
			Name: "OSExporterReplicas",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled":  "true",
				"global.elasticsearch.enabled":           "false",
				"global.opensearch.enabled":              "true",
				"global.opensearch.url.host":             "opensearch.example.com",
				"orchestration.exporters.zeebe.replicas": "5",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.opensearch.OpensearchExporter")
				require.Contains(t, output, "numberOfReplicas: \"5\"",
					"legacy OS exporter must render orchestration.exporters.zeebe.replicas")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestMultiRegionInitialContactPoints() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainInitialContactPointsForSingleRegion",
			Values: map[string]string{
				"global.multiregion.regions":    "1",
				"orchestration.profiles.broker": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "initial-contact-points")
				require.Contains(t, output, "camunda-platform-test-zeebe-0.${K8S_SERVICE_NAME}:26502")
				require.Contains(t, output, "camunda-platform-test-zeebe-1.${K8S_SERVICE_NAME}:26502")
				require.Contains(t, output, "camunda-platform-test-zeebe-2.${K8S_SERVICE_NAME}:26502")
				require.NotContains(t, output, "Multi-region deployments: initial-contact-points must be provided manually")
			},
		},
		{
			Name: "TestApplicationYamlShouldNotContainInitialContactPointsForMultiRegion",
			Values: map[string]string{
				"global.multiregion.regions":    "2",
				"global.multiregion.regionId":   "0",
				"orchestration.profiles.broker": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "initial-contact-points:")
				require.Contains(t, output, "Multi-region deployments: initial-contact-points must be provided manually")
				require.Contains(t, output, "CAMUNDA_CLUSTER_INITIALCONTACTPOINTS")
				// Ensure no contact points are generated
				require.NotContains(t, output, "camunda-platform-test-zeebe-0.${K8S_SERVICE_NAME}:26502")
			},
		},
		{
			Name: "TestApplicationYamlShouldNotContainInitialContactPointsForThreeRegions",
			Values: map[string]string{
				"global.multiregion.regions":    "3",
				"global.multiregion.regionId":   "1",
				"orchestration.profiles.broker": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "initial-contact-points:")
				require.Contains(t, output, "Multi-region deployments: initial-contact-points must be provided manually")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}
