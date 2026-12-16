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
	"context"
	"os"
	"path/filepath"
	"testing"

	"scripts/deploy-camunda/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeCredsProbe struct {
	eso         bool
	secret      map[string]string
	secretReads int
}

func (f *fakeCredsProbe) HasCRD(context.Context, string, string) (bool, error) { return f.eso, nil }

func (f *fakeCredsProbe) GetSecretData(context.Context, string, string) (map[string]string, error) {
	f.secretReads++
	return f.secret, nil
}

const credsValues = `
identity:
  firstUser:
    secret:
      existingSecret: integration-test-credentials
      existingSecretKey: identity-user-password
  env:
    - name: SMTP
      valueFrom:
        secretKeyRef:
          name: integration-test-credentials
          key: smtp-password
    - name: OTHER
      valueFrom:
        secretKeyRef:
          name: other-secret
          key: ignored
`

func writeCredsValues(t *testing.T, content string) []string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "values.yaml")
	require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	return []string{p}
}

func useFakeProbe(t *testing.T, p *fakeCredsProbe) {
	t.Helper()
	orig := newIntegrationCredentialsProbe
	newIntegrationCredentialsProbe = func(string) (integrationCredentialsProbe, error) { return p, nil }
	t.Cleanup(func() { newIntegrationCredentialsProbe = orig })
}

func TestIntegrationCredentialsKeys(t *testing.T) {
	keys, err := IntegrationCredentialsKeys(writeCredsValues(t, credsValues), nil)
	require.NoError(t, err)
	assert.Equal(t, []string{"identity-user-password", "smtp-password"}, keys)
}

func TestIntegrationCredentialsKeysSecretForms(t *testing.T) {
	keys, err := IntegrationCredentialsKeys(writeCredsValues(t, `
keycloak:
  auth:
    existingSecret: integration-test-credentials
    passwordSecretKey: keycloak-admin-password
identityPostgresql:
  auth:
    existingSecret: integration-test-credentials
    secretKeys:
      adminPasswordKey: pg-admin-password
      userPasswordKey: pg-user-password
other:
  auth:
    existingSecret: other-secret
    secretKeys:
      adminPasswordKey: ignored
global:
  identity:
    auth:
      admin:
        existingSecret:
          name: integration-test-credentials
        existingSecretKey: identity-admin-client-password
`), nil)
	require.NoError(t, err)
	assert.Equal(t, []string{"identity-admin-client-password", "keycloak-admin-password", "pg-admin-password", "pg-user-password"}, keys)
}

func TestIntegrationCredentialsKeysUseMergedValues(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.yaml")
	require.NoError(t, os.WriteFile(base, []byte(`
identity:
  firstUser:
    secret:
      existingSecret: integration-test-credentials
      existingSecretKey: overridden-key
  env:
    - name: SMTP
      valueFrom:
        secretKeyRef:
          name: integration-test-credentials
          key: replaced-array-key
connectors:
  secret:
    existingSecret: integration-test-credentials
    existingSecretKey: set-overridden-key
`), 0o600))
	overlay := filepath.Join(dir, "overlay.yaml")
	require.NoError(t, os.WriteFile(overlay, []byte(`
identity:
  firstUser:
    secret:
      existingSecretKey: effective-key
  env: []
`), 0o600))

	keys, err := IntegrationCredentialsKeys([]string{base, overlay}, nil)
	require.NoError(t, err)
	assert.Equal(t, []string{"effective-key", "set-overridden-key"}, keys)

	keys, err = IntegrationCredentialsKeys([]string{base, overlay}, []string{"connectors.secret.existingSecret=other-secret"})
	require.NoError(t, err)
	assert.Equal(t, []string{"effective-key"}, keys)
}

func TestIntegrationCredentialsKeysSkipDisabledComponents(t *testing.T) {
	keys, err := IntegrationCredentialsKeys(writeCredsValues(t, `
identity:
  enabled: false
  firstUser:
    secret:
      existingSecret: integration-test-credentials
      existingSecretKey: identity-user-password
camundaHub:
  enabled: false
  env:
    - name: HUB
      valueFrom:
        secretKeyRef:
          name: integration-test-credentials
          key: hub-key
orchestration:
  enabled: true
  secret:
    existingSecret: integration-test-credentials
    existingSecretKey: orchestration-key
`), []string{"orchestration.enabled=true"})
	require.NoError(t, err)
	assert.Equal(t, []string{"orchestration-key"}, keys)

	keys, err = IntegrationCredentialsKeys(writeCredsValues(t, `
identity:
  firstUser:
    secret:
      existingSecret: integration-test-credentials
      existingSecretKey: identity-user-password
`), []string{"identity.enabled=false"})
	require.NoError(t, err)
	assert.Empty(t, keys)
}

func TestIntegrationCredentialsKeysChartBasicIdentity(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "charts", "camunda-platform-8.10", "test", "integration", "scenarios", "chart-full-setup", "values")
	base := filepath.Join(dir, "base.yaml")
	basic := filepath.Join(dir, "identity", "basic.yaml")
	if _, err := os.Stat(basic); err != nil {
		t.Skipf("chart values not found: %v", err)
	}
	all, err := IntegrationCredentialsKeys([]string{base}, nil)
	require.NoError(t, err)
	require.Contains(t, all, "identity-user-password")
	keys, err := IntegrationCredentialsKeys([]string{base, basic}, nil)
	require.NoError(t, err)
	assert.NotContains(t, keys, "identity-user-password")
}

func TestHelmSetArgs(t *testing.T) {
	flags := &config.RuntimeFlags{}
	flags.Deployment.ExtraHelmSets = map[string]string{"b.c": "2", "a": "1"}
	flags.Deployment.ExtraHelmArgs = []string{"--wait", "--set", "d=4,e=5", "--set-string=f=6", "--set-file", "g=path"}
	assert.Equal(t, []string{"a=1", "b.c=2", "d=4", "e=5", "f=6"}, helmSetArgs(flags))
}

func TestIntegrationCredentialsKeysFromChartBase(t *testing.T) {
	base := filepath.Join("..", "..", "..", "charts", "camunda-platform-8.10", "test", "integration", "scenarios", "chart-full-setup", "values", "base.yaml")
	if _, err := os.Stat(base); err != nil {
		t.Skipf("chart base values not found: %v", err)
	}
	keys, err := IntegrationCredentialsKeys([]string{base}, nil)
	require.NoError(t, err)
	assert.Contains(t, keys, "identity-user-password")
	assert.Contains(t, keys, "identity-admin-client-password")
}

func TestCheckIntegrationCredentials(t *testing.T) {
	files := writeCredsValues(t, credsValues)

	tests := []struct {
		name            string
		probe           *fakeCredsProbe
		externalSecrets bool
		wantErr         []string
		wantSecretReads int
	}{
		{
			name:            "ESO present and enabled: unchanged, secret not read",
			probe:           &fakeCredsProbe{eso: true},
			externalSecrets: true,
		},
		{
			name:            "ESO absent and secret missing: fails naming secret and keys",
			probe:           &fakeCredsProbe{eso: false},
			externalSecrets: true,
			wantErr:         []string{`Secret "integration-test-credentials" does not exist in namespace "ns1"`, "not installed", "identity-user-password, smtp-password", "--integration-test-credentials-file"},
			wantSecretReads: 1,
		},
		{
			name:            "ESO present but --external-secrets=false and secret missing: fails",
			probe:           &fakeCredsProbe{eso: true},
			externalSecrets: false,
			wantErr:         []string{"--external-secrets=false", "identity-user-password, smtp-password"},
			wantSecretReads: 1,
		},
		{
			name:            "ESO absent and secret exists: passes",
			probe:           &fakeCredsProbe{eso: false, secret: map[string]string{"identity-user-password": "s3cret-value"}},
			externalSecrets: true,
			wantSecretReads: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			useFakeProbe(t, tc.probe)
			flags := &config.RuntimeFlags{}
			flags.Secrets.ExternalSecrets = tc.externalSecrets
			err := checkIntegrationCredentials(context.Background(), flags, "ns1", files)
			if len(tc.wantErr) == 0 {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				for _, s := range tc.wantErr {
					assert.Contains(t, err.Error(), s)
				}
				assert.NotContains(t, err.Error(), "s3cret-value")
			}
			assert.Equal(t, tc.wantSecretReads, tc.probe.secretReads)
		})
	}
}

func TestCheckIntegrationCredentialsFile(t *testing.T) {
	files := writeCredsValues(t, credsValues)
	probe := &fakeCredsProbe{}
	useFakeProbe(t, probe)
	dir := t.TempDir()

	complete := filepath.Join(dir, "complete.env")
	require.NoError(t, os.WriteFile(complete, []byte("identity-user-password=pw-value\nsmtp-password=smtp-value\n"), 0o600))
	partial := filepath.Join(dir, "partial.env")
	require.NoError(t, os.WriteFile(partial, []byte("identity-user-password=pw-value\n"), 0o600))

	flags := &config.RuntimeFlags{}
	flags.Secrets.IntegrationCredentialsFile = complete
	require.NoError(t, checkIntegrationCredentials(context.Background(), flags, "ns1", files))

	flags.Secrets.IntegrationCredentialsFile = partial
	err := checkIntegrationCredentials(context.Background(), flags, "ns1", files)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "smtp-password")
	assert.NotContains(t, err.Error(), "pw-value")

	empty := filepath.Join(dir, "empty.env")
	require.NoError(t, os.WriteFile(empty, []byte("identity-user-password=pw-value\nsmtp-password=\n"), 0o600))
	flags.Secrets.IntegrationCredentialsFile = empty
	err = checkIntegrationCredentials(context.Background(), flags, "ns1", files)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "smtp-password")

	flags.Secrets.IntegrationCredentialsFile = filepath.Join(dir, "missing.env")
	require.Error(t, checkIntegrationCredentials(context.Background(), flags, "ns1", files))

	assert.Zero(t, probe.secretReads)
}

func TestCheckIntegrationCredentialsSkips(t *testing.T) {
	useFakeProbe(t, &fakeCredsProbe{})
	flags := &config.RuntimeFlags{}
	require.NoError(t, checkIntegrationCredentials(context.Background(), flags, "ns1", writeCredsValues(t, "a: 1\n")))

	files := writeCredsValues(t, credsValues)
	flags.SkipPreflight = true
	require.NoError(t, checkIntegrationCredentials(context.Background(), flags, "ns1", files))
	flags.SkipPreflight = false
	flags.Deployment.RenderTemplates = true
	require.NoError(t, checkIntegrationCredentials(context.Background(), flags, "ns1", files))
}
