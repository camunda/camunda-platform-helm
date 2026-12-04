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

package config

import (
	"fmt"
	"strings"
)

// ValidateMirrorRegistry accepts an empty value or a plain registry host with an optional port.
func ValidateMirrorRegistry(host string) error {
	if host == "" {
		return nil
	}
	if strings.TrimSpace(host) != host || strings.ContainsAny(host, "/@ ") || strings.Contains(host, "://") {
		return fmt.Errorf("--mirror-registry %q must be a plain registry host such as mirror.example.com or mirror.example.com:5000", host)
	}
	return nil
}
