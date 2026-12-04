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

package operate

import (
	"camunda-platform/test/unit/testhelpers"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/k8s"
	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type configMapTemplateTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestConfigMapTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &configMapTemplateTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/operate/configmap.yaml"},
	})
}

func (s *configMapTemplateTest) TestContainerShouldAddContextPath() {
	// given
	options := &helm.Options{
		SetValues: map[string]string{
			"operate.contextPath": "/operate",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.namespace),
		ExtraArgs:      map[string][]string{"install": {"--debug"}},
	}

	// when
	output := helm.RenderTemplate(s.T(), options, s.chartPath, s.release, s.templates)
	var configmap corev1.ConfigMap
	var configmapApplication OperateConfigYAML
	helm.UnmarshalK8SYaml(s.T(), output, &configmap)

	err := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
	if err != nil {
		s.Fail("Failed to unmarshal yaml. error=", err)
	}

	// then
	s.Require().Equal("/operate", configmapApplication.Server.Servlet.ContextPath)
}

func (s *configMapTemplateTest) TestContainerShouldDisableOperateIntegration() {
	// given
	options := &helm.Options{
		SetValues: map[string]string{
			"global.identity.auth.enabled": "false",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.namespace),
		ExtraArgs:      map[string][]string{"install": {"--debug"}},
	}

	// when
	output := helm.RenderTemplate(s.T(), options, s.chartPath, s.release, s.templates)
	var configmap corev1.ConfigMap
	var configmapApplication OperateConfigYAML
	helm.UnmarshalK8SYaml(s.T(), output, &configmap)

	err := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
	if err != nil {
		s.Fail("Failed to unmarshal yaml. error=", err)
	}

	// then
	s.Require().Equal("auth", configmapApplication.Spring.Profiles.Active)
}
func (s *configMapTemplateTest) TestOperateMultiTenancyEnabled() {
	// given
	options := &helm.Options{
		SetValues: map[string]string{
			"global.multitenancy.enabled": "true",
			"identityPostgresql.enabled":  "true",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.namespace),
	}

	// when
	output := helm.RenderTemplate(s.T(), options, s.chartPath, s.release, s.templates)
	var configmap corev1.ConfigMap
	var configmapApplication OperateConfigYAML
	helm.UnmarshalK8SYaml(s.T(), output, &configmap)

	err := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
	if err != nil {
		s.Fail("Failed to unmarshal yaml. error=", err)
	}

	// then
	s.Require().Equal("true", configmapApplication.CamundaOperate.MultiTenancy.Enabled)
}
func (s *configMapTemplateTest) TestRedirectRootUrlTrimsComplexSuffixes() {
	// given
	options := &helm.Options{
		SetValues: map[string]string{
			"operate.contextPath": "/camunda/operate",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.namespace),
		ExtraArgs:      map[string][]string{"install": {"--debug"}},
	}

	// when
	output := helm.RenderTemplate(s.T(), options, s.chartPath, s.release, s.templates)
	var configmap corev1.ConfigMap
	var configmapApplication OperateConfigYAML
	helm.UnmarshalK8SYaml(s.T(), output, &configmap)

	err := yaml.Unmarshal([]byte(configmap.Data["application.yaml"]), &configmapApplication)
	if err != nil {
		s.Fail("Failed to unmarshal yaml. error=", err)
	}

	// then
	s.Require().Equal("http://localhost:8081", configmapApplication.CamundaOperate.Identity.RedirectRootUrl)
}

func (s *configMapTemplateTest) TestExtraConfigurationSpringConfigImports() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestExtraConfigurationImportsConfigDataFiles",
			ValuesFiles: []string{
				"testdata/extra-configuration.yaml",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				s.Require().Contains(configmap.Data, "indices-config.yaml")
				s.Require().Contains(configmap.Data, "log4j2.xml")

				imports := springConfigImports(s.T(), configmap.Data["application.yaml"])
				s.Require().Equal(
					[]string{"optional:file:/usr/local/operate/config/indices-config.yaml"},
					imports,
				)
			},
		},
		{
			Name: "TestNoExtraConfigurationHasNoSpringConfigImport",
			Verifier: func(t *testing.T, output string, err error) {
				var configmap corev1.ConfigMap
				helm.UnmarshalK8SYaml(t, output, &configmap)

				imports := springConfigImports(s.T(), configmap.Data["application.yaml"])
				s.Require().Empty(imports)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

// springConfigImports extracts the spring.config.import entries from the rendered application.yaml.
func springConfigImports(t *testing.T, applicationYAML string) []string {
	var application map[string]interface{}
	err := yaml.Unmarshal([]byte(applicationYAML), &application)
	require.NoError(t, err)

	spring, ok := application["spring"].(map[string]interface{})
	if !ok {
		return nil
	}
	config, ok := spring["config"].(map[string]interface{})
	if !ok {
		return nil
	}
	rawImports, ok := config["import"].([]interface{})
	if !ok {
		return nil
	}
	imports := make([]string, 0, len(rawImports))
	for _, rawImport := range rawImports {
		imports = append(imports, rawImport.(string))
	}
	return imports
}
