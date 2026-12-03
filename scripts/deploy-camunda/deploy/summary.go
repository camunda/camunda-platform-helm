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

package deploy

import (
	"fmt"
	"os"
	"strings"

	"scripts/camunda-core/pkg/logging"
	"scripts/deploy-camunda/config"
	"scripts/deploy-camunda/pkg/types"

	"github.com/jwalton/gchalk"
)

// Style helpers for terminal output.
var (
	styleKey   = func(s string) string { return logging.Emphasize(s, gchalk.Cyan) }
	styleVal   = func(s string) string { return logging.Emphasize(s, gchalk.Magenta) }
	styleOk    = func(s string) string { return logging.Emphasize(s, gchalk.Green) }
	styleErr   = func(s string) string { return logging.Emphasize(s, gchalk.Red) }
	styleHead  = func(s string) string { return logging.Emphasize(s, gchalk.Bold) }
	styleWarn  = func(s string) string { return logging.Emphasize(s, gchalk.Yellow) }
	isTerminal = logging.IsTerminal
)

// redactDeployOpts returns a copy of deploy options with sensitive fields redacted for logging.
func redactDeployOpts(opts types.Options) map[string]any {
	redacted := "[REDACTED]"
	return map[string]any{
		"chart":                  opts.Chart,
		"chartPath":              opts.ChartPath,
		"version":                opts.Version,
		"releaseName":            opts.ReleaseName,
		"namespace":              opts.Namespace,
		"kubeContext":            opts.KubeContext,
		"timeout":                opts.Timeout.String(),
		"wait":                   opts.Wait,
		"atomic":                 opts.Atomic,
		"ingressHost":            opts.IngressHost,
		"valuesFiles":            opts.ValuesFiles,
		"identifier":             opts.Identifier,
		"ttl":                    opts.TTL,
		"ensureDockerRegistry":   opts.EnsureDockerRegistry,
		"dockerRegistryUsername": opts.DockerRegistryUsername,
		"dockerRegistryPassword": func() string {
			if opts.DockerRegistryPassword != "" {
				return redacted
			}
			return ""
		}(),
		"ensureDockerHub":   opts.EnsureDockerHub,
		"dockerHubUsername": opts.DockerHubUsername,
		"dockerHubPassword": func() string {
			if opts.DockerHubPassword != "" {
				return redacted
			}
			return ""
		}(),
		"skipDockerLogin":        opts.SkipDockerLogin,
		"skipDependencyUpdate":   opts.SkipDependencyUpdate,
		"applyIntegrationCreds":  opts.ApplyIntegrationCreds,
		"externalSecretsEnabled": opts.ExternalSecretsEnabled,
		"platform":               opts.Platform,
		"repoRoot":               opts.RepoRoot,
		"loadKeycloakRealm":      opts.LoadKeycloakRealm,
		"keycloakRealmName":      opts.KeycloakRealmName,
		"vaultSecretPath":        opts.VaultSecretPath,
		"renderTemplates":        opts.RenderTemplates,
		"renderOutputDir":        opts.RenderOutputDir,
		"includeCRDs":            opts.IncludeCRDs,
		"ciMetadata":             opts.CIMetadata,
	}
}

// printDeploymentSummary outputs the deployment results.
func printDeploymentSummary(result *ScenarioResult, flags *config.RuntimeFlags) {
	realm := result.KeycloakRealm
	optimizePrefix := result.OptimizeIndexPrefix
	orchestrationPrefix := result.OrchestrationIndexPrefix
	namespace := result.Namespace
	release := result.Release
	testEnvFile := result.TestEnvFile
	layeredFiles := result.LayeredFiles
	if !isTerminal(os.Stdout.Fd()) {
		// Plain, machine-friendly output
		var out strings.Builder
		fmt.Fprintf(&out, "deployment: success\n")
		fmt.Fprintf(&out, "namespace: %s\n", namespace)
		fmt.Fprintf(&out, "realm: %s\n", realm)
		fmt.Fprintf(&out, "optimizeIndexPrefix: %s\n", optimizePrefix)
		fmt.Fprintf(&out, "orchestrationIndexPrefix: %s\n", orchestrationPrefix)
		if len(layeredFiles) > 0 {
			fmt.Fprintf(&out, "layeredFiles:\n")
			for _, f := range layeredFiles {
				fmt.Fprintf(&out, "  - %s\n", f)
			}
		}
		// Add test env file path if generated
		if testEnvFile != "" {
			fmt.Fprintf(&out, "testEnvFile: %s\n", testEnvFile)
		}
		// Add debug port-forward instructions
		if len(flags.Debug.DebugComponents) > 0 {
			fmt.Fprintf(&out, "debug:\n")
			for component, debugCfg := range flags.Debug.DebugComponents {
				if command := portForwardCommand(component, namespace, release, debugCfg.Port); command != "" {
					fmt.Fprintf(&out, "  %s:\n", component)
					fmt.Fprintf(&out, "    port: %d\n", debugCfg.Port)
					fmt.Fprintf(&out, "    portForwardCommand: %s\n", command)
				}
			}
		}
		writePlainAccessInstructions(&out, namespace, release)
		logging.Logger.Info().Msg(out.String())
		return
	}

	// Pretty, human-friendly output
	var out strings.Builder
	out.WriteString(styleOk("🎉 Deployment completed successfully"))
	out.WriteString("\n\n")

	// Identifiers
	out.WriteString(styleHead("Identifiers"))
	out.WriteString("\n")
	maxKey := 25
	fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Namespace")), styleVal(namespace))
	fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Realm")), styleVal(realm))
	fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Optimize index prefix")), styleVal(optimizePrefix))
	fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Orchestration index prefix")), styleVal(orchestrationPrefix))

	// Layered values files
	if len(layeredFiles) > 0 {
		out.WriteString("\n")
		out.WriteString(styleHead("Layered values files"))
		out.WriteString("\n")
		for i, f := range layeredFiles {
			fmt.Fprintf(&out, "  %s %s\n", styleKey(fmt.Sprintf("%d.", i+1)), styleVal(f))
		}
	}

	// Add test env file path if generated
	if testEnvFile != "" {
		out.WriteString("\n")
		out.WriteString(styleHead("Test Environment"))
		out.WriteString("\n")
		fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "E2E env file")), styleVal(testEnvFile))
	}

	// Add debug port-forward instructions if debug mode is enabled
	if len(flags.Debug.DebugComponents) > 0 {
		out.WriteString("\n")
		out.WriteString(styleHead("Debug mode"))
		out.WriteString("\n")
		for component, debugCfg := range flags.Debug.DebugComponents {
			fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Component")), styleVal(component))
			fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Debug port")), styleVal(fmt.Sprintf("%d", debugCfg.Port)))
			fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Suspend on start")), styleVal(fmt.Sprintf("%t", flags.Debug.DebugSuspend)))
			out.WriteString("\n")
			out.WriteString(styleHead("  To connect your debugger, run:"))
			out.WriteString("\n")
			fmt.Fprintf(&out, "    %s\n", styleVal(portForwardCommand(component, namespace, release, debugCfg.Port)))
			out.WriteString("\n")
			fmt.Fprintf(&out, "  Then connect your IDE debugger to %s\n", styleVal(fmt.Sprintf("localhost:%d", debugCfg.Port)))
		}
	}

	writePrettyAccessInstructions(&out, namespace, release, maxKey)

	logging.Logger.Info().Msg(out.String())
}

const (
	orchestrationHTTPPort    = 8080
	orchestrationGRPCPort    = 26500
	orchestrationContextPath = "/orchestration"
	credentialsSecretName    = "integration-test-credentials"
	credentialsUserKey       = "identity-user-password"
	credentialsDefaultUser   = "demo"
)

func accessPortForwardCommand(namespace, release string) string {
	return fmt.Sprintf("kubectl port-forward -n %s svc/%s-zeebe-gateway %d:%d %d:%d",
		namespace, release, orchestrationHTTPPort, orchestrationHTTPPort, orchestrationGRPCPort, orchestrationGRPCPort)
}

func accessURL(path string) string {
	return fmt.Sprintf("http://localhost:%d%s%s", orchestrationHTTPPort, orchestrationContextPath, path)
}

func credentialsLookupCommand(namespace string) string {
	return fmt.Sprintf("kubectl get secret -n %s %s -o jsonpath='{.data.%s}' | base64 -d",
		namespace, credentialsSecretName, credentialsUserKey)
}

func writePlainAccessInstructions(out *strings.Builder, namespace, release string) {
	fmt.Fprintf(out, "access:\n")
	fmt.Fprintf(out, "  portForwardCommand: %s\n", accessPortForwardCommand(namespace, release))
	fmt.Fprintf(out, "  operateURL: %s\n", accessURL("/operate"))
	fmt.Fprintf(out, "  tasklistURL: %s\n", accessURL("/tasklist"))
	fmt.Fprintf(out, "  restAPIURL: %s\n", accessURL("/v2"))
	fmt.Fprintf(out, "  grpcAddress: localhost:%d\n", orchestrationGRPCPort)
	fmt.Fprintf(out, "  user: %s\n", credentialsDefaultUser)
	fmt.Fprintf(out, "  passwordSecret: %s\n", credentialsSecretName)
	fmt.Fprintf(out, "  passwordSecretKey: %s\n", credentialsUserKey)
	fmt.Fprintf(out, "  passwordLookupCommand: %s\n", credentialsLookupCommand(namespace))
}

func writePrettyAccessInstructions(out *strings.Builder, namespace, release string, maxKey int) {
	out.WriteString("\n")
	out.WriteString(styleHead("Access (no ingress needed)"))
	out.WriteString("\n")
	fmt.Fprintf(out, "  %s\n", styleVal(accessPortForwardCommand(namespace, release)))
	fmt.Fprintf(out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Operate")), styleVal(accessURL("/operate")))
	fmt.Fprintf(out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Tasklist")), styleVal(accessURL("/tasklist")))
	fmt.Fprintf(out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "REST API")), styleVal(accessURL("/v2")))
	fmt.Fprintf(out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "gRPC API")), styleVal(fmt.Sprintf("localhost:%d", orchestrationGRPCPort)))
	fmt.Fprintf(out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "User")), styleVal(credentialsDefaultUser))
	fmt.Fprintf(out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Password secret / key")), styleVal(credentialsSecretName+" / "+credentialsUserKey))
	fmt.Fprintf(out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Password lookup")), styleVal(credentialsLookupCommand(namespace)))
}

// printMultiScenarioSummary outputs the deployment results for multiple scenarios.
func printMultiScenarioSummary(results []*ScenarioResult, flags *config.RuntimeFlags) {
	successCount := 0
	failureCount := 0
	for _, r := range results {
		if r.Error == nil {
			successCount++
		} else {
			failureCount++
		}
	}

	if !isTerminal(os.Stdout.Fd()) {
		logging.Logger.Info().Msg(plainMultiScenarioSummary(results, flags, successCount, failureCount))
		return
	}
	logging.Logger.Info().Msg(prettyMultiScenarioSummary(results, flags, successCount, failureCount))
}

func portForwardCommand(component, namespace, release string, port int) string {
	switch component {
	case "orchestration":
		return fmt.Sprintf("kubectl port-forward -n %s svc/%s-zeebe %d:%d", namespace, release, port, port)
	case "connectors":
		return fmt.Sprintf("kubectl port-forward -n %s deploy/%s-connectors %d:%d", namespace, release, port, port)
	}
	return ""
}

func plainMultiScenarioSummary(results []*ScenarioResult, flags *config.RuntimeFlags, successCount, failureCount int) string {
	// Plain, machine-friendly output
	var out strings.Builder
	fmt.Fprintf(&out, "parallel deployment: completed\n")
	fmt.Fprintf(&out, "total scenarios: %d\n", len(results))
	fmt.Fprintf(&out, "successful: %d\n", successCount)
	fmt.Fprintf(&out, "failed: %d\n", failureCount)
	fmt.Fprintf(&out, "\nscenarios:\n")
	for _, r := range results {
		writePlainScenarioResult(&out, r)
	}
	// Add debug port-forward instructions for machine-friendly output
	if len(flags.Debug.DebugComponents) > 0 && successCount > 0 {
		fmt.Fprintf(&out, "debug:\n")
		for component, debugCfg := range flags.Debug.DebugComponents {
			fmt.Fprintf(&out, "  - component: %s\n", component)
			fmt.Fprintf(&out, "    port: %d\n", debugCfg.Port)
			fmt.Fprintf(&out, "    portForwardCommands:\n")
			writePlainPortForwardCommands(&out, results, component, debugCfg.Port)
		}
	}
	return out.String()
}

func writePlainScenarioResult(out *strings.Builder, r *ScenarioResult) {
	fmt.Fprintf(out, "- scenario: %s\n", r.Scenario)
	fmt.Fprintf(out, "  namespace: %s\n", r.Namespace)
	fmt.Fprintf(out, "  release: %s\n", r.Release)
	if r.Error != nil {
		fmt.Fprintf(out, "  status: failed\n")
		fmt.Fprintf(out, "  error: %v\n", r.Error)
		return
	}
	fmt.Fprintf(out, "  status: success\n")
	fmt.Fprintf(out, "  realm: %s\n", r.KeycloakRealm)
	fmt.Fprintf(out, "  optimizeIndexPrefix: %s\n", r.OptimizeIndexPrefix)
	fmt.Fprintf(out, "  orchestrationIndexPrefix: %s\n", r.OrchestrationIndexPrefix)
	if r.IngressHost != "" {
		fmt.Fprintf(out, "  ingressHost: %s\n", r.IngressHost)
	}
	if len(r.LayeredFiles) > 0 {
		fmt.Fprintf(out, "  layeredFiles:\n")
		for _, f := range r.LayeredFiles {
			fmt.Fprintf(out, "    - %s\n", f)
		}
	}
	if r.TestEnvFile != "" {
		fmt.Fprintf(out, "  testEnvFile: %s\n", r.TestEnvFile)
	}
}

func writePlainPortForwardCommands(out *strings.Builder, results []*ScenarioResult, component string, port int) {
	for _, r := range results {
		if r.Error != nil {
			continue
		}
		fmt.Fprintf(out, "      - scenario: %s\n", r.Scenario)
		if command := portForwardCommand(component, r.Namespace, r.Release, port); command != "" {
			fmt.Fprintf(out, "        command: %s\n", command)
		}
	}
}

func prettyMultiScenarioSummary(results []*ScenarioResult, flags *config.RuntimeFlags, successCount, failureCount int) string {
	// Pretty, human-friendly output
	var out strings.Builder
	if failureCount == 0 {
		out.WriteString(styleOk("🎉 All scenarios deployed successfully!"))
	} else if successCount == 0 {
		out.WriteString(styleErr("❌ All scenarios failed to deploy"))
	} else {
		out.WriteString(styleWarn(fmt.Sprintf("⚠️  Partial success: %d/%d scenarios deployed", successCount, len(results))))
	}
	out.WriteString("\n\n")

	// Summary
	out.WriteString(styleHead("Deployment Summary"))
	out.WriteString("\n")
	fmt.Fprintf(&out, "  Total scenarios: %s\n", styleVal(fmt.Sprintf("%d", len(results))))
	fmt.Fprintf(&out, "  Successful: %s\n", styleOk(fmt.Sprintf("%d", successCount)))
	if failureCount > 0 {
		fmt.Fprintf(&out, "  Failed: %s\n", styleErr(fmt.Sprintf("%d", failureCount)))
	}
	out.WriteString("\n")

	// Details per scenario
	maxKey := 30
	for i, r := range results {
		if i > 0 {
			out.WriteString("\n")
		}
		writePrettyScenarioResult(&out, i, r, maxKey)
	}

	// Add debug port-forward instructions if debug mode is enabled
	if len(flags.Debug.DebugComponents) > 0 && successCount > 0 {
		out.WriteString("\n\n")
		out.WriteString(styleHead("Debug mode"))
		out.WriteString("\n")
		for component, debugCfg := range flags.Debug.DebugComponents {
			fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Component")), styleVal(component))
			fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Debug port")), styleVal(fmt.Sprintf("%d", debugCfg.Port)))
			fmt.Fprintf(&out, "  - %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Suspend on start")), styleVal(fmt.Sprintf("%t", flags.Debug.DebugSuspend)))
			out.WriteString("\n")
			out.WriteString(styleHead("  To connect your debugger, run one of the following:"))
			out.WriteString("\n")
			for _, r := range results {
				if r.Error == nil {
					fmt.Fprintf(&out, "    [%s] %s\n", styleVal(r.Scenario), portForwardCommand(component, r.Namespace, r.Release, debugCfg.Port))
				}
			}
			out.WriteString("\n")
			fmt.Fprintf(&out, "  Then connect your IDE debugger to %s\n", styleVal(fmt.Sprintf("localhost:%d", debugCfg.Port)))
		}
	}
	return out.String()
}

func writePrettyScenarioResult(out *strings.Builder, i int, r *ScenarioResult, maxKey int) {
	if r.Error != nil {
		out.WriteString(styleErr(fmt.Sprintf("Scenario %d: %s [FAILED]", i+1, r.Scenario)))
		out.WriteString("\n")
		fmt.Fprintf(out, "  %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Namespace")), styleVal(r.Namespace))
		fmt.Fprintf(out, "  %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Error")), styleErr(r.Error.Error()))
		return
	}
	out.WriteString(styleOk(fmt.Sprintf("Scenario %d: %s [SUCCESS]", i+1, r.Scenario)))
	out.WriteString("\n")
	fmt.Fprintf(out, "  %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Namespace")), styleVal(r.Namespace))
	fmt.Fprintf(out, "  %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Release")), styleVal(r.Release))
	if r.IngressHost != "" {
		fmt.Fprintf(out, "  %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Ingress Host")), styleVal(r.IngressHost))
	}
	fmt.Fprintf(out, "  %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Keycloak Realm")), styleVal(r.KeycloakRealm))
	fmt.Fprintf(out, "  %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Optimize Index Prefix")), styleVal(r.OptimizeIndexPrefix))
	fmt.Fprintf(out, "  %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "Orchestration Index Prefix")), styleVal(r.OrchestrationIndexPrefix))
	if len(r.LayeredFiles) > 0 {
		out.WriteString(styleHead("  Layered values files:"))
		out.WriteString("\n")
		for j, f := range r.LayeredFiles {
			fmt.Fprintf(out, "    %s %s\n", styleKey(fmt.Sprintf("%d.", j+1)), styleVal(f))
		}
	}
	if r.TestEnvFile != "" {
		fmt.Fprintf(out, "  %s: %s\n", styleKey(fmt.Sprintf("%-*s", maxKey, "E2E env file")), styleVal(r.TestEnvFile))
	}
}
