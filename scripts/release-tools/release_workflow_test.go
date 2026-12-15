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

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type sourceWorkflow struct {
	Jobs map[string]struct {
		Outputs map[string]string `yaml:"outputs"`
		Steps   []struct {
			ID   string            `yaml:"id"`
			Name string            `yaml:"name"`
			Uses string            `yaml:"uses"`
			Run  string            `yaml:"run"`
			If   string            `yaml:"if"`
			With map[string]string `yaml:"with"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func sourceTestWorkflow(t *testing.T, file string) sourceWorkflow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", file))
	if err != nil {
		t.Fatal(err)
	}
	var workflow sourceWorkflow
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	return workflow
}

func (w sourceWorkflow) stepRun(t *testing.T, job, name string) string {
	t.Helper()
	for _, step := range w.Jobs[job].Steps {
		if step.Name == name {
			return step.Run
		}
	}
	t.Fatalf("job %q has no step %q", job, name)
	return ""
}

func TestReleaseWorkflowsPassArtifactSources(t *testing.T) {
	public := sourceTestWorkflow(t, "chart-release-public.yaml")
	if public.Jobs["release"].Outputs["source-commit"] != "${{ steps.parse.outputs.commit_sha }}" ||
		public.Jobs["release"].Outputs["previous-source-commit"] != "${{ steps.history.outputs.previous_commit_sha }}" {
		t.Error("the release job must export both artifact-source commits")
	}
	for _, tc := range []struct {
		file, job, step string
		args            []string
	}{
		{"chart-release-public.yaml", "release", "Run Chart Releaser - Tagging/Uploading",
			[]string{`--commit "${{ steps.parse.outputs.commit_sha }}"`}},
		{"chart-release-public.yaml", "post-release", "Label PRs with version",
			[]string{`sourceSHA="${{ needs.release.outputs.source-commit }}"`, `previousSourceSHA="${{ needs.release.outputs.previous-source-commit }}"`}},
		{"chart-build-dev.yaml", "build", "Generate RELEASE-NOTES.md",
			[]string{`--source "${GITHUB_SHA}"`, `--previous-source "${{ steps.history.outputs.previous_commit_sha }}"`}},
		{"chart-promote-rc.yaml", "promote-rc", "Generate release files on the release-please PR",
			[]string{`--source "${{ steps.parse.outputs.sha }}"`, `--previous-source "${{ steps.history.outputs.previous_commit_sha }}"`}},
	} {
		run := sourceTestWorkflow(t, tc.file).stepRun(t, tc.job, tc.step)
		for _, arg := range tc.args {
			if !strings.Contains(run, arg) {
				t.Errorf("%s: step %q lacks %s", tc.file, tc.step, arg)
			}
		}
	}
}

func TestPublicReleaseSlackRouting(t *testing.T) {
	const (
		reportImport = "post-release/Import Vault secrets for the release report"
		reportSecret = "secret/data/products/smx/ci/slack SLACK_BOT_TOKEN;"
		reportStep   = "post-release/Notify Slack of release completion"
		reportToken  = "${{ steps.vault-report.outputs.SLACK_BOT_TOKEN }}"
		reportChan   = "channel: C03RPUX701W\n"
	)
	alerts := map[string]string{
		"post-release/Alert if release-please PR was not queued for merge": "${{ steps.vault-notification.outputs.SLACK_DISTRO_BOT_WEBHOOK }}",
		"post-release/Alert if the merge-queue shepherd did not start":     "${{ steps.vault-notification.outputs.SLACK_DISTRO_BOT_WEBHOOK }}",
		"notify-on-failure/Send Slack notification":                        "${{ steps.secrets.outputs.SLACK_DISTRO_BOT_WEBHOOK }}",
	}
	workflow := sourceTestWorkflow(t, "chart-release-public.yaml")
	found := 0
	for job, def := range workflow.Jobs {
		for _, step := range def.Steps {
			key := job + "/" + step.Name
			if strings.HasPrefix(step.Uses, "hashicorp/vault-action@") &&
				strings.Contains(step.With["secrets"], reportSecret) != (key == reportImport) {
				t.Errorf("%s: only %q may import %s", key, reportImport, reportSecret)
			}
			if !strings.HasPrefix(step.Uses, "slackapi/slack-github-action@") {
				continue
			}
			found++
			if key == reportStep {
				if step.With["method"] != "chat.postMessage" || step.With["token"] != reportToken ||
					step.With["webhook"] != "" || !strings.HasPrefix(step.With["payload"], reportChan) {
					t.Errorf("%s: must post with %s to %s", key, reportToken, reportChan)
				}
				continue
			}
			if step.With["webhook"] != alerts[key] || step.With["webhook-type"] != "incoming-webhook" ||
				step.With["token"] != "" {
				t.Errorf("%s: webhook is %q, want the incoming webhook %q", key, step.With["webhook"], alerts[key])
			}
		}
	}
	if found != len(alerts)+1 {
		t.Errorf("found %d Slack steps, want %d", found, len(alerts)+1)
	}
}
