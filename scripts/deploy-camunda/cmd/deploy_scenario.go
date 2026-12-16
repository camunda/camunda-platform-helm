// Copyright 2026 Camunda Services GmbH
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

package cmd

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"scripts/deploy-camunda/catalogue"
	"scripts/deploy-camunda/config"
)

func newDeployCommand(root *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Deploy a catalogue recipe",
	}
	cmd.AddCommand(newDeployScenarioCommand(root))
	return cmd
}

// newDeployScenarioCommand shares the root command's flag set and its
// prepareDeploy/runDeploy functions, so a recipe deploys through exactly the
// path of `deploy-camunda --scenario ...`. PreRunE only translates the recipe
// into the flags that path already understands.
func newDeployScenarioCommand(root *cobra.Command) *cobra.Command {
	var chartVersion string
	cmd := &cobra.Command{
		Use:           "scenario <name>",
		Short:         "Deploy a builtin catalogue recipe through the single-deploy path",
		Args:          cobra.ExactArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if err := applyRecipeFlags(cmd, args[0], chartVersion); err != nil {
				return err
			}
			return prepareDeploy(cmd, args)
		},
		RunE: runDeploy,
	}
	cmd.Flags().AddFlagSet(root.Flags())
	cmd.Flags().StringVar(&chartVersion, "chart-version", "", "only consider recipes of this chart version (for example 8.11)")
	annotateFlagGroups(cmd, rootFlagGroups())
	return cmd
}

// applyRecipeFlags resolves name against the builtin catalogue and sets the
// scenario flags it maps to. It runs before prepareDeploy and reads only the
// local filesystem, so an unknown name fails before any cluster access.
func applyRecipeFlags(cmd *cobra.Command, name, chartVersion string) error {
	var fromConfig config.RuntimeFlags
	if _, _, err := config.LoadAndMerge(configFile, true, &fromConfig); err != nil {
		return err
	}
	repoRoot := fromConfig.Chart.RepoRoot
	if cmd.Flags().Changed("repo-root") {
		repoRoot, _ = cmd.Flags().GetString("repo-root")
	}
	if repoRoot == "" {
		detected, err := config.DetectRepoRoot()
		if err != nil {
			return err
		}
		repoRoot = detected
	}
	if repoRoot == "" {
		return fmt.Errorf("--repo-root is required (or run from within the repo)")
	}
	recipes, err := catalogue.LoadBuiltin(repoRoot)
	if err != nil {
		return err
	}
	if recipes, err = catalogue.FilterByChartVersion(recipes, chartVersion); err != nil {
		return err
	}
	recipe, err := catalogue.Find(recipes, name)
	if err != nil {
		return err
	}
	registryName, err := catalogue.RegistryScenarioName(repoRoot, recipe)
	if err != nil {
		return err
	}
	if registryName == "keycloak-original" {
		return fmt.Errorf("recipe %q is a legacy alias that the single-deploy path does not apply registry values for; use 'deploy-camunda matrix run'", name)
	}
	for _, f := range []string{"scenario", "chart-path", "chart", "version"} {
		if cmd.Flags().Changed(f) {
			return fmt.Errorf("--%s is set by the recipe and cannot be combined with 'deploy scenario'", f)
		}
	}
	userFlow := effectiveValue(cmd, "flow", fromConfig.Deployment.Flow)
	userPlatform := effectiveValue(cmd, "platform", fromConfig.Deployment.Platform)
	if testPlatform := effectiveValue(cmd, "test-platform", fromConfig.Selection.TestPlatform); testPlatform != "" {
		if allowed := slotValues(recipe, "platform"); len(allowed) > 0 && !slices.Contains(allowed, testPlatform) {
			return fmt.Errorf("recipe %q does not support --test-platform %q; supported: %s", recipe.Metadata.Name, testPlatform, strings.Join(allowed, ", "))
		}
		userPlatform = testPlatform
	}
	values, err := recipeFlagArgs(recipe, registryName, repoRoot, userFlow, userPlatform)
	if err != nil {
		return err
	}
	values["chart"], values["version"] = "", ""
	for _, flag := range []string{"chart-path", "scenario", "chart", "version", "flow", "platform"} {
		if v, ok := values[flag]; ok {
			if err := cmd.Flags().Set(flag, v); err != nil {
				return err
			}
		}
	}
	return nil
}

// effectiveValue mirrors config.ApplyActiveDeployment: a flag set on the
// command line wins over the config value.
func effectiveValue(cmd *cobra.Command, name, fromConfig string) string {
	if !cmd.Flags().Changed(name) {
		return fromConfig
	}
	v, _ := cmd.Flags().GetString(name)
	return v
}

// recipeFlagArgs maps a recipe onto the root command's flags:
//
//	Spec.Chart.Path        -> --chart-path (resolved under repoRoot)
//	registry scenario name -> --scenario (the manifest id is the recipe name,
//	                          the registry name is what matrix.ResolveScenario matches)
//	requires flow slot     -> --flow, only when the user gave none and the default
//	                          (install) is not one of the recipe's flows
//	requires platform slot -> --platform, with the same rule against the default (gke)
//
// Spec.Values and Spec.Providers are not mapped: matrix.ResolveScenario
// derives identity, persistence, features, extra values and infra type from
// the same registry entry. A user-given flow or platform must be one the
// recipe declares.
func recipeFlagArgs(r catalogue.Recipe, registryName, repoRoot, userFlow, userPlatform string) (map[string]string, error) {
	out := map[string]string{
		"chart-path": filepath.Join(repoRoot, filepath.FromSlash(r.Spec.Chart.Path)),
		"scenario":   registryName,
	}
	for slot, user := range map[string]string{"flow": userFlow, "platform": userPlatform} {
		allowed := slotValues(r, slot)
		if len(allowed) == 0 {
			continue
		}
		def := map[string]string{"flow": "install", "platform": "gke"}[slot]
		switch {
		case user != "":
			if !slices.Contains(allowed, user) {
				return nil, fmt.Errorf("recipe %q does not support --%s %q; supported: %s", r.Metadata.Name, slot, user, strings.Join(allowed, ", "))
			}
		case slices.Contains(allowed, def):
		case len(allowed) == 1:
			out[slot] = allowed[0]
		default:
			return nil, fmt.Errorf("recipe %q supports several %ss (%s); pass --%s", r.Metadata.Name, slot, strings.Join(allowed, ", "), slot)
		}
	}
	return out, nil
}

func slotValues(r catalogue.Recipe, slot string) []string {
	for _, c := range r.Spec.Requires {
		if c.Slot == slot {
			return c.OneOf
		}
	}
	return nil
}
