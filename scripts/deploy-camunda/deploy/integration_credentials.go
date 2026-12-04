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
	"sort"
	"strings"

	"scripts/camunda-core/pkg/kube"
	"scripts/deploy-camunda/config"
	"scripts/deploy-camunda/pkg/deployer"

	"gopkg.in/yaml.v3"
)

// IntegrationCredentialsSecret is the Secret the scenario values chain reads
// test credentials from.
const IntegrationCredentialsSecret = "integration-test-credentials"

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
// through either existingSecret/existingSecretKey or secretKeyRef name/key.
func IntegrationCredentialsKeys(valuesFiles []string) ([]string, error) {
	seen := map[string]struct{}{}
	for _, f := range valuesFiles {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("read values file %s: %w", f, err)
		}
		dec := yaml.NewDecoder(strings.NewReader(string(data)))
		for {
			var doc any
			if err := dec.Decode(&doc); err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				return nil, fmt.Errorf("parse values file %s: %w", f, err)
			}
			collectCredentialKeys(doc, seen)
		}
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}

func collectCredentialKeys(node any, seen map[string]struct{}) {
	switch n := node.(type) {
	case map[string]any:
		if s, _ := n["existingSecret"].(string); s == IntegrationCredentialsSecret {
			if k, _ := n["existingSecretKey"].(string); k != "" {
				seen[k] = struct{}{}
			}
		}
		if s, _ := n["name"].(string); s == IntegrationCredentialsSecret {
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

// ReadIntegrationCredentialsFile reads a KEY=value env file holding the
// integration-test-credentials data.
func ReadIntegrationCredentialsFile(path string) (map[string]string, error) {
	return deployer.ReadCredentialsEnvFile(path)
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
	keys, err := IntegrationCredentialsKeys(valuesFiles)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}

	if file := flags.Secrets.IntegrationCredentialsFile; file != "" {
		data, err := ReadIntegrationCredentialsFile(file)
		if err != nil {
			return err
		}
		var missing []string
		for _, k := range keys {
			if _, ok := data[k]; !ok {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("preflight failed before helm: --integration-test-credentials-file %s lacks %d key(s) the values chain reads from Secret %q: %s",
				file, len(missing), IntegrationCredentialsSecret, strings.Join(missing, ", "))
		}
		return nil
	}

	probe, err := newIntegrationCredentialsProbe(flags.Test.KubeContext)
	if err != nil {
		return fmt.Errorf("preflight: cannot reach cluster to check Secret %q: %w", IntegrationCredentialsSecret, err)
	}

	esoPresent, err := probe.HasCRD(ctx, "external-secrets.io", "ExternalSecret")
	if err != nil {
		return fmt.Errorf("preflight: cannot check for the External Secrets Operator: %w", err)
	}
	if esoPresent && flags.Secrets.ExternalSecrets {
		return nil
	}

	if !flags.Deployment.DeleteNamespaceFirst {
		data, err := probe.GetSecretData(ctx, namespace, IntegrationCredentialsSecret)
		if err != nil {
			return fmt.Errorf("preflight: cannot read Secret %q in namespace %q: %w", IntegrationCredentialsSecret, namespace, err)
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
		IntegrationCredentialsSecret, namespace, reason, len(keys), strings.Join(keys, ", "),
		namespace, IntegrationCredentialsSecret)
}
