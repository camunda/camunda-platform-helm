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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteMirrorRegistryValuesAbsentLeavesChainUnchanged(t *testing.T) {
	file, err := writeMirrorRegistryValues([]string{"does-not-matter.yaml"}, "", t.TempDir())
	if err != nil || file != "" {
		t.Fatalf("writeMirrorRegistryValues() = %q, %v; want no file", file, err)
	}
}

func TestWriteMirrorRegistryValuesUsesLastListAtEachPath(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.yaml")
	second := filepath.Join(dir, "second.yaml")
	writeFile(t, first, "identity:\n  initContainers:\n    - name: a\n      image: busybox:1.36\nconnectors:\n  initContainers:\n    - name: b\n      image: busybox:1.36\n")
	writeFile(t, second, "identity:\n  initContainers:\n    - name: c\n      image: alpine:3\n")
	file, err := writeMirrorRegistryValues([]string{first, second}, "mirror.example.com", dir)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := loadValuesDoc(file)
	if err != nil {
		t.Fatal(err)
	}
	if got := doc["global"].(map[string]any)["image"].(map[string]any)["registry"]; got != "mirror.example.com" {
		t.Fatalf("global.image.registry = %v", got)
	}
	if _, ok := doc["identity"]; ok {
		t.Fatalf("identity.initContainers has no busybox in the winning layer and must not be written: %v", doc["identity"])
	}
	got := doc["connectors"].(map[string]any)["initContainers"].([]any)[0].(map[string]any)["image"]
	if got != "mirror.example.com/busybox:1.36" {
		t.Fatalf("connectors init image = %v", got)
	}
}

func TestMirrorRegistryRender(t *testing.T) {
	if _, err := exec.LookPath("helm"); err != nil {
		t.Skip("helm not installed")
	}
	const registry = "mirror.example.com:5000"
	for _, version := range []string{"8.10", "8.11"} {
		t.Run(version, func(t *testing.T) {
			chart := filepath.Join("..", "..", "..", "charts", "camunda-platform-"+version)
			if _, err := os.Stat(filepath.Join(chart, "charts")); err != nil {
				t.Skipf("run helm dependency update %s first", chart)
			}
			common := filepath.Join(chart, "test", "integration", "scenarios", "common", "values-integration-test.yaml")
			mirror, err := writeMirrorRegistryValues([]string{common}, registry, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command("helm", "template", "integration", chart, "-f", common, "-f", mirror, "--set", "orchestration.data.secondaryStorage.type=elasticsearch").CombinedOutput()
			if err != nil {
				t.Fatalf("helm template: %v\n%s", err, out)
			}
			rendered := string(out)
			if strings.Contains(rendered, "image: busybox:") || strings.Contains(rendered, "image: \"busybox:") {
				t.Fatalf("busybox image rendered without %s", registry)
			}
			if !strings.Contains(rendered, registry+"/busybox:1.36") {
				t.Fatalf("no busybox image from %s in render", registry)
			}
			if !strings.Contains(rendered, "image: "+registry+"/camunda/") && !strings.Contains(rendered, "image: \""+registry+"/camunda/") {
				t.Fatalf("no chart image from global.image.registry %s in render", registry)
			}
		})
	}
}
