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

import "testing"

func TestValidateMirrorRegistry(t *testing.T) {
	for _, ok := range []string{"", "mirror.example.com", "mirror.example.com:5000"} {
		if err := ValidateMirrorRegistry(ok); err != nil {
			t.Errorf("ValidateMirrorRegistry(%q) = %v", ok, err)
		}
	}
	for _, bad := range []string{"https://mirror.example.com", "mirror.example.com/camunda", " mirror.example.com", "user@mirror.example.com"} {
		if err := ValidateMirrorRegistry(bad); err == nil {
			t.Errorf("ValidateMirrorRegistry(%q) accepted", bad)
		}
	}
}
