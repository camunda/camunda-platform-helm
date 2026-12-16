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

package catalogue

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
)

// ListEntry is the summary of one Recipe printed by `list scenarios`.
type ListEntry struct {
	Name         string   `json:"name"`
	ChartVersion string   `json:"chartVersion"`
	Identity     string   `json:"identity"`
	Auth         string   `json:"auth"`
	Selections   []string `json:"persistenceAndFeatures"`
	Description  string   `json:"description"`
}

// Summarize maps Recipes onto ListEntries. Selections are the
// persistence and feature value refs of the Recipe.
func Summarize(recipes []Recipe) []ListEntry {
	out := make([]ListEntry, 0, len(recipes))
	for _, r := range recipes {
		e := ListEntry{
			Name:         r.Metadata.Name,
			ChartVersion: r.Spec.Chart.Version,
			Selections:   []string{},
			Description:  firstLine(r.Metadata.Description),
		}
		for _, ref := range r.Spec.Values {
			kind, v, ok := strings.Cut(ref, ":")
			if !ok {
				continue
			}
			switch kind {
			case "identity":
				e.Identity = v
			case "auth":
				e.Auth = v
			case "persistence", "feature":
				e.Selections = append(e.Selections, v)
			}
		}
		out = append(out, e)
	}
	return out
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return strings.TrimSpace(line)
}

// FilterByChartVersion keeps the Recipes of one chart version. An empty
// version keeps all. An unknown version returns an error naming the valid
// versions.
func FilterByChartVersion(recipes []Recipe, version string) ([]Recipe, error) {
	if version == "" {
		return recipes, nil
	}
	seen := map[string]bool{}
	var out []Recipe
	for _, r := range recipes {
		seen[r.Spec.Chart.Version] = true
		if r.Spec.Chart.Version == version {
			out = append(out, r)
		}
	}
	if !seen[version] {
		valid := make([]string, 0, len(seen))
		for v := range seen {
			valid = append(valid, v)
		}
		sort.Strings(valid)
		return nil, fmt.Errorf("unknown chart version %q; valid versions: %s", version, strings.Join(valid, ", "))
	}
	return out, nil
}

// WriteTable writes entries as an aligned text table.
func WriteTable(w io.Writer, entries []ListEntry) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tCHART\tIDENTITY\tAUTH\tPERSISTENCE+FEATURES\tDESCRIPTION")
	for _, e := range entries {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			e.Name, e.ChartVersion, dash(e.Identity), dash(e.Auth), dash(strings.Join(e.Selections, ",")), e.Description)
	}
	return tw.Flush()
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// WriteJSON writes entries as an indented JSON array.
func WriteJSON(w io.Writer, entries []ListEntry) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(entries)
}
