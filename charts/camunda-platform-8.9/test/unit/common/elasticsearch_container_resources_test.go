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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

func TestElasticsearchContainersSetResources(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	for name, extra := range map[string]map[string]string{
		"defaults": {},
		"all init containers": {
			"elasticsearch.sysctlImage.enabled":       "true",
			"elasticsearch.volumePermissions.enabled": "true",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			set := map[string]string{
				"elasticsearch.enabled":                    "true",
				"elasticsearch.data.replicaCount":          "1",
				"elasticsearch.coordinating.replicaCount":  "1",
				"elasticsearch.ingest.enabled":             "true",
				"elasticsearch.ingest.replicaCount":        "1",
				"orchestration.data.secondaryStorage.type": "elasticsearch",
			}
			for k, v := range extra {
				set[k] = v
			}
			for _, role := range []string{"master", "data", "coordinating", "ingest"} {
				out := helm.RenderTemplate(t, &helm.Options{SetValues: set}, chartPath, "camunda-platform-test",
					[]string{"charts/elasticsearch/templates/" + role + "/statefulset.yaml"})
				var sts appsv1.StatefulSet
				helm.UnmarshalK8SYaml(t, out, &sts)

				containers := append(append([]corev1.Container{}, sts.Spec.Template.Spec.InitContainers...), sts.Spec.Template.Spec.Containers...)
				require.NotEmpty(t, containers, role)
				for _, c := range containers {
					for _, r := range []corev1.ResourceName{corev1.ResourceCPU, corev1.ResourceMemory} {
						assert.Contains(t, c.Resources.Requests, r, "%s/%s: requests.%s", role, c.Name, r)
						assert.Contains(t, c.Resources.Limits, r, "%s/%s: limits.%s", role, c.Name, r)
					}
				}
			}
		})
	}
}
