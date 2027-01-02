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

type ConfigmapTemplateTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

type orchestrationApplication struct {
	Camunda struct {
		Security struct {
			Authentication struct {
				OIDC struct {
					GroupsClaim string `yaml:"groups-claim"`
				} `yaml:"oidc"`
				Basic struct {
					AllowUnauthenticatedAPIAccess bool `yaml:"allow-unauthenticated-api-access"`
				} `yaml:"basic"`
			} `yaml:"authentication"`
		} `yaml:"security"`
	} `yaml:"camunda"`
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
			Name: "TestApplicationYamlShouldContainWebappsDiscoveryUrls",
			Values: map[string]string{
				"global.ingress.enabled":     "true",
				"global.host":                "camunda.example.com",
				"global.ingress.tls.enabled": "true",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.webapps.operate.enabled":  "true",
				"configmapApplication.camunda.webapps.operate.url":      "https://camunda.example.com/operate",
				"configmapApplication.camunda.webapps.tasklist.enabled": "true",
				"configmapApplication.camunda.webapps.tasklist.url":     "https://camunda.example.com/tasklist",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainWebappsDiscoveryUrlsWithContextPath",
			Values: map[string]string{
				"global.ingress.enabled":    "true",
				"global.host":               "camunda.example.com",
				"orchestration.contextPath": "/custom",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.webapps.operate.url":  "http://camunda.example.com/custom/operate",
				"configmapApplication.camunda.webapps.tasklist.url": "http://camunda.example.com/custom/tasklist",
			},
		},
		{
			Name:   "TestApplicationYamlShouldOmitWebappsUrlsWithoutExternalHost",
			Values: map[string]string{},
			Expected: map[string]string{
				// without ingress/gateway the chart knows no real external host, so it leaves the
				// URLs to the endpoint's relative-path fallback instead of guessing localhost
				"configmapApplication.camunda.webapps.operate.enabled":  "true",
				"configmapApplication.camunda.webapps.tasklist.enabled": "true",
			},
			Unexpected: []string{
				"configmapApplication.camunda.webapps.operate.url",
				"configmapApplication.camunda.webapps.tasklist.url",
			},
		},
		{
			Name: "TestApplicationYamlShouldOmitWebappsUrlsWithHostlessIngress",
			Values: map[string]string{
				"global.ingress.enabled": "true",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.webapps.operate.enabled":  "true",
				"configmapApplication.camunda.webapps.tasklist.enabled": "true",
			},
			Unexpected: []string{
				"configmapApplication.camunda.webapps.operate.url",
				"configmapApplication.camunda.webapps.tasklist.url",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainWebappsDiscoveryUrlsWithGatewayApi",
			Values: map[string]string{
				"global.gateway.enabled": "true",
				"global.host":            "camunda.example.com",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.webapps.operate.url":  "http://camunda.example.com/operate",
				"configmapApplication.camunda.webapps.tasklist.url": "http://camunda.example.com/tasklist",
			},
		},
		{
			Name: "TestApplicationYamlShouldNotAnnounceDisabledWebapp",
			Values: map[string]string{
				"orchestration.profiles.operate": "false",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.webapps.operate.enabled":  "false",
				"configmapApplication.camunda.webapps.tasklist.enabled": "true",
			},
			Unexpected: []string{
				"configmapApplication.camunda.webapps.operate.url",
			},
		},
		{
			Name: "TestApplicationYamlShouldNotAnnounceWebappsWithoutSecondaryStorage",
			Values: map[string]string{
				"global.noSecondaryStorage": "true",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.webapps.operate.enabled":  "false",
				"configmapApplication.camunda.webapps.tasklist.enabled": "false",
			},
			Unexpected: []string{
				"configmapApplication.camunda.webapps.operate.url",
				"configmapApplication.camunda.webapps.tasklist.url",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainSecondaryStorageOpenSearchEnabled",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":           "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url": "https://opensearch.example.com:443",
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
			Name: "TestApplicationYamlNoWebAppProfilesWhenNoSecondaryStorageEnabled",
			Values: map[string]string{
				"global.noSecondaryStorage":                    "true",
				"orchestration.security.authentication.method": "oidc",
			},
			Expected: map[string]string{
				"configmapApplication.spring.profiles.active": "admin,broker,consolidated-auth",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainCamundaHubPingDefaults",
			Values: map[string]string{
				"identity.enabled":                                                    "true",
				"global.identity.auth.enabled":                                        "true",
				"global.identity.keycloak.url.protocol":                               "http",
				"global.identity.keycloak.url.host":                                   "keycloak.prod.svc.cluster.local",
				"global.identity.keycloak.url.port":                                   "8080",
				"global.identity.keycloak.auth.adminUser":                             "admin",
				"global.identity.keycloak.auth.secret.existingSecret":                 "kc-secret",
				"global.identity.keycloak.auth.secret.existingSecretKey":              "password",
				"camundaHub.enabled":                                                  "true",
				"webModeler.restapi.mail.fromAddress":                                 "noreply@example.com",
				"orchestration.hub.ping.endpoint":                                     "https://hub/api/v1/clusters",
				"orchestration.security.authentication.method":                        "oidc",
				"orchestration.security.authentication.oidc.secret.existingSecret":    "orchestration-oidc-secret",
				"orchestration.security.authentication.oidc.secret.existingSecretKey": "client-secret",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.hub.ping.endpoint":                   "https://hub/api/v1/clusters",
				"configmapApplication.camunda.hub.ping.credentials.client-id":      "orchestration",
				"configmapApplication.camunda.hub.ping.credentials.token-endpoint": "http://keycloak.prod.svc.cluster.local:8080/auth/realms/camunda-platform/protocol/openid-connect/token",
				"configmapApplication.camunda.hub.ping.credentials.client-secret":  "${VALUES_CAMUNDAHUB_PING_CLIENT_SECRET:}",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainCamundaHubPingCredentialOverrides",
			Values: map[string]string{
				"identity.enabled":                                                    "true",
				"camundaHub.enabled":                                                  "true",
				"webModeler.restapi.mail.fromAddress":                                 "noreply@example.com",
				"orchestration.hub.ping.endpoint":                                     "https://hub/api/v1/clusters",
				"orchestration.hub.ping.credentials.clientId":                         "ping-client",
				"orchestration.hub.ping.credentials.tokenEndpoint":                    "https://kc/token",
				"orchestration.hub.ping.credentials.tokenRequestParameters.audience":  "https://hub.example/api",
				"orchestration.hub.ping.credentials.tokenRequestParameters.scope":     "api://hub/.default",
				"orchestration.hub.ping.credentials.clientSecret.secret.inlineSecret": "secret",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.hub.ping.credentials.client-id":                         "ping-client",
				"configmapApplication.camunda.hub.ping.credentials.token-endpoint":                    "https://kc/token",
				"configmapApplication.camunda.hub.ping.credentials.token-request-parameters.audience": "https://hub.example/api",
				"configmapApplication.camunda.hub.ping.credentials.token-request-parameters.scope":    "api://hub/.default",
			},
		},
		{
			Name: "TestApplicationYamlShouldUseExplicitPublicKeycloakTokenForHubPing",
			Values: map[string]string{
				"global.identity.auth.publicIssuerUrl":                                "https://idp.example/realms/camunda-platform",
				"orchestration.hub.ping.endpoint":                                     "https://hub/api/v1/clusters",
				"orchestration.hub.ping.credentials.tokenEndpoint":                    "https://idp.example/realms/camunda-platform/protocol/openid-connect/token",
				"orchestration.security.authentication.method":                        "oidc",
				"orchestration.security.authentication.oidc.secret.existingSecret":    "orchestration-oidc-secret",
				"orchestration.security.authentication.oidc.secret.existingSecretKey": "client-secret",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.hub.ping.credentials.token-endpoint": "https://idp.example/realms/camunda-platform/protocol/openid-connect/token",
			},
		},
		{
			Name: "TestApplicationYamlShouldUseExplicitOrchestrationIssuerTokenForHubPing",
			Values: map[string]string{
				"global.identity.auth.publicIssuerUrl":                                "https://global-idp.example/realms/camunda-platform",
				"orchestration.hub.ping.endpoint":                                     "https://hub/api/v1/clusters",
				"orchestration.hub.ping.credentials.tokenEndpoint":                    "https://orch-idp.example/realms/orchestration/protocol/openid-connect/token",
				"orchestration.security.authentication.method":                        "oidc",
				"orchestration.security.authentication.oidc.issuer":                   "https://orch-idp.example/realms/orchestration",
				"orchestration.security.authentication.oidc.secret.existingSecret":    "orchestration-oidc-secret",
				"orchestration.security.authentication.oidc.secret.existingSecretKey": "client-secret",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.hub.ping.credentials.token-endpoint": "https://orch-idp.example/realms/orchestration/protocol/openid-connect/token",
			},
		},
		{
			Name: "TestApplicationYamlShouldPreferOrchestrationTokenUrlForHubPing",
			Values: map[string]string{
				"global.identity.auth.tokenUrl":                                       "https://global-idp.example/token",
				"orchestration.hub.ping.endpoint":                                     "https://hub/api/v1/clusters",
				"orchestration.security.authentication.method":                        "oidc",
				"orchestration.security.authentication.oidc.secret.existingSecret":    "orchestration-oidc-secret",
				"orchestration.security.authentication.oidc.secret.existingSecretKey": "client-secret",
				"orchestration.security.authentication.oidc.tokenUrl":                 "https://orch-idp.example/token",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.hub.ping.credentials.token-endpoint": "https://orch-idp.example/token",
			},
		},
		{
			Name: "TestApplicationYamlShouldUseGlobalTokenUrlForHubPing",
			Values: map[string]string{
				"global.identity.auth.tokenUrl":                                       "https://global-idp.example/token",
				"orchestration.hub.ping.endpoint":                                     "https://hub/api/v1/clusters",
				"orchestration.security.authentication.method":                        "oidc",
				"orchestration.security.authentication.oidc.secret.existingSecret":    "orchestration-oidc-secret",
				"orchestration.security.authentication.oidc.secret.existingSecretKey": "client-secret",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.hub.ping.credentials.token-endpoint": "https://global-idp.example/token",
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
				"orchestration.data.secondaryStorage.type":           "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url": "https://opensearch.example.com:443",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.opensearch.aws-enabled": "false",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainOpenSearchAwsEnabledViaSecondaryStorage",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                   "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url":         "https://opensearch.example.com:443",
				"orchestration.data.secondaryStorage.opensearch.aws.enabled": "true",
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
			Name: "TestLegacyOpenSearchExporterWithoutSecretKeepsOptimizePasswordRef",
			Values: map[string]string{
				"optimize.enabled":                                                        "true",
				"optimize.database.elasticsearch.enabled":                                 "false",
				"optimize.database.opensearch.enabled":                                    "true",
				"optimize.database.opensearch.url.protocol":                               "https",
				"optimize.database.opensearch.url.host":                                   "optimize-host",
				"optimize.database.opensearch.url.port":                                   "9555",
				"optimize.database.opensearch.auth.username":                              "optimize-user",
				"orchestration.data.secondaryStorage.type":                                "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url":                      "https://secondary-host:9443",
				"orchestration.data.secondaryStorage.opensearch.auth.username":            "secondary-user",
				"orchestration.data.secondaryStorage.opensearch.auth.secret.inlineSecret": "secondary-password",
			},
			Expected: map[string]string{
				"configmapApplication.zeebe.broker.exporters.opensearch.args.url":                     "https://optimize-host:9555",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.username": "optimize-user",
				"configmapApplication.zeebe.broker.exporters.opensearch.args.authentication.password": "${VALUES_OPTIMIZE_DATABASE_OPENSEARCH_PASSWORD:}",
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
				"orchestration.data.secondaryStorage.type": "elasticsearch",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.secondary-storage.elasticsearch.aws-enabled": "false",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainElasticsearchAwsEnabledViaSecondaryStorage",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                      "elasticsearch",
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
			Name: "TestApplicationYamlShouldContainAuthOIDCWithIssuerAndExternalKeycloakUrl",
			Values: map[string]string{
				"identity.enabled":                                       "true",
				"global.identity.auth.enabled":                           "true",
				"global.identity.auth.publicIssuerUrl":                   "https://public-issuer-url.com/realms/camunda",
				"global.identity.keycloak.url.protocol":                  "https",
				"global.identity.keycloak.url.host":                      "keycloak.prod.svc.cluster.local",
				"global.identity.keycloak.url.port":                      "8443",
				"global.identity.keycloak.auth.adminUser":                "admin",
				"global.identity.keycloak.auth.secret.existingSecret":    "kc-secret",
				"global.identity.keycloak.auth.secret.existingSecretKey": "password",
				"orchestration.security.authentication.method":           "oidc",
				"orchestration.security.authentication.oidc.redirectUrl": "https://redirect.com/orchestration",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.security.authentication.oidc.authorization-uri": "https://public-issuer-url.com/realms/camunda/protocol/openid-connect/auth",
				"configmapApplication.camunda.security.authentication.oidc.jwk-set-uri":       "https://keycloak.prod.svc.cluster.local:8443/auth/realms/camunda-platform/protocol/openid-connect/certs",
				"configmapApplication.camunda.security.authentication.oidc.token-uri":         "https://keycloak.prod.svc.cluster.local:8443/auth/realms/camunda-platform/protocol/openid-connect/token",
				"configmapApplication.camunda.security.authentication.oidc.redirect-uri":      "https://redirect.com/orchestration/sso-callback",
			},
		},
		{
			Name: "TestApplicationYamlShouldContainAuthOIDCWithIssuerUrlAndKeycloakDisabled",
			Values: map[string]string{
				"identity.enabled":                                       "false",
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

type secondaryStorageApplication struct {
	Camunda struct {
		Data struct {
			SecondaryStorage struct {
				Type  string `yaml:"type"`
				RDBMS *struct {
					URL      string `yaml:"url"`
					Username string `yaml:"username"`
					Password string `yaml:"password"`
				} `yaml:"rdbms"`
				Elasticsearch *struct {
					URL string `yaml:"url"`
				} `yaml:"elasticsearch"`
			} `yaml:"secondary-storage"`
		} `yaml:"data"`
	} `yaml:"camunda"`
}

func decodeSecondaryStorage(t *testing.T, output string) secondaryStorageApplication {
	var configMap corev1.ConfigMap
	helm.UnmarshalK8SYaml(t, output, &configMap)
	var application secondaryStorageApplication
	require.NoError(t, yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))
	return application
}

func statefulSetEnvNames(t *testing.T, output string) []string {
	var statefulSet appsv1.StatefulSet
	helm.UnmarshalK8SYaml(t, output, &statefulSet)
	require.NotEmpty(t, statefulSet.Spec.Template.Spec.Containers)
	names := []string{}
	for _, env := range statefulSet.Spec.Template.Spec.Containers[0].Env {
		names = append(names, env.Name)
	}
	return names
}

func (s *ConfigmapTemplateTest) TestRDBMSConnectionFollowsStorageType() {
	const passwordEnv = "VALUES_ORCHESTRATION_DATA_SECONDARYSTORAGE_RDBMS_PASSWORD"
	rdbmsWithoutExporterFlag := map[string]string{
		"orchestration.data.secondaryStorage.type":                      "rdbms",
		"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
		"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
		"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
	}
	elasticsearchWithRDBMSValues := mergeValues(rdbmsWithoutExporterFlag, map[string]string{
		"orchestration.data.secondaryStorage.type": "elasticsearch",
	})

	testCases := []testhelpers.TestCase{
		{
			Name:   "TestRDBMSConnectionRendersFromStorageTypeWithoutExporterFlag",
			Values: rdbmsWithoutExporterFlag,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				storage := decodeSecondaryStorage(t, output).Camunda.Data.SecondaryStorage
				require.Equal(t, "rdbms", storage.Type)
				require.NotNil(t, storage.RDBMS)
				require.Equal(t, "jdbc:postgresql://localhost:5432/camunda", storage.RDBMS.URL)
				require.Equal(t, "camunda", storage.RDBMS.Username)
				require.Equal(t, "${"+passwordEnv+":}", storage.RDBMS.Password)
			},
		},
		{
			Name:   "TestRDBMSConnectionAbsentForOtherStorageTypes",
			Values: elasticsearchWithRDBMSValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				storage := decodeSecondaryStorage(t, output).Camunda.Data.SecondaryStorage
				require.Equal(t, "elasticsearch", storage.Type)
				require.NotNil(t, storage.Elasticsearch)
				require.Nil(t, storage.RDBMS)
			},
		},
		{
			Name:     "TestRDBMSPasswordEnvRendersFromStorageTypeWithoutExporterFlag",
			Template: "templates/orchestration/statefulset.yaml",
			Values:   rdbmsWithoutExporterFlag,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, statefulSetEnvNames(t, output), passwordEnv)
			},
		},
		{
			Name:     "TestRDBMSPasswordEnvAbsentForOtherStorageTypes",
			Template: "templates/orchestration/statefulset.yaml",
			Values:   elasticsearchWithRDBMSValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				names := statefulSetEnvNames(t, output)
				require.Contains(t, names, "JAVA_TOOL_OPTIONS")
				require.NotContains(t, names, passwordEnv)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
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

func requireApplicationCluster(t *testing.T, output string) map[string]any {
	var configMap corev1.ConfigMap
	helm.UnmarshalK8SYaml(t, output, &configMap)

	var application map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))
	camunda, ok := application["camunda"].(map[string]any)
	require.True(t, ok)
	cluster, ok := camunda["cluster"].(map[string]any)
	require.True(t, ok)
	return cluster
}

func (s *ConfigmapTemplateTest) TestSearchSecondaryStorageURL() {
	elasticsearch := []string{"camunda", "data", "secondary-storage", "elasticsearch"}
	opensearch := []string{"camunda", "data", "secondary-storage", "opensearch"}
	elasticsearchExporter := []string{"zeebe", "broker", "exporters", "elasticsearch", "args"}
	opensearchExporter := []string{"zeebe", "broker", "exporters", "opensearch", "args"}
	verifyURL := func(want string, block []string) func(t *testing.T, output string, err error) {
		return func(t *testing.T, output string, err error) {
			require.NoError(t, err)
			var configMap corev1.ConfigMap
			helm.UnmarshalK8SYaml(t, output, &configMap)
			var node any
			require.NoError(t, yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &node))
			for _, key := range block {
				parent, ok := node.(map[string]any)
				require.True(t, ok, "%s must render", strings.Join(block, "."))
				node, ok = parent[key]
				require.True(t, ok, "%s must render", strings.Join(block, "."))
			}
			connection, ok := node.(map[string]any)
			require.True(t, ok)
			url, set := connection["url"]
			if want == "" {
				require.False(t, set, "url must be absent, got %v", url)
			} else {
				require.Equal(t, want, url)
			}
		}
	}

	testCases := []testhelpers.TestCase{
		{
			Name:     "ElasticsearchWithoutURLRendersNoURL",
			Values:   map[string]string{"orchestration.data.secondaryStorage.type": "elasticsearch"},
			Verifier: verifyURL("", elasticsearch),
		},
		{
			Name:     "OpenSearchWithoutURLRendersNoURL",
			Values:   map[string]string{"orchestration.data.secondaryStorage.type": "opensearch"},
			Verifier: verifyURL("", opensearch),
		},
		{
			Name: "ElasticsearchURLRenders",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":              "elasticsearch",
				"orchestration.data.secondaryStorage.elasticsearch.url": "http://es.example.com:9200",
			},
			Verifier: verifyURL("http://es.example.com:9200", elasticsearch),
		},
		{
			Name: "ElasticsearchFallsBackToOptimizeHost",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"optimize.database.elasticsearch.url.host": "es.example.com",
			},
			Verifier: verifyURL("http://es.example.com:9200", elasticsearch),
		},
		{
			Name: "OpenSearchFallsBackToOptimizeHost",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "opensearch",
				"optimize.database.opensearch.url.host":    "os.example.com",
			},
			Verifier: verifyURL("https://os.example.com:443", opensearch),
		},
		{
			Name: "LegacyElasticsearchExporterWithoutURLRendersNoURL",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.exporters.zeebe.enabled":    "true",
			},
			Verifier: verifyURL("", elasticsearchExporter),
		},
		{
			Name: "LegacyElasticsearchExporterUsesSecondaryStorageURL",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":              "elasticsearch",
				"orchestration.data.secondaryStorage.elasticsearch.url": "http://es.example.com:9200",
				"orchestration.exporters.zeebe.enabled":                 "true",
			},
			Verifier: verifyURL("http://es.example.com:9200", elasticsearchExporter),
		},
		{
			Name: "LegacyOpenSearchExporterWithoutURLRendersNoURL",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "opensearch",
				"orchestration.exporters.zeebe.enabled":    "true",
			},
			Verifier: verifyURL("", opensearchExporter),
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestRDBMSDoesNotUseExporterProperties() {
	rdbmsValues := map[string]string{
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

func (s *ConfigmapTemplateTest) TestHasLegacyElasticsearchExporter() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestLegacyESExporterAbsentWhenRdbmsAndOptimizeButNoElasticsearch",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                      "rdbms",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                      "true",
				"optimize.database.opensearch.enabled":  "true",
				"optimize.database.opensearch.url.host": "opensearch.example.com",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter",
					"rdbms+optimize without elasticsearch must not render legacy ES exporter")
			},
		},
		{
			Name: "TestLegacyESExporterPresentWhenRdbmsAndOptimizeDatabaseElasticsearchOnly",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                      "rdbms",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                         "true",
				"optimize.database.elasticsearch.enabled":  "true",
				"optimize.database.elasticsearch.external": "true",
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
				"orchestration.data.secondaryStorage.type":                      "rdbms",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.exporters.zeebe.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                      "true",
				"optimize.database.opensearch.enabled":  "true",
				"optimize.database.opensearch.url.host": "opensearch.example.com",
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
			// The backend the legacy exporters key off is the resolved one: an unset
			// orchestration.data.secondaryStorage.type still resolves to elasticsearch through
			// optimize.database.elasticsearch.enabled, so an explicit zeebe opt-in must not be
			// silently dropped just because the type was never spelled out.
			Name: "TestLegacyESExporterPresentForAnUnsetTypeResolvedByOptimizeDatabase",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled":   "true",
				"optimize.enabled":                        "false",
				"optimize.database.elasticsearch.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter",
					"an unset secondaryStorage.type resolving to elasticsearch must still honor the zeebe exporter opt-in")
			},
		},
		{
			// Same shape on the OpenSearch side of the resolution.
			Name: "TestLegacyOSExporterPresentForAnUnsetTypeResolvedByOptimizeDatabase",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled": "true",
				"optimize.enabled":                      "false",
				"optimize.database.opensearch.enabled":  "true",
				"optimize.database.opensearch.url.host": "opensearch.example.com",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.opensearch.OpensearchExporter",
					"an unset secondaryStorage.type resolving to opensearch must still honor the zeebe exporter opt-in")
			},
		},
		{
			Name: "TestLegacyESExporterAbsentWhenOnlyRdbmsNoOptimize",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                      "rdbms",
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

func (s *ConfigmapTemplateTest) TestLegacyExporterMultiRegionGate() {
	verifyExporter := func(exporterKey, exporterClass string, expected bool) func(t *testing.T, output string, err error) {
		return func(t *testing.T, output string, err error) {
			require.NoError(t, err)

			var configmap corev1.ConfigMap
			helm.UnmarshalK8SYaml(t, output, &configmap)

			var applicationYaml map[string]any
			require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &applicationYaml))
			require.Contains(t, configmap.Data["application.yaml"], "autoconfigure-camunda-exporter: true")
			require.NotContains(t, configmap.Data["application.yaml"], "io.camunda.exporter.CamundaExporter")
			if expected {
				require.Contains(t, configmap.Data["application.yaml"], exporterClass)
			} else {
				requireNestedKeyAbsent(t, applicationYaml, "zeebe", "broker", "exporters", exporterKey)
			}
		}
	}

	elasticsearchValues := map[string]string{
		"global.multiregion.regions":               "3",
		"global.multiregion.regionId":              "0",
		"orchestration.profiles.broker":            "true",
		"orchestration.data.secondaryStorage.type": "elasticsearch",
		"optimize.enabled":                         "true",
		"optimize.database.elasticsearch.enabled":  "true",
	}
	openSearchValues := map[string]string{
		"global.multiregion.regions":               "3",
		"global.multiregion.regionId":              "0",
		"orchestration.profiles.broker":            "true",
		"orchestration.data.secondaryStorage.type": "opensearch",
		"optimize.enabled":                         "true",
		"optimize.database.opensearch.enabled":     "true",
		"optimize.database.opensearch.url.host":    "opensearch.example.com",
	}

	testCases := []testhelpers.TestCase{
		{
			Name:     "Multi-region omits the implicit Elasticsearch exporter",
			Values:   elasticsearchValues,
			Verifier: verifyExporter("elasticsearch", "io.camunda.zeebe.exporter.ElasticsearchExporter", false),
		},
		{
			Name: "Multi-region keeps the explicitly enabled Elasticsearch exporter",
			Values: mergeValues(elasticsearchValues, map[string]string{
				"orchestration.exporters.zeebe.enabled": "true",
			}),
			Verifier: verifyExporter("elasticsearch", "io.camunda.zeebe.exporter.ElasticsearchExporter", true),
		},
		{
			Name:     "Multi-region omits the implicit OpenSearch exporter",
			Values:   openSearchValues,
			Verifier: verifyExporter("opensearch", "io.camunda.zeebe.exporter.opensearch.OpensearchExporter", false),
		},
		{
			Name: "Multi-region keeps the explicitly enabled OpenSearch exporter",
			Values: mergeValues(openSearchValues, map[string]string{
				"orchestration.exporters.zeebe.enabled": "true",
			}),
			Verifier: verifyExporter("opensearch", "io.camunda.zeebe.exporter.opensearch.OpensearchExporter", true),
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestLegacyZeebeExporterReplicas() {
	testCases := []testhelpers.TestCase{
		{
			Name: "ESExporterReplicasInheritIndexReplicasByDefault",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled":   "true",
				"optimize.enabled":                        "true",
				"optimize.database.elasticsearch.enabled": "true",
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
				"orchestration.exporters.zeebe.enabled":   "true",
				"optimize.enabled":                        "true",
				"optimize.database.elasticsearch.enabled": "true",
				"orchestration.index.replicas":            "3",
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
				"orchestration.exporters.zeebe.enabled":   "true",
				"optimize.enabled":                        "true",
				"optimize.database.elasticsearch.enabled": "true",
				"orchestration.index.replicas":            "3",
				"orchestration.exporters.zeebe.replicas":  "2",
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
				"orchestration.exporters.zeebe.enabled":   "true",
				"optimize.enabled":                        "true",
				"optimize.database.elasticsearch.enabled": "true",
				"orchestration.exporters.zeebe.replicas":  "0",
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
				"orchestration.exporters.zeebe.replicas": "5",
				"optimize.enabled":                       "true",
				"optimize.database.opensearch.enabled":   "true",
				"optimize.database.opensearch.url.host":  "opensearch.example.com",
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

func (s *ConfigmapTemplateTest) TestLegacyZeebeExporterIndexPrefix() {
	testCases := []testhelpers.TestCase{
		{
			Name: "ESPrefixFallsBackToOptimizeSpellingByDefault",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled":   "true",
				"optimize.enabled":                        "true",
				"optimize.database.elasticsearch.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "prefix: \"zeebe-record\"",
					"an unset orchestration.exporters.zeebe.index.prefix must fall back to optimize.database.elasticsearch.prefix")
			},
		},
		{
			Name: "ESPrefixNewKeyWinsOverOptimizeSpelling",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled":      "true",
				"orchestration.exporters.zeebe.index.prefix": "orcha-records",
				"optimize.enabled":                           "true",
				"optimize.database.elasticsearch.enabled":    "true",
				"optimize.database.elasticsearch.prefix":     "ignored-optimize-prefix",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "prefix: \"orcha-records\"",
					"orchestration.exporters.zeebe.index.prefix must take precedence")
				require.NotContains(t, output, "ignored-optimize-prefix",
					"the Optimize-side spelling must not leak into the exporter config once the new key is set")
			},
		},
		{
			// The Elasticsearch cases above cover the writer key and Optimize fallback; these are
			// their OpenSearch counterparts.
			Name: "OSPrefixDefaultsToOptimizeSpelling",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled": "true",
				"optimize.enabled":                      "true",
				"optimize.database.opensearch.enabled":  "true",
				"optimize.database.opensearch.url.host": "opensearch.example.com",
				"optimize.database.opensearch.prefix":   "optimize-os-records",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.opensearch.OpensearchExporter")
				require.Contains(t, output, "prefix: \"optimize-os-records\"",
					"an unset orchestration.exporters.zeebe.index.prefix must fall back to optimize.database.opensearch.prefix")
			},
		},
		{
			Name: "OSPrefixNewKeyWinsOverOptimizeSpelling",
			Values: map[string]string{
				"orchestration.exporters.zeebe.enabled":      "true",
				"orchestration.exporters.zeebe.index.prefix": "orcha-os-records",
				"optimize.enabled":                           "true",
				"optimize.database.opensearch.enabled":       "true",
				"optimize.database.opensearch.url.host":      "opensearch.example.com",
				"optimize.database.opensearch.prefix":        "ignored-optimize-prefix",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.opensearch.OpensearchExporter")
				require.Contains(t, output, "prefix: \"orcha-os-records\"",
					"orchestration.exporters.zeebe.index.prefix must apply to the OpenSearch exporter too")
				require.NotContains(t, output, "ignored-optimize-prefix",
					"the Optimize-side spelling must not leak into the exporter config once the new key is set")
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
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4"},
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

func (s *ConfigmapTemplateTest) TestClusterEnvironmentOverrides() {
	testCases := []testhelpers.TestCase{
		{
			Name: "Unified cluster defaults render without environment overrides",
			Values: map[string]string{
				"orchestration.profiles.broker": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "advertised-host: \"${K8S_NAME}.${K8S_SERVICE_NAME}\"")
				require.Contains(t, output, "node-id: \"${VALUES_ORCHESTRATION_NODE_ID:}\"")
				require.Contains(t, output, "command-api:")
				require.Contains(t, output, "internal-api:")
				require.Contains(t, output, "    name: camunda-platform-test-zeebe")
				require.Contains(t, output, "size: \"3\"")
				require.Contains(t, output, "replication-factor: \"3\"")
				require.Contains(t, output, "partition-count: \"3\"")
				require.Contains(t, output, "port: 26501")
				require.Contains(t, output, "port: 26502")
			},
		},
		{
			Name: "Legacy cluster environment overrides suppress unified defaults",
			Values: map[string]string{
				"orchestration.profiles.broker": "true",
				"orchestration.env[0].name":     `\{\{ printf "ZEEBE_BROKER_NETWORK_ADVERTISEDHOST" \}\}`,
				"orchestration.env[1].name":     "ZEEBE_BROKER_NETWORK_HOST",
				"orchestration.env[2].name":     "ZEEBE_BROKER_NETWORK_COMMANDAPI_PORT",
				"orchestration.env[3].name":     "ZEEBE_BROKER_NETWORK_INTERNALAPI_PORT",
				"orchestration.env[4].name":     "ZEEBE_BROKER_CLUSTER_NODEID",
				"orchestration.env[5].name":     "ZEEBE_BROKER_CLUSTER_CLUSTERNAME",
				"orchestration.env[6].name":     "ZEEBE_BROKER_CLUSTER_REPLICATIONFACTOR",
				"orchestration.env[7].name":     "ZEEBE_BROKER_CLUSTER_PARTITIONSCOUNT",
				"orchestration.env[8].name":     "ZEEBE_BROKER_CLUSTER_INITIALCONTACTPOINTS",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				require.EqualValues(t, "3", cluster["size"])
				requireNestedKeyAbsent(t, cluster, "node-id")
				requireNestedKeyAbsent(t, cluster, "name")
				requireNestedKeyAbsent(t, cluster, "replication-factor")
				requireNestedKeyAbsent(t, cluster, "partition-count")
				requireNestedKeyAbsent(t, cluster, "initial-contact-points")
				requireNestedKeyAbsent(t, cluster, "network")
			},
		},
		{
			Name: "Unified cluster environment overrides suppress unified defaults",
			Values: map[string]string{
				"orchestration.profiles.broker": "true",
				"orchestration.env[0].name":     "CAMUNDA_CLUSTER_NETWORK_ADVERTISEDHOST",
				"orchestration.env[1].name":     "CAMUNDA_CLUSTER_NETWORK_HOST",
				"orchestration.env[2].name":     "CAMUNDA_CLUSTER_NETWORK_COMMANDAPI_PORT",
				"orchestration.env[3].name":     "CAMUNDA_CLUSTER_NETWORK_INTERNALAPI_PORT",
				"orchestration.env[4].name":     "CAMUNDA_CLUSTER_NODEID",
				"orchestration.env[5].name":     "CAMUNDA_CLUSTER_NAME",
				"orchestration.env[6].name":     "CAMUNDA_CLUSTER_REPLICATIONFACTOR",
				"orchestration.env[7].name":     "CAMUNDA_CLUSTER_PARTITIONCOUNT",
				"orchestration.env[8].name":     "CAMUNDA_CLUSTER_INITIALCONTACTPOINTS",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				require.EqualValues(t, "3", cluster["size"])
				requireNestedKeyAbsent(t, cluster, "node-id")
				requireNestedKeyAbsent(t, cluster, "name")
				requireNestedKeyAbsent(t, cluster, "replication-factor")
				requireNestedKeyAbsent(t, cluster, "partition-count")
				requireNestedKeyAbsent(t, cluster, "initial-contact-points")
				requireNestedKeyAbsent(t, cluster, "network")
			},
		},
		{
			Name: "Imported legacy cluster configuration suppresses matching unified defaults",
			Values: map[string]string{
				"orchestration.profiles.broker":                    "true",
				"orchestration.extraConfiguration[0].file":         "cluster.yaml",
				"orchestration.extraConfiguration[0].content":      "zeebe:\n  broker:\n    cluster:\n      clusterName: imported\n    network:\n      advertisedHost: imported.example.com\n",
				"orchestration.extraConfiguration[1].file":         "mounted-only.yaml",
				"orchestration.extraConfiguration[1].springImport": "false",
				"orchestration.extraConfiguration[1].content":      "zeebe:\n  broker:\n    cluster:\n      clusterSize: 9\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				require.NotContains(t, cluster, "name")
				require.EqualValues(t, "3", cluster["size"])
				network, ok := cluster["network"].(map[string]any)
				require.True(t, ok)
				require.NotContains(t, network, "advertised-host")
				require.Contains(t, network, "host")
			},
		},
		{
			Name: "Imported properties cluster configuration suppresses matching unified defaults",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.properties",
				"orchestration.extraConfiguration[0].content": "zeebe.broker.cluster.clusterName=imported\nzeebe.broker.network.advertisedHost=imported.example.com\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				require.NotContains(t, cluster, "name")
				network, ok := cluster["network"].(map[string]any)
				require.True(t, ok)
				require.NotContains(t, network, "advertised-host")
			},
		},
		{
			Name: "Imported nested kebab cluster configuration suppresses matching unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.yaml",
				"orchestration.extraConfiguration[0].content": "zeebe:\n  broker:\n    cluster:\n      cluster-name: imported\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				requireNestedKeyAbsent(t, cluster, "name")
			},
		},
		{
			Name: "Imported dotted kebab cluster configuration suppresses matching unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.yaml",
				"orchestration.extraConfiguration[0].content": "zeebe.broker.cluster.cluster-name: imported\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				requireNestedKeyAbsent(t, cluster, "name")
			},
		},
		{
			Name: "Imported kebab properties cluster configuration suppresses matching unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.properties",
				"orchestration.extraConfiguration[0].content": "zeebe.broker.cluster.cluster-name=imported\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				requireNestedKeyAbsent(t, cluster, "name")
			},
		},
		{
			Name: "Imported nested legacy partitions-count suppresses matching unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.yaml",
				"orchestration.extraConfiguration[0].content": "zeebe:\n  broker:\n    cluster:\n      partitions-count: 9\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				requireNestedKeyAbsent(t, cluster, "partition-count")
			},
		},
		{
			Name: "Imported dotted legacy partitions-count suppresses matching unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.yaml",
				"orchestration.extraConfiguration[0].content": "zeebe.broker.cluster.partitions-count: 9\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				requireNestedKeyAbsent(t, cluster, "partition-count")
			},
		},
		{
			Name: "Imported properties legacy partitions-count suppresses matching unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.properties",
				"orchestration.extraConfiguration[0].content": "zeebe.broker.cluster.partitions-count=9\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				requireNestedKeyAbsent(t, cluster, "partition-count")
			},
		},
		{
			Name: "Imported spaced kebab properties cluster configuration suppresses matching unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.properties",
				"orchestration.extraConfiguration[0].content": "zeebe.broker.cluster.cluster-name = imported\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				requireNestedKeyAbsent(t, cluster, "name")
			},
		},
		{
			Name: "Imported similarly prefixed property keeps the unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.properties",
				"orchestration.extraConfiguration[0].content": "zeebe.broker.cluster.clusterNameExtra=imported\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				require.Equal(t, "camunda-platform-test-zeebe", cluster["name"])
			},
		},
		{
			Name: "Declared envFrom cluster variable suppresses matching unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":              "true",
				"orchestration.envFrom[0].configMapRef.name": "cluster-environment",
				"orchestration.envFromProvides[0]":           "ZEEBE_BROKER_NETWORK_ADVERTISEDHOST",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				network, ok := cluster["network"].(map[string]any)
				require.True(t, ok)
				requireNestedKeyAbsent(t, network, "advertised-host")
				require.Contains(t, network, "host")
			},
		},
		{
			Name: "Declared envFrom cluster variable without a source keeps the unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":    "true",
				"orchestration.envFromProvides[0]": "ZEEBE_BROKER_NETWORK_ADVERTISEDHOST",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				network, ok := cluster["network"].(map[string]any)
				require.True(t, ok)
				require.Contains(t, network, "advertised-host")
			},
		},
		{
			Name: "Imported later YAML document suppresses matching unified default",
			Values: map[string]string{
				"orchestration.profiles.broker":               "true",
				"orchestration.extraConfiguration[0].file":    "cluster.yaml",
				"orchestration.extraConfiguration[0].content": "unrelated: true\n---\ncamunda.cluster.partition-count: 9\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				cluster := requireApplicationCluster(t, output)
				requireNestedKeyAbsent(t, cluster, "partition-count")
				require.Contains(t, cluster, "size")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestNumberedModeConfigurationCompatibility() {
	testCases := []testhelpers.TestCase{
		{
			Name: "DefaultModeUsesPlainNodeIDAndSingleRegionAdvertisedHost",
			Values: map[string]string{
				"orchestration.profiles.broker": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "${K8S_NAME##*-} * 1 + 0")
				require.Contains(t, output, "node-id: \"${VALUES_ORCHESTRATION_NODE_ID:}\"")
				require.Contains(t, output, "advertised-host: \"${K8S_NAME}.${K8S_SERVICE_NAME}\"")
				require.NotContains(t, output, "CAMUNDA_CLUSTER_ZONE")
				require.NotContains(t, output, "scheme: ZONE_AWARE")
			},
		},
		{
			Name: "ExplicitNumberedModeUsesPlainNodeIDAndMultiRegionAdvertisedHost",
			Values: map[string]string{
				"orchestration.partitioning.scheme": "round-robin",
				"global.multiregion.regions":        "2",
				"global.multiregion.regionId":       "1",
				"orchestration.profiles.broker":     "true",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "${K8S_NAME##*-} * 2 + 1")
				require.Contains(t, output, "node-id: \"${VALUES_ORCHESTRATION_NODE_ID:}\"")
				require.Contains(t, output, "advertised-host: \"${K8S_NAME}.${K8S_SERVICE_NAME}.${K8S_NAMESPACE}.svc\"")
				require.NotContains(t, output, "CAMUNDA_CLUSTER_ZONE")
				require.NotContains(t, output, "scheme: ZONE_AWARE")
			},
		},
		{
			// The round-robin behaviour above is driven through the deprecated
			// global.multiregion block. This covers the same ground through the
			// orchestration.partitioning block, so a regression that ignores its
			// regions/regionId is caught rather than passing on a render check.
			Name: "RoundRobinViaPartitioningBlockDrivesNodeIDAndSizing",
			Values: map[string]string{
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "1",
				"orchestration.profiles.broker":            "true",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=6"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				// node id is derived from the block, not from global.multiregion
				require.Contains(t, output, "${K8S_NAME##*-} * 2 + 1")
				require.Contains(t, output, "node-id: \"${VALUES_ORCHESTRATION_NODE_ID:}\"")
				// cluster-wide sizing is the values key, untouched by round-robin
				require.Contains(t, output, "size: \"6\"")
				// cross-region advertised host, not the single-region short form
				require.Contains(t, output, "advertised-host: \"${K8S_NAME}.${K8S_SERVICE_NAME}.${K8S_NAMESPACE}.svc\"")
				// more than one failure domain, so the chart refuses to guess the bootstrap list
				require.NotContains(t, output, "initial-contact-points:")
				require.Contains(t, output, "Multi-region deployments: initial-contact-points must be provided manually")
				// round-robin is the engine default and is not rendered
				require.NotContains(t, output, "scheme: ZONE_AWARE")
				require.NotContains(t, output, "CAMUNDA_CLUSTER_ZONE")
			},
		},
		{
			Name: "NumberedCustomConfigurationRemainsAuthoritative",
			Values: map[string]string{
				"orchestration.partitioning.scheme": "round-robin",
				"orchestration.configuration":       "camunda:\n  cluster:\n    partition-count: 7\n",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "partition-count: 7")
				require.NotContains(t, output, "partition-count: \"3\"")
				require.Contains(t, output, "${K8S_NAME##*-} * 1 + 0")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestZonedConfiguration() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestApplicationYamlShouldContainZoneAwareConfiguration",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.partitioning.zones[1].name":             "region-b",
				"orchestration.partitioning.zones[1].numberOfBrokers":  "3",
				"orchestration.partitioning.zones[1].numberOfReplicas": "3",
				"orchestration.partitioning.zones[1].priority":         "50",
				"orchestration.profiles.broker":                        "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "size: \"5\"")
				require.Contains(t, output, "replication-factor: \"5\"")
				require.Contains(t, output, "scheme: ZONE_AWARE")
				require.Contains(t, output, "name: \"region-a\"")
				require.Contains(t, output, "name: \"region-b\"")
				require.Contains(t, output, "VALUES_ORCHESTRATION_NODE_ID:-${K8S_NAME##*-}")
				require.Contains(t, output, "node-id: \"${VALUES_ORCHESTRATION_NODE_ID:}\"")
				require.NotContains(t, output, "initial-contact-points:")
			},
		},
		{
			Name: "TestZonedNodeIdIsTheIndexInsideTheZone",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-b",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.partitioning.zones[1].name":             "region-b",
				"orchestration.partitioning.zones[1].numberOfBrokers":  "3",
				"orchestration.partitioning.zones[1].numberOfReplicas": "3",
				"orchestration.partitioning.zones[1].priority":         "50",
				"orchestration.profiles.broker":                        "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				// Brokers are addressed as "<zone>_<node-id>", so region-b's three
				// Pods are region-b_0, region-b_1 and region-b_2 whatever region-a
				// declares before it. No cluster-wide offset applies.
				require.Contains(t, output, "VALUES_ORCHESTRATION_NODE_ID:-${K8S_NAME##*-}")
				require.NotContains(t, output, "${K8S_NAME##*-} +")
				require.NotContains(t, output, "${K8S_NAME##*-} *")
				require.Contains(t, output, "node-id: \"${VALUES_ORCHESTRATION_NODE_ID:}\"")
				require.Contains(t, output, "size: \"5\"")
			},
		},
		{
			Name: "TestSingleZoneStillRendersItsInitialContactPoints",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.profiles.broker":                        "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				// One zone is one cluster behind one headless Service, so the
				// chart can address every broker itself, exactly as it does for a
				// single-region deployment. Only a cluster spread over more than
				// one zone needs the list handed to it from outside.
				require.Contains(t, output, "initial-contact-points:")
				require.Contains(t, output, "camunda-platform-test-zeebe-region-a-0.camunda-platform-test-zeebe-region-a:26502")
				require.Contains(t, output, "camunda-platform-test-zeebe-region-a-1.camunda-platform-test-zeebe-region-a:26502")
				// Two brokers, so two contact points. The count comes from the zone
				// list, not from `orchestration.clusterSize`, which is still on its
				// default of three and would have produced a third.
				require.NotContains(t, output, "camunda-platform-test-zeebe-region-a-2.camunda-platform-test-zeebe-region-a:26502")
				require.Contains(t, output, "size: \"2\"")
			},
		},
		{
			Name: "TestZonedModeDoesNotEnableLegacyElasticsearchExporter",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                             "zone-aware",
				"orchestration.partitioning.zone":                               "region-a",
				"orchestration.partitioning.zones[0].name":                      "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":           "2",
				"orchestration.partitioning.zones[0].numberOfReplicas":          "2",
				"orchestration.partitioning.zones[0].priority":                  "100",
				"orchestration.partitioning.zones[1].name":                      "region-b",
				"orchestration.partitioning.zones[1].numberOfBrokers":           "2",
				"orchestration.partitioning.zones[1].numberOfReplicas":          "1",
				"orchestration.partitioning.zones[1].priority":                  "50",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                        "true",
				"optimize.database.elasticsearch.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter")
			},
		},
		{
			Name: "TestZonedModeDoesNotEnableLegacyOpenSearchExporter",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                             "zone-aware",
				"orchestration.partitioning.zone":                               "region-a",
				"orchestration.partitioning.zones[0].name":                      "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":           "2",
				"orchestration.partitioning.zones[0].numberOfReplicas":          "2",
				"orchestration.partitioning.zones[0].priority":                  "100",
				"orchestration.partitioning.zones[1].name":                      "region-b",
				"orchestration.partitioning.zones[1].numberOfBrokers":           "2",
				"orchestration.partitioning.zones[1].numberOfReplicas":          "1",
				"orchestration.partitioning.zones[1].priority":                  "50",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                     "true",
				"optimize.database.opensearch.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "io.camunda.zeebe.exporter.opensearch.OpensearchExporter")
			},
		},
		{
			// A single zone is one cluster, like a single region: it skews leaders
			// inside a region rather than spreading across them, so it keeps the
			// exporter that a genuinely spread cluster has to give up.
			Name: "TestSingleZoneZonedModeKeepsTheElasticsearchExporter",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                             "zone-aware",
				"orchestration.partitioning.zone":                               "region-a",
				"orchestration.partitioning.zones[0].name":                      "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":           "2",
				"orchestration.partitioning.zones[0].numberOfReplicas":          "2",
				"orchestration.partitioning.zones[0].priority":                  "100",
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                        "true",
				"optimize.database.elasticsearch.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter")
			},
		},
		{
			// Control for the two cases above: same inputs, numbered mode. Without it
			// they pass whether or not the zoned guard exists, since the exporter is
			// also absent when Optimize does not ask for that database.
			Name: "TestNumberedSingleRegionStillEnablesTheElasticsearchExporter",
			Values: map[string]string{
				"orchestration.exporters.rdbms.enabled":                         "true",
				"orchestration.data.secondaryStorage.rdbms.url":                 "jdbc:postgresql://localhost:5432/camunda",
				"orchestration.data.secondaryStorage.rdbms.username":            "camunda",
				"orchestration.data.secondaryStorage.rdbms.secret.inlineSecret": "my-password",
				"optimize.enabled":                        "true",
				"optimize.database.elasticsearch.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "io.camunda.zeebe.exporter.ElasticsearchExporter")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestZonedModeRejectsNumberedRegionSettings() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestZonedModeRejectsNumberedRegions",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "3",
				"orchestration.partitioning.zones[0].numberOfReplicas": "3",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.partitioning.numberOfZones":             "2",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.numberOfZones and orchestration.partitioning.zoneIndex cannot be used with the zone-aware scheme",
			},
		},
		{
			Name:                    "TestZonedModeRejectsAClusterSizeItDerives",
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=6"},
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.partitioning.zones[1].name":             "region-b",
				"orchestration.partitioning.zones[1].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[1].numberOfReplicas": "1",
				"orchestration.partitioning.zones[1].priority":         "50",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.clusterSize is 6 but orchestration.partitioning.zones sums to 4 brokers",
			},
		},
		{
			Name:                    "TestZonedModeRejectsAReplicationFactorItDerives",
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.replicationFactor=4"},
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.replicationFactor is 4 but orchestration.partitioning.zones sums to 2 replicas",
			},
		},
		{
			Name: "TestZonesWithoutZonedModeAreRejected",
			Values: map[string]string{
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "require orchestration.partitioning.scheme=zone-aware",
			},
		},
		{
			Name: "TestZonedModeRejectsDuplicateZoneNames",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "1",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.partitioning.zones[1].name":             "region-a",
				"orchestration.partitioning.zones[1].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[1].numberOfReplicas": "1",
				"orchestration.partitioning.zones[1].priority":         "50",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "declares \"region-a\" twice",
			},
		},
		{
			Name: "TestZonedModeRejectsMoreReplicasThanBrokers",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "1",
				"orchestration.partitioning.zones[0].numberOfReplicas": "3",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "asks for 3 replicas on 1 brokers",
			},
		},
		{
			Name: "TestZonedModeRejectsZeroPriority",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "1",
				"orchestration.partitioning.zones[0].numberOfReplicas": "1",
				"orchestration.partitioning.zones[0].priority":         "0",
				"orchestration.profiles.broker":                        "true",
			},
			Verifier: func(t *testing.T, _ string, err error) {
				s.Require().ErrorContains(err, "/orchestration/partitioning/zones/0/priority': minimum: got 0, want 1")
			},
		},
		{
			Name: "TestZonedModeRejectsAnUndeclaredZone",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-c",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.zone \"region-c\" is not declared in orchestration.partitioning.zones",
			},
		},
		{
			Name: "TestZonedModeRejectsAnEmptyZone",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.zone must name the zone this release is deployed to",
			},
		},
		{
			Name: "TestZonedModeRejectsZeroRegions",
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.numberOfZones":             "0",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.numberOfZones is 0; a cluster spans at least one zone",
			},
		},
		{
			Name:                    "TestZonedModeRejectsZeroRegionsWrittenAsAString",
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.partitioning.numberOfZones=0"},
			Values: map[string]string{
				"orchestration.partitioning.scheme":                    "zone-aware",
				"orchestration.partitioning.zone":                      "region-a",
				"orchestration.partitioning.zones[0].name":             "region-a",
				"orchestration.partitioning.zones[0].numberOfBrokers":  "2",
				"orchestration.partitioning.zones[0].numberOfReplicas": "2",
				"orchestration.partitioning.zones[0].priority":         "100",
				"orchestration.profiles.broker":                        "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.numberOfZones is 0; a cluster spans at least one zone",
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestRenamedRegionKeysAreRejectedWithoutSchemaValidation() {
	testCases := []testhelpers.TestCase{
		{
			Name:                    "TestRegionsIsRejected",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values: map[string]string{
				"orchestration.partitioning.regions": "2",
				"orchestration.profiles.broker":      "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.regions was renamed to orchestration.partitioning.numberOfZones",
			},
		},
		{
			Name:                    "TestRegionIdIsRejected",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values: map[string]string{
				"orchestration.partitioning.regionId": "1",
				"orchestration.profiles.broker":       "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.regionId was renamed to orchestration.partitioning.zoneIndex",
			},
		},
		{
			Name:                    "TestDeprecatedGlobalBlockKeepsItsSpelling",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation", "--set-string", "orchestration.clusterSize=4"},
			Values: map[string]string{
				"global.multiregion.regions":    "2",
				"global.multiregion.regionId":   "1",
				"orchestration.profiles.broker": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "* 2 + 1]")
			},
		},
		{
			Name:                    "TestNumberOfZonesIsRejectedUnderTheDeprecatedBlock",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values: map[string]string{
				"global.multiregion.numberOfZones": "2",
				"orchestration.profiles.broker":    "true",
			},
			Expected: map[string]string{
				"ERROR": "global.multiregion.numberOfZones does not exist; the deprecated block spells it global.multiregion.regions",
			},
		},
		{
			Name:                    "TestZoneIndexIsRejectedUnderTheDeprecatedBlock",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values: map[string]string{
				"global.multiregion.zoneIndex":  "1",
				"orchestration.profiles.broker": "true",
			},
			Expected: map[string]string{
				"ERROR": "global.multiregion.zoneIndex does not exist; the deprecated block spells it global.multiregion.regionId",
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestRoundRobinRejectsInconsistentNumbering() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestRoundRobinRejectsARegionIdAtTheRegionCount",
			Values: map[string]string{
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "2",
				"orchestration.profiles.broker":            "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.zoneIndex is 2 but orchestration.partitioning.numberOfZones is 2; zoneIndex addresses this zone and must be between 0 and 1",
			},
		},
		{
			Name: "TestRoundRobinRejectsANegativeRegionId",
			Values: map[string]string{
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "-1",
				"orchestration.profiles.broker":            "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.zoneIndex is -1 but orchestration.partitioning.numberOfZones is 2",
			},
		},
		{
			Name: "TestRoundRobinRejectsANegativeRegionCount",
			Values: map[string]string{
				"orchestration.partitioning.numberOfZones": "-2",
				"orchestration.profiles.broker":            "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.numberOfZones is -2; a cluster spans at least one zone",
			},
		},
		{
			Name: "TestRoundRobinRejectsZeroRegions",
			Values: map[string]string{
				"orchestration.partitioning.numberOfZones": "0",
				"orchestration.profiles.broker":            "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.numberOfZones is 0; a cluster spans at least one zone",
			},
		},
		{
			Name: "TestDeprecatedZeroRegionsIsGuardedUnderItsOwnKey",
			Values: map[string]string{
				"global.multiregion.regions":    "0",
				"orchestration.profiles.broker": "true",
			},
			Expected: map[string]string{
				"ERROR": "global.multiregion.regions is 0; a cluster spans at least one zone",
			},
		},
		{
			Name: "TestDeprecatedNumberingIsGuardedUnderItsOwnKey",
			Values: map[string]string{
				"global.multiregion.regions":    "2",
				"global.multiregion.regionId":   "5",
				"orchestration.profiles.broker": "true",
			},
			Expected: map[string]string{
				"ERROR": "global.multiregion.regionId is 5 but global.multiregion.regions is 2",
			},
		},
		{
			Name: "TestRoundRobinRejectsAClusterSizeTheZonesDoNotDivide",
			Values: map[string]string{
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
				"orchestration.profiles.broker":            "true",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=5"},
			Expected: map[string]string{
				"ERROR": "orchestration.clusterSize is 5 but orchestration.partitioning.numberOfZones is 2, so the zones deploy 4 brokers while every broker expects 5",
			},
		},
		{
			Name: "TestDeprecatedClusterSizeIsGuardedUnderItsOwnKey",
			Values: map[string]string{
				"global.multiregion.regions":    "2",
				"orchestration.profiles.broker": "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.clusterSize is 3 but global.multiregion.regions is 2, so the zones deploy 2 brokers while every broker expects 3",
			},
		},
		{
			Name: "TestRoundRobinAcceptsTheLastRegion",
			Values: map[string]string{
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "1",
				"orchestration.profiles.broker":            "true",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "* 2 + 1]")
			},
		},
		{
			Name:                    "TestRoundRobinRejectsZeroRegionsWrittenAsAString",
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.partitioning.numberOfZones=0"},
			Values: map[string]string{
				"orchestration.profiles.broker": "true",
			},
			Expected: map[string]string{
				"ERROR": "orchestration.partitioning.numberOfZones is 0; a cluster spans at least one zone",
			},
		},
		{
			Name:                    "TestDeprecatedZeroRegionsWrittenAsAStringIsGuarded",
			RenderTemplateExtraArgs: []string{"--set-string", "global.multiregion.regions=0"},
			Values: map[string]string{
				"orchestration.profiles.broker": "true",
			},
			Expected: map[string]string{
				"ERROR": "global.multiregion.regions is 0; a cluster spans at least one zone",
			},
		},
		{
			Name: "TestInertDeprecatedRegionCountDoesNotFailAnOrchestrationDrivenRender",
			Values: map[string]string{
				"orchestration.partitioning.numberOfZones": "3",
				"orchestration.partitioning.zoneIndex":     "1",
				"global.multiregion.regions":               "0",
				"orchestration.profiles.broker":            "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "* 3 + 1]")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestBundledOperateTasklistZeebeClientTLS() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestPlaintextByDefault",
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, 2, strings.Count(output, "secure: false"),
					"both bundled Operate and Tasklist zeebe blocks must declare plaintext explicitly")
				require.NotContains(t, output, "secure: true")
				require.NotContains(t, output, "certificatePath:")
			},
		},
		{
			Name: "TestSecureWhenGrpcTLSEnabled",
			Values: map[string]string{
				"global.tls.orchestration.grpc.enabled":                    "true",
				"global.tls.orchestration.grpc.cert.secret.existingSecret": "grpc-pem",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, 2, strings.Count(output, "secure: true"))
				require.NotContains(t, output, "secure: false")
			},
		},
		{
			Name: "TestCertificatePathFromCaBundleWhenSecure",
			Values: map[string]string{
				"global.tls.orchestration.grpc.enabled":                    "true",
				"global.tls.orchestration.grpc.cert.secret.existingSecret": "grpc-pem",
				"global.tls.caBundle.secret.existingSecret":                "my-ca",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, 2, strings.Count(output, "certificatePath: /etc/camunda/tls/ca.crt"))
			},
		},
		{
			Name: "TestCertificatePathOmittedWithoutCaBundle",
			Values: map[string]string{
				"global.tls.orchestration.grpc.enabled":                    "true",
				"global.tls.orchestration.grpc.cert.secret.existingSecret": "grpc-pem",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "certificatePath:",
					"the client rejects an EMPTY caCertificatePath; absent means JVM default truststore")
			},
		},
		{
			Name: "TestCertificatePathOmittedWhenPlaintext",
			Values: map[string]string{
				"global.tls.caBundle.secret.existingSecret": "my-ca",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "certificatePath:")
			},
		},
		{
			Name:        "TestSecureWhenGrpcTLSEnabledViaOrchestrationEnv",
			ValuesFiles: []string{filepath.Join(s.chartPath, "test/unit/orchestration/testdata/values-orchestration-grpc-tls-env-only.yaml")},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, 2, strings.Count(output, "secure: true"),
					"an orchestration.env toggle must drive the bundled clients too")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestCamundaExporterHonorsAutoconfigureFromExtraConfiguration() {
	testCases := []testhelpers.TestCase{
		{
			Name:        "TestDisabledViaExtraConfigurationSuppressesBlock",
			ValuesFiles: []string{filepath.Join(s.chartPath, "test/unit/orchestration/testdata/values-camunda-exporter-disable-via-extraconfig.yaml")},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "autoconfigure-camunda-exporter: false")
				require.NotContains(t, output, "camundaexporter:")
			},
		},
		{
			Name:        "TestNonImportedOverrideIgnoredSoDefaultKeepsBlock",
			ValuesFiles: []string{filepath.Join(s.chartPath, "test/unit/orchestration/testdata/values-camunda-exporter-disable-via-extraconfig-noimport.yaml")},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "autoconfigure-camunda-exporter: true")
				require.NotContains(t, output, "camundaexporter:")
			},
		},
		{
			Name:        "TestScalarIntermediateDoesNotAbortRender",
			ValuesFiles: []string{filepath.Join(s.chartPath, "test/unit/orchestration/testdata/values-camunda-exporter-scalar-intermediate.yaml")},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "autoconfigure-camunda-exporter: true")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigmapTemplateTest) TestUnifiedExporterClassNameMirrorsLegacyExporter() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestElasticsearchExporterClassNameRenderedInUnifiedConfig",
			Values: map[string]string{
				"optimize.enabled":                        "true",
				"optimize.database.elasticsearch.enabled": "true",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.exporters.elasticsearch.className":         "io.camunda.zeebe.exporter.ElasticsearchExporter",
				"configmapApplication.zeebe.broker.exporters.elasticsearch.className":         "io.camunda.zeebe.exporter.ElasticsearchExporter",
				"configmapApplication.zeebe.broker.exporters.elasticsearch.args.index.prefix": "zeebe-record",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				var app map[string]any
				require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &app))
				exporters := app["camunda"].(map[string]any)["data"].(map[string]any)["exporters"].(map[string]any)
				require.Equal(t, map[string]any{"className": "io.camunda.zeebe.exporter.ElasticsearchExporter"}, exporters["elasticsearch"])
				require.NotContains(t, exporters, "opensearch")
			},
		},
		{
			Name: "TestOpenSearchExporterClassNameRenderedInUnifiedConfig",
			Values: map[string]string{
				"optimize.enabled":                                   "true",
				"optimize.database.elasticsearch.enabled":            "false",
				"optimize.database.opensearch.enabled":               "true",
				"optimize.database.opensearch.url.host":              "opensearch.example.com",
				"orchestration.data.secondaryStorage.type":           "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url": "https://opensearch.example.com:443",
			},
			Expected: map[string]string{
				"configmapApplication.camunda.data.exporters.opensearch.className": "io.camunda.zeebe.exporter.opensearch.OpensearchExporter",
				"configmapApplication.zeebe.broker.exporters.opensearch.className": "io.camunda.zeebe.exporter.opensearch.OpensearchExporter",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				var app map[string]any
				require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &app))
				exporters := app["camunda"].(map[string]any)["data"].(map[string]any)["exporters"].(map[string]any)
				require.Equal(t, map[string]any{"className": "io.camunda.zeebe.exporter.opensearch.OpensearchExporter"}, exporters["opensearch"])
				require.NotContains(t, exporters, "elasticsearch")
			},
		},
		{
			Name:   "TestUnifiedExportersAbsentWithoutLegacyExporter",
			Values: map[string]string{},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				var app map[string]any
				require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &app))
				require.NotContains(t, app["camunda"].(map[string]any)["data"].(map[string]any), "exporters")
				require.NotContains(t, app["zeebe"].(map[string]any)["broker"].(map[string]any), "exporters")
			},
		},
	}

	testhelpers.RunTestCases(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}
