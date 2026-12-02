#!/usr/bin/env bash
set -euo pipefail

# Spatial workspace layout preset runner for PICO Space Pro via `pico-cli app-function`
# (`worldspace.set_window_*`, `worldspace.resize_window`, `worldspace.switch_system_scene`,
# `view recenter`, and optional `pico_connect.add_screen`).
#
# Usage:
#   ./scripts/spacepro-workspace.sh <coding|meeting|focus|recall|list> [options]
#
# Options:
#   --device <serial>     Target headset serial (defaults to ADB_SERIAL if set)
#   --window-id <id>      Target WorldSpace window ID (default: 0 / focused window)
#   --add-screen          In coding preset, also request an extra PICO Connect screen
#   --dry-run             Print planned pico-cli commands without executing
#   -h, --help            Show this help

PRESET="${1:-list}"
if [[ $# -gt 0 ]]; then
  shift
fi

DEVICE="${ADB_SERIAL:-}"
WINDOW_ID="0"
ADD_SCREEN=0
DRY_RUN=0

usage() {
  sed -n '4,17p' "$0" | sed 's/^# \{0,1\}//'
}

if [[ "$PRESET" == "-h" || "$PRESET" == "--help" ]]; then
  usage
  exit 0
fi

while [[ $# -gt 0 ]]; do
  case "$1" in
    --device)
      DEVICE="${2:?missing value for --device}"
      shift 2
      ;;
    --window-id)
      WINDOW_ID="${2:?missing value for --window-id}"
      shift 2
      ;;
    --add-screen)
      ADD_SCREEN=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

list_presets() {
  cat <<'EOF'
=== PICO Space Pro Spatial Workspace Presets ===
  coding   Recenter view, set primary window centered at ergonomic coding distance,
           expand window size, and optionally invoke pico_connect.add_screen (--add-screen).
  meeting  Recenter view, place window centered at comfortable eye-line distance, and keep
           passthrough calm without disrupting active PICO Connect or call streams.
  focus    Recenter view, dismiss non-essential overlays (notifications/launchpad), and
           bring active window slightly closer for focused reading/coding.
  recall   Recenter view and reset active window back to balanced default center FOV/distance.
  list     Display this preset overview.
EOF
}

if [[ "$PRESET" == "list" ]]; then
  list_presets
  exit 0
fi

if [[ "$DRY_RUN" -eq 0 ]]; then
  command -v pico-cli >/dev/null 2>&1 || {
    echo "pico-cli not found in PATH. Install via: npm install -g @picoxr/pico-cli" >&2
    exit 1
  }
fi

DEVICE_ARGS=()
if [[ -n "$DEVICE" ]]; then
  DEVICE_ARGS=(--device "$DEVICE")
fi

run_pico() {
  local cmd=(pico-cli "$@" "${DEVICE_ARGS[@]}")
  if [[ "$DRY_RUN" -eq 1 ]]; then
    printf '[dry-run] '
    printf '%q ' "${cmd[@]}"
    printf '\n'
    return 0
  fi
  "${cmd[@]}"
}

run_worldspace_fn() {
  local fn_name="$1"
  local params_json="$2"
  run_pico app-function run \
    --package com.picoxr.worldspace \
    --function "$fn_name" \
    --params "$params_json"
}

run_assistant_fn() {
  local fn_name="$1"
  local params_json="$2"
  if [[ -z "$params_json" ]]; then
    params_json='{}'
  fi
  run_pico app-function run \
    --package com.pico.assistant \
    --function "$fn_name" \
    --params "$params_json"
}

case "$PRESET" in
  coding)
    echo "Applying spatial workspace preset: coding (window_id=${WINDOW_ID})"
    run_pico app-function view recenter
    run_worldspace_fn "worldspace.set_window_position_in_fov" "{\"window_id\":\"${WINDOW_ID}\",\"position\":\"center\"}"
    run_worldspace_fn "worldspace.set_window_distance" "{\"window_id\":\"${WINDOW_ID}\",\"direction\":\"near\",\"level\":1}"
    run_worldspace_fn "worldspace.resize_window" "{\"window_id\":\"${WINDOW_ID}\",\"direction\":\"increase\",\"level\":1}"
    if [[ "$ADD_SCREEN" -eq 1 ]]; then
      run_pico app-function run \
        --package com.picovr.picostreamassistant \
        --function "pico_connect.add_screen" \
        --params "{}"
    fi
    ;;
  meeting)
    echo "Applying spatial workspace preset: meeting (window_id=${WINDOW_ID})"
    run_pico app-function view recenter
    run_worldspace_fn "worldspace.set_window_position_in_fov" "{\"window_id\":\"${WINDOW_ID}\",\"position\":\"center\"}"
    run_worldspace_fn "worldspace.set_window_distance" "{\"window_id\":\"${WINDOW_ID}\",\"direction\":\"far\",\"level\":1}"
    ;;
  focus)
    echo "Applying spatial workspace preset: focus (window_id=${WINDOW_ID})"
    run_pico app-function view recenter
    run_assistant_fn "system_control.close_notification" "{}"
    run_assistant_fn "system_control.close_launchPad" "{}"
    run_worldspace_fn "worldspace.set_window_position_in_fov" "{\"window_id\":\"${WINDOW_ID}\",\"position\":\"center\"}"
    run_worldspace_fn "worldspace.set_window_distance" "{\"window_id\":\"${WINDOW_ID}\",\"direction\":\"near\",\"level\":1}"
    ;;
  recall)
    echo "Applying spatial workspace preset: recall (window_id=${WINDOW_ID})"
    run_pico app-function view recenter
    run_worldspace_fn "worldspace.set_window_position_in_fov" "{\"window_id\":\"${WINDOW_ID}\",\"position\":\"center\"}"
    run_worldspace_fn "worldspace.set_window_distance" "{\"window_id\":\"${WINDOW_ID}\",\"direction\":\"reset\",\"level\":0}"
    ;;
  *)
    echo "Unknown workspace preset: ${PRESET}" >&2
    list_presets >&2
    exit 2
    ;;
esac

echo "Workspace preset '${PRESET}' complete."
