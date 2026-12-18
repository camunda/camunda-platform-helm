#!/usr/bin/env bats

setup() {
  here="$(cd "$(dirname "${BATS_TEST_FILENAME}")" && pwd)"
  SCRIPT="$here/../../scripts/check-pr-single-commit.sh"
}

commit() { printf '{"parents":[%s],"commit":{"message":"%s"}}' "$1" "$2"; }

@test "skips a PR with only merge commits" {
  run "$SCRIPT" <<<"[$(commit '1,2' 'Merge main')]"
  [ "$status" -eq 0 ]
}

@test "accepts one semantic commit" {
  run "$SCRIPT" <<<"[$(commit '1' 'fix: add a thing\n\nbody')]"
  [ "$status" -eq 0 ]
}

@test "rejects one non-semantic commit" {
  run "$SCRIPT" <<<"[$(commit '1' 'add a thing')]"
  [ "$status" -ne 0 ]
}

@test "rejects one commit with an empty subject" {
  run "$SCRIPT" <<<"[$(commit '1' '')]"
  [ "$status" -ne 0 ]
}

@test "ignores merge commits when counting" {
  run "$SCRIPT" <<<"[$(commit '1' 'add a thing'),$(commit '1,2' 'Merge main')]"
  [ "$status" -ne 0 ]
}

@test "skips two non-merge commits, one with an empty subject" {
  run "$SCRIPT" <<<"[$(commit '1' 'add a thing'),$(commit '1' '')]"
  [ "$status" -eq 0 ]
}

@test "joins paginated pages" {
  run "$SCRIPT" <<<"[$(commit '1' 'add a thing')] [$(commit '1' 'fix: b')]"
  [ "$status" -eq 0 ]
}
