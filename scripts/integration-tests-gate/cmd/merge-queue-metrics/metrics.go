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
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"time"
)

type Run struct {
	ID         int64     `json:"id"`
	Path       string    `json:"path"`
	HeadBranch string    `json:"head_branch"`
	Status     string    `json:"status"`
	Conclusion string    `json:"conclusion"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Job struct {
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

type PRTimeline struct {
	Number   int
	Added    []time.Time
	MergedAt time.Time
}

type Summary struct {
	Workflow       string
	From, To       string
	Runs           int
	DistinctPRs    int
	MergedPRs      int
	Succeeded      int
	Failed         int
	Cancelled      int
	Other          int
	NotSuccessRate float64
	SuccessP50     time.Duration
	SuccessP90     time.Duration
	TTMFirstP50    time.Duration
	TTMFirstP90    time.Duration
	TTMLastP50     time.Duration
	TTMLastP90     time.Duration
	RunnerMinutes  float64
	// RunnerSample is the number of runs whose jobs were read; RunnerMinutes
	// is extrapolated to all runs when it is below Runs.
	RunnerSample int
}

var queueBranchRe = regexp.MustCompile(`^gh-readonly-queue/.+/pr-(\d+)-[0-9a-f]+$`)

func PRFromHeadBranch(branch string) (int, bool) {
	m := queueBranchRe.FindStringSubmatch(branch)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

func DistinctPRs(runs []Run) []int {
	seen := map[int]bool{}
	var prs []int
	for _, r := range runs {
		if n, ok := PRFromHeadBranch(r.HeadBranch); ok && !seen[n] {
			seen[n] = true
			prs = append(prs, n)
		}
	}
	sort.Ints(prs)
	return prs
}

// Percentile uses the nearest-rank method on an unsorted copy of ds.
func Percentile(ds []time.Duration, p float64) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	s := append([]time.Duration(nil), ds...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	idx := int(math.Ceil(p*float64(len(s)))) - 1
	if idx < 0 {
		idx = 0
	}
	return s[idx]
}

// TimeToMerge returns the time from the first and from the last
// add-to-queue event before the merge until the merge.
func TimeToMerge(tl PRTimeline) (first, last time.Duration, ok bool) {
	if tl.MergedAt.IsZero() {
		return 0, 0, false
	}
	var lo, hi time.Time
	for _, a := range tl.Added {
		if a.After(tl.MergedAt) {
			continue
		}
		if lo.IsZero() || a.Before(lo) {
			lo = a
		}
		if hi.IsZero() || a.After(hi) {
			hi = a
		}
	}
	if lo.IsZero() {
		return 0, 0, false
	}
	return tl.MergedAt.Sub(lo), tl.MergedAt.Sub(hi), true
}

func JobMinutes(jobs []Job) float64 {
	var total time.Duration
	for _, j := range jobs {
		if j.StartedAt == nil || j.CompletedAt == nil || !j.CompletedAt.After(*j.StartedAt) {
			continue
		}
		total += j.CompletedAt.Sub(*j.StartedAt)
	}
	return total.Minutes()
}

// SampleRuns picks n runs spread evenly over the runs ordered by creation.
func SampleRuns(runs []Run, n int) []Run {
	if n <= 0 || n >= len(runs) {
		return runs
	}
	s := append([]Run(nil), runs...)
	sort.Slice(s, func(i, j int) bool { return s[i].CreatedAt.Before(s[j].CreatedAt) })
	sample := make([]Run, 0, n)
	for i := range n {
		sample = append(sample, s[i*len(s)/n])
	}
	return sample
}

func Extrapolate(sampleMinutes float64, sampled, total int) float64 {
	if sampled == 0 {
		return 0
	}
	return sampleMinutes / float64(sampled) * float64(total)
}

func Summarize(runs []Run, timelines []PRTimeline, runnerMinutes float64) Summary {
	s := Summary{Runs: len(runs), DistinctPRs: len(DistinctPRs(runs)), RunnerMinutes: runnerMinutes}
	var okDurations []time.Duration
	for _, r := range runs {
		switch r.Conclusion {
		case "success":
			s.Succeeded++
			okDurations = append(okDurations, r.UpdatedAt.Sub(r.CreatedAt))
		case "failure":
			s.Failed++
		case "cancelled":
			s.Cancelled++
		default:
			s.Other++
		}
	}
	if completed := s.Succeeded + s.Failed + s.Cancelled; completed > 0 {
		s.NotSuccessRate = float64(s.Failed+s.Cancelled) / float64(completed)
	}
	s.SuccessP50 = Percentile(okDurations, 0.5)
	s.SuccessP90 = Percentile(okDurations, 0.9)

	var firsts, lasts []time.Duration
	for _, tl := range timelines {
		if first, last, ok := TimeToMerge(tl); ok {
			firsts = append(firsts, first)
			lasts = append(lasts, last)
		}
	}
	s.MergedPRs = len(firsts)
	s.TTMFirstP50, s.TTMFirstP90 = Percentile(firsts, 0.5), Percentile(firsts, 0.9)
	s.TTMLastP50, s.TTMLastP90 = Percentile(lasts, 0.5), Percentile(lasts, 0.9)
	return s
}

func minutes(d time.Duration) string {
	return fmt.Sprintf("%.1f min", d.Minutes())
}

func (s Summary) Print(w io.Writer) {
	perMerged := "n/a"
	if s.MergedPRs > 0 {
		perMerged = fmt.Sprintf("%.2f", float64(s.Runs)/float64(s.MergedPRs))
	}
	fmt.Fprintf(w, "Merge queue metrics: %s merge_group runs, %s to %s (UTC, inclusive)\n", s.Workflow, s.From, s.To)
	fmt.Fprintf(w, "  runs:                         %d\n", s.Runs)
	fmt.Fprintf(w, "  distinct PRs:                 %d\n", s.DistinctPRs)
	fmt.Fprintf(w, "  merged PRs:                   %d\n", s.MergedPRs)
	fmt.Fprintf(w, "  merge groups per merged PR:   %s\n", perMerged)
	fmt.Fprintf(w, "  succeeded / failed / cancelled / other: %d / %d / %d / %d\n", s.Succeeded, s.Failed, s.Cancelled, s.Other)
	fmt.Fprintf(w, "  not-success rate:             %.1f%%\n", s.NotSuccessRate*100)
	fmt.Fprintf(w, "  successful run duration p50:  %s\n", minutes(s.SuccessP50))
	fmt.Fprintf(w, "  successful run duration p90:  %s\n", minutes(s.SuccessP90))
	fmt.Fprintf(w, "  time to merge (first add) p50/p90: %s / %s\n", minutes(s.TTMFirstP50), minutes(s.TTMFirstP90))
	fmt.Fprintf(w, "  time to merge (last add)  p50/p90: %s / %s\n", minutes(s.TTMLastP50), minutes(s.TTMLastP90))
	if s.RunnerSample < s.Runs {
		fmt.Fprintf(w, "  runner-minutes:               %.0f (estimate: jobs of %d sampled runs, mean %.0f per run, times %d runs)\n",
			s.RunnerMinutes, s.RunnerSample, Extrapolate(s.RunnerMinutes, s.Runs, 1), s.Runs)
	} else {
		fmt.Fprintf(w, "  runner-minutes:               %.0f (jobs of all runs)\n", s.RunnerMinutes)
	}
}
