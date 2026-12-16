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

package provider

import (
	"context"
	"os"
	"strings"

	"scripts/camunda-core/pkg/utils"
)

const (
	harborHost     = "registry.camunda.cloud"
	harborPullName = "registry-camunda-cloud"
)

var (
	harborUsernameEnv = []string{"HARBOR_USERNAME", "TEST_DOCKER_USERNAME_CAMUNDA_CLOUD", "NEXUS_USERNAME"}
	harborPasswordEnv = []string{"HARBOR_PASSWORD", "TEST_DOCKER_PASSWORD_CAMUNDA_CLOUD", "NEXUS_PASSWORD"}
)

// HarborRegistry is the registry slot provider for the Camunda Harbor registry.
// Lookup reads credential variables; nil means os.Getenv.
type HarborRegistry struct {
	Lookup func(string) string
}

func (HarborRegistry) Slot() Slot   { return SlotRegistry }
func (HarborRegistry) Name() string { return "harbor" }

func (h HarborRegistry) Preflight(_ context.Context, _ Env) []Finding {
	lookup := h.Lookup
	if lookup == nil {
		lookup = os.Getenv
	}
	first := func(names []string) string {
		vals := make([]string, len(names))
		for i, n := range names {
			vals[i] = lookup(n)
		}
		return utils.FirstNonEmpty(vals...)
	}
	if first(harborUsernameEnv) == "" || first(harborPasswordEnv) == "" {
		return []Finding{{
			Code:        "registry.harbor.credentials",
			Message:     "Harbor credentials not provided",
			Remediation: "set one of " + strings.Join(harborUsernameEnv, ", ") + " and one of " + strings.Join(harborPasswordEnv, ", "),
		}}
	}
	return []Finding{{OK: true, Code: "registry.harbor.credentials", Message: "Harbor credentials found"}}
}

func (HarborRegistry) Values(context.Context, Env) (ValuesLayer, error) { return ValuesLayer{}, nil }
func (HarborRegistry) Prepare(context.Context, Env) error               { return nil }

func (HarborRegistry) Describe() map[string]any {
	return map[string]any{
		"name":        "harbor",
		"host":        harborHost,
		"pullSecret":  harborPullName,
		"usernameEnv": harborUsernameEnv,
		"passwordEnv": harborPasswordEnv,
	}
}
