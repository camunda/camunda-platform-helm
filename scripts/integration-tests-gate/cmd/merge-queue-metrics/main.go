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
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("merge-queue-metrics", flag.ContinueOnError)
	repo := fs.String("repo", "camunda/camunda-platform-helm", "owner/name of the repository")
	workflow := fs.String("workflow", "test-chart-version.yaml", "workflow file whose merge_group runs are measured")
	fromFlag := fs.String("from", "", "first day of the window, YYYY-MM-DD (UTC)")
	toFlag := fs.String("to", "", "last day of the window, YYYY-MM-DD (UTC, inclusive)")
	sample := fs.Int("runner-sample", 20, "number of runs, spread over the window, whose job pages give the runner-minutes estimate")
	allJobs := fs.Bool("all-job-pages", false, "read the job pages of every run for exact runner-minutes instead of a sample")
	if err := fs.Parse(args); err != nil {
		return err
	}
	from, err := time.Parse(time.DateOnly, *fromFlag)
	if err != nil {
		return fmt.Errorf("--from: %w", err)
	}
	to, err := time.Parse(time.DateOnly, *toFlag)
	if err != nil {
		return fmt.Errorf("--to: %w", err)
	}
	if to.Before(from) {
		return fmt.Errorf("--to %s is before --from %s", *toFlag, *fromFlag)
	}

	runs, err := fetchRuns(*repo, *workflow, from, to)
	if err != nil {
		return err
	}
	timelines, err := fetchTimelines(*repo, DistinctPRs(runs), 25)
	if err != nil {
		return err
	}
	measured := runs
	if !*allJobs {
		measured = SampleRuns(runs, *sample)
	}
	sampleMinutes, err := fetchRunnerMinutes(*repo, measured, 4)
	if err != nil {
		return err
	}

	s := Summarize(runs, timelines, Extrapolate(sampleMinutes, len(measured), len(runs)))
	s.RunnerSample = len(measured)
	s.Workflow, s.From, s.To = *workflow, *fromFlag, *toFlag
	s.Print(os.Stdout)
	return nil
}
