// secretstore_physical_tenant_id_test.go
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

type secretStorePhysicalTenantIDTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestSecretStorePhysicalTenantIDTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &secretStorePhysicalTenantIDTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/orchestration/configmap.yaml"},
	})
}

func (s *secretStorePhysicalTenantIDTest) physicalTenantIDs(output string) []string {
	var configmap corev1.ConfigMap
	helm.UnmarshalK8SYaml(s.T(), output, &configmap)
	var config struct {
		Camunda struct {
			PhysicalTenants map[string]any `yaml:"physical-tenants"`
		} `yaml:"camunda"`
	}
	s.Require().NoError(yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &config))
	ids := make([]string, 0, len(config.Camunda.PhysicalTenants))
	for id := range config.Camunda.PhysicalTenants {
		ids = append(ids, id)
	}
	return ids
}

func (s *secretStorePhysicalTenantIDTest) TestPhysicalTenantID() {
	testCases := []testhelpers.TestCase{
		{
			Name:     "Lowercase alphanumeric physical tenant id renders unchanged into camunda.physical-tenants",
			Template: "templates/orchestration/configmap.yaml",
			Values: mergeValues(secretStoreBaseValues(), map[string]string{
				"orchestration.secretStore.physicalTenants.tenanta.aws.default.region": "us-east-1",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().NoError(err)
				s.Require().Equal([]string{"tenanta"}, s.physicalTenantIDs(output))
			},
		},
	}
	for _, tc := range []struct{ name, tenantID, normalisedID string }{
		{"dashed", "tenant-a", "tenanta"},
		{"underscored", "tenant_a", "tenanta"},
		{"capitalised", "TenantA", "tenanta"},
	} {
		testCases = append(testCases, testhelpers.TestCase{
			Name:     "A " + tc.name + " physical tenant id fails naming the normalised id",
			Template: "templates/orchestration/configmap.yaml",
			Values: mergeValues(secretStoreBaseValues(), map[string]string{
				"orchestration.secretStore.physicalTenants." + tc.tenantID + ".aws.default.region": "us-east-1",
			}),
			Verifier: func(t *testing.T, output string, err error) {
				s.Require().Error(err)
				s.Require().Contains(err.Error(), "orchestration.secretStore.physicalTenants."+tc.tenantID+": physical tenant ids must be lowercase alphanumeric")
				s.Require().Contains(err.Error(), "Rename it to '"+tc.normalisedID+"', the id Camunda 8.10 registered it under")
			},
		})
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}
