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
	"testing"
)

func TestHarborRegistryPreflight(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		ok   bool
	}{
		{"none", map[string]string{}, false},
		{"username only", map[string]string{"HARBOR_USERNAME": "u"}, false},
		{"harbor pair", map[string]string{"HARBOR_USERNAME": "u", "HARBOR_PASSWORD": "p"}, true},
		{"fallback pair", map[string]string{"NEXUS_USERNAME": "u", "TEST_DOCKER_PASSWORD_CAMUNDA_CLOUD": "p"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var p Provider = HarborRegistry{Lookup: func(k string) string { return tc.env[k] }}
			f := p.Preflight(context.Background(), Env{})
			if len(f) != 1 || f[0].OK != tc.ok || f[0].Code != "registry.harbor.credentials" {
				t.Fatalf("Preflight = %+v, want one finding with OK=%v", f, tc.ok)
			}
			if !tc.ok && f[0].Remediation == "" {
				t.Fatal("failed finding needs a remediation")
			}
		})
	}
}

func TestHarborRegistryDescribe(t *testing.T) {
	p := HarborRegistry{}
	if p.Slot() != SlotRegistry || p.Name() != "harbor" {
		t.Fatalf("got %s/%s, want registry/harbor", p.Slot(), p.Name())
	}
	d := p.Describe()
	if d["host"] != "registry.camunda.cloud" || d["pullSecret"] != "registry-camunda-cloud" {
		t.Fatalf("Describe = %v", d)
	}
	if _, err := p.Values(context.Background(), Env{}); err != nil {
		t.Fatalf("Values: %v", err)
	}
	if err := p.Prepare(context.Background(), Env{}); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
}

func TestHarborRegistryPreflightOSEnv(t *testing.T) {
	for _, n := range []string{"HARBOR_USERNAME", "TEST_DOCKER_USERNAME_CAMUNDA_CLOUD", "NEXUS_USERNAME", "HARBOR_PASSWORD", "TEST_DOCKER_PASSWORD_CAMUNDA_CLOUD", "NEXUS_PASSWORD"} {
		t.Setenv(n, "")
	}
	if f := (HarborRegistry{}).Preflight(context.Background(), Env{}); len(f) != 1 || f[0].OK {
		t.Fatalf("Preflight without env = %+v, want one failing finding", f)
	}
	t.Setenv("HARBOR_USERNAME", "u")
	t.Setenv("HARBOR_PASSWORD", "p")
	if f := (HarborRegistry{}).Preflight(context.Background(), Env{}); len(f) != 1 || !f[0].OK {
		t.Fatalf("Preflight with env = %+v, want one OK finding", f)
	}
}
