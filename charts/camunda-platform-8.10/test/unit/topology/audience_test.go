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

package topology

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

type TopologyAudienceTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestTopologyAudienceTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &TopologyAudienceTest{
		chartPath: chartPath,
		release:   "camunda",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/identity/configmap.yaml"},
	})
}

func (s *TopologyAudienceTest) TestAudienceEqualToOwnClientId() {
	testCases := []testhelpers.TestCase{
		{
			Name:        "MicrosoftClusterComponentsUseClientIdAsAudience",
			ValuesFiles: []string{filepath.Join("testdata", "hub-generic.yaml")},
			Values: map[string]string{
				"global.identity.auth.type":                                     "MICROSOFT",
				"global.topology.clusters[0].components.orchestration.audience": "orchestration-east",
				"global.topology.clusters[0].components.optimize.audience":      "optimize-east",
			},
			Verifier: s.requirePresetAudiences("topology-east", "orchestration-east", "optimize-east"),
		},
		{
			Name:        "MicrosoftPhysicalTenantOptimizeUsesClientIdAsAudience",
			ValuesFiles: []string{filepath.Join("testdata", "hub-physical-tenants.yaml")},
			Values: map[string]string{
				"global.identity.auth.type": "MICROSOFT",
				"global.topology.clusters[0].physicalTenants[0].components.optimize.audience": "optimize-east-ta",
			},
			Verifier: s.requirePresetAudiences("topology-east", "optimize-east-ta"),
		},
		{
			Name:        "MicrosoftLegacyRegistrationUsesClientIdAsAudience",
			ValuesFiles: []string{filepath.Join("testdata", "hub-generic.yaml")},
			Values: map[string]string{
				"global.identity.auth.type":                           "MICROSOFT",
				"global.identity.auth.orchestration.alwaysRegister":   "true",
				"orchestration.security.authentication.oidc.clientId": "legacy-orchestration",
				"orchestration.security.authentication.oidc.audience": "legacy-orchestration",
				"global.identity.auth.optimize.alwaysRegister":        "true",
				"optimize.security.authentication.oidc.clientId":      "legacy-optimize",
				"optimize.security.authentication.oidc.audience":      "legacy-optimize",
			},
			Verifier: func(t *testing.T, output string, err error) {
				s.requirePresetAudiences("orchestration", "legacy-orchestration")(t, output, err)
				s.requirePresetAudiences("optimize", "legacy-optimize")(t, output, err)
			},
		},
		{
			Name:        "KeycloakRejectsClusterComponentAudienceEqualToOwnClientId",
			ValuesFiles: []string{filepath.Join("testdata", "hub-keycloak.yaml")},
			Values: map[string]string{
				"global.topology.clusters[0].components.orchestration.audience": "orchestration-east",
			},
			Expected: map[string]string{
				"ERROR": `global.topology.clusters[east].components.orchestration uses "orchestration-east" as both clientId and audience`,
			},
		},
		{
			Name:        "KeycloakRejectsPhysicalTenantOptimizeAudienceEqualToOwnClientId",
			ValuesFiles: []string{filepath.Join("testdata", "hub-physical-tenants.yaml")},
			Values: map[string]string{
				"global.topology.clusters[0].physicalTenants[0].components.optimize.audience": "optimize-east-ta",
			},
			Expected: map[string]string{
				"ERROR": `global.topology.clusters[east].physicalTenants[tenanta].components.optimize uses "optimize-east-ta" as both clientId and audience`,
			},
		},
		{
			Name:        "KeycloakRejectsLegacyOrchestrationAudienceEqualToOwnClientId",
			ValuesFiles: []string{filepath.Join("testdata", "hub-keycloak.yaml")},
			Values: map[string]string{
				"global.identity.auth.orchestration.alwaysRegister":   "true",
				"orchestration.security.authentication.oidc.clientId": "legacy-orchestration",
				"orchestration.security.authentication.oidc.audience": "legacy-orchestration",
			},
			Expected: map[string]string{
				"ERROR": `global.identity.auth.orchestration.alwaysRegister registers "legacy-orchestration" as both the Orchestration clientId and audience`,
			},
		},
		{
			Name:        "KeycloakRejectsLegacyOptimizeAudienceEqualToOwnClientId",
			ValuesFiles: []string{filepath.Join("testdata", "hub-keycloak.yaml")},
			Values: map[string]string{
				"global.identity.auth.optimize.alwaysRegister":   "true",
				"optimize.security.authentication.oidc.clientId": "legacy-optimize",
				"optimize.security.authentication.oidc.audience": "legacy-optimize",
			},
			Expected: map[string]string{
				"ERROR": `global.identity.auth.optimize.alwaysRegister registers "legacy-optimize" as both the Optimize clientId and audience`,
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *TopologyAudienceTest) TestMicrosoftRejectsCrossEntityCollisions() {
	testCases := []testhelpers.TestCase{
		{
			Name:        "ClusterAudienceEqualToOtherClusterClientId",
			ValuesFiles: []string{filepath.Join("testdata", "hub-generic.yaml")},
			Values: map[string]string{
				"global.identity.auth.type":                                     "MICROSOFT",
				"global.topology.clusters[1].components.orchestration.audience": "orchestration-east",
			},
			Expected: map[string]string{
				"ERROR": `duplicate topology client or audience id "orchestration-east"`,
			},
		},
		{
			Name:        "PhysicalTenantOptimizeAudienceEqualToClusterClientId",
			ValuesFiles: []string{filepath.Join("testdata", "hub-physical-tenants.yaml")},
			Values: map[string]string{
				"global.identity.auth.type": "MICROSOFT",
				"global.topology.clusters[0].physicalTenants[0].components.optimize.audience": "optimize-east",
			},
			Expected: map[string]string{
				"ERROR": `duplicate topology client or audience id "optimize-east"`,
			},
		},
		{
			Name:        "LegacyRegistrationEqualToTopologyClientId",
			ValuesFiles: []string{filepath.Join("testdata", "hub-generic.yaml")},
			Values: map[string]string{
				"global.identity.auth.type":                           "MICROSOFT",
				"global.identity.auth.orchestration.alwaysRegister":   "true",
				"orchestration.security.authentication.oidc.clientId": "orchestration-east",
				"orchestration.security.authentication.oidc.audience": "orchestration-east",
			},
			Expected: map[string]string{
				"ERROR": `duplicate topology client or audience id "orchestration-east"`,
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *TopologyAudienceTest) requirePresetAudiences(preset string, audiences ...string) func(*testing.T, string, error) {
	return func(t *testing.T, output string, err error) {
		s.Require().NoError(err)

		var configMap corev1.ConfigMap
		helm.UnmarshalK8SYaml(t, output, &configMap)

		var application struct {
			Identity struct {
				ComponentPresets map[string]struct {
					Apis []struct {
						Audience string `yaml:"audience"`
					} `yaml:"apis"`
				} `yaml:"component-presets"`
			} `yaml:"identity"`
		}
		s.Require().NoError(yaml.Unmarshal([]byte(configMap.Data["application.yaml"]), &application))

		rendered := []string{}
		for _, api := range application.Identity.ComponentPresets[preset].Apis {
			rendered = append(rendered, api.Audience)
		}
		s.Require().Subset(rendered, audiences)
	}
}
