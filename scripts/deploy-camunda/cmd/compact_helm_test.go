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

package cmd

import (
	"bytes"
	"context"
	"errors"
	"scripts/camunda-core/pkg/executil"
	"scripts/camunda-core/pkg/logging"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fakeHelmScript = `for i in $(seq 1 139); do echo "helm line $i"; done`

func captureLogger(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := logging.Logger
	logging.Logger = zerolog.New(&buf)
	t.Cleanup(func() { logging.Logger = prev })
	return &buf
}

func runFakeHelm(ctx context.Context) error {
	return executil.RunCommand(ctx, "sh", []string{"-c", fakeHelmScript}, nil, "")
}

func TestCommandOutputStreamsWithoutCompact(t *testing.T) {
	logs := captureLogger(t)
	require.NoError(t, runFakeHelm(context.Background()))
	assert.Equal(t, 139, strings.Count(logs.String(), "[cmd:sh] helm line"))
}

func TestRunQuietlyHidesCommandOutput(t *testing.T) {
	logs := captureLogger(t)
	var out bytes.Buffer
	require.NoError(t, runQuietly(context.Background(), &out, "integration", "ns1", runFakeHelm))
	assert.Empty(t, logs.String())
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	require.Len(t, lines, 2)
	assert.Equal(t, "Deploying integration to ns1 ...", lines[0])
	assert.Contains(t, lines[1], "Deploy succeeded in")
	assert.Contains(t, lines[1], "139 lines of command output hidden")
}

func TestRunQuietlyPrintsTailOnFailure(t *testing.T) {
	captureLogger(t)
	var out bytes.Buffer
	boom := errors.New("boom")
	err := runQuietly(context.Background(), &out, "integration", "ns1", func(ctx context.Context) error {
		require.NoError(t, runFakeHelm(ctx))
		return boom
	})
	require.ErrorIs(t, err, boom)
	assert.Contains(t, out.String(), "Deploy failed after")
	assert.Contains(t, out.String(), "Last 20 lines of command output:")
	assert.Contains(t, out.String(), "helm line 139")
	assert.NotContains(t, out.String(), "helm line 119\n")
}
