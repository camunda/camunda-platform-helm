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
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"scripts/deploy-camunda/config"
)

//go:embed data/local-preset-kind.yaml
var localPresetKindYAML []byte

var localPresets = map[string][]byte{
	"kind": localPresetKindYAML,
}

// localPresetHosts seeds CAMUNDA_HOSTNAME at the lowest precedence: the
// process environment, .env and a resolved ingress hostname override it.
var localPresetHosts = map[string]string{
	"kind": "camunda.localtest.me",
}

// localPresetFile writes the named preset into dir and returns its path.
// An empty name returns "".
func localPresetFile(name, dir string) (string, error) {
	if name == "" {
		return "", nil
	}
	data, ok := localPresets[name]
	if !ok {
		return "", fmt.Errorf("unknown --local-preset %q (supported: kind)", name)
	}
	path := filepath.Join(dir, "local-preset-"+name+".yaml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", fmt.Errorf("write local preset %q: %w", name, err)
	}
	return path, nil
}

// extraValuesWithLocalPreset returns the --extra-values list with the
// --local-preset file, if any, in front so the user's files still win.
func extraValuesWithLocalPreset(flags *config.RuntimeFlags, dir string) ([]string, error) {
	preset, err := localPresetFile(flags.Deployment.LocalPreset, dir)
	if err != nil || preset == "" {
		return flags.Deployment.ExtraValues, err
	}
	return append([]string{preset}, flags.Deployment.ExtraValues...), nil
}
