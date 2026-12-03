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
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

const maxSuggestions = 5

// Find resolves query to exactly one Recipe. The query is a recipe name, or
// <chart version>/<name> to pick one chart version. An unknown or ambiguous
// query returns an error that names the closest matches or the candidates.
func Find(recipes []Recipe, query string) (Recipe, error) {
	version, name, qualified := strings.Cut(query, "/")
	if !qualified {
		version, name = "", query
	}
	var hits []Recipe
	for _, r := range recipes {
		if r.Metadata.Name == name && (version == "" || r.Spec.Chart.Version == version) {
			hits = append(hits, r)
		}
	}
	switch len(hits) {
	case 1:
		return hits[0], nil
	case 0:
		return Recipe{}, fmt.Errorf("unknown scenario %q; closest matches: %s; run 'deploy-camunda list scenarios' to see all recipes",
			query, closestMatches(recipes, query))
	}
	versions := make([]string, 0, len(hits))
	for _, r := range hits {
		versions = append(versions, r.Spec.Chart.Version+"/"+name)
	}
	return Recipe{}, fmt.Errorf("scenario %q exists in several chart versions (%s); name one of them or pass --chart-version",
		name, strings.Join(versions, ", "))
}

// RegistryScenarioName returns the registry scenario name a Recipe deploys
// as. A Recipe is named after its manifest id, which can differ from the
// name the single-deploy path matches against (for example id
// no-secondary-storage deploys as noSecondaryStorage).
func RegistryScenarioName(repoRoot string, r Recipe) (string, error) {
	var sf struct {
		Name string `yaml:"name"`
	}
	path := filepath.Join(repoRoot, filepath.FromSlash(r.Spec.Chart.Path), "test", "ci", "registry", "scenarios", r.Metadata.Name+".yaml")
	if err := readYAML(path, &sf); err != nil {
		return "", err
	}
	if sf.Name == "" {
		return "", fmt.Errorf("%s declares no name", path)
	}
	return sf.Name, nil
}

func closestMatches(recipes []Recipe, query string) string {
	_, name, qualified := strings.Cut(query, "/")
	if !qualified {
		name = query
	}
	type candidate struct {
		label string
		score int
	}
	var cands []candidate
	seen := map[string]bool{}
	for _, r := range recipes {
		label := r.Metadata.Name + " (" + r.Spec.Chart.Version + ")"
		if seen[label] {
			continue
		}
		seen[label] = true
		d := editDistance(strings.ToLower(name), strings.ToLower(r.Metadata.Name))
		switch {
		case strings.Contains(r.Metadata.Name, name) && name != "":
			d = 0
		case d > max(2, len(name)/3):
			continue
		}
		cands = append(cands, candidate{label, d})
	}
	if len(cands) == 0 {
		return "none"
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score < cands[j].score
		}
		return cands[i].label < cands[j].label
	})
	labels := make([]string, 0, maxSuggestions)
	for _, c := range cands[:min(len(cands), maxSuggestions)] {
		labels = append(labels, c.label)
	}
	return strings.Join(labels, ", ")
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
