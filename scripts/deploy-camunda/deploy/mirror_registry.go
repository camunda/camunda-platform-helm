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
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

const busyboxRepository = "busybox"

// writeMirrorRegistryValues writes a values file that sets global.image.registry to registry and
// prefixes registry to every busybox image in the list values that win across chain.
// Helm replaces lists wholesale, so each rewritten list is the last one in chain at its path.
func writeMirrorRegistryValues(chain []string, registry, tempDir string) (string, error) {
	if registry == "" {
		return "", nil
	}
	lists := map[string][]any{}
	for _, file := range chain {
		doc, err := loadValuesDoc(file)
		if err != nil {
			return "", fmt.Errorf("reading %s: %w", file, err)
		}
		collectLists("", doc, lists)
	}
	out := map[string]any{"global": map[string]any{"image": map[string]any{"registry": registry}}}
	paths := make([]string, 0, len(lists))
	for path := range lists {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		if rewritten, ok := mirrorBusyboxImages(lists[path], registry); ok {
			setPath(out, strings.Split(path, "."), rewritten)
		}
	}
	mirrorPath := filepath.Join(tempDir, "values-mirror-registry.yaml")
	if err := writeValuesDoc(mirrorPath, out); err != nil {
		return "", fmt.Errorf("writing mirror registry values: %w", err)
	}
	return mirrorPath, nil
}

func collectLists(path string, node map[string]any, lists map[string][]any) {
	for key, child := range node {
		childPath := key
		if path != "" {
			childPath = path + "." + key
		}
		switch v := child.(type) {
		case map[string]any:
			collectLists(childPath, v, lists)
		case []any:
			lists[childPath] = v
		}
	}
}

func mirrorBusyboxImages(list []any, registry string) ([]any, bool) {
	out := make([]any, len(list))
	changed := false
	for i, item := range list {
		out[i] = item
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		image, ok := entry["image"].(string)
		if !ok || !isBusyboxImage(image) {
			continue
		}
		copied := make(map[string]any, len(entry))
		for k, v := range entry {
			copied[k] = v
		}
		copied["image"] = registry + "/" + image
		out[i] = copied
		changed = true
	}
	return out, changed
}

func isBusyboxImage(image string) bool {
	return image == busyboxRepository || strings.HasPrefix(image, busyboxRepository+":") || strings.HasPrefix(image, busyboxRepository+"@")
}

func setPath(doc map[string]any, keys []string, value any) {
	for _, key := range keys[:len(keys)-1] {
		next, ok := doc[key].(map[string]any)
		if !ok {
			next = map[string]any{}
			doc[key] = next
		}
		doc = next
	}
	doc[keys[len(keys)-1]] = value
}
