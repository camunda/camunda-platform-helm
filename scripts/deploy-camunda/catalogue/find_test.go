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
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func recipe(name, version string) Recipe {
	return Recipe{Metadata: RecipeMetadata{Name: name, Catalogue: BuiltinCatalogueName(version)},
		Spec: RecipeSpec{Chart: ChartRef{Version: version, Path: "charts/camunda-platform-" + version}}}
}

func TestFind(t *testing.T) {
	recipes := []Recipe{
		recipe("elasticsearch", "8.10"), recipe("elasticsearch", "8.11"),
		recipe("opensearch", "8.11"), recipe("oidc", "8.10"),
	}
	t.Run("unique name", func(t *testing.T) {
		r, err := Find(recipes, "opensearch")
		require.NoError(t, err)
		assert.Equal(t, "8.11", r.Spec.Chart.Version)
	})
	t.Run("version qualified", func(t *testing.T) {
		r, err := Find(recipes, "8.10/elasticsearch")
		require.NoError(t, err)
		assert.Equal(t, "8.10", r.Spec.Chart.Version)
	})
	t.Run("ambiguous", func(t *testing.T) {
		_, err := Find(recipes, "elasticsearch")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "8.10/elasticsearch, 8.11/elasticsearch")
	})
	t.Run("unknown names closest matches and list scenarios", func(t *testing.T) {
		_, err := Find(recipes, "elasticserch")
		require.Error(t, err)
		assert.Contains(t, err.Error(), `unknown scenario "elasticserch"`)
		assert.Contains(t, err.Error(), "elasticsearch (8.10), elasticsearch (8.11)")
		assert.Contains(t, err.Error(), "list scenarios")
	})
	t.Run("unknown without close match", func(t *testing.T) {
		_, err := Find(recipes, "zzzzzzzz")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "closest matches: none")
		assert.Contains(t, err.Error(), "list scenarios")
	})
}

func TestRegistryScenarioNameDiffersFromID(t *testing.T) {
	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	r := recipe("no-secondary-storage", "8.11")
	name, err := RegistryScenarioName(root, r)
	require.NoError(t, err)
	assert.Equal(t, "noSecondaryStorage", name)
	name, err = RegistryScenarioName(root, recipe("elasticsearch", "8.10"))
	require.NoError(t, err)
	assert.Equal(t, "elasticsearch", name)
}
