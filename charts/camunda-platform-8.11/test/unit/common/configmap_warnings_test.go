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
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	corev1 "k8s.io/api/core/v1"
	k8syaml "k8s.io/apimachinery/pkg/util/yaml"
)

type ConfigMapWarningsTemplateTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestConfigMapWarningsTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &ConfigMapWarningsTemplateTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/common/configmap-warnings.yaml"},
	})
}

func (s *ConfigMapWarningsTemplateTest) TestExactWarningConsumers() {
	const authentication = "[camunda][warning] global.identity.auth.enabled=true, but no shared authentication issuer or issuer backend URL resolves. Set global.identity.auth.issuer (or global.identity.auth.publicIssuerUrl), global.identity.auth.issuerBackendUrl, or global.identity.keycloak.url for External Keycloak. Components using separate OIDC configuration must supply their own provider settings."
	const storage = "[camunda][warning] The Orchestration Cluster uses Elasticsearch secondary storage, but no URL is set. Without a URL, the Orchestration Cluster connects to http://localhost:9200. Set orchestration.data.secondaryStorage.elasticsearch.url, set CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_URL in orchestration.env, or set camunda.data.secondary-storage.elasticsearch.url in orchestration.extraConfiguration. If the URL comes from another source, such as JVM options, ignore this warning."
	const deprecation = `[camunda][warning] DEPRECATION: The Helm values file key "orchestration.history.rolloverInterval" is deprecated and will be removed in chart v17 (Camunda 8.12). Configure this via "orchestration.extraConfiguration" instead. https://docs.camunda.io/docs/self-managed/deployment/helm/upgrade/`
	const pvc = `[camunda][warning] orchestration.pvcAccessModes is set to ReadWriteOncePod, which requires a CSI driver that supports it; without that support the PersistentVolumeClaim may fail to provision or stay Pending. PersistentVolumeClaim accessModes are immutable, so this only applies to new installs / new PVCs, not to an existing StatefulSet via "helm upgrade".`
	for _, scenario := range []struct {
		name     string
		values   []string
		warnings []string
	}{
		{name: "NoWarnings"},
		{
			name: "Authentication",
			values: []string{
				"global.identity.auth.enabled=true",
				"global.identity.auth.type=GENERIC",
				"global.identity.auth.publicIssuerUrl=",
			},
			warnings: []string{authentication},
		},
		{
			name:     "Storage",
			values:   []string{"orchestration.data.secondaryStorage.elasticsearch.url="},
			warnings: []string{storage},
		},
		{
			name:     "Deprecation",
			values:   []string{"orchestration.history.rolloverInterval=2d"},
			warnings: []string{deprecation},
		},
		{
			name:     "PVC",
			values:   []string{"orchestration.pvcAccessModes[0]=ReadWriteOncePod"},
			warnings: []string{pvc},
		},
		{
			name: "CombinedWithReleaseInfo",
			values: []string{
				"global.createReleaseInfo=true",
				"global.identity.auth.enabled=true",
				"global.identity.auth.type=GENERIC",
				"global.identity.auth.publicIssuerUrl=",
				"orchestration.data.secondaryStorage.elasticsearch.url=",
				"orchestration.history.rolloverInterval=2d",
				"orchestration.pvcAccessModes[0]=ReadWriteOncePod",
			},
			warnings: []string{authentication, storage, deprecation, pvc},
		},
	} {
		s.Run(scenario.name, func() {
			t := s.T()
			args := []string{
				"install", s.release, s.chartPath, "--dry-run=client",
				"--set", "orchestration.data.secondaryStorage.type=elasticsearch",
				"--set", "orchestration.data.secondaryStorage.elasticsearch.url=http://elasticsearch:9200",
				"--set", "global.createReleaseInfo=false",
			}
			for _, value := range scenario.values {
				args = append(args, "--set", value)
			}
			output, err := exec.Command("helm", args...).CombinedOutput()
			require.NoError(t, err, string(output))
			_, rendered, found := strings.Cut(string(output), "\nMANIFEST:\n")
			require.True(t, found)
			manifest, notes, found := strings.Cut(rendered, "\nNOTES:\n")
			require.True(t, found)
			require.Contains(t, notes, "## Installed Services:")
			configMaps := renderedConfigMaps(t, manifest)
			require.Contains(t, configMaps, s.release+"-zeebe-configuration")
			expected := strings.Join(scenario.warnings, "\n")
			warnings, present := configMaps[s.release+"-warnings"]
			require.Equal(t, expected != "", present)
			require.Equal(t, expected, warnings.Data["warnings"])
			notesWarnings := ""
			if start := strings.Index(notes, "[camunda][warning]"); start >= 0 {
				notesWarnings = strings.TrimRight(notes[start:], "\n")
			}
			require.Equal(t, expected, notesWarnings)
		})
	}
}

func (s *ConfigMapWarningsTemplateTest) TestHubTopologyClusterVersionWarning() {
	var cases []testhelpers.TestCase
	for _, tc := range []struct {
		name, version string
		warn          bool
		args          []string
	}{
		{name: "Wildcard", version: "8.10.x", warn: true},
		{name: "MissingPatch", version: "8.10", warn: true},
		{name: "InvalidSnapshot", version: "8.10.x-SNAPSHOT", warn: true},
		{name: "BranchSnapshotWithLeadingSpace", version: " 8.10-SNAPSHOT"},
		{name: "BranchSnapshotWithTrailingSpace", version: "8.10-SNAPSHOT ", warn: true},
		{name: "PatchSnapshotWithTrailingSpace", version: "8.10.0-SNAPSHOT ", warn: true},
		{name: "InvalidBuild", version: "8.10.0+build+", warn: true},
		{name: "EmptySnapshotBuild", version: "8.10.0+-SNAPSHOT", warn: true},
		{name: "Release", version: "8.10.8"},
		{name: "ReleaseWithWhitespace", version: " 8.10.8 "},
		{name: "ExtraNumericSegment", version: "8.10.8.1"},
		{name: "Prerelease", version: "8.10.0-alpha5.1+build.12"},
		{name: "Latest", version: "latest"},
		{name: "Snapshot", version: "SNAPSHOT"},
		{name: "BranchSnapshot", version: "8.11-SNAPSHOT"},
		{name: "PatchSnapshot", version: "8.10.0-SNAPSHOT"},
		{name: "IdentityOnly", version: "8.10.x", args: []string{"--set", "camundaHub.enabled=false"}},
		{name: "CustomConfiguration", version: "8.10.x", args: []string{"--set-string", "camundaHub.restapi.configuration=camunda: {}"}},
		{name: "ExplicitInventory", version: "8.10.x", args: []string{"--set-json", `camundaHub.restapi.clusters=[{"id":"explicit","name":"Explicit","version":"8.10.8","url":{"rest":"https://explicit.example.com"}}]`}},
	} {
		cases = append(cases, testhelpers.TestCase{
			Name:                    tc.name,
			ValuesFiles:             []string{"../topology/testdata/hub-generic.yaml"},
			Values:                  map[string]string{"global.topology.clusters[1].version": tc.version},
			RenderTemplateExtraArgs: tc.args,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				configMaps := renderedConfigMaps(t, output)
				require.Contains(t, configMaps, s.release+"-identity-configuration")
				if tc.args == nil {
					inventory := configMaps[s.release+"-web-modeler-restapi-configuration"].Data["application.yaml"]
					require.Contains(t, inventory, fmt.Sprintf(`version: %q`, tc.version))
				}
				warnings := configMaps[s.release+"-warnings"].Data["warnings"]
				require.NotContains(t, warnings, "global.topology.clusters[east].version")
				require.Equal(t, tc.warn, strings.Contains(warnings, "global.topology.clusters[west].version"))
			},
		})
	}
	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, nil, cases)
}

func (s *ConfigMapWarningsTemplateTest) TestUnresolvedAuthIssuer() {
	const issuerWarning = "no shared authentication issuer or issuer backend URL resolves"
	testCases := []testhelpers.TestCase{}
	for _, scenario := range []struct {
		name    string
		values  map[string]string
		args    []string
		warn    bool
		issuer  string
		backend string
	}{
		{name: "MissingGenericProvider", warn: true},
		{name: "MissingKeycloakProvider", values: map[string]string{"global.identity.auth.type": "KEYCLOAK"}, warn: true},
		{name: "AuthDisabled", values: map[string]string{"global.identity.auth.enabled": "false"}},
		{name: "ExplicitIssuer", values: map[string]string{"global.identity.auth.issuer": "https://issuer.example.com"}, issuer: "https://issuer.example.com"},
		{name: "PublicIssuerFallback", values: map[string]string{"global.identity.auth.publicIssuerUrl": "https://issuer.example.com"}, issuer: "https://issuer.example.com"},
		{name: "ExplicitBackend", values: map[string]string{"global.identity.auth.issuerBackendUrl": "https://issuer.example.com"}, backend: "https://issuer.example.com"},
		{name: "ExplicitKeycloakBackendWithoutHost", values: map[string]string{"global.identity.auth.type": "KEYCLOAK", "global.identity.auth.issuerBackendUrl": "https://issuer.example.com"}, backend: "https://issuer.example.com"},
		{
			name: "KeycloakHostTemplateResolvesEmpty",
			values: map[string]string{
				"identity.enabled":                      "false",
				"global.identity.auth.type":             "KEYCLOAK",
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.port":     "443",
			},
			args:    []string{"--set-json", `global.identity.keycloak.url.host="{{ print \"\" }}"`},
			warn:    true,
			backend: "https://:443/auth/realms/camunda-platform",
		},
		{
			name: "TemplatedKeycloakHost",
			values: map[string]string{
				"identity.enabled":                      "false",
				"global.identity.auth.type":             "KEYCLOAK",
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.port":     "443",
			},
			args:    []string{"--set-json", `global.identity.keycloak.url.host="{{ .Release.Name }}.example.com"`},
			backend: "https://" + s.release + ".example.com:443/auth/realms/camunda-platform",
		},
		{
			name: "ExternalKeycloak",
			values: map[string]string{
				"global.identity.auth.type":             "KEYCLOAK",
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.host":     "keycloak.example.com",
				"global.identity.keycloak.url.port":     "443",
			},
			backend: "https://keycloak.example.com:443/auth/realms/camunda-platform",
		},
		{
			name: "KeycloakURLWithoutProtocol",
			values: map[string]string{
				"identity.enabled":                  "false",
				"global.identity.auth.type":         "KEYCLOAK",
				"global.identity.keycloak.url.host": "keycloak.example.com",
				"global.identity.keycloak.url.port": "443",
			},
			warn:    true,
			backend: "://keycloak.example.com:443/auth/realms/camunda-platform",
		},
		{
			name: "KeycloakURLWithoutPort",
			values: map[string]string{
				"identity.enabled":                      "false",
				"global.identity.auth.type":             "KEYCLOAK",
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.host":     "keycloak.example.com",
			},
			warn:    true,
			backend: "https://keycloak.example.com:/auth/realms/camunda-platform",
		},
		{
			name: "GenericCannotUseKeycloakHost",
			values: map[string]string{
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.host":     "keycloak.example.com",
				"global.identity.keycloak.url.port":     "443",
			},
			warn: true,
		},
		{
			name: "TemplatesResolveEmpty",
			args: []string{"--set-json", `global.identity.auth.issuer="{{ print \"\" }}"`, "--set-json", `global.identity.auth.issuerBackendUrl="{{ print \"\" }}"`},
			warn: true,
		},
		{
			name:   "TemplatedIssuer",
			args:   []string{"--set-json", `global.identity.auth.issuer="https://{{ .Release.Name }}.example.com"`},
			issuer: "https://" + s.release + ".example.com",
		},
		{
			name:    "TemplatedBackend",
			args:    []string{"--set-json", `global.identity.auth.issuerBackendUrl="https://{{ .Release.Name }}.example.com"`},
			backend: "https://" + s.release + ".example.com",
		},
	} {
		values := map[string]string{
			"identity.enabled":                         "true",
			"optimize.enabled":                         "false",
			"global.identity.auth.enabled":             "true",
			"global.identity.auth.type":                "GENERIC",
			"global.identity.auth.publicIssuerUrl":     "",
			"orchestration.data.secondaryStorage.type": "elasticsearch",
		}
		for key, value := range scenario.values {
			values[key] = value
		}
		testCases = append(testCases, testhelpers.TestCase{
			Name:                    scenario.name,
			Values:                  values,
			RenderTemplateExtraArgs: scenario.args,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				configMaps := map[string]corev1.ConfigMap{}
				decoder := k8syaml.NewYAMLOrJSONDecoder(strings.NewReader(output), 4096)
				for {
					var resource corev1.ConfigMap
					err := decoder.Decode(&resource)
					if err == io.EOF {
						break
					}
					s.Require().NoError(err)
					if resource.Kind == "ConfigMap" {
						configMaps[resource.Name] = resource
					}
				}
				s.Require().Contains(configMaps, s.release+"-zeebe-configuration")
				warnings := configMaps[s.release+"-warnings"].Data["warnings"]
				s.Require().Equal(scenario.warn, strings.Contains(warnings, issuerWarning))
				if scenario.warn {
					s.Require().Contains(warnings, "global.identity.auth.issuer")
					s.Require().Contains(warnings, "global.identity.auth.issuerBackendUrl")
					s.Require().Contains(warnings, "global.identity.keycloak.url")
				}
				if values["global.identity.auth.enabled"] == "true" {
					s.Require().Contains(configMaps, s.release+"-identity-env-vars")
					identity := configMaps[s.release+"-identity-env-vars"]
					s.Require().Equal(scenario.issuer, identity.Data["CAMUNDA_IDENTITY_ISSUER"])
					s.Require().Equal(scenario.backend, identity.Data["CAMUNDA_IDENTITY_ISSUER_BACKEND_URL"])
				}
			},
		})
	}
	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, nil, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestUnresolvedOrchestrationOIDCEndpoints() {
	const endpointWarning = "The Orchestration Cluster uses OIDC without an issuer URI, and these endpoints do not render as absolute URLs: "
	testCases := []testhelpers.TestCase{}
	for _, scenario := range []struct {
		name       string
		values     map[string]string
		unresolved string
	}{
		{name: "GenericBackendOnly", values: map[string]string{"global.identity.auth.issuerBackendUrl": "https://idp.example.com"}, unresolved: "authorization-uri, jwk-set-uri, token-uri"},
		{name: "MicrosoftBackendOnly", values: map[string]string{"global.identity.auth.type": "MICROSOFT", "global.identity.auth.issuerBackendUrl": "https://idp.example.com"}, unresolved: "authorization-uri, jwk-set-uri, token-uri"},
		{name: "KeycloakPublicIssuerOnly", values: map[string]string{"global.identity.auth.type": "KEYCLOAK", "global.identity.auth.publicIssuerUrl": "https://kc.example.com/auth/realms/camunda-platform"}, unresolved: "jwk-set-uri, token-uri"},
		{
			name: "KeycloakURLOnly",
			values: map[string]string{
				"global.identity.auth.type":             "KEYCLOAK",
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.host":     "kc.example.com",
				"global.identity.keycloak.url.port":     "443",
			},
			unresolved: "authorization-uri",
		},
		{
			name: "ExternalKeycloak",
			values: map[string]string{
				"global.identity.auth.type":             "KEYCLOAK",
				"global.identity.auth.publicIssuerUrl":  "https://kc.example.com/auth/realms/camunda-platform",
				"global.identity.keycloak.url.protocol": "https",
				"global.identity.keycloak.url.host":     "kc.example.com",
				"global.identity.keycloak.url.port":     "443",
			},
		},
		{name: "GlobalIssuer", values: map[string]string{"global.identity.auth.issuer": "https://idp.example.com"}},
		{name: "OrchestrationIssuer", values: map[string]string{"orchestration.security.authentication.oidc.issuer": "https://idp.example.com"}},
		{
			name: "GlobalEndpoints",
			values: map[string]string{
				"global.identity.auth.authUrl":  "https://idp.example.com/auth",
				"global.identity.auth.jwksUrl":  "https://idp.example.com/certs",
				"global.identity.auth.tokenUrl": "https://idp.example.com/token",
			},
		},
		{
			name: "OrchestrationEndpoints",
			values: map[string]string{
				"orchestration.security.authentication.oidc.authUrl":  "https://idp.example.com/auth",
				"orchestration.security.authentication.oidc.jwksUrl":  "https://idp.example.com/certs",
				"orchestration.security.authentication.oidc.tokenUrl": "https://idp.example.com/token",
			},
		},
		{name: "OrchestrationBasicAuth", values: map[string]string{"orchestration.security.authentication.method": "basic", "global.identity.auth.issuerBackendUrl": "https://idp.example.com"}},
	} {
		values := map[string]string{
			"identity.enabled":                         "true",
			"optimize.enabled":                         "false",
			"global.identity.auth.enabled":             "true",
			"global.identity.auth.type":                "GENERIC",
			"global.identity.auth.publicIssuerUrl":     "",
			"global.security.authentication.method":    "oidc",
			"orchestration.data.secondaryStorage.type": "elasticsearch",
		}
		for key, value := range scenario.values {
			values[key] = value
		}
		testCases = append(testCases, testhelpers.TestCase{
			Name:   scenario.name,
			Values: values,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				configMaps := map[string]corev1.ConfigMap{}
				decoder := k8syaml.NewYAMLOrJSONDecoder(strings.NewReader(output), 4096)
				for {
					var resource corev1.ConfigMap
					err := decoder.Decode(&resource)
					if err == io.EOF {
						break
					}
					s.Require().NoError(err)
					if resource.Kind == "ConfigMap" {
						configMaps[resource.Name] = resource
					}
				}
				s.Require().Contains(configMaps, s.release+"-zeebe-configuration")
				warnings := configMaps[s.release+"-warnings"].Data["warnings"]
				if scenario.unresolved == "" {
					s.Require().NotContains(warnings, endpointWarning)
				} else {
					s.Require().Contains(warnings, endpointWarning+scenario.unresolved+".")
				}
			},
		})
	}
	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, nil, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestDifferentValuesInputs() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestWarningsConfigMapRendersWhenWarningPresent",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                      "elasticsearch",
				"identity.enabled":                                              "true",
				"global.identity.auth.enabled":                                  "true",
				"global.security.authentication.method":                         "oidc",
				"connectors.security.authentication.oidc.secret.existingSecret": "foo",
				"global.identity.auth.issuerBackendUrl":                         "http://keycloak:80/auth/realms/camunda-platform",
				"global.testDeprecationFlags.existingSecretsMustBeSet":          "warning",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().True(strings.HasSuffix(configmap.Name, "-warnings"))
				s.Require().Contains(configmap.Data["warnings"],
					"the Camunda Helm chart will no longer automatically generate passwords for the Identity component")
			},
		},
		{
			Name: "TestHistoryDeprecationWarningsNameAllKeysAndRemovalVersion",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":        "elasticsearch",
				"orchestration.history.elsRolloverDateFormat":     "yyyy-MM",
				"orchestration.history.rolloverInterval":          "2d",
				"orchestration.history.rolloverBatchSize":         "321",
				"orchestration.history.waitPeriodBeforeArchiving": "3h",
				"orchestration.history.delayBetweenRuns":          "4000",
				"orchestration.history.maxDelayBetweenRuns":       "12000",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)

				warnings := configmap.Data["warnings"]
				for _, key := range []string{
					"orchestration.history.elsRolloverDateFormat",
					"orchestration.history.rolloverInterval",
					"orchestration.history.rolloverBatchSize",
					"orchestration.history.waitPeriodBeforeArchiving",
					"orchestration.history.delayBetweenRuns",
					"orchestration.history.maxDelayBetweenRuns",
				} {
					s.Require().Contains(warnings, key)
				}
				s.Require().Contains(warnings, "orchestration.extraConfiguration")
				s.Require().Contains(warnings, "chart v17 (Camunda 8.12)")
			},
		},
		{
			Name: "TestWarningsAreNotSeparatedByBlankLines",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.history.rolloverInterval":   "2d",
				"orchestration.history.rolloverBatchSize":  "321",
				"orchestration.history.delayBetweenRuns":   "4000",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				lines := strings.Split(configmap.Data["warnings"], "\n")
				s.Require().GreaterOrEqual(len(lines), 3)
				for _, line := range lines {
					s.Require().NotEmpty(strings.TrimSpace(line))
				}
			},
		},
		{
			Name: "TestWarningsConfigMapAbsentWhenNoWarnings",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":              "elasticsearch",
				"orchestration.data.secondaryStorage.elasticsearch.url": "http://elasticsearch:9200",
			},
			Verifier: func(t *testing.T, output string, err error) {
				// With no active warnings the helper renders nothing, so --show-only finds no manifest.
				s.Require().Error(err)
				s.Require().NotContains(output, "kind: ConfigMap")
			},
		},
		{
			Name: "TestJavaToolOptionsWarningNamesCompatibleJavaOpts",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":  "elasticsearch",
				"global.tls.caBundle.secret.existingSecret": "camunda-ca-bundle",
				"orchestration.env[0].name":                 "JAVA_TOOL_OPTIONS",
				"orchestration.env[0].value":                "-Xmx1g",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"],
					"Orchestration and Optimize can set their 'javaOpts' values instead")
				s.Require().Contains(configmap.Data["warnings"],
					"webModeler.restapi.javaOpts feeds JAVA_OPTIONS, not JAVA_TOOL_OPTIONS")
				s.Require().NotContains(configmap.Data["warnings"],
					"web-modeler restapi) can set that instead")
			},
		},
		{
			Name: "TestEmptyCamundaHubEnvIgnoresLegacyJavaToolOptions",
			Values: map[string]string{
				"camundaHub.enabled":                                   "true",
				"camundaHub.restapi.mail.fromAddress":                  "example@example.com",
				"global.testDeprecationFlags.existingSecretsMustBeSet": "warning",
				"global.tls.caBundle.secret.existingSecret":            "camunda-ca-bundle",
				"identity.enabled":                                     "true",
				"orchestration.data.secondaryStorage.type":             "elasticsearch",
				"webModeler.restapi.env[0].name":                       "JAVA_TOOL_OPTIONS",
				"webModeler.restapi.env[0].value":                      "-Xmx1g",
			},
			RenderTemplateExtraArgs: []string{"--set-json", "camundaHub.restapi.env=[]"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				// Positive anchor: warning evaluation ran for this release.
				s.Require().Contains(configmap.Data["warnings"],
					"webModeler.restapi.pusher.secret.existingSecret")
				s.Require().NotContains(configmap.Data["warnings"],
					"webModeler.restapi.env sets JAVA_TOOL_OPTIONS directly")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestOptimizeCaBundlePlaintextWarning() {
	warningAnchorValues := map[string]string{
		"identity.enabled":                                              "true",
		"global.identity.auth.enabled":                                  "true",
		"global.security.authentication.method":                         "oidc",
		"connectors.security.authentication.oidc.secret.existingSecret": "foo",
		"global.identity.auth.issuerBackendUrl":                         "http://keycloak:80/auth/realms/camunda-platform",
		"global.testDeprecationFlags.existingSecretsMustBeSet":          "warning",
		"global.tls.caBundle.secret.existingSecret":                     "ca-bundle",
	}

	verifyWarning := func(warning string, expected bool) func(t *testing.T, output string, err error) {
		return func(t *testing.T, output string, err error) {
			s.Require().NoError(err)
			var configmap corev1.ConfigMap
			helm.UnmarshalK8SYaml(t, output, &configmap)
			s.Require().Contains(configmap.Data["warnings"], "DEPRECATION NOTICE")
			if expected {
				s.Require().Contains(configmap.Data["warnings"], warning)
			} else {
				s.Require().NotContains(configmap.Data["warnings"], warning)
			}
		}
	}

	testCases := []testhelpers.TestCase{
		{
			Name: "Enabled Optimize Elasticsearch with HTTP warns",
			Values: mergeMaps(warningAnchorValues, map[string]string{
				"orchestration.data.secondaryStorage.type":     "elasticsearch",
				"optimize.database.elasticsearch.enabled":      "true",
				"optimize.database.elasticsearch.url.protocol": "http",
			}),
			Verifier: verifyWarning("optimize.database.elasticsearch.url.protocol is plaintext 'http'", true),
		},
		{
			Name: "Disabled Optimize Elasticsearch with HTTP does not warn",
			Values: mergeMaps(warningAnchorValues, map[string]string{
				"orchestration.data.secondaryStorage.type":     "opensearch",
				"optimize.database.elasticsearch.enabled":      "false",
				"optimize.database.elasticsearch.url.protocol": "http",
			}),
			Verifier: verifyWarning("optimize.database.elasticsearch.url.protocol is plaintext 'http'", false),
		},
		{
			Name: "Enabled Optimize OpenSearch with HTTP warns",
			Values: mergeMaps(warningAnchorValues, map[string]string{
				"orchestration.data.secondaryStorage.type":  "opensearch",
				"optimize.database.opensearch.enabled":      "true",
				"optimize.database.opensearch.url.protocol": "http",
				"optimize.database.opensearch.url.host":     "opensearch.example.com",
			}),
			Verifier: verifyWarning("optimize.database.opensearch.url.protocol is plaintext 'http'", true),
		},
		{
			Name: "Disabled Optimize OpenSearch with HTTP does not warn",
			Values: mergeMaps(warningAnchorValues, map[string]string{
				"orchestration.data.secondaryStorage.type":  "elasticsearch",
				"optimize.database.opensearch.enabled":      "false",
				"optimize.database.opensearch.url.protocol": "http",
			}),
			Verifier: verifyWarning("optimize.database.opensearch.url.protocol is plaintext 'http'", false),
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestLegacyExporterTruststoreConflict() {
	conflictingTruststores := map[string]string{
		"optimize.enabled":                                                            "true",
		"optimize.database.elasticsearch.enabled":                                     "false",
		"optimize.database.opensearch.enabled":                                        "true",
		"optimize.database.opensearch.url.host":                                       "optimize-host",
		"optimize.database.opensearch.tls.secret.existingSecret":                      "optimize-tls-secret",
		"optimize.database.opensearch.tls.secret.existingSecretKey":                   "optimize-ca.jks",
		"orchestration.data.secondaryStorage.type":                                    "opensearch",
		"orchestration.data.secondaryStorage.opensearch.url":                          "https://secondary-host:9443",
		"orchestration.data.secondaryStorage.opensearch.tls.secret.existingSecret":    "secondary-tls-secret",
		"orchestration.data.secondaryStorage.opensearch.tls.secret.existingSecretKey": "secondary-ca.jks",
	}

	testCases := []testhelpers.TestCase{
		{
			Name:   "Legacy exporter and secondary storage truststores conflict",
			Values: conflictingTruststores,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "TRUSTSTORE CONFLICT")
			},
		},
		{
			Name: "Shared truststore secret does not warn",
			Values: mergeMaps(conflictingTruststores, map[string]string{
				"orchestration.data.secondaryStorage.opensearch.tls.secret.existingSecret":    "optimize-tls-secret",
				"orchestration.data.secondaryStorage.opensearch.tls.secret.existingSecretKey": "optimize-ca.jks",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().NotContains(configmap.Data["warnings"], "TRUSTSTORE CONFLICT")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func mergeMaps(base map[string]string, overrides map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(overrides))
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range overrides {
		merged[key] = value
	}
	return merged
}

func (s *ConfigMapWarningsTemplateTest) TestConsoleConfigKeysWarningRendersInConfigMap() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestConsoleNonEnabledKeyTriggersConsolidationWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"console.someUnusedKey":                    "someValue",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().True(strings.HasSuffix(configmap.Name, "-warnings"))
				s.Require().Contains(configmap.Data["warnings"],
					"console.* configuration keys have no effect in 8.10")
				s.Require().Contains(configmap.Data["warnings"],
					"consolidated into Camunda Hub")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestConsoleEnabledOnlyKeepsConsolidationWarningSilent() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestConsoleEnabledAloneDoesNotTriggerConsolidationWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"console.enabled":                          "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().True(strings.HasSuffix(configmap.Name, "-warnings"))
				s.Require().Contains(configmap.Data["warnings"],
					`DEPRECATION: "console.enabled" is deprecated and will be removed in chart v17 (Camunda 8.12).`)
				s.Require().NotContains(configmap.Data["warnings"],
					"console.* configuration keys have no effect in 8.10")
			},
		},
		{
			Name: "TestConsoleEnabledWithRemovedOverrideGivesConsistentGuidance",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"console.enabled":                          "true",
				"console.nodeEnv":                          "someValue",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().True(strings.HasSuffix(configmap.Name, "-warnings"))
				warnings := configmap.Data["warnings"]
				s.Require().Contains(warnings,
					`DEPRECATION: "console.enabled" is deprecated and will be removed in chart v17 (Camunda 8.12).`)
				s.Require().Contains(warnings,
					"console.* configuration keys have no effect in 8.10")
				s.Require().NotContains(warnings,
					`Any console-specific overrides should use the top-level "console.*" keys.`)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestGlobalIdentityAuthConsoleDeprecationWarningRendersInConfigMap() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestGlobalIdentityAuthConsoleKeyTriggersDeprecationWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"global.identity.auth.console.clientId":    "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().True(strings.HasSuffix(configmap.Name, "-warnings"))
				s.Require().Contains(configmap.Data["warnings"],
					`DEPRECATION: "global.identity.auth.console.*" is no longer used in Camunda 8.10.`)
				s.Require().Contains(configmap.Data["warnings"],
					"this key has no replacement")
				s.Require().NotContains(configmap.Data["warnings"],
					"global.identity.auth.camundaHub.webModeler.*")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestWebModelerRestapiLegacyEnvOverrideWarning() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestLegacyPusherAndMailEnvOverridesTriggerUpgradeWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":    "elasticsearch",
				"webModeler.enabled":                          "true",
				"webModeler.restapi.mail.fromAddress":         "example@example.com",
				"identity.enabled":                            "true",
				"webModeler.restapi.env[0].name":              "RESTAPI_PUSHER_APP_ID",
				"webModeler.restapi.env[0].value":             "custom",
				"webModeler.restapi.env[1].name":              "RESTAPI_PUSHER_KEY",
				"webModeler.restapi.env[1].value":             "custom",
				"webModeler.restapi.env[2].name":              "RESTAPI_PUSHER_SECRET",
				"webModeler.restapi.env[2].value":             "custom",
				"webModeler.restapi.env[3].name":              "RESTAPI_MAIL_PASSWORD",
				"webModeler.restapi.env[3].value":             "custom",
				"webModeler.restapi.mail.secret.inlineSecret": "smtp-password",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().True(strings.HasSuffix(configmap.Name, "-warnings"))
				for oldName, newName := range map[string]string{
					"RESTAPI_PUSHER_APP_ID": "CAMUNDA_HUB_PUSHER_APPID",
					"RESTAPI_PUSHER_KEY":    "CAMUNDA_HUB_PUSHER_KEY",
					"RESTAPI_PUSHER_SECRET": "CAMUNDA_HUB_PUSHER_SECRET",
					"RESTAPI_MAIL_PASSWORD": "SPRING_MAIL_PASSWORD",
				} {
					s.Require().Contains(configmap.Data["warnings"], fmt.Sprintf(
						"[camunda][warning] restapi.env sets %q, "+
							"which is ignored because the chart now sets %q. "+
							"Rename the override to %q, otherwise the chart-managed value is used instead of yours.",
						oldName, newName, newName))
				}
			},
		},
		{
			Name: "TestLegacyMailPasswordWithoutMailSecretIsOnlyDeprecated",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"webModeler.enabled":                       "true",
				"webModeler.restapi.mail.fromAddress":      "example@example.com",
				"identity.enabled":                         "true",
				"webModeler.restapi.env[0].name":           "RESTAPI_MAIL_PASSWORD",
				"webModeler.restapi.env[0].value":          "custom",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"],
					`[camunda][warning] restapi.env sets the deprecated "RESTAPI_MAIL_PASSWORD". Rename it to "SPRING_MAIL_PASSWORD"`)
				s.Require().NotContains(configmap.Data["warnings"], "which is ignored because the chart now sets \"SPRING_MAIL_PASSWORD\"")
			},
		},
		{
			Name: "TestLegacyEnvOverrideUnderCamundaHubTriggersWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"camundaHub.enabled":                       "true",
				"camundaHub.restapi.mail.fromAddress":      "example@example.com",
				"identity.enabled":                         "true",
				"camundaHub.restapi.env[0].name":           "RESTAPI_PUSHER_KEY",
				"camundaHub.restapi.env[0].value":          "custom",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"],
					`[camunda][warning] restapi.env sets "RESTAPI_PUSHER_KEY", which is ignored because the chart now sets "CAMUNDA_HUB_PUSHER_KEY".`)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestNginxCompatAnnotationsDeprecationWarning() {
	const warning = "global.compatibility.nginx.renderAnnotations is enabled"

	testCases := []testhelpers.TestCase{
		{
			Name: "TestShimOnWithAnIngressWarns",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"global.ingress.enabled":                   "true",
				"global.host":                              "camunda.example.com",
				"orchestration.contextPath":                "/",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				warnings := configmap.Data["warnings"]
				s.Require().Contains(warnings, warning)
				s.Require().Contains(warnings, "The shim is removed in chart v17 (Camunda 8.12).")
			},
		},
		{
			Name: "TestShimOffDoesNotWarn",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":     "elasticsearch",
				"global.ingress.enabled":                       "true",
				"global.compatibility.nginx.renderAnnotations": "false",
				"global.host":                           "camunda.example.com",
				"orchestration.contextPath":             "/",
				"global.identity.auth.console.clientId": "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "global.identity.auth.console")
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name:        "TestGrpcOnlyReleaseWithEveryGrpcKeySetDoesNotWarn",
			ValuesFiles: []string{"testdata/values-nginx-compat-grpc-keys-set.yaml"},
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.ingress.grpc.host":          "zeebe.example.com",
				"global.identity.auth.console.clientId":    "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "global.identity.auth.console")
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name:        "TestHttpOnlyReleaseWithEveryHttpKeySetDoesNotWarn",
			ValuesFiles: []string{"testdata/values-nginx-compat-http-keys-set.yaml"},
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"global.host":                           "camunda.example.com",
				"orchestration.contextPath":             "/",
				"global.identity.auth.console.clientId": "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "global.identity.auth.console")
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name: "TestIngressEnabledWithoutHttpPathsDoesNotWarn",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"global.ingress.enabled":                   "true",
				"global.host":                              "camunda.example.com",
				"global.identity.auth.console.clientId":    "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "global.identity.auth.console")
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name:        "TestTemplatedKeysCoveringTheLegacySetDoNotWarn",
			ValuesFiles: []string{"testdata/values-grpc-annotations-templated-keys-complete.yaml"},
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"global.identity.auth.console.clientId":    "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "global.identity.auth.console")
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name: "TestGrpcRouteWithShimActiveWarns",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.ingress.grpc.enabled":       "true",
				"orchestration.ingress.grpc.host":          "zeebe.example.com",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name: "TestShimOnWithoutAnyIngressDoesNotWarn",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"global.identity.auth.console.clientId":    "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "global.identity.auth.console")
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestIngressUpstreamTLSControllerWarning() {
	const warning = "Only ingress-nginx reads that annotation"

	restTLS := map[string]string{
		"orchestration.data.secondaryStorage.type":                 "elasticsearch",
		"global.ingress.enabled":                                   "true",
		"global.host":                                              "camunda.example.com",
		"orchestration.contextPath":                                "/",
		"global.tls.orchestration.rest.enabled":                    "true",
		"global.tls.orchestration.rest.cert.secret.existingSecret": "orchestration-ks",
	}
	withClassName := func(class string) map[string]string {
		values := map[string]string{"global.ingress.className": class}
		for k, v := range restTLS {
			values[k] = v
		}
		return values
	}

	testCases := []testhelpers.TestCase{
		{
			Name:   "TestNonNginxClassWithUpstreamTLSNamesTheComponentAndClass",
			Values: withClassName("contour"),
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().True(strings.HasSuffix(configmap.Name, "-warnings"))
				warnings := configmap.Data["warnings"]
				s.Require().Contains(warnings, warning)
				s.Require().Contains(warnings, "Upstream TLS is enabled for the Orchestration REST server")
				s.Require().Contains(warnings, `global.ingress.className is "contour"`)
				s.Require().Contains(warnings, "projectcontour.io/upstream-protocol.tls")
			},
		},
		{
			Name:        "TestUpstreamTLSFromEnvNamesTheComponentNotTheFlag",
			ValuesFiles: []string{"testdata/values-orchestration-rest-tls-via-env.yaml"},
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                 "elasticsearch",
				"global.ingress.enabled":                                   "true",
				"global.ingress.className":                                 "contour",
				"global.host":                                              "camunda.example.com",
				"global.tls.orchestration.rest.cert.secret.existingSecret": "orchestration-ks",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				warnings := configmap.Data["warnings"]
				s.Require().Contains(warnings, warning)
				s.Require().Contains(warnings, "Upstream TLS is enabled for the Orchestration REST server")
				s.Require().NotContains(warnings, "global.tls.orchestration.rest enabled",
					"TLS came from the env var here, so the warning must not attribute it to the flag")
			},
		},
		{
			Name:   "TestNginxClassWithUpstreamTLSDoesNotWarn",
			Values: withClassName("nginx"),
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, warning)
			},
		},
		{
			Name: "TestGRPCIngressIsCheckedOnItsOwnClassAndGate",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                 "elasticsearch",
				"orchestration.ingress.grpc.enabled":                       "true",
				"orchestration.ingress.grpc.className":                     "contour",
				"orchestration.ingress.grpc.host":                          "zeebe.example.com",
				"global.tls.orchestration.grpc.enabled":                    "true",
				"global.tls.orchestration.grpc.cert.secret.existingSecret": "orchestration-crt",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				warnings := configmap.Data["warnings"]
				s.Require().Contains(warnings, warning)
				s.Require().Contains(warnings, "projectcontour.io/upstream-protocol.h2")
			},
		},
		{
			Name: "TestGRPCIngressOnOpenShiftClassDoesNotWarn",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                 "elasticsearch",
				"orchestration.ingress.grpc.enabled":                       "true",
				"orchestration.ingress.grpc.className":                     "openshift-default",
				"orchestration.ingress.grpc.host":                          "zeebe.example.com",
				"global.tls.orchestration.grpc.enabled":                    "true",
				"global.tls.orchestration.grpc.cert.secret.existingSecret": "orchestration-crt",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, warning)
			},
		},
		{
			Name: "TestConnectorsRenderedRouteWithUpstreamTLSNamesConnectors",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":         "elasticsearch",
				"global.ingress.enabled":                           "true",
				"global.ingress.className":                         "contour",
				"global.host":                                      "camunda.example.com",
				"connectors.enabled":                               "true",
				"connectors.contextPath":                           "/connectors",
				"global.tls.connectors.enabled":                    "true",
				"global.tls.connectors.cert.secret.existingSecret": "connectors-ks",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				warnings := configmap.Data["warnings"]
				s.Require().Contains(warnings, warning)
				s.Require().Contains(warnings, "Upstream TLS is enabled for Connectors")
			},
		},
		{
			Name: "TestOptimizeRenderedRouteWithUpstreamTLSNamesOptimize",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":       "elasticsearch",
				"global.ingress.enabled":                         "true",
				"global.ingress.className":                       "contour",
				"global.host":                                    "camunda.example.com",
				"optimize.enabled":                               "true",
				"optimize.contextPath":                           "/optimize",
				"global.tls.optimize.enabled":                    "true",
				"global.tls.optimize.cert.secret.existingSecret": "optimize-ks",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				warnings := configmap.Data["warnings"]
				s.Require().Contains(warnings, warning)
				s.Require().Contains(warnings, "Upstream TLS is enabled for Optimize")
			},
		},
		{
			Name: "TestUpstreamTLSOnAComponentWithNoRouteDoesNotWarn",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":       "elasticsearch",
				"global.ingress.enabled":                         "true",
				"global.ingress.className":                       "contour",
				"global.host":                                    "camunda.example.com",
				"optimize.enabled":                               "false",
				"global.tls.optimize.enabled":                    "true",
				"global.tls.optimize.cert.secret.existingSecret": "optimize-ks",
				"global.identity.auth.console.clientId":          "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "global.identity.auth.console")
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name: "TestNonNginxClassWithoutUpstreamTLSDoesNotWarn",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"global.ingress.enabled":                   "true",
				"global.ingress.className":                 "contour",
				"global.host":                              "camunda.example.com",
				"orchestration.contextPath":                "/",
				"global.identity.auth.console.clientId":    "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "global.identity.auth.console")
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name: "TestUpstreamTLSWithoutAnyIngressDoesNotWarn",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                 "elasticsearch",
				"global.tls.orchestration.rest.enabled":                    "true",
				"global.tls.orchestration.rest.cert.secret.existingSecret": "orchestration-ks",
				"global.identity.auth.console.clientId":                    "some-console-client",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "global.identity.auth.console")
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestMigrationDisruptionBudgetWarning() {
	zonedMigrationValues := func() map[string]string {
		return map[string]string{
			"orchestration.data.secondaryStorage.type":             "elasticsearch",
			"orchestration.profiles.broker":                        "true",
			"orchestration.partitioning.scheme":                    "zone-aware",
			"orchestration.partitioning.zone":                      "zone-a",
			"orchestration.partitioning.zones[0].name":             "zone-a",
			"orchestration.partitioning.zones[0].numberOfBrokers":  "1",
			"orchestration.partitioning.zones[0].numberOfReplicas": "1",
			"orchestration.partitioning.zones[0].priority":         "100",
			"orchestration.partitioning.keepUnzonedBrokers":        "true",
		}
	}
	const warning = "covered by one PodDisruptionBudget each"

	retainedWithBudget := zonedMigrationValues()
	retainedWithBudget["orchestration.podDisruptionBudget.enabled"] = "true"

	retainedWithoutBudget := zonedMigrationValues()
	retainedWithoutBudget["orchestration.podDisruptionBudget.enabled"] = "false"

	budgetWithoutRetention := zonedMigrationValues()
	budgetWithoutRetention["orchestration.partitioning.keepUnzonedBrokers"] = "false"
	budgetWithoutRetention["orchestration.podDisruptionBudget.enabled"] = "true"

	testCases := []testhelpers.TestCase{
		{
			Name:   "TestRetentionWithADisruptionBudgetWarns",
			Values: retainedWithBudget,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name:   "TestRetentionWithoutADisruptionBudgetDoesNotWarn",
			Values: retainedWithoutBudget,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name:   "TestADisruptionBudgetWithoutRetentionDoesNotWarn",
			Values: budgetWithoutRetention,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestFailureDomainContactPointsWarning() {
	const warning = "This deployment spans more than one failure domain"

	values := func(keepUnzonedBrokers bool, contactPointsSet bool) map[string]string {
		result := map[string]string{
			"orchestration.data.secondaryStorage.type": "elasticsearch",
			"global.identity.auth.console.clientId":    "warning-anchor",
		}
		if keepUnzonedBrokers {
			result["orchestration.profiles.broker"] = "true"
			result["orchestration.partitioning.scheme"] = "zone-aware"
			result["orchestration.partitioning.zone"] = "zone-a"
			result["orchestration.partitioning.zones[0].name"] = "zone-a"
			result["orchestration.partitioning.zones[0].numberOfBrokers"] = "1"
			result["orchestration.partitioning.zones[0].numberOfReplicas"] = "1"
			result["orchestration.partitioning.zones[0].priority"] = "100"
			result["orchestration.partitioning.zones[1].name"] = "zone-b"
			result["orchestration.partitioning.zones[1].numberOfBrokers"] = "1"
			result["orchestration.partitioning.zones[1].numberOfReplicas"] = "1"
			result["orchestration.partitioning.zones[1].priority"] = "50"
			result["orchestration.partitioning.keepUnzonedBrokers"] = fmt.Sprint(keepUnzonedBrokers)
		} else {
			result["orchestration.partitioning.numberOfZones"] = "3"
			result["orchestration.partitioning.zoneIndex"] = "0"
		}
		if contactPointsSet {
			result["orchestration.env[0].name"] = `\{\{ printf "CAMUNDA_CLUSTER_INITIALCONTACTPOINTS" \}\}`
			result["orchestration.env[0].value"] = "camunda-zeebe-0.camunda-zeebe.default.svc.cluster.local:26502"
		}
		return result
	}

	verifyWarning := func(expected bool) func(t *testing.T, output string, err error) {
		return func(t *testing.T, output string, err error) {
			s.Require().NoError(err)
			var configmap corev1.ConfigMap
			helm.UnmarshalK8SYaml(s.T(), output, &configmap)
			if expected {
				s.Require().Contains(configmap.Data["warnings"], warning)
			} else {
				s.Require().NotContains(configmap.Data["warnings"], warning)
			}
		}
	}

	testCases := []testhelpers.TestCase{
		{Name: "Round-robin without contact points warns", Values: values(false, false), Verifier: verifyWarning(true)},
		{Name: "Round-robin with contact points does not warn", Values: values(false, true), Verifier: verifyWarning(false)},
		{Name: "Migration without contact points warns", Values: values(true, false), Verifier: verifyWarning(true)},
		{Name: "Migration with contact points does not warn", Values: values(true, true), Verifier: verifyWarning(false)},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestZonedFullConfigurationWarning() {
	zonedValues := func() map[string]string {
		return map[string]string{
			"orchestration.data.secondaryStorage.type":             "elasticsearch",
			"orchestration.profiles.broker":                        "true",
			"orchestration.partitioning.scheme":                    "zone-aware",
			"orchestration.partitioning.zone":                      "zone-a",
			"orchestration.partitioning.zones[0].name":             "zone-a",
			"orchestration.partitioning.zones[0].numberOfBrokers":  "1",
			"orchestration.partitioning.zones[0].numberOfReplicas": "1",
			"orchestration.partitioning.zones[0].priority":         "100",
		}
	}
	const warning = "replaces the whole generated application.yaml"

	fullConfiguration := zonedValues()
	fullConfiguration["orchestration.configuration"] = "camunda: {}"

	extraConfiguration := zonedValues()
	extraConfiguration["orchestration.extraConfiguration[0].file"] = "application-extra.yaml"
	extraConfiguration["orchestration.extraConfiguration[0].content"] = "camunda: {}"

	numberedFullConfiguration := map[string]string{
		"orchestration.data.secondaryStorage.type": "elasticsearch",
		"orchestration.profiles.broker":            "true",
		"orchestration.configuration":              "camunda: {}",
		"global.identity.auth.console.clientId":    "some-console-client",
	}

	testCases := []testhelpers.TestCase{
		{
			Name:   "TestZonedFullConfigurationWarns",
			Values: fullConfiguration,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name:   "TestZonedExtraConfigurationDoesNotWarn",
			Values: extraConfiguration,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name:   "TestNumberedFullConfigurationDoesNotWarn",
			Values: numberedFullConfiguration,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().NotContains(configmap.Data["warnings"], warning)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestContactPointWarningHonorsOperatorDeclarations() {
	const warning = "chart cannot generate the broker bootstrap list"

	values := func() map[string]string {
		return map[string]string{
			"orchestration.data.secondaryStorage.type":             "elasticsearch",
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
	}

	modernDeclaration := values()
	modernDeclaration["orchestration.envFrom[0].configMapRef.name"] = "cluster-environment"
	modernDeclaration["orchestration.envFromProvides[0]"] = "CAMUNDA_CLUSTER_INITIALCONTACTPOINTS"

	legacyDeclaration := values()
	legacyDeclaration["orchestration.envFrom[0].secretRef.name"] = "cluster-environment"
	legacyDeclaration["orchestration.envFromProvides[0]"] = "ZEEBE_BROKER_CLUSTER_INITIALCONTACTPOINTS"

	directEnvDeclaration := values()
	directEnvDeclaration["orchestration.env[0].name"] = `\{\{ printf "CAMUNDA_CLUSTER_INITIALCONTACTPOINTS" \}\}`
	directEnvDeclaration["orchestration.env[0].value"] = "zone-a.example:26502"

	extraConfigurationDeclaration := values()
	extraConfigurationDeclaration["orchestration.extraConfiguration[0].file"] = "cluster.yaml"
	extraConfigurationDeclaration["orchestration.extraConfiguration[0].content"] = "camunda:\n  cluster:\n    initial-contact-points: zone-a.example:26502\n"

	configurationDeclaration := values()
	configurationDeclaration["orchestration.configuration"] = "camunda:\n  cluster:\n    initial-contact-points: zone-a.example:26502\n"

	testCases := []testhelpers.TestCase{
		{
			Name:   "Missing contact point declaration warns",
			Values: values(),
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], warning)
			},
		},
		{
			Name:   "Modern envFrom contact point declaration suppresses warning",
			Values: modernDeclaration,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, warning)
			},
		},
		{
			Name:   "Legacy envFrom contact point declaration suppresses warning",
			Values: legacyDeclaration,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, warning)
			},
		},
		{
			Name:   "Templated direct env contact point declaration suppresses warning",
			Values: directEnvDeclaration,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, warning)
			},
		},
		{
			Name:   "Extra configuration contact point declaration suppresses warning",
			Values: extraConfigurationDeclaration,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, warning)
			},
		},
		{
			Name:   "Complete configuration suppresses warning",
			Values: configurationDeclaration,
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, warning)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestPvcAccessModesReadWriteOncePodWarning() {
	testCases := []testhelpers.TestCase{
		{
			Name: "ReadWriteOncePodTriggersWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.pvcAccessModes[0]":          "ReadWriteOncePod",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"],
					"orchestration.pvcAccessModes is set to ReadWriteOncePod")
			},
		},
		{
			Name: "DefaultReadWriteOnceDoesNotTriggerWarning",
			Values: map[string]string{
				// Another warning must stay active so the ConfigMap still renders (it is omitted
				// entirely when no warnings are present, see TestWarningsConfigMapAbsentWhenNoWarnings).
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.history.rolloverInterval":   "2d",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().NotContains(configmap.Data["warnings"], "pvcAccessModes")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestNoSecondaryStorageTypeConflictWarning() {
	const warning = "global.noSecondaryStorage=true conflicts with orchestration.data.secondaryStorage.type"
	testCases := []testhelpers.TestCase{}
	for _, scenario := range []struct {
		name               string
		noSecondaryStorage string
		storageType        string
		warn               bool
	}{
		{name: "ElasticsearchWarns", noSecondaryStorage: "true", storageType: "elasticsearch", warn: true},
		{name: "OpensearchWarns", noSecondaryStorage: "true", storageType: "opensearch", warn: true},
		{name: "RdbmsWarns", noSecondaryStorage: "true", storageType: "rdbms", warn: true},
		{name: "NoneDoesNotWarn", noSecondaryStorage: "true", storageType: "none"},
		{name: "UnsetTypeDoesNotWarn", noSecondaryStorage: "true"},
		{name: "SecondaryStorageEnabledDoesNotWarn", noSecondaryStorage: "false", storageType: "elasticsearch"},
	} {
		testCases = append(testCases, testhelpers.TestCase{
			Name: "TestNoSecondaryStorageTypeConflict" + scenario.name,
			Values: map[string]string{
				"global.noSecondaryStorage":                scenario.noSecondaryStorage,
				"orchestration.data.secondaryStorage.type": scenario.storageType,
				"orchestration.pvcAccessModes[0]":          "ReadWriteOncePod",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				warnings := configmap.Data["warnings"]
				s.Require().Contains(warnings, "orchestration.pvcAccessModes is set to ReadWriteOncePod")
				if scenario.warn {
					s.Require().Contains(warnings, warning+"="+scenario.storageType+":")
				} else {
					s.Require().NotContains(warnings, warning)
				}
			},
		})
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestDualRegionReplicationFactorWarning() {
	const warningSuffix = "is 2; a dual-region cluster needs a replication factor of 4"

	noWarning := func(t *testing.T, output string, err error) {
		s.Require().NoError(err)
		s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
	}

	testCases := []testhelpers.TestCase{
		{
			Name: "NumberOfZonesTwoWithReplicationFactorNotFourTriggersWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"],
					"orchestration.replicationFactor is 3 but orchestration.partitioning.numberOfZones "+warningSuffix)
			},
		},
		{
			Name: "DeprecatedRegionsTwoWithReplicationFactorNotFourTriggersWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"global.multiregion.regions":               "2",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"],
					"orchestration.replicationFactor is 3 but global.multiregion.regions "+warningSuffix)
			},
		},
		{
			Name: "ReplicationFactorFourDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
			},
			RenderTemplateExtraArgs: []string{
				"--set-string", "orchestration.clusterSize=4",
				"--set-string", "orchestration.replicationFactor=4",
			},
			Verifier: noWarning,
		},
		{
			Name: "ZoneAwareSchemeDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":             "elasticsearch",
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
			},
			Verifier: noWarning,
		},
		{
			Name: "ReplicationFactorFourFromEnvDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
				"orchestration.env[0].name":                "CAMUNDA_CLUSTER_REPLICATIONFACTOR",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-string", "orchestration.env[0].value=4"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "ReplicationFactorFourFromLegacyEnvDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
				"orchestration.env[0].name":                "ZEEBE_BROKER_CLUSTER_REPLICATIONFACTOR",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-string", "orchestration.env[0].value=4"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "ReplicationFactorFromEnvValueFromDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":         "elasticsearch",
				"orchestration.partitioning.numberOfZones":         "2",
				"orchestration.partitioning.zoneIndex":             "0",
				"orchestration.env[0].name":                        "CAMUNDA_CLUSTER_REPLICATIONFACTOR",
				"orchestration.env[0].valueFrom.secretKeyRef.name": "cluster",
				"orchestration.env[0].valueFrom.secretKeyRef.key":  "rf",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "ReplicationFactorFourInValuesOverriddenByEnvTriggersWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
				"orchestration.env[0].name":                "CAMUNDA_CLUSTER_REPLICATIONFACTOR",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-string", "orchestration.env[0].value=3", "--set-string", "orchestration.replicationFactor=4"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "the CAMUNDA_CLUSTER_REPLICATIONFACTOR entry in orchestration.env is 3 but")
				s.Require().Contains(configmap.Data["warnings"], "Set the CAMUNDA_CLUSTER_REPLICATIONFACTOR entry in orchestration.env to 4.")
			},
		},
		{
			Name: "CustomConfigurationDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-string", "orchestration.configuration=camunda: {}"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "TemplatedEnvNameDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-json", `orchestration.env=[{"name":"{{ \"CAMUNDA_CLUSTER_REPLICATIONFACTOR\" }}","value":"4"}]`},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "ReplicationFactorFromExtraConfigurationDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
				"orchestration.extraConfiguration[0].file": "cluster.yaml",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-string", "orchestration.extraConfiguration[0].content=camunda.cluster.replication-factor: 4"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "ReplicationFactorFromEnvFromDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":   "elasticsearch",
				"orchestration.partitioning.numberOfZones":   "2",
				"orchestration.partitioning.zoneIndex":       "0",
				"orchestration.envFrom[0].configMapRef.name": "cluster",
				"orchestration.envFromProvides[0]":           "CAMUNDA_CLUSTER_REPLICATIONFACTOR",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4"},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "SnakeCaseEnvReplicationFactorDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-json", `orchestration.env=[{"name":"CAMUNDA_CLUSTER_REPLICATION_FACTOR","value":"4"}]`},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "JavaOptsReplicationFactorDoesNotTriggerWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-json", `orchestration.javaOpts="-Dcamunda.cluster.replication-factor=4"`},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "LegacyEnvLosesToNewKeyEnv",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-json", `orchestration.env=[{"name":"CAMUNDA_CLUSTER_REPLICATIONFACTOR","value":"4"},{"name":"ZEEBE_BROKER_CLUSTER_REPLICATIONFACTOR","value":"3"}]`},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().NotContains(output, "a dual-region cluster needs a replication factor of 4")
			},
		},
		{
			Name: "LegacyEnvReplacesValuesKey",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"orchestration.partitioning.numberOfZones": "2",
				"orchestration.partitioning.zoneIndex":     "0",
			},
			RenderTemplateExtraArgs: []string{"--set-string", "orchestration.clusterSize=4", "--set-string", "orchestration.replicationFactor=4", "--set-json", `orchestration.env=[{"name":"ZEEBE_BROKER_CLUSTER_REPLICATIONFACTOR","value":"3"}]`},
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(s.T(), output, &configmap)
				s.Require().Contains(configmap.Data["warnings"], "the ZEEBE_BROKER_CLUSTER_REPLICATIONFACTOR entry in orchestration.env is 3 but")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestDefaultRolesMappingRulesDeprecationWarning() {
	const adminWarning = `DEPRECATION: The Helm values file key "orchestration.security.initialization.defaultRoles.admin.mappingRules" is deprecated and will be removed in chart v17 (Camunda 8.12). Configure this via "orchestration.extraConfiguration" instead.`
	const connectorsWarning = `DEPRECATION: The Helm values file key "orchestration.security.initialization.defaultRoles.connectors.mappingRules" is deprecated and will be removed in chart v17 (Camunda 8.12). Configure this via "orchestration.extraConfiguration" instead.`

	testCases := []testhelpers.TestCase{
		{
			Name: "TestDefaultRolesMappingRulesSetTriggersDeprecationWarnings",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                                      "elasticsearch",
				"orchestration.security.initialization.defaultRoles.admin.mappingRules[0]":      "admin-rule",
				"orchestration.security.initialization.defaultRoles.connectors.mappingRules[0]": "connectors-rule",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				require.Contains(t, configmap.Data["warnings"], adminWarning)
				require.Contains(t, configmap.Data["warnings"], connectorsWarning)
			},
		},
		{
			Name: "TestCustomDefaultRoleMappingRulesTriggersDeprecationWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type":                                  "elasticsearch",
				"orchestration.security.initialization.defaultRoles.custom.mappingRules[0]": "custom-rule",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				require.Contains(t, configmap.Data["warnings"], `"orchestration.security.initialization.defaultRoles.custom.mappingRules" is deprecated`)
				require.NotContains(t, configmap.Data["warnings"], "defaultRoles.admin.mappingRules")
			},
		},
		{
			Name: "TestDefaultRolesMappingRulesUnsetDoesNotTriggerDeprecationWarning",
			Values: map[string]string{
				"orchestration.data.secondaryStorage.type": "elasticsearch",
				"console.enabled":                          "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)
				require.NotContains(t, configmap.Data["warnings"], "defaultRoles")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestKeycloakURLWarnings() {
	const urlWarning = "Management Identity uses Keycloak authentication, but global.identity.keycloak.url is not set"
	const internalWarning = "global.identity.keycloak.internal=true routes the Keycloak path"
	keycloakAuth := map[string]string{"identity.enabled": "true", "global.identity.auth.enabled": "true"}
	keycloakURL := map[string]string{
		"global.identity.keycloak.url.protocol": "http",
		"global.identity.keycloak.url.host":     "keycloak",
		"global.identity.keycloak.url.port":     "80",
	}
	internalIngress := map[string]string{
		"identity.enabled":                  "true",
		"global.identity.keycloak.internal": "true",
		"global.ingress.enabled":            "true",
		"global.host":                       "camunda.example.com",
	}
	testCases := []testhelpers.TestCase{}
	for _, scenario := range []struct {
		name         string
		values       map[string]string
		args         []string
		urlWarn      bool
		internalWarn bool
	}{
		{name: "KeycloakAuthWithoutURL", values: keycloakAuth, urlWarn: true},
		{name: "KeycloakAuthWithURL", values: mergeMaps(keycloakAuth, keycloakURL)},
		{
			name:    "KeycloakHostTemplateResolvesEmpty",
			values:  mergeMaps(keycloakAuth, map[string]string{"global.identity.keycloak.url.protocol": "http", "global.identity.keycloak.url.port": "80"}),
			args:    []string{"--set-json", `global.identity.keycloak.url.host="{{ print \"\" }}"`},
			urlWarn: true,
		},
		{name: "UnrelatedEnv", values: mergeMaps(keycloakAuth, map[string]string{"identity.env[0].name": "KEYCLOAK_REALM", "identity.env[0].value": "camunda-platform"}), urlWarn: true},
		{name: "EnvURL", values: mergeMaps(keycloakAuth, map[string]string{"identity.env[0].name": "KEYCLOAK_URL", "identity.env[0].value": "http://keycloak/auth"})},
		{name: "EnvFrom", values: mergeMaps(keycloakAuth, map[string]string{"identity.envFrom[0].secretRef.name": "keycloak-connection"})},
		{
			name:   "ExtraConfigurationURL",
			values: mergeMaps(keycloakAuth, map[string]string{"identity.extraConfiguration[0].file": "keycloak.yaml"}),
			args:   []string{"--set-string", "identity.extraConfiguration[0].content=keycloak:\n  url: http://keycloak/auth\n"},
		},
		{
			name:   "ConfigurationURL",
			values: keycloakAuth,
			args:   []string{"--set-string", "identity.configuration=keycloak:\n  url: http://keycloak/auth\n"},
		},
		{name: "GenericProvider", values: mergeMaps(keycloakAuth, map[string]string{"global.identity.auth.type": "GENERIC"})},
		{name: "AuthDisabled", values: map[string]string{"identity.enabled": "true"}},
		{name: "IdentityDisabled", values: map[string]string{"global.identity.auth.enabled": "true"}},
		{name: "InternalIngressWithoutHost", values: internalIngress, internalWarn: true},
		{
			name: "InternalGatewayWithoutHost",
			values: map[string]string{
				"global.identity.keycloak.internal": "true",
				"global.gateway.enabled":            "true",
				"global.host":                       "camunda.example.com",
			},
			internalWarn: true,
		},
		{name: "InternalIngressWithHost", values: mergeMaps(internalIngress, keycloakURL)},
		{name: "InternalIngressWithIdentityDisabled", values: mergeMaps(internalIngress, map[string]string{"identity.enabled": "false"})},
		{name: "InternalExternalIngress", values: mergeMaps(internalIngress, map[string]string{"global.ingress.external": "true"})},
		{name: "InternalWithoutRoute", values: map[string]string{"identity.enabled": "true", "global.identity.keycloak.internal": "true"}},
		{name: "IngressWithoutInternal", values: mergeMaps(internalIngress, map[string]string{"global.identity.keycloak.internal": "false"})},
	} {
		values := mergeMaps(map[string]string{"orchestration.data.secondaryStorage.type": "elasticsearch"}, scenario.values)
		testCases = append(testCases, testhelpers.TestCase{
			Name:                    scenario.name,
			Values:                  values,
			RenderTemplateExtraArgs: scenario.args,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				configMaps := map[string]corev1.ConfigMap{}
				decoder := k8syaml.NewYAMLOrJSONDecoder(strings.NewReader(output), 4096)
				for {
					var resource corev1.ConfigMap
					err := decoder.Decode(&resource)
					if err == io.EOF {
						break
					}
					require.NoError(t, err)
					if resource.Kind == "ConfigMap" {
						configMaps[resource.Name] = resource
					}
				}
				if values["identity.enabled"] == "true" {
					require.Contains(t, configMaps, s.release+"-identity-configuration")
				}
				warnings := configMaps[s.release+"-warnings"].Data["warnings"]
				require.Equal(t, scenario.urlWarn, strings.Contains(warnings, urlWarning))
				require.Equal(t, scenario.internalWarn, strings.Contains(warnings, internalWarning))
				if scenario.urlWarn {
					require.Contains(t, warnings, "global.identity.keycloak.url.host")
					require.Contains(t, warnings, "KEYCLOAK_URL in identity.env")
					require.Contains(t, warnings, "keycloak.url in identity.extraConfiguration")
				}
			},
		})
	}
	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, nil, testCases)
}

func renderedConfigMaps(t *testing.T, output string) map[string]corev1.ConfigMap {
	configMaps := map[string]corev1.ConfigMap{}
	decoder := k8syaml.NewYAMLOrJSONDecoder(strings.NewReader(output), 4096)
	for {
		var resource corev1.ConfigMap
		err := decoder.Decode(&resource)
		if err == io.EOF {
			return configMaps
		}
		require.NoError(t, err)
		if resource.Kind == "ConfigMap" {
			configMaps[resource.Name] = resource
		}
	}
}

func (s *ConfigMapWarningsTemplateTest) TestSearchSecondaryStorageURLWarning() {
	const warning = "secondary storage, but no URL is set"
	extraConfiguration := func(content string) []string {
		return []string{"--set-string", "orchestration.extraConfiguration[0].content=camunda:\n  data:\n    secondary-storage:\n" + content}
	}
	testCases := []testhelpers.TestCase{}
	for _, scenario := range []struct {
		name    string
		backend string
		values  map[string]string
		args    []string
		warn    bool
	}{
		{name: "ElasticsearchWithoutURL", backend: "elasticsearch", warn: true},
		{name: "OpenSearchWithoutURL", backend: "opensearch", warn: true},
		{name: "OpenSearchInferredFromOptimizeDatabase", backend: "opensearch", values: map[string]string{"orchestration.data.secondaryStorage.type": "", "optimize.database.opensearch.enabled": "true"}, warn: true},
		{name: "UnrelatedEnv", backend: "elasticsearch", values: map[string]string{"orchestration.env[0].name": "CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_USERNAME", "orchestration.env[0].value": "camunda"}, warn: true},
		{name: "UnboundURLSuffixEnv", backend: "elasticsearch", values: map[string]string{"orchestration.env[0].name": "CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_URL_FOO", "orchestration.env[0].value": "http://es.example.com:9200"}, warn: true},
		{
			name:    "UnrelatedExtraConfiguration",
			backend: "elasticsearch",
			values:  map[string]string{"orchestration.extraConfiguration[0].file": "search.yaml"},
			args:    extraConfiguration("      elasticsearch:\n        index-prefix: custom\n"),
			warn:    true,
		},
		{name: "ValuesURL", backend: "elasticsearch", values: map[string]string{"orchestration.data.secondaryStorage.elasticsearch.url": "http://es.example.com:9200"}},
		{name: "OptimizeHostFallback", backend: "elasticsearch", values: map[string]string{"optimize.database.elasticsearch.url.host": "es.example.com"}},
		{name: "EnvURL", backend: "opensearch", values: map[string]string{"orchestration.env[0].name": "CAMUNDA_DATA_SECONDARYSTORAGE_OPENSEARCH_URL", "orchestration.env[0].value": "https://os.example.com:443"}},
		{name: "EnvIndexedURLs", backend: "elasticsearch", values: map[string]string{"orchestration.env[0].name": "CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_URLS_0", "orchestration.env[0].value": "http://es-0.example.com:9200"}},
		{name: "EnvURLs", backend: "opensearch", values: map[string]string{"orchestration.env[0].name": "CAMUNDA_DATA_SECONDARYSTORAGE_OPENSEARCH_URLS", "orchestration.env[0].value": "https://os-0.example.com:443"}},
		{name: "EnvFrom", backend: "elasticsearch", values: map[string]string{"orchestration.envFrom[0].secretRef.name": "search-connection"}},
		{
			name:    "ExtraConfigurationURL",
			backend: "elasticsearch",
			values:  map[string]string{"orchestration.extraConfiguration[0].file": "search.yaml"},
			args:    extraConfiguration("      elasticsearch:\n        url: http://es.example.com:9200\n"),
		},
		{
			name:    "ExtraConfigurationURLs",
			backend: "opensearch",
			values:  map[string]string{"orchestration.extraConfiguration[0].file": "search.yaml"},
			args:    extraConfiguration("      opensearch:\n        urls:\n          - https://os-0.example.com:443\n          - https://os-1.example.com:443\n"),
		},
		{
			name:    "ConfigurationURL",
			backend: "elasticsearch",
			args:    []string{"--set-string", "orchestration.configuration=camunda:\n  data:\n    secondary-storage:\n      type: elasticsearch\n      elasticsearch:\n        url: http://es.example.com:9200\n"},
		},
		{name: "RDBMS", backend: "rdbms", values: map[string]string{"orchestration.data.secondaryStorage.rdbms.url": "jdbc:postgresql://db:5432/camunda"}},
		{name: "OrchestrationDisabled", backend: "elasticsearch", values: map[string]string{"orchestration.enabled": "false"}},
	} {
		values := map[string]string{
			"orchestration.data.secondaryStorage.type": scenario.backend,
		}
		for key, value := range scenario.values {
			values[key] = value
		}
		testCases = append(testCases, testhelpers.TestCase{
			Name:                    scenario.name,
			Values:                  values,
			RenderTemplateExtraArgs: scenario.args,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				configMaps := renderedConfigMaps(t, output)
				if values["orchestration.enabled"] != "false" {
					require.Contains(t, configMaps, s.release+"-zeebe-configuration")
				}
				warnings := configMaps[s.release+"-warnings"].Data["warnings"]
				require.Equal(t, scenario.warn, strings.Contains(warnings, warning))
				if scenario.warn {
					require.Contains(t, warnings, "orchestration.data.secondaryStorage."+scenario.backend+".url")
					require.Contains(t, warnings, "CAMUNDA_DATA_SECONDARYSTORAGE_"+strings.ToUpper(scenario.backend)+"_URL")
					require.Contains(t, warnings, "camunda.data.secondary-storage."+scenario.backend+".url")
				}
			},
		})
	}
	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, nil, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestOptimizeDatabaseHostWarning() {
	testCases := []testhelpers.TestCase{}
	for _, scenario := range []struct {
		name    string
		values  map[string]string
		warning string
	}{
		{
			name:    "ElasticsearchWithoutHost",
			values:  map[string]string{"optimize.database.elasticsearch.enabled": "true"},
			warning: "Optimize uses Elasticsearch, but optimize.database.elasticsearch.url.host is empty",
		},
		{
			name:    "OpenSearchWithoutHost",
			values:  map[string]string{"optimize.database.opensearch.enabled": "true"},
			warning: "Optimize uses OpenSearch, but optimize.database.opensearch.url.host is empty",
		},
		{name: "ElasticsearchWithHost", values: map[string]string{"optimize.database.elasticsearch.enabled": "true", "optimize.database.elasticsearch.url.host": "es.example.com"}},
		{name: "NoBackendEnabled"},
		{name: "OptimizeDisabled", values: map[string]string{"optimize.enabled": "false", "optimize.database.elasticsearch.enabled": "true"}},
	} {
		values := map[string]string{
			"orchestration.data.secondaryStorage.type":              "elasticsearch",
			"orchestration.data.secondaryStorage.elasticsearch.url": "http://es.example.com:9200",
			"optimize.enabled": "true",
		}
		for key, value := range scenario.values {
			values[key] = value
		}
		testCases = append(testCases, testhelpers.TestCase{
			Name:   scenario.name,
			Values: values,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				configMaps := renderedConfigMaps(t, output)
				if values["optimize.enabled"] == "true" {
					require.Contains(t, configMaps, s.release+"-optimize-configuration")
				}
				warnings := configMaps[s.release+"-warnings"].Data["warnings"]
				if scenario.warning != "" {
					require.Contains(t, warnings, scenario.warning)
				} else {
					require.NotContains(t, warnings, "url.host is empty")
				}
			},
		})
	}
	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, nil, testCases)
}

func (s *ConfigMapWarningsTemplateTest) TestRDBMSURLWarning() {
	const warning = "uses RDBMS secondary storage, but no JDBC URL is set"
	testCases := []testhelpers.TestCase{}
	for _, scenario := range []struct {
		name   string
		values map[string]string
		args   []string
		warn   bool
	}{
		{name: "TypeWithoutURL", warn: true},
		{name: "ExporterFlagWithoutTypeOrURL", values: map[string]string{"orchestration.data.secondaryStorage.type": "", "orchestration.exporters.rdbms.enabled": "true"}, warn: true},
		{name: "UnrelatedEnv", values: map[string]string{"orchestration.env[0].name": "CAMUNDA_DATA_SECONDARYSTORAGE_RDBMS_USERNAME", "orchestration.env[0].value": "camunda"}, warn: true},
		{name: "ValuesURL", values: map[string]string{"orchestration.data.secondaryStorage.rdbms.url": "jdbc:postgresql://db:5432/camunda"}},
		{name: "EnvURL", values: map[string]string{"orchestration.env[0].name": "CAMUNDA_DATA_SECONDARYSTORAGE_RDBMS_URL", "orchestration.env[0].value": "jdbc:postgresql://db:5432/camunda"}},
		{name: "EmptyEnvURL", values: map[string]string{"orchestration.env[0].name": "CAMUNDA_DATA_SECONDARYSTORAGE_RDBMS_URL", "orchestration.env[0].value": ""}, warn: true},
		{name: "EnvURLFromSecret", values: map[string]string{"orchestration.env[0].name": "CAMUNDA_DATA_SECONDARYSTORAGE_RDBMS_URL", "orchestration.env[0].valueFrom.secretKeyRef.name": "rdbms-connection", "orchestration.env[0].valueFrom.secretKeyRef.key": "url"}},
		{name: "EnvFrom", values: map[string]string{"orchestration.envFrom[0].secretRef.name": "rdbms-connection"}},
		{
			name:   "ExtraConfigurationURL",
			values: map[string]string{"orchestration.extraConfiguration[0].file": "rdbms.yaml"},
			args:   []string{"--set-string", "orchestration.extraConfiguration[0].content=camunda:\n  data:\n    secondary-storage:\n      rdbms:\n        url: jdbc:postgresql://db:5432/camunda\n"},
		},
		{
			name: "ConfigurationURL",
			args: []string{"--set-string", "orchestration.configuration=camunda:\n  data:\n    secondary-storage:\n      type: rdbms\n      rdbms:\n        url: jdbc:postgresql://db:5432/camunda\n"},
		},
		{
			name:   "ConfigurationReplacesValuesURL",
			values: map[string]string{"orchestration.data.secondaryStorage.rdbms.url": "jdbc:postgresql://db:5432/camunda"},
			args:   []string{"--set-string", "orchestration.configuration=camunda:\n  data:\n    secondary-storage:\n      type: rdbms\n"},
			warn:   true,
		},
		{name: "ElasticsearchWithExporterFlag", values: map[string]string{"orchestration.data.secondaryStorage.type": "elasticsearch", "orchestration.exporters.rdbms.enabled": "true"}},
		{name: "OrchestrationDisabled", values: map[string]string{"orchestration.enabled": "false"}},
	} {
		values := map[string]string{
			"orchestration.data.secondaryStorage.type": "rdbms",
		}
		for key, value := range scenario.values {
			values[key] = value
		}
		testCases = append(testCases, testhelpers.TestCase{
			Name:                    scenario.name,
			Values:                  values,
			RenderTemplateExtraArgs: scenario.args,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				configMaps := map[string]corev1.ConfigMap{}
				decoder := k8syaml.NewYAMLOrJSONDecoder(strings.NewReader(output), 4096)
				for {
					var resource corev1.ConfigMap
					err := decoder.Decode(&resource)
					if err == io.EOF {
						break
					}
					require.NoError(t, err)
					if resource.Kind == "ConfigMap" {
						configMaps[resource.Name] = resource
					}
				}
				if values["orchestration.enabled"] != "false" {
					require.Contains(t, configMaps, s.release+"-zeebe-configuration")
				}
				warnings := configMaps[s.release+"-warnings"].Data["warnings"]
				require.Equal(t, scenario.warn, strings.Contains(warnings, warning))
				if scenario.warn {
					require.Contains(t, warnings, "orchestration.data.secondaryStorage.rdbms.url")
					require.Contains(t, warnings, "CAMUNDA_DATA_SECONDARYSTORAGE_RDBMS_URL")
					require.Contains(t, warnings, "orchestration.extraConfiguration")
				}
			},
		})
	}
	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, nil, testCases)
}
