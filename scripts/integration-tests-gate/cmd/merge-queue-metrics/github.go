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
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

const runsSearchCap = 1000

func gh(args ...string) ([]byte, error) {
	var err error
	for attempt := 1; attempt <= 3; attempt++ {
		cmd := exec.Command("gh", args...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if runErr := cmd.Run(); runErr == nil {
			return stdout.Bytes(), nil
		} else {
			err = fmt.Errorf("gh %s: %v: %s", strings.Join(args, " "), runErr, strings.TrimSpace(stderr.String()))
		}
		if !strings.Contains(err.Error(), "(HTTP 5") {
			break
		}
		time.Sleep(time.Duration(attempt*5) * time.Second)
	}
	return nil, err
}

func decodeLines[T any](out []byte) ([]T, error) {
	var items []T
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		if len(bytes.TrimSpace(sc.Bytes())) == 0 {
			continue
		}
		var v T
		if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, sc.Err()
}

// fetchRuns queries one day at a time because the runs search API returns
// at most 1000 results per query.
func fetchRuns(repo, workflow string, from, to time.Time) ([]Run, error) {
	path := ".github/workflows/" + workflow
	var runs []Run
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		out, err := gh("api", "--paginate",
			fmt.Sprintf("repos/%s/actions/runs?event=merge_group&created=%s&per_page=100", repo, day.Format(time.DateOnly)),
			"--jq", ".workflow_runs[]")
		if err != nil {
			return nil, err
		}
		dayRuns, err := decodeLines[Run](out)
		if err != nil {
			return nil, err
		}
		if len(dayRuns) >= runsSearchCap {
			return nil, fmt.Errorf("%s: %d merge_group runs reach the search cap of %d", day.Format(time.DateOnly), len(dayRuns), runsSearchCap)
		}
		for _, r := range dayRuns {
			if r.Path == path {
				runs = append(runs, r)
			}
		}
	}
	return runs, nil
}

func fetchJobs(repo string, runID int64) ([]Job, error) {
	var jobs []Job
	for page := 1; ; page++ {
		out, err := gh("api",
			fmt.Sprintf("repos/%s/actions/runs/%d/jobs?filter=all&per_page=100&page=%d", repo, runID, page),
			"--jq", ".jobs[] | {started_at, completed_at}")
		if err != nil {
			return nil, err
		}
		pageJobs, err := decodeLines[Job](out)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, pageJobs...)
		if len(pageJobs) < 100 {
			return jobs, nil
		}
	}
}

func fetchRunnerMinutes(repo string, runs []Run, workers int) (float64, error) {
	var (
		mu       sync.Mutex
		total    float64
		firstErr error
		wg       sync.WaitGroup
	)
	ids := make(chan int64)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range ids {
				jobs, err := fetchJobs(repo, id)
				mu.Lock()
				if err != nil && firstErr == nil {
					firstErr = err
				}
				total += JobMinutes(jobs)
				mu.Unlock()
			}
		}()
	}
	for _, r := range runs {
		ids <- r.ID
	}
	close(ids)
	wg.Wait()
	return total, firstErr
}

const timelineQuery = `query($owner:String!,$name:String!,$number:Int!,$after:String){
  repository(owner:$owner,name:$name){pullRequest(number:$number){
    mergedAt
    timelineItems(first:100,after:$after,itemTypes:[ADDED_TO_MERGE_QUEUE_EVENT]){
      pageInfo{hasNextPage endCursor}
      nodes{... on AddedToMergeQueueEvent{createdAt}}
    }
  }}}`

type timelinePage struct {
	Data struct {
		Repository struct {
			PullRequest struct {
				MergedAt      *time.Time
				TimelineItems struct {
					PageInfo struct {
						HasNextPage bool
						EndCursor   string
					}
					Nodes []struct{ CreatedAt time.Time }
				}
			}
		}
	}
}

func fetchTimeline(repo string, number int) (PRTimeline, error) {
	owner, name, _ := strings.Cut(repo, "/")
	tl := PRTimeline{Number: number}
	after := ""
	for {
		args := []string{"api", "graphql", "-f", "query=" + timelineQuery,
			"-f", "owner=" + owner, "-f", "name=" + name, "-F", "number=" + strconv.Itoa(number)}
		if after != "" {
			args = append(args, "-f", "after="+after)
		}
		out, err := gh(args...)
		if err != nil {
			return tl, err
		}
		var page timelinePage
		if err := json.Unmarshal(out, &page); err != nil {
			return tl, err
		}
		pr := page.Data.Repository.PullRequest
		if pr.MergedAt != nil {
			tl.MergedAt = *pr.MergedAt
		}
		for _, n := range pr.TimelineItems.Nodes {
			tl.Added = append(tl.Added, n.CreatedAt)
		}
		if !pr.TimelineItems.PageInfo.HasNextPage {
			return tl, nil
		}
		after = pr.TimelineItems.PageInfo.EndCursor
	}
}

type batchedPR struct {
	MergedAt      *time.Time
	TimelineItems struct {
		TotalCount int
		Nodes      []struct{ CreatedAt time.Time }
	}
}

// fetchTimelines asks for batchSize pull requests per GraphQL query and
// pages one pull request on its own only when it has more than 100 adds.
func fetchTimelines(repo string, numbers []int, batchSize int) ([]PRTimeline, error) {
	owner, name, _ := strings.Cut(repo, "/")
	var timelines []PRTimeline
	for start := 0; start < len(numbers); start += batchSize {
		batch := numbers[start:min(start+batchSize, len(numbers))]
		var q strings.Builder
		fmt.Fprintf(&q, "query($owner:String!,$name:String!){repository(owner:$owner,name:$name){")
		for _, n := range batch {
			fmt.Fprintf(&q, "p%d:pullRequest(number:%d){mergedAt timelineItems(first:100,itemTypes:[ADDED_TO_MERGE_QUEUE_EVENT]){totalCount nodes{... on AddedToMergeQueueEvent{createdAt}}}}", n, n)
		}
		q.WriteString("}}")
		out, err := gh("api", "graphql", "-f", "query="+q.String(), "-f", "owner="+owner, "-f", "name="+name)
		if err != nil {
			return nil, err
		}
		var resp struct {
			Data struct{ Repository map[string]batchedPR }
		}
		if err := json.Unmarshal(out, &resp); err != nil {
			return nil, err
		}
		for _, n := range batch {
			pr := resp.Data.Repository["p"+strconv.Itoa(n)]
			if pr.TimelineItems.TotalCount > len(pr.TimelineItems.Nodes) {
				tl, err := fetchTimeline(repo, n)
				if err != nil {
					return nil, err
				}
				timelines = append(timelines, tl)
				continue
			}
			tl := PRTimeline{Number: n}
			if pr.MergedAt != nil {
				tl.MergedAt = *pr.MergedAt
			}
			for _, node := range pr.TimelineItems.Nodes {
				tl.Added = append(tl.Added, node.CreatedAt)
			}
			timelines = append(timelines, tl)
		}
	}
	return timelines, nil
}
