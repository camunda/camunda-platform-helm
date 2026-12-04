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

package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func ts(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func tp(s string) *time.Time {
	t := ts(s)
	return &t
}

func TestPRFromHeadBranch(t *testing.T) {
	cases := []struct {
		branch string
		want   int
		ok     bool
	}{
		{"gh-readonly-queue/main/pr-7830-a1041b60428e30f2101885f41c5a10fbd331e77f", 7830, true},
		{"gh-readonly-queue/release/8.8/pr-12-abc123", 12, true},
		{"main", 0, false},
		{"gh-readonly-queue/main/pr-x-abc", 0, false},
	}
	for _, c := range cases {
		got, ok := PRFromHeadBranch(c.branch)
		if got != c.want || ok != c.ok {
			t.Errorf("PRFromHeadBranch(%q) = %d, %v; want %d, %v", c.branch, got, ok, c.want, c.ok)
		}
	}
}

func TestDistinctPRs(t *testing.T) {
	runs := []Run{
		{HeadBranch: "gh-readonly-queue/main/pr-2-aa"},
		{HeadBranch: "gh-readonly-queue/main/pr-1-bb"},
		{HeadBranch: "gh-readonly-queue/main/pr-2-cc"},
		{HeadBranch: "feature"},
	}
	got := DistinctPRs(runs)
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("DistinctPRs = %v; want [1 2]", got)
	}
}

func TestPercentile(t *testing.T) {
	m := time.Minute
	ds := []time.Duration{5 * m, 1 * m, 3 * m, 2 * m, 4 * m}
	if got := Percentile(ds, 0.5); got != 3*m {
		t.Errorf("p50 = %v; want 3m", got)
	}
	if got := Percentile(ds, 0.9); got != 5*m {
		t.Errorf("p90 = %v; want 5m", got)
	}
	if got := Percentile([]time.Duration{2 * m, 1 * m}, 0.5); got != 1*m {
		t.Errorf("p50 of two = %v; want 1m", got)
	}
	if got := Percentile(nil, 0.5); got != 0 {
		t.Errorf("p50 of none = %v; want 0", got)
	}
	if ds[0] != 5*m {
		t.Error("Percentile reordered its input")
	}
}

func TestTimeToMerge(t *testing.T) {
	tl := PRTimeline{
		Added: []time.Time{
			ts("2026-11-20T10:00:00Z"),
			ts("2026-11-20T08:00:00Z"),
			ts("2026-11-20T12:00:00Z"),
		},
		MergedAt: ts("2026-11-20T11:00:00Z"),
	}
	first, last, ok := TimeToMerge(tl)
	if !ok || first != 3*time.Hour || last != time.Hour {
		t.Fatalf("TimeToMerge = %v, %v, %v; want 3h, 1h, true", first, last, ok)
	}
	if _, _, ok := TimeToMerge(PRTimeline{Added: tl.Added}); ok {
		t.Error("unmerged PR has a time to merge")
	}
	if _, _, ok := TimeToMerge(PRTimeline{MergedAt: tl.MergedAt}); ok {
		t.Error("PR never added to the queue has a time to merge")
	}
}

func TestJobMinutes(t *testing.T) {
	jobs := []Job{
		{StartedAt: tp("2026-11-20T10:00:00Z"), CompletedAt: tp("2026-11-20T10:30:00Z")},
		{StartedAt: tp("2026-11-20T10:00:00Z"), CompletedAt: tp("2026-11-20T10:00:30Z")},
		{StartedAt: tp("2026-11-20T10:00:00Z")},
		{StartedAt: tp("2026-11-20T10:00:00Z"), CompletedAt: tp("2026-11-20T09:00:00Z")},
		{},
	}
	if got := JobMinutes(jobs); got != 30.5 {
		t.Errorf("JobMinutes = %v; want 30.5", got)
	}
}

func TestSummarize(t *testing.T) {
	start := ts("2026-11-20T10:00:00Z")
	runs := []Run{
		{HeadBranch: "gh-readonly-queue/main/pr-1-a", Conclusion: "success", CreatedAt: start, UpdatedAt: start.Add(30 * time.Minute)},
		{HeadBranch: "gh-readonly-queue/main/pr-1-b", Conclusion: "failure", CreatedAt: start, UpdatedAt: start.Add(time.Hour)},
		{HeadBranch: "gh-readonly-queue/main/pr-2-c", Conclusion: "cancelled", CreatedAt: start, UpdatedAt: start},
		{HeadBranch: "gh-readonly-queue/main/pr-2-d", Conclusion: "success", CreatedAt: start, UpdatedAt: start.Add(40 * time.Minute)},
		{HeadBranch: "gh-readonly-queue/main/pr-3-e", Status: "in_progress"},
	}
	timelines := []PRTimeline{
		{Number: 1, Added: []time.Time{start}, MergedAt: start.Add(2 * time.Hour)},
		{Number: 2, Added: []time.Time{start}, MergedAt: start.Add(time.Hour)},
		{Number: 3, Added: []time.Time{start}},
	}
	s := Summarize(runs, timelines, 123)

	if s.Runs != 5 || s.DistinctPRs != 3 || s.MergedPRs != 2 {
		t.Errorf("runs/PRs/merged = %d/%d/%d; want 5/3/2", s.Runs, s.DistinctPRs, s.MergedPRs)
	}
	if s.Succeeded != 2 || s.Failed != 1 || s.Cancelled != 1 || s.Other != 1 {
		t.Errorf("conclusions = %d/%d/%d/%d; want 2/1/1/1", s.Succeeded, s.Failed, s.Cancelled, s.Other)
	}
	if s.NotSuccessRate != 0.5 {
		t.Errorf("NotSuccessRate = %v; want 0.5", s.NotSuccessRate)
	}
	if s.SuccessP50 != 30*time.Minute || s.SuccessP90 != 40*time.Minute {
		t.Errorf("success p50/p90 = %v/%v; want 30m/40m", s.SuccessP50, s.SuccessP90)
	}
	if s.TTMFirstP50 != time.Hour || s.TTMFirstP90 != 2*time.Hour {
		t.Errorf("TTM p50/p90 = %v/%v; want 1h/2h", s.TTMFirstP50, s.TTMFirstP90)
	}

	var buf bytes.Buffer
	s.Print(&buf)
	for _, want := range []string{"merge groups per merged PR:   2.50", "not-success rate:             50.0%", "runner-minutes:               123"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, buf.String())
		}
	}
}

func TestSampleRuns(t *testing.T) {
	start := ts("2026-11-20T00:00:00Z")
	var runs []Run
	for i := 9; i >= 0; i-- {
		runs = append(runs, Run{ID: int64(i), CreatedAt: start.Add(time.Duration(i) * time.Hour)})
	}
	got := SampleRuns(runs, 4)
	var ids []int64
	for _, r := range got {
		ids = append(ids, r.ID)
	}
	if len(ids) != 4 || ids[0] != 0 || ids[1] != 2 || ids[2] != 5 || ids[3] != 7 {
		t.Errorf("SampleRuns ids = %v; want [0 2 5 7]", ids)
	}
	if len(SampleRuns(runs, 20)) != 10 || len(SampleRuns(runs, 0)) != 10 {
		t.Error("SampleRuns does not return every run when n is 0 or at least len(runs)")
	}
}

func TestExtrapolate(t *testing.T) {
	if got := Extrapolate(100, 20, 166); got != 830 {
		t.Errorf("Extrapolate = %v; want 830", got)
	}
	if got := Extrapolate(100, 0, 166); got != 0 {
		t.Errorf("Extrapolate with no sample = %v; want 0", got)
	}
}
