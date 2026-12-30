#!/bin/bash
# ゲーム本体とインストーラーを作る。処理の本体は cmd/build にある。
#
#   scripts/build.sh [windows|macos|all]
set -euo pipefail
cd "$(dirname "$0")/.."
exec go run ./cmd/build "$@"
