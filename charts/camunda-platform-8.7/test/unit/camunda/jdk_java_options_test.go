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
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/k8s"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

func renderJdkOptionsTemplate(t *testing.T, values map[string]string, showOnly string) string {
	t.Helper()

	chartPath, err := filepath.Abs("../../../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "camunda"),
		SetValues:      values,
	}
	return helm.RenderTemplateContext(t, context.Background(), options, chartPath, "camunda-platform-test", nil, "--show-only", showOnly)
}

func keycloakJdkJavaOptions(t *testing.T, out string) corev1.EnvVar {
	t.Helper()
	var statefulSet appsv1.StatefulSet
	helm.UnmarshalK8SYaml(t, out, &statefulSet)
	var options []corev1.EnvVar
	require.NotEmpty(t, statefulSet.Spec.Template.Spec.Containers)
	for _, env := range statefulSet.Spec.Template.Spec.Containers[0].Env {
		if env.Name == "JDK_JAVA_OPTIONS" {
			options = append(options, env)
		}
	}
	require.Len(t, options, 1)
	return options[0]
}

func TestElasticsearchJvmOptionsFile(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, nil, "charts/elasticsearch/templates/configmap-jvm-options.yaml")
	require.Contains(t, out, "-XX:-UseBASE64Intrinsics")
	require.Contains(t, out, "cve-2026-114938.options")

	for _, role := range []string{"master", "data", "coordinating", "ingest"} {
		t.Run(role, func(t *testing.T) {
			values := map[string]string{}
			if role != "master" {
				values["elasticsearch."+role+".replicaCount"] = "1"
			}
			if role == "ingest" {
				values["elasticsearch.ingest.enabled"] = "true"
			}

			out := renderJdkOptionsTemplate(t, values, "charts/elasticsearch/templates/"+role+"/statefulset.yaml")
			require.Contains(t, out, "jvm.options.d/cve-2026-114938.options")
			require.NotContains(t, out, "name: JDK_JAVA_OPTIONS")
		})
	}
}

func TestElasticsearchUserEnvVarsPreserved(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, map[string]string{
		"elasticsearch.extraEnvVars[0].name":  "JDK_JAVA_OPTIONS",
		"elasticsearch.extraEnvVars[0].value": "-Xmx2g",
		"elasticsearch.extraEnvVars[1].name":  "OTHER",
		"elasticsearch.extraEnvVars[1].value": "x",
	}, "charts/elasticsearch/templates/master/statefulset.yaml")

	require.Equal(t, 1, strings.Count(out, "name: JDK_JAVA_OPTIONS"))
	require.Contains(t, out, "value: -Xmx2g")
	require.Contains(t, out, "name: OTHER")
}

func TestKeycloakJdkJavaOptionsOverride(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, map[string]string{
		"identityKeycloak.extraEnvVars[0].name":  "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[0].value": "-Dfoo=bar",
		"identityKeycloak.extraEnvVars[1].name":  "OTHER",
		"identityKeycloak.extraEnvVars[1].value": "x",
	}, "charts/identityKeycloak/templates/statefulset.yaml")

	require.Equal(t, 1, strings.Count(out, "name: JDK_JAVA_OPTIONS"))
	require.Contains(t, out, `"-Dfoo=bar -XX:-UseBASE64Intrinsics"`)
	require.Contains(t, out, "name: OTHER")
}

func TestKeycloakJdkJavaOptionsValueFrom(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, map[string]string{
		"identityKeycloak.extraEnvVars[0].name":                           "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[0].valueFrom.configMapKeyRef.name": "jvm",
		"identityKeycloak.extraEnvVars[0].valueFrom.configMapKeyRef.key":  "opts",
	}, "charts/identityKeycloak/templates/statefulset.yaml")

	require.Equal(t, 1, strings.Count(out, "name: JDK_JAVA_OPTIONS"))
	require.Contains(t, out, "valueFrom:")
	require.NotContains(t, out, `"null -XX:-UseBASE64Intrinsics"`)
}

func TestKeycloakJdkJavaOptionsMultipleValueFrom(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, map[string]string{
		"identityKeycloak.extraEnvVars[0].name":                        "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[0].valueFrom.secretKeyRef.name": "jvm-first",
		"identityKeycloak.extraEnvVars[0].valueFrom.secretKeyRef.key":  "opts",
		"identityKeycloak.extraEnvVars[1].name":                        "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[1].valueFrom.secretKeyRef.name": "jvm-last",
		"identityKeycloak.extraEnvVars[1].valueFrom.secretKeyRef.key":  "opts",
	}, "charts/identityKeycloak/templates/statefulset.yaml")

	options := keycloakJdkJavaOptions(t, out)
	require.NotNil(t, options.ValueFrom)
	require.NotNil(t, options.ValueFrom.SecretKeyRef)
	require.Equal(t, "jvm-last", options.ValueFrom.SecretKeyRef.Name)
}

func TestKeycloakJdkJavaOptionsLiteralAndValueFrom(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, map[string]string{
		"identityKeycloak.extraEnvVars[0].name":                        "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[0].value":                       "-Dfoo=bar",
		"identityKeycloak.extraEnvVars[1].name":                        "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[1].valueFrom.secretKeyRef.name": "jvm",
		"identityKeycloak.extraEnvVars[1].valueFrom.secretKeyRef.key":  "opts",
		"identityKeycloak.extraEnvVars[2].name":                        "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[2].valueFrom.secretKeyRef.name": "jvm-last",
		"identityKeycloak.extraEnvVars[2].valueFrom.secretKeyRef.key":  "opts-last",
		"identityKeycloak.extraEnvVars[3].name":                        "OTHER",
		"identityKeycloak.extraEnvVars[3].value":                       "x",
	}, "charts/identityKeycloak/templates/statefulset.yaml")

	options := keycloakJdkJavaOptions(t, out)
	require.Empty(t, options.Value)
	require.NotNil(t, options.ValueFrom)
	require.NotNil(t, options.ValueFrom.SecretKeyRef)
	require.Equal(t, "jvm-last", options.ValueFrom.SecretKeyRef.Name)
	require.Equal(t, "opts-last", options.ValueFrom.SecretKeyRef.Key)
	require.Contains(t, out, "name: OTHER")
}

func TestKeycloakJdkJavaOptionsValueFromBeforeLiteral(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, map[string]string{
		"identityKeycloak.extraEnvVars[0].name":                        "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[0].valueFrom.secretKeyRef.name": "jvm",
		"identityKeycloak.extraEnvVars[0].valueFrom.secretKeyRef.key":  "opts",
		"identityKeycloak.extraEnvVars[1].name":                        "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[1].value":                       "-Dfoo=bar",
	}, "charts/identityKeycloak/templates/statefulset.yaml")

	options := keycloakJdkJavaOptions(t, out)
	require.Equal(t, "-Dfoo=bar -XX:-UseBASE64Intrinsics", options.Value)
	require.Nil(t, options.ValueFrom)
}

func TestKeycloakEmptyJdkJavaOptionsValue(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, map[string]string{
		"identityKeycloak.extraEnvVars[0].name":  "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[0].value": "",
	}, "charts/identityKeycloak/templates/statefulset.yaml")

	require.Equal(t, 1, strings.Count(out, "name: JDK_JAVA_OPTIONS"))
	require.Contains(t, out, `"-XX:-UseBASE64Intrinsics"`)
}

func TestKeycloakEnvSourceWarnings(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, map[string]string{
		"identityKeycloak.extraEnvVarsCM":                                 "my-cm",
		"identityKeycloak.extraEnvVarsSecret":                             "my-secret",
		"identityKeycloak.extraEnvVars[0].name":                           "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[0].value":                          "-Dfoo=bar",
		"identityKeycloak.extraEnvVars[1].name":                           "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[1].valueFrom.configMapKeyRef.name": "jvm",
		"identityKeycloak.extraEnvVars[1].valueFrom.configMapKeyRef.key":  "opts",
	}, "templates/camunda/configmap-warnings.yaml")

	require.Contains(t, out, "identityKeycloak.extraEnvVarsCM")
	require.Contains(t, out, "identityKeycloak.extraEnvVarsSecret")
	require.Contains(t, out, "identityKeycloak.extraEnvVars[valueFrom]")
}

func TestKeycloakValueFromBeforeLiteralNoWarning(t *testing.T) {
	t.Parallel()

	out := renderJdkOptionsTemplate(t, map[string]string{
		"identityKeycloak.extraEnvVars[0].name":                        "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[0].valueFrom.secretKeyRef.name": "jvm",
		"identityKeycloak.extraEnvVars[0].valueFrom.secretKeyRef.key":  "opts",
		"identityKeycloak.extraEnvVars[1].name":                        "JDK_JAVA_OPTIONS",
		"identityKeycloak.extraEnvVars[1].value":                       "-Dfoo=bar",
	}, "templates/camunda/configmap-warnings.yaml")

	require.NotContains(t, out, "identityKeycloak.extraEnvVars[valueFrom]")
}
