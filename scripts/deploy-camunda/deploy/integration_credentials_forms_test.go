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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationCredentialsKeysSecretForms(t *testing.T) {
	keys, err := IntegrationCredentialsKeys(writeCredsValues(t, `
identityKeycloak:
  postgresql:
    auth:
      existingSecret: integration-test-credentials
      secretKeys:
        adminPasswordKey: kc-pg-admin
        userPasswordKey: kc-pg-user
  auth:
    existingSecret: integration-test-credentials
    passwordSecretKey: kc-admin
identity:
  auth:
    operate:
      existingSecret:
        name: integration-test-credentials
      existingSecretKey: operate-client
    other:
      existingSecret:
        name: other-secret
      existingSecretKey: ignored
`))
	require.NoError(t, err)
	assert.Equal(t, []string{"kc-admin", "kc-pg-admin", "kc-pg-user", "operate-client"}, keys)
}
