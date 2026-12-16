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
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationCredentialsKeysSkipDisabledComponents(t *testing.T) {
	keys, err := IntegrationCredentialsKeys(writeCredsValues(t, `
identity:
  enabled: false
  firstUser:
    secret:
      existingSecret: integration-test-credentials
      existingSecretKey: identity-key
camundaHub:
  enabled: false
  env:
    - name: X
      valueFrom:
        secretKeyRef:
          name: integration-test-credentials
          key: hub-key
orchestration:
  enabled: true
  secret:
    existingSecret: integration-test-credentials
    existingSecretKey: orchestration-key
`))
	require.NoError(t, err)
	assert.Equal(t, []string{"orchestration-key"}, keys)
}

func TestIntegrationCredentialsKeysChartBasicIdentity(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "charts", "camunda-platform-8.10", "test", "integration", "scenarios", "chart-full-setup", "values")
	base := filepath.Join(dir, "base.yaml")
	basic := filepath.Join(dir, "identity", "basic.yaml")
	if _, err := os.Stat(basic); err != nil {
		t.Skipf("chart values not found: %v", err)
	}
	withBasic, err := IntegrationCredentialsKeys([]string{base, basic})
	require.NoError(t, err)
	assert.NotContains(t, withBasic, "identity-admin-client-password")
}
