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
	batchv1 "k8s.io/api/batch/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

type MigrationDataJobTest struct {
	suite.Suite
	chartPath string
	release   string
	namespace string
	templates []string
}

func TestMigrationDataJobTemplate(t *testing.T) {
	t.Parallel()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	suite.Run(t, &MigrationDataJobTest{
		chartPath: chartPath,
		release:   "camunda-platform-test",
		namespace: "camunda-platform-" + strings.ToLower(random.UniqueId()),
		templates: []string{"templates/orchestration/migration-data-job.yaml"},
	})
}

func (s *MigrationDataJobTest) TestCustomTrustStoreConfiguration() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestElasticsearchTLSExistingSecret",
			Values: map[string]string{
				"orchestration.migration.data.enabled":    "true",
				"global.elasticsearch.tls.existingSecret": "elasticsearch-tls-secret",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				// Verify JAVA_TOOL_OPTIONS env var is set
				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				found := false
				for _, env := range containers[0].Env {
					if env.Name == "JAVA_TOOL_OPTIONS" {
						found = true
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStore=/usr/local/camunda/certificates/externaldb.jks")
						s.Require().NotContains(env.Value, "-Djavax.net.ssl.trustStorePassword=$(TRUSTSTORE_PASSWORD)")
					}
					s.Require().NotEqual("TRUSTSTORE_PASSWORD", env.Name, "TRUSTSTORE_PASSWORD should not be set when JKS is not configured")
				}
				s.Require().True(found, "JAVA_TOOL_OPTIONS env var should be set")

				// Verify volume mount for keystore
				volumeMounts := containers[0].VolumeMounts
				found = false
				for _, vm := range volumeMounts {
					if vm.Name == "keystore" {
						found = true
						s.Require().Equal("/usr/local/camunda/certificates/externaldb.jks", vm.MountPath)
						s.Require().Equal("externaldb.jks", vm.SubPath)
					}
				}
				s.Require().True(found, "keystore volume mount should exist")

				// Verify volume for keystore
				volumes := job.Spec.Template.Spec.Volumes
				found = false
				for _, vol := range volumes {
					if vol.Name == "keystore" {
						found = true
						s.Require().NotNil(vol.Secret)
						s.Require().Equal("elasticsearch-tls-secret", vol.Secret.SecretName)
						s.Require().False(*vol.Secret.Optional)
					}
				}
				s.Require().True(found, "keystore volume should exist")
			},
		},
		{
			Name: "TestOpenSearchTLSExistingSecret",
			Values: map[string]string{
				"orchestration.migration.data.enabled": "true",
				"global.opensearch.tls.existingSecret": "opensearch-tls-secret",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				// Verify JAVA_TOOL_OPTIONS env var is set
				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				found := false
				for _, env := range containers[0].Env {
					if env.Name == "JAVA_TOOL_OPTIONS" {
						found = true
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStore=/usr/local/camunda/certificates/externaldb.jks")
						s.Require().NotContains(env.Value, "-Djavax.net.ssl.trustStorePassword=$(TRUSTSTORE_PASSWORD)")
					}
					s.Require().NotEqual("TRUSTSTORE_PASSWORD", env.Name, "TRUSTSTORE_PASSWORD should not be set when JKS is not configured")
				}
				s.Require().True(found, "JAVA_TOOL_OPTIONS env var should be set")

				// Verify volume mount for keystore
				volumeMounts := containers[0].VolumeMounts
				found = false
				for _, vm := range volumeMounts {
					if vm.Name == "keystore" {
						found = true
						s.Require().Equal("/usr/local/camunda/certificates/externaldb.jks", vm.MountPath)
						s.Require().Equal("externaldb.jks", vm.SubPath)
					}
				}
				s.Require().True(found, "keystore volume mount should exist")

				// Verify volume for keystore
				volumes := job.Spec.Template.Spec.Volumes
				found = false
				for _, vol := range volumes {
					if vol.Name == "keystore" {
						found = true
						s.Require().NotNil(vol.Secret)
						s.Require().Equal("opensearch-tls-secret", vol.Secret.SecretName)
						s.Require().False(*vol.Secret.Optional)
					}
				}
				s.Require().True(found, "keystore volume should exist")
			},
		},
		{
			Name: "TestElasticsearchTLSWithJKSSecretRefEmitsPasswordAndFlag",
			Values: map[string]string{
				"orchestration.migration.data.enabled":                  "true",
				"global.elasticsearch.tls.existingSecret":               "elasticsearch-tls-secret",
				"global.elasticsearch.tls.jks.secret.existingSecret":    "truststore-secret",
				"global.elasticsearch.tls.jks.secret.existingSecretKey": "truststore-password",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				var javaToolOptionsFound bool
				var truststorePasswordFound bool
				for _, env := range containers[0].Env {
					if env.Name == "JAVA_TOOL_OPTIONS" {
						javaToolOptionsFound = true
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStore=/usr/local/camunda/certificates/externaldb.jks")
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStorePassword=$(TRUSTSTORE_PASSWORD)")
					}
					if env.Name == "TRUSTSTORE_PASSWORD" {
						truststorePasswordFound = true
						s.Require().NotNil(env.ValueFrom)
						s.Require().NotNil(env.ValueFrom.SecretKeyRef)
						s.Require().Equal("truststore-secret", env.ValueFrom.SecretKeyRef.Name)
						s.Require().Equal("truststore-password", env.ValueFrom.SecretKeyRef.Key)
					}
				}
				s.Require().True(javaToolOptionsFound, "JAVA_TOOL_OPTIONS should be set")
				s.Require().True(truststorePasswordFound, "TRUSTSTORE_PASSWORD should be set from secret")
			},
		},
		{
			Name: "TestElasticsearchTLSWithJKSInlineEmitsPasswordAndFlag",
			Values: map[string]string{
				"orchestration.migration.data.enabled":             "true",
				"global.elasticsearch.tls.existingSecret":          "elasticsearch-tls-secret",
				"global.elasticsearch.tls.jks.secret.inlineSecret": "changeit",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				var javaToolOptionsFound bool
				var truststorePasswordFound bool
				for _, env := range containers[0].Env {
					if env.Name == "JAVA_TOOL_OPTIONS" {
						javaToolOptionsFound = true
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStore=/usr/local/camunda/certificates/externaldb.jks")
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStorePassword=$(TRUSTSTORE_PASSWORD)")
					}
					if env.Name == "TRUSTSTORE_PASSWORD" {
						truststorePasswordFound = true
						s.Require().Equal("changeit", env.Value)
					}
				}
				s.Require().True(javaToolOptionsFound, "JAVA_TOOL_OPTIONS should be set")
				s.Require().True(truststorePasswordFound, "TRUSTSTORE_PASSWORD should be set with inline value")
			},
		},
		{
			Name: "TestOpenSearchTLSWithJKSSecretRefEmitsPasswordAndFlag",
			Values: map[string]string{
				"orchestration.migration.data.enabled":               "true",
				"global.opensearch.tls.existingSecret":               "opensearch-tls-secret",
				"global.opensearch.tls.jks.secret.existingSecret":    "truststore-secret",
				"global.opensearch.tls.jks.secret.existingSecretKey": "truststore-password",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				var javaToolOptionsFound bool
				var truststorePasswordFound bool
				for _, env := range containers[0].Env {
					if env.Name == "JAVA_TOOL_OPTIONS" {
						javaToolOptionsFound = true
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStore=/usr/local/camunda/certificates/externaldb.jks")
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStorePassword=$(TRUSTSTORE_PASSWORD)")
					}
					if env.Name == "TRUSTSTORE_PASSWORD" {
						truststorePasswordFound = true
						s.Require().NotNil(env.ValueFrom)
						s.Require().NotNil(env.ValueFrom.SecretKeyRef)
						s.Require().Equal("truststore-secret", env.ValueFrom.SecretKeyRef.Name)
						s.Require().Equal("truststore-password", env.ValueFrom.SecretKeyRef.Key)
					}
				}
				s.Require().True(javaToolOptionsFound, "JAVA_TOOL_OPTIONS should be set")
				s.Require().True(truststorePasswordFound, "TRUSTSTORE_PASSWORD should be set from secret")
			},
		},
		{
			Name: "TestOpenSearchTLSWithJKSInlineEmitsPasswordAndFlag",
			Values: map[string]string{
				"orchestration.migration.data.enabled":          "true",
				"global.opensearch.tls.existingSecret":          "opensearch-tls-secret",
				"global.opensearch.tls.jks.secret.inlineSecret": "changeit",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				var javaToolOptionsFound bool
				var truststorePasswordFound bool
				for _, env := range containers[0].Env {
					if env.Name == "JAVA_TOOL_OPTIONS" {
						javaToolOptionsFound = true
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStore=/usr/local/camunda/certificates/externaldb.jks")
						s.Require().Contains(env.Value, "-Djavax.net.ssl.trustStorePassword=$(TRUSTSTORE_PASSWORD)")
					}
					if env.Name == "TRUSTSTORE_PASSWORD" {
						truststorePasswordFound = true
						s.Require().Equal("changeit", env.Value)
					}
				}
				s.Require().True(javaToolOptionsFound, "JAVA_TOOL_OPTIONS should be set")
				s.Require().True(truststorePasswordFound, "TRUSTSTORE_PASSWORD should be set with inline value")
			},
		},
		{
			Name: "TestNoTLSExistingSecretDoesNotAddTrustStore",
			Values: map[string]string{
				"orchestration.migration.data.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				// Verify JAVA_TOOL_OPTIONS env var is NOT set
				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				for _, env := range containers[0].Env {
					s.Require().NotEqual("JAVA_TOOL_OPTIONS", env.Name, "JAVA_TOOL_OPTIONS should not be set when no TLS secret is configured")
				}

				// Verify NO volume mount for keystore
				volumeMounts := containers[0].VolumeMounts
				for _, vm := range volumeMounts {
					s.Require().NotEqual("keystore", vm.Name, "keystore volume mount should not exist when no TLS secret is configured")
				}

				// Verify NO volume for keystore
				volumes := job.Spec.Template.Spec.Volumes
				for _, vol := range volumes {
					s.Require().NotEqual("keystore", vol.Name, "keystore volume should not exist when no TLS secret is configured")
				}
			},
		},
		{
			Name: "TestTmpAndLogsVolumesArePresent",
			Values: map[string]string{
				"orchestration.migration.data.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				// Verify /tmp volume mount exists
				volumeMounts := containers[0].VolumeMounts
				tmpVolumeMountFound := false
				logsVolumeMountFound := false
				for _, vm := range volumeMounts {
					if vm.Name == "tmp" {
						tmpVolumeMountFound = true
						s.Require().Equal("/tmp", vm.MountPath)
					}
					if vm.Name == "logs" {
						logsVolumeMountFound = true
						s.Require().Equal("/usr/local/camunda/logs", vm.MountPath)
					}
				}
				s.Require().True(tmpVolumeMountFound, "tmp volume mount should exist at /tmp")
				s.Require().True(logsVolumeMountFound, "logs volume mount should exist at /usr/local/camunda/logs")

				// Verify tmp and logs volumes exist
				volumes := job.Spec.Template.Spec.Volumes
				tmpVolumeFound := false
				logsVolumeFound := false
				for _, vol := range volumes {
					if vol.Name == "tmp" {
						tmpVolumeFound = true
						s.Require().NotNil(vol.EmptyDir)
					}
					if vol.Name == "logs" {
						logsVolumeFound = true
						s.Require().NotNil(vol.EmptyDir)
					}
				}
				s.Require().True(tmpVolumeFound, "tmp volume should exist as emptyDir")
				s.Require().True(logsVolumeFound, "logs volume should exist as emptyDir")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *MigrationDataJobTest) TestServiceAccount() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestServiceAccountDefault",
			Values: map[string]string{
				"orchestration.migration.data.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)
				s.Require().Equal("camunda-platform-test-zeebe", job.Spec.Template.Spec.ServiceAccountName)
			},
		},
		{
			Name: "TestServiceAccountCustomName",
			Values: map[string]string{
				"orchestration.migration.data.enabled": "true",
				"orchestration.serviceAccount.name":    "custom-sa",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)
				s.Require().Equal("custom-sa", job.Spec.Template.Spec.ServiceAccountName)
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *MigrationDataJobTest) TestExtraVolumesAndMounts() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestExtraVolumesAndMountsRendered",
			ValuesFiles: []string{
				"testdata/migration-data-extra-volumes.yaml",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				// Verify custom volume mount exists
				volumeMounts := containers[0].VolumeMounts
				found := false
				for _, vm := range volumeMounts {
					if vm.Name == "custom-mount" {
						found = true
						s.Require().Equal("/custom/path", vm.MountPath)
					}
				}
				s.Require().True(found, "custom volume mount should exist")

				// Verify custom volume exists
				volumes := job.Spec.Template.Spec.Volumes
				found = false
				for _, vol := range volumes {
					if vol.Name == "custom-volume" {
						found = true
						s.Require().NotNil(vol.EmptyDir)
					}
				}
				s.Require().True(found, "custom volume should exist")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *MigrationDataJobTest) TestResources() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestDefaultResources",
			Values: map[string]string{
				"orchestration.migration.data.enabled": "true",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))
				container := containers[0]

				// given defaults of 500m CPU / 500Mi memory
				s.Require().True(container.Resources.Requests.Cpu().Equal(resource.MustParse("500m")),
					"default CPU request should be 500m, got %s", container.Resources.Requests.Cpu().String())
				s.Require().True(container.Resources.Requests.Memory().Equal(resource.MustParse("500Mi")),
					"default memory request should be 500Mi, got %s", container.Resources.Requests.Memory().String())
				s.Require().True(container.Resources.Limits.Cpu().Equal(resource.MustParse("500m")),
					"default CPU limit should be 500m, got %s", container.Resources.Limits.Cpu().String())
				s.Require().True(container.Resources.Limits.Memory().Equal(resource.MustParse("500Mi")),
					"default memory limit should be 500Mi, got %s", container.Resources.Limits.Memory().String())
			},
		},
		{
			Name: "TestCustomResources",
			Values: map[string]string{
				"orchestration.migration.data.enabled":                   "true",
				"orchestration.migration.data.resources.requests.cpu":    "200m",
				"orchestration.migration.data.resources.requests.memory": "256Mi",
				"orchestration.migration.data.resources.limits.cpu":      "1000m",
				"orchestration.migration.data.resources.limits.memory":   "1Gi",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))
				container := containers[0]

				s.Require().True(container.Resources.Requests.Cpu().Equal(resource.MustParse("200m")),
					"CPU request should be 200m, got %s", container.Resources.Requests.Cpu().String())
				s.Require().True(container.Resources.Requests.Memory().Equal(resource.MustParse("256Mi")),
					"memory request should be 256Mi, got %s", container.Resources.Requests.Memory().String())
				s.Require().True(container.Resources.Limits.Cpu().Equal(resource.MustParse("1000m")),
					"CPU limit should be 1000m, got %s", container.Resources.Limits.Cpu().String())
				s.Require().True(container.Resources.Limits.Memory().Equal(resource.MustParse("1Gi")),
					"memory limit should be 1Gi, got %s", container.Resources.Limits.Memory().String())
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}

func (s *MigrationDataJobTest) TestExtraConfigurationMounts() {
	testCases := []testhelpers.TestCase{
		{
			Name: "TestExtraConfigurationMountedIntoDataMigrationJob",
			ValuesFiles: []string{
				"testdata/migration-data-extra-configuration.yaml",
			},
			Verifier: func(t *testing.T, output string, err error) {
				var job batchv1.Job
				helm.UnmarshalK8SYaml(s.T(), output, &job)

				containers := job.Spec.Template.Spec.Containers
				s.Require().Equal(1, len(containers))

				// Verify extraConfiguration file is mounted from the unified config volume
				found := false
				for _, vm := range containers[0].VolumeMounts {
					if vm.Name == "config" && vm.MountPath == "/usr/local/camunda/config/indices-config.yaml" {
						found = true
						s.Require().Equal("indices-config.yaml", vm.SubPath)
					}
				}
				s.Require().True(found, "extraConfiguration volume mount should exist")

				// Verify the unified configuration ConfigMap is the volume source
				found = false
				for _, vol := range job.Spec.Template.Spec.Volumes {
					if vol.Name == "config" {
						found = true
						s.Require().Equal("camunda-platform-test-zeebe-configuration-unified", vol.ConfigMap.Name)
					}
				}
				s.Require().True(found, "config volume should exist")
			},
		},
	}

	testhelpers.RunTestCasesE(s.T(), s.chartPath, s.release, s.namespace, s.templates, testCases)
}
