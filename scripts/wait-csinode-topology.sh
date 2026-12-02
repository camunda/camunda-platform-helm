#!/usr/bin/env bash
# Copyright 2026 Camunda Services GmbH
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Waits until every schedulable node reports topology keys for a CSI driver in its CSINode.
# Exits 1 with a list of the nodes still missing them once the timeout expires.
# Exits 0 with a warning when the caller cannot read nodes or CSINodes.
# Exits 0 when no CSINode registers the driver, such as on a cluster without that driver.
#
# Env vars:
#   CSI_DRIVER            CSI driver name (default pd.csi.storage.gke.io)
#   CSI_TOPOLOGY_TIMEOUT  seconds to wait (default 300)
#   CSI_TOPOLOGY_INTERVAL seconds between polls (default 10)

set -euo pipefail

driver="${CSI_DRIVER:-pd.csi.storage.gke.io}"
timeout="${CSI_TOPOLOGY_TIMEOUT:-300}"
interval="${CSI_TOPOLOGY_INTERVAL:-10}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

missing_nodes() {
  kubectl get nodes -o json > "$tmp/nodes.json" || return 2
  kubectl get csinodes -o json > "$tmp/csinodes.json" || return 2
  jq -e --arg d "$driver" 'any(.items[].spec.drivers[]?; .name == $d)' "$tmp/csinodes.json" > /dev/null || return 3
  jq -rn --arg d "$driver" --slurpfile n "$tmp/nodes.json" --slurpfile c "$tmp/csinodes.json" '
    $n[0] as $n | $c[0] as $c
    | ([$c.items[]
      | select(any(.spec.drivers[]?; .name == $d and ((.topologyKeys // []) | length > 0)))
      | .metadata.name]) as $ready
    | $n.items[]
    | select(.spec.unschedulable != true)
    | .metadata.name
    | select(. as $x | $ready | index($x) | not)'
}

deadline=$((SECONDS + timeout))
while true; do
  rc=0
  missing="$(missing_nodes)" || rc=$?
  if [[ $rc -eq 3 ]]; then
    echo "No CSINode registers ${driver}; skipping the topology check."
    exit 0
  fi
  if [[ $rc -ne 0 ]]; then
    echo "::warning::Cannot read nodes or CSINodes; skipping the ${driver} topology check."
    exit 0
  fi
  if [[ -z "$missing" ]]; then
    echo "All schedulable nodes report ${driver} topology keys."
    exit 0
  fi
  if (( SECONDS >= deadline )); then
    echo "::error::After ${timeout}s these nodes still have no ${driver} topology keys in their CSINode, so PVCs scheduled there fail with 'no topology key found for node':"
    echo "$missing"
    exit 1
  fi
  echo "Waiting for ${driver} topology keys on: $(tr '\n' ' ' <<< "$missing")"
  sleep "$interval"
done
