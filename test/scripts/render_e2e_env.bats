#!/usr/bin/env bats

# Tests for resolve_minor_version_from_identity in scripts/render-e2e-env.sh.
#
# A multi-namespace topology hub namespace runs no zeebe-broker and no
# orchestration StatefulSet, so the first two lookups find nothing there. The
# E2E suite needs that namespace's version to pick the Hub page objects, so the
# identity fallback is what makes HUB_MINOR_VERSION resolvable at all.

setup() {
  here="$(cd "$(dirname "${BATS_TEST_FILENAME}")" && pwd)"
  if ROOT="$(git -C "$here" rev-parse --show-toplevel 2>/dev/null)"; then
    :
  else
    ROOT="$(cd "$here/../.." && pwd)"
  fi
  export ROOT
  export SCRIPT="$ROOT/scripts/render-e2e-env.sh"

  TMPDIR_TEST="$(mktemp -d)"
  export TMPDIR_TEST
  export PATH="$TMPDIR_TEST/bin:$PATH"
  mkdir -p "$TMPDIR_TEST/bin"

  # Answers a label selector from $TMPDIR_TEST/<component>, and nothing otherwise.
  cat > "$TMPDIR_TEST/bin/kubectl" << 'EOF'
#!/usr/bin/env bash
component=""
for arg in "$@"; do
  case "$arg" in
    app.kubernetes.io/component=*) component="${arg#*=}" ;;
  esac
done
fixture="$TMPDIR_TEST/$component"
[[ -f "$fixture" ]] && cat "$fixture"
exit 0
EOF
  chmod +x "$TMPDIR_TEST/bin/kubectl"
}

teardown() {
  rm -rf "$TMPDIR_TEST"
}

# render-e2e-env.sh sources base_playwright_script.sh relative to $0, which under
# bats is the bats binary. Its guard skips that source when `log` already exists.
source_script() {
  log() { :; }
  # shellcheck source=/dev/null
  source "$SCRIPT"
}

@test "resolves the minor version from the identity deployment when no orchestration workload exists" {
  printf '8.11.0' > "$TMPDIR_TEST/identity"

  source_script
  run resolve_minor_version_from_identity hub-namespace

  [ "$status" -eq 0 ]
  [ "$output" = "SM-8.11" ]
}

@test "maps a SNAPSHOT identity label to the development version" {
  printf 'SNAPSHOT' > "$TMPDIR_TEST/identity"

  source_script
  run resolve_minor_version_from_identity hub-namespace

  [ "$status" -eq 0 ]
  [ "$output" = "SM-8.11" ]
}

@test "prefers the orchestration workload over identity when both are present" {
  printf '8.8.5' > "$TMPDIR_TEST/orchestration"
  printf '8.11.0' > "$TMPDIR_TEST/identity"

  source_script
  run resolve_minor_version_from_identity orchestration-namespace

  [ "$status" -eq 0 ]
  [ "$output" = "SM-8.8" ]
}

@test "fails when no component carries a version label" {
  source_script
  run resolve_minor_version_from_identity empty-namespace

  [ "$status" -eq 12 ]
}
