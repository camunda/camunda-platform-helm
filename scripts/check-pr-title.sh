#!/usr/bin/env bash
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
