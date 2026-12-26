// Copyright 2025 Camunda Services GmbH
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

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type ghCLI struct {
	repo    string
	timeout time.Duration
}

type workflowRun struct {
	DatabaseID int64  `json:"databaseId"`
	Conclusion string `json:"conclusion"`
}

func newGHCLI(repo string, timeout time.Duration) *ghCLI {
	return &ghCLI{repo: repo, timeout: timeout}
}

func (c *ghCLI) run(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("gh %s: timed out after %s",
				strings.Join(args, " "), c.timeout)
		}
		return "", fmt.Errorf("gh %s: %v: %s",
			strings.Join(args, " "), err,
			strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

func (c *ghCLI) FindRun(workflow, sha, event string) (string, error) {
	out, err := c.run("run", "list",
		"--repo", c.repo,
		"--workflow", workflow,
		"--commit", sha,
		"--event", event,
		"--limit", "10",
		"--json", "databaseId,conclusion")
	if err != nil {
		return "", err
	}
	var runs []workflowRun
	if err := json.Unmarshal([]byte(out), &runs); err != nil {
		return "", fmt.Errorf("parse workflow runs: %w", err)
	}
	return selectWorkflowRun(runs), nil
}

func selectWorkflowRun(runs []workflowRun) string {
	for _, run := range runs {
		if run.Conclusion != "cancelled" {
			return strconv.FormatInt(run.DatabaseID, 10)
		}
	}
	if len(runs) > 0 {
		return strconv.FormatInt(runs[0].DatabaseID, 10)
	}
	return ""
}

func (c *ghCLI) RunURL(runID string) (string, error) {
	return c.run("run", "view", runID,
		"--repo", c.repo,
		"--json", "url",
		"--jq", ".url")
}

func (c *ghCLI) RunAttempt(runID string) (int, error) {
	out, err := c.run("api",
		fmt.Sprintf("repos/%s/actions/runs/%s", c.repo, runID),
		"--jq", ".run_attempt")
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(out)
	if err != nil {
		return 0, fmt.Errorf("parse run_attempt %q: %v", out, err)
	}
	return n, nil
}

func (c *ghCLI) AttemptStatus(runID string, attempt int) (string, error) {
	return c.run("run", "view", runID,
		"--repo", c.repo,
		"--attempt", fmt.Sprintf("%d", attempt),
		"--json", "status",
		"--jq", ".status")
}

func (c *ghCLI) AttemptConclusion(runID string, attempt int) (string, error) {
	return c.run("run", "view", runID,
		"--repo", c.repo,
		"--attempt", fmt.Sprintf("%d", attempt),
		"--json", "conclusion",
		"--jq", ".conclusion")
}

func (c *ghCLI) AttemptJobs(runID string, attempt int) ([]Job, error) {
	out, err := c.run("api", "--paginate",
		fmt.Sprintf("repos/%s/actions/runs/%s/attempts/%d/jobs?per_page=100", c.repo, runID, attempt),
		"--jq", ".jobs[] | {name, conclusion, steps: [.steps[]? | {name, conclusion}]}")
	if err != nil {
		return nil, err
	}
	return parseJobs(out)
}

func parseJobs(out string) ([]Job, error) {
	var jobs []Job
	dec := json.NewDecoder(strings.NewReader(out))
	for dec.More() {
		var j struct {
			Name       string `json:"name"`
			Conclusion string `json:"conclusion"`
			Steps      []struct {
				Name       string `json:"name"`
				Conclusion string `json:"conclusion"`
			} `json:"steps"`
		}
		if err := dec.Decode(&j); err != nil {
			return nil, fmt.Errorf("parse jobs: %w", err)
		}
		job := Job{Name: j.Name, Conclusion: j.Conclusion}
		for _, s := range j.Steps {
			job.Steps = append(job.Steps, Step(s))
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

func (c *ghCLI) MergeQueueHeads(branch string) ([]string, error) {
	owner, name, _ := strings.Cut(c.repo, "/")
	out, err := c.run("api", "graphql",
		"-f", "query=query($owner: String!, $name: String!, $branch: String!) { repository(owner: $owner, name: $name) { mergeQueue(branch: $branch) { entries(first: 100) { nodes { headCommit { oid } } } } } }",
		"-f", "owner="+owner,
		"-f", "name="+name,
		"-f", "branch="+branch,
		"--jq", ".data.repository.mergeQueue.entries.nodes[].headCommit.oid")
	if err != nil {
		return nil, err
	}
	var heads []string
	for line := range strings.SplitSeq(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			heads = append(heads, line)
		}
	}
	return heads, nil
}

func (c *ghCLI) PullRequestHead(number string) (string, error) {
	return c.run("api",
		fmt.Sprintf("repos/%s/pulls/%s", c.repo, number),
		"--jq", ".head.sha")
}

func (c *ghCLI) Cancel(runID string) error {
	_, err := c.run("run", "cancel", runID,
		"--repo", c.repo)
	return err
}

func rerunArgs(runID, repo string) []string {
	return []string{"run", "rerun", runID, "--repo", repo}
}

func (c *ghCLI) Rerun(runID string) error {
	_, err := c.run(rerunArgs(runID, c.repo)...)
	if err != nil && strings.Contains(err.Error(), "already running") {
		return ErrRerunAlreadyRunning
	}
	return err
}
