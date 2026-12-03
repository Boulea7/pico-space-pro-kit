#!/usr/bin/env bash
set -euo pipefail

# PICO Space Pro (B3110 / SM8850P) — Verified 100% Offline GMS-Free Model Packager & Pusher
#
# Downloads, verifies SHA-256 checksums, extracts, and optionally pushes verified GMS-free
# speech, translation, and 3B local LLM models into ~/.cache/spacepro-offline/ and onto
# Space Pro (/sdcard/Models/) over USB or wireless ADB, with UFS free-space and live
# MemAvailable XR RAM budget pre-checks.
#
# Usage:
#   ./scripts/offline-llm-pack.sh [options]
#
# Options:
#   --profile <speech|mt|llm-3b|all>  Model pack profile (default: all)
#   --dry-run                         Print download/verify/push plan without writing or pushing
#   --push                            Push verified pack to Space Pro via USB or wireless ADB
#   --serial, -s <adb-serial>         Explicit ADB target (e.g. 127.0.0.1:15555 or USB serial)
#   --transport <auto|usb|wireless>   ADB transport preference when multiple devices exist (default: auto)
#   --cache-dir <path>                Host cache root (default: ~/.cache/spacepro-offline)
#   --remote-dir <path>               Headset target directory (default: /sdcard/Models)
#   --with-aar                        Also download & verify sherpa-onnx v2.0.3 static-link AAR (ORT >=1.24.4)
#   --verify-only                     Verify already-cached files without downloading or pushing
#   --verify-remote                   Run on-device sha256sum after --push (slower on multi-GB GGUF)
#   --force-push                      Re-push files even when remote byte size already matches
#   --allow-low-ram                   Proceed with --push even when live MemAvailable < 1500 MiB
#   --strict-ram                      Abort --push when live MemAvailable is below profile runtime target
#   -h, --help                        Show this help
#
# Environment:
#   SPACEPRO_OFFLINE_CACHE            Overrides default ~/.cache/spacepro-offline
#   ADB_SERIAL                        Default ADB serial if --serial is omitted
#   HF_ENDPOINT                       Hugging Face base URL (default: https://huggingface.co; e.g. https://hf-mirror.com)
#   GH_MIRROR_PREFIX                  Optional GitHub release mirror prefix (e.g. https://gh-proxy.example/)

CACHE_DIR="${SPACEPRO_OFFLINE_CACHE:-$HOME/.cache/spacepro-offline}"
LEGACY_HOLOVOICE_CACHE="$HOME/.cache/holovoice-models"
REMOTE_DIR="/sdcard/Models"
HF_ENDPOINT="${HF_ENDPOINT:-https://huggingface.co}"
HF_ENDPOINT="${HF_ENDPOINT%/}"
GH_MIRROR_PREFIX="${GH_MIRROR_PREFIX:-}"

PROFILE="all"
DRY_RUN=0
DO_PUSH=0
WITH_AAR=0
VERIFY_ONLY=0
VERIFY_REMOTE=0
FORCE_PUSH=0
ALLOW_LOW_RAM=0
STRICT_RAM=0
SERIAL="${ADB_SERIAL:-}"
TRANSPORT="auto"

# Free-space safety reserve on headset internal UFS (MiB) so Android/PICO OS never runs tight.
STORAGE_HEADROOM_MIB=2048
# Hard MemAvailable floor (MiB) below which even ADB push / Shared Space compositor is at lmkd risk.
CRITICAL_RAM_FLOOR_MIB=1500

# ---------------------------------------------------------------------------
# Verified GMS-free offline asset catalog (all sizes & SHA-256 verified)
# ---------------------------------------------------------------------------
GH_BASE="${GH_MIRROR_PREFIX}https://github.com/k2-fsa/sherpa-onnx/releases/download"

AAR_FILE="sherpa-onnx-static-link-onnxruntime-2.0.3.aar"
AAR_URL="${GH_BASE}/v2.0.3/${AAR_FILE}"
AAR_BYTES=39999115
AAR_SHA256="7744a3a8f08f017d59c2d8ed8d9b700345561f5abe9f4e06dc6eaef3a0b977b4"

TEN_VAD_FILE="ten-vad.onnx"
TEN_VAD_URL="${GH_BASE}/asr-models/${TEN_VAD_FILE}"
TEN_VAD_BYTES=332211
TEN_VAD_SHA256="718cb7eef47e3cf5ddbe7e967a7503f46b8b469c0706872f494dfa921b486206"

SILERO_VAD_FILE="silero_vad_v5.onnx"
SILERO_VAD_URL="${GH_BASE}/asr-models/${SILERO_VAD_FILE}"
SILERO_VAD_BYTES=2313101
SILERO_VAD_SHA256="6b99cbfd39246b6706f98ec13c7c50c6b299181f2474fa05cbc8046acc274396"

XASR_DIR="sherpa-onnx-x-asr-480ms-streaming-zipformer-transducer-zh-en-punct-int8-2026-06-05"
XASR_FILE="${XASR_DIR}.tar.bz2"
XASR_URL="${GH_BASE}/asr-models/${XASR_FILE}"
XASR_BYTES=133895136
XASR_EXTRACTED_BYTES=169347218
XASR_SHA256="fa5f63d618e5a01526e275a358bb7772e403f84808a4769fba52cffd8160bf74"

SENSEVOICE_DIR="sherpa-onnx-sense-voice-zh-en-ja-ko-yue-int8-2025-09-09"
SENSEVOICE_FILE="${SENSEVOICE_DIR}.tar.bz2"
SENSEVOICE_URL="${GH_BASE}/asr-models/${SENSEVOICE_FILE}"
SENSEVOICE_BYTES=165783878
SENSEVOICE_EXTRACTED_BYTES=237431441
SENSEVOICE_SHA256="7305f7905bfcf77fa0b39388a313f3da35c68d971661a65475b56fb2162c8e63"

# Upstream GitHub release tag uses exact spelling "speaker-recongition-models".
CAMPPLUS_FILE="3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx"
CAMPPLUS_URL="${GH_BASE}/speaker-recongition-models/${CAMPPLUS_FILE}"
CAMPPLUS_BYTES=28281165
CAMPPLUS_SHA256="53cab20ba8f2eb2f6e2d89ecc18e88ef3222169b61b4419cbc13666744a4574b"

HYMT_FILE="HY-MT1.5-1.8B-Q4_K_M.gguf"
HYMT_URL="${HF_ENDPOINT}/tencent/HY-MT1.5-1.8B-GGUF/resolve/main/${HYMT_FILE}"
HYMT_BYTES=1133080512
HYMT_SHA256="4383ac0c3c8e476de98ff979c2a3f069f8c4fb385e7860cf2d28da896cc477c7"

QWEN3B_FILE="qwen2.5-3b-instruct-q4_k_m.gguf"
QWEN3B_URL="${HF_ENDPOINT}/Qwen/Qwen2.5-3B-Instruct-GGUF/resolve/main/${QWEN3B_FILE}"
QWEN3B_BYTES=2104932768
QWEN3B_SHA256="626b4a6678b86442240e33df819e00132d3ba7dddfe1cdc4fbb18e0a9615c62d"

usage() {
  sed -n '4,34p' "$0" | sed 's/^# \{0,1\}//'
}

die() {
  echo "[ERROR] $*" >&2
  exit 1
}

warn() {
  echo "[WARN]  $*" >&2
}

info() {
  echo "[INFO]  $*"
}

format_mib() {
  local bytes="$1"
  awk -v b="$bytes" 'BEGIN {
    if (b >= 1073741824) printf "%.2f GiB", b / 1073741824;
    else printf "%.1f MiB", b / 1048576;
  }'
}

sha256_file() {
  local path="$1"
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$path" | awk '{print $1}'
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$path" | awk '{print $1}'
  else
    die "Neither shasum nor sha256sum is installed."
  fi
}

file_bytes() {
  local path="$1"
  wc -c < "$path" | tr -d '[:space:]'
}

parse_args() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --profile)
        [[ $# -ge 2 ]] || die "Missing value for --profile"
        PROFILE="$2"
        shift 2
        ;;
      --profile=*)
        PROFILE="${1#*=}"
        shift
        ;;
      --dry-run)
        DRY_RUN=1
        shift
        ;;
      --push)
        DO_PUSH=1
        shift
        ;;
      --serial|-s)
        [[ $# -ge 2 ]] || die "Missing value for $1"
        SERIAL="$2"
        shift 2
        ;;
      --serial=*)
        SERIAL="${1#*=}"
        shift
        ;;
      --transport)
        [[ $# -ge 2 ]] || die "Missing value for --transport"
        TRANSPORT="$2"
        shift 2
        ;;
      --transport=*)
        TRANSPORT="${1#*=}"
        shift
        ;;
      --cache-dir)
        [[ $# -ge 2 ]] || die "Missing value for --cache-dir"
        CACHE_DIR="$2"
        shift 2
        ;;
      --cache-dir=*)
        CACHE_DIR="${1#*=}"
        shift
        ;;
      --remote-dir)
        [[ $# -ge 2 ]] || die "Missing value for --remote-dir"
        REMOTE_DIR="$2"
        shift 2
        ;;
      --remote-dir=*)
        REMOTE_DIR="${1#*=}"
        shift
        ;;
      --with-aar)
        WITH_AAR=1
        shift
        ;;
      --verify-only)
        VERIFY_ONLY=1
        shift
        ;;
      --verify-remote)
        VERIFY_REMOTE=1
        shift
        ;;
      --force-push)
        FORCE_PUSH=1
        shift
        ;;
      --allow-low-ram)
        ALLOW_LOW_RAM=1
        shift
        ;;
      --strict-ram)
        STRICT_RAM=1
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        die "Unknown argument: $1 (run with --help for usage)"
        ;;
    esac
  done

  case "$PROFILE" in
    speech|mt|llm-3b|all) ;;
    *) die "Unsupported --profile '$PROFILE' (expected: speech | mt | llm-3b | all)" ;;
  esac

  case "$TRANSPORT" in
    auto|usb|wireless) ;;
    *) die "Unsupported --transport '$TRANSPORT' (expected: auto | usb | wireless)" ;;
  esac

  if [[ "$VERIFY_ONLY" -eq 1 && "$DO_PUSH" -eq 1 ]]; then
    die "--verify-only cannot be combined with --push."
  fi

  CACHE_DIR="${CACHE_DIR%/}"
  REMOTE_DIR="${REMOTE_DIR%/}"
  [[ -n "$CACHE_DIR" ]] || die "--cache-dir must not be empty"
  [[ -n "$REMOTE_DIR" ]] || die "--remote-dir must not be empty"
}

include_speech() {
  [[ "$PROFILE" == "speech" || "$PROFILE" == "all" ]]
}

include_mt() {
  [[ "$PROFILE" == "mt" || "$PROFILE" == "all" ]]
}

include_llm3b() {
  [[ "$PROFILE" == "llm-3b" || "$PROFILE" == "all" ]]
}

compute_profile_budgets() {
  DOWNLOAD_BYTES=0
  PUSH_BYTES=0
  RECOMMENDED_RAM_MIB=0
  PROFILE_RAM_NOTE=""

  if include_speech; then
    DOWNLOAD_BYTES=$((DOWNLOAD_BYTES + TEN_VAD_BYTES + SILERO_VAD_BYTES + XASR_BYTES + SENSEVOICE_BYTES + CAMPPLUS_BYTES))
    PUSH_BYTES=$((PUSH_BYTES + TEN_VAD_BYTES + SILERO_VAD_BYTES + XASR_EXTRACTED_BYTES + SENSEVOICE_EXTRACTED_BYTES + CAMPPLUS_BYTES))
  fi
  if include_mt; then
    DOWNLOAD_BYTES=$((DOWNLOAD_BYTES + HYMT_BYTES))
    PUSH_BYTES=$((PUSH_BYTES + HYMT_BYTES))
  fi
  if include_llm3b; then
    DOWNLOAD_BYTES=$((DOWNLOAD_BYTES + QWEN3B_BYTES))
    PUSH_BYTES=$((PUSH_BYTES + QWEN3B_BYTES))
  fi
  if [[ "$WITH_AAR" -eq 1 ]]; then
    DOWNLOAD_BYTES=$((DOWNLOAD_BYTES + AAR_BYTES))
  fi

  case "$PROFILE" in
    speech)
      RECOMMENDED_RAM_MIB=1200
      PROFILE_RAM_NOTE="sherpa-onnx v2.0.3 speech pipeline steady RSS ~450-650 MiB (safe in Shared Space)"
      ;;
    mt)
      RECOMMENDED_RAM_MIB=2200
      PROFILE_RAM_NOTE="HY-MT1.5-1.8B Q4_K_M RSS ~1.4-1.8 GiB (-c 2048, q8_0 KV; fits Shared Space alongside speech)"
      ;;
    llm-3b)
      RECOMMENDED_RAM_MIB=3000
      PROFILE_RAM_NOTE="Qwen2.5-3B-Instruct Q4_K_M RSS ~2.3-2.8 GiB (-c 4096, q8_0 KV; safe Shared Space ceiling)"
      ;;
    all)
      RECOMMENDED_RAM_MIB=3200
      PROFILE_RAM_NOTE="Run at most ONE GGUF at a time in Shared Space (live MemAvailable ~4.25 GiB); speech+HY-MT fits concurrently"
      ;;
  esac

  PUSH_MIB=$(( (PUSH_BYTES + 1048575) / 1048576 ))
  REQUIRED_FREE_MIB=$((PUSH_MIB + STORAGE_HEADROOM_MIB))
}

print_plan() {
  local mode_label="download + verify"
  if [[ "$DRY_RUN" -eq 1 ]]; then
    mode_label="dry-run"
  elif [[ "$VERIFY_ONLY" -eq 1 ]]; then
    mode_label="verify-only"
  elif [[ "$DO_PUSH" -eq 1 ]]; then
    mode_label="download + verify + push"
  fi

  echo "=== Space Pro Offline AI Pack Plan ==="
  echo "Profile        : $PROFILE"
  echo "Mode           : $mode_label"
  echo "Cache Dir      : $CACHE_DIR"
  echo "Remote Dir     : $REMOTE_DIR"
  echo "Transport      : ${SERIAL:-auto ($TRANSPORT)}"
  echo "Download Size  : $(format_mib "$DOWNLOAD_BYTES")"
  echo "Push Payload   : $(format_mib "$PUSH_BYTES") (requires >= ${REQUIRED_FREE_MIB} MiB free UFS incl. ${STORAGE_HEADROOM_MIB} MiB headroom)"
  echo "XR RAM Target  : >= ${RECOMMENDED_RAM_MIB} MiB MemAvailable (${PROFILE_RAM_NOTE})"
  echo ""
  echo "Selected Assets:"

  if include_speech; then
    printf "  [speech/vad]     %-68s %9s  sha256=%s\n" "$TEN_VAD_FILE" "$(format_mib "$TEN_VAD_BYTES")" "$TEN_VAD_SHA256"
    printf "                   url=%s\n" "$TEN_VAD_URL"
    printf "                   dst=%s/speech/vad/%s\n" "$REMOTE_DIR" "$TEN_VAD_FILE"

    printf "  [speech/vad]     %-68s %9s  sha256=%s\n" "$SILERO_VAD_FILE" "$(format_mib "$SILERO_VAD_BYTES")" "$SILERO_VAD_SHA256"
    printf "                   url=%s\n" "$SILERO_VAD_URL"
    printf "                   dst=%s/speech/vad/%s\n" "$REMOTE_DIR" "$SILERO_VAD_FILE"

    printf "  [speech/asr-1]   %-68s %9s  sha256=%s\n" "$XASR_FILE" "$(format_mib "$XASR_BYTES")" "$XASR_SHA256"
    printf "                   url=%s\n" "$XASR_URL"
    printf "                   dst=%s/speech/asr/%s/\n" "$REMOTE_DIR" "$XASR_DIR"

    printf "  [speech/asr-2]   %-68s %9s  sha256=%s\n" "$SENSEVOICE_FILE" "$(format_mib "$SENSEVOICE_BYTES")" "$SENSEVOICE_SHA256"
    printf "                   url=%s\n" "$SENSEVOICE_URL"
    printf "                   dst=%s/speech/asr/%s/\n" "$REMOTE_DIR" "$SENSEVOICE_DIR"

    printf "  [speech/speaker] %-68s %9s  sha256=%s\n" "$CAMPPLUS_FILE" "$(format_mib "$CAMPPLUS_BYTES")" "$CAMPPLUS_SHA256"
    printf "                   url=%s\n" "$CAMPPLUS_URL"
    printf "                   dst=%s/speech/speaker/%s\n" "$REMOTE_DIR" "$CAMPPLUS_FILE"
  fi

  if include_mt; then
    printf "  [mt/gguf]        %-68s %9s  sha256=%s\n" "$HYMT_FILE" "$(format_mib "$HYMT_BYTES")" "$HYMT_SHA256"
    printf "                   url=%s\n" "$HYMT_URL"
    printf "                   dst=%s/mt/%s\n" "$REMOTE_DIR" "$HYMT_FILE"
  fi

  if include_llm3b; then
    printf "  [llm-3b/gguf]    %-68s %9s  sha256=%s\n" "$QWEN3B_FILE" "$(format_mib "$QWEN3B_BYTES")" "$QWEN3B_SHA256"
    printf "                   url=%s\n" "$QWEN3B_URL"
    printf "                   dst=%s/llm-3b/%s\n" "$REMOTE_DIR" "$QWEN3B_FILE"
  fi

  if [[ "$WITH_AAR" -eq 1 ]]; then
    printf "  [runtime/aar]    %-68s %9s  sha256=%s\n" "$AAR_FILE" "$(format_mib "$AAR_BYTES")" "$AAR_SHA256"
    printf "                   url=%s\n" "$AAR_URL"
    printf "                   dst=%s/runtime/%s (host build artifact; not pushed to /sdcard/Models)\n" "$CACHE_DIR" "$AAR_FILE"
  fi
}

verify_or_fetch() {
  local dest="$1"
  local url="$2"
  local expected_sha="$3"
  local expected_bytes="$4"
  local filename
  filename="$(basename "$dest")"

  if [[ "$DRY_RUN" -eq 1 ]]; then
    if [[ -f "$dest" ]]; then
      echo "[dry-run] cache present: $dest (would verify sha256=${expected_sha:0:12}...)"
    else
      echo "[dry-run] fetch: $url -> $dest ($(format_mib "$expected_bytes"))"
    fi
    return 0
  fi

  mkdir -p "$(dirname "$dest")"

  # Reuse already-verified file from HoloVoice model cache if present and hash matches.
  if [[ ! -f "$dest" && -f "$LEGACY_HOLOVOICE_CACHE/$filename" ]]; then
    local legacy_sha
    legacy_sha="$(sha256_file "$LEGACY_HOLOVOICE_CACHE/$filename")"
    if [[ "$legacy_sha" == "$expected_sha" ]]; then
      info "Reusing SHA-256 verified file from $LEGACY_HOLOVOICE_CACHE/$filename"
      cp "$LEGACY_HOLOVOICE_CACHE/$filename" "$dest"
    fi
  fi

  if [[ -f "$dest" ]]; then
    local actual_sha actual_bytes
    actual_bytes="$(file_bytes "$dest")"
    actual_sha="$(sha256_file "$dest")"
    if [[ "$actual_sha" == "$expected_sha" && "$actual_bytes" == "$expected_bytes" ]]; then
      info "[verified] $filename ($(format_mib "$actual_bytes"), sha256=${actual_sha:0:12}...)"
      return 0
    fi
    if [[ "$VERIFY_ONLY" -eq 1 ]]; then
      die "Checksum/size mismatch for $dest (got bytes=$actual_bytes sha256=$actual_sha; expected bytes=$expected_bytes sha256=$expected_sha)"
    fi
    warn "Cached $filename failed verification (got ${actual_sha:0:12}..., expected ${expected_sha:0:12}...); re-downloading."
    rm -f "$dest"
  elif [[ "$VERIFY_ONLY" -eq 1 ]]; then
    die "Missing cached file under --verify-only: $dest"
  fi

  command -v curl >/dev/null 2>&1 || die "curl is required to download $url"

  local part="${dest}.part"
  info "[fetch]    $filename ($(format_mib "$expected_bytes")) <- $url"
  curl -fL --retry 3 --retry-delay 2 -C - -o "$part" "$url"

  local dl_bytes dl_sha
  dl_bytes="$(file_bytes "$part")"
  dl_sha="$(sha256_file "$part")"
  if [[ "$dl_sha" != "$expected_sha" || "$dl_bytes" != "$expected_bytes" ]]; then
    rm -f "$part"
    die "SHA-256 verification FAILED for $filename!
  Expected: bytes=$expected_bytes sha256=$expected_sha
  Actual:   bytes=$dl_bytes sha256=$dl_sha"
  fi

  mv "$part" "$dest"
  info "[verified] $filename ($(format_mib "$dl_bytes"), sha256=${dl_sha:0:12}...)"
}

extract_tarball() {
  local archive="$1"
  local extract_root="$2"
  local sentinel="$3"

  if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "[dry-run] extract: $archive -> $extract_root/ (check $sentinel)"
    return 0
  fi

  if [[ -s "$extract_root/$sentinel" ]]; then
    info "[extracted] $sentinel already present"
    return 0
  fi

  mkdir -p "$extract_root"
  info "[extract]  $(basename "$archive") -> $extract_root/"
  tar -xjf "$archive" -C "$extract_root"
  [[ -s "$extract_root/$sentinel" ]] || die "Expected extracted file missing: $extract_root/$sentinel"
}

write_checksum_ledger() {
  local ledger="$CACHE_DIR/SHA256SUMS.txt"
  if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "[dry-run] write checksum ledger: $ledger"
    return 0
  fi

  {
    echo "# PICO Space Pro (B3110 / SM8850P) Verified GMS-Free Offline Model Pack"
    echo "# Profile: $PROFILE"
    if include_speech; then
      echo "$TEN_VAD_SHA256  downloads/$TEN_VAD_FILE"
      echo "$SILERO_VAD_SHA256  downloads/$SILERO_VAD_FILE"
      echo "$XASR_SHA256  downloads/$XASR_FILE"
      echo "$SENSEVOICE_SHA256  downloads/$SENSEVOICE_FILE"
      echo "$CAMPPLUS_SHA256  downloads/$CAMPPLUS_FILE"
    fi
    if include_mt; then
      echo "$HYMT_SHA256  downloads/$HYMT_FILE"
    fi
    if include_llm3b; then
      echo "$QWEN3B_SHA256  downloads/$QWEN3B_FILE"
    fi
    if [[ "$WITH_AAR" -eq 1 ]]; then
      echo "$AAR_SHA256  runtime/$AAR_FILE"
    fi
  } > "$ledger"
}

resolve_adb_target() {
  ADB_CMD=(adb)
  ADB_TRANSPORT_KIND="auto"

  if ! command -v adb >/dev/null 2>&1; then
    if [[ "$DRY_RUN" -eq 1 ]]; then
      warn "adb not found in PATH (dry-run only; required for actual --push)."
      return 0
    fi
    die "adb not found in PATH. Install Android Platform Tools first."
  fi

  if [[ -n "$SERIAL" ]]; then
    ADB_CMD=(adb -s "$SERIAL")
    if [[ "$SERIAL" == *:* ]]; then
      ADB_TRANSPORT_KIND="wireless"
    else
      ADB_TRANSPORT_KIND="usb"
    fi
    return 0
  fi

  local devices_raw
  devices_raw="$(adb devices 2>/dev/null | tr -d '\r' | awk 'NR>1 && $2=="device" {print $1}')"
  if [[ -z "$devices_raw" ]]; then
    if [[ "$DRY_RUN" -eq 1 ]]; then
      warn "No online ADB device detected right now (dry-run will still print remote push plan)."
      return 0
    fi
    die "No authorized ADB device found. Connect Space Pro over USB-C or run 'adb connect 127.0.0.1:15555' (wireless tailcat/Wi-Fi)."
  fi

  local usb_dev="" loopback_dev="" wifi_dev="" count=0 line
  while IFS= read -r line; do
    [[ -n "$line" ]] || continue
    count=$((count + 1))
    if [[ "$line" == "127.0.0.1:15555" ]]; then
      loopback_dev="$line"
    elif [[ "$line" == *:* ]]; then
      [[ -z "$wifi_dev" ]] && wifi_dev="$line"
    else
      [[ -z "$usb_dev" ]] && usb_dev="$line"
    fi
  done <<< "$devices_raw"

  local chosen=""
  if [[ "$TRANSPORT" == "usb" ]]; then
    chosen="$usb_dev"
    [[ -n "$chosen" ]] || die "--transport usb requested, but no USB ADB device is connected."
    ADB_TRANSPORT_KIND="usb"
  elif [[ "$TRANSPORT" == "wireless" ]]; then
    chosen="${loopback_dev:-$wifi_dev}"
    [[ -n "$chosen" ]] || die "--transport wireless requested, but no wireless TCP ADB device is connected."
    ADB_TRANSPORT_KIND="wireless"
  else
    # auto: prefer USB for large multi-GB GGUF throughput when both are attached; otherwise wireless loopback/TCP.
    if [[ -n "$usb_dev" ]]; then
      chosen="$usb_dev"
      ADB_TRANSPORT_KIND="usb"
    elif [[ -n "$loopback_dev" ]]; then
      chosen="$loopback_dev"
      ADB_TRANSPORT_KIND="wireless (tailcat loopback)"
    elif [[ -n "$wifi_dev" ]]; then
      chosen="$wifi_dev"
      ADB_TRANSPORT_KIND="wireless (LAN TCP)"
    fi
  fi

  ADB_CMD=(adb -s "$chosen")
}

run_headset_prechecks() {
  if [[ "$DRY_RUN" -eq 1 ]]; then
    echo ""
    echo "[dry-run] Headset pre-checks (via ${ADB_CMD[*]}):"
    echo "  1. Verify device model/SoC (B3110 / SM8850P) & GMS-free status"
    echo "  2. Free-space pre-check: df -k /sdcard /data >= ${REQUIRED_FREE_MIB} MiB (${PUSH_MIB} MiB payload + ${STORAGE_HEADROOM_MIB} MiB safety reserve)"
    echo "  3. MemAvailable pre-check: /proc/meminfo MemAvailable >= ${RECOMMENDED_RAM_MIB} MiB recommended (hard floor ${CRITICAL_RAM_FLOOR_MIB} MiB)"
    return 0
  fi

  info "Verifying ADB target (${ADB_TRANSPORT_KIND})..."
  "${ADB_CMD[@]}" get-state >/dev/null || die "ADB device is not in 'device' state."

  local probe_out
  # shellcheck disable=SC2016 # Single quotes intentional: commands expand inside remote Android shell.
  probe_out="$("${ADB_CMD[@]}" shell '
    model="$(getprop ro.product.model 2>/dev/null)"
    soc="$(getprop ro.soc.model 2>/dev/null)"
    [ -n "$soc" ] || soc="$(getprop ro.board.platform 2>/dev/null)"
    mem_total_kb="$(awk "/^MemTotal:/ {print \$2; exit}" /proc/meminfo 2>/dev/null)"
    mem_avail_kb="$(awk "/^MemAvailable:/ {print \$2; exit}" /proc/meminfo 2>/dev/null)"
    free_kb="$(df -k /sdcard 2>/dev/null | awk "END {print \$4}")"
    [ -n "$free_kb" ] || free_kb="$(df -k /data 2>/dev/null | awk "END {print \$4}")"
    printf "MODEL=%s\nSOC=%s\nMEM_TOTAL_KB=%s\nMEM_AVAIL_KB=%s\nFREE_KB=%s\n" \
      "${model:-unknown}" "${soc:-unknown}" "${mem_total_kb:-0}" "${mem_avail_kb:-0}" "${free_kb:-0}"
  ' | tr -d '\r')"

  local dev_model="unknown" dev_soc="unknown" mem_total_kb=0 mem_avail_kb=0 free_kb=0
  while IFS='=' read -r k v; do
    case "$k" in
      MODEL) dev_model="$v" ;;
      SOC) dev_soc="$v" ;;
      MEM_TOTAL_KB) mem_total_kb="${v:-0}" ;;
      MEM_AVAIL_KB) mem_avail_kb="${v:-0}" ;;
      FREE_KB) free_kb="${v:-0}" ;;
    esac
  done <<< "$probe_out"

  local mem_total_mib=$((mem_total_kb / 1024))
  local mem_avail_mib=$((mem_avail_kb / 1024))
  local free_mib=$((free_kb / 1024))

  echo ""
  echo "=== Headset Pre-Check ($dev_model / $dev_soc via $ADB_TRANSPORT_KIND) ==="
  printf "  UFS Free (/sdcard) : %d MiB (%.1f GiB) | Required: >= %d MiB (%d MiB payload + %d MiB reserve)\n" \
    "$free_mib" "$(awk -v m="$free_mib" 'BEGIN{printf "%.1f", m/1024}')" "$REQUIRED_FREE_MIB" "$PUSH_MIB" "$STORAGE_HEADROOM_MIB"
  printf "  RAM (Avail/Total)  : %d MiB / %d MiB (%.2f GiB / %.2f GiB) | Profile target: >= %d MiB\n" \
    "$mem_avail_mib" "$mem_total_mib" \
    "$(awk -v m="$mem_avail_mib" 'BEGIN{printf "%.2f", m/1024}')" \
    "$(awk -v m="$mem_total_mib" 'BEGIN{printf "%.2f", m/1024}')" \
    "$RECOMMENDED_RAM_MIB"

  # 1. Hard free-space gate
  if [[ "$free_mib" -lt "$REQUIRED_FREE_MIB" ]]; then
    die "Insufficient headset UFS space: ${free_mib} MiB free < ${REQUIRED_FREE_MIB} MiB required (includes ${STORAGE_HEADROOM_MIB} MiB safety headroom)."
  fi
  info "[PASS] Storage pre-check passed."

  # 2. MemAvailable XR RAM budget gate
  if [[ "$mem_avail_mib" -lt "$CRITICAL_RAM_FLOOR_MIB" ]]; then
    if [[ "$ALLOW_LOW_RAM" -eq 1 ]]; then
      warn "Critically low MemAvailable (${mem_avail_mib} MiB < ${CRITICAL_RAM_FLOOR_MIB} MiB), continuing due to --allow-low-ram."
    else
      die "Headset MemAvailable is critically low (${mem_avail_mib} MiB < ${CRITICAL_RAM_FLOOR_MIB} MiB floor). Close background Shared Space apps before pushing or pass --allow-low-ram."
    fi
  elif [[ "$mem_avail_mib" -lt "$RECOMMENDED_RAM_MIB" ]]; then
    if [[ "$STRICT_RAM" -eq 1 ]]; then
      die "Live MemAvailable (${mem_avail_mib} MiB) is below safe runtime target (${RECOMMENDED_RAM_MIB} MiB) for profile '$PROFILE' (--strict-ram active)."
    fi
    warn "Live MemAvailable (${mem_avail_mib} MiB) is below safe runtime target (${RECOMMENDED_RAM_MIB} MiB) for profile '$PROFILE'."
    warn "Staging weights to UFS is safe, but close heavy Shared Space windows (or switch to Full Space / unload other LLMs) before loading the model."
  else
    info "[PASS] MemAvailable pre-check passed (${mem_avail_mib} MiB >= ${RECOMMENDED_RAM_MIB} MiB)."
  fi
}

push_one_file() {
  local local_path="$1"
  local remote_path="$2"
  local expected_sha="${3:-}"

  if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "[dry-run] push: $local_path -> $remote_path"
    return 0
  fi

  [[ -f "$local_path" ]] || die "Local file missing before push: $local_path"
  local local_bytes
  local_bytes="$(file_bytes "$local_path")"

  if [[ "$FORCE_PUSH" -eq 0 ]]; then
    local remote_bytes
    remote_bytes="$("${ADB_CMD[@]}" shell "if [ -f '$remote_path' ]; then stat -c %s '$remote_path' 2>/dev/null || wc -c < '$remote_path'; else echo 0; fi" | tr -d '\r[:space:]')"
    if [[ "$remote_bytes" == "$local_bytes" ]]; then
      if [[ "$VERIFY_REMOTE" -eq 1 && -n "$expected_sha" ]]; then
        local remote_sha
        remote_sha="$("${ADB_CMD[@]}" shell "sha256sum '$remote_path' 2>/dev/null | awk '{print \$1}'" | tr -d '\r[:space:]')"
        if [[ "$remote_sha" == "$expected_sha" ]]; then
          info "[remote-ok] $remote_path (size + sha256 verified)"
          return 0
        fi
        warn "Remote SHA-256 mismatch on $remote_path; re-pushing."
      else
        info "[remote-ok] $remote_path (already $(format_mib "$local_bytes"); pass --force-push or --verify-remote to re-check)"
        return 0
      fi
    fi
  fi

  info "[push]     $(basename "$local_path") ($(format_mib "$local_bytes")) -> $remote_path"
  "${ADB_CMD[@]}" push "$local_path" "$remote_path"

  if [[ "$VERIFY_REMOTE" -eq 1 && -n "$expected_sha" ]]; then
    local post_sha
    post_sha="$("${ADB_CMD[@]}" shell "sha256sum '$remote_path' 2>/dev/null | awk '{print \$1}'" | tr -d '\r[:space:]')"
    if [[ "$post_sha" != "$expected_sha" ]]; then
      die "Remote SHA-256 mismatch after push for $remote_path (got $post_sha, expected $expected_sha)"
    fi
    info "[remote-sha256-ok] $remote_path"
  fi
}

push_selected_profile() {
  local dl_dir="$CACHE_DIR/downloads"
  local ex_dir="$CACHE_DIR/extracted"

  if [[ "$DRY_RUN" -eq 1 ]]; then
    echo ""
    echo "[dry-run] Remote directory layout under $REMOTE_DIR:"
  else
    echo ""
    info "Creating directories under $REMOTE_DIR..."
    local mk_dirs="'$REMOTE_DIR'"
    if include_speech; then
      mk_dirs="$mk_dirs '$REMOTE_DIR/speech/vad' '$REMOTE_DIR/speech/asr/$XASR_DIR' '$REMOTE_DIR/speech/asr/$SENSEVOICE_DIR' '$REMOTE_DIR/speech/speaker'"
    fi
    if include_mt; then
      mk_dirs="$mk_dirs '$REMOTE_DIR/mt'"
    fi
    if include_llm3b; then
      mk_dirs="$mk_dirs '$REMOTE_DIR/llm-3b'"
    fi
    "${ADB_CMD[@]}" shell "mkdir -p $mk_dirs"
  fi

  if include_speech; then
    push_one_file "$dl_dir/$TEN_VAD_FILE" "$REMOTE_DIR/speech/vad/$TEN_VAD_FILE" "$TEN_VAD_SHA256"
    push_one_file "$dl_dir/$SILERO_VAD_FILE" "$REMOTE_DIR/speech/vad/$SILERO_VAD_FILE" "$SILERO_VAD_SHA256"
    push_one_file "$dl_dir/$CAMPPLUS_FILE" "$REMOTE_DIR/speech/speaker/$CAMPPLUS_FILE" "$CAMPPLUS_SHA256"

    local f
    for f in encoder.int8.onnx decoder.onnx joiner.int8.onnx tokens.txt bpe.model; do
      push_one_file "$ex_dir/$XASR_DIR/$f" "$REMOTE_DIR/speech/asr/$XASR_DIR/$f" ""
    done
    for f in model.int8.onnx tokens.txt; do
      push_one_file "$ex_dir/$SENSEVOICE_DIR/$f" "$REMOTE_DIR/speech/asr/$SENSEVOICE_DIR/$f" ""
    done
  fi

  if include_mt; then
    push_one_file "$dl_dir/$HYMT_FILE" "$REMOTE_DIR/mt/$HYMT_FILE" "$HYMT_SHA256"
  fi

  if include_llm3b; then
    push_one_file "$dl_dir/$QWEN3B_FILE" "$REMOTE_DIR/llm-3b/$QWEN3B_FILE" "$QWEN3B_SHA256"
  fi

  push_one_file "$CACHE_DIR/SHA256SUMS.txt" "$REMOTE_DIR/SHA256SUMS.txt" ""

  if [[ "$DRY_RUN" -eq 0 ]]; then
    echo ""
    info "Remote staging summary ($REMOTE_DIR):"
    "${ADB_CMD[@]}" shell "du -sh '$REMOTE_DIR' '$REMOTE_DIR'/* 2>/dev/null || ls -lh '$REMOTE_DIR'"
  fi
}

main() {
  parse_args "$@"
  compute_profile_budgets
  print_plan

  local dl_dir="$CACHE_DIR/downloads"
  local ex_dir="$CACHE_DIR/extracted"
  local rt_dir="$CACHE_DIR/runtime"

  echo ""
  if include_speech; then
    verify_or_fetch "$dl_dir/$TEN_VAD_FILE" "$TEN_VAD_URL" "$TEN_VAD_SHA256" "$TEN_VAD_BYTES"
    verify_or_fetch "$dl_dir/$SILERO_VAD_FILE" "$SILERO_VAD_URL" "$SILERO_VAD_SHA256" "$SILERO_VAD_BYTES"
    verify_or_fetch "$dl_dir/$XASR_FILE" "$XASR_URL" "$XASR_SHA256" "$XASR_BYTES"
    verify_or_fetch "$dl_dir/$SENSEVOICE_FILE" "$SENSEVOICE_URL" "$SENSEVOICE_SHA256" "$SENSEVOICE_BYTES"
    verify_or_fetch "$dl_dir/$CAMPPLUS_FILE" "$CAMPPLUS_URL" "$CAMPPLUS_SHA256" "$CAMPPLUS_BYTES"

    if [[ "$VERIFY_ONLY" -eq 0 ]]; then
      extract_tarball "$dl_dir/$XASR_FILE" "$ex_dir" "$XASR_DIR/encoder.int8.onnx"
      extract_tarball "$dl_dir/$SENSEVOICE_FILE" "$ex_dir" "$SENSEVOICE_DIR/model.int8.onnx"
    fi
  fi

  if include_mt; then
    verify_or_fetch "$dl_dir/$HYMT_FILE" "$HYMT_URL" "$HYMT_SHA256" "$HYMT_BYTES"
  fi

  if include_llm3b; then
    verify_or_fetch "$dl_dir/$QWEN3B_FILE" "$QWEN3B_URL" "$QWEN3B_SHA256" "$QWEN3B_BYTES"
  fi

  if [[ "$WITH_AAR" -eq 1 ]]; then
    verify_or_fetch "$rt_dir/$AAR_FILE" "$AAR_URL" "$AAR_SHA256" "$AAR_BYTES"
  fi

  write_checksum_ledger

  if [[ "$DO_PUSH" -eq 1 ]]; then
    resolve_adb_target
    run_headset_prechecks
    push_selected_profile
  elif [[ "$DRY_RUN" -eq 0 && "$VERIFY_ONLY" -eq 0 ]]; then
    echo ""
    info "Cache ready in $CACHE_DIR. Run again with '--profile $PROFILE --push' to stage onto Space Pro ($REMOTE_DIR)."
  fi

  if [[ "$DRY_RUN" -eq 1 ]]; then
    echo ""
    info "Dry-run complete (no files downloaded, modified, or pushed)."
  fi
}

main "$@"
