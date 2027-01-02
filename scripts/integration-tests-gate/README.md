# Integration Tests Gate

Required status check that wraps the `Test - Chart Version` matrix
workflow with a one-shot retry.

The merge queue gates on this workflow, not on the underlying matrix.
A transient failure in a single matrix cell does not evict the PR:
the gate retries the run once and only reports its own final
conclusion.

The retry re-runs the **whole** run, not just the failed jobs. Cells
that already passed short-circuit through the scenario result cache
(`Cached pass`), so a full re-run costs little more than a partial one,
and jobs that depend on cluster state created by an earlier job in the
same run — `upgrade`, `playwright-e2e-*`, `shadow-e2e` — get that state
recreated. Re-running those jobs alone cannot work: the `Cleanup` job
of the previous attempt annotates the test namespace `cleaner/ttl=1s`,
so the retried job would fail with `namespace ... not found` and mask
the original error.

## Behavior

- One retry **per gate invocation**. Re-running the gate workflow
  yields one additional retry; useful for recovering from a
  double-transient without pushing a new commit.
- `conclusion == failure` triggers `gh run rerun`.
- Any other conclusion falls back to the attempt's **job** conclusions: if
  at least one job is `failure` or `cancelled`, the attempt is retried;
  otherwise it is not. A job killed by its own `timeout-minutes` is recorded
  as `cancelled`, and one cancelled job makes the whole run conclude
  `cancelled`, which hides any job that failed outright — so the rolled-up
  conclusion alone is not a safe retry signal.
- A run cancelled with no failed or cancelled job (a clean human cancel, a
  merge-queue dequeue after everything finished) is still **not** retried.
- A `merge_group` run is **not** retried when its head SHA is no longer a
  merge queue entry. The queue rebuilds the groups behind a PR it removes, so
  the old group can never merge. If the queue cannot be read, the gate retries.
- A `pull_request` run is **not** retried when its head SHA is no longer the
  pull request's head commit. A newer push supersedes it, and a retry would
  cancel the newer commit's matrix run, which shares its concurrency group. If
  the pull request cannot be read, the gate retries.
- While it waits, the gate **cancels** a `merge_group` run whose head SHA it
  saw in the merge queue and that has since left it. A head SHA that the gate
  never saw in the queue, or a failed queue read, does not cancel anything.
- The gate's required check is `Integration Tests Gate / gate`.
  Branch protection / merge-queue config must require this check and
  not the raw matrix check.

## continue-on-error jobs

The gate decides on the run-level `conclusion` first, and only falls back
to job conclusions when that value is neither `success` nor `failure`.
GitHub treats `continue-on-error: true` jobs as soft failures: their
internal steps can fail but the job's `conclusion` stays `success`, so they
contribute nothing at either level. Practical consequences:

- A run with only soft (continue-on-error) failures is `success` at the
  run level. The gate exits 0 without retrying.
- A run with a mix of hard and soft failures is `failure` at the run
  level. The gate retries the whole run, so soft-failing jobs re-run
  too, but their result still cannot make the gate fail.

If you want a flaky job to gate the merge queue at all, do NOT mark it
`continue-on-error: true` — a run whose only failures are soft is
`success` at the run level and is never retried.

## Fork PRs

The gate is skipped on PRs from fork repositories. `GITHUB_TOKEN`
on fork PRs has no `actions: write` scope, so `gh run rerun`
would 403. For fork PRs, the matrix workflow's own status is the
required signal.

## Manual debugging

Use `workflow_dispatch` to run the gate against a specific SHA:

```bash
gh workflow run integration-tests-gate.yaml \
  -f sha=<commit-sha> \
  -f event=pull_request
```

GitHub Actions retains run history for 90 days; dispatching against a
SHA older than that will fail discovery because the matrix run has
been pruned.

## Development

```bash
cd scripts/integration-tests-gate
go test ./...
go vet ./...
go build .
go run .   # how the workflow invokes the gate
```

The gate logic lives in `gate.go` behind a `ghClient` interface;
`gh.go` is the production implementation that shells out to the
`gh` CLI. `gate_test.go` uses a fake client to exercise the state
machine without touching the GitHub API.

## Merge queue metrics

`cmd/merge-queue-metrics` prints metrics for the `merge_group` runs of
`Test - Chart Version` (`test-chart-version.yaml`), the workflow that this
gate waits for, over a window of whole UTC days:

```bash
cd scripts/integration-tests-gate
go run ./cmd/merge-queue-metrics --from 2026-11-19 --to 2026-12-02
```

It needs an authenticated `gh` CLI that can read Actions runs, run jobs and
pull requests. `--workflow` and `--repo` select another workflow file or
repository.

| Metric | Source and definition |
|---|---|
| runs | `GET /repos/{repo}/actions/runs?event=merge_group&created=<day>`, one query per day, filtered on the workflow path |
| distinct PRs | PR numbers in the run's `gh-readonly-queue/<base>/pr-<n>-<sha>` head branch; a group of several PRs counts as its last PR |
| merged PRs, time to merge | GraphQL `mergedAt` and `AddedToMergeQueueEvent` of each distinct PR, 25 PRs per query; time to merge from the first and from the last add before the merge |
| merge groups per merged PR | runs divided by merged PRs |
| succeeded / failed / cancelled / other | run `conclusion`; other is every run that is still running or has another conclusion |
| not-success rate | (failed + cancelled) divided by (succeeded + failed + cancelled) |
| successful run duration p50 / p90 | `updated_at - created_at` of successful runs, all attempts and queueing included, nearest-rank percentile |
| runner-minutes | sum of `completed_at - started_at` of every job of every attempt (`jobs?filter=all`), not rounded up per job as billing does. By default only `--runner-sample` runs (20) spread evenly over the window are read and the mean per run is multiplied by the number of runs; `--all-job-pages` reads every run, which costs about 7 requests per run |
