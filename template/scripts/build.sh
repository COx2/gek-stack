#!/bin/bash
# Builds the game and its installers. The work is done by cmd/build.
#
#   scripts/build.sh [windows|macos|all]
set -euo pipefail
cd "$(dirname "$0")/.."
exec go run ./cmd/build "$@"
