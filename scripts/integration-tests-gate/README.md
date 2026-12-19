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

## Failed-job annotations

For every matrix attempt that does not succeed, the gate writes one
`notice` annotation on its own check run, titled
`failed matrix jobs attempt <n> (<count>)`. Its message has one line per
failed, cancelled or timed-out matrix job:

```text
<job name> | <job conclusion> | step: <first failed step, or ->
```

The list stops after 100 jobs with `... and <n> more`. Annotations are
readable through the checks API, which works when job logs return 403.
To list the top failing matrix jobs of recent `merge_group` gate runs:

```bash
repo=camunda/camunda-platform-helm
gh run list --repo "$repo" --workflow integration-tests-gate.yaml \
  --event merge_group --status failure --limit 100 --json databaseId --jq '.[].databaseId' |
while read -r run; do
  gh api "repos/$repo/actions/runs/$run/jobs" --jq '.jobs[].id' |
  while read -r job; do
    gh api "repos/$repo/check-runs/$job/annotations" \
      --jq '.[] | select(.title | startswith("failed matrix jobs")) | .message'
  done
done | cut -d'|' -f1,3 | sort | uniq -c | sort -rn | head -20
```

A job ID is also its check-run ID. The `::error::` annotation of the same
check run gives the gate's final reason, for example
`not retryable: merge group is no longer in the merge queue`.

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
