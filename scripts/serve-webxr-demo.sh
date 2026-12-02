#!/usr/bin/env bash
set -euo pipefail

# Serve the local WebXR & WebSpatial demo on 127.0.0.1 and forward via adb reverse
# so headset browsers see http://localhost:<port> as a WebXR-capable Secure Context.
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEMO_DIR="$ROOT_DIR/examples/webxr-webspatial"
PORT="${WEBXR_PORT:-8080}"
LAUNCH=0

for arg in "$@"; do
  case "$arg" in
    --launch) LAUNCH=1 ;;
    -h|--help)
      echo "Usage: serve-webxr-demo.sh [--launch]"
      exit 0
      ;;
  esac
done

ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

command -v adb >/dev/null 2>&1 || { echo "adb not found in PATH" >&2; exit 1; }
command -v python3 >/dev/null 2>&1 || { echo "python3 not found in PATH" >&2; exit 1; }

adb "${ADB_ARGS[@]}" get-state >/dev/null
adb "${ADB_ARGS[@]}" reverse "tcp:$PORT" "tcp:$PORT" >/dev/null

cleanup() {
  adb "${ADB_ARGS[@]}" reverse --remove "tcp:$PORT" >/dev/null 2>&1 || true
}
trap cleanup EXIT

echo "Mapped headset http://localhost:$PORT/ -> $DEMO_DIR"
if [[ "$LAUNCH" -eq 1 ]] && command -v pico-cli >/dev/null 2>&1; then
  (
    sleep 1
    pico-cli url launch --manifest-url "http://localhost:$PORT/manifest.json" || true
  ) &
else
  echo "Open http://localhost:$PORT/ inside PICO Space Pro Browser to test WebXR."
fi

python3 -m http.server "$PORT" --bind 127.0.0.1 --directory "$DEMO_DIR"
