#!/usr/bin/env bash
set -euo pipefail

# Wear-state coupled macOS keep-awake guard for PICO Space Pro.
# Polls headset proximity sensor (`mProximityPositive` in `dumpsys power`) every
# INTERVAL seconds (default 20s) and holds `caffeinate -diu -t HOLD` (default 45s)
# ONLY while the headset is worn. Immediately releases the sleep assertion the
# moment the headset is doffed, disconnected, or this script exits.
#
# Usage:
#   ./scripts/spacepro-stay-awake.sh [--interval 20] [--hold 45] [--once] [--dry-run] [--serial <id>]
#
# Environment:
#   ADB_SERIAL    Optional target ADB device serial
#   ADB_BIN       Optional adb executable override (default: PATH adb, then
#                 /opt/homebrew/bin/adb, then /usr/local/bin/adb — the same
#                 fallback order as the Go `spacepro mac keepawake` client)

INTERVAL=20
HOLD_SECONDS=45
ONCE=0
DRY_RUN=0
ADB_SERIAL_OVERRIDE="${ADB_SERIAL:-}"
ADB_BIN_OVERRIDE="${ADB_BIN:-}"
CAFFEINATE_PID=""

usage() {
  sed -n '4,17p' "$0" | sed 's/^# \{0,1\}//'
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --interval)
      INTERVAL="${2:?missing value for --interval}"
      shift 2
      ;;
    --hold)
      HOLD_SECONDS="${2:?missing value for --hold}"
      shift 2
      ;;
    --once)
      ONCE=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    --serial)
      ADB_SERIAL_OVERRIDE="${2:?missing value for --serial}"
      shift 2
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

if ! [[ "$INTERVAL" =~ ^[0-9]+$ ]] || [[ "$INTERVAL" -lt 1 ]]; then
  echo "Invalid --interval: must be a positive integer" >&2
  exit 2
fi
if ! [[ "$HOLD_SECONDS" =~ ^[0-9]+$ ]] || [[ "$HOLD_SECONDS" -lt 5 ]]; then
  echo "Invalid --hold: must be an integer >= 5" >&2
  exit 2
fi

ADB_ARGS=()
if [[ -n "$ADB_SERIAL_OVERRIDE" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL_OVERRIDE")
fi

# Resolve adb with the same precedence as the Go client: explicit ADB_BIN, PATH,
# then the two well-known absolute locations (launchd minimal PATH fallback).
ADB_BIN="$ADB_BIN_OVERRIDE"
if [[ -z "$ADB_BIN" ]]; then
  if command -v adb >/dev/null 2>&1; then
    ADB_BIN="$(command -v adb)"
  elif [[ -x /opt/homebrew/bin/adb ]]; then
    ADB_BIN="/opt/homebrew/bin/adb"
  elif [[ -x /usr/local/bin/adb ]]; then
    ADB_BIN="/usr/local/bin/adb"
  else
    echo "adb not found in PATH or /opt/homebrew/bin/adb, /usr/local/bin/adb" >&2
    echo "Install Android platform-tools (brew install android-platform-tools) or set ADB_BIN." >&2
    exit 1
  fi
fi

if [[ "$DRY_RUN" -eq 0 ]]; then
  command -v caffeinate >/dev/null 2>&1 || { echo "caffeinate not found (macOS only)" >&2; exit 1; }
fi

release_lock() {
  if [[ -n "$CAFFEINATE_PID" ]]; then
    if kill -0 "$CAFFEINATE_PID" 2>/dev/null; then
      kill "$CAFFEINATE_PID" 2>/dev/null || true
      wait "$CAFFEINATE_PID" 2>/dev/null || true
    fi
    CAFFEINATE_PID=""
  fi
}

cleanup() {
  release_lock
}
trap cleanup EXIT INT TERM

check_wear_state() {
  local line
  if ! line="$("$ADB_BIN" "${ADB_ARGS[@]}" shell "dumpsys power 2>/dev/null | grep -m1 'mProximityPositive'" 2>/dev/null | tr -d '\r')"; then
    echo "offline"
    return 0
  fi
  if [[ "$line" == *"mProximityPositive=true"* ]]; then
    echo "worn"
  elif [[ "$line" == *"mProximityPositive=false"* ]]; then
    echo "doffed"
  else
    echo "unknown"
  fi
}

renew_caffeinate() {
  release_lock
  if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "[dry-run] would run: caffeinate -diu -t ${HOLD_SECONDS}"
    return 0
  fi
  caffeinate -diu -t "$HOLD_SECONDS" &
  CAFFEINATE_PID="$!"
}

echo "spacepro-stay-awake: polling mProximityPositive every ${INTERVAL}s (hold=${HOLD_SECONDS}s, dry_run=${DRY_RUN}, adb=${ADB_BIN}${ADB_SERIAL_OVERRIDE:+ serial=$ADB_SERIAL_OVERRIDE})"

LAST_STATE=""
while true; do
  STATE="$(check_wear_state)"
  TS="$(date '+%H:%M:%S')"

  case "$STATE" in
    worn)
      renew_caffeinate
      if [[ "$STATE" != "$LAST_STATE" ]]; then
        echo "[${TS}] Headset WORN (mProximityPositive=true) -> holding caffeinate -diu -t ${HOLD_SECONDS}"
      fi
      ;;
    doffed)
      if [[ -n "$CAFFEINATE_PID" || "$STATE" != "$LAST_STATE" ]]; then
        release_lock
        echo "[${TS}] Headset DOFFED (mProximityPositive=false) -> caffeinate released immediately"
      fi
      ;;
    offline)
      if [[ -n "$CAFFEINATE_PID" || "$STATE" != "$LAST_STATE" ]]; then
        release_lock
        echo "[${TS}] Headset OFFLINE -> caffeinate released immediately"
      fi
      ;;
    *)
      if [[ -n "$CAFFEINATE_PID" || "$STATE" != "$LAST_STATE" ]]; then
        release_lock
        echo "[${TS}] Headset proximity state unknown -> caffeinate released for safety"
      fi
      ;;
  esac

  LAST_STATE="$STATE"
  if [[ "$ONCE" -eq 1 ]]; then
    release_lock
    break
  fi
  sleep "$INTERVAL"
done
