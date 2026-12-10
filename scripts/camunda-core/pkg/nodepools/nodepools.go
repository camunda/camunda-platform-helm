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

// Package nodepools fills the nodePools provider slot: it maps a scenario's
// infra type to the values file that pins pods to the cluster's node labels.
package nodepools

import (
	"context"
	"fmt"

	"scripts/camunda-core/pkg/provider"
	"scripts/camunda-core/pkg/scenarios"
)

// Provider names.
const (
	NameInfra = "infra"
	NameNone  = "none"
)

// Env.Settings keys read by the infra provider.
const (
	SettingScenarioDir = "scenarioDir"
	SettingPlatform    = "platform"
	SettingInfraType   = "infraType"
)

func init() {
	Register(provider.MustRegister)
}

// Register adds the node-pool providers through register.
func Register(register func(provider.Slot, string, provider.Factory)) {
	register(provider.SlotNodePools, NameInfra, func() provider.Provider { return infraPool{} })
	register(provider.SlotNodePools, NameNone, func() provider.Provider { return nonePool{} })
}

// Files resolves the named node-pool provider and returns its values files.
func Files(ctx context.Context, name string, env provider.Env) ([]string, error) {
	p, err := provider.New(provider.SlotNodePools, name)
	if err != nil {
		return nil, fmt.Errorf("--node-pools %q: %w (supported: %s, %s)", name, err, NameInfra, NameNone)
	}
	layer, err := p.Values(ctx, env)
	if err != nil {
		return nil, err
	}
	return layer.Files, nil
}

// infraPool returns the chart's infra/values-infra-<type>.yaml, the same file
// the scenario resolver picks from InfraType.
type infraPool struct{}

func (infraPool) Slot() provider.Slot { return provider.SlotNodePools }
func (infraPool) Name() string        { return NameInfra }

func (infraPool) Preflight(_ context.Context, env provider.Env) []provider.Finding {
	s := env.Settings
	if s[SettingInfraType] == "" {
		return []provider.Finding{{OK: true, Code: "nodepools.infra.none", Message: "no infra type selected; pods are not pinned to a node pool"}}
	}
	if p, ok := scenarios.InfraValuesPath(s[SettingScenarioDir], s[SettingPlatform], s[SettingInfraType]); ok {
		return []provider.Finding{{OK: true, Code: "nodepools.infra.file", Message: p}}
	}
	return []provider.Finding{{
		Code:        "nodepools.infra.missing",
		Message:     fmt.Sprintf("no infra values file for infra type %q on platform %q", s[SettingInfraType], s[SettingPlatform]),
		Remediation: "pick an --infra-type that has a values-infra-<type>.yaml in the chart, or pass --node-pools none",
	}}
}

func (infraPool) Values(_ context.Context, env provider.Env) (provider.ValuesLayer, error) {
	s := env.Settings
	if p, ok := scenarios.InfraValuesPath(s[SettingScenarioDir], s[SettingPlatform], s[SettingInfraType]); ok {
		return provider.ValuesLayer{Files: []string{p}}, nil
	}
	return provider.ValuesLayer{}, nil
}

func (infraPool) Prepare(context.Context, provider.Env) error { return nil }

func (infraPool) Describe() map[string]any {
	return map[string]any{"slot": string(provider.SlotNodePools), "name": NameInfra}
}

// nonePool pins nothing, for clusters without labelled node pools such as kind.
type nonePool struct{}

func (nonePool) Slot() provider.Slot { return provider.SlotNodePools }
func (nonePool) Name() string        { return NameNone }

func (nonePool) Preflight(context.Context, provider.Env) []provider.Finding {
	return []provider.Finding{{OK: true, Code: "nodepools.none", Message: "no node-pool labels required"}}
}

func (nonePool) Values(context.Context, provider.Env) (provider.ValuesLayer, error) {
	return provider.ValuesLayer{}, nil
}

func (nonePool) Prepare(context.Context, provider.Env) error { return nil }

func (nonePool) Describe() map[string]any {
	return map[string]any{"slot": string(provider.SlotNodePools), "name": NameNone}
}
