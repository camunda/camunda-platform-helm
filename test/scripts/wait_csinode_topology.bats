#!/usr/bin/env bats

# Tests for scripts/wait-csinode-topology.sh.
# Stubs `kubectl` to return canned node and CSINode JSON.

setup() {
  here="$(cd "$(dirname "${BATS_TEST_FILENAME}")" && pwd)"
  if ROOT="$(git -C "$here" rev-parse --show-toplevel 2>/dev/null)"; then
    :
  else
    ROOT="$(cd "$here/../.." && pwd)"
  fi
  export SCRIPT="$ROOT/scripts/wait-csinode-topology.sh"

  TMPDIR_TEST="$(mktemp -d)"
  export TMPDIR_TEST
  export PATH="$TMPDIR_TEST/bin:$PATH"
  mkdir -p "$TMPDIR_TEST/bin"
  export CSI_TOPOLOGY_INTERVAL=0

  cat > "$TMPDIR_TEST/nodes.json" <<'EOF'
{"items":[{"metadata":{"name":"old"},"spec":{}},{"metadata":{"name":"fresh"},"spec":{}},{"metadata":{"name":"cordoned"},"spec":{"unschedulable":true}}]}
EOF
  cat > "$TMPDIR_TEST/bin/kubectl" <<'EOF'
#!/usr/bin/env bash
case "$2" in
  nodes) cat "$TMPDIR_TEST/nodes.json" ;;
  csinodes)
    [[ -f "$TMPDIR_TEST/forbidden" ]] && { echo 'Error from server (Forbidden)' >&2; exit 1; }
    n=$(( $(cat "$TMPDIR_TEST/calls" 2>/dev/null || echo 0) + 1 ))
    echo "$n" > "$TMPDIR_TEST/calls"
    keys='[]'
    if [[ -n "${READY_AFTER:-}" && "$n" -ge "$READY_AFTER" ]]; then keys='["topology.gke.io/zone"]'; fi
    cat <<JSON
{"items":[
 {"metadata":{"name":"old"},"spec":{"drivers":[{"name":"pd.csi.storage.gke.io","topologyKeys":["topology.gke.io/zone"]}]}},
 {"metadata":{"name":"fresh"},"spec":{"drivers":[{"name":"podcertificate.gke.io","topologyKeys":null},{"name":"pd.csi.storage.gke.io","topologyKeys":$keys}]}}
]}
JSON
    ;;
esac
EOF
  chmod +x "$TMPDIR_TEST/bin/kubectl"
}

teardown() {
  rm -rf "$TMPDIR_TEST"
}

@test "waits until a fresh node reports topology keys" {
  READY_AFTER=3 CSI_TOPOLOGY_TIMEOUT=60 run "$SCRIPT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"Waiting for pd.csi.storage.gke.io topology keys on: fresh"* ]]
  [[ "$output" == *"All schedulable nodes report"* ]]
  [ "$(cat "$TMPDIR_TEST/calls")" -eq 3 ]
}

@test "fails fast with the node name when topology never appears" {
  CSI_TOPOLOGY_TIMEOUT=0 run "$SCRIPT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"no topology key found for node"* ]]
  [[ "$output" == *"fresh"* ]]
  [[ "$output" != *"cordoned"* ]]
  [[ "$output" != *$'\nold'* ]]
}

@test "skips with a warning when CSINodes cannot be read" {
  touch "$TMPDIR_TEST/forbidden"
  run "$SCRIPT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"::warning::Cannot read nodes or CSINodes"* ]]
}

@test "skips without waiting when no CSINode registers the driver" {
  CSI_DRIVER=ebs.csi.aws.com CSI_TOPOLOGY_TIMEOUT=0 run "$SCRIPT"
  [ "$status" -eq 0 ]
  [[ "$output" == *"No CSINode registers ebs.csi.aws.com"* ]]
}
