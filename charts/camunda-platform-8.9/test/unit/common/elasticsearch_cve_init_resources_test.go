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
	"path/filepath"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

func TestElasticsearchCVEInitContainerResources(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	for _, role := range []string{"master", "data", "coordinating", "ingest"} {
		for _, tc := range []struct {
			name      string
			values    map[string]string
			wantCPU   string
			wantNoRes bool
		}{
			{"explicit resources win", map[string]string{
				"resourcesPreset":        "large",
				"resources.requests.cpu": "123m", "resources.limits.cpu": "456m",
			}, "123m", false},
			{"preset fallback", map[string]string{"resources": "null", "resourcesPreset": "nano"}, "100m", false},
			{"preset none omits resources", map[string]string{"resources": "null", "resourcesPreset": "none"}, "", true},
		} {
			t.Run(role+"/"+tc.name, func(t *testing.T) {
				t.Parallel()
				set := map[string]string{
					"elasticsearch.enabled":                    "true",
					"orchestration.data.secondaryStorage.type": "elasticsearch",
					"elasticsearch.data.replicaCount":          "1",
					"elasticsearch.coordinating.replicaCount":  "1",
					"elasticsearch.ingest.enabled":             "true",
					"elasticsearch.ingest.replicaCount":        "1",
				}
				for k, v := range tc.values {
					set["elasticsearch."+role+"."+k] = v
				}
				out := helm.RenderTemplate(t, &helm.Options{SetValues: set}, chartPath, "camunda-platform-test",
					[]string{"charts/elasticsearch/templates/" + role + "/statefulset.yaml"})
				var sts appsv1.StatefulSet
				helm.UnmarshalK8SYaml(t, out, &sts)

				var init *corev1.Container
				for i := range sts.Spec.Template.Spec.InitContainers {
					if sts.Spec.Template.Spec.InitContainers[i].Name == "install-cve-jvm-options" {
						init = &sts.Spec.Template.Spec.InitContainers[i]
					}
				}
				require.NotNil(t, init, "install-cve-jvm-options must render")
				if tc.wantNoRes {
					require.Empty(t, init.Resources.Requests)
					require.Empty(t, init.Resources.Limits)
					return
				}
				require.Equal(t, tc.wantCPU, init.Resources.Requests.Cpu().String())
			})
		}
	}
}
