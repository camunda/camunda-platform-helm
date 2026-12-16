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
	"testing"

	"scripts/deploy-camunda/format"

	"github.com/stretchr/testify/assert"
)

func TestDoctorPreflightFailure(t *testing.T) {
	assert.Contains(t, doctorPreflightFailure(format.OutputJSON).Error(), "errors[].remediation in the Result envelope")
	text := doctorPreflightFailure(format.OutputText).Error()
	assert.Contains(t, text, "fix the ✗ checks above")
	assert.Contains(t, text, "deploy-camunda doctor --fix")
}
