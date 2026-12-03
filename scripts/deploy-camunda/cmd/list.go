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

	"github.com/spf13/cobra"

	"scripts/deploy-camunda/catalogue"
	"scripts/deploy-camunda/config"
)

func newCatalogueListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List read-only catalogue content",
	}
	cmd.AddCommand(newListScenariosCommand())
	return cmd
}

func newListScenariosCommand() *cobra.Command {
	var (
		repoRoot     string
		chartVersion string
		format       string
	)
	cmd := &cobra.Command{
		Use:   "scenarios",
		Short: "List the builtin catalogue recipes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if format != "table" && format != "json" {
				return fmt.Errorf("unsupported --format %q (want table or json)", format)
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
			recipes, err = catalogue.FilterByChartVersion(recipes, chartVersion)
			if err != nil {
				return err
			}
			entries := catalogue.Summarize(recipes)
			if format == "json" {
				return catalogue.WriteJSON(cmd.OutOrStdout(), entries)
			}
			return catalogue.WriteTable(cmd.OutOrStdout(), entries)
		},
	}
	f := cmd.Flags()
	f.StringVar(&repoRoot, "repo-root", "", "repository root path (default: auto-detect)")
	f.StringVar(&chartVersion, "chart-version", "", "only list recipes of this chart version (for example 8.9)")
	f.StringVar(&format, "format", "table", "output format: table or json")
	return cmd
}
