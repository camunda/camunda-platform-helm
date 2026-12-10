// Copyright Camunda Services GmbH
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package deploy

import (
	"bytes"
	"strings"
	"testing"

	"scripts/camunda-core/pkg/logging"
	"scripts/deploy-camunda/config"

	"github.com/stretchr/testify/require"
)

func TestDeploymentSummariesDoNotOutputCredentials(t *testing.T) {
	const sentinel = "s3ntinel-secret-value"
	result := &ScenarioResult{
		Scenario:  "canary",
		Namespace: "canary-namespace",
		Release:   "canary-release",
	}
	flags := &config.RuntimeFlags{Docker: config.DockerFlags{DockerPassword: sentinel, DockerHubPassword: sentinel}}

	for _, testCase := range []struct {
		name      string
		print     func()
		hasAccess bool
	}{
		{name: "single scenario", print: func() { printDeploymentSummary(result, flags) }, hasAccess: true},
		{name: "multiple scenarios", print: func() { printMultiScenarioSummary([]*ScenarioResult{result}, flags) }},
	} {
		for _, terminal := range []bool{false, true} {
			t.Run(testCase.name, func(t *testing.T) {
				originalIsTerminal := isTerminal
				isTerminal = func(uintptr) bool { return terminal }
				t.Cleanup(func() { isTerminal = originalIsTerminal })

				var output bytes.Buffer
				require.NoError(t, logging.Setup(logging.Options{Writer: &output, ColorEnabled: false}))

				testCase.print()

				require.Contains(t, output.String(), "canary-namespace")
				require.NotContains(t, output.String(), sentinel)
				if testCase.hasAccess {
					return
				}
				require.NotContains(t, output.String(), "credential")
				require.NotContains(t, output.String(), "password")
				require.NotContains(t, output.String(), "secret")
			})
		}
	}
}

func TestDeploymentSummaryPrintsAccessInstructions(t *testing.T) {
	result := &ScenarioResult{Scenario: "canary", Namespace: "canary-namespace", Release: "integration"}

	for _, terminal := range []bool{false, true} {
		originalIsTerminal := isTerminal
		isTerminal = func(uintptr) bool { return terminal }
		t.Cleanup(func() { isTerminal = originalIsTerminal })

		var output bytes.Buffer
		require.NoError(t, logging.Setup(logging.Options{Writer: &output, ColorEnabled: false}))

		printDeploymentSummary(result, &config.RuntimeFlags{})

		for _, want := range []string{
			"kubectl port-forward -n canary-namespace svc/integration-zeebe-gateway 8080:8080 26500:26500",
			"http://localhost:8080/orchestration/operate",
			"http://localhost:8080/orchestration/tasklist",
			"http://localhost:8080/orchestration/v2",
			"localhost:26500",
			"user: demo",
			"password: demo (chart default; scenario values may override)",
		} {
			if terminal && (want == "user: demo" || strings.HasPrefix(want, "password: ")) {
				continue
			}
			require.Contains(t, output.String(), want)
		}
		for _, unwanted := range []string{"integration-test-credentials", "get secret", "base64", "--context"} {
			require.NotContains(t, output.String(), unwanted)
		}
		if terminal {
			require.Regexp(t, `Password\s*: demo \(chart default; scenario values may override\)\n`, output.String())
		}
		require.Equal(t, 1, strings.Count(strings.ToLower(output.String()), "password"))
		require.Regexp(t, `(?i)password\W+demo \(chart default; scenario values may override\)`, output.String())
		for _, secret := range []string{"connector\n", "connector ", "connectors", "demo@demo.com"} {
			require.NotContains(t, output.String(), secret)
		}
	}
}

func TestDeploymentSummaryAccessPortForwardUsesKubeContext(t *testing.T) {
	result := &ScenarioResult{Namespace: "ns", Release: "integration"}
	flags := &config.RuntimeFlags{}
	flags.Test.KubeContext = "kind-demo"

	for _, terminal := range []bool{false, true} {
		originalIsTerminal := isTerminal
		isTerminal = func(uintptr) bool { return terminal }
		t.Cleanup(func() { isTerminal = originalIsTerminal })

		var output bytes.Buffer
		require.NoError(t, logging.Setup(logging.Options{Writer: &output, ColorEnabled: false}))

		printDeploymentSummary(result, flags)

		require.Contains(t, output.String(), "kubectl --context kind-demo port-forward -n ns svc/integration-zeebe-gateway 8080:8080 26500:26500")
	}
}

func TestPlainDeploymentSummaryKeepsExistingLinesFirst(t *testing.T) {
	originalIsTerminal := isTerminal
	isTerminal = func(uintptr) bool { return false }
	t.Cleanup(func() { isTerminal = originalIsTerminal })

	var output bytes.Buffer
	require.NoError(t, logging.Setup(logging.Options{Writer: &output, ColorEnabled: false}))

	printDeploymentSummary(&ScenarioResult{Namespace: "ns", Release: "integration", KeycloakRealm: "r", OptimizeIndexPrefix: "o", OrchestrationIndexPrefix: "c"}, &config.RuntimeFlags{})

	require.Contains(t, output.String(), "deployment: success\nnamespace: ns\nrealm: r\noptimizeIndexPrefix: o\norchestrationIndexPrefix: c\naccess:\n")
}
