#!/bin/bash
# Starts the game on a Mac, waits for its window, takes a picture of it and quits, as Command+Q does.
#
#   play.sh <YourGame.app> <picture.png>
set -euo pipefail

game=$(basename "$1" .app)
"$1/Contents/MacOS/$game" &
pid=$!
trap 'kill "$pid" 2> /dev/null || true' EXIT

fail() {
  echo "error: $*" >&2
  cat "$HOME/Library/Application Support/$game/error.log" 2> /dev/null >&2 || true
  exit 1
}
running() { kill -0 "$pid" 2> /dev/null; }

# Prints the number of the game's window, or nothing while there is none.
window() {
  osascript -l JavaScript - "$pid" << 'EOF'
ObjC.import("CoreGraphics");
function run([pid]) {
  const list = $.CGWindowListCopyWindowInfo($.kCGWindowListOptionOnScreenOnly, 0);
  const own = ObjC.deepUnwrap(ObjC.castRefToObject(list))
    .find((w) => w.kCGWindowOwnerPID == pid && w.kCGWindowLayer == 0 && w.kCGWindowBounds.Height > 100);
  return own ? String(own.kCGWindowNumber) : "";
}
EOF
}

id=
for _ in $(seq 60); do
  running || fail "the game ended before it showed a window"
  id=$(window)
  [ -z "$id" ] || break
  sleep 1
done
[ -n "$id" ] || fail "the game showed no window"

sleep 5
running || fail "the game ended by itself"
screencapture -x -o -l "$id" "$2" || echo "no picture this time"

osascript -l JavaScript - "$pid" << 'EOF' > /dev/null
ObjC.import("AppKit");
function run([pid]) { $.NSRunningApplication.runningApplicationWithProcessIdentifier(Number(pid)).terminate; }
EOF
for _ in $(seq 30); do
  running || break
  sleep 1
done
if running; then fail "the game didn't quit"; fi

trap - EXIT
status=0
wait "$pid" || status=$?
[ "$status" -eq 0 ] || fail "the game ended with exit code $status"
echo "$game started, showed its window and quit"
