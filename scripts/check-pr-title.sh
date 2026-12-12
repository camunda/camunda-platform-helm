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
# Validate a Conventional Commits title. Usage: check-pr-title.sh <title>
set -euo pipefail

types='feat|fix|refactor|revert|test|docs|style|build|ci|cd|chore|deps'
title="${1:-}"

if [[ ! "$title" =~ ^([[:alnum:]_]*)(\(.*\))?!?:\ (.*)$ ]]; then
  echo "::error::No release type found in title \"$title\"." >&2
  exit 1
fi
type="${BASH_REMATCH[1]}"
subject="${BASH_REMATCH[3]}"

if [[ -z "$subject" ]]; then
  echo "::error::No subject found in title \"$title\"." >&2
  exit 1
fi
if [[ ! "$type" =~ ^($types)$ ]]; then
  echo "::error::Unknown release type \"$type\" in title \"$title\". Available types: ${types//|/, }." >&2
  exit 1
fi
if [[ "$subject" =~ ^[A-Z] || "$subject" == *[\(\)]* ]]; then
  echo "::error::The subject \"$subject\" must not start with an uppercase character or contain parentheses." >&2
  exit 1
fi
