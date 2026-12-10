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
	"fmt"
	"io"
	"path/filepath"
	"scripts/camunda-core/pkg/logging"
	"scripts/deploy-camunda/config"
	"strconv"
	"strings"

	"github.com/jwalton/gchalk"
)

const compactOutputFlag = "compact-output"

var compactOutput bool

// compactRequested scans raw args because a flag parse error stops cobra
// before compactOutput is bound.
func compactRequested(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		name, val, hasVal := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if !strings.HasPrefix(a, "--") || name != compactOutputFlag {
			continue
		}
		if !hasVal {
			return true
		}
		b, err := strconv.ParseBool(val)
		return err == nil && b
	}
	return false
}

func printCompactUsageError(w io.Writer, err error, cmdPath string) {
	fmt.Fprintf(w, "Error: %v\nRun '%s --help' for usage.\n", err, cmdPath)
}

func planValuesFiles(f *config.RuntimeFlags) []string {
	var files []string
	for _, o := range f.Chart.ChartRootOverlays {
		files = append(files, fmt.Sprintf("values-%s.yaml", o))
	}
	if f.Deployment.LocalPreset != "" {
		files = append(files, "local-preset:"+f.Deployment.LocalPreset)
	}
	return append(files, f.Deployment.ExtraValues...)
}

func planChartVersion(c config.ChartFlags) string {
	if c.ChartVersion != "" {
		return c.ChartVersion
	}
	return filepath.Base(c.ChartPath)
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func printDeployPlan(w io.Writer, f *config.RuntimeFlags) {
	values := "scenario layers only"
	if extra := planValuesFiles(f); len(extra) > 0 {
		values = "scenario layers + " + strings.Join(extra, ", ")
	}
	rows := [][2]string{
		{"scenario", f.Deployment.Scenario},
		{"chart", planChartVersion(f.Chart)},
		{"namespace", f.Deployment.Namespace},
		{"context", orDefault(f.Test.KubeContext, "(current)")},
		{"values", values},
	}
	fmt.Fprintln(w, logging.Emphasize("Deploy plan:", gchalk.Bold))
	for _, r := range rows {
		fmt.Fprintf(w, "  %-10s %s\n", r[0]+":", r[1])
	}
}
