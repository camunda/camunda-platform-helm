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
	"maps"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"
)

type NetworkPolicyTemplateTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestNetworkPolicyTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &NetworkPolicyTemplateTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{},
	})
}

var networkPolicyAllComponents = map[string]string{
	"identity.enabled":                    "true",
	"optimize.enabled":                    "true",
	"connectors.enabled":                  "true",
	"camundaHub.enabled":                  "true",
	"webModeler.restapi.mail.fromAddress": "test@test.com",
}

var networkPolicyReleaseRules = map[string]int{
	"camunda-platform-test-connectors":             0,
	"camunda-platform-test-identity":               1,
	"camunda-platform-test-optimize":               0,
	"camunda-platform-test-web-modeler-restapi":    1,
	"camunda-platform-test-web-modeler-websockets": 1,
	"camunda-platform-test-zeebe":                  2,
}

func networkPolicyReleaseRuleCount() int {
	count := 0
	for _, rules := range networkPolicyReleaseRules {
		count += rules
	}
	return count
}

var networkPolicyNamePattern = regexp.MustCompile(`(?m)^kind: NetworkPolicy\nmetadata:\n  name: (\S+)`)

func networkPolicyNames(output string) []string {
	names := []string{}
	for _, m := range networkPolicyNamePattern.FindAllStringSubmatch(output, -1) {
		names = append(names, m[1])
	}
	sort.Strings(names)
	return names
}

func networkPoliciesByName(t *testing.T, output string) map[string]networkingv1.NetworkPolicy {
	policies := map[string]networkingv1.NetworkPolicy{}
	for _, doc := range strings.Split(output, "\n---") {
		var meta metav1.TypeMeta
		require.NoError(t, yaml.Unmarshal([]byte(doc), &meta))
		if meta.Kind != "NetworkPolicy" {
			continue
		}
		var policy networkingv1.NetworkPolicy
		require.NoError(t, yaml.Unmarshal([]byte(doc), &policy))
		policies[policy.Name] = policy
	}
	return policies
}

func networkPolicyDoc(t *testing.T, output, name string) string {
	t.Helper()
	for _, doc := range strings.Split(output, "\n---\n") {
		if strings.Contains(doc, "kind: NetworkPolicy\nmetadata:\n  name: "+name+"\n") {
			return doc + "\n"
		}
	}
	require.FailNow(t, "NetworkPolicy not found", name)
	return ""
}

func networkPolicyValues(extra map[string]string) map[string]string {
	values := maps.Clone(networkPolicyAllComponents)
	maps.Copy(values, extra)
	return values
}

func networkPolicyEgress(extra map[string]string) map[string]string {
	values := map[string]string{
		"global.networkPolicy.enabled":        "true",
		"global.networkPolicy.egress.enabled": "true",
	}
	maps.Copy(values, extra)
	return values
}

func (s *NetworkPolicyTemplateTest) TestDifferentValuesInputs() {
	allPolicies := []string{
		"camunda-platform-test-connectors",
		"camunda-platform-test-identity",
		"camunda-platform-test-optimize",
		"camunda-platform-test-web-modeler-restapi",
		"camunda-platform-test-web-modeler-websockets",
		"camunda-platform-test-zeebe",
	}

	testCases := []testhelpers.TestCase{
		{
			Name:   "TestNoNetworkPolicyByDefault",
			Values: networkPolicyValues(nil),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Empty(t, networkPolicyNames(output))
			},
		},
		{
			Name:   "TestAllNetworkPoliciesWhenGloballyEnabled",
			Values: networkPolicyValues(map[string]string{"global.networkPolicy.enabled": "true"}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, allPolicies, networkPolicyNames(output))
			},
		},
		{
			Name: "TestNoNetworkPolicyWhenIngressDisabled",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled":         "true",
				"global.networkPolicy.ingress.enabled": "false",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Empty(t, networkPolicyNames(output))
			},
		},
		{
			Name: "TestComponentTogglesDisableTheirPolicy",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled":                "true",
				"orchestration.networkPolicy.enabled":         "false",
				"connectors.networkPolicy.enabled":            "false",
				"identity.networkPolicy.enabled":              "false",
				"optimize.networkPolicy.enabled":              "false",
				"camundaHub.restapi.networkPolicy.enabled":    "false",
				"camundaHub.websockets.networkPolicy.enabled": "false",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Empty(t, networkPolicyNames(output))
			},
		},
		{
			Name: "TestRestapiToggleDisablesOnlyRestapiPolicy",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled":             "true",
				"camundaHub.restapi.networkPolicy.enabled": "false",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, []string{
					"camunda-platform-test-connectors",
					"camunda-platform-test-identity",
					"camunda-platform-test-optimize",
					"camunda-platform-test-web-modeler-websockets",
					"camunda-platform-test-zeebe",
				}, networkPolicyNames(output))
			},
		},
		{
			Name: "TestWebsocketsToggleDisablesOnlyWebsocketsPolicy",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled":                "true",
				"camundaHub.websockets.networkPolicy.enabled": "false",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, []string{
					"camunda-platform-test-connectors",
					"camunda-platform-test-identity",
					"camunda-platform-test-optimize",
					"camunda-platform-test-web-modeler-restapi",
					"camunda-platform-test-zeebe",
				}, networkPolicyNames(output))
			},
		},
		{
			Name: "TestNoPolicyForDisabledComponents",
			Values: map[string]string{
				"global.networkPolicy.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, []string{"camunda-platform-test-connectors", "camunda-platform-test-zeebe"}, networkPolicyNames(output))
			},
		},
		{
			Name: "TestExtraRulesAppended",
			Values: map[string]string{
				"global.networkPolicy.enabled": "true",
				"global.networkPolicy.ingress.extraRules[0].from[0].namespaceSelector.matchLabels.kubernetes\\.io/metadata\\.name": "ingress-nginx",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policies := networkPoliciesByName(t, output)
				require.NotEmpty(t, policies)
				for name, policy := range policies {
					require.Lenf(t, policy.Spec.Ingress, networkPolicyReleaseRules[name]+1, "policy %s", name)
					for _, rule := range policy.Spec.Ingress[:networkPolicyReleaseRules[name]] {
						for _, peer := range rule.From {
							require.NotNil(t, peer.PodSelector)
							require.Nil(t, peer.NamespaceSelector)
						}
					}
					extra := policy.Spec.Ingress[len(policy.Spec.Ingress)-1]
					require.Len(t, extra.From, 1)
					require.NotNil(t, extra.From[0].NamespaceSelector)
					require.Equal(t, map[string]string{"kubernetes.io/metadata.name": "ingress-nginx"}, extra.From[0].NamespaceSelector.MatchLabels)
				}
			},
		},
		{
			Name: "TestExtraRulesTemplated",
			Values: map[string]string{
				"global.networkPolicy.enabled": "true",
			},
			RenderTemplateExtraArgs: []string{
				"--set-json", `global.networkPolicy.ingress.extraRules=[{"from":[{"namespaceSelector":{"matchLabels":{"kubernetes.io/metadata.name":"{{ .Release.Namespace }}-ingress"}}}],"ports":[{"protocol":"TCP","port":8080}]}]`,
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policies := networkPoliciesByName(t, output)
				require.NotEmpty(t, policies)
				for name, policy := range policies {
					require.Lenf(t, policy.Spec.Ingress, networkPolicyReleaseRules[name]+1, "policy %s", name)
					extra := policy.Spec.Ingress[len(policy.Spec.Ingress)-1]
					require.Equal(t, policy.Namespace+"-ingress", extra.From[0].NamespaceSelector.MatchLabels["kubernetes.io/metadata.name"])
					require.Len(t, extra.Ports, 1)
					require.Equal(t, int32(8080), extra.Ports[0].Port.IntVal)
				}
			},
		},
		{
			Name:   "TestEgressOffByDefault",
			Values: networkPolicyValues(map[string]string{"global.networkPolicy.enabled": "true"}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "- Egress")
				require.NotContains(t, output, "egress:")
			},
		},
		{
			Name:   "TestEgressAddedToEveryPolicy",
			Values: networkPolicyValues(networkPolicyEgress(nil)),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, allPolicies, networkPolicyNames(output))
				require.Equal(t, len(allPolicies), strings.Count(output, "    - Ingress\n    - Egress\n"))
				require.Equal(t, len(allPolicies), strings.Count(output, "k8s-app: kube-dns"))
			},
		},
		{
			Name: "TestEgressRequiresMasterSwitch",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.egress.enabled": "true",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Empty(t, networkPolicyNames(output))
			},
		},
		{
			Name: "TestEgressOnlyWhenIngressDisabled",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"global.networkPolicy.ingress.enabled": "false",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, allPolicies, networkPolicyNames(output))
				require.NotContains(t, output, "- Ingress")
				require.NotContains(t, output, "ingress:")
				require.Equal(t, len(allPolicies), strings.Count(output, "  policyTypes:\n    - Egress\n"))
			},
		},
		{
			Name: "TestComponentEgressToggleKeepsIngress",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"connectors.networkPolicy.egress.enabled": "false",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, allPolicies, networkPolicyNames(output))
				require.Equal(t, len(allPolicies)-1, strings.Count(output, "    - Egress\n"))
			},
		},
		{
			Name: "TestComponentEgressToggleWithIngressDisabledRemovesPolicy",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"global.networkPolicy.ingress.enabled":               "false",
				"connectors.networkPolicy.egress.enabled":            "false",
				"camundaHub.websockets.networkPolicy.egress.enabled": "false",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, []string{
					"camunda-platform-test-identity",
					"camunda-platform-test-optimize",
					"camunda-platform-test-web-modeler-restapi",
					"camunda-platform-test-zeebe",
				}, networkPolicyNames(output))
			},
		},
		{
			Name: "TestComponentToggleRemovesEgressPolicy",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"optimize.networkPolicy.enabled": "false",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, networkPolicyNames(output), "camunda-platform-test-optimize")
			},
		},
		{
			Name: "TestEgressWithoutDNS",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"global.networkPolicy.egress.allowDNS": "false",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "- Egress")
				require.NotContains(t, output, "kube-dns")
				require.NotContains(t, output, "port: 53")
			},
		},
		{
			Name: "TestEgressExtraRulesGlobalThenComponent",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"global.networkPolicy.egress.extraRules[0].to[0].namespaceSelector.matchLabels.kubernetes\\.io/metadata\\.name": "camunda-db",
				"orchestration.networkPolicy.egress.extraRules[0].to[0].ipBlock.cidr":                                           "10.20.0.0/16",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, len(allPolicies), strings.Count(output, "kubernetes.io/metadata.name: camunda-db\n"))
				require.Equal(t, 1, strings.Count(output, "cidr: 10.20.0.0/16"))
				for _, doc := range strings.Split(output, "\n---\n") {
					if strings.Contains(doc, "cidr: 10.20.0.0/16") {
						require.Contains(t, doc, "name: camunda-platform-test-zeebe\n")
						require.Less(t, strings.Index(doc, "k8s-app: kube-dns"), strings.Index(doc, "camunda-db"))
						require.Less(t, strings.Index(doc, "camunda-db"), strings.Index(doc, "cidr: 10.20.0.0/16"))
					}
				}
			},
		},
		{
			Name:   "TestEgressWarningWithExternalDependencies",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{"global.identity.auth.enabled": "true"})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "global.networkPolicy.egress.enabled=true blocks all egress")
			},
		},
		{
			Name:   "TestEgressWarningWhenExternalDependenciesUnreachable",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{"global.identity.auth.enabled": "true"})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "global.networkPolicy.egress.enabled=true blocks all egress except the Camunda components each component calls and DNS, but no global.networkPolicy.egress.extraRules or egress allowedNamespaces are set. The release connects to secondary storage (elasticsearch), the OIDC provider, which is unreachable, also when it runs in the release namespace. Allow it with global.networkPolicy.egress.allowedNamespaces for in-cluster namespaces, or global.networkPolicy.egress.extraRules or the component networkPolicy.egress.extraRules; NetworkPolicies match IP blocks and labels, not hostnames.")
			},
		},
		{
			Name:        "TestAllowedNamespacesEmptyMatchesToday",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-empty.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, allPolicies, networkPolicyNames(output))
				require.NotContains(t, output, "namespaceSelector")
				require.Equal(t, networkPolicyReleaseRuleCount(), strings.Count(output, "    - from:\n"))
			},
		},
		{
			Name:        "TestIngressAllowedNamespacesLiteral",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-literal.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, len(allPolicies), strings.Count(output, "kubernetes.io/metadata.name: \""+s.namespace+"-allowed\"\n"))
				orchestration := networkPolicyDoc(t, output, "camunda-platform-test-zeebe")
				rule := orchestration[strings.Index(orchestration, "namespaceSelector"):]
				require.Equal(t, "- protocol: TCP\n          port: 8080\n        - protocol: TCP\n          port: 26500\n", rule[strings.Index(rule, "- protocol"):])
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-connectors"), "namespaceSelector:\n            matchLabels:\n              kubernetes.io/metadata.name: \""+s.namespace+"-allowed\"\n      ports:\n        - protocol: TCP\n          port: 8080\n")
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-identity"), "-allowed\"\n      ports:\n        - protocol: TCP\n          port: 8084\n")
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-optimize"), "-allowed\"\n      ports:\n        - protocol: TCP\n          port: 8090\n")
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-web-modeler-restapi"), "-allowed\"\n      ports:\n        - protocol: TCP\n          port: 8081\n")
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-web-modeler-websockets"), "-allowed\"\n      ports:\n        - protocol: TCP\n          port: 8060\n")
			},
		},
		{
			Name:        "TestIngressAllowedNamespacesTpl",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-selector.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "{{")
				require.Equal(t, len(allPolicies), strings.Count(output, "camunda.io/tenant-of: "+s.namespace+"\n"))
			},
		},
		{
			Name:        "TestIngressAllowedNamespacesSelectorWithPodSelector",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-selector.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, len(allPolicies), strings.Count(output, "    - from:\n        - namespaceSelector:\n            matchLabels:\n              camunda.io/tenant-of: "+s.namespace+"\n          podSelector:\n            matchLabels:\n              app.kubernetes.io/name: hub-client\n"))
			},
		},
		{
			Name:        "TestEntryPortsOverrideDefaults",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-ports.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				orchestration := networkPolicyDoc(t, output, "camunda-platform-test-zeebe")
				rule := orchestration[strings.Index(orchestration, "namespaceSelector"):]
				require.Equal(t, "- endPort: 9601\n          port: 9600\n          protocol: TCP\n", rule[strings.Index(rule, "- endPort"):])
				require.Equal(t, 1, strings.Count(orchestration, "port: 26500"))
			},
		},
		{
			Name:        "TestEntryNamedPort",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-named-port.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				orchestration := networkPolicyDoc(t, output, "camunda-platform-test-zeebe")
				rule := orchestration[strings.Index(orchestration, "namespaceSelector"):]
				require.Contains(t, rule, "- port: metrics\n          protocol: TCP\n")
			},
		},
		{
			Name: "TestComponentListReplacesGlobal",
			Values: networkPolicyValues(map[string]string{
				"connectors.networkPolicy.ingress.allowedNamespaces[0]": "connectors-only",
			}),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-literal.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				connectors := networkPolicyDoc(t, output, "camunda-platform-test-connectors")
				require.Contains(t, connectors, "kubernetes.io/metadata.name: \"connectors-only\"")
				require.NotContains(t, connectors, "-allowed")
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "-allowed")
				require.NotContains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "connectors-only")
			},
		},
		{
			Name:        "TestComponentEmptyListNarrowsToSameNamespace",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-literal.yaml", "testdata/networkpolicy-allowed-connectors-empty.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				connectors := networkPolicyDoc(t, output, "camunda-platform-test-connectors")
				require.NotContains(t, connectors, "namespaceSelector")
				require.Empty(t, networkPoliciesByName(t, output)["camunda-platform-test-connectors"].Spec.Ingress)
				require.Contains(t, connectors, "  ingress: []\n")
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "-allowed")
			},
		},
		{
			Name:        "TestFailOnEmptyNamespaceSelector",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-empty-selector.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "namespaceSelector")
			},
		},
		{
			Name:        "TestFailOnEmptyMatchLabelsSelector",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-empty-matchlabels.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "namespaceSelector")
			},
		},
		{
			Name:        "TestFailOnEmptyPorts",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-empty-ports.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "ports")
			},
		},
		{
			Name:        "TestFailOnGlobalPortMissing",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-port-missing.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "missing property 'port'")
			},
		},
		{
			Name:        "TestFailOnComponentPortMissing",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-component-port-missing.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "missing property 'port'")
			},
		},
		{
			Name:        "TestFailOnLegacyWebModelerPortMissing",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-legacy-webmodeler-port-missing.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "ports entry without port")
			},
		},
		{
			Name:        "TestFailOnNameAndSelector",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-name-and-selector.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "allowedNamespaces")
			},
		},
		{
			Name: "TestFailOnNeitherNameNorSelector",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled": "true",
				"identity.networkPolicy.ingress.allowedNamespaces[0].podSelector.matchLabels.app": "x",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "allowedNamespaces")
			},
		},
		{
			Name: "TestHubAllowedNamespaces",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled":                                  "true",
				"camundaHub.restapi.networkPolicy.ingress.allowedNamespaces[0]": "hub-clients",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, 1, strings.Count(output, "kubernetes.io/metadata.name: \"hub-clients\""))
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-web-modeler-restapi"), "\"hub-clients\"\n      ports:\n        - protocol: TCP\n          port: 8081\n")
			},
		},
		{
			Name: "TestAllowedNamespacesBeforeExtraRules",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.ingress.extraRules[0].from[0].namespaceSelector.matchLabels.kubernetes\\.io/metadata\\.name": "ingress-nginx",
			}),
			ValuesFiles: []string{"testdata/networkpolicy-allowed-literal.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				for _, name := range allPolicies {
					doc := networkPolicyDoc(t, output, name)
					require.Less(t, strings.Index(doc, "- podSelector: {}"), strings.Index(doc, "-allowed"))
					require.Less(t, strings.Index(doc, "-allowed"), strings.Index(doc, "ingress-nginx"))
				}
			},
		},
		{
			Name:        "TestEgressAllowedNamespacesLiteralAllowsEveryPort",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-literal.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "{{")
				for _, name := range allPolicies {
					doc := networkPolicyDoc(t, output, name)
					require.True(t, strings.HasSuffix(doc, "    - to:\n        - namespaceSelector:\n            matchLabels:\n              kubernetes.io/metadata.name: \""+s.namespace+"-allowed\"\n"), name)
					require.NotContains(t, doc, "    - from:\n        - namespaceSelector")
				}
			},
		},
		{
			Name:        "TestEgressAllowedNamespacesSelectorAndPorts",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-namespaces.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "{{")
				require.Equal(t, len(allPolicies), strings.Count(output, "    - to:\n        - namespaceSelector:\n            matchLabels:\n              camunda.io/tenant-of: "+s.namespace+"\n          podSelector:\n            matchLabels:\n              app.kubernetes.io/name: hub-server\n"))
				require.Equal(t, len(allPolicies), strings.Count(output, "kubernetes.io/metadata.name: \"elastic-system\"\n      ports:\n        - port: 9200\n          protocol: TCP\n"))
			},
		},
		{
			Name: "TestEgressComponentListReplacesGlobal",
			Values: networkPolicyValues(map[string]string{
				"connectors.networkPolicy.egress.allowedNamespaces[0]": "connectors-only",
			}),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-literal.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				connectors := networkPolicyDoc(t, output, "camunda-platform-test-connectors")
				require.Contains(t, connectors, "    - to:\n        - namespaceSelector:\n            matchLabels:\n              kubernetes.io/metadata.name: \"connectors-only\"\n")
				require.NotContains(t, connectors, "-allowed")
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "-allowed")
				require.NotContains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "connectors-only")
			},
		},
		{
			Name:        "TestEgressComponentEmptyListNarrows",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-literal.yaml", "testdata/networkpolicy-egress-allowed-connectors-empty.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				connectors := networkPolicyDoc(t, output, "camunda-platform-test-connectors")
				require.NotContains(t, connectors, "-allowed")
				require.Contains(t, connectors, "k8s-app: kube-dns")
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "-allowed")
			},
		},
		{
			Name:        "TestEgressAllowedNamespacesDoNotChangeIngress",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-literal.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, len(allPolicies), strings.Count(output, "-allowed\""))
				require.Equal(t, networkPolicyReleaseRuleCount(), strings.Count(output, "    - from:\n"))
			},
		},
		{
			Name: "TestEgressWarningSuppressedByAllowedNamespaces",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"global.identity.auth.enabled":                     "true",
				"global.networkPolicy.egress.allowedNamespaces[0]": "camunda-db",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "blocks all egress")
			},
		},
		{
			Name: "TestEgressWarningSuppressedByComponentAllowedNamespaces",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"global.identity.auth.enabled":                            "true",
				"orchestration.networkPolicy.egress.allowedNamespaces[0]": "camunda-db",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "blocks all egress")
			},
		},
		{
			Name: "TestEgressHubAllowedNamespaces",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"camundaHub.websockets.networkPolicy.egress.allowedNamespaces[0]": "hub-backend",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Equal(t, 1, strings.Count(output, "kubernetes.io/metadata.name: \"hub-backend\""))
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-web-modeler-websockets"), "    - to:\n        - namespaceSelector:\n            matchLabels:\n              kubernetes.io/metadata.name: \"hub-backend\"\n")
			},
		},
		{
			Name: "TestEgressAllowedNamespacesRuleOrder",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.egress.extraRules[0].to[0].ipBlock.cidr":        "10.20.0.0/16",
				"orchestration.networkPolicy.egress.extraRules[0].to[0].ipBlock.cidr": "10.30.0.0/16",
			}),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-literal.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				for _, name := range allPolicies {
					doc := networkPolicyDoc(t, output, name)
					egress := doc[strings.Index(doc, "  egress:\n"):]
					require.Less(t, strings.Index(egress, "- podSelector: {}"), strings.Index(egress, "k8s-app: kube-dns"))
					require.Less(t, strings.Index(egress, "k8s-app: kube-dns"), strings.Index(egress, "-allowed"))
					require.Less(t, strings.Index(egress, "-allowed"), strings.Index(egress, "10.20.0.0/16"))
				}
				zeebe := networkPolicyDoc(t, output, "camunda-platform-test-zeebe")
				require.Less(t, strings.Index(zeebe, "10.20.0.0/16"), strings.Index(zeebe, "10.30.0.0/16"))
			},
		},
		{
			Name:                    "TestEgressFailOnEmptyNamespaceSelector",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values:                  networkPolicyValues(nil),
			ValuesFiles:             []string{"testdata/networkpolicy-egress-allowed-empty-selector.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "global.networkPolicy.egress.allowedNamespaces has an entry with an empty namespaceSelector")
			},
		},
		{
			Name:                    "TestEgressFailOnNameAndSelector",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled":                                                          "true",
				"optimize.networkPolicy.egress.allowedNamespaces[0].name":                               "db",
				"optimize.networkPolicy.egress.allowedNamespaces[0].namespaceSelector.matchLabels.team": "db",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "optimize.networkPolicy.egress.allowedNamespaces must set exactly one")
			},
		},
		{
			Name:                    "TestEgressFailOnNeitherNameNorSelector",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled": "true",
				"camundaHub.restapi.networkPolicy.egress.allowedNamespaces[0].podSelector.matchLabels.app": "x",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "camundaHub.restapi.networkPolicy.egress.allowedNamespaces must set exactly one")
			},
		},
		{
			Name:                    "TestEgressFailOnEmptyPorts",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values:                  networkPolicyValues(nil),
			ValuesFiles:             []string{"testdata/networkpolicy-egress-allowed-empty-ports.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "global.networkPolicy.egress.allowedNamespaces has an entry with an empty ports list")
			},
		},
		{
			Name:                    "TestEgressFailOnEmptyMatchExpressionsSelector",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values:                  networkPolicyValues(nil),
			ValuesFiles:             []string{"testdata/networkpolicy-egress-allowed-empty-matchexpressions.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "global.networkPolicy.egress.allowedNamespaces has an entry with an empty namespaceSelector")
			},
		},
		{
			Name:        "TestEgressFailOnGlobalPortMissing",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-port-missing.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "missing property 'port'")
			},
		},
		{
			Name:                    "TestEgressFailOnGlobalPortMissingWithoutSchema",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values:                  networkPolicyValues(nil),
			ValuesFiles:             []string{"testdata/networkpolicy-egress-allowed-port-missing.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "global.networkPolicy.egress.allowedNamespaces has a ports entry without port")
			},
		},
		{
			Name:        "TestEgressFailOnComponentPortMissing",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-component-port-missing.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "missing property 'port'")
			},
		},
		{
			Name:                    "TestEgressFailOnComponentPortMissingWithoutSchema",
			RenderTemplateExtraArgs: []string{"--skip-schema-validation"},
			Values:                  networkPolicyValues(nil),
			ValuesFiles:             []string{"testdata/networkpolicy-egress-allowed-component-port-missing.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "connectors.networkPolicy.egress.allowedNamespaces has a ports entry without port")
			},
		},
		{
			Name:        "TestEgressFailOnLegacyWebModelerPortMissing",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-legacy-webmodeler-port-missing.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "camundaHub.restapi.networkPolicy.egress.allowedNamespaces has a ports entry without port")
			},
		},
		{
			Name:        "TestEgressNamedPortAndEndPort",
			Values:      networkPolicyValues(nil),
			ValuesFiles: []string{"testdata/networkpolicy-egress-allowed-named-port.yaml"},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				zeebe := networkPolicyDoc(t, output, "camunda-platform-test-zeebe")
				egress := zeebe[strings.Index(zeebe, "  egress:\n"):]
				require.Contains(t, egress, "kubernetes.io/metadata.name: \"monitoring\"\n      ports:\n        - port: metrics\n          protocol: TCP\n")
				require.Contains(t, egress, "kubernetes.io/metadata.name: \"elastic-system\"\n      ports:\n        - endPort: 9300\n          port: 9200\n          protocol: TCP\n")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func networkPolicyDependencyValues(extra map[string]string) map[string]string {
	values := map[string]string{"orchestration.data.secondaryStorage.type": "elasticsearch"}
	maps.Copy(values, extra)
	return networkPolicyValues(networkPolicyEgress(values))
}

func (s *NetworkPolicyTemplateTest) TestEgressDerivedFromDependencies() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestEgressDependencySameNamespaceAddsNoRule",
			Values: networkPolicyDependencyValues(map[string]string{
				"global.networkPolicy.releaseNamespace":                 "namespace",
				"orchestration.data.secondaryStorage.elasticsearch.url": "http://elasticsearch:9200",
				"identity.externalDatabase.enabled":                     "true",
				"identity.externalDatabase.host":                        "postgres." + s.namespace + ".svc.cluster.local",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policies := networkPoliciesByName(t, output)
				for _, name := range []string{"camunda-platform-test-zeebe", "camunda-platform-test-identity"} {
					require.Lenf(t, policies[name].Spec.Egress, 2, "policy %s", name)
				}
				require.NotContains(t, output, "port: 9200")
				require.NotContains(t, output, "port: 5432")
			},
		},
		{
			Name: "TestEgressDependencySameNamespaceComponentModeAddsPortRule",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url": "http://elasticsearch:9200",
				"identity.externalDatabase.enabled":                     "true",
				"identity.externalDatabase.host":                        "postgres." + s.namespace + ".svc.cluster.local",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				rule := "    - to:\n        - podSelector: {}\n      ports:\n        - protocol: TCP\n          port: %d\n"
				zeebe := networkPolicyDoc(t, output, "camunda-platform-test-zeebe")
				require.Contains(t, zeebe, fmt.Sprintf(rule, 9200))
				require.NotContains(t, zeebe, "port: 5432")
				identity := networkPolicyDoc(t, output, "camunda-platform-test-identity")
				require.Contains(t, identity, fmt.Sprintf(rule, 5432))
				require.NotContains(t, identity, "port: 9200")
				require.Equal(t, 1, strings.Count(zeebe, "podSelector: {}"))
				require.Equal(t, 1, strings.Count(identity, "podSelector: {}"))
				require.NotContains(t, networkPolicyDoc(t, output, "camunda-platform-test-connectors"), "podSelector: {}")
			},
		},
		{
			Name: "TestEgressDependencySameNamespaceComponentModeWithoutPortAddsNoRule",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url": "es://elasticsearch",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "podSelector: {}")
			},
		},
		{
			Name: "TestEgressDependencyComponentModeNoReleaseNamespaceRuleForOtherHosts",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url":               "https://es.example.com",
				"orchestration.networkPolicy.egress.extraRules[0].to[0].ipBlock.cidr": "10.9.0.0/16",
				"orchestration.networkPolicy.egress.extraRules[0].ports[0].port":      "443",
				"identity.externalDatabase.enabled":                                   "true",
				"identity.externalDatabase.host":                                      "postgres.db.svc.cluster.local",
				"camundaHub.restapi.externalDatabase.url":                             "jdbc:postgresql://10.20.30.50/modeler",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				for _, name := range []string{"zeebe", "identity", "web-modeler-restapi"} {
					require.NotContains(t, networkPolicyDoc(t, output, "camunda-platform-test-"+name), "podSelector: {}", name)
				}
			},
		},
		{
			Name: "TestEgressDependencyOtherNamespace",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url": "https://es-http.elastic-system.svc:9200",
				"global.identity.auth.enabled":                          "true",
				"global.identity.keycloak.url.protocol":                 "http",
				"global.identity.keycloak.url.host":                     "keycloak.iam.svc.cluster.local",
				"global.identity.keycloak.url.port":                     "8080",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				zeebe := networkPolicyDoc(t, output, "camunda-platform-test-zeebe")
				require.Contains(t, zeebe, "    - to:\n        - namespaceSelector:\n            matchLabels:\n              kubernetes.io/metadata.name: elastic-system\n      ports:\n        - protocol: TCP\n          port: 9200\n")
				require.Contains(t, zeebe, "kubernetes.io/metadata.name: iam\n      ports:\n        - protocol: TCP\n          port: 8080\n")
				connectors := networkPolicyDoc(t, output, "camunda-platform-test-connectors")
				require.NotContains(t, connectors, "elastic-system")
				require.Contains(t, connectors, "kubernetes.io/metadata.name: iam\n")
				require.NotContains(t, networkPolicyDoc(t, output, "camunda-platform-test-web-modeler-websockets"), "iam")
				require.NotContains(t, output, "blocks all egress")
			},
		},
		{
			Name: "TestEgressDependencyIP",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url": "http://10.20.30.40:9200",
				"camundaHub.restapi.externalDatabase.url":               "jdbc:postgresql://10.20.30.50/modeler",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "    - to:\n        - ipBlock:\n            cidr: 10.20.30.40/32\n      ports:\n        - protocol: TCP\n          port: 9200\n")
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-web-modeler-restapi"), "    - to:\n        - ipBlock:\n            cidr: 10.20.30.50/32\n      ports:\n        - protocol: TCP\n          port: 5432\n")
				require.Equal(t, 1, strings.Count(output, "10.20.30.40/32"))
			},
		},
		{
			Name: "TestEgressDependencyExternalHostnameFails",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url": "https://es.example.com",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "[camunda][error] global.networkPolicy.egress.enabled=true blocks egress from orchestration to orchestration.data.secondaryStorage.elasticsearch.url, host \"es.example.com\", an external DNS name that a NetworkPolicy cannot match. Allow it with an entry of global.networkPolicy.egress.extraRules or orchestration.networkPolicy.egress.extraRules, for example an ipBlock with the addresses of the host on port 443, or an egress allowedNamespaces entry on port 443")
			},
		},
		{
			Name: "TestEgressDependencyExternalOIDCFails",
			Values: networkPolicyDependencyValues(map[string]string{
				"global.identity.auth.enabled":          "true",
				"global.identity.auth.issuerBackendUrl": "https://login.example.com/realms/camunda",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "global.identity.auth.issuerBackendUrl, host \"login.example.com\"")
			},
		},
		{
			Name: "TestEgressDependencyExternalHostnameExtraRuleOnOtherPortFails",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url":               "https://es.example.com",
				"orchestration.networkPolicy.egress.extraRules[0].to[0].ipBlock.cidr": "10.9.0.0/16",
				"orchestration.networkPolicy.egress.extraRules[0].ports[0].port":      "5432",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "es.example.com")
			},
		},
		{
			Name: "TestEgressDependencyExternalHostnameCoveredByExtraRule",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url":               "https://es.example.com",
				"orchestration.networkPolicy.egress.extraRules[0].to[0].ipBlock.cidr": "10.9.0.0/16",
				"orchestration.networkPolicy.egress.extraRules[0].ports[0].port":      "443",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				zeebe := networkPolicyDoc(t, output, "camunda-platform-test-zeebe")
				require.Contains(t, zeebe, "cidr: 10.9.0.0/16")
				require.NotContains(t, zeebe, "es.example.com")
			},
		},
		{
			Name: "TestEgressDependencyExternalHostnameCoveredByAllowedNamespaces",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url": "https://es.example.com",
				"global.networkPolicy.egress.allowedNamespaces[0]":      "egress-proxy",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
			},
		},
		{
			Name: "TestEgressDependencyIgnoredWithoutEgress",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled":                          "true",
				"orchestration.data.secondaryStorage.type":              "elasticsearch",
				"orchestration.data.secondaryStorage.elasticsearch.url": "https://es.example.com",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "egress:")
			},
		},
		{
			Name: "TestEgressDependencyExternalHostnameComponentEgressDisabled",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url": "https://es.example.com",
				"orchestration.networkPolicy.egress.enabled":            "false",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *NetworkPolicyTemplateTest) TestEgressDerivedFromStorageDependencies() {
	namespaceRule := func(namespace, port string) string {
		return "    - to:\n        - namespaceSelector:\n            matchLabels:\n              kubernetes.io/metadata.name: " + namespace + "\n      ports:\n        - protocol: TCP\n          port: " + port + "\n"
	}
	ipRule := func(ip, port string) string {
		return "    - to:\n        - ipBlock:\n            cidr: " + ip + "/32\n      ports:\n        - protocol: TCP\n          port: " + port + "\n"
	}
	externalError := func(component, value, host string) string {
		return "[camunda][error] global.networkPolicy.egress.enabled=true blocks egress from " + component + " to " + value + ", host \"" + host + "\", an external DNS name that a NetworkPolicy cannot match."
	}

	testCases := []testhelpers.TestCase{
		{
			Name: "TestEgressDependencyOpenSearchOtherNamespace",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.type":           "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url": "https://opensearch.search.svc:9201",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), namespaceRule("search", "9201"))
			},
		},
		{
			Name: "TestEgressDependencyOpenSearchIP",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.type":           "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url": "http://10.20.31.40:9201",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), ipRule("10.20.31.40", "9201"))
			},
		},
		{
			Name: "TestEgressDependencyOpenSearchExternalHostnameFails",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.type":           "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url": "https://os.example.com",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), externalError("orchestration", "orchestration.data.secondaryStorage.opensearch.url", "os.example.com"))
			},
		},
		{
			Name: "TestEgressDependencyRDBMSOtherNamespace",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.type":      "rdbms",
				"orchestration.data.secondaryStorage.rdbms.url": "jdbc:postgresql://postgres.db.svc.cluster.local:5433/camunda",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), namespaceRule("db", "5433"))
			},
		},
		{
			Name: "TestEgressDependencyRDBMSIP",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.type":      "rdbms",
				"orchestration.data.secondaryStorage.rdbms.url": "jdbc:postgresql://10.20.32.40/camunda",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), ipRule("10.20.32.40", "5432"))
			},
		},
		{
			Name: "TestEgressDependencyRDBMSExternalHostnameFails",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.type":      "rdbms",
				"orchestration.data.secondaryStorage.rdbms.url": "jdbc:postgresql://pg.example.com:5432/camunda",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), externalError("orchestration", "orchestration.data.secondaryStorage.rdbms.url", "pg.example.com"))
			},
		},
		{
			Name: "TestEgressDependencyOptimizeDatabaseOtherNamespace",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url": "http://elasticsearch:9200",
				"optimize.database.elasticsearch.enabled":               "true",
				"optimize.database.elasticsearch.url.host":              "es-optimize.analytics.svc",
				"optimize.database.elasticsearch.url.port":              "9202",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-optimize"), namespaceRule("analytics", "9202"))
				require.NotContains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "analytics")
			},
		},
		{
			Name: "TestEgressDependencyOptimizeOpenSearchIP",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.type":           "opensearch",
				"orchestration.data.secondaryStorage.opensearch.url": "http://opensearch:9200",
				"optimize.database.elasticsearch.enabled":            "false",
				"optimize.database.opensearch.enabled":               "true",
				"optimize.database.opensearch.url.host":              "10.20.33.40",
				"optimize.database.opensearch.url.port":              "9203",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-optimize"), ipRule("10.20.33.40", "9203"))
				require.NotContains(t, networkPolicyDoc(t, output, "camunda-platform-test-zeebe"), "10.20.33.40")
			},
		},
		{
			Name: "TestEgressDependencyOptimizeDatabaseExternalHostnameFails",
			Values: networkPolicyDependencyValues(map[string]string{
				"orchestration.data.secondaryStorage.elasticsearch.url": "http://elasticsearch:9200",
				"optimize.database.elasticsearch.enabled":               "true",
				"optimize.database.elasticsearch.url.host":              "es-optimize.example.com",
				"optimize.database.elasticsearch.url.port":              "9200",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), externalError("optimize", "optimize.database.elasticsearch.url.host", "es-optimize.example.com"))
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func TestGoldenNetworkPolicies(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	for name, template := range map[string]string{
		"networkpolicy-orchestration":          "templates/orchestration/networkpolicy.yaml",
		"networkpolicy-connectors":             "templates/connectors/networkpolicy.yaml",
		"networkpolicy-identity":               "templates/identity/networkpolicy.yaml",
		"networkpolicy-optimize":               "templates/optimize/networkpolicy.yaml",
		"networkpolicy-web-modeler-restapi":    "templates/web-modeler/networkpolicy-restapi.yaml",
		"networkpolicy-web-modeler-websockets": "templates/web-modeler/networkpolicy-websockets.yaml",
	} {
		suite.Run(t, &utils.TemplateGoldenTest{
			ChartPath:      chartPath,
			Release:        "camunda-platform-test",
			Namespace:      "camunda-platform-test",
			GoldenFileName: name,
			Templates:      []string{template},
			SetValues:      networkPolicyValues(map[string]string{"global.networkPolicy.enabled": "true"}),
		})
		suite.Run(t, &utils.TemplateGoldenTest{
			ChartPath:      chartPath,
			Release:        "camunda-platform-test",
			Namespace:      "camunda-platform-test",
			GoldenFileName: name + "-egress",
			Templates:      []string{template},
			SetValues:      networkPolicyValues(networkPolicyEgress(nil)),
		})
		suite.Run(t, &utils.TemplateGoldenTest{
			ChartPath:      chartPath,
			Release:        "camunda-platform-test",
			Namespace:      "camunda-platform-test",
			GoldenFileName: name + "-allowed-namespaces",
			Templates:      []string{template},
			SetValues:      networkPolicyValues(nil),
			ValuesFiles:    []string{"testdata/networkpolicy-allowed-namespaces.yaml"},
		})
		suite.Run(t, &utils.TemplateGoldenTest{
			ChartPath:      chartPath,
			Release:        "camunda-platform-test",
			Namespace:      "camunda-platform-test",
			GoldenFileName: name + "-egress-allowednamespaces",
			Templates:      []string{template},
			SetValues:      networkPolicyValues(nil),
			ValuesFiles:    []string{"testdata/networkpolicy-egress-allowed-namespaces.yaml"},
		})
	}
}
