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
	"errors"
	"scripts/camunda-core/pkg/logging"
	"scripts/deploy-camunda/config"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompactRequested(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{nil, false},
		{[]string{"--scenario", "x", "--bogus"}, false},
		{[]string{"--bogus", "--compact-output"}, true},
		{[]string{"--compact-output=true"}, true},
		{[]string{"--compact-output=false"}, false},
		{[]string{"--", "--compact-output"}, false},
		{[]string{"deploy", "scenario", "x", "--compact-output", "--nope"}, true},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, compactRequested(c.args), "%v", c.args)
	}
}

func TestPrintCompactUsageErrorIsTwoLines(t *testing.T) {
	var b bytes.Buffer
	printCompactUsageError(&b, errors.New("unknown flag: --bogus"), "deploy-camunda")
	assert.Equal(t, "Error: unknown flag: --bogus\nRun 'deploy-camunda --help' for usage.\n", b.String())
}

func TestPrintDeployPlan(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("CI", "")
	t.Setenv("GITHUB_ACTIONS", "")
	t.Setenv("FORCE_COLOR", "0")
	prev := logging.ColorEnabled
	t.Cleanup(func() { logging.ColorEnabled = prev })
	require.NoError(t, logging.Setup(logging.Options{LevelString: "info", ColorEnabled: true}))
	f := config.RuntimeFlags{}
	f.Deployment.Scenario = "elasticsearch"
	f.Deployment.Namespace = "demo"
	f.Deployment.LocalPreset = "kind"
	f.Deployment.ExtraValues = []string{"my.yaml"}
	f.Chart.ChartPath = "/repo/charts/camunda-platform-8.10"

	var b bytes.Buffer
	printDeployPlan(&b, &f)
	out := b.String()

	assert.NotContains(t, out, "\x1b[", "NO_COLOR must suppress ANSI escapes")
	assert.Equal(t, 6, strings.Count(out, "\n"))
	for _, want := range []string{
		"scenario:  elasticsearch",
		"chart:     camunda-platform-8.10",
		"namespace: demo",
		"context:   (current)",
		"values:    scenario layers + local-preset:kind, my.yaml",
	} {
		assert.Contains(t, out, want)
	}
}

func TestCompactOutputFlagDefaultsOff(t *testing.T) {
	root := NewRootCommand()
	fl := root.Flags().Lookup(compactOutputFlag)
	require.NotNil(t, fl)
	assert.Equal(t, "false", fl.DefValue)

	dc := newDeployScenarioCommand(root)
	assert.Same(t, fl, dc.Flags().Lookup(compactOutputFlag), "deploy scenario shares the root flag")
}
