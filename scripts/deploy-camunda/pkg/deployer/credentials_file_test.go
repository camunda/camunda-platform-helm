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

package deployer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadCredentialsEnvFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.env")
	require.NoError(t, os.WriteFile(good, []byte("# comment\n\nidentity-user-password=a=b\nsmtp-password=\n"), 0o600))
	data, err := ReadCredentialsEnvFile(good)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"identity-user-password": "a=b", "smtp-password": ""}, data)

	bad := filepath.Join(dir, "bad.env")
	require.NoError(t, os.WriteFile(bad, []byte("no-equals-sign-secret\n"), 0o600))
	_, err = ReadCredentialsEnvFile(bad)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "line 1")
	assert.NotContains(t, err.Error(), "no-equals-sign-secret")
}

func TestReadCredentialsEnvFileKeepsValueWhitespace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ws.env")
	require.NoError(t, os.WriteFile(path, []byte("  # indented comment\n  \t\nlead-key=  padded  \r\ntab-key=x\t\n"), 0o600))
	data, err := ReadCredentialsEnvFile(path)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"lead-key": "  padded  ", "tab-key": "x\t"}, data)
}
