#!/usr/bin/env bash
set -euo pipefail

# Cross-compile tailscale/tailcat for linux/arm64 and run P2P WireGuard SSH + SFTP
# on PICO Space Pro without requiring root or a central Tailscale control plane.
REMOTE_BIN="/data/local/tmp/tailcat"
AUTH_KEYS="/data/local/tmp/.spacepro-ssh/authorized_keys"
LOCAL_BIN="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/bin/tailcat-linux-arm64"

ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

command -v adb >/dev/null 2>&1 || { echo "adb not found" >&2; exit 1; }
command -v go >/dev/null 2>&1 || { echo "go not found" >&2; exit 1; }

adb "${ADB_ARGS[@]}" get-state >/dev/null
mkdir -p "$(dirname "$LOCAL_BIN")"

echo "[1/4] Building tailcat (github.com/tailscale/tailcat) for linux/arm64..."
BUILD_DIR="$(mktemp -d)"
trap 'rm -rf "$BUILD_DIR"' EXIT
(
  cd "$BUILD_DIR"
  git clone --depth 1 https://github.com/tailscale/tailcat.git >/dev/null 2>&1
  cd tailcat
  GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$LOCAL_BIN" ./cmd/tailcat
)

echo "[2/4] Pushing tailcat to $REMOTE_BIN..."
adb "${ADB_ARGS[@]}" push "$LOCAL_BIN" "$REMOTE_BIN" >/dev/null
adb "${ADB_ARGS[@]}" shell "chmod 755 '$REMOTE_BIN'"

echo "[3/4] Checking authorized_keys..."
if ! adb "${ADB_ARGS[@]}" shell "test -s '$AUTH_KEYS'"; then
  TMP_AUTH="$(mktemp)"
  for pub in "$HOME/.ssh/"*.pub; do
    [[ -f "$pub" ]] || continue
    cat "$pub" >> "$TMP_AUTH"
    printf '\n' >> "$TMP_AUTH"
  done
  adb "${ADB_ARGS[@]}" shell "mkdir -p /data/local/tmp/.spacepro-ssh && chmod 700 /data/local/tmp/.spacepro-ssh"
  adb "${ADB_ARGS[@]}" push "$TMP_AUTH" "$AUTH_KEYS" >/dev/null
  adb "${ADB_ARGS[@]}" shell "chmod 600 '$AUTH_KEYS'"
  rm -f "$TMP_AUTH"
fi

echo "[4/4] Starting tailcat SSH+SFTP server in background on device..."
adb "${ADB_ARGS[@]}" shell "
  mkdir -p /data/local/tmp/.spacepro-ssh && chmod 700 /data/local/tmp/.spacepro-ssh
  if [ ! -f /data/local/tmp/.spacepro-ssh/tailcat.private.json ]; then
    '$REMOTE_BIN' genkey --key=/data/local/tmp/.spacepro-ssh/tailcat.private.json >/dev/null 2>&1 || true
  fi
  if [ -f /data/local/tmp/.spacepro-ssh/tailcat.pid ]; then
    old_pid=\$(cat /data/local/tmp/.spacepro-ssh/tailcat.pid 2>/dev/null || true)
    [ -n \"\$old_pid\" ] && kill \"\$old_pid\" >/dev/null 2>&1 || true
    rm -f /data/local/tmp/.spacepro-ssh/tailcat.pid
  fi
  HOME=/data/local/tmp/.spacepro-ssh XDG_CONFIG_HOME=/data/local/tmp/.spacepro-ssh \
    TAILCAT_ADDR_FILE=/data/local/tmp/.spacepro-ssh/tailcat.addr \
    nohup '$REMOTE_BIN' serve --key=/data/local/tmp/.spacepro-ssh/tailcat.private.json --ssh-authorized-keys '$AUTH_KEYS' --files /data/local/tmp:ro ssh,files,2222 </dev/null >/data/local/tmp/.spacepro-ssh/tailcat.log 2>&1 &
  echo \$! > /data/local/tmp/.spacepro-ssh/tailcat.pid
"
sleep 3
adb "${ADB_ARGS[@]}" shell "cat /data/local/tmp/.spacepro-ssh/tailcat.addr 2>/dev/null || true; head -n 20 /data/local/tmp/.spacepro-ssh/tailcat.log"
