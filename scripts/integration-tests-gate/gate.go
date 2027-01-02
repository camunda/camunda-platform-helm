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
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type ghClient interface {
	FindRun(workflow, sha, event string) (string, error)
	RunURL(runID string) (string, error)
	RunAttempt(runID string) (int, error)
	AttemptStatus(runID string, attempt int) (string, error)
	AttemptConclusion(runID string, attempt int) (string, error)
	AttemptJobs(runID string, attempt int) ([]Job, error)
	Rerun(runID string) error
	Cancel(runID string) error
	MergeQueueHeads(branch string) ([]string, error)
	PullRequestHead(number string) (string, error)
}

type Job struct {
	Name       string
	Conclusion string
	Steps      []Step
}

type Step struct {
	Name       string
	Conclusion string
}

type Gate struct {
	Client      ghClient
	Workflow    string
	QueueBranch string
	PRNumber    string

	DiscoveryTries    int
	DiscoveryInterval time.Duration

	PollInterval         time.Duration
	MaxConsecutiveErrors int

	RegistrationTries    int
	RegistrationInterval time.Duration

	RunAttemptTries   int
	RunAttemptBackoff time.Duration

	RerunTries   int
	RerunBackoff time.Duration

	Sleep func(time.Duration)
	// Logf prints human-readable progress to stderr.
	Logf func(format string, args ...any)
	// Cmdf prints GitHub Actions workflow commands (::group::,
	// ::endgroup::, ::warning::) to stdout.
	Cmdf func(format string, args ...any)

	mergeGroupSHA  string
	mergeGroupSeen bool
	pullRequestSHA string
}

func ResolveSHA(event, prHeadSHA, mgHeadSHA string) (string, error) {
	switch event {
	case "pull_request", "pull_request_target":
		if prHeadSHA == "" {
			return "", fmt.Errorf("missing pull_request head sha")
		}
		return prHeadSHA, nil
	case "merge_group":
		if mgHeadSHA == "" {
			return "", fmt.Errorf("missing merge_group head sha")
		}
		return mgHeadSHA, nil
	default:
		return "", fmt.Errorf("unsupported event: %s", event)
	}
}

// ResolveDispatchOverride remaps the event and SHAs when the gate is
// triggered manually via workflow_dispatch with an OVERRIDE_SHA. If
// overrideSHA is empty the inputs pass through unchanged.
func ResolveDispatchOverride(
	event, prHead, mgHead, overrideSHA, overrideEvent string,
) (string, string, string) {
	if overrideSHA == "" {
		return event, prHead, mgHead
	}
	resolved := overrideEvent
	if resolved == "" {
		resolved = "pull_request"
	}
	return resolved, overrideSHA, overrideSHA
}

func (g *Gate) Discover(sha, event string) (runID, runURL string, err error) {
	for i := 0; i < g.DiscoveryTries; i++ {
		runID, err = g.Client.FindRun(g.Workflow, sha, event)
		if err == nil && runID != "" {
			break
		}
		if err != nil {
			g.Logf("matrix run lookup failed (%d/%d): %v", i+1, g.DiscoveryTries, err)
		} else {
			g.Logf("matrix run not yet visible (%d/%d)", i+1, g.DiscoveryTries)
		}
		g.Sleep(g.DiscoveryInterval)
	}
	if runID == "" {
		if err != nil {
			return "", "", fmt.Errorf("no matrix run for %s @ %s: %w", g.Workflow, sha, err)
		}
		return "", "", fmt.Errorf("no matrix run for %s @ %s", g.Workflow, sha)
	}
	runURL, urlErr := g.Client.RunURL(runID)
	if urlErr != nil || runURL == "" {
		runURL = ""
	}
	return runID, runURL, nil
}

func (g *Gate) RunAttemptWithRetry(runID string) (int, error) {
	var last error
	for i := 0; i < g.RunAttemptTries; i++ {
		n, err := g.Client.RunAttempt(runID)
		if err == nil && n >= 1 {
			return n, nil
		}
		last = err
		g.Logf("run_attempt read failed (%d/%d): %v",
			i+1, g.RunAttemptTries, err)
		g.Sleep(g.RunAttemptBackoff)
	}
	if last == nil {
		last = errors.New("run_attempt < 1")
	}
	return 0, last
}

func (g *Gate) WaitForCompletion(runID string, attempt int) error {
	consecutiveErrors := 0
	for {
		status, err := g.Client.AttemptStatus(runID, attempt)
		if err != nil {
			consecutiveErrors++
			g.Logf("attempt %d status read error (%d/%d): %v",
				attempt, consecutiveErrors, g.MaxConsecutiveErrors, err)
			if consecutiveErrors >= g.MaxConsecutiveErrors {
				return fmt.Errorf("attempt %d: %d consecutive status errors: %w",
					attempt, consecutiveErrors, err)
			}
			g.Sleep(g.PollInterval)
			continue
		}
		consecutiveErrors = 0
		if status == "completed" {
			return nil
		}
		if g.mergeGroupSHA != "" {
			queued, known := g.mergeGroupQueued()
			if queued {
				g.mergeGroupSeen = true
			} else if known && g.mergeGroupSeen {
				g.Logf("merge group %s left the merge queue; cancelling run %s", g.mergeGroupSHA, runID)
				if err := g.Client.Cancel(runID); err != nil {
					g.Logf("cancel failed, retrying: %v", err)
					g.Sleep(g.PollInterval)
					continue
				}
				return errMergeGroupLeftQueue
			}
		}
		g.Logf("attempt %d status=%q", attempt, status)
		g.Sleep(g.PollInterval)
	}
}

func (g *Gate) RerunWithBackoff(runID string) error {
	var last error
	for i := 0; i < g.RerunTries; i++ {
		if g.pullRequestSuperseded() {
			return errPullRequestSuperseded
		}
		err := g.Client.Rerun(runID)
		if err == nil {
			return nil
		}
		if errors.Is(err, ErrRerunAlreadyRunning) {
			g.Logf("rerun skipped: attempt already in progress")
			return ErrRerunAlreadyRunning
		}
		last = err
		g.Logf("rerun try %d/%d failed: %v", i+1, g.RerunTries, err)
		g.Sleep(g.RerunBackoff)
	}
	if last == nil {
		last = errors.New("rerun exhausted retries")
	}
	return last
}

func (g *Gate) WaitForAttemptRegistered(runID string, want int) error {
	for i := 0; i < g.RegistrationTries; i++ {
		got, err := g.Client.RunAttempt(runID)
		if err == nil && got >= want {
			return nil
		}
		g.Sleep(g.RegistrationInterval)
	}
	return fmt.Errorf("attempt %d was not registered", want)
}

var ErrNotRetryable = errors.New("not retryable")
var ErrRerunAlreadyRunning = errors.New("rerun: workflow already running")
var errMergeGroupLeftQueue = fmt.Errorf("%w: merge group is no longer in the merge queue", ErrNotRetryable)
var errPullRequestSuperseded = fmt.Errorf("%w: the commit is no longer the pull request head", ErrNotRetryable)

func (g *Gate) mergeGroupQueued() (queued, known bool) {
	heads, err := g.Client.MergeQueueHeads(g.QueueBranch)
	if err != nil {
		g.Logf("could not read the merge queue: %v", err)
		return false, false
	}
	return slices.Contains(heads, g.mergeGroupSHA), true
}

func (g *Gate) pullRequestSuperseded() bool {
	if g.PRNumber == "" || g.pullRequestSHA == "" {
		return false
	}
	head, err := g.Client.PullRequestHead(g.PRNumber)
	if err != nil {
		g.Logf("could not read the pull request head: %v", err)
		return false
	}
	return head != "" && head != g.pullRequestSHA
}

func (g *Gate) Run(event, prHeadSHA, mgHeadSHA string) error {
	sha, err := ResolveSHA(event, prHeadSHA, mgHeadSHA)
	if err != nil {
		return err
	}
	g.Logf("gating event=%s sha=%s", event, sha)
	if event == "merge_group" {
		g.mergeGroupSHA = sha
	} else {
		g.pullRequestSHA = sha
	}

	g.Cmdf("::group::discover")
	runID, runURL, err := g.Discover(sha, event)
	g.Cmdf("::endgroup::")
	if err != nil {
		return err
	}
	if runURL == "" {
		runURL = "(url unknown)"
	}
	g.Logf("matrix run %s: %s", runID, runURL)

	current, err := g.RunAttemptWithRetry(runID)
	if err != nil {
		return fmt.Errorf("could not read run_attempt for %s: %w", runID, err)
	}

	g.Cmdf("::group::watch attempt %d", current)
	watchErr := g.watchAndDecide(runID, runURL, current)
	g.Cmdf("::endgroup::")
	if watchErr == nil {
		return nil
	}
	if !errors.Is(watchErr, errNeedsRetry) {
		return watchErr
	}
	if g.mergeGroupSHA != "" {
		queued, known := g.mergeGroupQueued()
		if known && !queued {
			return errMergeGroupLeftQueue
		}
		g.mergeGroupSeen = g.mergeGroupSeen || queued
	}

	g.Logf("triggering full rerun of %s", runURL)
	g.Cmdf("::group::rerun")
	err = g.RerunWithBackoff(runID)
	g.Cmdf("::endgroup::")
	if err != nil && !errors.Is(err, ErrRerunAlreadyRunning) {
		return err
	}

	next := current + 1
	g.Cmdf("::group::await attempt %d registration", next)
	err = g.WaitForAttemptRegistered(runID, next)
	g.Cmdf("::endgroup::")
	if err != nil {
		return err
	}

	g.Logf("watching attempt %d: %s/attempts/%d", next, runURL, next)
	g.Cmdf("::group::watch attempt %d", next)
	err = g.WaitForCompletion(runID, next)
	g.Cmdf("::endgroup::")
	if err != nil {
		return err
	}
	final, err := g.Client.AttemptConclusion(runID, next)
	if err != nil {
		return err
	}
	g.Logf("attempt %d conclusion: %s", next, final)
	if final == "success" {
		return nil
	}
	if jobs, err := g.Client.AttemptJobs(runID, next); err != nil {
		g.Logf("attempt %d: could not list jobs: %v", next, err)
	} else {
		g.annotateFailedJobs(next, jobs)
	}
	if final == "failure" {
		g.Cmdf("::warning::attempt %d still failure after retry", next)
	}
	return fmt.Errorf("attempt %d conclusion: %s", next, final)
}

var errNeedsRetry = errors.New("retry needed")

func (g *Gate) watchAndDecide(runID, runURL string, attempt int) error {
	g.Logf("watching attempt %d: %s", attempt, runURL)
	if err := g.WaitForCompletion(runID, attempt); err != nil {
		return err
	}
	conclusion, err := g.Client.AttemptConclusion(runID, attempt)
	if err != nil {
		return err
	}
	g.Logf("attempt %d conclusion: %s", attempt, conclusion)
	switch conclusion {
	case "success":
		return nil
	case "failure":
		if jobs, err := g.Client.AttemptJobs(runID, attempt); err != nil {
			g.Logf("attempt %d: could not list jobs: %v", attempt, err)
		} else {
			g.annotateFailedJobs(attempt, jobs)
		}
		return errNeedsRetry
	}
	// A job killed by timeout-minutes is recorded as cancelled, and one
	// cancelled job makes the whole run conclude cancelled, hiding any job
	// that failed outright. Inspect the jobs before declaring the attempt
	// unretryable.
	jobs, err := g.Client.AttemptJobs(runID, attempt)
	if err != nil {
		return fmt.Errorf("%w: %s (inspecting jobs: %v)", ErrNotRetryable, conclusion, err)
	}
	g.annotateFailedJobs(attempt, jobs)
	for _, j := range jobs {
		if isFailed(j.Conclusion) {
			g.Logf("attempt %d concluded %s but job conclusions include %s; retrying", attempt, conclusion, j.Conclusion)
			return errNeedsRetry
		}
	}
	return fmt.Errorf("%w: %s", ErrNotRetryable, conclusion)
}

const maxAnnotatedJobs = 100

func isFailed(conclusion string) bool {
	return conclusion == "failure" || conclusion == "cancelled" || conclusion == "timed_out"
}

// FailedJobLines returns one "<job> | <conclusion> | step: <step>" line per
// failed job. The first failed step is used; "-" when none is reported.
func FailedJobLines(jobs []Job) []string {
	var lines []string
	for _, j := range jobs {
		if !isFailed(j.Conclusion) {
			continue
		}
		step := "-"
		for _, s := range j.Steps {
			if isFailed(s.Conclusion) {
				step = s.Name
				break
			}
		}
		lines = append(lines, fmt.Sprintf("%s | %s | step: %s", j.Name, j.Conclusion, step))
	}
	return lines
}

// escapeCommandData applies the workflow command escaping for the message
// part of an annotation.
func escapeCommandData(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

// annotateFailedJobs writes a single ::notice:: annotation per attempt,
// because GitHub keeps at most 10 annotations of each level per step.
func (g *Gate) annotateFailedJobs(attempt int, jobs []Job) {
	lines := FailedJobLines(jobs)
	if len(lines) == 0 {
		return
	}
	total := len(lines)
	if total > maxAnnotatedJobs {
		lines = append(lines[:maxAnnotatedJobs], fmt.Sprintf("... and %d more", total-maxAnnotatedJobs))
	}
	g.Cmdf("::notice title=failed matrix jobs attempt %d (%d)::%s",
		attempt, total, escapeCommandData(strings.Join(lines, "\n")))
}
