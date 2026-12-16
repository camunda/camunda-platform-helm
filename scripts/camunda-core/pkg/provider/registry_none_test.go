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
	"reflect"
	"testing"
)

func TestNoRegistry(t *testing.T) {
	var p Provider = NoRegistry{}
	if p.Slot() != SlotRegistry || p.Name() != "none" {
		t.Fatalf("got %s/%s, want registry/none", p.Slot(), p.Name())
	}
	if f := p.Preflight(context.Background(), Env{}); len(f) != 0 {
		t.Fatalf("Preflight = %v, want none", f)
	}
	layer, err := p.Values(context.Background(), Env{})
	if err != nil || !reflect.DeepEqual(layer, ValuesLayer{}) {
		t.Fatalf("Values = %v, %v; want empty layer", layer, err)
	}
	if err := p.Prepare(context.Background(), Env{}); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if got := p.Describe(); !reflect.DeepEqual(got, map[string]any{"name": "none"}) {
		t.Fatalf("Describe = %v", got)
	}
}
