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
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	contract "scripts/camunda-core/pkg/credentials"
	"scripts/camunda-core/pkg/kube"
	"scripts/deploy-camunda/config"
	"scripts/deploy-camunda/pkg/deployer"

	"gopkg.in/yaml.v3"
)

// integrationCredentialsProbe is the read-only cluster access the
// integration-test-credentials preflight needs.
type integrationCredentialsProbe interface {
	HasCRD(ctx context.Context, group, kind string) (bool, error)
	GetSecretData(ctx context.Context, namespace, secretName string) (map[string]string, error)
}

var newIntegrationCredentialsProbe = func(kubeContext string) (integrationCredentialsProbe, error) {
	return kube.NewClient("", kubeContext)
}

// IntegrationCredentialsKeys returns the sorted keys of the
// integration-test-credentials Secret referenced by the given values files,
// through existingSecret (a name, or a map with name) with existingSecretKey,
// passwordSecretKey or secretKeys, or through secretKeyRef name/key.
func IntegrationCredentialsKeys(valuesFiles []string) ([]string, error) {
	values, err := effectiveValues("", valuesFiles, nil, nil)
	if err != nil {
		return nil, err
	}
	return credentialKeys(values), nil
}

func credentialKeys(values map[string]any) []string {
	seen := map[string]struct{}{}
	collectCredentialKeys(values, seen)
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// effectiveValues coalesces values the way helm install does: the chart's
// values.yaml, then each values file in order, then --set pairs. Maps merge
// deeply, other values (arrays included) replace, and null removes a key.
func effectiveValues(chartDir string, valuesFiles []string, setPairs map[string]string, extraArgs []string) (map[string]any, error) {
	files := append([]string{}, valuesFiles...)
	if chartDir != "" {
		if _, err := os.Stat(filepath.Join(chartDir, "values.yaml")); err == nil {
			files = append([]string{filepath.Join(chartDir, "values.yaml")}, files...)
		}
	}
	argFiles, argSets := parseHelmValueArgs(extraArgs)
	files = append(files, argFiles...)

	values := map[string]any{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("read values file %s: %w", f, err)
		}
		dec := yaml.NewDecoder(strings.NewReader(string(data)))
		for {
			var doc map[string]any
			if err := dec.Decode(&doc); err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				return nil, fmt.Errorf("parse values file %s: %w", f, err)
			}
			coalesceValues(values, doc)
		}
	}

	setKeys := make([]string, 0, len(setPairs))
	for k := range setPairs {
		setKeys = append(setKeys, k)
	}
	sort.Strings(setKeys)
	for _, k := range setKeys {
		applySetPair(values, k, setPairs[k])
	}
	for _, pair := range argSets {
		k, v, _ := strings.Cut(pair, "=")
		applySetPair(values, k, v)
	}
	return values, nil
}

func coalesceValues(dst, src map[string]any) {
	for k, v := range src {
		if v == nil {
			delete(dst, k)
			continue
		}
		srcMap, srcIsMap := v.(map[string]any)
		dstMap, dstIsMap := dst[k].(map[string]any)
		if srcIsMap && dstIsMap {
			coalesceValues(dstMap, srcMap)
			continue
		}
		dst[k] = v
	}
}

// parseHelmValueArgs returns the -f/--values files and the --set/--set-string
// pairs found in extra helm arguments, in order.
func parseHelmValueArgs(args []string) (files, sets []string) {
	for i := 0; i < len(args); i++ {
		name, val, hasVal := strings.Cut(args[i], "=")
		switch name {
		case "-f", "--values", "--set", "--set-string":
		default:
			continue
		}
		if !hasVal {
			if i+1 >= len(args) {
				break
			}
			i++
			val = args[i]
		}
		if name == "-f" || name == "--values" {
			files = append(files, strings.Split(val, ",")...)
			continue
		}
		for pair := range strings.SplitSeq(val, ",") {
			if strings.Contains(pair, "=") {
				sets = append(sets, pair)
			}
		}
	}
	return files, sets
}

// applySetPair applies a dotted --set key. Keys with list indexes are left
// alone; the value is typed the way helm types null, true and false.
func applySetPair(values map[string]any, key, raw string) {
	if key == "" || strings.ContainsAny(key, "[]") {
		return
	}
	parts := strings.Split(key, ".")
	node := values
	for _, p := range parts[:len(parts)-1] {
		next, ok := node[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			node[p] = next
		}
		node = next
	}
	last := parts[len(parts)-1]
	switch raw {
	case "null":
		delete(node, last)
	case "true":
		node[last] = true
	case "false":
		node[last] = false
	default:
		node[last] = raw
	}
}

// collectCredentialKeys skips maps with enabled: false.
func collectCredentialKeys(node any, seen map[string]struct{}) {
	if m, ok := node.(map[string]any); ok {
		if enabled, isBool := m["enabled"].(bool); isBool && !enabled {
			return
		}
	}
	switch n := node.(type) {
	case map[string]any:
		if existingSecretName(n["existingSecret"]) == contract.SecretName {
			for _, field := range []string{"existingSecretKey", "passwordSecretKey"} {
				if k, _ := n[field].(string); k != "" {
					seen[k] = struct{}{}
				}
			}
			if sk, ok := n["secretKeys"].(map[string]any); ok {
				for _, v := range sk {
					if k, _ := v.(string); k != "" {
						seen[k] = struct{}{}
					}
				}
			}
		}
		if s, _ := n["name"].(string); s == contract.SecretName {
			if k, _ := n["key"].(string); k != "" {
				seen[k] = struct{}{}
			}
		}
		for _, v := range n {
			collectCredentialKeys(v, seen)
		}
	case []any:
		for _, v := range n {
			collectCredentialKeys(v, seen)
		}
	}
}

func existingSecretName(v any) string {
	switch s := v.(type) {
	case string:
		return s
	case map[string]any:
		name, _ := s["name"].(string)
		return name
	}
	return ""
}

// checkIntegrationCredentials fails before Helm runs when the values chain
// references integration-test-credentials and nothing will provide it: ESO is
// absent or disabled, the Secret does not exist in the namespace, and no
// --integration-test-credentials-file is set. With ESO installed and
// --external-secrets enabled it returns nil without reading any Secret.
func checkIntegrationCredentials(ctx context.Context, flags *config.RuntimeFlags, namespace string, valuesFiles []string) error {
	if flags.SkipPreflight || flags.Deployment.RenderTemplates {
		return nil
	}
	values, err := effectiveValues(flags.Chart.ChartPath, valuesFiles, flags.Deployment.ExtraHelmSets, flags.Deployment.ExtraHelmArgs)
	if err != nil {
		return err
	}
	keys := credentialKeys(values)
	if len(keys) == 0 {
		return nil
	}

	if file := flags.Secrets.IntegrationCredentialsFile; file != "" {
		data, err := deployer.ReadCredentialsEnvFile(file)
		if err != nil {
			return err
		}
		missing := contract.MissingKeys(data, keys)
		if len(missing) > 0 {
			return fmt.Errorf("preflight failed before helm: --integration-test-credentials-file %s lacks %d key(s) the values chain reads from Secret %q: %s",
				file, len(missing), contract.SecretName, strings.Join(missing, ", "))
		}
		return nil
	}

	probe, err := newIntegrationCredentialsProbe(flags.Test.KubeContext)
	if err != nil {
		return fmt.Errorf("preflight: cannot reach cluster to check Secret %q: %w", contract.SecretName, err)
	}

	esoPresent, err := probe.HasCRD(ctx, "external-secrets.io", "ExternalSecret")
	if err != nil {
		return fmt.Errorf("preflight: cannot check for the External Secrets Operator: %w", err)
	}
	if esoPresent && flags.Secrets.ExternalSecrets {
		return nil
	}

	if !flags.Deployment.DeleteNamespaceFirst {
		data, err := probe.GetSecretData(ctx, namespace, contract.SecretName)
		if err != nil {
			return fmt.Errorf("preflight: cannot read Secret %q in namespace %q: %w", contract.SecretName, namespace, err)
		}
		if data != nil {
			return nil
		}
	}

	reason := "the External Secrets Operator is not installed (no ExternalSecret CRD)"
	if esoPresent {
		reason = "--external-secrets=false"
	}
	return fmt.Errorf("preflight failed before helm: Secret %q does not exist in namespace %q and nothing will create it (%s).\n"+
		"The values chain reads these %d key(s) from it: %s\n"+
		"Create it first (kubectl -n %s create secret generic %s --from-env-file=<file>), "+
		"or pass --integration-test-credentials-file <file> with one KEY=value line per key, or --skip-preflight",
		contract.SecretName, namespace, reason, len(keys), strings.Join(keys, ", "),
		namespace, contract.SecretName)
}
