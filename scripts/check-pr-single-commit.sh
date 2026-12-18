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
#
# Validate the commit message when a PR has exactly one non-merge commit,
# because a squash merge then uses that message instead of the PR title.
# Usage: gh api --paginate repos/OWNER/REPO/pulls/N/commits | check-pr-single-commit.sh
set -euo pipefail

# --paginate prints one JSON array per page; -s + add joins them.
subjects="$(jq -s 'add // [] | map(select(.parents | length < 2) | .commit.message | split("\n")[0])')"
if [[ "$(jq length <<<"$subjects")" -ne 1 ]]; then
  echo "Single-commit check skipped: the PR does not have exactly one non-merge commit."
  exit 0
fi
"$(dirname "$0")/check-pr-title.sh" "$(jq -r '.[0]' <<<"$subjects")" || {
  echo "::error::Pull request has only one commit and it is not semantic. Amend the commit message to match the PR title, or add another commit." >&2
  exit 1
}
