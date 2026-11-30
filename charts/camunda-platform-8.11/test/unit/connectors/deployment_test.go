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

package connectors

import (
	"camunda-platform/test/unit/testhelpers"
	"os"
	"path/filepath"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gopkg.in/yaml.v3"
	appsv1 "k8s.io/api/apps/v1"
)

type DeploymentTemplateTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestDeploymentTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &DeploymentTemplateTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/connectors/deployment.yaml"},
	})
}

// TODO/FIXME: currently Connectors don't support name override

func (s *DeploymentTemplateTest) TestDifferentValuesInputs() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestContainerSetPodLabels",
			Values: map[string]string{
				"connectors.enabled":       "true",
				"connectors.podLabels.foo": "bar",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				s.Require().Equal("bar", deployment.Spec.Template.Labels["foo"])
			},
		}, {
			Name: "TestContainerSetPodAnnotations",
			Values: map[string]string{
				"connectors.enabled":            "true",
				"connectors.podAnnotations.foo": "bar",
				"connectors.podAnnotations.foz": "baz",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				s.Require().Equal("bar", deployment.Spec.Template.Annotations["foo"])
				s.Require().Equal("baz", deployment.Spec.Template.Annotations["foz"])
			},
		}, {
			Name:        "TestContainerSetPodLabelsAndAnnotationsWithTemplating",
			ValuesFiles: []string{filepath.Join(s.chartPath, "test/unit/connectors/testdata/values-templated-labels.yaml")},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then - verify templating is evaluated
				s.Require().Equal("camunda-platform-test", deployment.Spec.Template.Labels["release"])
				s.Require().Equal("camunda-platform-test", deployment.Spec.Template.Annotations["release"])
			},
		}, {
			Name: "TestContainerSetGlobalAnnotations",
			Values: map[string]string{
				"connectors.enabled":     "true",
				"global.annotations.foo": "bar",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				s.Require().Equal("bar", deployment.Annotations["foo"])
			},
		}, {
			Name: "TestContainerSetImageNameGlobalRegistry",
			Values: map[string]string{
				"connectors.enabled":          "true",
				"global.image.registry":       "global.custom.registry.io",
				"connectors.image.registry":   "",
				"connectors.image.tag":        "snapshot",
				"connectors.image.repository": "connectors/connectors-bundle",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				container := deployment.Spec.Template.Spec.Containers[0]
				s.Require().Equal("global.custom.registry.io/connectors/connectors-bundle:snapshot", container.Image)
			},
		}, {
			Name: "TestContainerSetImagePullSecretsGlobal",
			Values: map[string]string{
				"connectors.enabled":               "true",
				"global.image.pullSecrets[0].name": "SecretName",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				s.Require().Equal("SecretName", deployment.Spec.Template.Spec.ImagePullSecrets[0].Name)
			},
		}, {
			Name: "TestContainerSetImagePullSecretsSubChart",
			Values: map[string]string{
				"connectors.enabled":                   "true",
				"global.image.pullSecrets[0].name":     "SecretName",
				"connectors.image.pullSecrets[0].name": "SecretNameSubChart",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				s.Require().Equal("SecretNameSubChart", deployment.Spec.Template.Spec.ImagePullSecrets[0].Name)
			},
		}, {
			Name: "TestContainerOverwriteImageTag",
			Values: map[string]string{
				"connectors.enabled":   "true",
				"connectors.image.tag": "a.b.c",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				expectedContainerImage := "camunda/connectors-bundle:a.b.c"
				containers := deployment.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))
				s.Require().Equal(expectedContainerImage, containers[0].Image)
			},
		}, {
			Name:        "TestVersionLabelUsesImageTagFromDigestOverlay",
			ValuesFiles: []string{filepath.Join(s.chartPath, "values-digest.yaml")},
			Values: map[string]string{
				"connectors.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var overlay struct {
					Connectors struct {
						Image struct {
							Tag    string `yaml:"tag"`
							Digest string `yaml:"digest"`
						} `yaml:"image"`
					} `yaml:"connectors"`
				}
				content, readErr := os.ReadFile(filepath.Join(s.chartPath, "values-digest.yaml"))
				s.Require().NoError(readErr)
				s.Require().NoError(yaml.Unmarshal(content, &overlay))

				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				s.Require().Equal("camunda/connectors-bundle@"+overlay.Connectors.Image.Digest, deployment.Spec.Template.Spec.Containers[0].Image)
				s.Require().Equal(overlay.Connectors.Image.Tag, deployment.Labels["app.kubernetes.io/version"])
				s.Require().Equal(overlay.Connectors.Image.Tag, deployment.Spec.Template.Labels["app.kubernetes.io/version"])
			},
		}, {
			Name: "TestVersionLabelUsesAppVersionWhenOnlyDigestIsSet",
			Values: map[string]string{
				"connectors.enabled":      "true",
				"connectors.image.tag":    "",
				"connectors.image.digest": "sha256:aaa111",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				s.Require().Equal("8.11.x", deployment.Labels["app.kubernetes.io/version"])
				s.Require().Equal("8.11.x", deployment.Spec.Template.Labels["app.kubernetes.io/version"])
			},
		}, {
			Name: "TestVersionLabelUsesAppVersionWhenImageTagIsNotAValidLabelValue",
			Values: map[string]string{
				"connectors.enabled":      "true",
				"connectors.image.tag":    strings.Repeat("a", 64),
				"connectors.image.digest": "sha256:aaa111",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				s.Require().Equal("8.11.x", deployment.Labels["app.kubernetes.io/version"])
				s.Require().Equal("8.11.x", deployment.Spec.Template.Labels["app.kubernetes.io/version"])
			},
		}, {
			Name: "TestContainerSetContainerCommand",
			Values: map[string]string{
				"connectors.enabled":    "true",
				"connectors.command[0]": "printenv",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				containers := deployment.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))
				s.Require().Equal(1, len(containers[0].Command))
				s.Require().Equal("printenv", containers[0].Command[0])
			},
		}, {
			Name: "TestContainerSetServiceAccountName",
			Values: map[string]string{
				"connectors.enabled":             "true",
				"connectors.serviceAccount.name": "accName",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				serviceAccName := deployment.Spec.Template.Spec.ServiceAccountName
				s.Require().Equal("accName", serviceAccName)
			},
		}, {
			Name: "TestPodOmitsAutomountServiceAccountTokenByDefault",
			Values: map[string]string{
				"connectors.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(t, output, &deployment)

				require.Nil(t, deployment.Spec.Template.Spec.AutomountServiceAccountToken)
			},
		}, {
			Name: "TestPodDisablesAutomountServiceAccountToken",
			Values: map[string]string{
				"connectors.enabled":                      "true",
				"connectors.automountServiceAccountToken": "false",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(t, output, &deployment)

				require.NotNil(t, deployment.Spec.Template.Spec.AutomountServiceAccountToken)
				require.False(t, *deployment.Spec.Template.Spec.AutomountServiceAccountToken)
			},
		}, {
			Name: "TestPodEnablesAutomountServiceAccountToken",
			Values: map[string]string{
				"connectors.enabled":                      "true",
				"connectors.automountServiceAccountToken": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				require.NoError(t, err)

				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(t, output, &deployment)

				require.NotNil(t, deployment.Spec.Template.Spec.AutomountServiceAccountToken)
				require.True(t, *deployment.Spec.Template.Spec.AutomountServiceAccountToken)
			},
		}, {
			Name: "TestPodSetSecurityContext",
			Values: map[string]string{
				"connectors.enabled":                      "true",
				"connectors.podSecurityContext.runAsUser": "1000",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				securityContext := deployment.Spec.Template.Spec.SecurityContext
				s.Require().EqualValues(1000, *securityContext.RunAsUser)
			},
		}, {
			Name: "TestContainerSetSecurityContext",
			Values: map[string]string{
				"connectors.enabled":                             "true",
				"connectors.containerSecurityContext.privileged": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				securityContext := deployment.Spec.Template.Spec.Containers[0].SecurityContext
				s.Require().True(*securityContext.Privileged)
			},
		}, {
			// https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/#nodeselector
			Name: "TestContainerSetNodeSelector",
			Values: map[string]string{
				"connectors.enabled":               "true",
				"connectors.nodeSelector.disktype": "ssd",
				"connectors.nodeSelector.cputype":  "arm",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				s.Require().Equal("ssd", deployment.Spec.Template.Spec.NodeSelector["disktype"])
				s.Require().Equal("arm", deployment.Spec.Template.Spec.NodeSelector["cputype"])
			},
		}, {
			// affinity:
			//	nodeAffinity:
			//	 requiredDuringSchedulingIgnoredDuringExecution:
			//	   nodeSelectorTerms:
			//	   - matchExpressions:
			//		 - key: kubernetes.io/e2e-az-name
			//		   operator: In
			//		   values:
			//		   - e2e-az1
			//		   - e2e-az2
			//	 preferredDuringSchedulingIgnoredDuringExecution:
			//	 - weight: 1
			//	   preference:
			//		 matchExpressions:
			//		 - key: another-node-label-key
			//		   operator: In
			//		   values:
			//		   - another-node-label-value

			// https://kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration
			// tolerations:
			//   - key: "key1"
			//     operator: "Equal"
			//     value: "value1"
			//     effect: "NoSchedule"
			Name: "TestContainerSetAffinity",
			Values: map[string]string{
				"connectors.enabled": "true",
				"connectors.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[0].matchexpressions[0].key":       "kubernetes.io/e2e-az-name",
				"connectors.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[0].matchexpressions[0].operator":  "In",
				"connectors.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[0].matchexpressions[0].values[0]": "e2e-a1",
				"connectors.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[0].matchexpressions[0].values[1]": "e2e-a2",
				"connectors.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[0].weight":                                         "1",
				"connectors.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[0].preference.matchExpressions[0].key":             "another-node-label-key",
				"connectors.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[0].preference.matchExpressions[0].operator":        "In",
				"connectors.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution[0].preference.matchExpressions[0].values[0]":       "another-node-label-value",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				nodeAffinity := deployment.Spec.Template.Spec.Affinity.NodeAffinity
				s.Require().NotNil(nodeAffinity)

				nodeSelectorTerm := nodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms[0]
				s.Require().NotNil(nodeSelectorTerm)
				matchExpression := nodeSelectorTerm.MatchExpressions[0]
				s.Require().NotNil(matchExpression)
				s.Require().Equal("kubernetes.io/e2e-az-name", matchExpression.Key)
				s.Require().EqualValues("In", matchExpression.Operator)
				s.Require().Equal([]string{"e2e-a1", "e2e-a2"}, matchExpression.Values)

				preferredSchedulingTerm := nodeAffinity.PreferredDuringSchedulingIgnoredDuringExecution[0]
				s.Require().NotNil(preferredSchedulingTerm)

				matchExpression = preferredSchedulingTerm.Preference.MatchExpressions[0]
				s.Require().NotNil(matchExpression)
				s.Require().Equal("another-node-label-key", matchExpression.Key)
				s.Require().EqualValues("In", matchExpression.Operator)
				s.Require().Equal([]string{"another-node-label-value"}, matchExpression.Values)
			},
		}, {
			Name: "TestContainerSetTolerations",
			Values: map[string]string{
				"connectors.enabled":                 "true",
				"connectors.tolerations[0].key":      "key1",
				"connectors.tolerations[0].operator": "Equal",
				"connectors.tolerations[0].value":    "Value1",
				"connectors.tolerations[0].effect":   "NoSchedule",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				tolerations := deployment.Spec.Template.Spec.Tolerations
				s.Require().Equal(1, len(tolerations))

				toleration := tolerations[0]
				s.Require().Equal("key1", toleration.Key)
				s.Require().EqualValues("Equal", toleration.Operator)
				s.Require().Equal("Value1", toleration.Value)
				s.Require().EqualValues("NoSchedule", toleration.Effect)
			},
		}, {
			Name: "TestContainerShouldOverwriteGlobalImagePullPolicy",
			Values: map[string]string{
				"connectors.enabled":      "true",
				"global.image.pullPolicy": "Always",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				expectedPullPolicy := corev1.PullAlways
				containers := deployment.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))
				pullPolicy := containers[0].ImagePullPolicy
				s.Require().Equal(expectedPullPolicy, pullPolicy)
			},
		}, {
			Name: "TestContainerStartupProbe",
			Values: map[string]string{
				"connectors.enabled":                          "true",
				"connectors.startupProbe.enabled":             "true",
				"connectors.startupProbe.initialDelaySeconds": "5",
				"connectors.startupProbe.periodSeconds":       "10",
				"connectors.startupProbe.successThreshold":    "1",
				"connectors.startupProbe.failureThreshold":    "5",
				"connectors.startupProbe.timeoutSeconds":      "1",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				probe := deployment.Spec.Template.Spec.Containers[0].StartupProbe

				s.Require().EqualValues(5, probe.InitialDelaySeconds)
				s.Require().EqualValues(10, probe.PeriodSeconds)
				s.Require().EqualValues(1, probe.SuccessThreshold)
				s.Require().EqualValues(5, probe.FailureThreshold)
				s.Require().EqualValues(1, probe.TimeoutSeconds)
			},
		}, {
			Name: "TestContainerReadinessProbe",
			Values: map[string]string{
				"connectors.enabled":                            "true",
				"connectors.readinessProbe.enabled":             "true",
				"connectors.readinessProbe.initialDelaySeconds": "5",
				"connectors.readinessProbe.periodSeconds":       "10",
				"connectors.readinessProbe.successThreshold":    "1",
				"connectors.readinessProbe.failureThreshold":    "5",
				"connectors.readinessProbe.timeoutSeconds":      "1",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				probe := deployment.Spec.Template.Spec.Containers[0].ReadinessProbe

				s.Require().EqualValues(5, probe.InitialDelaySeconds)
				s.Require().EqualValues(10, probe.PeriodSeconds)
				s.Require().EqualValues(1, probe.SuccessThreshold)
				s.Require().EqualValues(5, probe.FailureThreshold)
				s.Require().EqualValues(1, probe.TimeoutSeconds)
			},
		}, {
			Name: "TestContainerLivenessProbe",
			Values: map[string]string{
				"connectors.enabled":                           "true",
				"connectors.livenessProbe.enabled":             "true",
				"connectors.livenessProbe.initialDelaySeconds": "5",
				"connectors.livenessProbe.periodSeconds":       "10",
				"connectors.livenessProbe.successThreshold":    "1",
				"connectors.livenessProbe.failureThreshold":    "5",
				"connectors.livenessProbe.timeoutSeconds":      "1",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				probe := deployment.Spec.Template.Spec.Containers[0].LivenessProbe

				s.Require().EqualValues(5, probe.InitialDelaySeconds)
				s.Require().EqualValues(10, probe.PeriodSeconds)
				s.Require().EqualValues(1, probe.SuccessThreshold)
				s.Require().EqualValues(5, probe.FailureThreshold)
				s.Require().EqualValues(1, probe.TimeoutSeconds)
			},
		}, {
			Name:                 "TestContainerProbesWithContextPath",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"connectors.contextPath":              "/test",
				"connectors.startupProbe.enabled":     "true",
				"connectors.startupProbe.probePath":   "/start",
				"connectors.readinessProbe.enabled":   "true",
				"connectors.readinessProbe.probePath": "/ready",
				"connectors.livenessProbe.enabled":    "true",
				"connectors.livenessProbe.probePath":  "/live",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				probe := deployment.Spec.Template.Spec.Containers[0]

				s.Require().Equal("/test/start", probe.StartupProbe.HTTPGet.Path)
				s.Require().Equal("/test/ready", probe.ReadinessProbe.HTTPGet.Path)
				s.Require().Equal("/test/live", probe.LivenessProbe.HTTPGet.Path)
			},
		}, {
			Name:                 "TestContainerProbesWithContextPathWithTrailingSlash",
			HelmOptionsExtraArgs: map[string][]string{"install": {"--debug"}},
			Values: map[string]string{
				"connectors.contextPath":              "/test/",
				"connectors.startupProbe.enabled":     "true",
				"connectors.startupProbe.probePath":   "/start",
				"connectors.readinessProbe.enabled":   "true",
				"connectors.readinessProbe.probePath": "/ready",
				"connectors.livenessProbe.enabled":    "true",
				"connectors.livenessProbe.probePath":  "/live",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				probe := deployment.Spec.Template.Spec.Containers[0]

				s.Require().Equal("/test/start", probe.StartupProbe.HTTPGet.Path)
				s.Require().Equal("/test/ready", probe.ReadinessProbe.HTTPGet.Path)
				s.Require().Equal("/test/live", probe.LivenessProbe.HTTPGet.Path)
			},
		}, {
			Name: "TestContainerExtraVolumeMounts",
			Values: map[string]string{
				"connectors.enabled":                        "true",
				"connectors.extraVolumeMounts[0].name":      "someConfig",
				"connectors.extraVolumeMounts[0].mountPath": "/usr/local/config",
			},
			Verifier: func(t *testing.T, output string, err error) {
				// finding out the length of containers and volumeMounts array before addition of new volumeMount
				var deploymentBefore appsv1.Deployment
				before := helm.RenderTemplate(s.T(), &helm.Options{
					SetValues: map[string]string{
						"connectors.enabled":                       "true",
						"orchestration.data.secondaryStorage.type": "elasticsearch",
					},
				}, s.chartPath, s.release, s.templates)
				helm.UnmarshalK8SYaml(s.T(), before, &deploymentBefore)
				containerLenBefore := len(deploymentBefore.Spec.Template.Spec.Containers)
				volumeMountLenBefore := len(deploymentBefore.Spec.Template.Spec.Containers[0].VolumeMounts)
				// given
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				containers := deployment.Spec.Template.Spec.Containers
				s.Require().Equal(containerLenBefore, len(containers))

				volumeMounts := deployment.Spec.Template.Spec.Containers[0].VolumeMounts
				s.Require().Equal(volumeMountLenBefore+1, len(volumeMounts))
				extraVolumeMount := volumeMounts[volumeMountLenBefore]
				s.Require().Equal("someConfig", extraVolumeMount.Name)
				s.Require().Equal("/usr/local/config", extraVolumeMount.MountPath)
			},
		}, {
			Name: "TestContainerExtraVolumes",
			Values: map[string]string{
				"connectors.enabled":                               "true",
				"connectors.extraVolumes[0].name":                  "myExtraVolume",
				"connectors.extraVolumes[0].configMap.name":        "otherConfigMap",
				"connectors.extraVolumes[0].configMap.defaultMode": "744",
			},
			Verifier: func(t *testing.T, output string, err error) {
				// finding out the length of volumes array before addition of new volume
				var deploymentBefore appsv1.Deployment
				before := helm.RenderTemplate(s.T(), &helm.Options{
					SetValues: map[string]string{
						"connectors.enabled":                       "true",
						"orchestration.data.secondaryStorage.type": "elasticsearch",
					},
				}, s.chartPath, s.release, s.templates)
				helm.UnmarshalK8SYaml(s.T(), before, &deploymentBefore)
				volumeLenBefore := len(deploymentBefore.Spec.Template.Spec.Volumes)
				// given
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				volumes := deployment.Spec.Template.Spec.Volumes
				s.Require().Equal(volumeLenBefore+1, len(volumes))

				extraVolume := volumes[volumeLenBefore]
				s.Require().Equal("myExtraVolume", extraVolume.Name)
				s.Require().NotNil(*extraVolume.ConfigMap)
				s.Require().Equal("otherConfigMap", extraVolume.ConfigMap.Name)
				s.Require().EqualValues(744, *extraVolume.ConfigMap.DefaultMode)
			},
		}, {
			Name: "TestContainerSetInboundModeDisabled",
			Values: map[string]string{
				"connectors.enabled":      "true",
				"connectors.inbound.mode": "disabled",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				env := deployment.Spec.Template.Spec.Containers[0].Env

				for _, envvar := range env {
					s.Require().NotEqual("CAMUNDA_OPERATE_CLIENT_PASSWORD", envvar.Name)
					s.Require().NotEqual("CAMUNDA_OPERATE_CLIENT_CLIENT-SECRET", envvar.Name)
				}
			},
		}, {
			Name: "TestContainerSetInboundModeOauthIdentity",
			Values: map[string]string{
				"connectors.enabled":                                               "true",
				"connectors.inbound.mode":                                          "oauth",
				"identity.enabled":                                                 "true",
				"global.identity.auth.enabled":                                     "true",
				"connectors.security.authentication.method":                        "oidc",
				"connectors.security.authentication.oidc.secret.existingSecret":    "camunda-platform-test-connectors-identity-secret",
				"connectors.security.authentication.oidc.secret.existingSecretKey": "identity-connectors-client-token",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				env := deployment.Spec.Template.Spec.Containers[0].Env

				for _, envvar := range env {
					s.Require().NotEqual("SPRING_MAIN_WEB-APPLICATION-TYPE", envvar.Name)
				}

				s.Require().Contains(
					env,
					corev1.EnvVar{
						Name: "VALUES_CAMUNDA_IDENTITY_CLIENT_SECRET",
						ValueFrom: &corev1.EnvVarSource{
							SecretKeyRef: &corev1.SecretKeySelector{
								LocalObjectReference: corev1.LocalObjectReference{Name: "camunda-platform-test-connectors-identity-secret"},
								Key:                  "identity-connectors-client-token",
							},
						},
					})
			},
		}, {
			// Test hybrid auth: connectors use basic auth, so no OIDC secret needed even if orchestration uses OIDC
			Name: "TestHybridAuthConnectorsBasicNoOidcSecret",
			Values: map[string]string{
				"connectors.enabled":                           "true",
				"identity.enabled":                             "true",
				"global.identity.auth.enabled":                 "true",
				"orchestration.security.authentication.method": "oidc",
				"connectors.security.authentication.method":    "basic",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then - VALUES_CAMUNDA_IDENTITY_CLIENT_SECRET should NOT be present
				env := deployment.Spec.Template.Spec.Containers[0].Env
				for _, envvar := range env {
					s.Require().NotEqual("VALUES_CAMUNDA_IDENTITY_CLIENT_SECRET", envvar.Name,
						"Connectors should not have OIDC secret when using basic auth")
				}
			},
		}, {
			// Test that connectors OIDC secret is controlled by connectors.authMethod, not orchestration.authMethod
			Name: "TestHybridAuthConnectorsOidcRequiresOwnAuthMethod",
			Values: map[string]string{
				"connectors.enabled":                                               "true",
				"identity.enabled":                                                 "true",
				"global.identity.auth.enabled":                                     "true",
				"orchestration.security.authentication.method":                     "basic",
				"connectors.security.authentication.method":                        "oidc",
				"connectors.security.authentication.oidc.secret.existingSecret":    "connectors-oidc-secret",
				"connectors.security.authentication.oidc.secret.existingSecretKey": "client-secret",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then - VALUES_CAMUNDA_IDENTITY_CLIENT_SECRET should be present
				env := deployment.Spec.Template.Spec.Containers[0].Env
				s.Require().Contains(
					env,
					corev1.EnvVar{
						Name: "VALUES_CAMUNDA_IDENTITY_CLIENT_SECRET",
						ValueFrom: &corev1.EnvVarSource{
							SecretKeyRef: &corev1.SecretKeySelector{
								LocalObjectReference: corev1.LocalObjectReference{Name: "connectors-oidc-secret"},
								Key:                  "client-secret",
							},
						},
					},
					"Connectors should have OIDC secret when connectors.authMethod=oidc, regardless of orchestration.authMethod")
			},
		}, {
			Name: "TestContainerSetSidecar",
			Values: map[string]string{
				"connectors.sidecars[0].name":                   "nginx",
				"connectors.sidecars[0].image":                  "nginx:latest",
				"connectors.sidecars[0].ports[0].containerPort": "80",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				podContainers := deployment.Spec.Template.Spec.Containers
				expectedContainer := corev1.Container{
					Name:  "nginx",
					Image: "nginx:latest",
					Ports: []corev1.ContainerPort{
						{
							ContainerPort: 80,
						},
					},
				}

				s.Require().Contains(podContainers, expectedContainer)
			},
		}, {
			Name: "TestContainerSetInitContainer",
			Values: map[string]string{
				"connectors.initContainers[0].name":                   "nginx",
				"connectors.initContainers[0].image":                  "nginx:latest",
				"connectors.initContainers[0].ports[0].containerPort": "80",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				podContainers := deployment.Spec.Template.Spec.InitContainers
				expectedContainer := corev1.Container{
					Name:  "nginx",
					Image: "nginx:latest",
					Ports: []corev1.ContainerPort{
						{
							ContainerPort: 80,
						},
					},
				}

				s.Require().Contains(podContainers, expectedContainer)
			},
		}, {
			Name: "TestAppIntegrationsNotConfiguredByDefault",
			Values: map[string]string{
				"connectors.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				for _, envvar := range deployment.Spec.Template.Spec.Containers[0].Env {
					s.Require().False(strings.HasPrefix(envvar.Name, "APP_INTEGRATIONS_"), envvar.Name)
				}
			},
		}, {
			Name: "TestAppIntegrationsApiKeyInlineSecret",
			Values: map[string]string{
				"connectors.enabled":                                    "true",
				"connectors.appIntegrations.baseUrl":                    "https://app-integrations.example.com",
				"connectors.appIntegrations.apiKey.secret.inlineSecret": "api-key-value",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				env := deployment.Spec.Template.Spec.Containers[0].Env
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_BASE_URL", Value: "https://app-integrations.example.com"})
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_API_KEY", Value: "api-key-value"})
				s.requireNoEnvVarNamed(env, "APP_INTEGRATIONS_CLUSTER_ID")
			},
		}, {
			Name: "TestAppIntegrationsApiKeyExistingSecret",
			Values: map[string]string{
				"connectors.enabled":                                         "true",
				"connectors.appIntegrations.baseUrl":                         "https://app-integrations.example.com",
				"connectors.appIntegrations.apiKey.secret.existingSecret":    "app-integrations-secret",
				"connectors.appIntegrations.apiKey.secret.existingSecretKey": "api-key",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				env := deployment.Spec.Template.Spec.Containers[0].Env
				s.Require().Contains(env, corev1.EnvVar{
					Name: "APP_INTEGRATIONS_API_KEY",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: "app-integrations-secret"},
							Key:                  "api-key",
						},
					},
				})
			},
		}, {
			Name: "TestAppIntegrationsClusterId",
			Values: map[string]string{
				"connectors.enabled":                                    "true",
				"connectors.appIntegrations.baseUrl":                    "https://app-integrations.example.com",
				"connectors.appIntegrations.clusterId":                  "11111111-2222-3333-4444-555555555555",
				"connectors.appIntegrations.apiKey.secret.inlineSecret": "api-key-value",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				env := deployment.Spec.Template.Spec.Containers[0].Env
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_CLUSTER_ID", Value: "11111111-2222-3333-4444-555555555555"})
			},
		}, {
			Name: "TestAppIntegrationsEmptyClusterIdIsOmitted",
			Values: map[string]string{
				"connectors.enabled":                                    "true",
				"connectors.appIntegrations.baseUrl":                    "https://app-integrations.example.com",
				"connectors.appIntegrations.clusterId":                  "",
				"connectors.appIntegrations.apiKey.secret.inlineSecret": "api-key-value",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				s.requireNoEnvVarNamed(deployment.Spec.Template.Spec.Containers[0].Env, "APP_INTEGRATIONS_CLUSTER_ID")
			},
		}, {
			Name: "TestAppIntegrationsOauth",
			Values: map[string]string{
				"connectors.enabled":                                        "true",
				"connectors.appIntegrations.baseUrl":                        "https://app-integrations.example.com",
				"connectors.appIntegrations.clusterId":                      "11111111-2222-3333-4444-555555555555",
				"connectors.appIntegrations.oauth.tokenEndpoint":            "https://idp.example.com/oauth/token",
				"connectors.appIntegrations.oauth.clientId":                 "app-integrations-client",
				"connectors.appIntegrations.oauth.audience":                 "app-integrations-api",
				"connectors.appIntegrations.oauth.scopes":                   "messages.write",
				"connectors.appIntegrations.oauth.clientAuthentication":     "basicAuthHeader",
				"connectors.appIntegrations.oauth.secret.existingSecret":    "app-integrations-oauth",
				"connectors.appIntegrations.oauth.secret.existingSecretKey": "client-secret",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				env := deployment.Spec.Template.Spec.Containers[0].Env
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_CLUSTER_ID", Value: "11111111-2222-3333-4444-555555555555"})
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_OAUTH_TOKEN_ENDPOINT", Value: "https://idp.example.com/oauth/token"})
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_OAUTH_CLIENT_ID", Value: "app-integrations-client"})
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_OAUTH_AUDIENCE", Value: "app-integrations-api"})
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_OAUTH_SCOPES", Value: "messages.write"})
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_OAUTH_CLIENT_AUTHENTICATION", Value: "basicAuthHeader"})
				s.Require().Contains(env, corev1.EnvVar{
					Name: "APP_INTEGRATIONS_OAUTH_CLIENT_SECRET",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: "app-integrations-oauth"},
							Key:                  "client-secret",
						},
					},
				})
			},
		}, {
			Name: "TestAppIntegrationsCompleteOauthSuppressesApiKey",
			Values: map[string]string{
				"connectors.enabled":                                    "true",
				"connectors.appIntegrations.baseUrl":                    "https://app-integrations.example.com",
				"connectors.appIntegrations.clusterId":                  "11111111-2222-3333-4444-555555555555",
				"connectors.appIntegrations.apiKey.secret.inlineSecret": "api-key-value",
				"connectors.appIntegrations.oauth.tokenEndpoint":        "https://idp.example.com/oauth/token",
				"connectors.appIntegrations.oauth.clientId":             "app-integrations-client",
				"connectors.appIntegrations.oauth.secret.inlineSecret":  "client-secret-value",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then - the runtime would ignore the API key, so it is not placed in the pod environment
				env := deployment.Spec.Template.Spec.Containers[0].Env
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_OAUTH_CLIENT_SECRET", Value: "client-secret-value"})
				s.requireNoEnvVarNamed(env, "APP_INTEGRATIONS_API_KEY")
			},
		}, {
			Name: "TestAppIntegrationsApiKeyPathOmitsOauthEnvVars",
			Values: map[string]string{
				"connectors.enabled":                                    "true",
				"connectors.appIntegrations.baseUrl":                    "https://app-integrations.example.com",
				"connectors.appIntegrations.apiKey.secret.inlineSecret": "api-key-value",
				"connectors.appIntegrations.oauth.audience":             "app-integrations-api",
				"connectors.appIntegrations.oauth.scopes":               "messages.write",
				"connectors.appIntegrations.oauth.clientAuthentication": "basicAuthHeader",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then - OAuth is not the selected mechanism, so none of its settings reach the pod
				env := deployment.Spec.Template.Spec.Containers[0].Env
				s.Require().Contains(env, corev1.EnvVar{Name: "APP_INTEGRATIONS_API_KEY", Value: "api-key-value"})
				for _, envvar := range env {
					s.Require().False(strings.HasPrefix(envvar.Name, "APP_INTEGRATIONS_OAUTH_"), envvar.Name)
				}
			},
		}, {
			Name: "TestAppIntegrationsEmptyOauthOptionalsAreOmitted",
			Values: map[string]string{
				"connectors.enabled":                                   "true",
				"connectors.appIntegrations.baseUrl":                   "https://app-integrations.example.com",
				"connectors.appIntegrations.clusterId":                 "11111111-2222-3333-4444-555555555555",
				"connectors.appIntegrations.oauth.tokenEndpoint":       "https://idp.example.com/oauth/token",
				"connectors.appIntegrations.oauth.clientId":            "app-integrations-client",
				"connectors.appIntegrations.oauth.secret.inlineSecret": "client-secret-value",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var deployment appsv1.Deployment
				helm.UnmarshalK8SYaml(s.T(), output, &deployment)

				// then
				env := deployment.Spec.Template.Spec.Containers[0].Env
				s.requireNoEnvVarNamed(env, "APP_INTEGRATIONS_OAUTH_AUDIENCE")
				s.requireNoEnvVarNamed(env, "APP_INTEGRATIONS_OAUTH_SCOPES")
				s.requireNoEnvVarNamed(env, "APP_INTEGRATIONS_OAUTH_CLIENT_AUTHENTICATION")
				s.requireNoEnvVarNamed(env, "APP_INTEGRATIONS_API_KEY")
			},
		}, {
			Name: "TestAppIntegrationsPartialOauthFails",
			Values: map[string]string{
				"connectors.enabled":                             "true",
				"connectors.appIntegrations.baseUrl":             "https://app-integrations.example.com",
				"connectors.appIntegrations.oauth.tokenEndpoint": "https://idp.example.com/oauth/token",
				"connectors.appIntegrations.oauth.clientId":      "app-integrations-client",
			},
			Expected: map[string]string{
				"ERROR": "The App Integrations connector OAuth configuration is incomplete.",
			},
		}, {
			Name: "TestAppIntegrationsOauthWithoutClusterIdFails",
			Values: map[string]string{
				"connectors.enabled":                                   "true",
				"connectors.appIntegrations.baseUrl":                   "https://app-integrations.example.com",
				"connectors.appIntegrations.oauth.tokenEndpoint":       "https://idp.example.com/oauth/token",
				"connectors.appIntegrations.oauth.clientId":            "app-integrations-client",
				"connectors.appIntegrations.oauth.secret.inlineSecret": "client-secret-value",
			},
			Expected: map[string]string{
				"ERROR": "The App Integrations connector is configured to authenticate with OAuth but no cluster id is set.",
			},
		}, {
			Name: "TestAppIntegrationsBaseUrlWithoutCredentialsFails",
			Values: map[string]string{
				"connectors.enabled":                 "true",
				"connectors.appIntegrations.baseUrl": "https://app-integrations.example.com",
			},
			Expected: map[string]string{
				"ERROR": "The App Integrations connector has a base URL but no credentials.",
			},
		}, {
			Name: "TestAppIntegrationsExistingSecretWithoutKeyFails",
			Values: map[string]string{
				"connectors.enabled":                                      "true",
				"connectors.appIntegrations.baseUrl":                      "https://app-integrations.example.com",
				"connectors.appIntegrations.apiKey.secret.existingSecret": "app-integrations-secret",
			},
			Expected: map[string]string{
				"ERROR": "The App Integrations connector has a base URL but no credentials.",
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *DeploymentTemplateTest) TestSharedIdentityConfigMapChecksumRestartsThePod() {
	values := map[string]string{
		"connectors.enabled":                       "true",
		"global.identity.auth.enabled":             "true",
		"global.identity.auth.issuerBackendUrl":    "https://issuer.example.com",
		"global.identity.service.url":              "https://identity.example.com",
		"orchestration.data.secondaryStorage.type": "elasticsearch",
	}
	render := func() appsv1.Deployment {
		output, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: values}, s.chartPath, s.release, s.templates)
		s.Require().NoError(err)
		var deployment appsv1.Deployment
		helm.UnmarshalK8SYaml(s.T(), output, &deployment)
		return deployment
	}

	first := render().Spec.Template.Annotations["checksum/config-identity-env"]
	values["global.identity.service.url"] = "https://other-identity.example.com"
	second := render().Spec.Template.Annotations["checksum/config-identity-env"]

	s.Require().NotEmpty(first)
	s.Require().NotEqual(first, second)
}

func (s *DeploymentTemplateTest) requireNoEnvVarNamed(env []corev1.EnvVar, name string) {
	for _, envvar := range env {
		s.Require().NotEqual(name, envvar.Name)
	}
}

func (s *DeploymentTemplateTest) TestCommonIntegrationValuesWaitOnReleaseIdentityService() {
	valuesFile := filepath.Join(s.chartPath, "test/integration/scenarios/common/values-integration-test.yaml")
	for _, release := range []string{"integration", "other-release"} {
		s.Run(release, func() {
			output, err := helm.RenderTemplateE(s.T(), &helm.Options{
				ValuesFiles: []string{valuesFile},
				SetValues:   map[string]string{"identity.enabled": "true", "orchestration.data.secondaryStorage.type": "elasticsearch"},
			}, s.chartPath, release, s.templates)
			require.NoError(s.T(), err)

			var deployment appsv1.Deployment
			helm.UnmarshalK8SYaml(s.T(), output, &deployment)
			var script string
			for _, container := range deployment.Spec.Template.Spec.InitContainers {
				if container.Name == "wait-for-orchestration" {
					script = strings.Join(container.Command, " ")
				}
			}
			require.Contains(s.T(), script, "http://"+release+"-identity:82/actuator/health")
		})
	}
}
