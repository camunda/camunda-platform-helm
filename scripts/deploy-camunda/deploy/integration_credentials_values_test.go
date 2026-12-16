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

func TestIntegrationCredentialsKeysLaterFileOverrides(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.yaml")
	require.NoError(t, os.WriteFile(base, []byte(`
identity:
  firstUser:
    secret:
      existingSecret: integration-test-credentials
      existingSecretKey: base-key
  env:
    - name: SMTP
      valueFrom:
        secretKeyRef:
          name: integration-test-credentials
          key: replaced-array-key
`), 0o600))
	overlay := filepath.Join(dir, "overlay.yaml")
	require.NoError(t, os.WriteFile(overlay, []byte(`
identity:
  firstUser:
    secret:
      existingSecretKey: overlay-key
  env: []
`), 0o600))
	keys, err := IntegrationCredentialsKeys([]string{base, overlay})
	require.NoError(t, err)
	assert.Equal(t, []string{"overlay-key"}, keys)
}

func TestIntegrationCredentialsKeysUseEffectiveValues(t *testing.T) {
	dir := t.TempDir()
	chartDir := filepath.Join(dir, "chart")
	require.NoError(t, os.MkdirAll(chartDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(chartDir, "values.yaml"), []byte(`
connectors:
  secret:
    existingSecret: integration-test-credentials
    existingSecretKey: chart-default-key
`), 0o600))
	base := filepath.Join(dir, "base.yaml")
	require.NoError(t, os.WriteFile(base, []byte(`
identity:
  firstUser:
    secret:
      existingSecret: integration-test-credentials
      existingSecretKey: base-key
orchestration:
  env:
    - name: SMTP
      valueFrom:
        secretKeyRef:
          name: integration-test-credentials
          key: replaced-array-key
optimize:
  secret:
    existingSecret: integration-test-credentials
    existingSecretKey: set-overridden-key
`), 0o600))
	overlay := filepath.Join(dir, "overlay.yaml")
	require.NoError(t, os.WriteFile(overlay, []byte(`
identity:
  firstUser:
    secret:
      existingSecretKey: overlay-key
orchestration:
  env: []
connectors:
  secret: null
`), 0o600))

	values, err := effectiveValues(chartDir, []string{base, overlay},
		map[string]string{"optimize.secret.existingSecret": "my-own-secret"},
		[]string{"--set", "tasklist.secret.existingSecret=integration-test-credentials,tasklist.secret.existingSecretKey=arg-key"})
	require.NoError(t, err)
	assert.Equal(t, []string{"arg-key", "overlay-key"}, credentialKeys(values))
}
