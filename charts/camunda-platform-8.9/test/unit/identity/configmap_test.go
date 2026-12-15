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

package identity

import (
	"camunda-platform/test/unit/testhelpers"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
)

type configMapSpringTemplateTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestSpringConfigMapTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &configMapSpringTemplateTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/identity/configmap.yaml"},
	})
}

func (s *configMapSpringTemplateTest) TestDifferentValuesInputs() {
	testCases := []testhelpers.TestCase{
		{
			Name:                 "TestContainerShouldAddContextPath",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":     "true",
				"identity.fullURL":     "https://mydomain.com/identity",
				"identity.contextPath": "/identity",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)

				e := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
				if e != nil {
					s.Fail("Failed to unmarshal yaml. error=", e)
				}

				// then
				s.Require().Equal("https://mydomain.com/identity", configmapApplication.Identity.Url)
				s.Require().Equal("/identity", configmapApplication.Server.Servlet.ContextPath)
			},
		}, {
			Name: "TestConfigMapBuiltinDatabaseEnabled",
			Values: map[string]string{
				"identity.enabled":              "true",
				"identity.multitenancy.enabled": "true",
				"identityPostgresql.enabled":    "true",
				// Multi-Tenancy requires Identity auth, as values.yaml
				// documents and the constraint in constraints.tpl now
				// correctly enforces. This case rendered without it only
				// while $identityAuthEnabled was computed with `or`.
				"global.identity.auth.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)

				e := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
				if e != nil {
					s.Fail("Failed to unmarshal yaml. error=", e)
				}

				// then
				s.NotEmpty(configmap.Data)

				s.Require().Equal("true", configmapApplication.Identity.Flags.MultiTenancy)
				s.Require().Equal("jdbc:postgresql://camunda-platform-test-identity-postgresql:5432/identity", configmapApplication.Spring.DataSource.Url)
				s.Require().Equal("identity", configmapApplication.Spring.DataSource.Username)
			},
		}, {
			Name: "TestConfigMapGlobalMultitenancySetsIdentityFlag",
			Values: map[string]string{
				"global.multitenancy.enabled":  "true",
				"identityPostgresql.enabled":   "true",
				"identity.enabled":             "true",
				"global.identity.auth.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)

				e := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
				if e != nil {
					s.Fail("Failed to unmarshal yaml. error=", e)
				}

				// then
				s.NotEmpty(configmap.Data)

				s.Require().Equal("true", configmapApplication.Identity.Flags.MultiTenancy)
			},
		}, {
			Name: "TestConfigMapExternalDatabaseEnabled",
			Values: map[string]string{
				"identity.enabled":                   "true",
				"global.identity.auth.enabled":       "true",
				"identity.multitenancy.enabled":      "true",
				"identityPostgresql.enabled":         "false",
				"identity.externalDatabase.enabled":  "true",
				"identity.externalDatabase.host":     "my-database-host",
				"identity.externalDatabase.port":     "2345",
				"identity.externalDatabase.database": "my-database-name",
				"identity.externalDatabase.username": "my-database-username",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)

				e := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
				if e != nil {
					s.Fail("Failed to unmarshal yaml. error=", e)
				}

				// then
				s.NotEmpty(configmap.Data)

				s.Require().Equal("true", configmapApplication.Identity.Flags.MultiTenancy)
				s.Require().Equal("jdbc:postgresql://my-database-host:2345/my-database-name", configmapApplication.Spring.DataSource.Url)
				s.Require().Equal("my-database-username", configmapApplication.Spring.DataSource.Username)
			},
		}, {
			Name: "TestConfigMapAuthIssuerBackendUrlWhenExplicitlyDefined",
			Values: map[string]string{
				"identityKeycloak.enabled":              "false",
				"identity.enabled":                      "true",
				"global.identity.auth.enabled":          "false",
				"global.identity.auth.issuerBackendUrl": "https://example.com/",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)

				e := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
				if e != nil {
					s.Fail("Failed to unmarshal yaml. error=", e)
				}

				// then
				s.NotEmpty(configmap.Data)

				s.Require().Equal("https://example.com/", configmapApplication.Identity.AuthProvider.BackendUrl)
			},
		}, {
			Name: "TestConfigMapAuthIssuerBackendUrlIsTemplated",
			Values: map[string]string{
				"identityKeycloak.enabled":              "false",
				"identity.enabled":                      "true",
				"global.identity.auth.enabled":          "false",
				"global.identity.auth.type":             "generic",
				"global.identity.auth.issuerBackendUrl": "https://{{ .Release.Name }}.example.com/",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)

				e := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
				if e != nil {
					s.Fail("Failed to unmarshal yaml. error=", e)
				}

				// then
				s.NotEmpty(configmap.Data)

				s.Require().Equal("https://camunda-platform-test.example.com/", configmapApplication.Identity.AuthProvider.BackendUrl)
			},
		}, {
			Name: "TestConfigMapAuthIssuerBackendUrlWhenKeycloakUrlDefined",
			Values: map[string]string{
				"identity.enabled":                      "true",
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.host":     "keycloak.com",
				"global.identity.keycloak.url.port":     "443",
				"global.identity.keycloak.contextPath":  "/auth/",
				"global.identity.keycloak.realm":        "camunda-platform",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)

				e := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
				if e != nil {
					s.Fail("Failed to unmarshal yaml. error=", e)
				}

				// then
				s.NotEmpty(configmap.Data)

				s.Require().Equal("https://keycloak.com:443/auth/camunda-platform", configmapApplication.Identity.AuthProvider.BackendUrl)
			},
		}, {
			Name: "TestConfigMapAuthIssuerBackendUrlNoDoubleSlashWhenContextPathIsRoot",
			Values: map[string]string{
				"identity.enabled":                      "true",
				"identityKeycloak.enabled":              "false",
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.host":     "keycloak.example.com",
				"global.identity.keycloak.url.port":     "443",
				"global.identity.keycloak.contextPath":  "/",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)

				e := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
				if e != nil {
					s.Fail("Failed to unmarshal yaml. error=", e)
				}

				// then
				s.NotEmpty(configmap.Data)

				s.Require().Equal("https://keycloak.example.com:443/realms/camunda-platform", configmapApplication.Identity.AuthProvider.BackendUrl)
			},
		}, {
			Name: "TestConfigMapAuthIssuerBackendUrlWithTemplatedKeycloakHost",
			Values: map[string]string{
				"identity.enabled":                      "true",
				"identityKeycloak.enabled":              "false",
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.host":     "keycloak.{{ .Release.Namespace }}.svc.cluster.local",
				"global.identity.keycloak.url.port":     "443",
				"global.identity.keycloak.contextPath":  "/auth/",
				"global.identity.keycloak.realm":        "camunda-platform",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)

				e := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
				if e != nil {
					s.Fail("Failed to unmarshal yaml. error=", e)
				}

				// then
				s.NotEmpty(configmap.Data)

				// Verify the full BackendUrl including the rendered namespace
				expectedBackendURL := "https://keycloak." + s.namespace + ".svc.cluster.local:443/auth/camunda-platform"
				s.Require().Equal(expectedBackendURL, configmapApplication.Identity.AuthProvider.BackendUrl)
			},
		}, {
			Name:                 "TestKeycloakAdminUserDefault",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":             "true",
				"global.identity.auth.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]
				// Default admin user should fall through to identityKeycloak.auth.adminUser = "admin"
				s.Require().Contains(applicationYaml, "user: \"admin\"")
			},
		}, {
			Name:                 "TestKeycloakAdminUserCustom",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                             "true",
				"identityKeycloak.enabled":                     "false",
				"global.identity.auth.enabled":                 "true",
				"global.identity.keycloak.url.protocol":        "https",
				"global.identity.keycloak.url.host":            "keycloak.example.com",
				"global.identity.keycloak.url.port":            "8443",
				"global.identity.keycloak.auth.adminUser":      "customAdmin",
				"global.identity.keycloak.auth.existingSecret": "some-secret",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]
				s.Require().Contains(applicationYaml, "user: \"customAdmin\"")
			},
		},
		// Hybrid Auth Tests - verify OIDC client config is only included for components using OIDC auth
		{
			Name:                 "TestBasicAuthExcludesOidcConfig",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                      "true",
				"global.identity.auth.enabled":          "true",
				"global.security.authentication.method": "basic",
				"connectors.enabled":                    "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				// then - verify neither connectors nor orchestration OIDC config is present when using global basic auth
				s.Require().NotContains(applicationYaml, "VALUES_KEYCLOAK_INIT_CONNECTORS_SECRET",
					"Connectors OIDC secret should not be present when using basic auth")
				s.Require().NotContains(applicationYaml, "VALUES_KEYCLOAK_INIT_ORCHESTRATION_SECRET",
					"Orchestration OIDC secret should not be present when using basic auth")
			},
		}, {
			Name:                 "TestGlobalOidcAuthIncludesBothOidcConfigs",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                      "true",
				"global.identity.auth.enabled":          "true",
				"global.security.authentication.method": "oidc",
				"connectors.enabled":                    "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				// then - verify both connectors and orchestration OIDC config IS present when using global OIDC auth
				s.Require().Contains(applicationYaml, "VALUES_KEYCLOAK_INIT_CONNECTORS_SECRET",
					"Connectors OIDC secret should be present when using OIDC auth")
				s.Require().Contains(applicationYaml, "VALUES_KEYCLOAK_INIT_ORCHESTRATION_SECRET",
					"Orchestration OIDC secret should be present when using OIDC auth")
			},
		}, {
			Name:                 "TestHybridAuthConnectorsBasicOrchestrationOidc",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                          "true",
				"global.identity.auth.enabled":              "true",
				"global.security.authentication.method":     "oidc",
				"connectors.security.authentication.method": "basic",
				"connectors.enabled":                        "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				// then - verify only orchestration OIDC config is present, not connectors
				s.Require().NotContains(applicationYaml, "VALUES_KEYCLOAK_INIT_CONNECTORS_SECRET",
					"Connectors OIDC secret should not be present when connectors use basic auth")
				s.Require().Contains(applicationYaml, "VALUES_KEYCLOAK_INIT_ORCHESTRATION_SECRET",
					"Orchestration OIDC secret should be present when orchestration uses OIDC auth")
			},
		}, {
			Name:                 "TestOrchestrationClientRedirectUrisIncludePostLogout",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                      "true",
				"global.identity.auth.enabled":          "true",
				"global.security.authentication.method": "oidc",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				var application struct {
					Identity struct {
						ComponentPresets map[string]struct {
							Applications []struct {
								RedirectURIs []string `yaml:"redirect-uris"`
							} `yaml:"applications"`
						} `yaml:"component-presets"`
					} `yaml:"identity"`
				}
				s.Require().NoError(yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &application))
				applications := application.Identity.ComponentPresets["orchestration"].Applications
				s.Require().Len(applications, 1)
				s.Require().Equal([]string{"/login/oauth2/code/orchestration", "/sso-callback", "/post-logout"}, applications[0].RedirectURIs)
			},
		}, {
			// Test that firstUser gets Orchestration role only when orchestration uses OIDC
			Name:                 "TestFirstUserRolesExcludeOrchestrationWhenBasicAuth",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                             "true",
				"identity.firstUser.enabled":                   "true",
				"global.identity.auth.enabled":                 "true",
				"orchestration.security.authentication.method": "basic",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				// then - firstUser should have ManagementIdentity but NOT Orchestration role
				s.Require().Contains(applicationYaml, "- ManagementIdentity",
					"FirstUser should have ManagementIdentity role")
				// The Orchestration role should NOT appear in the keycloak.init.users section
				// We check that no user has Orchestration in their roles list
				s.Require().NotContains(applicationYaml, "- Orchestration",
					"FirstUser should NOT have Orchestration role when orchestration uses basic auth")
			},
		}, {
			// Test that firstUser gets Orchestration role when orchestration uses OIDC
			Name:                 "TestFirstUserRolesIncludeOrchestrationWhenOidcAuth",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                             "true",
				"identity.firstUser.enabled":                   "true",
				"global.identity.auth.enabled":                 "true",
				"orchestration.security.authentication.method": "oidc",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				// then - firstUser should have both ManagementIdentity and Orchestration roles
				s.Require().Contains(applicationYaml, "- ManagementIdentity",
					"FirstUser should have ManagementIdentity role")
				s.Require().Contains(applicationYaml, "- Orchestration",
					"FirstUser should have Orchestration role when orchestration uses OIDC auth")
			},
		}, {
			Name:                 "TestConnectorsDisabledExcludesOidcConfig",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                      "true",
				"global.identity.auth.enabled":          "true",
				"global.security.authentication.method": "oidc",
				"connectors.enabled":                    "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				s.Require().NotContains(applicationYaml, "connectors:",
					"Connectors OIDC config should not be present when connectors is disabled")
			},
		}, {
			Name:                 "TestOrchestrationDisabledExcludesOidcConfig",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                      "true",
				"global.identity.auth.enabled":          "true",
				"global.security.authentication.method": "oidc",
				"orchestration.enabled":                 "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				s.Require().NotContains(applicationYaml, "orchestration:",
					"Orchestration OIDC config should not be present when orchestration is disabled")
			},
		}, {
			Name:                 "TestBothDisabledExcludesOidcConfig",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                      "true",
				"global.identity.auth.enabled":          "true",
				"global.security.authentication.method": "oidc",
				"connectors.enabled":                    "false",
				"orchestration.enabled":                 "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				s.Require().NotContains(applicationYaml, "connectors:",
					"Connectors OIDC config should not be present when connectors is disabled")
				s.Require().NotContains(applicationYaml, "orchestration:",
					"Orchestration OIDC config should not be present when orchestration is disabled")
			},
		}, {
			// Test: Optimize disabled should NOT include optimize config in identity configmap
			Name:                 "TestOptimizeDisabledExcludesOptimizeConfig",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                      "true",
				"global.identity.auth.enabled":          "true",
				"global.security.authentication.method": "oidc",
				"optimize.enabled":                      "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				// Optimize config should NOT be present when optimize is disabled
				s.Require().NotContains(applicationYaml, "VALUES_KEYCLOAK_INIT_OPTIMIZE_SECRET",
					"Optimize config should not be present when optimize.enabled=false")
				s.Require().NotContains(applicationYaml, "CAMUNDA_OPTIMIZE_SECRET",
					"Optimize secret should not be present when optimize.enabled=false")
				s.Require().NotContains(applicationYaml, "optimize-api",
					"Optimize API should not be present when optimize.enabled=false")
			},
		}, {
			Name:                 "TestConsoleDisabledExcludesConsoleConfig",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                         "true",
				"global.identity.auth.enabled":             "true",
				"global.identity.auth.admin.enabled":       "true",
				"global.identity.auth.console.redirectUrl": "https://console.example.com",
				"global.security.authentication.method":    "oidc",
				"console.enabled":                          "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				s.Require().NotContains(applicationYaml, "VALUES_KEYCLOAK_INIT_CONSOLE_CLIENT_ID",
					"Console client should not be present when console.enabled=false")
				s.Require().NotContains(applicationYaml, "https://console.example.com",
					"Console root-url should not be present when console.enabled=false")
				s.Require().NotContains(applicationYaml, "console-api",
					"Console API should not be present when console.enabled=false")
			},
		}, {
			Name:                 "TestConsoleEnabledIncludesConsoleConfig",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                         "true",
				"global.identity.auth.enabled":             "true",
				"global.identity.auth.admin.enabled":       "true",
				"global.identity.auth.console.redirectUrl": "https://console.example.com",
				"global.security.authentication.method":    "oidc",
				"console.enabled":                          "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				s.Require().Contains(applicationYaml, "VALUES_KEYCLOAK_INIT_CONSOLE_CLIENT_ID",
					"Console client should be present when console.enabled=true")
				s.Require().Contains(applicationYaml, "https://console.example.com",
					"Console root-url should be present when console.enabled=true")
				s.Require().Contains(applicationYaml, "console-api",
					"Console API should be present when console.enabled=true")
			},
		}, {
			Name:                 "TestWebModelerDisabledExcludesWebModelerConfig",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                            "true",
				"global.identity.auth.enabled":                "true",
				"global.identity.auth.admin.enabled":          "true",
				"global.identity.auth.webModeler.redirectUrl": "https://modeler.example.com",
				"global.security.authentication.method":       "oidc",
				"webModeler.enabled":                          "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				s.Require().NotContains(applicationYaml, "VALUES_KEYCLOAK_INIT_WEBMODELER_CLIENT_ID",
					"Web Modeler client should not be present when webModeler.enabled=false")
				s.Require().NotContains(applicationYaml, "https://modeler.example.com",
					"Web Modeler root-url should not be present when webModeler.enabled=false")
				s.Require().NotContains(applicationYaml, "web-modeler-api",
					"Web Modeler API should not be present when webModeler.enabled=false")
			},
		}, {
			Name:                 "TestWebModelerEnabledIncludesWebModelerConfig",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"identity.enabled":                            "true",
				"global.identity.auth.enabled":                "true",
				"global.identity.auth.admin.enabled":          "true",
				"global.identity.auth.webModeler.redirectUrl": "https://modeler.example.com",
				"global.security.authentication.method":       "oidc",
				"webModeler.enabled":                          "true",
				"webModeler.restapi.mail.fromAddress":         "a@b.c",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]

				s.Require().Contains(applicationYaml, "VALUES_KEYCLOAK_INIT_WEBMODELER_CLIENT_ID",
					"Web Modeler client should be present when webModeler.enabled=true")
				s.Require().Contains(applicationYaml, "https://modeler.example.com",
					"Web Modeler root-url should be present when webModeler.enabled=true")
				s.Require().Contains(applicationYaml, "web-modeler-api",
					"Web Modeler API should be present when webModeler.enabled=true")
			},
		}, {
			Name: "TestGatewayPublicPortKeepsIdentityURLPortless",
			Values: map[string]string{
				"identity.enabled":                 "true",
				"identity.contextPath":             "/identity",
				"identityKeycloak.enabled":         "true",
				"global.identity.auth.enabled":     "true",
				"global.ingress.enabled":           "false",
				"global.gateway.enabled":           "true",
				"global.gateway.tls.enabled":       "true",
				"global.gateway.tls.port":          "8443",
				"global.gateway.tls.secretName":    "camunda-tls",
				"global.gateway.publicPorts.https": "9443",
				"global.host":                      "camunda.example.com",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				var configmapApplication IdentityConfigYAML
				helm.UnmarshalK8SYaml(t, output, &configmap)
				require.NoError(t, yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication))

				clients := configmapApplication.Keycloak.Environment.Clients
				s.Require().Equal("https://camunda.example.com/identity", configmapApplication.Identity.Url)
				s.Require().Len(clients, 1)
				s.Require().Equal("Identity", clients[0].Name)
				s.Require().Equal("https://camunda.example.com/identity", clients[0].RootUrl)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *configMapSpringTemplateTest) TestExtraConfigurationSpringImport() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestExtraConfigWithSpringImportDefault",
			Values: map[string]string{
				"identity.enabled":                       "true",
				"identity.extraConfiguration[0].file":    "custom-spring.yaml",
				"identity.extraConfiguration[0].content": "some: config",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]
				// spring.config.import should include the file
				s.Require().Contains(applicationYaml, "optional:file:/app/config/custom-spring.yaml",
					"File without springImport should be included in spring.config.import")
				// File content should be in ConfigMap
				s.Require().Contains(configmap.Data["custom-spring.yaml"], "some: config",
					"File content should be present in ConfigMap")
			},
		},
		{
			Name: "TestExtraConfigWithSpringImportFalse",
			Values: map[string]string{
				"identity.enabled":                            "true",
				"identity.extraConfiguration[0].file":         "log4j2-spring.xml",
				"identity.extraConfiguration[0].springImport": "false",
				"identity.extraConfiguration[0].content":      "<Configuration/>",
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
				"identity.enabled":                            "true",
				"identity.extraConfiguration[0].file":         "custom-spring.yaml",
				"identity.extraConfiguration[0].content":      "some: config",
				"identity.extraConfiguration[1].file":         "log4j2-spring.xml",
				"identity.extraConfiguration[1].springImport": "false",
				"identity.extraConfiguration[1].content":      "<Configuration/>",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)

				applicationYaml := configmap.Data["application.yaml"]
				// Only custom-spring.yaml should be in spring.config.import
				s.Require().Contains(applicationYaml, "optional:file:/app/config/custom-spring.yaml",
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
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *configMapSpringTemplateTest) TestComponentEnablementSurfaces() {
	components := []struct {
		valuesKey string
		presetKey string
		api       string
	}{
		{"console", "console", "console-api"},
		{"optimize", "optimize", "optimize-api"},
		{"webModeler", "webmodeler", "web-modeler-api"},
	}

	testCases := []testhelpers.TestCase{}
	for mask := 0; mask < 1<<len(components); mask++ {
		enabled := map[string]bool{}
		values := map[string]string{
			"identity.enabled":                      "true",
			"global.identity.auth.enabled":          "true",
			"global.identity.auth.admin.enabled":    "true",
			"global.security.authentication.method": "oidc",
			"webModeler.restapi.mail.fromAddress":   "a@b.c",
		}
		name := "TestSurfaces"
		for i, component := range components {
			on := mask&(1<<i) != 0
			enabled[component.valuesKey] = on
			values[component.valuesKey+".enabled"] = strconv.FormatBool(on)
			name += fmt.Sprintf("_%s=%t", component.valuesKey, on)
		}

		testCases = append(testCases, testhelpers.TestCase{
			Name:                 name,
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values:               values,
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				var config IdentityConfigYAML
				s.Require().NoError(yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &config))

				granted := map[string]bool{}
				for _, client := range config.Keycloak.Clients {
					for _, permission := range client.Permissions {
						granted[permission.ResourceServerId] = true
					}
				}

				for _, component := range components {
					on := enabled[component.valuesKey]

					preset, ok := config.Identity.ComponentPresets[component.presetKey]
					s.Require().True(ok, "%s preset key should always render", component.presetKey)
					if on {
						s.Require().NotEmpty(preset.Applications, "%s applications with enabled=true", component.presetKey)
						s.Require().NotEmpty(preset.Apis, "%s apis with enabled=true", component.presetKey)
						s.Require().NotEmpty(preset.Roles, "%s roles with enabled=true", component.presetKey)
					} else {
						s.Require().Empty(preset.Applications, "%s applications with enabled=false", component.presetKey)
						s.Require().Empty(preset.Apis, "%s apis with enabled=false", component.presetKey)
						s.Require().Empty(preset.Roles, "%s roles with enabled=false", component.presetKey)
					}

					_, initialized := config.Keycloak.Init[component.presetKey]
					s.Require().Equal(on, initialized, "keycloak.init.%s presence", component.presetKey)

					s.Require().Equal(on, granted[component.api], "%s client permission grant", component.api)
				}
			},
		})
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}
