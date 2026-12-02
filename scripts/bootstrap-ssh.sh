#!/usr/bin/env bash
set -euo pipefail

# Cross-compile and deploy rootless arm64 SSH server (spacepro-sshd) to PICO Space Pro.
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REMOTE_DIR="/data/local/tmp/.spacepro-ssh"
REMOTE_BIN="/data/local/tmp/spacepro-sshd"
PORT="${SPACEPRO_SSH_PORT:-2222}"
LOCAL_PORT="${SPACEPRO_LOCAL_PORT:-$PORT}"

ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

command -v adb >/dev/null 2>&1 || { echo "adb not found in PATH" >&2; exit 1; }
command -v go >/dev/null 2>&1 || { echo "go not found in PATH" >&2; exit 1; }

adb "${ADB_ARGS[@]}" get-state >/dev/null

# Ensure build directory exists outside git-ignored output
mkdir -p "$ROOT_DIR/bin"
echo "[1/5] Cross-compiling spacepro-sshd (linux/arm64, static Go)..."
(
  cd "$ROOT_DIR"
  GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$ROOT_DIR/bin/spacepro-sshd-arm64" ./cmd/spacepro-sshd
)

echo "[2/5] Preparing SSH public keys..."
TMP_AUTH="$(mktemp)"
trap 'rm -f "$TMP_AUTH"' EXIT
KEY_COUNT=0
for pub in "$HOME/.ssh/"*.pub; do
  [[ -f "$pub" ]] || continue
  cat "$pub" >> "$TMP_AUTH"
  printf '\n' >> "$TMP_AUTH"
  KEY_COUNT=$((KEY_COUNT + 1))
done
if [[ "$KEY_COUNT" -eq 0 ]]; then
  echo "No *.pub keys found under ~/.ssh; run ssh-keygen -t ed25519 first." >&2
  exit 1
fi

echo "[3/5] Pushing binary and authorized_keys to $REMOTE_DIR..."
adb "${ADB_ARGS[@]}" shell "mkdir -p '$REMOTE_DIR' && chmod 700 '$REMOTE_DIR'"
adb "${ADB_ARGS[@]}" push "$ROOT_DIR/bin/spacepro-sshd-arm64" "$REMOTE_BIN" >/dev/null
adb "${ADB_ARGS[@]}" push "$TMP_AUTH" "$REMOTE_DIR/authorized_keys" >/dev/null
adb "${ADB_ARGS[@]}" shell "chmod 755 '$REMOTE_BIN' && chmod 600 '$REMOTE_DIR/authorized_keys'"

echo "[4/5] Starting spacepro-sshd on 0.0.0.0:$PORT and forwarding tcp:$LOCAL_PORT..."
adb "${ADB_ARGS[@]}" shell "
  if [ -f '$REMOTE_DIR/sshd.pid' ]; then
    old_pid=\$(cat '$REMOTE_DIR/sshd.pid' 2>/dev/null || true)
    [ -n \"\$old_pid\" ] && kill \"\$old_pid\" >/dev/null 2>&1 || true
    rm -f '$REMOTE_DIR/sshd.pid'
  fi
  nohup '$REMOTE_BIN' -listen 0.0.0.0:$PORT -host-key '$REMOTE_DIR/ssh_host_ed25519_key' -authorized-keys '$REMOTE_DIR/authorized_keys' </dev/null >'$REMOTE_DIR/sshd.log' 2>&1 &
  echo \$! > '$REMOTE_DIR/sshd.pid'
"
sleep 1
adb "${ADB_ARGS[@]}" forward "tcp:$LOCAL_PORT" "tcp:$PORT" >/dev/null

echo "[5/5] Verifying live SSH login..."
IDENTITY_FLAG=()
if [[ -n "${SSH_IDENTITY_FILE:-}" && -f "${SSH_IDENTITY_FILE}" ]]; then
  IDENTITY_FLAG=(-i "$SSH_IDENTITY_FILE")
else
  for priv in "$HOME/.ssh/id_ed25519" "$HOME/.ssh/id_ecdsa" "$HOME/.ssh/id_rsa"; do
    if [[ -f "$priv" ]]; then
      IDENTITY_FLAG=(-i "$priv")
      break
    fi
  done
  if [[ ${#IDENTITY_FLAG[@]} -eq 0 ]]; then
    for pub in "$HOME/.ssh/"*.pub; do
      [[ -f "$pub" ]] || continue
      cand="${pub%.pub}"
      if [[ -f "$cand" ]]; then
        IDENTITY_FLAG=(-i "$cand")
        break
      fi
    done
  fi
fi
ssh "${IDENTITY_FLAG[@]}" -p "$LOCAL_PORT" -o StrictHostKeyChecking=accept-new -o BatchMode=yes -o ConnectTimeout=5 shell@127.0.0.1 'uname -a && id && echo "SSH_READY"'

cat <<EOF

Add to ~/.ssh/config if you want a permanent alias:
Host spacepro
  HostName 127.0.0.1
  Port $LOCAL_PORT
  User shell
  StrictHostKeyChecking accept-new
EOF
