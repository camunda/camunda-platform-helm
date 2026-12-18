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
	corev1 "k8s.io/api/core/v1"
)

type OIDCAudiencesTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

type oidcAudiencesApplication struct {
	Camunda struct {
		Security struct {
			Authentication struct {
				OIDC struct {
					Audiences []string `yaml:"audiences"`
				} `yaml:"oidc"`
			} `yaml:"authentication"`
		} `yaml:"security"`
	} `yaml:"camunda"`
}

func TestOIDCAudiencesTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &OIDCAudiencesTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/orchestration/configmap.yaml"},
	})
}

func verifyOIDCAudiences(expected ...string) func(t *testing.T, output string, err error) {
	return func(t *testing.T, output string, err error) {
		require.NoError(t, err)

		var configMap corev1.ConfigMap
		helm.UnmarshalK8SYaml(t, output, &configMap)

		var application oidcAudiencesApplication
		require.NoError(t, yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))
		require.Equal(t, expected, application.Camunda.Security.Authentication.OIDC.Audiences)
	}
}

func (s *OIDCAudiencesTest) TestHubAudienceInSplitRelease() {
	oidc := map[string]string{
		"global.identity.auth.type":                    "MICROSOFT",
		"global.identity.auth.issuer":                  "https://login.microsoftonline.com/tenant/v2.0",
		"global.identity.auth.issuerBackendUrl":        "https://login.microsoftonline.com/tenant/v2.0",
		"global.identity.auth.publicIssuerUrl":         "https://login.microsoftonline.com/tenant/v2.0",
		"orchestration.security.authentication.method": "oidc",
		"global.identity.auth.enabled":                 "true",
	}
	with := func(extra map[string]string) map[string]string {
		merged := map[string]string{}
		for k, v := range oidc {
			merged[k] = v
		}
		for k, v := range extra {
			merged[k] = v
		}
		return merged
	}

	testCases := []testhelpers.TestCase{
		{
			Name: "OrchestrationModeAddsExplicitHubAudience",
			Values: with(map[string]string{
				"global.topology.mode":                              "orchestration",
				"global.identity.auth.camundaHub.clientApiAudience": "11111111-1111-1111-1111-111111111111",
			}),
			Verifier: verifyOIDCAudiences("orchestration", "orchestration-api", "11111111-1111-1111-1111-111111111111"),
		},
		{
			Name: "OrchestrationModeWithoutExplicitHubAudienceDoesNotInferDefault",
			Values: with(map[string]string{
				"global.topology.mode": "orchestration",
			}),
			Verifier: verifyOIDCAudiences("orchestration", "orchestration-api"),
		},
		{
			Name: "OrchestrationModeIgnoresLegacyWebModelerAudience",
			Values: with(map[string]string{
				"global.topology.mode":                              "orchestration",
				"global.identity.auth.webModeler.clientApiAudience": "legacy-audience",
			}),
			Verifier: verifyOIDCAudiences("orchestration", "orchestration-api"),
		},
		{
			Name: "OrchestrationModeKeepsBackwardsCompatibleAudiencesAndDeduplicates",
			Values: with(map[string]string{
				"global.topology.mode":                                                       "orchestration",
				"global.identity.auth.camundaHub.clientApiAudience":                          "hub-aud",
				"orchestration.security.authentication.oidc.backwardsCompatibleAudiences[0]": "hub-aud",
				"orchestration.security.authentication.oidc.backwardsCompatibleAudiences[1]": "old-aud",
			}),
			Verifier: verifyOIDCAudiences("hub-aud", "old-aud", "orchestration", "orchestration-api"),
		},
		{
			Name: "CombinedModeKeepsWebModelerAudienceDefault",
			Values: with(map[string]string{
				"camundaHub.enabled":                  "true",
				"webModeler.restapi.mail.fromAddress": "hub@example.com",
				"identity.enabled":                    "true",
			}),
			Verifier: verifyOIDCAudiences("orchestration", "orchestration-api", "web-modeler-api"),
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}
