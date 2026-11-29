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

package camunda

import (
	"camunda-platform/test/unit/testhelpers"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/yaml"
)

func (s *NetworkPolicyTemplateTest) TestOrchestrationPolicySelectsZonedBrokers() {
	zoned := map[string]string{
		"global.networkPolicy.enabled":                         "true",
		"orchestration.partitioning.scheme":                    "zone-aware",
		"orchestration.partitioning.zone":                      "zone-a",
		"orchestration.partitioning.zones[0].name":             "zone-a",
		"orchestration.partitioning.zones[0].numberOfBrokers":  "1",
		"orchestration.partitioning.zones[0].numberOfReplicas": "1",
		"orchestration.partitioning.zones[0].priority":         "100",
	}
	withGlobalZoneLabel := networkPolicyValues(zoned)
	withGlobalZoneLabel["global.labels.camunda\\.io/zone"] = "region-1"
	withKeepUnzoned := networkPolicyValues(withGlobalZoneLabel)
	withKeepUnzoned["orchestration.partitioning.keepUnzonedBrokers"] = "true"

	verifier := func(t *testing.T, output string, err error) {
		require.NoError(t, err)
		var policy *networkingv1.NetworkPolicy
		var statefulSets []appsv1.StatefulSet
		for _, doc := range strings.Split(output, "\n---") {
			var meta metav1.TypeMeta
			require.NoError(t, yaml.Unmarshal([]byte(doc), &meta))
			switch meta.Kind {
			case "NetworkPolicy":
				var np networkingv1.NetworkPolicy
				require.NoError(t, yaml.Unmarshal([]byte(doc), &np))
				if np.Name == "camunda-platform-test-zeebe" {
					policy = &np
				}
			case "StatefulSet":
				var sts appsv1.StatefulSet
				require.NoError(t, yaml.Unmarshal([]byte(doc), &sts))
				if strings.HasPrefix(sts.Name, "camunda-platform-test-zeebe") {
					statefulSets = append(statefulSets, sts)
				}
			}
		}
		require.NotNil(t, policy)
		require.NotEmpty(t, statefulSets)
		selector, err := metav1.LabelSelectorAsSelector(&policy.Spec.PodSelector)
		require.NoError(t, err)
		for _, sts := range statefulSets {
			require.Truef(t, selector.Matches(labels.Set(sts.Spec.Template.Labels)),
				"policy selector %v does not match pods of %s (%v)", selector, sts.Name, sts.Spec.Template.Labels)
		}
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, []testhelpers.TestCase{
		{Name: "ZoneAware", Values: networkPolicyValues(zoned), Verifier: verifier},
		{Name: "WithGlobalZoneLabel", Values: withGlobalZoneLabel, Verifier: verifier},
		{Name: "WithGlobalZoneLabelAndKeepUnzonedBrokers", Values: withKeepUnzoned, Verifier: verifier},
	})
}
