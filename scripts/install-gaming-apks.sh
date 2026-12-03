#!/usr/bin/env bash
set -euo pipefail

# Inspect PlayStation/Xbox/Switch HID & UVC support on PICO Space Pro and
# sideload verified open-source gaming/streaming APKs from official GitHub Releases
# with SHA-256 verification and --dry-run preview support.
#
# Usage:
#   ./scripts/install-gaming-apks.sh --list
#   ./scripts/install-gaming-apks.sh [--dry-run] [--artemis] [--moonlight-xr] [--moonlight] [--better-xcloud] [--chiaki-ng] [--chiaki] [--alvr] [--wivrn]
#
# Targets & Host Compatibility:
#   --artemis        ClassicOldSong/moonlight-android (Artemis; Host: Windows Apollo / macOS Sunshine)
#   --moonlight-xr   Gilleece/moonlight-android-xr (OpenXR native Moonlight + real-time 2D-to-3D stereo)
#   --moonlight      moonlight-stream/moonlight-android (Vanilla Moonlight; Host: Sunshine / Apollo)
#   --better-xcloud  redphx/better-xcloud-android (Xbox Cloud Gaming + Xbox Remote Play)
#   --chiaki-ng      SalamiTheMan/chiaki-ng-android-extended (PS5/PS4 Remote Play extended fork)
#   --chiaki         thestr4ng3r/chiaki (Classic PS5/PS4 Remote Play)
#   --alvr           alvr-org/ALVR (SteamVR PCVR; Host: Windows / Linux)
#   --wivrn          WiVRn/WiVRn-APK (OpenXR PCVR; STRICTLY Linux host only - NOT Windows/macOS)
#
# Options:
#   --list           Inspect headset HID/keylayout/UVC support and list targets
#   --dry-run        Resolve release URL and SHA-256 metadata without downloading or installing
#   --serial <id>    Target ADB device serial (overrides ADB_SERIAL)
#   -h, --help       Show this help
#
# Note on PXPlay (PS5/PS4 DualSense USB-C OTG):
#   PXPlay (commercial third-party PS Remote Play app) provides full DualSense USB-C OTG
#   haptic feedback & adaptive triggers on Android/Space Pro. Install via its official store/vendor.

ADB_SERIAL_OVERRIDE="${ADB_SERIAL:-}"
DRY_RUN=0
DO_LIST=0
TARGETS=()
TMP_FILES=()

cleanup() {
  local f
  for f in "${TMP_FILES[@]:-}"; do
    if [[ -n "$f" && -f "$f" ]]; then
      rm -f "$f"
    fi
  done
  return 0
}
trap cleanup EXIT

usage() {
  sed -n '4,29p' "$0" | sed 's/^# \{0,1\}//'
}

if [[ $# -eq 0 ]]; then
  DO_LIST=1
fi

while [[ $# -gt 0 ]]; do
  case "$1" in
    --list)
      DO_LIST=1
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
    --artemis)
      TARGETS+=("artemis")
      shift
      ;;
    --moonlight-xr|--moonlight-android-xr)
      TARGETS+=("moonlight-xr")
      shift
      ;;
    --moonlight)
      TARGETS+=("moonlight")
      shift
      ;;
    --better-xcloud)
      TARGETS+=("better-xcloud")
      shift
      ;;
    --chiaki-ng)
      TARGETS+=("chiaki-ng")
      shift
      ;;
    --chiaki)
      TARGETS+=("chiaki")
      shift
      ;;
    --alvr)
      TARGETS+=("alvr")
      shift
      ;;
    --wivrn)
      TARGETS+=("wivrn")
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

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "Missing required command: $1" >&2
    exit 1
  }
}

print_catalog() {
  cat <<'EOF'
=== Verified Open-Source Gaming / Streaming APK Targets ===
  --artemis        ClassicOldSong/moonlight-android
                   Host: Windows Apollo / macOS Sunshine (virtual display & ultra-low-latency fork)
  --moonlight-xr   Gilleece/moonlight-android-xr
                   Host: Windows / macOS / Linux (OpenXR native + real-time 2D-to-3D stereo)
  --moonlight      moonlight-stream/moonlight-android
                   Host: Windows / macOS / Linux (Sunshine / Apollo)
  --better-xcloud  redphx/better-xcloud-android
                   Host: Xbox Cloud Gaming + Xbox Remote Play (1080p HQ, codec/region selector)
  --chiaki-ng      SalamiTheMan/chiaki-ng-android-extended
                   Host: PS5 / PS4 Remote Play (active Android extended fork; prerelease channel)
  --chiaki         thestr4ng3r/chiaki
                   Host: PS5 / PS4 Remote Play (classic upstream v1.3.0 Android APK)
  --alvr           alvr-org/ALVR
                   Host: Windows / Linux SteamVR wireless PCVR
  --wivrn          WiVRn/WiVRn-APK
                   Host: [LINUX HOST ONLY] Monado/WiVRn OpenXR PCVR (NOT supported on Windows/macOS)

=== PlayStation DualSense USB-C OTG Guide Note (PXPlay) ===
  For PS5 DualSense adaptive triggers & native USB-C OTG haptics on Space Pro, consider
  PXPlay (commercial third-party Remote Play client; install from official vendor/Play Store).
  Tip: When plugging DualSense via USB-C OTG, Android may hijack STREAM_MUSIC to the
  controller audio jack; run scripts/spacepro-audio-doctor.sh or switch output back to Speaker.
EOF
}

if [[ "$DO_LIST" -eq 1 ]]; then
  if [[ "$DRY_RUN" -eq 0 ]] && command -v adb >/dev/null 2>&1 && adb "${ADB_ARGS[@]}" get-state >/dev/null 2>&1; then
    echo "=== Kernel HID / Gamepad / UVC Support ==="
    adb "${ADB_ARGS[@]}" shell '
      if [ -r /proc/config.gz ]; then
        zcat /proc/config.gz | grep -E "CONFIG_(HID_PLAYSTATION|PLAYSTATION_FF|HID_SONY|HID_NINTENDO|JOYSTICK_XPAD|INPUT_UINPUT|UHID|USB_VIDEO_CLASS|MEDIA_USB_SUPPORT)=" || true
      fi
      echo "--- Active HID Drivers (/sys/bus/hid/drivers) ---"
      ls /sys/bus/hid/drivers 2>/dev/null | grep -iE "playstation|sony|nintendo|steam|apple|wacom|logitech" | sort || true
      echo "--- PlayStation (054c) / Xbox (045e) / Switch (057e) Keylayouts ---"
      find /system/usr/keylayout /vendor/usr/keylayout /product/usr/keylayout -type f \( -iname "*054c*" -o -iname "*045e*" -o -iname "*057e*" \) 2>/dev/null | sort || true
      echo "--- USB Host / BLE / Vulkan / MIDI Features ---"
      pm list features | grep -iE "usb\.host|bluetooth_le\.channel_sounding|vulkan\.version|software\.midi" | sort || true
    '
    echo ""
  else
    echo "=== Device HID/UVC Probe Skipped (offline or --dry-run) ==="
    echo ""
  fi
  print_catalog
fi

if [[ "${#TARGETS[@]}" -eq 0 ]]; then
  exit 0
fi

require_cmd curl
require_cmd python3

if [[ "$DRY_RUN" -eq 0 ]]; then
  require_cmd adb
  adb "${ADB_ARGS[@]}" get-state >/dev/null
fi

sha256_file() {
  local path="$1"
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$path" | awk '{print $1}'
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$path" | awk '{print $1}'
  else
    python3 -c 'import hashlib,sys; print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$path"
  fi
}

github_api_get() {
  local path="$1"
  local token="${GITHUB_TOKEN:-${GH_TOKEN:-}}"
  if [[ -n "$token" ]]; then
    curl -fsSL \
      -H 'Accept: application/vnd.github+json' \
      -H 'User-Agent: pico-space-pro-kit' \
      -H "Authorization: Bearer ${token}" \
      "https://api.github.com/${path}" 2>/dev/null
    return $?
  fi
  if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
    gh api "$path" 2>/dev/null
    return $?
  fi
  curl -fsSL \
    -H 'Accept: application/vnd.github+json' \
    -H 'User-Agent: pico-space-pro-kit' \
    "https://api.github.com/${path}" 2>/dev/null
}

# Resolves: tag<TAB>asset_name<TAB>download_url<TAB>digest
resolve_github_apk() {
  local repo="$1"
  local pattern="$2"
  local allow_prerelease="$3"
  local payload=""

  if [[ "$allow_prerelease" == "0" ]]; then
    payload="$(github_api_get "repos/${repo}/releases/latest" || true)"
  fi

  if [[ -z "$payload" ]]; then
    payload="$(github_api_get "repos/${repo}/releases?per_page=10" || true)"
  fi

  if [[ -z "$payload" ]]; then
    return 1
  fi

  printf '%s' "$payload" | python3 -c '
import json, re, sys
pattern = re.compile(sys.argv[1], re.IGNORECASE)
data = json.load(sys.stdin)
releases = data if isinstance(data, list) else [data]
for rel in releases:
    tag = rel.get("tag_name") or ""
    for asset in rel.get("assets") or []:
        name = asset.get("name") or ""
        url = asset.get("browser_download_url") or ""
        digest = asset.get("digest") or ""
        if name and url and pattern.search(name):
            print(f"{tag}\t{name}\t{url}\t{digest}")
            sys.exit(0)
sys.exit(1)
' "$pattern"
}

process_target() {
  local target="$1"
  local repo="" pattern="" allow_pre="0" host_note=""

  case "$target" in
    artemis)
      repo="ClassicOldSong/moonlight-android"
      pattern='(artemis|app)-nonRoot(_game)?(-arm64-v8a)?-(pre-)?release\.apk$'
      allow_pre="0"
      host_note="Host: Windows Apollo / macOS Sunshine"
      ;;
    moonlight-xr)
      repo="Gilleece/moonlight-android-xr"
      pattern='moonlight_XR.*\.apk$'
      allow_pre="0"
      host_note="Host: Windows / macOS / Linux (OpenXR native + real-time 2D-to-3D stereo)"
      ;;
    moonlight)
      repo="moonlight-stream/moonlight-android"
      pattern='app-nonRoot-release\.apk$'
      allow_pre="0"
      host_note="Host: Windows / macOS / Linux (Sunshine / Apollo)"
      ;;
    better-xcloud)
      repo="redphx/better-xcloud-android"
      pattern='\.apk$'
      allow_pre="0"
      host_note="Host: Xbox Cloud Gaming + Xbox Remote Play"
      ;;
    chiaki-ng)
      repo="SalamiTheMan/chiaki-ng-android-extended"
      pattern='\.apk$'
      allow_pre="1"
      host_note="Host: PS5 / PS4 Remote Play (extended fork)"
      ;;
    chiaki)
      repo="thestr4ng3r/chiaki"
      pattern='Chiaki-.*-Android\.apk$'
      allow_pre="0"
      host_note="Host: PS5 / PS4 Remote Play (classic)"
      ;;
    alvr)
      repo="alvr-org/ALVR"
      pattern='alvr_client_android\.apk$'
      allow_pre="0"
      host_note="Host: Windows / Linux SteamVR"
      ;;
    wivrn)
      repo="WiVRn/WiVRn-APK"
      pattern='org\.meumeu\.wivrn-release\.apk$'
      allow_pre="0"
      host_note="Host: LINUX HOST ONLY (Monado/WiVRn server; NOT Windows/macOS)"
      ;;
    *)
      echo "Unsupported target: $target" >&2
      exit 2
      ;;
  esac

  echo "=== Target: ${target} (${repo}) ==="
  echo "Compatibility : ${host_note}"

  local resolved tag asset_name download_url api_digest
  if ! resolved="$(resolve_github_apk "$repo" "$pattern" "$allow_pre")"; then
    echo "error: could not resolve APK asset for ${repo} matching /${pattern}/" >&2
    exit 1
  fi

  IFS=$'\t' read -r tag asset_name download_url api_digest <<< "$resolved"
  local expected_sha="${api_digest#sha256:}"

  echo "Release Tag   : ${tag}"
  echo "Asset         : ${asset_name}"
  echo "URL           : ${download_url}"
  if [[ -n "$expected_sha" ]]; then
    echo "GitHub SHA-256: ${expected_sha}"
  else
    echo "GitHub SHA-256: (not published by upstream release API; will compute on download)"
  fi

  if [[ "$DRY_RUN" -eq 1 ]]; then
    if [[ "${#ADB_ARGS[@]}" -gt 0 ]]; then
      echo "Action        : [dry-run] would download and run: adb ${ADB_ARGS[*]} install -r <apk>"
    else
      echo "Action        : [dry-run] would download and run: adb install -r <apk>"
    fi
    echo ""
    return 0
  fi

  local tmp_apk
  tmp_apk="$(mktemp "/tmp/spacepro-${target}.XXXXXX.apk")"
  TMP_FILES+=("$tmp_apk")

  echo "Downloading ${asset_name}..."
  curl -fL --retry 2 -o "$tmp_apk" "$download_url"

  local actual_sha
  actual_sha="$(sha256_file "$tmp_apk")"
  echo "Local SHA-256 : ${actual_sha}"

  if [[ -n "$expected_sha" && "$actual_sha" != "$expected_sha" ]]; then
    echo "ERROR: SHA-256 mismatch for ${asset_name}! Expected ${expected_sha}, got ${actual_sha}" >&2
    exit 1
  fi

  echo "Installing ${target} onto PICO Space Pro..."
  adb "${ADB_ARGS[@]}" install -r "$tmp_apk"
  echo "Installed ${target} (${tag})."
  echo ""
}

for target in "${TARGETS[@]}"; do
  process_target "$target"
done
