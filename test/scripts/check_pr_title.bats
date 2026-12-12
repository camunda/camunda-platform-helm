#!/usr/bin/env bats

setup() {
  here="$(cd "$(dirname "${BATS_TEST_FILENAME}")" && pwd)"
  SCRIPT="$here/../../scripts/check-pr-title.sh"
}

@test "accepts a plain title" {
  run "$SCRIPT" "feat: add a thing"
  [ "$status" -eq 0 ]
}

@test "accepts a scope and a breaking marker" {
  run "$SCRIPT" "chore(deps)!: bump helm"
  [ "$status" -eq 0 ]
}

@test "rejects a missing type" {
  run "$SCRIPT" "add a thing"
  [ "$status" -ne 0 ]
}

@test "rejects an unknown type" {
  run "$SCRIPT" "wip: add a thing"
  [ "$status" -ne 0 ]
}

@test "rejects an uppercase subject" {
  run "$SCRIPT" "fix: Add a thing"
  [ "$status" -ne 0 ]
}

@test "rejects parentheses in the subject" {
  run "$SCRIPT" "fix: add a (thing)"
  [ "$status" -ne 0 ]
}

@test "rejects an empty subject" {
  run "$SCRIPT" "fix: "
  [ "$status" -ne 0 ]
}
