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
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func listFixture() []Recipe {
	return []Recipe{
		{
			Metadata: RecipeMetadata{Name: "elasticsearch", Description: "registry scenario elasticsearch (shortname es, tier 1, enabled true)"},
			Spec: RecipeSpec{
				Chart:  ChartRef{Version: "8.9", Path: "charts/camunda-platform-8.9"},
				Values: []string{"auth:keycloak", "identity:keycloak", "persistence:elasticsearch", "feature:multitenancy", "file:extra.yaml"},
			},
		},
		{
			Metadata: RecipeMetadata{Name: "opensearch", Description: "first line\nsecond line"},
			Spec: RecipeSpec{
				Chart:  ChartRef{Version: "8.10", Path: "charts/camunda-platform-8.10"},
				Values: []string{"persistence:opensearch"},
			},
		},
	}
}

func TestListGolden(t *testing.T) {
	entries := Summarize(listFixture())
	cases := []struct {
		golden string
		write  func(*bytes.Buffer) error
	}{
		{"testdata/list_scenarios_table.golden", func(b *bytes.Buffer) error { return WriteTable(b, entries) }},
		{"testdata/list_scenarios_json.golden", func(b *bytes.Buffer) error { return WriteJSON(b, entries) }},
	}
	for _, tc := range cases {
		t.Run(tc.golden, func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, tc.write(&buf))
			if *updateGolden {
				require.NoError(t, os.WriteFile(tc.golden, buf.Bytes(), 0o644))
			}
			want, err := os.ReadFile(tc.golden)
			require.NoError(t, err)
			assert.Equal(t, string(want), buf.String())
		})
	}
}

func TestFilterByChartVersion(t *testing.T) {
	got, err := FilterByChartVersion(listFixture(), "8.10")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "opensearch", got[0].Metadata.Name)

	all, err := FilterByChartVersion(listFixture(), "")
	require.NoError(t, err)
	assert.Len(t, all, 2)

	_, err = FilterByChartVersion(listFixture(), "9.9")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `unknown chart version "9.9"; valid versions: 8.10, 8.9`)
}
