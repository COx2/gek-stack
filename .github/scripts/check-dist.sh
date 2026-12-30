#!/bin/bash
# Checks that a folder holds the installers listed in the README, and nothing else.
#
#   check-dist.sh <dist folder>
set -euo pipefail
export LC_ALL=C
expected=$("$(dirname "$0")/quickstart.sh" text 1 | sed -n 's/^[^ ]* //p' | sort)
[ -n "$expected" ]
diff <(echo "$expected") <(ls "$1" | sort)
echo "$expected"
