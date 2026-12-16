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

package config

import (
	"bytes"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"

	"scripts/camunda-core/pkg/logging"
)

func validateCapturingLog(t *testing.T, release string) (*RuntimeFlags, string, error) {
	t.Helper()
	var buf bytes.Buffer
	prev := logging.Logger
	logging.Logger = zerolog.New(&buf)
	t.Cleanup(func() { logging.Logger = prev })
	flags := &RuntimeFlags{ChangedFlags: map[string]bool{}}
	flags.Chart.ChartPath = "charts/camunda-platform-8.10"
	flags.Deployment.Namespace = "ns"
	flags.Deployment.Release = release
	flags.Deployment.Scenario = "elasticsearch-basic"
	err := Validate(flags)
	return flags, buf.String(), err
}

func TestValidateWithRelease(t *testing.T) {
	flags, logs, err := validateCapturingLog(t, "my-release")
	require.NoError(t, err)
	require.Equal(t, "my-release", flags.Deployment.Release)
	require.NotContains(t, logs, "--release not set")
}

func TestValidateWithoutReleaseWarns(t *testing.T) {
	flags, logs, err := validateCapturingLog(t, "")
	require.NoError(t, err)
	require.Equal(t, DefaultRelease, flags.Deployment.Release)
	require.Contains(t, logs, `"level":"warn"`)
	require.Contains(t, logs, "-r/--release not set; the release is named integration")
}
