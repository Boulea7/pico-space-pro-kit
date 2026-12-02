#!/usr/bin/env bash
set -euo pipefail

# Read-only audio routing, USB-C controller hijack, scrcpy audio-steal, and
# OBS/meeting echo diagnostic for PICO Space Pro.
#
# Usage:
#   ./scripts/spacepro-audio-doctor.sh [--serial <id>] [--local-only]
#
# Options:
#   --serial <id>   Target ADB device serial (overrides ADB_SERIAL)
#   --local-only    Inspect only local host processes (skip ADB headset queries)
#   -h, --help      Show this help

ADB_SERIAL_OVERRIDE="${ADB_SERIAL:-}"
LOCAL_ONLY=0

usage() {
  sed -n '4,14p' "$0" | sed 's/^# \{0,1\}//'
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --serial)
      ADB_SERIAL_OVERRIDE="${2:?missing value for --serial}"
      shift 2
      ;;
    --local-only)
      LOCAL_ONLY=1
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

ADB_ARGS=()
if [[ -n "$ADB_SERIAL_OVERRIDE" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL_OVERRIDE")
fi

WARNINGS=0
warn() {
  echo "[WARN] $*"
  WARNINGS=$((WARNINGS + 1))
}
ok() {
  echo "[OK]   $*"
}

echo "=== Host Audio / Casting / Conflict Diagnostics ==="
HOST_PROCS="$(ps -eo pid,comm,args 2>/dev/null || true)"

if echo "$HOST_PROCS" | grep -E '[s]crcpy' >/dev/null 2>&1; then
  SCRCPY_LINES="$(echo "$HOST_PROCS" | grep -E '[s]crcpy' || true)"
  if echo "$SCRCPY_LINES" | grep -v -- '--no-audio' >/dev/null 2>&1; then
    warn "Active scrcpy process detected WITHOUT '--no-audio'! This can hijack headset STREAM_MUSIC off built-in speakers. Restart scrcpy with '--no-audio'."
  else
    ok "Active scrcpy process includes '--no-audio' guard."
  fi
else
  ok "No scrcpy process currently running."
fi

HAS_OBS=0
HAS_PDC=0
HAS_PICO_CONNECT=0
echo "$HOST_PROCS" | grep -qiE '[O]BS\.app|[o]bs-studio|/obs($| )' && HAS_OBS=1 || true
echo "$HOST_PROCS" | grep -qiE 'PICO Developer Center|picodevelopercenter' && HAS_PDC=1 || true
echo "$HOST_PROCS" | grep -qiE 'PICO Connect|ps_server' && HAS_PICO_CONNECT=1 || true

if [[ "$HAS_OBS" -eq 1 ]]; then
  echo "[INFO] OBS Studio is running. When sharing the OBS projector in a meeting (Lark/Zoom/Meet):"
  echo "       1) Mute the HTTP-FLV ffmpeg_source inside OBS Audio Mixer to prevent mic echo loops."
  echo "       2) Uncheck 'Share Audio' in the meeting window-share dialog."
fi

if [[ "$HAS_PDC" -eq 1 && "$HAS_PICO_CONNECT" -eq 1 ]]; then
  warn "Both PICO Developer Center (PDC) and PICO Connect are running on host; their streaming/cast handles conflict (ps_server mutex)."
else
  ok "No host-side PDC vs PICO Connect concurrent conflict detected."
fi

if [[ "$LOCAL_ONLY" -eq 0 ]]; then
  echo ""
  echo "=== Headset Audio Routing & USB-C Hijack Check ==="
  if ! command -v adb >/dev/null 2>&1; then
    warn "adb not found in PATH; skipping headset audio inspection."
  elif ! adb "${ADB_ARGS[@]}" get-state >/dev/null 2>&1; then
    warn "No ADB headset connected; run with headset attached or pass --local-only."
  else
    AUDIO_DUMP="$(adb "${ADB_ARGS[@]}" shell 'dumpsys audio 2>/dev/null' | tr -d '\r' || true)"
    STREAM_MUSIC="$(printf '%s\n' "$AUDIO_DUMP" | awk '/^- STREAM_MUSIC:/{f=1} f{print; if(/Volume Group:/){f=0}}')"
    echo "$STREAM_MUSIC"

    if echo "$STREAM_MUSIC" | grep -qiE 'AUDIO_DEVICE_OUT_USB|usb_headset|usb_device'; then
      warn "STREAM_MUSIC is routed to a USB audio device (possible DualSense USB-C OTG audio hijack!). Re-select headset speakers in Settings -> Sound or disable USB audio routing."
    else
      ok "STREAM_MUSIC is not hijacked by USB audio."
    fi

    if echo "$STREAM_MUSIC" | grep -qiE 'REMOTE_SUBMIX|remote_submix'; then
      warn "REMOTE_SUBMIX detected on STREAM_MUSIC (often caused by scrcpy without --no-audio or an active cast session)."
    else
      ok "No REMOTE_SUBMIX audio capture hijack detected."
    fi

    if echo "$AUDIO_DUMP" | grep -qiE 'DualSense|Wireless Controller|054c'; then
      warn "Sony DualSense / Wireless Controller audio endpoint present in dumpsys audio. Verify playback still routes to built-in speakers."
    fi

    HEADSET_PROCS="$(adb "${ADB_ARGS[@]}" shell 'ps -A -o pid,name 2>/dev/null' | tr -d '\r' || true)"
    if echo "$HEADSET_PROCS" | grep -qE 'ps_server|picostreamassistant'; then
      echo "[INFO] Headset PICO Connect (ps_server) is active. Do NOT launch PDC cast takeover concurrently."
    fi
  fi
fi

echo ""
if [[ "$WARNINGS" -gt 0 ]]; then
  echo "Audio doctor completed with ${WARNINGS} warning(s)."
else
  echo "Audio doctor completed cleanly (0 warnings)."
fi
