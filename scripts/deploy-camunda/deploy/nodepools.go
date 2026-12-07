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
	"context"

	"scripts/camunda-core/pkg/nodepools"
	"scripts/camunda-core/pkg/provider"
	"scripts/camunda-core/pkg/scenarios"
	"scripts/deploy-camunda/config"
)

// applyNodePools moves cfg's infra layer into the --node-pools slot provider.
// With --node-pools empty, cfg is left unchanged.
func applyNodePools(ctx context.Context, cfg *scenarios.DeploymentConfig, scenarioDir string, flags *config.RuntimeFlags) error {
	name := flags.Deployment.NodePools
	if name == "" {
		return nil
	}
	files, err := nodepools.Files(ctx, name, provider.Env{
		Namespace:   flags.Deployment.Namespace,
		KubeContext: flags.Test.KubeContext,
		Settings: map[string]string{
			nodepools.SettingScenarioDir: scenarioDir,
			nodepools.SettingPlatform:    cfg.Platform,
			nodepools.SettingInfraType:   cfg.InfraType,
		},
	})
	if err != nil {
		return err
	}
	cfg.InfraType = ""
	cfg.NodePoolFiles = files
	return nil
}
