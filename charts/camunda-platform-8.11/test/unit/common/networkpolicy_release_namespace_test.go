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
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/yaml"
)

var networkPolicyClientPorts = map[string][]int32{
	"camunda-platform-test-connectors":             {8080},
	"camunda-platform-test-identity":               {8084},
	"camunda-platform-test-optimize":               {8090},
	"camunda-platform-test-web-modeler-restapi":    {8081},
	"camunda-platform-test-web-modeler-websockets": {8060},
	"camunda-platform-test-zeebe":                  {8080, 26500},
}

var networkPolicyCallers = map[string][]string{
	"camunda-platform-test-connectors":             nil,
	"camunda-platform-test-identity":               {"zeebe-broker", "connectors", "optimize", "restapi"},
	"camunda-platform-test-optimize":               nil,
	"camunda-platform-test-web-modeler-restapi":    {"zeebe-broker"},
	"camunda-platform-test-web-modeler-websockets": {"restapi"},
	"camunda-platform-test-zeebe":                  {"connectors", "restapi"},
}

var networkPolicyCamundaPeer = map[string]string{
	"app.kubernetes.io/instance": "camunda-platform-test",
	"app.kubernetes.io/part-of":  "camunda-platform",
}

func networkPolicyPorts(ports []networkingv1.NetworkPolicyPort) []int32 {
	out := []int32{}
	for _, p := range ports {
		out = append(out, p.Port.IntVal)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func networkPolicyIngressPorts(policy networkingv1.NetworkPolicy) []int32 {
	out := []int32{}
	for _, rule := range policy.Spec.Ingress {
		out = append(out, networkPolicyPorts(rule.Ports)...)
	}
	return out
}

// networkPolicyEgressPeers maps the app.kubernetes.io/component label of each release-namespace
// egress peer to its ports.
func networkPolicyEgressPeers(t *testing.T, policy networkingv1.NetworkPolicy) map[string][]int32 {
	t.Helper()
	peers := map[string][]int32{}
	for _, rule := range policy.Spec.Egress {
		for _, peer := range rule.To {
			if peer.NamespaceSelector != nil || peer.IPBlock != nil {
				continue
			}
			require.NotNil(t, peer.PodSelector)
			require.NotEmptyf(t, peer.PodSelector.MatchLabels, "policy %s has an egress rule to every pod", policy.Name)
			peers[peer.PodSelector.MatchLabels["app.kubernetes.io/component"]] = networkPolicyPorts(rule.Ports)
		}
	}
	return peers
}

func networkPolicyPodLabels(t *testing.T, output string) map[string]map[string]string {
	t.Helper()
	pods := map[string]map[string]string{}
	for _, doc := range strings.Split(output, "\n---") {
		var meta metav1.TypeMeta
		require.NoError(t, yaml.Unmarshal([]byte(doc), &meta))
		switch meta.Kind {
		case "Deployment":
			var d appsv1.Deployment
			require.NoError(t, yaml.Unmarshal([]byte(doc), &d))
			pods[d.Name] = d.Spec.Template.Labels
		case "StatefulSet":
			var sts appsv1.StatefulSet
			require.NoError(t, yaml.Unmarshal([]byte(doc), &sts))
			pods[sts.Name] = sts.Spec.Template.Labels
		}
	}
	return pods
}

func (s *NetworkPolicyTemplateTest) TestReleaseNamespaceRules() {
	egressValues := networkPolicyValues(networkPolicyEgress(nil))
	namespaceMode := networkPolicyValues(networkPolicyEgress(map[string]string{"global.networkPolicy.releaseNamespace": "namespace"}))

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, []testhelpers.TestCase{
		{
			Name:   "TestOrchestrationClusterPortsOnlyFromOrchestrationPods",
			Values: egressValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policy := networkPoliciesByName(t, output)["camunda-platform-test-zeebe"]
				found := false
				for _, rule := range policy.Spec.Ingress {
					ports := networkPolicyPorts(rule.Ports)
					if !containsPort(ports, 26501) && !containsPort(ports, 26502) {
						continue
					}
					found = true
					require.Equal(t, []int32{26501, 26502}, ports)
					require.Len(t, rule.From, 1)
					require.Nil(t, rule.From[0].NamespaceSelector)
					require.Equal(t, policy.Spec.PodSelector.MatchLabels, rule.From[0].PodSelector.MatchLabels)
				}
				require.True(t, found, "no ingress rule for the Orchestration cluster ports")
			},
		},
		{
			Name:   "TestCallersReachOnlyClientPorts",
			Values: egressValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policies := networkPoliciesByName(t, output)
				require.Len(t, policies, len(networkPolicyClientPorts))
				for name, policy := range policies {
					callers := map[string][]int32{}
					for _, rule := range policy.Spec.Ingress {
						for _, peer := range rule.From {
							require.Nilf(t, peer.NamespaceSelector, "policy %s", name)
							component := peer.PodSelector.MatchLabels["app.kubernetes.io/component"]
							if component == policy.Spec.PodSelector.MatchLabels["app.kubernetes.io/component"] {
								continue
							}
							require.Equalf(t, "camunda-platform-test", peer.PodSelector.MatchLabels["app.kubernetes.io/instance"], "policy %s", name)
							callers[component] = networkPolicyPorts(rule.Ports)
						}
					}
					expected := map[string][]int32{}
					for _, caller := range networkPolicyCallers[name] {
						expected[caller] = networkPolicyClientPorts[name]
					}
					require.Equalf(t, expected, callers, "policy %s", name)
				}
			},
		},
		{
			Name:   "TestCallersOnlyWithEgressOff",
			Values: networkPolicyValues(map[string]string{"global.networkPolicy.enabled": "true"}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policies := networkPoliciesByName(t, output)
				identity := policies["camunda-platform-test-identity"].Spec.Ingress
				require.Len(t, identity, 1)
				var callers []string
				for _, peer := range identity[0].From {
					callers = append(callers, peer.PodSelector.MatchLabels["app.kubernetes.io/component"])
				}
				require.ElementsMatch(t, networkPolicyCallers["camunda-platform-test-identity"], callers)
				require.NotContains(t, callers, "websockets")
				require.Empty(t, policies["camunda-platform-test-connectors"].Spec.Ingress)
				require.Contains(t, networkPolicyDoc(t, output, "camunda-platform-test-connectors"), "  ingress: []\n")
				require.NotContains(t, output, "app.kubernetes.io/instance: \"camunda-platform-test\"\n              app.kubernetes.io/part-of: camunda-platform\n      ports:")
			},
		},
		{
			Name: "TestIngressSkipsDisabledCaller",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled": "true",
				"optimize.enabled":             "false",
				"camundaHub.enabled":           "false",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				identity := networkPoliciesByName(t, output)["camunda-platform-test-identity"].Spec.Ingress
				require.Len(t, identity, 1)
				var callers []string
				for _, peer := range identity[0].From {
					callers = append(callers, peer.PodSelector.MatchLabels["app.kubernetes.io/component"])
				}
				require.ElementsMatch(t, []string{"zeebe-broker", "connectors"}, callers)
			},
		},
		{
			Name:   "TestManagementPortsNotOpenInsideNamespace",
			Values: egressValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				management := map[string]int32{
					"camunda-platform-test-zeebe":               9600,
					"camunda-platform-test-identity":            8082,
					"camunda-platform-test-optimize":            8092,
					"camunda-platform-test-web-modeler-restapi": 8091,
				}
				policies := networkPoliciesByName(t, output)
				for name, port := range management {
					require.NotContainsf(t, networkPolicyIngressPorts(policies[name]), port, "policy %s", name)
				}
			},
		},
		{
			Name:   "TestManagementPortAllowedThroughExtraRules",
			Values: networkPolicyValues(networkPolicyEgress(nil)),
			RenderTemplateExtraArgs: []string{
				"--set-json", `global.networkPolicy.ingress.extraRules=[{"from":[{"podSelector":{"matchLabels":{"app.kubernetes.io/name":"prometheus"}}}],"ports":[{"protocol":"TCP","port":9600}]}]`,
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, networkPolicyIngressPorts(networkPoliciesByName(t, output)["camunda-platform-test-zeebe"]), int32(9600))
			},
		},
		{
			Name:   "TestNoNamespaceWidePeerByDefault",
			Values: egressValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.NotContains(t, output, "podSelector: {}")
			},
		},
		{
			Name:   "TestEgressLimitedToCalledComponents",
			Values: egressValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				expected := map[string]map[string][]int32{
					"camunda-platform-test-zeebe": {
						"zeebe-broker": {26501, 26502},
						"identity":     {8084},
						"restapi":      {8081},
					},
					"camunda-platform-test-connectors": {
						"zeebe-broker": {8080, 26500},
						"identity":     {8084},
					},
					"camunda-platform-test-identity": {},
					"camunda-platform-test-optimize": {
						"identity": {8084},
					},
					"camunda-platform-test-web-modeler-restapi": {
						"zeebe-broker": {8080, 26500},
						"identity":     {8084},
						"websockets":   {8060},
					},
					"camunda-platform-test-web-modeler-websockets": {},
				}
				policies := networkPoliciesByName(t, output)
				require.Len(t, policies, len(expected))
				for name, peers := range expected {
					require.Equalf(t, peers, networkPolicyEgressPeers(t, policies[name]), "policy %s", name)
				}
			},
		},
		{
			Name:   "TestPeerSelectorsMatchComponentPods",
			Values: egressValues,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				pods := networkPolicyPodLabels(t, output)
				camunda := labels.SelectorFromSet(networkPolicyCamundaPeer)
				for name, podLabels := range pods {
					require.Truef(t, camunda.Matches(labels.Set(podLabels)), "pods of %s do not match the Camunda peer selector", name)
				}
				for name, policy := range networkPoliciesByName(t, output) {
					for _, rule := range policy.Spec.Egress {
						for _, peer := range rule.To {
							if peer.NamespaceSelector != nil {
								continue
							}
							selector := labels.SelectorFromSet(peer.PodSelector.MatchLabels)
							matched := false
							for _, podLabels := range pods {
								matched = matched || selector.Matches(labels.Set(podLabels))
							}
							require.Truef(t, matched, "egress peer %v of %s matches no pod", peer.PodSelector.MatchLabels, name)
						}
					}
				}
			},
		},
		{
			Name: "TestEgressSkipsDisabledCallee",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"identity.enabled":   "false",
				"camundaHub.enabled": "false",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policies := networkPoliciesByName(t, output)
				require.Equal(t, map[string][]int32{"zeebe-broker": {8080, 26500}}, networkPolicyEgressPeers(t, policies["camunda-platform-test-connectors"]))
				require.Equal(t, map[string][]int32{"zeebe-broker": {26501, 26502}}, networkPolicyEgressPeers(t, policies["camunda-platform-test-zeebe"]))
			},
		},
		{
			Name:   "TestNamespaceModeKeepsNamespaceWideRules",
			Values: namespaceMode,
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policies := networkPoliciesByName(t, output)
				require.Len(t, policies, len(networkPolicyClientPorts))
				for name, policy := range policies {
					require.Lenf(t, policy.Spec.Ingress, 1, "policy %s", name)
					require.Empty(t, policy.Spec.Ingress[0].From[0].PodSelector.MatchLabels, name)
					require.Empty(t, policy.Spec.Egress[0].To[0].PodSelector.MatchLabels, name)
					require.Nil(t, policy.Spec.Egress[0].Ports, name)
				}
				require.Equal(t, []int32{8080, 9600, 26500, 26501, 26502}, networkPolicyIngressPorts(policies["camunda-platform-test-zeebe"]))
			},
		},
		{
			Name: "TestPolicyPortsFollowServicePorts",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{
				"orchestration.service.httpPort": "8888",
			})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policies := networkPoliciesByName(t, output)
				ingressPorts := networkPolicyIngressPorts(policies["camunda-platform-test-zeebe"])
				sort.Slice(ingressPorts, func(i, j int) bool { return ingressPorts[i] < ingressPorts[j] })
				require.Equal(t, []int32{8888, 26500, 26501, 26502}, ingressPorts)
				require.Equal(t, map[string][]int32{
					"zeebe-broker": {8888, 26500},
					"identity":     {8084},
				}, networkPolicyEgressPeers(t, policies["camunda-platform-test-connectors"]))
			},
		},
		{
			Name: "TestPolicyPortsAreServiceTargetPorts",
			Values: networkPolicyValues(map[string]string{
				"global.networkPolicy.enabled":              "true",
				"global.networkPolicy.releaseNamespace":     "namespace",
				"connectors.service.serverPort":             "8889",
				"identity.service.port":                     "8000",
				"identity.service.metricsPort":              "8001",
				"optimize.service.port":                     "8002",
				"optimize.service.managementPort":           "8003",
				"camundaHub.restapi.service.port":           "8004",
				"camundaHub.restapi.service.managementPort": "8005",
				"camundaHub.websockets.service.port":        "8006",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				policies := networkPoliciesByName(t, output)
				services := map[string][]int32{}
				for _, doc := range strings.Split(output, "\n---") {
					var svc corev1.Service
					if yaml.Unmarshal([]byte(doc), &svc) != nil || svc.Kind != "Service" {
						continue
					}
					for _, port := range svc.Spec.Ports {
						services[svc.Name] = append(services[svc.Name], port.TargetPort.IntVal)
					}
				}
				for _, name := range []string{
					"camunda-platform-test-connectors",
					"camunda-platform-test-identity",
					"camunda-platform-test-optimize",
					"camunda-platform-test-web-modeler-restapi",
					"camunda-platform-test-web-modeler-websockets",
				} {
					targetPorts := services[name]
					sort.Slice(targetPorts, func(i, j int) bool { return targetPorts[i] < targetPorts[j] })
					require.NotEmptyf(t, targetPorts, "service %s", name)
					require.Equalf(t, targetPorts, networkPolicyIngressPorts(policies[name]), "policy %s", name)
				}
				require.Equal(t, []int32{8889}, services["camunda-platform-test-connectors"])
				require.Equal(t, []int32{8082, 8084}, services["camunda-platform-test-identity"])
			},
		},
		{
			Name:   "TestNamespaceModeWarning",
			Values: networkPolicyValues(networkPolicyEgress(map[string]string{"global.networkPolicy.releaseNamespace": "namespace", "global.identity.auth.enabled": "true"})),
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)
				require.Contains(t, output, "blocks all egress except the release namespace and DNS")
			},
		},
		{
			Name:   "TestFailOnUnknownReleaseNamespaceMode",
			Values: networkPolicyValues(map[string]string{"global.networkPolicy.enabled": "true", "global.networkPolicy.releaseNamespace": "pod"}),
			Verifier: func(t *testing.T, output string, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "global.networkPolicy.releaseNamespace must be one of component or namespace")
			},
		},
	})
}

func containsPort(ports []int32, port int32) bool {
	for _, p := range ports {
		if p == port {
			return true
		}
	}
	return false
}
