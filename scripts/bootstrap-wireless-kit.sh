#!/usr/bin/env bash
set -euo pipefail

# Configure untethered Wi-Fi workflows for PICO Space Pro:
#   1. Inspect wireless interface (wlan0) IPv4 on the connected ADB target
#   2. Optionally enable TCP ADB (port 5555) and connect over LAN Wi-Fi
#   3. Bootstrap rootless spacepro-sshd (:2222) and WireGuard P2P tailcat
#   4. Optionally connect pico-cli over Wi-Fi and sync a sanitized FlClash YAML profile
#
# Usage:
#   ./scripts/bootstrap-wireless-kit.sh [options]
#
# Options:
#   --port <port>              Wireless ADB TCP port (default: 5555)
#   --skip-tcpip               Keep current ADB transport without calling `adb tcpip`
#   --save-tailcat-peer <path> Save peer tailcat address (default: ~/.config/tailcat/peers/spacepro.addr if dir exists)
#   --flclash-profile <path>   Push an already-sanitized FlClash YAML profile to /sdcard/Download/FlClash-Sync/
#   -h, --help                 Show this help

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

TCP_PORT="${SPACEPRO_ADB_TCP_PORT:-5555}"
SKIP_TCPIP=0
SAVE_PEER="${SPACEPRO_TAILCAT_PEER_FILE:-}"
FLCLASH_PROFILE=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --port)
      TCP_PORT="${2:?missing port}"
      shift 2
      ;;
    --skip-tcpip)
      SKIP_TCPIP=1
      shift
      ;;
    --save-tailcat-peer)
      SAVE_PEER="${2:?missing path}"
      shift 2
      ;;
    --flclash-profile)
      FLCLASH_PROFILE="${2:?missing yaml path}"
      shift 2
      ;;
    -h|--help)
      sed -n '3,20p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      exit 1
      ;;
  esac
done

command -v adb >/dev/null 2>&1 || { echo "adb not found in PATH" >&2; exit 1; }

echo "[1/5] Checking connected ADB device..."
adb "${ADB_ARGS[@]}" get-state >/dev/null

WLAN_IP="$(adb "${ADB_ARGS[@]}" shell "ip -4 -o addr show wlan0 2>/dev/null | awk '{split(\$4,a,\"/\"); print a[1]; exit}'" | tr -d '\r' || true)"
WIFI_INFO="$(adb "${ADB_ARGS[@]}" shell "cmd wifi status 2>/dev/null | grep -E 'Wifi is|Frequency:|Link speed:' | head -n 5" | tr -d '\r' || true)"

if [[ -z "$WLAN_IP" ]]; then
  echo "Headset wlan0 has no IPv4 address. Connect Space Pro to 5GHz/6GHz Wi-Fi first." >&2
  exit 1
fi
echo "Headset wlan0 IPv4: $WLAN_IP"
[[ -n "$WIFI_INFO" ]] && echo "$WIFI_INFO"

WIRELESS_TARGET="$WLAN_IP:$TCP_PORT"
ACTIVE_SERIAL="${ADB_SERIAL:-}"

if [[ "$SKIP_TCPIP" -eq 0 ]]; then
  if [[ "$ACTIVE_SERIAL" == *:* ]]; then
    echo "[2/5] Already connected over TCP ($ACTIVE_SERIAL); skipping adb tcpip."
  else
    echo "[2/5] Enabling TCP ADB on headset port $TCP_PORT..."
    adb "${ADB_ARGS[@]}" tcpip "$TCP_PORT" >/dev/null
    sleep 2
    if adb connect "$WIRELESS_TARGET" >/dev/null 2>&1; then
      echo "Wireless ADB connected: $WIRELESS_TARGET"
      ACTIVE_SERIAL="$WIRELESS_TARGET"
    else
      echo "Note: adb connect $WIRELESS_TARGET was blocked or unreachable from this shell; continuing on existing transport."
    fi
  fi
else
  echo "[2/5] Skipping adb tcpip as requested."
fi

if [[ -n "$ACTIVE_SERIAL" ]]; then
  export ADB_SERIAL="$ACTIVE_SERIAL"
fi

echo "[3/5] Bootstrapping rootless spacepro-sshd (:2222) and WireGuard tailcat..."
"$ROOT_DIR/scripts/bootstrap-ssh.sh"
"$ROOT_DIR/scripts/bootstrap-tailcat.sh"

TAILCAT_ADDR="$(adb ${ADB_SERIAL:+-s "$ADB_SERIAL"} shell "cat /data/local/tmp/.spacepro-ssh/tailcat.addr 2>/dev/null || true" | tr -d '\r')"
if [[ -z "$SAVE_PEER" && -d "$HOME/.config/tailcat/peers" ]]; then
  SAVE_PEER="$HOME/.config/tailcat/peers/spacepro.addr"
fi
if [[ -n "$TAILCAT_ADDR" && -n "$SAVE_PEER" ]]; then
  mkdir -p "$(dirname "$SAVE_PEER")"
  printf '%s\n' "$TAILCAT_ADDR" > "$SAVE_PEER"
  chmod 600 "$SAVE_PEER"
  echo "Saved tailcat peer address to $SAVE_PEER"
fi

echo "[4/5] Checking pico-cli wireless target..."
if command -v pico-cli >/dev/null 2>&1; then
  pico-cli device connect "$WIRELESS_TARGET" >/dev/null 2>&1 || true
  pico-cli device list || true
else
  echo "pico-cli not installed; skipping pico-cli device connect."
fi

echo "[5/5] Optional FlClash profile sync..."
if [[ -n "$FLCLASH_PROFILE" ]]; then
  [[ -f "$FLCLASH_PROFILE" ]] || { echo "FlClash profile not found: $FLCLASH_PROFILE" >&2; exit 1; }
  if grep -qE '/Users/|/home/|C:\\Users\\' "$FLCLASH_PROFILE"; then
    echo "Refusing to push $FLCLASH_PROFILE: contains desktop filesystem paths (must be self-contained for Android)." >&2
    exit 1
  fi
  REMOTE_SYNC_DIR="/sdcard/Download/FlClash-Sync"
  BASENAME="$(basename "$FLCLASH_PROFILE")"
  adb ${ADB_SERIAL:+-s "$ADB_SERIAL"} shell "mkdir -p '$REMOTE_SYNC_DIR'"
  adb ${ADB_SERIAL:+-s "$ADB_SERIAL"} push "$FLCLASH_PROFILE" "$REMOTE_SYNC_DIR/$BASENAME" >/dev/null
  echo "Pushed sanitized profile to $REMOTE_SYNC_DIR/$BASENAME (import/reload inside FlClash on headset)."
else
  echo "No --flclash-profile supplied; skipping YAML sync."
fi

cat <<EOF

=== Wireless Control Ready ===
LAN Wi-Fi IP          : $WLAN_IP
Wireless ADB target   : $WIRELESS_TARGET   (run: adb connect $WIRELESS_TARGET)
Direct LAN SSH        : ssh -p ${SPACEPRO_SSH_PORT:-2222} shell@$WLAN_IP
WireGuard tailcat     : ${TAILCAT_ADDR:-check /data/local/tmp/.spacepro-ssh/tailcat.addr}
Wireless 4K HTTP-FLV  : http://$WLAN_IP:3342/test.flv?abr_pts=-800  (after POST /api/cast_initiative)
EOF
