#!/usr/bin/env bash
set -euo pipefail

# PICO Space Pro Turnkey One-Click Bootstrapper (Interactive & --yes Modes)
#
# Guides a zero-technical-background user or an AI coding agent end-to-end.
# The numbered overview below matches the runtime banners and the final summary
# labels: build is "Stage 0"; the seven runtime stages are "Step 1/7".."Step 7/7",
# and the opt-in Wear Guard runs at Step 5/7 (between Audio Guard and Tunnels).
#   Stage 0. Host prerequisites check & build of bin/spacepro + bin/spacepro-sshd-arm64
#   Step 1/7. ADB connectivity check (with plain-language Developer Mode guide if missing)
#   Step 2/7. Android 16 Phantom Process Killer fix (max_phantom_processes=2147483647)
#   Step 3/7. Wireless parity: adb tcpip 5555 + spacepro-sshd (:2222) + tailcat loopback bridge
#   Step 4/7. macOS CoreAudio Mic Guard (spacepro mac audio-guard — fixes S60/USB mic mute/hijack)
#   Step 5/7. OPT-IN (--with-wear-guard): macOS wear-linked KeepAwake + Apple Watch/1Password
#      baseline (`mac watch-check`) and transport-durable pinned-serial `mac keepawake install`
#   Step 6/7. UsbFfs-safe wireless reverse tunnels (3333,8081,18660,18662,19514,9477,9488,9499)
#   Step 7/7. Auto-detection of all 7 sibling ecosystem apps (repos, local ports, headset APKs)
#
# Usage:
#   ./scripts/one-click-setup.sh [options]
#
# Options:
#   -y, --yes, --confirm         Non-interactive mode: auto-approve all safe setup mutations
#       --dry-run                Preview every planned action without mutating host or headset
#   -s, --device <serial>        Explicit ADB device serial or host:port (fallback: ADB_SERIAL)
#       --tunnel-mode <mode>     Reverse tunnel transport: adb (default, 127.0.0.1:15555 TCP) or ssh-r
#       --ports <csv>            Override companion reverse ports (default: 3333,8081,18660,18662,19514,9477,9488,9499)
#       --prefer-mic <name>      Preferred macOS physical mic substring (e.g. "BOYA", "S60", "Shure", "Yeti")
#       --repos-root <dir>       Extra parent directory to scan for sibling companion repositories
#       --skip-build             Skip rebuilding bin/spacepro and bin/spacepro-sshd-arm64
#       --skip-wireless          Skip adb tcpip / spacepro-sshd / tailcat wireless bridge setup
#       --skip-audio-guard       Skip macOS CoreAudio mic guard setup
#       --with-wear-guard        Also run read-only `mac watch-check` and install the wear-guard
#                                LaunchAgent (default: skip; the install is confirm-gated and the
#                                live wear/Watch acceptance needs the user present)
#       --skip-tunnels           Skip setting up the 8 companion reverse tunnels
#       --no-color               Disable ANSI colors (also honors NO_COLOR)
#   -h, --help                   Show this help message

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SPACEPRO_BIN="$ROOT_DIR/bin/spacepro"
DEFAULT_PORTS="3333,8081,18660,18662,19514,9477,9488,9499"
DEFAULT_WIRELESS_TARGET="127.0.0.1:15555"
PHANTOM_LIMIT="2147483647"

AUTO_YES=0
DRY_RUN=0
DEVICE_SERIAL="${ADB_SERIAL:-}"
TUNNEL_MODE="adb"
REVERSE_PORTS="$DEFAULT_PORTS"
PREFER_MIC=""
REPOS_ROOT=""
SKIP_BUILD=0
SKIP_WIRELESS=0
SKIP_AUDIO_GUARD=0
WITH_WEAR_GUARD=0
SKIP_TUNNELS=0
NO_COLOR_FLAG=0

if [[ -n "${NO_COLOR:-}" || ! -t 1 ]]; then
  NO_COLOR_FLAG=1
fi

while [[ $# -gt 0 ]]; do
  case "$1" in
    -y|--yes|--confirm)
      AUTO_YES=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    -s|--device)
      DEVICE_SERIAL="${2:?missing value for $1}"
      shift 2
      ;;
    --tunnel-mode)
      TUNNEL_MODE="${2:?missing value for --tunnel-mode}"
      shift 2
      ;;
    --ports)
      REVERSE_PORTS="${2:?missing value for --ports}"
      shift 2
      ;;
    --prefer-mic)
      PREFER_MIC="${2:?missing value for --prefer-mic}"
      shift 2
      ;;
    --repos-root)
      REPOS_ROOT="${2:?missing value for --repos-root}"
      shift 2
      ;;
    --skip-build)
      SKIP_BUILD=1
      shift
      ;;
    --skip-wireless)
      SKIP_WIRELESS=1
      shift
      ;;
    --skip-audio-guard)
      SKIP_AUDIO_GUARD=1
      shift
      ;;
    --with-wear-guard)
      WITH_WEAR_GUARD=1
      shift
      ;;
    --skip-tunnels)
      SKIP_TUNNELS=1
      shift
      ;;
    --no-color)
      NO_COLOR_FLAG=1
      shift
      ;;
    -h|--help)
      sed -n '/^# PICO Space Pro Turnkey/,/^#   -h, --help/p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "Unknown option: $1 (run with --help for usage)" >&2
      exit 2
      ;;
  esac
done

case "$TUNNEL_MODE" in
  adb|ssh-r) ;;
  *)
    echo "Invalid --tunnel-mode '$TUNNEL_MODE' (expected: adb or ssh-r)." >&2
    exit 2
    ;;
esac

if [[ "$NO_COLOR_FLAG" -eq 0 ]]; then
  C_RESET=$'\033[0m'
  C_BOLD=$'\033[1m'
  C_CYAN=$'\033[36m'
  C_GREEN=$'\033[32m'
  C_YELLOW=$'\033[33m'
  C_RED=$'\033[31m'
  C_DIM=$'\033[2m'
else
  C_RESET=""
  C_BOLD=""
  C_CYAN=""
  C_GREEN=""
  C_YELLOW=""
  C_RED=""
  C_DIM=""
fi

HOST_OS="$(uname -s)"
HAS_TTY=0
if [[ -t 0 && -t 1 ]]; then
  HAS_TTY=1
fi

STEP_SUMMARY=()
record_step() {
  STEP_SUMMARY+=("$1|$2|$3")
}

banner() {
  printf '\n%s============================================================%s\n' "$C_CYAN" "$C_RESET"
  printf '%s%s%s\n' "$C_BOLD" "$1" "$C_RESET"
  printf '%s============================================================%s\n' "$C_CYAN" "$C_RESET"
}

info()  { printf '%s[INFO]%s %s\n' "$C_CYAN" "$C_RESET" "$*"; }
ok()    { printf '%s[ OK ]%s %s\n' "$C_GREEN" "$C_RESET" "$*"; }
warn()  { printf '%s[WARN]%s %s\n' "$C_YELLOW" "$C_RESET" "$*"; }
err()   { printf '%s[FAIL]%s %s\n' "$C_RED" "$C_RESET" "$*" >&2; }

confirm_action() {
  local prompt="$1"
  if [[ "$DRY_RUN" -eq 1 ]]; then
    info "[dry-run] Would execute: $prompt"
    return 0
  fi
  if [[ "$AUTO_YES" -eq 1 ]]; then
    info "[auto-yes] $prompt"
    return 0
  fi
  if [[ "$HAS_TTY" -eq 0 ]]; then
    warn "Non-interactive stdin detected without --yes; skipping: $prompt"
    warn "Re-run with --yes to approve automatically."
    return 1
  fi
  local reply=""
  printf '%s[CONFIRM]%s %s [Y/n]: ' "$C_BOLD" "$C_RESET" "$prompt"
  read -r reply || true
  case "$reply" in
    ""|[Yy]|[Yy][Ee][Ss]) return 0 ;;
    *) return 1 ;;
  esac
}

mask_serial() {
  local s="$1"
  if [[ "$s" == *:* ]]; then
    printf '%s' "$s"
  elif [[ "${#s}" -gt 6 ]]; then
    printf '%s***%s (USB)' "${s:0:4}" "${s: -2}"
  else
    printf 'usb-device'
  fi
}

print_dev_mode_guide() {
  cat <<'EOF'

  [新手引导 / Zero-Tech Headset Developer Mode Guide]
  1. 戴上 PICO Space Pro，打开「设置 → 通用 → 关于本机」
     (Settings → General → About)
  2. 连续点击「软件版本号」7 次，直到提示「已处于开发者模式」
     (Tap Software Version 7 times until Developer Mode is enabled)
  3. 返回「设置 → 通用 → 开发者选项」，打开「USB 调试」
     (Developer Options → toggle ON USB Debugging)
  4. 用「全功能 USB-C 数据线」把计算单元连到电脑，在头显弹窗勾选
     「一律允许使用这台计算机进行调试」并点击允许。
     (Use a full-featured USB-C data cable, NOT a charge-only cable, and tap Allow)

EOF
}

check_local_port_listening() {
  local port="$1"
  if command -v lsof >/dev/null 2>&1; then
    lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1
    return $?
  fi
  if command -v nc >/dev/null 2>&1; then
    nc -z -w 1 127.0.0.1 "$port" >/dev/null 2>&1
    return $?
  fi
  if command -v python3 >/dev/null 2>&1; then
    python3 -c "import socket,sys; s=socket.socket(); s.settimeout(0.5); sys.exit(0 if s.connect_ex(('127.0.0.1', int(sys.argv[1])))==0 else 1)" "$port" >/dev/null 2>&1
    return $?
  fi
  return 1
}

find_sibling_repo() {
  local name="$1"
  local candidates=()
  if [[ -n "$REPOS_ROOT" ]]; then
    candidates+=("$REPOS_ROOT/$name")
  fi
  candidates+=(
    "$ROOT_DIR/../$name"
    "$HOME/$name"
    "$HOME/Developer/Personal/$name"
    "$HOME/Developer/$name"
    "$HOME/Projects/$name"
    "$HOME/src/$name"
    "$HOME/code/$name"
  )
  local c=""
  for c in "${candidates[@]}"; do
    if [[ -d "$c/.git" || -f "$c/Makefile" || -f "$c/package.json" || -d "$c/android" ]]; then
      (cd "$c" && pwd)
      return 0
    fi
  done
  return 1
}

spacepro_supports_bridge() {
  [[ -x "$SPACEPRO_BIN" ]] || return 1
  "$SPACEPRO_BIN" wireless bridge-install --help >/dev/null 2>&1 &&
    "$SPACEPRO_BIN" mac audio-guard --help >/dev/null 2>&1
}

# ==============================================================================
# Stage 0: Host Prerequisites & spacepro Super-CLI Build
# ==============================================================================
banner "PICO Space Pro One-Click Setup ($( [[ "$DRY_RUN" -eq 1 ]] && echo 'DRY-RUN' || ( [[ "$AUTO_YES" -eq 1 ]] && echo 'NON-INTERACTIVE --yes' || echo 'INTERACTIVE' ) ))"

info "Host OS: $HOST_OS | Kit Dir: $ROOT_DIR"

MISSING_REQUIRED=()
for bin in adb ssh; do
  if command -v "$bin" >/dev/null 2>&1; then
    ok "Found required tool: $bin ($(command -v "$bin"))"
  else
    err "Missing required tool: $bin"
    MISSING_REQUIRED+=("$bin")
  fi
done

HAS_GO=0
HAS_TAILCAT=0
HAS_SWIFTC=0
HAS_PICOCLI=0
command -v go >/dev/null 2>&1 && HAS_GO=1 && ok "Found Go: $(go version | awk '{print $3}')" || warn "Go not found (needed only if building bin/spacepro from source)."
command -v tailcat >/dev/null 2>&1 && HAS_TAILCAT=1 && ok "Found tailcat: $(command -v tailcat)" || warn "tailcat not found (recommended for macOS Local-Network-proof wireless bridge)."
if [[ "$HOST_OS" == "Darwin" ]]; then
  command -v swiftc >/dev/null 2>&1 && HAS_SWIFTC=1 && ok "Found swiftc (for zero-polling CoreAudio mic guard)." || warn "swiftc not found; run 'xcode-select --install' to compile macOS CoreAudio mic guard."
fi
command -v pico-cli >/dev/null 2>&1 && HAS_PICOCLI=1 && ok "Found @picoxr/pico-cli." || info "Optional: install official CLI via 'npm install -g @picoxr/pico-cli'."

if [[ "${#MISSING_REQUIRED[@]}" -gt 0 ]]; then
  echo ""
  err "Missing required prerequisites: ${MISSING_REQUIRED[*]}"
  if [[ "$HOST_OS" == "Darwin" ]]; then
    echo "  Install on macOS: brew install android-platform-tools"
  else
    echo "  Install on Debian/Ubuntu: sudo apt-get install -y adb openssh-client"
  fi
  if [[ "$DRY_RUN" -eq 0 ]]; then
    exit 3
  fi
fi

if [[ "$SKIP_BUILD" -eq 0 ]]; then
  if spacepro_supports_bridge && [[ -x "$ROOT_DIR/bin/spacepro-sshd-arm64" ]]; then
    ok "bin/spacepro and bin/spacepro-sshd-arm64 are already up to date."
    record_step "0. Build CLI" "OK" "bin/spacepro + bin/spacepro-sshd-arm64 ready"
  elif [[ "$HAS_GO" -eq 1 ]]; then
    if [[ "$DRY_RUN" -eq 1 ]]; then
      info "[dry-run] Would run: make -C '$ROOT_DIR' build"
      record_step "0. Build CLI" "PLANNED" "make build (bin/spacepro + spacepro-sshd-arm64)"
    else
      info "Building host bin/spacepro and arm64 bin/spacepro-sshd-arm64..."
      make -C "$ROOT_DIR" build
      ok "Built bin/spacepro and bin/spacepro-sshd-arm64."
      record_step "0. Build CLI" "OK" "Built fresh bin/spacepro + spacepro-sshd-arm64"
    fi
  else
    warn "Skipping CLI build because 'go' is unavailable."
    record_step "0. Build CLI" "WARN" "go missing; falling back to direct adb/script commands"
  fi
else
  info "Skipping CLI build (--skip-build)."
  record_step "0. Build CLI" "SKIP" "--skip-build"
fi

# ==============================================================================
# Stage 1: ADB Connectivity Check & Transport Selection
# ==============================================================================
banner "Step 1/7 — ADB Device Detection (USB & Wireless)"

USB_SERIAL=""
WIRELESS_SERIAL=""
ACTIVE_SERIAL=""
HEADSET_CONNECTED=0

detect_adb_devices() {
  USB_SERIAL=""
  WIRELESS_SERIAL=""
  ACTIVE_SERIAL=""
  HEADSET_CONNECTED=0

  command -v adb >/dev/null 2>&1 || return 1

  # Quietly try reconnecting loopback wireless bridge if port 15555 is already up.
  if check_local_port_listening 15555; then
    adb connect "$DEFAULT_WIRELESS_TARGET" >/dev/null 2>&1 || true
  fi

  local line serial state
  while IFS= read -r line; do
    [[ -z "$line" || "$line" == List* || "$line" == \** ]] && continue
    serial="$(printf '%s\n' "$line" | awk '{print $1}')"
    state="$(printf '%s\n' "$line" | awk '{print $2}')"
    if [[ "$state" == "unauthorized" ]]; then
      warn "Detected unauthorized headset ($(mask_serial "$serial")) — look inside Space Pro and tap 'Always allow'!"
      continue
    fi
    [[ "$state" == "device" ]] || continue

    if [[ -n "$DEVICE_SERIAL" && "$serial" != "$DEVICE_SERIAL" ]]; then
      continue
    fi

    if [[ "$serial" == "$DEFAULT_WIRELESS_TARGET" ]]; then
      WIRELESS_SERIAL="$serial"
    elif [[ "$serial" == *:* ]]; then
      [[ -z "$WIRELESS_SERIAL" ]] && WIRELESS_SERIAL="$serial"
    else
      [[ -z "$USB_SERIAL" ]] && USB_SERIAL="$serial"
    fi
  done < <(adb devices -l 2>/dev/null || true)

  # Prefer wireless target for daily/reverse operations; keep USB_SERIAL for initial bootstrap.
  if [[ -n "$WIRELESS_SERIAL" ]]; then
    ACTIVE_SERIAL="$WIRELESS_SERIAL"
    HEADSET_CONNECTED=1
  elif [[ -n "$USB_SERIAL" ]]; then
    ACTIVE_SERIAL="$USB_SERIAL"
    HEADSET_CONNECTED=1
  fi
  return 0
}

detect_adb_devices || true

if [[ "$HEADSET_CONNECTED" -eq 0 ]]; then
  warn "No authorized PICO Space Pro detected via ADB."
  print_dev_mode_guide
  if [[ "$DRY_RUN" -eq 0 && "$AUTO_YES" -eq 0 && "$HAS_TTY" -eq 1 ]]; then
    printf '%sPlug in Space Pro via USB-C and press Enter to re-check (or type "s" to continue host-only checks): %s' "$C_BOLD" "$C_RESET"
    retry_choice=""
    read -r retry_choice || true
    if [[ "$retry_choice" != "s" && "$retry_choice" != "S" ]]; then
      detect_adb_devices || true
    fi
  fi
fi

if [[ "$HEADSET_CONNECTED" -eq 1 ]]; then
  MODEL="$(adb -s "$ACTIVE_SERIAL" shell getprop ro.product.model 2>/dev/null | tr -d '\r' || true)"
  ANDROID_VER="$(adb -s "$ACTIVE_SERIAL" shell getprop ro.build.version.release 2>/dev/null | tr -d '\r' || true)"
  ok "Headset online: model=${MODEL:-unknown} Android=${ANDROID_VER:-unknown} active=$(mask_serial "$ACTIVE_SERIAL")"
  if [[ -n "$USB_SERIAL" && -n "$WIRELESS_SERIAL" ]]; then
    ok "Both USB and wireless ($WIRELESS_SERIAL) transports active — will NEVER overwrite wireless tunnels with UsbFfs!"
  elif [[ -n "$USB_SERIAL" ]]; then
    info "USB transport detected ($(mask_serial "$USB_SERIAL")) — ready for 5-second wireless bootstrap."
  else
    ok "Pure untethered wireless transport active ($WIRELESS_SERIAL)."
  fi
  record_step "1. ADB Check" "OK" "${MODEL:-SpacePro} Android ${ANDROID_VER:-16}"
else
  warn "Proceeding with host-side checks only (no headset connected)."
  record_step "1. ADB Check" "WARN" "No authorized ADB headset detected"
fi

# ==============================================================================
# Stage 2: Android 16 Phantom Process Killer Fix
# ==============================================================================
banner "Step 2/7 — Android 16 Phantom Process Killer Fix"

if [[ "$HEADSET_CONNECTED" -eq 0 ]]; then
  warn "Skipped (no headset connected). Re-run once Space Pro is attached."
  record_step "2. Phantom Fix" "SKIP" "No headset connected"
else
  CUR_PHANTOM="$(adb -s "$ACTIVE_SERIAL" shell "device_config get activity_manager max_phantom_processes 2>/dev/null || true" | tr -d '\r')"
  CUR_MONITOR="$(adb -s "$ACTIVE_SERIAL" shell "settings get global settings_enable_monitor_phantom_procs 2>/dev/null || true" | tr -d '\r')"
  info "Current headset settings: max_phantom_processes=${CUR_PHANTOM:-unset}, monitor=${CUR_MONITOR:-unset}"

  if [[ "$CUR_PHANTOM" == "$PHANTOM_LIMIT" && "$CUR_MONITOR" == "false" ]]; then
    ok "Android 16 phantom process killer is already disabled ($PHANTOM_LIMIT)."
    record_step "2. Phantom Fix" "OK" "Already configured ($PHANTOM_LIMIT)"
  elif confirm_action "Disable Android 16 phantom process killer (max_phantom_processes=$PHANTOM_LIMIT) so sshd/tailcat stay alive"; then
    if [[ "$DRY_RUN" -eq 1 ]]; then
      if spacepro_supports_bridge; then
        "$SPACEPRO_BIN" -s "$ACTIVE_SERIAL" system phantom-fix --dry-run || true
      else
        info "[dry-run] adb -s $(mask_serial "$ACTIVE_SERIAL") shell device_config put activity_manager max_phantom_processes $PHANTOM_LIMIT"
      fi
      record_step "2. Phantom Fix" "PLANNED" "max_phantom_processes=$PHANTOM_LIMIT"
    else
      if spacepro_supports_bridge; then
        "$SPACEPRO_BIN" -s "$ACTIVE_SERIAL" system phantom-fix --confirm
      else
        adb -s "$ACTIVE_SERIAL" shell "device_config set_sync_disabled_for_tests persistent && device_config put activity_manager max_phantom_processes $PHANTOM_LIMIT && settings put global settings_enable_monitor_phantom_procs false"
      fi
      ok "Android 16 phantom process killer disabled."
      record_step "2. Phantom Fix" "OK" "Applied ($PHANTOM_LIMIT)"
    fi
  else
    warn "Skipped Android 16 phantom process fix by user choice."
    record_step "2. Phantom Fix" "SKIP" "Declined by user"
  fi
fi

# ==============================================================================
# Stage 3: Wireless Parity (adb tcpip 5555 + spacepro-sshd + tailcat Bridge)
# ==============================================================================
banner "Step 3/7 — Permanent Wireless Bridge (adb tcpip 5555 + spacepro-sshd + tailcat)"

if [[ "$SKIP_WIRELESS" -eq 1 ]]; then
  info "Skipping wireless bridge setup (--skip-wireless)."
  record_step "3. Wireless Bridge" "SKIP" "--skip-wireless"
elif [[ "$HEADSET_CONNECTED" -eq 0 ]]; then
  warn "No headset connected. Previewing host bridge status only."
  if spacepro_supports_bridge; then
    "$SPACEPRO_BIN" wireless bridge-install --dry-run || true
  fi
  record_step "3. Wireless Bridge" "SKIP" "No headset connected"
else
  # Inspect Wi-Fi band first to catch the 2.4 GHz stutter pitfall early.
  WIFI_FREQ="$(adb -s "$ACTIVE_SERIAL" shell "cmd wifi status 2>/dev/null | grep -m1 'Frequency:' | sed 's/.*Frequency: *//' | awk '{print \$1}'" | tr -d '\r' || true)"
  if [[ -n "$WIFI_FREQ" && "$WIFI_FREQ" =~ ^[0-9]+$ ]]; then
    if [[ "$WIFI_FREQ" -lt 4900 ]]; then
      warn "Headset Wi-Fi is on 2.4 GHz (${WIFI_FREQ} MHz)! Switch to 5 GHz (non-DFS ch 36-48 or 149-161) or 6 GHz for smooth wireless parity & casting."
    else
      ok "Headset Wi-Fi frequency: ${WIFI_FREQ} MHz (5/6 GHz band)."
    fi
  fi

  if [[ "$HAS_TAILCAT" -eq 1 ]] && spacepro_supports_bridge; then
    if confirm_action "Install tailcat loopback LaunchAgent (127.0.0.1:15555/12222/13342), 1Password-safe ~/.ssh/config.d/spacepro.conf, adb tcpip 5555, spacepro-sshd, and tailcat bridge"; then
      if [[ "$DRY_RUN" -eq 1 ]]; then
        "$SPACEPRO_BIN" wireless bridge-install --dry-run || true
        "$SPACEPRO_BIN" wireless up --tunnel-mode "$TUNNEL_MODE" --reverse-ports "$REVERSE_PORTS" --dry-run || true
        record_step "3. Wireless Bridge" "PLANNED" "bridge-install + wireless up (--tunnel-mode $TUNNEL_MODE)"
      else
        "$SPACEPRO_BIN" wireless bridge-install --confirm
        # Note: wireless up automatically picks USB for bootstrap and binds reverse tunnels ONLY on wireless TCP or ssh-r!
        "$SPACEPRO_BIN" wireless up --tunnel-mode "$TUNNEL_MODE" --reverse-ports "$REVERSE_PORTS" --confirm
        detect_adb_devices || true
        ok "Permanent tailcat + spacepro-sshd wireless bridge is active (safe to unplug USB-C!)."
        record_step "3. Wireless Bridge" "OK" "tailcat loopback + spacepro-sshd active"
      fi
    else
      warn "Skipped wireless bridge installation by user choice."
      record_step "3. Wireless Bridge" "SKIP" "Declined by user"
    fi
  else
    warn "tailcat or built bin/spacepro not available; offering LAN adb tcpip 5555 + spacepro-sshd fallback."
    if [[ "$HAS_TAILCAT" -eq 0 ]]; then
      echo "  Recommended: install tailcat to bypass macOS Local Network privacy blocks:"
      echo "    go install github.com/tailscale/tailcat/cmd/tailcat@latest"
    fi
    if confirm_action "Enable adb tcpip 5555 and bootstrap rootless spacepro-sshd (:2222) over LAN"; then
      if [[ "$DRY_RUN" -eq 1 ]]; then
        info "[dry-run] Would run: adb tcpip 5555 && ./scripts/bootstrap-ssh.sh"
        record_step "3. Wireless Bridge" "PLANNED" "LAN adb tcpip 5555 + spacepro-sshd fallback"
      else
        if [[ -n "$USB_SERIAL" ]]; then
          TCP_PROP="$(adb -s "$USB_SERIAL" shell getprop service.adb.tcp.port 2>/dev/null | tr -d '\r' || true)"
          if [[ "$TCP_PROP" != "5555" ]]; then
            adb -s "$USB_SERIAL" tcpip 5555 >/dev/null
            sleep 2
          fi
        fi
        ADB_SERIAL="$ACTIVE_SERIAL" "$ROOT_DIR/scripts/bootstrap-ssh.sh"
        WLAN_IP="$(adb -s "$ACTIVE_SERIAL" shell "ip -4 -o addr show wlan0 2>/dev/null | awk '{split(\$4,a,\"/\"); print a[1]; exit}'" | tr -d '\r' || true)"
        if [[ -n "$WLAN_IP" ]]; then
          adb connect "${WLAN_IP}:5555" >/dev/null 2>&1 || true
          detect_adb_devices || true
        fi
        ok "Fallback adb tcpip 5555 + spacepro-sshd complete."
        record_step "3. Wireless Bridge" "OK" "LAN tcpip 5555 + spacepro-sshd"
      fi
    else
      record_step "3. Wireless Bridge" "SKIP" "Declined by user"
    fi
  fi
fi

# ==============================================================================
# Stage 4: macOS CoreAudio Mic Guard (S60 / External USB Mic Fix)
# ==============================================================================
banner "Step 4/7 — macOS CoreAudio Mic Guard (PICO Connect S60/USB Mic Fix)"

if [[ "$SKIP_AUDIO_GUARD" -eq 1 ]]; then
  info "Skipping macOS CoreAudio mic guard (--skip-audio-guard)."
  record_step "4. Audio Guard" "SKIP" "--skip-audio-guard"
elif [[ "$HOST_OS" != "Darwin" ]]; then
  info "Non-macOS host ($HOST_OS): PICO Connect macOS CoreAudio mic guard is macOS-only — skipping cleanly."
  record_step "4. Audio Guard" "SKIP" "macOS-only"
elif ! spacepro_supports_bridge; then
  warn "bin/spacepro is not built yet; build via 'make build' then run 'bin/spacepro mac audio-guard install --fix-pico-settings --confirm'."
  record_step "4. Audio Guard" "WARN" "Requires built bin/spacepro"
else
  info "Running read-only PICO Connect & CoreAudio mic audit..."
  "$SPACEPRO_BIN" mac audio-guard audit ${PREFER_MIC:+--prefer-mic "$PREFER_MIC"} || true

  if [[ -z "$PREFER_MIC" && "$DRY_RUN" -eq 0 && "$AUTO_YES" -eq 0 && "$HAS_TTY" -eq 1 ]]; then
    echo ""
    printf '%sEnter preferred physical USB mic name substring (e.g. "BOYA", "S60", "Shure", or press Enter for auto-detect): %s' "$C_BOLD" "$C_RESET"
    read -r PREFER_MIC || true
  fi

  MIC_ARGS=(mac audio-guard install --fix-pico-settings)
  if [[ -n "$PREFER_MIC" ]]; then
    MIC_ARGS+=(--prefer-mic "$PREFER_MIC")
  fi

  if confirm_action "Patch PICO Connect settings.json (audio.changeDefaultMic=false) & install zero-polling CoreAudio Swift LaunchAgent"; then
    if [[ "$DRY_RUN" -eq 1 ]]; then
      "$SPACEPRO_BIN" "${MIC_ARGS[@]}" --dry-run || true
      record_step "4. Audio Guard" "PLANNED" "audio-guard install --fix-pico-settings"
    elif [[ "$HAS_SWIFTC" -eq 0 ]]; then
      warn "swiftc not installed; run 'xcode-select --install' then re-run this step."
      record_step "4. Audio Guard" "WARN" "swiftc missing"
    else
      "$SPACEPRO_BIN" "${MIC_ARGS[@]}" --confirm
      "$SPACEPRO_BIN" mac audio-guard status || true
      ok "Zero-polling macOS CoreAudio mic guard installed and running."
      record_step "4. Audio Guard" "OK" "LaunchAgent active + PICO settings guarded"
    fi
  else
    warn "Skipped macOS CoreAudio mic guard install."
    record_step "4. Audio Guard" "SKIP" "Declined by user"
  fi
fi

# ==============================================================================
# Stage 5 (opt-in): macOS Wear-Linked KeepAwake + Apple Watch / 1Password Chain
# ==============================================================================
banner "Step 5/7 — macOS Wear-Linked KeepAwake (watch-check + pinned wear-guard LaunchAgent)"

if [[ "$WITH_WEAR_GUARD" -eq 0 ]]; then
  info "Skipping wear-guard setup (default off; re-run with --with-wear-guard to enable)."
  record_step "5. Wear Guard" "SKIP" "--with-wear-guard not set"
elif [[ "$HOST_OS" != "Darwin" ]]; then
  info "Non-macOS host ($HOST_OS): wear-guard LaunchAgent is macOS-only — skipping cleanly."
  record_step "5. Wear Guard" "SKIP" "macOS-only"
elif ! spacepro_supports_bridge; then
  warn "bin/spacepro is not built yet; build via 'make build', then run 'bin/spacepro mac watch-check --json' and 'bin/spacepro mac keepawake install --confirm'."
  record_step "5. Wear Guard" "WARN" "Requires built bin/spacepro"
else
  info "Running read-only Apple Watch / 1Password / PAM baseline audit (no vault access)..."
  "$SPACEPRO_BIN" mac watch-check || true

  WEAR_ARGS=(mac keepawake install --spacepro-bin "$SPACEPRO_BIN")
  if [[ -n "$DEVICE_SERIAL" ]]; then
    # Explicit -s/--device or ADB_SERIAL always wins.
    WEAR_ARGS+=(--device "$DEVICE_SERIAL")
  else
    # The wear-guard agent is long-lived: re-detect transports after Stage 3 may
    # have brought the loopback bridge up, and pin the durable wireless target
    # (127.0.0.1:15555 loopback first, then LAN Wi-Fi) instead of the USB serial
    # that vanishes when the USB-C cable is unplugged. detect_adb_devices() already
    # applies that preference and leaves ACTIVE_SERIAL empty when no headset is online.
    detect_adb_devices || true
    if [[ -n "$ACTIVE_SERIAL" ]]; then
      WEAR_ARGS+=(--device "$ACTIVE_SERIAL")
      info "Wear-guard will pin transport $(mask_serial "$ACTIVE_SERIAL") (loopback/Wi-Fi preferred over USB for unplug resilience)."
    fi
  fi

  if confirm_action "Review watch-check baseline and install the wear-guard LaunchAgent (pins PATH + ADB_SERIAL; live wear/Watch acceptance needs the user present)"; then
    if [[ "$DRY_RUN" -eq 1 ]]; then
      "$SPACEPRO_BIN" "${WEAR_ARGS[@]}" --dry-run || true
      record_step "5. Wear Guard" "PLANNED" "keepawake install --dry-run (serial/PATH pinned)"
    else
      # Always render the read-only plan first so the serial pinning is visible.
      "$SPACEPRO_BIN" "${WEAR_ARGS[@]}" --dry-run || true
      if "$SPACEPRO_BIN" "${WEAR_ARGS[@]}" --confirm; then
        "$SPACEPRO_BIN" mac keepawake status || true
        ok "Wear-guard LaunchAgent installed. Complete the user-present acceptance table in docs/MAC_WATCH_1PASSWORD_UNLOCK.md section 5.5 (wear HOLD/release, Watch unlock, op approval)."
        record_step "5. Wear Guard" "OK" "LaunchAgent installed (R3 wearable acceptance pending)"
      else
        warn "wear-guard install did not complete (see output above)."
        record_step "5. Wear Guard" "WARN" "install failed or not confirmed"
      fi
    fi
  else
    warn "Skipped wear-guard install (declined, or non-interactive without --yes)."
    record_step "5. Wear Guard" "SKIP" "Declined/non-interactive"
  fi
fi

# ==============================================================================
# Stage 6: Wireless Reverse Tunnels (8 Companion App Ports — UsbFfs-Safe!)
# ==============================================================================
banner "Step 6/7 — Wireless Companion Reverse Tunnels ($REVERSE_PORTS)"

if [[ "$SKIP_TUNNELS" -eq 1 ]]; then
  info "Skipping companion reverse tunnels (--skip-tunnels)."
  record_step "6. Reverse Tunnels" "SKIP" "--skip-tunnels"
elif [[ "$HEADSET_CONNECTED" -eq 0 ]]; then
  warn "No headset connected; skipping reverse tunnel mapping."
  record_step "6. Reverse Tunnels" "SKIP" "No headset connected"
else
  # Strictly prefer wireless TCP transport or ssh-r to prevent UsbFfs overwrite!
  TUNNEL_TARGET=""
  if [[ -n "$WIRELESS_SERIAL" ]]; then
    TUNNEL_TARGET="$WIRELESS_SERIAL"
  else
    TUNNEL_TARGET="$USB_SERIAL"
    warn "No wireless ADB target online yet — mapping reverse ports over USB (note: unplugging USB drops UsbFfs tunnels; re-run after wireless bridge is up or use --tunnel-mode ssh-r)."
  fi

  if confirm_action "Bind 8 companion reverse tunnels ($REVERSE_PORTS) via mode=$TUNNEL_MODE on $(mask_serial "$TUNNEL_TARGET")"; then
    if [[ "$DRY_RUN" -eq 1 ]]; then
      if [[ "$TUNNEL_MODE" == "ssh-r" ]]; then
        info "[dry-run] Would run: bin/spacepro offline tunnel --profile all --mode ssh --dry-run"
      else
        info "[dry-run] Would bind tcp:{$REVERSE_PORTS} strictly on $(mask_serial "$TUNNEL_TARGET") (zero UsbFfs conflict when wireless)"
      fi
      record_step "6. Reverse Tunnels" "PLANNED" "$TUNNEL_MODE -> $REVERSE_PORTS"
    else
      if [[ "$TUNNEL_MODE" == "ssh-r" ]]; then
        SSH_R_ARGS=(-f -N -o BatchMode=yes -o ExitOnForwardFailure=yes -o ServerAliveInterval=15)
        IFS=',' read -r -a PORT_ARRAY <<< "$REVERSE_PORTS"
        for p in "${PORT_ARRAY[@]}"; do
          p_clean="$(printf '%s' "$p" | tr -d '[:space:]')"
          [[ -n "$p_clean" ]] && SSH_R_ARGS+=(-R "127.0.0.1:${p_clean}:127.0.0.1:${p_clean}")
        done
        if ssh "${SSH_R_ARGS[@]}" spacepro; then
          ok "Opened wireless ssh -R tunnels for ports: $REVERSE_PORTS (100% UsbFfs-immune)."
          record_step "6. Reverse Tunnels" "OK" "ssh -R ($REVERSE_PORTS)"
        else
          warn "ssh -R tunnel failed (verify 'ssh spacepro' works); falling back to wireless ADB reverse."
          TUNNEL_MODE="adb"
        fi
      fi

      if [[ "$TUNNEL_MODE" == "adb" ]]; then
        IFS=',' read -r -a PORT_ARRAY <<< "$REVERSE_PORTS"
        for p in "${PORT_ARRAY[@]}"; do
          p_clean="$(printf '%s' "$p" | tr -d '[:space:]')"
          [[ -n "$p_clean" ]] || continue
          adb -s "$TUNNEL_TARGET" reverse "tcp:${p_clean}" "tcp:${p_clean}" >/dev/null
        done
        REV_LIST="$(adb -s "$TUNNEL_TARGET" reverse --list 2>/dev/null || true)"
        if printf '%s\n' "$REV_LIST" | grep -q 'UsbFfs'; then
          warn "Detected UsbFfs binding in 'adb reverse --list'! Unplugging USB will drop those mappings. Unplug USB and re-run with wireless target $DEFAULT_WIRELESS_TARGET."
          record_step "6. Reverse Tunnels" "WARN" "Mapped ($REVERSE_PORTS), UsbFfs detected"
        else
          ok "All reverse tunnels verified clean on wireless TCP target $(mask_serial "$TUNNEL_TARGET") (0 UsbFfs entries)."
          record_step "6. Reverse Tunnels" "OK" "Wireless ADB ($REVERSE_PORTS)"
        fi
      fi
    fi
  else
    warn "Skipped reverse tunnel setup by user choice."
    record_step "6. Reverse Tunnels" "SKIP" "Declined by user"
  fi
fi

# ==============================================================================
# Stage 7: Auto-Detect All 7 Sibling Companion Apps (Repos, Ports, Headset APKs)
# ==============================================================================
banner "Step 7/7 — Auto-Detect Installed Sibling Ecosystem Apps (7 Apps)"

HEADSET_PACKAGES=""
if [[ "$HEADSET_CONNECTED" -eq 1 ]]; then
  HEADSET_PACKAGES="$(adb -s "$ACTIVE_SERIAL" shell pm list packages 2>/dev/null | tr -d '\r' || true)"
fi

# Table format: repo|display|ports|pkg_regex|hint
SIBLING_SPECS=(
  "open-lark|OpenLark Spatial|3333,8081|com\.nwverse\.openlark\.spacepro|./scripts/spacepro-provision-local.sh"
  "persona|Persona Spatial|18660,18662|persona\.spacepro|./scripts/spacepro-auto-pair.sh"
  "buffin|Buffin Spatial|19514|dev\.buffin\.spatial|./scripts/spacepro-auto-pair.sh"
  "netsight-mr|NetSight MR|9477|dev\.netsight\.mr|./bin/spacepro netdeck run --detach"
  "holovoice-xr|HoloVoice XR|9488|dev\.holovoice\.xr|./scripts/push-offline-models.sh && ./bin/spacepro captions run --provider local --detach"
  "gazedrop-xr|GazeDrop XR|9499|dev\.gazedrop\.xr|./bin/spacepro gazedrop run --detach"
  "neon-coaster-xr|Neon Coaster XR|standalone|dev\.neoncoaster\.xr|./bin/spacepro offline sideload <apk> --grant-permissions"
)

FOUND_REPOS=0
INSTALLED_APKS=0
LIVE_SERVICES=0

printf '%-18s %-11s %-20s %-14s %s\n' "APP" "LOCAL REPO" "HOST PORT" "HEADSET APK" "NEXT STEP"
printf '%-18s %-11s %-20s %-14s %s\n' "------------------" "-----------" "--------------------" "--------------" "----------------------------------------"

for spec in "${SIBLING_SPECS[@]}"; do
  IFS='|' read -r repo_name display_name ports_csv pkg_re next_hint <<< "$spec"

  repo_status="not found"
  repo_path=""
  if repo_path="$(find_sibling_repo "$repo_name")"; then
    repo_status="found"
    FOUND_REPOS=$((FOUND_REPOS + 1))
  fi

  port_status="standalone"
  if [[ "$ports_csv" != "standalone" ]]; then
    IFS=',' read -r -a p_arr <<< "$ports_csv"
    up_cnt=0
    for p in "${p_arr[@]}"; do
      if check_local_port_listening "$p"; then
        up_cnt=$((up_cnt + 1))
      fi
    done
    if [[ "$up_cnt" -eq "${#p_arr[@]}" ]]; then
      port_status="live(:${ports_csv})"
      LIVE_SERVICES=$((LIVE_SERVICES + 1))
    elif [[ "$up_cnt" -gt 0 ]]; then
      port_status="partial(${up_cnt}/${#p_arr[@]})"
    else
      port_status="stopped"
    fi
  fi

  apk_status="no device"
  if [[ "$HEADSET_CONNECTED" -eq 1 ]]; then
    if printf '%s\n' "$HEADSET_PACKAGES" | grep -qE "package:.*${pkg_re}"; then
      apk_status="installed"
      INSTALLED_APKS=$((INSTALLED_APKS + 1))
    else
      apk_status="not installed"
    fi
  fi

  printf '%-18s %-11s %-20s %-14s %s\n' "$display_name" "$repo_status" "$port_status" "$apk_status" "$next_hint"
done

record_step "7. Sibling Apps" "OK" "repos=${FOUND_REPOS}/7 live_ports=${LIVE_SERVICES}/6 apks=${INSTALLED_APKS}/7"

# ==============================================================================
# Final Summary & AI Agent / MCP Next Steps
# ==============================================================================
banner "Setup Summary"

for row in "${STEP_SUMMARY[@]}"; do
  IFS='|' read -r s_name s_status s_detail <<< "$row"
  printf '  [%-7s] %-20s %s\n' "$s_status" "$s_name" "$s_detail"
done

cat <<EOF

Next Recommended Commands:
  1. Unplug USB-C and verify wireless parity:
       ./bin/spacepro wireless doctor
       ./bin/spacepro doctor
  2. Verify all locally cloned ecosystem repos (build/test/lint/16KB/zero-leak):
       ./scripts/verify-all-repos.sh
  3. Connect your AI Agent (Claude Code / Codex / Antigravity / Cursor) via MCP:
       Command: $ROOT_DIR/bin/spacepro
       Args:    ["mcp", "serve", "--readonly"]
  4. Full zero-tech guide & copy-paste AI Agent prompts:
       docs/AGENT_ONBOARDING_PLAYBOOK.md
  5. macOS wear chain (only if --with-wear-guard was used): finish the user-present
     acceptance table in docs/MAC_WATCH_1PASSWORD_UNLOCK.md section 5.5 and verify:
       launchctl list | grep spacepro.wear
       tail -f ~/Library/Logs/spacepro-wear-guard.log
EOF
