#!/usr/bin/env bats

# Tests for the tools.install target in the root Makefile.
# Uses a pre-seeded installer stub and a failing curl stub, so no network is needed.

setup() {
  here="$(cd "$(dirname "${BATS_TEST_FILENAME}")" && pwd)"
  ROOT="$(cd "$here/../.." && pwd)"
  export ROOT
  TMPDIR_TEST="$(mktemp -d)"
  export CAMUNDA_TOOLS_DIR="$TMPDIR_TEST/tools"
  export ARGV_LOG="$TMPDIR_TEST/argv.log"
  mkdir -p "$TMPDIR_TEST/bin"
  export PATH="$TMPDIR_TEST/bin:$PATH"
}

teardown() {
  rm -rf "$TMPDIR_TEST"
}

@test "tools.install runs a cached installer with -f .tool-versions" {
  dir="$CAMUNDA_TOOLS_DIR/installer-testref"
  mkdir -p "$dir/tooling"
  printf '#!/bin/sh\necho "$@" > "$ARGV_LOG"\n' > "$dir/tooling/install-tools.sh"
  chmod +x "$dir/tooling/install-tools.sh"

  run make -C "$ROOT" tools.install TOOLS_INSTALLER_REF=testref
  [ "$status" -eq 0 ]
  [ "$(cat "$ARGV_LOG")" = "-f .tool-versions" ]
}

@test "tools.install aborts and caches nothing when the download fails" {
  printf '#!/bin/sh\nexit 22\n' > "$TMPDIR_TEST/bin/curl"
  chmod +x "$TMPDIR_TEST/bin/curl"

  run make -C "$ROOT" tools.install TOOLS_INSTALLER_REF=testref
  [ "$status" -ne 0 ]
  [ ! -d "$CAMUNDA_TOOLS_DIR/installer-testref" ]
}

@test "tools.install default ref is a 40-character commit" {
  run make -C "$ROOT" -n tools.install
  [ "$status" -eq 0 ]
  [[ "$output" =~ archive/[0-9a-f]{40}\.tar\.gz ]]
}
