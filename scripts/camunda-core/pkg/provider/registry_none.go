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

import "context"

// NoRegistry is the registry slot provider for images pulled without credentials.
type NoRegistry struct{}

func (NoRegistry) Slot() Slot                                       { return SlotRegistry }
func (NoRegistry) Name() string                                     { return "none" }
func (NoRegistry) Preflight(context.Context, Env) []Finding         { return nil }
func (NoRegistry) Values(context.Context, Env) (ValuesLayer, error) { return ValuesLayer{}, nil }
func (NoRegistry) Prepare(context.Context, Env) error               { return nil }
func (NoRegistry) Describe() map[string]any                         { return map[string]any{"name": "none"} }
