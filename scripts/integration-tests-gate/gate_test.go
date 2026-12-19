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
	"testing"
	"time"
)

type fakeClient struct {
	t                   testing.TB
	findRunQueue        []findRunResp
	runURL              string
	runURLErr           error
	attemptsQueue       []attemptResp
	statusByAttempt     map[int][]statusResp
	conclusionByAttempt map[int]string
	conclusionErr       map[int]error

	jobConclusionsByAttempt map[int][]string
	jobConclusionsErr       map[int]error
	jobsByAttempt           map[int][]Job
	rerunQueue              []error
	rerunCalls              int
	queue                   []queueResp
	cancelQueue             []error
	cancelCalls             int
	prHeads                 []string
	prHeadErr               error
}

type queueResp struct {
	heads []string
	err   error
}

type findRunResp struct {
	id  string
	err error
}

type statusResp struct {
	status string
	err    error
}

type attemptResp struct {
	n   int
	err error
}

func (f *fakeClient) FindRun(_, _, _ string) (string, error) {
	if len(f.findRunQueue) == 0 {
		f.t.Fatalf("findRunQueue exhausted")
	}
	r := f.findRunQueue[0]
	f.findRunQueue = f.findRunQueue[1:]
	return r.id, r.err
}
func (f *fakeClient) RunURL(string) (string, error) {
	return f.runURL, f.runURLErr
}
func (f *fakeClient) RunAttempt(string) (int, error) {
	if len(f.attemptsQueue) == 0 {
		f.t.Fatalf("attemptsQueue exhausted")
	}
	r := f.attemptsQueue[0]
	f.attemptsQueue = f.attemptsQueue[1:]
	return r.n, r.err
}
func (f *fakeClient) AttemptStatus(_ string, attempt int) (string, error) {
	q := f.statusByAttempt[attempt]
	if len(q) == 0 {
		f.t.Fatalf("statusByAttempt[%d] exhausted", attempt)
	}
	r := q[0]
	f.statusByAttempt[attempt] = q[1:]
	return r.status, r.err
}
func (f *fakeClient) AttemptConclusion(_ string, attempt int) (string, error) {
	if err, ok := f.conclusionErr[attempt]; ok {
		return "", err
	}
	c, ok := f.conclusionByAttempt[attempt]
	if !ok {
		f.t.Fatalf("conclusionByAttempt[%d] not set", attempt)
	}
	return c, nil
}
func (f *fakeClient) AttemptJobs(_ string, attempt int) ([]Job, error) {
	if err, ok := f.jobConclusionsErr[attempt]; ok {
		return nil, err
	}
	if jobs, ok := f.jobsByAttempt[attempt]; ok {
		return jobs, nil
	}
	var jobs []Job
	for i, c := range f.jobConclusionsByAttempt[attempt] {
		jobs = append(jobs, Job{Name: fmt.Sprintf("job-%d", i), Conclusion: c})
	}
	return jobs, nil
}
func (f *fakeClient) Rerun(string) error {
	f.rerunCalls++
	if len(f.rerunQueue) == 0 {
		return nil
	}
	e := f.rerunQueue[0]
	f.rerunQueue = f.rerunQueue[1:]
	return e
}
func (f *fakeClient) Cancel(string) error {
	f.cancelCalls++
	if len(f.cancelQueue) == 0 {
		return nil
	}
	e := f.cancelQueue[0]
	f.cancelQueue = f.cancelQueue[1:]
	return e
}
func (f *fakeClient) MergeQueueHeads(string) ([]string, error) {
	if len(f.queue) == 0 {
		f.t.Fatalf("queue exhausted")
	}
	r := f.queue[0]
	if len(f.queue) > 1 {
		f.queue = f.queue[1:]
	}
	return r.heads, r.err
}
func (f *fakeClient) PullRequestHead(string) (string, error) {
	if f.prHeadErr != nil || len(f.prHeads) == 0 {
		return "", f.prHeadErr
	}
	head := f.prHeads[0]
	if len(f.prHeads) > 1 {
		f.prHeads = f.prHeads[1:]
	}
	return head, nil
}

func statusList(statuses ...string) []statusResp {
	out := make([]statusResp, len(statuses))
	for i, s := range statuses {
		out[i] = statusResp{status: s}
	}
	return out
}

func attemptList(ns ...int) []attemptResp {
	out := make([]attemptResp, len(ns))
	for i, n := range ns {
		out[i] = attemptResp{n: n}
	}
	return out
}

func newTestGate(client ghClient) *Gate {
	return &Gate{
		Client:               client,
		Workflow:             "test-chart-version.yaml",
		DiscoveryTries:       3,
		DiscoveryInterval:    time.Nanosecond,
		PollInterval:         time.Nanosecond,
		MaxConsecutiveErrors: 5,
		RegistrationTries:    5,
		RegistrationInterval: time.Nanosecond,
		RunAttemptTries:      3,
		RunAttemptBackoff:    time.Nanosecond,
		RerunTries:           3,
		RerunBackoff:         time.Nanosecond,
		Sleep:                func(time.Duration) {},
		Logf:                 func(string, ...any) {},
		Cmdf:                 func(string, ...any) {},
	}
}

func TestResolveDispatchOverride(t *testing.T) {
	cases := []struct {
		name                       string
		event, prHead, mgHead      string
		overrideSHA, overrideEvent string
		wantEvent, wantPR, wantMG  string
	}{
		{
			name:      "no_override_passes_through",
			event:     "pull_request",
			prHead:    "abc",
			mgHead:    "",
			wantEvent: "pull_request", wantPR: "abc", wantMG: "",
		},
		{
			name:        "override_defaults_to_pull_request",
			event:       "workflow_dispatch",
			overrideSHA: "deadbeef",
			wantEvent:   "pull_request",
			wantPR:      "deadbeef", wantMG: "deadbeef",
		},
		{
			name:          "override_event_merge_group",
			event:         "workflow_dispatch",
			overrideSHA:   "deadbeef",
			overrideEvent: "merge_group",
			wantEvent:     "merge_group",
			wantPR:        "deadbeef", wantMG: "deadbeef",
		},
		{
			name:          "override_event_pull_request_explicit",
			event:         "workflow_dispatch",
			overrideSHA:   "deadbeef",
			overrideEvent: "pull_request",
			wantEvent:     "pull_request",
			wantPR:        "deadbeef", wantMG: "deadbeef",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev, pr, mg := ResolveDispatchOverride(
				tc.event, tc.prHead, tc.mgHead,
				tc.overrideSHA, tc.overrideEvent,
			)
			if ev != tc.wantEvent {
				t.Errorf("event: got %q want %q", ev, tc.wantEvent)
			}
			if pr != tc.wantPR {
				t.Errorf("pr: got %q want %q", pr, tc.wantPR)
			}
			if mg != tc.wantMG {
				t.Errorf("mg: got %q want %q", mg, tc.wantMG)
			}
		})
	}
}

func TestResolveSHA(t *testing.T) {
	cases := []struct {
		name      string
		event     string
		prHead    string
		mgHead    string
		want      string
		wantError bool
	}{
		{"pull_request", "pull_request", "abc", "", "abc", false},
		{"pull_request_target", "pull_request_target", "abc", "", "abc", false},
		{"merge_group_uses_head", "merge_group", "", "def", "def", false},
		{"merge_group_ignores_pr_head", "merge_group", "abc", "def", "def", false},
		{"unknown_event", "schedule", "abc", "def", "", true},
		{"workflow_dispatch_unsupported", "workflow_dispatch", "abc", "def", "", true},
		{"empty_pr_head", "pull_request", "", "", "", true},
		{"empty_mg_head", "merge_group", "abc", "", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveSHA(tc.event, tc.prHead, tc.mgHead)
			if tc.wantError {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestSelectWorkflowRun(t *testing.T) {
	tests := []struct {
		name string
		runs []workflowRun
		want string
	}{
		{"newest active", []workflowRun{{DatabaseID: 3}, {DatabaseID: 2, Conclusion: "success"}}, "3"},
		{"skip cancelled duplicate", []workflowRun{{DatabaseID: 3, Conclusion: "cancelled"}, {DatabaseID: 2, Conclusion: "success"}}, "2"},
		{"preserve newest failure", []workflowRun{{DatabaseID: 3, Conclusion: "failure"}, {DatabaseID: 2, Conclusion: "success"}}, "3"},
		{"all cancelled", []workflowRun{{DatabaseID: 3, Conclusion: "cancelled"}, {DatabaseID: 2, Conclusion: "cancelled"}}, "3"},
		{"no runs", nil, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := selectWorkflowRun(test.runs); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestRerunArgs_RerunsWholeRun(t *testing.T) {
	got := rerunArgs("123", "owner/repo")
	want := []string{"run", "rerun", "123", "--repo", "owner/repo"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDiscover_EventualVisibility(t *testing.T) {
	c := &fakeClient{
		t: t,
		findRunQueue: []findRunResp{
			{id: ""}, {id: ""}, {id: "12345"},
		},
		runURL: "https://github.com/x/y/actions/runs/12345",
	}
	g := newTestGate(c)
	runID, runURL, err := g.Discover("sha", "pull_request")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if runID != "12345" {
		t.Fatalf("runID=%q", runID)
	}
	if runURL == "" {
		t.Fatalf("expected runURL, got empty")
	}
}

func TestDiscover_TimesOut(t *testing.T) {
	c := &fakeClient{
		t:            t,
		findRunQueue: []findRunResp{{id: ""}, {id: ""}, {id: ""}},
	}
	g := newTestGate(c)
	if _, _, err := g.Discover("sha", "pull_request"); err == nil {
		t.Fatalf("expected timeout error")
	}
}

func TestDiscover_SurfacesLookupError(t *testing.T) {
	boom := errors.New("HTTP 502")
	c := &fakeClient{
		t: t,
		findRunQueue: []findRunResp{
			{err: boom}, {err: boom}, {err: boom},
		},
	}
	g := newTestGate(c)
	var logged []string
	g.Logf = func(f string, a ...any) { logged = append(logged, fmt.Sprintf(f, a...)) }
	_, _, err := g.Discover("sha", "pull_request")
	if !errors.Is(err, boom) {
		t.Fatalf("expected wrapped lookup error, got %v", err)
	}
	if len(logged) != 3 || !strings.Contains(logged[0], "HTTP 502") {
		t.Fatalf("lookup error not logged: %v", logged)
	}
}

func TestDiscover_URLFallback(t *testing.T) {
	c := &fakeClient{
		t:            t,
		findRunQueue: []findRunResp{{id: "12345"}},
		runURLErr:    errors.New("api error"),
	}
	g := newTestGate(c)
	runID, runURL, err := g.Discover("sha", "pull_request")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if runID != "12345" {
		t.Fatalf("runID=%q", runID)
	}
	if runURL != "" {
		t.Fatalf("expected empty URL on error fallback")
	}
}

func TestRunAttemptWithRetry_RecoversFromTransientError(t *testing.T) {
	apiErr := errors.New("api blip")
	c := &fakeClient{
		t: t,
		attemptsQueue: []attemptResp{
			{err: apiErr}, {err: apiErr}, {n: 1},
		},
	}
	g := newTestGate(c)
	got, err := g.RunAttemptWithRetry("r")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
}

func TestRunAttemptWithRetry_ExhaustsRetries(t *testing.T) {
	apiErr := errors.New("api down")
	c := &fakeClient{
		t: t,
		attemptsQueue: []attemptResp{
			{err: apiErr}, {err: apiErr}, {err: apiErr},
		},
	}
	g := newTestGate(c)
	if _, err := g.RunAttemptWithRetry("r"); err == nil {
		t.Fatalf("expected exhaustion error")
	}
}

func TestWaitForCompletion_AcceptsImmediateCompleted(t *testing.T) {
	c := &fakeClient{
		t: t,
		statusByAttempt: map[int][]statusResp{
			2: statusList("completed"),
		},
	}
	g := newTestGate(c)
	if err := g.WaitForCompletion("r", 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWaitForCompletion_PollsUntilCompleted(t *testing.T) {
	c := &fakeClient{
		t: t,
		statusByAttempt: map[int][]statusResp{
			1: statusList("queued", "in_progress", "in_progress", "completed"),
		},
	}
	g := newTestGate(c)
	if err := g.WaitForCompletion("r", 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWaitForCompletion_BailsAfterConsecutiveErrors(t *testing.T) {
	apiErr := errors.New("api down")
	c := &fakeClient{
		t: t,
		statusByAttempt: map[int][]statusResp{
			1: {
				{err: apiErr}, {err: apiErr}, {err: apiErr},
				{err: apiErr}, {err: apiErr},
			},
		},
	}
	g := newTestGate(c)
	err := g.WaitForCompletion("r", 1)
	if err == nil {
		t.Fatalf("expected bail-out error")
	}
	if !errors.Is(err, apiErr) {
		t.Fatalf("expected wrapped api error, got %v", err)
	}
}

func TestWaitForCompletion_RecoversFromTransientErrors(t *testing.T) {
	apiErr := errors.New("flake")
	c := &fakeClient{
		t: t,
		statusByAttempt: map[int][]statusResp{
			1: {
				{err: apiErr},
				{err: apiErr},
				{status: "in_progress"},
				{status: "completed"},
			},
		},
	}
	g := newTestGate(c)
	if err := g.WaitForCompletion("r", 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRerunWithBackoff_SucceedsAfterTransientFailure(t *testing.T) {
	c := &fakeClient{
		t:          t,
		rerunQueue: []error{errors.New("422"), errors.New("422"), nil},
	}
	g := newTestGate(c)
	if err := g.RerunWithBackoff("r"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.rerunCalls != 3 {
		t.Fatalf("expected 3 rerun calls, got %d", c.rerunCalls)
	}
}

func TestRerunWithBackoff_ExhaustsRetries(t *testing.T) {
	c := &fakeClient{
		t: t,
		rerunQueue: []error{
			errors.New("422"), errors.New("422"), errors.New("422"),
		},
	}
	g := newTestGate(c)
	if err := g.RerunWithBackoff("r"); err == nil {
		t.Fatalf("expected error after exhausting retries")
	}
}

func TestWaitForAttemptRegistered_AdvancesEventually(t *testing.T) {
	c := &fakeClient{t: t, attemptsQueue: attemptList(1, 1, 2)}
	g := newTestGate(c)
	if err := g.WaitForAttemptRegistered("r", 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWaitForAttemptRegistered_TimesOut(t *testing.T) {
	c := &fakeClient{t: t, attemptsQueue: attemptList(1, 1, 1, 1, 1)}
	g := newTestGate(c)
	if err := g.WaitForAttemptRegistered("r", 2); err == nil {
		t.Fatalf("expected timeout error")
	}
}

func TestRun_AttemptOneSuccess(t *testing.T) {
	c := &fakeClient{
		t:                   t,
		findRunQueue:        []findRunResp{{id: "100"}},
		runURL:              "url",
		attemptsQueue:       attemptList(1),
		statusByAttempt:     map[int][]statusResp{1: statusList("completed")},
		conclusionByAttempt: map[int]string{1: "success"},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.rerunCalls != 0 {
		t.Fatalf("expected no rerun, got %d", c.rerunCalls)
	}
}

func TestRun_RetriesOnceAndPasses(t *testing.T) {
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "success"},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.rerunCalls != 1 {
		t.Fatalf("expected 1 rerun, got %d", c.rerunCalls)
	}
}

func TestRun_RetriesOnceAndFails(t *testing.T) {
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "failure"},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err == nil {
		t.Fatalf("expected gate failure")
	}
	if c.rerunCalls != 1 {
		t.Fatalf("expected exactly 1 rerun, got %d", c.rerunCalls)
	}
}

func TestRun_CancelledIsNotRetryable(t *testing.T) {
	c := &fakeClient{
		t:                   t,
		findRunQueue:        []findRunResp{{id: "100"}},
		runURL:              "url",
		attemptsQueue:       attemptList(1),
		statusByAttempt:     map[int][]statusResp{1: statusList("completed")},
		conclusionByAttempt: map[int]string{1: "cancelled"},
	}
	g := newTestGate(c)
	err := g.Run("pull_request", "sha", "")
	if err == nil {
		t.Fatalf("expected error for cancelled conclusion")
	}
	if !errors.Is(err, ErrNotRetryable) {
		t.Fatalf("expected ErrNotRetryable, got %v", err)
	}
	if c.rerunCalls != 0 {
		t.Fatalf("expected no rerun for cancelled, got %d", c.rerunCalls)
	}
}

func TestRun_HumanRerunStartingAtAttempt2(t *testing.T) {
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(2, 3),
		statusByAttempt: map[int][]statusResp{
			2: statusList("completed"),
			3: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{2: "failure", 3: "success"},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.rerunCalls != 1 {
		t.Fatalf("expected 1 rerun, got %d", c.rerunCalls)
	}
}

func TestRun_DiscoveryFailurePropagates(t *testing.T) {
	c := &fakeClient{
		t:            t,
		findRunQueue: []findRunResp{{id: ""}, {id: ""}, {id: ""}},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err == nil {
		t.Fatalf("expected discovery error")
	}
}

func TestRun_PullRequestHeadCheckBeforeRetry(t *testing.T) {
	cases := []struct {
		name       string
		prNumber   string
		prHeads    []string
		prHeadErr  error
		rerunQueue []error
		wantErr    error
		wantRerun  int
	}{
		{name: "superseded_head_is_not_retried", prNumber: "7", prHeads: []string{"newer_sha"}, wantErr: ErrNotRetryable},
		{name: "current_head_is_retried", prNumber: "7", prHeads: []string{"sha"}, wantRerun: 1},
		{name: "head_read_error_still_retries", prNumber: "7", prHeadErr: errors.New("gh api 502"), wantRerun: 1},
		{name: "no_pr_number_skips_the_check", prHeads: []string{"newer_sha"}, wantRerun: 1},
		{
			name:       "head_moving_during_rerun_backoff_stops_the_retry",
			prNumber:   "7",
			prHeads:    []string{"sha", "newer_sha"},
			rerunQueue: []error{errors.New("gh run rerun 502")},
			wantErr:    ErrNotRetryable,
			wantRerun:  1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &fakeClient{
				t:             t,
				findRunQueue:  []findRunResp{{id: "100"}},
				runURL:        "url",
				attemptsQueue: attemptList(1, 2),
				statusByAttempt: map[int][]statusResp{
					1: statusList("completed"),
					2: statusList("completed"),
				},
				conclusionByAttempt: map[int]string{1: "failure", 2: "success"},
				prHeads:             tc.prHeads,
				prHeadErr:           tc.prHeadErr,
				rerunQueue:          tc.rerunQueue,
			}
			g := newTestGate(c)
			g.PRNumber = tc.prNumber
			err := g.Run("pull_request", "sha", "")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
			if c.rerunCalls != tc.wantRerun {
				t.Fatalf("expected %d reruns, got %d", tc.wantRerun, c.rerunCalls)
			}
		})
	}
}

func TestRun_MergeGroupUsesHeadSHA(t *testing.T) {
	c := &fakeClient{
		t:                   t,
		findRunQueue:        []findRunResp{{id: "200"}},
		runURL:              "url",
		attemptsQueue:       attemptList(1),
		statusByAttempt:     map[int][]statusResp{1: statusList("completed")},
		conclusionByAttempt: map[int]string{1: "success"},
	}
	g := newTestGate(c)
	if err := g.Run("merge_group", "", "head_sha"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func newFailedMergeGroupFake(t *testing.T) *fakeClient {
	return &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "200"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "success"},
	}
}

func TestRun_MergeGroupLeftQueueIsNotRetried(t *testing.T) {
	c := newFailedMergeGroupFake(t)
	c.queue = []queueResp{{heads: []string{"newer_head_sha"}}}
	err := newTestGate(c).Run("merge_group", "", "head_sha")
	if !errors.Is(err, ErrNotRetryable) {
		t.Fatalf("expected ErrNotRetryable, got %v", err)
	}
	if c.rerunCalls != 0 {
		t.Fatalf("expected no rerun, got %d", c.rerunCalls)
	}
}

func TestRun_MergeGroupStillQueuedIsRetried(t *testing.T) {
	c := newFailedMergeGroupFake(t)
	c.queue = []queueResp{{heads: []string{"other_head_sha", "head_sha"}}}
	if err := newTestGate(c).Run("merge_group", "", "head_sha"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.rerunCalls != 1 {
		t.Fatalf("expected 1 rerun, got %d", c.rerunCalls)
	}
}

func TestRun_MergeGroupQueueReadErrorStillRetries(t *testing.T) {
	c := newFailedMergeGroupFake(t)
	c.queue = []queueResp{{err: errors.New("graphql 502")}}
	if err := newTestGate(c).Run("merge_group", "", "head_sha"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.rerunCalls != 1 {
		t.Fatalf("expected 1 rerun, got %d", c.rerunCalls)
	}
}

func TestRun_MergeGroupLeavingQueueCancelsRun(t *testing.T) {
	c := newFailedMergeGroupFake(t)
	c.statusByAttempt[1] = statusList("in_progress", "in_progress", "completed")
	c.queue = []queueResp{{heads: []string{"head_sha"}}, {heads: []string{"newer_head_sha"}}}
	err := newTestGate(c).Run("merge_group", "", "head_sha")
	if !errors.Is(err, ErrNotRetryable) {
		t.Fatalf("expected ErrNotRetryable, got %v", err)
	}
	if c.cancelCalls != 1 || c.rerunCalls != 0 {
		t.Fatalf("expected 1 cancel and no rerun, got %d cancels and %d reruns", c.cancelCalls, c.rerunCalls)
	}
}

func TestRun_MergeGroupCancelFailureIsRetried(t *testing.T) {
	c := newFailedMergeGroupFake(t)
	c.statusByAttempt[1] = statusList("in_progress", "in_progress", "in_progress")
	c.queue = []queueResp{{heads: []string{"head_sha"}}, {heads: []string{"newer_head_sha"}}}
	c.cancelQueue = []error{errors.New("HTTP 502")}
	err := newTestGate(c).Run("merge_group", "", "head_sha")
	if !errors.Is(err, ErrNotRetryable) {
		t.Fatalf("expected ErrNotRetryable, got %v", err)
	}
	if c.cancelCalls != 2 || c.rerunCalls != 0 {
		t.Fatalf("expected 2 cancels and no rerun, got %d cancels and %d reruns", c.cancelCalls, c.rerunCalls)
	}
}

func TestRun_MergeGroupSeenBeforeRetryLeavingQueueCancelsRetry(t *testing.T) {
	c := newFailedMergeGroupFake(t)
	c.statusByAttempt[2] = statusList("in_progress", "completed")
	c.queue = []queueResp{{heads: []string{"head_sha"}}, {heads: []string{"newer_head_sha"}}}
	err := newTestGate(c).Run("merge_group", "", "head_sha")
	if !errors.Is(err, ErrNotRetryable) {
		t.Fatalf("expected ErrNotRetryable, got %v", err)
	}
	if c.rerunCalls != 1 || c.cancelCalls != 1 {
		t.Fatalf("expected 1 rerun and 1 cancel, got %d reruns and %d cancels", c.rerunCalls, c.cancelCalls)
	}
}

func TestRun_MergeGroupNeverSeenInQueueIsNotCancelled(t *testing.T) {
	c := newFailedMergeGroupFake(t)
	c.statusByAttempt[1] = statusList("in_progress", "in_progress", "completed")
	c.conclusionByAttempt[1] = "success"
	c.queue = []queueResp{{heads: nil}}
	if err := newTestGate(c).Run("merge_group", "", "head_sha"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.cancelCalls != 0 {
		t.Fatalf("expected no cancel, got %d", c.cancelCalls)
	}
}

func TestRun_MergeGroupQueueReadErrorWhilePollingDoesNotCancel(t *testing.T) {
	c := newFailedMergeGroupFake(t)
	c.statusByAttempt[1] = statusList("in_progress", "in_progress", "completed")
	c.conclusionByAttempt[1] = "success"
	c.queue = []queueResp{{heads: []string{"head_sha"}}, {err: errors.New("graphql 502")}}
	if err := newTestGate(c).Run("merge_group", "", "head_sha"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.cancelCalls != 0 {
		t.Fatalf("expected no cancel, got %d", c.cancelCalls)
	}
}

func TestRun_FastAttempt2_NoSeenRunningGuard(t *testing.T) {
	// Attempt 2 finishes so quickly that the first poll already shows
	// completed — must NOT hang waiting for a phantom in_progress.
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "success"},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRun_RetryFailureEmitsWarningWithAttemptNumber(t *testing.T) {
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "failure"},
	}
	var cmds []string
	g := newTestGate(c)
	g.Cmdf = func(format string, args ...any) {
		cmds = append(cmds, fmt.Sprintf(format, args...))
	}
	_ = g.Run("pull_request", "sha", "")
	var found bool
	for _, line := range cmds {
		if strings.Contains(line, "::warning::") &&
			strings.Contains(line, "attempt 2") &&
			!strings.Contains(line, "MISSING") &&
			!strings.Contains(line, "%!") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected fully-substituted attempt-2 warning, "+
			"got %v", cmds)
	}
}

func TestDispatchOverrideThenResolveSHA(t *testing.T) {
	cases := []struct {
		name                       string
		overrideEvent, overrideSHA string
		wantEvent, wantSHA         string
	}{
		{"dispatch_to_pull_request", "pull_request", "deadbeef",
			"pull_request", "deadbeef"},
		{"dispatch_to_merge_group", "merge_group", "cafef00d",
			"merge_group", "cafef00d"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev, pr, mg := ResolveDispatchOverride(
				"workflow_dispatch", "", "",
				tc.overrideSHA, tc.overrideEvent,
			)
			if ev != tc.wantEvent {
				t.Fatalf("override event: got %q want %q",
					ev, tc.wantEvent)
			}
			sha, err := ResolveSHA(ev, pr, mg)
			if err != nil {
				t.Fatalf("ResolveSHA after override: %v", err)
			}
			if sha != tc.wantSHA {
				t.Fatalf("resolved sha: got %q want %q",
					sha, tc.wantSHA)
			}
		})
	}
}

func TestRun_ContinueOnErrorJobsSoftFailDoesNotTriggerRetry(t *testing.T) {
	// continue-on-error jobs report job-level conclusion="success" even
	// when their internal steps fail; they do NOT contribute to the run's
	// overall conclusion. A run that is otherwise green therefore has
	// run-level conclusion="success" and the gate must exit 0 without
	// retrying.
	c := &fakeClient{
		t:                   t,
		findRunQueue:        []findRunResp{{id: "100"}},
		runURL:              "url",
		attemptsQueue:       attemptList(1),
		statusByAttempt:     map[int][]statusResp{1: statusList("completed")},
		conclusionByAttempt: map[int]string{1: "success"},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.rerunCalls != 0 {
		t.Fatalf("expected no rerun for soft-failing continue-on-error jobs, "+
			"got %d", c.rerunCalls)
	}
}

func TestRun_RunWithMixedFailures_RetriesOnce(t *testing.T) {
	// A run with both a real failure and continue-on-error soft failures
	// has run-level conclusion="failure". The gate reruns the failed jobs
	// and exits 0 when the second attempt succeeds.
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "success"},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.rerunCalls != 1 {
		t.Fatalf("expected exactly 1 rerun, got %d", c.rerunCalls)
	}
}

func TestRerunWithBackoff_AlreadyRunning_ReturnsImmediately(t *testing.T) {
	// First try returns a transient error, second returns ErrRerunAlreadyRunning.
	// Must return ErrRerunAlreadyRunning without consuming remaining tries.
	c := &fakeClient{
		t:          t,
		rerunQueue: []error{errors.New("502"), ErrRerunAlreadyRunning},
	}
	g := newTestGate(c)
	err := g.RerunWithBackoff("r")
	if !errors.Is(err, ErrRerunAlreadyRunning) {
		t.Fatalf("expected ErrRerunAlreadyRunning, got %v", err)
	}
	if c.rerunCalls != 2 {
		t.Fatalf("expected 2 rerun calls, got %d", c.rerunCalls)
	}
}

func TestRun_AlreadyRunning_ProceedsToWatchNextAttempt(t *testing.T) {
	// Attempt 1 fails. Rerun returns ErrRerunAlreadyRunning (attempt 2 already
	// started externally). Gate must watch attempt 2 and exit 0 when it succeeds.
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "success"},
		rerunQueue:          []error{ErrRerunAlreadyRunning},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.rerunCalls != 1 {
		t.Fatalf("expected 1 rerun call, got %d", c.rerunCalls)
	}
}

func TestRun_AlreadyRunning_Attempt2Fails(t *testing.T) {
	// Same race condition but attempt 2 also fails — gate must propagate the failure.
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "failure"},
		rerunQueue:          []error{ErrRerunAlreadyRunning},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err == nil {
		t.Fatalf("expected failure, got nil")
	}
}

func TestRun_RunAttemptReadRecoversFromTransient(t *testing.T) {
	apiErr := errors.New("api blip")
	c := &fakeClient{
		t:            t,
		findRunQueue: []findRunResp{{id: "100"}},
		runURL:       "url",
		attemptsQueue: []attemptResp{
			{err: apiErr}, {n: 1},
		},
		statusByAttempt:     map[int][]statusResp{1: statusList("completed")},
		conclusionByAttempt: map[int]string{1: "success"},
	}
	g := newTestGate(c)
	if err := g.Run("pull_request", "sha", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func newCompletedFake(t *testing.T, conclusion string, jobs []string) *fakeClient {
	return &fakeClient{
		t: t,
		statusByAttempt: map[int][]statusResp{
			1: {{status: "completed"}},
		},
		conclusionByAttempt:     map[int]string{1: conclusion},
		jobConclusionsByAttempt: map[int][]string{1: jobs},
	}
}

func TestWatchAndDecide_CancelledWithFailedJobIsRetryable(t *testing.T) {
	c := newCompletedFake(t, "cancelled", []string{"success", "skipped", "failure"})
	err := newTestGate(c).watchAndDecide("r", "url", 1)
	if !errors.Is(err, errNeedsRetry) {
		t.Fatalf("expected errNeedsRetry, got %v", err)
	}
}

func TestWatchAndDecide_CancelledByJobTimeoutIsRetryable(t *testing.T) {
	c := newCompletedFake(t, "cancelled", []string{"success", "skipped", "cancelled"})
	err := newTestGate(c).watchAndDecide("r", "url", 1)
	if !errors.Is(err, errNeedsRetry) {
		t.Fatalf("expected errNeedsRetry, got %v", err)
	}
}

func TestWatchAndDecide_CancelledWithNoAffectedJobsIsNotRetryable(t *testing.T) {
	c := newCompletedFake(t, "cancelled", []string{"success", "skipped", "success"})
	err := newTestGate(c).watchAndDecide("r", "url", 1)
	if !errors.Is(err, ErrNotRetryable) {
		t.Fatalf("expected ErrNotRetryable, got %v", err)
	}
}

func TestWatchAndDecide_SuccessDoesNotInspectJobs(t *testing.T) {
	c := newCompletedFake(t, "success", nil)
	c.jobConclusionsErr = map[int]error{1: errors.New("must not be called")}
	if err := newTestGate(c).watchAndDecide("r", "url", 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWatchAndDecide_JobInspectionErrorIsNotRetryable(t *testing.T) {
	c := newCompletedFake(t, "timed_out", nil)
	c.jobConclusionsErr = map[int]error{1: errors.New("502")}
	err := newTestGate(c).watchAndDecide("r", "url", 1)
	if !errors.Is(err, ErrNotRetryable) {
		t.Fatalf("expected ErrNotRetryable, got %v", err)
	}
}

func TestFailedJobLines(t *testing.T) {
	jobs := []Job{
		{Name: "ok", Conclusion: "success"},
		{Name: "8.8 - Integration (es, upgrade)", Conclusion: "failure", Steps: []Step{
			{Name: "Checkout", Conclusion: "success"},
			{Name: "Run e2e", Conclusion: "failure"},
			{Name: "Cleanup", Conclusion: "failure"},
		}},
		{Name: "timeout", Conclusion: "cancelled"},
		{Name: "skipped", Conclusion: "skipped"},
	}
	got := FailedJobLines(jobs)
	want := []string{
		"8.8 - Integration (es, upgrade) | failure | step: Run e2e",
		"timeout | cancelled | step: -",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRun_AnnotatesFailedJobsOfEachAttempt(t *testing.T) {
	failed := func(name string) []Job {
		return []Job{
			{Name: "fine", Conclusion: "success"},
			{Name: name, Conclusion: "failure", Steps: []Step{{Name: "Run tests", Conclusion: "failure"}}},
		}
	}
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "failure"},
		jobsByAttempt:       map[int][]Job{1: failed("a%b\nc"), 2: failed("b")},
	}
	var cmds []string
	g := newTestGate(c)
	g.Cmdf = func(format string, args ...any) {
		cmds = append(cmds, fmt.Sprintf(format, args...))
	}
	_ = g.Run("pull_request", "sha", "")
	want := []string{
		"::notice title=failed matrix jobs attempt 1 (1)::a%25b%0Ac | failure | step: Run tests",
		"::notice title=failed matrix jobs attempt 2 (1)::b | failure | step: Run tests",
	}
	var got []string
	for _, line := range cmds {
		if strings.HasPrefix(line, "::notice") {
			got = append(got, line)
		}
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestWatchAndDecide_CancelledAnnotatesTimedOutJob(t *testing.T) {
	c := newCompletedFake(t, "cancelled", []string{"success", "cancelled"})
	var cmds []string
	g := newTestGate(c)
	g.Cmdf = func(format string, args ...any) {
		cmds = append(cmds, fmt.Sprintf(format, args...))
	}
	_ = g.watchAndDecide("r", "url", 1)
	if len(cmds) != 1 || cmds[0] != "::notice title=failed matrix jobs attempt 1 (1)::job-1 | cancelled | step: -" {
		t.Fatalf("got %q", cmds)
	}
}

func TestRun_JobListErrorDoesNotChangeOutcome(t *testing.T) {
	c := &fakeClient{
		t:             t,
		findRunQueue:  []findRunResp{{id: "100"}},
		runURL:        "url",
		attemptsQueue: attemptList(1, 2),
		statusByAttempt: map[int][]statusResp{
			1: statusList("completed"),
			2: statusList("completed"),
		},
		conclusionByAttempt: map[int]string{1: "failure", 2: "success"},
		jobConclusionsErr:   map[int]error{1: errors.New("502")},
	}
	if err := newTestGate(c).Run("pull_request", "sha", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAnnotateFailedJobs_Truncates(t *testing.T) {
	var jobs []Job
	for i := range maxAnnotatedJobs + 3 {
		jobs = append(jobs, Job{Name: fmt.Sprintf("j%d", i), Conclusion: "failure"})
	}
	var cmds []string
	g := newTestGate(nil)
	g.Cmdf = func(format string, args ...any) {
		cmds = append(cmds, fmt.Sprintf(format, args...))
	}
	g.annotateFailedJobs(1, jobs)
	if len(cmds) != 1 || !strings.HasSuffix(cmds[0], "%0A... and 3 more") ||
		!strings.Contains(cmds[0], fmt.Sprintf("(%d)::", maxAnnotatedJobs+3)) {
		t.Fatalf("got %q", cmds)
	}
}

func TestParseJobs(t *testing.T) {
	out := `{"name":"a","conclusion":"failure","steps":[{"name":"s1","conclusion":"success"},{"name":"s2","conclusion":"failure"}]}
{"name":"b","conclusion":"success","steps":[]}`
	jobs, err := parseJobs(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 || jobs[0].Steps[1] != (Step{Name: "s2", Conclusion: "failure"}) || jobs[1].Name != "b" {
		t.Fatalf("got %+v", jobs)
	}
}
