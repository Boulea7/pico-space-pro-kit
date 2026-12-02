#!/usr/bin/env bash
set -euo pipefail

# Zero-leak audit for public repository commits:
# Checks tracked and untracked (non-ignored) files for device serials, private/Tailscale IPs,
# private keys, API tokens, or hardcoded personal SSH public keys.
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

FAIL=0
check_pattern() {
  local label="$1"
  local pattern="$2"
  local matches
  matches="$(git ls-files --cached --others --exclude-standard -z | xargs -0 grep -nE -I "$pattern" 2>/dev/null || true)"
  # Exclude the audit script itself where regex definitions live
  matches="$(echo "$matches" | grep -v '^scripts/zero-leak-audit\.sh:' || true)"
  if [[ -n "$matches" ]]; then
    echo "[AUDIT FAIL] $label:" >&2
    echo "$matches" >&2
    FAIL=1
  fi
}

check_pattern "PICO Space Pro serial number" 'PB3110[A-Z0-9]{6,}'
check_pattern "Tailscale CGNAT IP (100.64.0.0/10)" '\b100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\.[0-9]{1,3}\.[0-9]{1,3}\b'
check_pattern "RFC1918 private IPv4" '\b(192\.168\.[0-9]{1,3}\.[0-9]{1,3}|10\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}|172\.(1[6-9]|2[0-9]|3[01])\.[0-9]{1,3}\.[0-9]{1,3})\b'
check_pattern "Tokens or API keys" '(ghp_|gho_|github_pat_|tskey-|sk-[A-Za-z0-9]{16,})'
check_pattern "Private or SSH key material" 'BEGIN (RSA |OPENSSH |EC |DSA )?PRIVATE KEY|ssh-(ed25519|rsa) AAAA'

if [[ "$FAIL" -ne 0 ]]; then
  exit 1
fi
echo "Zero-leak audit passed."
