#!/bin/bash
# Prints a code block of the Quick start in the README, ready to run in GitHub Actions.
#
#   quickstart.sh <sh|bat|text> <number> [README]
#
# It leaves out the lines that open a window. When GITHUB_SHA is set, the block downloads that
# commit instead of the main branch, so that a pull request tests its own template.
set -euo pipefail

block=$(awk -v lang="$1" -v n="$2" '
  /^## /                     { inside = ($0 == "## Quick start") }
  inside && $0 == "```" lang { count++; show = (count == n); next }
  /^```/                     { show = 0 }
  show
' "${3:-README.md}" | grep -v -x -E '(open|explorer) dist')

if [ -n "${GITHUB_SHA:-}" ]; then
  block=$(awk -v sha="$GITHUB_SHA" '
    { gsub("archive/refs/heads/main", "archive/" sha); gsub("gek-stack-main", "gek-stack-" sha); print }
    /^git clone / { print "git -C gek-stack fetch -q origin " sha; print "git -C gek-stack checkout -q FETCH_HEAD" }
  ' <<< "$block")
fi
printf '%s\n' "$block"
