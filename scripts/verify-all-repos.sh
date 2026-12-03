#!/usr/bin/env bash
set -euo pipefail

# PICO Space Pro Ecosystem Multi-Repo Verification Suite
#
# Runs clean build, unit test, PICO OS 6 spatial-lint, Android 16 16 KB ELF alignment,
# and zero-leak security checks across ANY subset of the 8 ecosystem repos found locally:
#   pico-space-pro-kit, open-lark, persona, buffin,
#   netsight-mr, holovoice-xr, gazedrop-xr, neon-coaster-xr
#
# Missing repos are cleanly reported as NOT_FOUND and skipped (never fail just because a
# user only cloned a subset of the ecosystem).
#
# Usage:
#   ./scripts/verify-all-repos.sh [options]
#
# Options:
#   --repos <csv>          Comma-separated repo subset to check (default: all 8 known repos)
#   --repos-root <dir>     Extra parent directory to search for sibling repos (repeatable)
#   --checks <csv>         Subset of checks: build,test,lint,16kb,audit (default: all)
#   --skip-build           Skip build steps (shortcut to drop 'build' from --checks)
#   --skip-android         Skip Android Gradle build/test steps (fast host/web/Go/lint/audit)
#   --fast                 Shortcut for --skip-build --skip-android (runs fast test/lint/16kb/audit)
#   --no-strict-lint       Run spatial-lint without --strict (fail only on errors, not warnings)
#   --fail-fast            Stop immediately on the first failed check
#   --dry-run              Show detected repos and planned checks without executing commands
#   --no-color             Disable ANSI colors (also honors NO_COLOR)
#   -h, --help             Show this help message

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SPATIAL_LINT="$ROOT_DIR/tools/spatial-lint/cli.mjs"

ALL_REPOS=(
  "pico-space-pro-kit"
  "open-lark"
  "persona"
  "buffin"
  "netsight-mr"
  "holovoice-xr"
  "gazedrop-xr"
  "neon-coaster-xr"
)

SELECTED_REPOS=()
EXTRA_ROOTS=()
RUN_BUILD=1
RUN_TEST=1
RUN_LINT=1
RUN_16KB=1
RUN_AUDIT=1
SKIP_ANDROID=0
STRICT_LINT=1
FAIL_FAST=0
DRY_RUN=0
NO_COLOR_FLAG=0

if [[ -n "${NO_COLOR:-}" || ! -t 1 ]]; then
  NO_COLOR_FLAG=1
fi

while [[ $# -gt 0 ]]; do
  case "$1" in
    --repos)
      IFS=',' read -r -a _parsed_repos <<< "${2:?missing value for --repos}"
      for r in "${_parsed_repos[@]}"; do
        r_clean="$(printf '%s' "$r" | tr -d '[:space:]')"
        [[ -n "$r_clean" ]] && SELECTED_REPOS+=("$r_clean")
      done
      shift 2
      ;;
    --repos-root)
      EXTRA_ROOTS+=("${2:?missing value for --repos-root}")
      shift 2
      ;;
    --checks)
      RUN_BUILD=0; RUN_TEST=0; RUN_LINT=0; RUN_16KB=0; RUN_AUDIT=0
      IFS=',' read -r -a _parsed_checks <<< "${2:?missing value for --checks}"
      for c in "${_parsed_checks[@]}"; do
        case "$(printf '%s' "$c" | tr -d '[:space:]' | tr '[:upper:]' '[:lower:]')" in
          all)   RUN_BUILD=1; RUN_TEST=1; RUN_LINT=1; RUN_16KB=1; RUN_AUDIT=1 ;;
          build) RUN_BUILD=1 ;;
          test)  RUN_TEST=1 ;;
          lint)  RUN_LINT=1 ;;
          16kb)  RUN_16KB=1 ;;
          audit) RUN_AUDIT=1 ;;
          "") ;;
          *)
            echo "Unknown check '$c' (valid: all, build, test, lint, 16kb, audit)." >&2
            exit 2
            ;;
        esac
      done
      shift 2
      ;;
    --skip-build)
      RUN_BUILD=0
      shift
      ;;
    --skip-android)
      SKIP_ANDROID=1
      shift
      ;;
    --fast)
      RUN_BUILD=0
      SKIP_ANDROID=1
      shift
      ;;
    --no-strict-lint)
      STRICT_LINT=0
      shift
      ;;
    --fail-fast)
      FAIL_FAST=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    --no-color)
      NO_COLOR_FLAG=1
      shift
      ;;
    -h|--help)
      sed -n '3,29p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "Unknown option: $1 (run with --help for usage)" >&2
      exit 2
      ;;
  esac
done

if [[ "${#SELECTED_REPOS[@]}" -eq 0 ]]; then
  SELECTED_REPOS=("${ALL_REPOS[@]}")
fi

if [[ "$NO_COLOR_FLAG" -eq 0 ]]; then
  C_RESET=$'\033[0m'
  C_BOLD=$'\033[1m'
  C_CYAN=$'\033[36m'
  C_GREEN=$'\033[32m'
  C_YELLOW=$'\033[33m'
  C_RED=$'\033[31m'
else
  C_RESET=""
  C_BOLD=""
  C_CYAN=""
  C_GREEN=""
  C_YELLOW=""
  C_RED=""
fi

# Auto-detect ANDROID_HOME and JAVA_HOME cleanly using $HOME / standard locations only.
if [[ -z "${ANDROID_HOME:-}" ]]; then
  for sdk_cand in "$HOME/Library/Android/sdk" "$HOME/Android/Sdk"; do
    if [[ -d "$sdk_cand" ]]; then
      export ANDROID_HOME="$sdk_cand"
      break
    fi
  done
fi

if [[ -z "${JAVA_HOME:-}" ]]; then
  for jcand in "$HOME"/.local/share/mise/installs/java/temurin-21* "$HOME"/.local/share/mise/installs/java/*21*; do
    if [[ -d "$jcand" && -x "$jcand/bin/java" ]]; then
      export JAVA_HOME="$jcand"
      break
    fi
  done
  if [[ -z "${JAVA_HOME:-}" && -x /usr/libexec/java_home ]]; then
    JAVA_HOME="$(/usr/libexec/java_home -v 21 2>/dev/null || /usr/libexec/java_home -v 17 2>/dev/null || true)"
    [[ -n "$JAVA_HOME" ]] && export JAVA_HOME
  fi
fi

ZIPALIGN_BIN=""
if command -v zipalign >/dev/null 2>&1; then
  ZIPALIGN_BIN="$(command -v zipalign)"
elif [[ -n "${ANDROID_HOME:-}" && -d "$ANDROID_HOME/build-tools" ]]; then
  ZIPALIGN_BIN="$(find "$ANDROID_HOME/build-tools" -name zipalign -type f 2>/dev/null | sort -V | tail -n 1 || true)"
fi

log_header() {
  printf '\n%s=== %s ===%s\n' "$C_CYAN" "$1" "$C_RESET"
}
log_info() { printf '%s[INFO]%s %s\n' "$C_CYAN" "$C_RESET" "$*"; }
log_pass() { printf '%s[PASS]%s %s\n' "$C_GREEN" "$C_RESET" "$*"; }
log_skip() { printf '%s[SKIP]%s %s\n' "$C_YELLOW" "$C_RESET" "$*"; }
log_fail() { printf '%s[FAIL]%s %s\n' "$C_RED" "$C_RESET" "$*" >&2; }

find_repo_dir() {
  local name="$1"
  if [[ "$name" == "pico-space-pro-kit" ]]; then
    printf '%s' "$ROOT_DIR"
    return 0
  fi
  local candidates=()
  local extra=""
  for extra in "${EXTRA_ROOTS[@]+"${EXTRA_ROOTS[@]}"}"; do
    [[ -n "$extra" ]] && candidates+=("$extra/$name")
  done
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

# Pure-Python Android 16 16 KB ELF PT_LOAD (0x4000) & uncompressed ZIP offset verifier
# Works cross-platform even without Android build-tools; runs alongside zipalign when available.
verify_apk_16kb() {
  local apk_path="$1"
  if [[ ! -f "$apk_path" ]]; then
    return 2
  fi
  if [[ -n "$ZIPALIGN_BIN" ]]; then
    if ! "$ZIPALIGN_BIN" -c -P 16 4 "$apk_path" >/dev/null 2>&1; then
      log_fail "zipalign -c -P 16 4 failed: $apk_path"
      return 1
    fi
  fi
  if command -v python3 >/dev/null 2>&1; then
    python3 - "$apk_path" <<'PYEOF'
import struct
import sys
import zipfile

apk_path = sys.argv[1]
issues = []
so_count = 0
has_arm64 = False
has_32bit = False

with zipfile.ZipFile(apk_path, "r") as zf:
    for info in zf.infolist():
        name = info.filename
        if not name.startswith("lib/") or not name.endswith(".so"):
            continue
        parts = name.split("/")
        if len(parts) < 3:
            continue
        abi = parts[1]
        so_count += 1
        if abi == "arm64-v8a":
            has_arm64 = True
        elif abi in ("armeabi-v7a", "armeabi", "x86"):
            has_32bit = True
        if abi != "arm64-v8a":
            continue

        # Check ZIP data offset for uncompressed (STORED) native libraries
        if info.compress_type == zipfile.ZIP_STORED:
            with open(apk_path, "rb") as raw_f:
                raw_f.seek(info.header_offset)
                lhdr = raw_f.read(30)
                if len(lhdr) == 30 and lhdr[:4] == b"PK\x03\x04":
                    _, _, _, _, _, _, _, _, _, fname_len, extra_len = struct.unpack("<4sHHHHHIIIHH", lhdr)
                    data_off = info.header_offset + 30 + fname_len + extra_len
                    if data_off % 16384 != 0:
                        issues.append(f"{name}: stored at ZIP offset {data_off} (not 16 KB aligned)")

        # Parse ELF64 PT_LOAD p_align
        data = zf.read(info)
        if len(data) < 64 or data[:4] != b"\x7fELF":
            issues.append(f"{name}: invalid ELF header")
            continue
        ei_class = data[4]
        ei_data = data[5]
        if ei_class != 2 or ei_data != 1:
            issues.append(f"{name}: not 64-bit little-endian ELF (class={ei_class}, data={ei_data})")
            continue
        e_machine = struct.unpack_from("<H", data, 18)[0]
        if e_machine != 183:  # EM_AARCH64
            issues.append(f"{name}: expected EM_AARCH64 (183), got {e_machine}")
            continue
        e_phoff = struct.unpack_from("<Q", data, 32)[0]
        e_phentsize, e_phnum = struct.unpack_from("<HH", data, 54)
        for idx in range(e_phnum):
            off = e_phoff + idx * e_phentsize
            if off + 56 > len(data):
                break
            p_type = struct.unpack_from("<I", data, off)[0]
            if p_type != 1:  # PT_LOAD
                continue
            p_align = struct.unpack_from("<Q", data, off + 48)[0]
            if p_align < 0x4000 or (p_align % 0x4000) != 0:
                issues.append(f"{name}: PT_LOAD#{idx} p_align=0x{p_align:x} (< 0x4000)")

if has_32bit and not has_arm64:
    issues.append("APK contains only 32-bit native libraries and no arm64-v8a")

if issues:
    for item in issues:
        print(f"  [16KB-ELF FAIL] {item}", file=sys.stderr)
    sys.exit(1)
print(f"  [16KB-ELF OK] {apk_path} (arm64-v8a .so checked={so_count})")
PYEOF
    return $?
  fi
  return 0
}

# Generic zero-leak audit across git-tracked + untracked non-ignored files (or specific subpaths).
# Note: regex patterns use character classes so this script never triggers zero-leak-audit.sh itself.
generic_zero_leak_audit() {
  local repo_dir="$1"
  shift
  local subpaths=("$@")

  python3 - "$repo_dir" "${subpaths[@]+"${subpaths[@]}"}" <<'PYEOF'
import os
import re
import subprocess
import sys
from pathlib import Path

repo_dir = Path(sys.argv[1]).resolve()
subpaths = sys.argv[2:]

patterns = [
    ("PICO hardware serial", re.compile(r"PB311" + r"0[A-Z0-9]{6,}")),
    ("Tailscale CGNAT IPv4", re.compile(r"\b10" + r"0\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\.[0-9]{1,3}\.[0-9]{1,3}\b")),
    ("RFC1918 private IPv4", re.compile(r"\b(19" + r"2\.168\.[0-9]{1,3}\.[0-9]{1,3}|1" + r"0\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}|17" + r"2\.(1[6-9]|2[0-9]|3[01])\.[0-9]{1,3}\.[0-9]{1,3})\b")),
    ("API token / key", re.compile(r"(gh" + r"p_|gh" + r"o_|github_pat" + r"_|tskey" + r"-|sk" + r"-[A-Za-z0-9]{16,})")),
    ("Private / SSH key material", re.compile(r"BEGIN (RSA |OPENSSH |EC |DSA )?PRIVATE" + r" KEY|ssh-(ed25519|rsa) AAA" + r"A")),
]

skip_names = {"zero-leak-audit.sh", "zero-leak-audit.py", "zero_leak_audit.py", "privacy_check.py", "check-secrets.mjs", "verify-all-repos.sh"}
skip_exts = {".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".apk", ".aar", ".jar", ".so", ".onnx", ".gguf", ".bin", ".zip", ".gz", ".mp4", ".flv", ".pdf", ".ttf", ".otf", ".woff", ".woff2"}

cmd = ["git", "-C", str(repo_dir), "ls-files", "--cached", "--others", "--exclude-standard", "-z"]
if subpaths:
    cmd.append("--")
    cmd.extend(subpaths)

res = subprocess.run(cmd, capture_output=True)
if res.returncode != 0:
    print(f"  [AUDIT WARN] git ls-files failed in {repo_dir}", file=sys.stderr)
    sys.exit(0)

files = [f.decode("utf-8", errors="ignore") for f in res.stdout.split(b"\0") if f]
hits = []

for rel in files:
    p = repo_dir / rel
    if not p.is_file():
        continue
    if p.name in skip_names or p.suffix.lower() in skip_exts:
        continue
    try:
        raw = p.read_bytes()
    except OSError:
        continue
    if b"\x00" in raw[:4096]:
        continue
    text = raw.decode("utf-8", errors="ignore")
    for lineno, line in enumerate(text.splitlines(), 1):
        for label, rx in patterns:
            if rx.search(line):
                hits.append(f"{rel}:{lineno} ({label})")

if hits:
    print(f"  [AUDIT FAIL] Found {len(hits)} potential leak(s) in {repo_dir.name} (contents suppressed):", file=sys.stderr)
    for h in hits[:25]:
        print(f"    {h}", file=sys.stderr)
    sys.exit(1)

print(f"  [AUDIT OK] {repo_dir.name}: {len(files)} file(s) scanned, 0 leaks.")
PYEOF
}

run_spatial_lint_targets() {
  local repo_dir="$1"
  shift
  local targets=()
  local t=""
  for t in "$@"; do
    [[ -e "$repo_dir/$t" ]] && targets+=("$repo_dir/$t")
  done
  if [[ "${#targets[@]}" -eq 0 ]]; then
    return 2
  fi
  if ! command -v node >/dev/null 2>&1 || [[ ! -f "$SPATIAL_LINT" ]]; then
    log_skip "node or tools/spatial-lint/cli.mjs unavailable"
    return 2
  fi
  local lint_args=()
  [[ "$STRICT_LINT" -eq 1 ]] && lint_args+=(--strict)
  node "$SPATIAL_LINT" "${lint_args[@]}" "${targets[@]}"
}

run_gradle_if_ready() {
  local gradle_dir="$1"
  shift
  if [[ "$SKIP_ANDROID" -eq 1 ]]; then
    return 2
  fi
  if [[ ! -x "$gradle_dir/gradlew" ]]; then
    return 2
  fi
  if [[ -z "${ANDROID_HOME:-}" || ! -d "${ANDROID_HOME:-}" ]]; then
    log_skip "ANDROID_HOME not found; skipping Gradle in $gradle_dir"
    return 2
  fi
  (cd "$gradle_dir" && ./gradlew "$@" --no-daemon)
}

run_apk_check_set() {
  local checked=0
  local failed=0
  local apk=""
  for apk in "$@"; do
    if [[ -f "$apk" ]]; then
      checked=$((checked + 1))
      if ! verify_apk_16kb "$apk"; then
        failed=1
      fi
    fi
  done
  if [[ "$checked" -eq 0 ]]; then
    return 2
  fi
  return "$failed"
}

SUMMARY_ROWS=()
TOTAL_FOUND=0
TOTAL_FAILED=0

record_repo_result() {
  SUMMARY_ROWS+=("$1|$2|$3|$4|$5|$6")
}

check_and_record() {
  local rc="$1"
  if [[ "$rc" -eq 0 ]]; then
    printf 'PASS'
  elif [[ "$rc" -eq 2 ]]; then
    printf 'SKIP'
  else
    TOTAL_FAILED=$((TOTAL_FAILED + 1))
    printf 'FAIL'
  fi
}

maybe_fail_fast() {
  if [[ "$FAIL_FAST" -eq 1 && "$TOTAL_FAILED" -gt 0 ]]; then
    log_fail "Stopping early (--fail-fast)."
    exit 1
  fi
}

# ==============================================================================
# Per-Repo Verification Dispatch
# ==============================================================================
verify_repo() {
  local repo="$1"
  local dir=""
  if ! dir="$(find_repo_dir "$repo")"; then
    log_skip "$repo — not found locally (skipped)"
    record_repo_result "$repo" "NOT_FOUND" "-" "-" "-" "-"
    return 0
  fi

  TOTAL_FOUND=$((TOTAL_FOUND + 1))
  log_header "$repo ($dir)"

  local st_build="SKIP" st_test="SKIP" st_lint="SKIP" st_16kb="SKIP" st_audit="SKIP"
  local rc=0

  if [[ "$DRY_RUN" -eq 1 ]]; then
    [[ "$RUN_BUILD" -eq 1 ]] && st_build="PLANNED"
    [[ "$RUN_TEST"  -eq 1 ]] && st_test="PLANNED"
    [[ "$RUN_LINT"  -eq 1 ]] && st_lint="PLANNED"
    [[ "$RUN_16KB"  -eq 1 ]] && st_16kb="PLANNED"
    [[ "$RUN_AUDIT" -eq 1 ]] && st_audit="PLANNED"
    log_info "[dry-run] Would run checks: build=$st_build test=$st_test lint=$st_lint 16kb=$st_16kb audit=$st_audit"
    record_repo_result "$repo" "$st_build" "$st_test" "$st_lint" "$st_16kb" "$st_audit"
    return 0
  fi

  case "$repo" in
    pico-space-pro-kit)
      if [[ "$RUN_BUILD" -eq 1 ]]; then
        if command -v go >/dev/null 2>&1; then
          rc=0; (cd "$dir" && make build) || rc=1
          st_build="$(check_and_record "$rc")"; maybe_fail_fast
        fi
      fi
      if [[ "$RUN_TEST" -eq 1 ]]; then
        rc=0
        (
          cd "$dir"
          if command -v go >/dev/null 2>&1; then
            go vet ./...
            go test -race ./...
          fi
          if command -v npm >/dev/null 2>&1; then
            npm --prefix tools/spatial-lint test
          fi
          for s in scripts/*.sh; do bash -n "$s"; done
          if command -v python3 >/dev/null 2>&1; then
            python3 -B -m py_compile examples/spatialml-litert/inspect_litert_pipeline.py
          fi
        ) || rc=1
        st_test="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_LINT" -eq 1 ]]; then
        rc=0; run_spatial_lint_targets "$dir" examples || rc=$?
        st_lint="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_16KB" -eq 1 ]]; then
        rc=0
        run_apk_check_set \
          "$dir/examples/spatial-compose-kotlin/app/build/outputs/apk/debug/app-debug.apk" \
          "$dir/examples/controller-tracker-harness/app/build/outputs/apk/debug/app-debug.apk" || rc=$?
        st_16kb="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_AUDIT" -eq 1 ]]; then
        rc=0; (cd "$dir" && ./scripts/zero-leak-audit.sh) || rc=1
        st_audit="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      ;;

    open-lark)
      if [[ "$RUN_BUILD" -eq 1 ]]; then
        rc=0; run_gradle_if_ready "$dir/android/spacepro" :app:assembleDebug || rc=$?
        st_build="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_TEST" -eq 1 ]]; then
        rc=0; run_gradle_if_ready "$dir/android/spacepro" :app:testDebugUnitTest || rc=$?
        st_test="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_LINT" -eq 1 ]]; then
        rc=0; run_spatial_lint_targets "$dir" android/spacepro || rc=$?
        st_lint="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_16KB" -eq 1 ]]; then
        rc=0
        run_apk_check_set \
          "$dir/android/spacepro/app/build/outputs/apk/debug/app-debug.apk" \
          "$dir/android/spacepro/app/build/outputs/apk/release/app-release.apk" || rc=$?
        st_16kb="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_AUDIT" -eq 1 ]]; then
        rc=0
        generic_zero_leak_audit "$dir" android/spacepro scripts/spacepro-provision-local.sh docs/pico-space-pro.md || rc=1
        st_audit="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      ;;

    persona)
      if [[ "$RUN_BUILD" -eq 1 ]]; then
        rc=0; run_gradle_if_ready "$dir/android" :spacepro:assembleDebug || rc=$?
        st_build="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_TEST" -eq 1 ]]; then
        rc=0; run_gradle_if_ready "$dir/android" :spacepro:testDebugUnitTest || rc=$?
        st_test="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_LINT" -eq 1 ]]; then
        rc=0; run_spatial_lint_targets "$dir" android/spacepro || rc=$?
        st_lint="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_16KB" -eq 1 ]]; then
        rc=0
        run_apk_check_set \
          "$dir/android/spacepro/build/outputs/apk/debug/spacepro-debug.apk" \
          "$dir/android/spacepro/build/outputs/apk/release/spacepro-release.apk" || rc=$?
        st_16kb="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_AUDIT" -eq 1 ]]; then
        rc=0
        if [[ -f "$dir/scripts/privacy_check.py" ]] && command -v python3 >/dev/null 2>&1; then
          (cd "$dir" && python3 scripts/privacy_check.py) || rc=1
        fi
        if [[ "$rc" -eq 0 ]]; then
          generic_zero_leak_audit "$dir" android/spacepro scripts/spacepro-auto-pair.sh || rc=1
        fi
        st_audit="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      ;;

    buffin)
      local pkg_runner="npm"
      command -v bun >/dev/null 2>&1 && pkg_runner="bun"
      if [[ "$RUN_BUILD" -eq 1 ]]; then
        rc=0
        if [[ -f "$dir/apps/spatial/package.json" ]]; then
          (cd "$dir/apps/spatial" && "$pkg_runner" run build) || rc=1
        fi
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 ]]; then
          run_gradle_if_ready "$dir/apps/pico-apk" :app:assembleDebug || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
        fi
        st_build="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_TEST" -eq 1 ]]; then
        rc=0
        if [[ -f "$dir/apps/spatial/package.json" ]]; then
          (cd "$dir/apps/spatial" && "$pkg_runner" run typecheck && "$pkg_runner" run test) || rc=1
        fi
        if [[ "$rc" -eq 0 && -f "$dir/scripts/check-cjk.mjs" ]] && command -v node >/dev/null 2>&1; then
          (cd "$dir" && node scripts/check-cjk.mjs) || rc=1
        fi
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 ]]; then
          run_gradle_if_ready "$dir/apps/pico-apk" :app:testDebugUnitTest || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
        fi
        st_test="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_LINT" -eq 1 ]]; then
        rc=0; run_spatial_lint_targets "$dir" apps/spatial apps/pico-apk || rc=$?
        st_lint="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_16KB" -eq 1 ]]; then
        rc=0
        run_apk_check_set \
          "$dir/apps/pico-apk/app/build/outputs/apk/debug/app-debug.apk" \
          "$dir/apps/pico-apk/app/build/outputs/apk/release/app-release.apk" || rc=$?
        st_16kb="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_AUDIT" -eq 1 ]]; then
        rc=0
        if [[ -f "$dir/scripts/check-secrets.mjs" ]] && command -v node >/dev/null 2>&1; then
          (cd "$dir" && node scripts/check-secrets.mjs) || rc=1
        fi
        if [[ "$rc" -eq 0 ]]; then
          generic_zero_leak_audit "$dir" apps/spatial apps/pico-apk scripts/spacepro-auto-pair.sh || rc=1
        fi
        st_audit="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      ;;

    netsight-mr)
      if [[ "$RUN_BUILD" -eq 1 ]]; then
        rc=0
        (
          cd "$dir"
          if command -v go >/dev/null 2>&1 && [[ -d bridge ]]; then (cd bridge && go build ./...); fi
          if command -v npm >/dev/null 2>&1 && [[ -f web/package.json ]]; then (cd web && npm run build); fi
        ) || rc=1
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 ]]; then
          run_gradle_if_ready "$dir/android" assembleDebug || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
        fi
        st_build="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_TEST" -eq 1 ]]; then
        rc=0
        (
          cd "$dir"
          if command -v go >/dev/null 2>&1 && [[ -d bridge ]]; then (cd bridge && go vet ./... && go test -race -count=1 ./...); fi
          if command -v npm >/dev/null 2>&1 && [[ -f web/package.json ]]; then (cd web && npm test && npx tsc --noEmit); fi
        ) || rc=1
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 ]]; then
          run_gradle_if_ready "$dir/android" testDebugUnitTest || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
        fi
        st_test="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_LINT" -eq 1 ]]; then
        rc=0; run_spatial_lint_targets "$dir" web android || rc=$?
        st_lint="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_16KB" -eq 1 ]]; then
        rc=0
        run_apk_check_set \
          "$dir/android/app/build/outputs/apk/debug/app-debug.apk" \
          "$dir/android/app/build/outputs/apk/release/app-release.apk" || rc=$?
        st_16kb="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_AUDIT" -eq 1 ]]; then
        rc=0
        if [[ -f "$dir/.github/scripts/zero_leak_audit.py" ]] && command -v python3 >/dev/null 2>&1; then
          (cd "$dir" && python3 .github/scripts/zero_leak_audit.py) || rc=1
        else
          generic_zero_leak_audit "$dir" || rc=1
        fi
        st_audit="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      ;;

    holovoice-xr)
      local hv_aar_ready=0
      if compgen -G "$dir/android/app/libs/sherpa-onnx*.aar" >/dev/null 2>&1; then
        hv_aar_ready=1
      fi
      if [[ "$RUN_BUILD" -eq 1 ]]; then
        rc=0
        (
          cd "$dir"
          if command -v go >/dev/null 2>&1 && [[ -d engine ]]; then (cd engine && go build ./...); fi
          if command -v npm >/dev/null 2>&1 && [[ -f web/package.json ]]; then (cd web && npm run build); fi
        ) || rc=1
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 ]]; then
          if [[ "$hv_aar_ready" -eq 1 ]]; then
            run_gradle_if_ready "$dir/android" assembleDebug || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
          else
            log_skip "holovoice-xr android/app/libs/sherpa-onnx*.aar missing (run ./scripts/push-offline-models.sh --with-aar --download-only)"
          fi
        fi
        st_build="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_TEST" -eq 1 ]]; then
        rc=0
        (
          cd "$dir"
          if command -v go >/dev/null 2>&1 && [[ -d engine ]]; then (cd engine && go vet ./... && go test -race -count=1 ./...); fi
          if command -v python3 >/dev/null 2>&1 && [[ -d engine/local_asr/tests ]]; then
            (cd engine/local_asr && python3 -B -m unittest discover -s tests)
          fi
          if command -v npm >/dev/null 2>&1 && [[ -f web/package.json ]]; then (cd web && npm test && npm run typecheck); fi
        ) || rc=1
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 && "$hv_aar_ready" -eq 1 ]]; then
          run_gradle_if_ready "$dir/android" testDebugUnitTest || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
        fi
        st_test="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_LINT" -eq 1 ]]; then
        rc=0; run_spatial_lint_targets "$dir" web android || rc=$?
        st_lint="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_16KB" -eq 1 ]]; then
        rc=0
        run_apk_check_set \
          "$dir/android/app/build/outputs/apk/debug/app-debug.apk" \
          "$dir/android/app/build/outputs/apk/release/app-release.apk" || rc=$?
        st_16kb="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_AUDIT" -eq 1 ]]; then
        rc=0
        if [[ -f "$dir/Makefile" ]] && grep -q '^audit:' "$dir/Makefile"; then
          (cd "$dir" && make audit) || rc=1
        else
          generic_zero_leak_audit "$dir" || rc=1
        fi
        st_audit="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      ;;

    gazedrop-xr)
      if [[ "$RUN_BUILD" -eq 1 ]]; then
        rc=0
        (
          cd "$dir"
          if command -v go >/dev/null 2>&1 && [[ -d daemon ]]; then (cd daemon && go build ./...); fi
          if command -v npm >/dev/null 2>&1 && [[ -f web/package.json ]]; then (cd web && npm run build); fi
        ) || rc=1
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 ]]; then
          run_gradle_if_ready "$dir/android" assembleDebug || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
        fi
        st_build="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_TEST" -eq 1 ]]; then
        rc=0
        (
          cd "$dir"
          if command -v go >/dev/null 2>&1 && [[ -d daemon ]]; then (cd daemon && go vet ./... && go test -race -count=1 ./...); fi
        ) || rc=1
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 ]]; then
          run_gradle_if_ready "$dir/android" testDebugUnitTest || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
        fi
        st_test="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_LINT" -eq 1 ]]; then
        rc=0; run_spatial_lint_targets "$dir" android web || rc=$?
        st_lint="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_16KB" -eq 1 ]]; then
        rc=0
        run_apk_check_set \
          "$dir/android/app/build/outputs/apk/debug/app-debug.apk" \
          "$dir/android/app/build/outputs/apk/release/app-release.apk" || rc=$?
        st_16kb="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_AUDIT" -eq 1 ]]; then
        rc=0
        if [[ -f "$dir/scripts/zero-leak-audit.py" ]] && command -v python3 >/dev/null 2>&1; then
          (cd "$dir" && python3 scripts/zero-leak-audit.py) || rc=1
        else
          generic_zero_leak_audit "$dir" || rc=1
        fi
        st_audit="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      ;;

    neon-coaster-xr)
      if [[ "$RUN_BUILD" -eq 1 ]]; then
        rc=0
        if command -v npm >/dev/null 2>&1 && [[ -f "$dir/game/package.json" ]]; then
          (cd "$dir/game" && npm run build) || rc=1
        fi
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 ]]; then
          run_gradle_if_ready "$dir/android" assembleDebug || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
        fi
        st_build="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_TEST" -eq 1 ]]; then
        rc=0
        if command -v npm >/dev/null 2>&1 && [[ -f "$dir/game/package.json" ]]; then
          (cd "$dir/game" && npm run typecheck && npm test) || rc=1
        fi
        if [[ "$rc" -eq 0 && "$SKIP_ANDROID" -eq 0 ]]; then
          run_gradle_if_ready "$dir/android" testDebugUnitTest || { local grc=$?; [[ "$grc" -eq 2 ]] || rc=1; }
        fi
        st_test="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_LINT" -eq 1 ]]; then
        rc=0; run_spatial_lint_targets "$dir" android || rc=$?
        st_lint="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_16KB" -eq 1 ]]; then
        rc=0
        run_apk_check_set \
          "$dir/android/app/build/outputs/apk/debug/app-debug.apk" \
          "$dir/android/app/build/outputs/apk/release/app-release.apk" || rc=$?
        st_16kb="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      if [[ "$RUN_AUDIT" -eq 1 ]]; then
        rc=0; generic_zero_leak_audit "$dir" || rc=1
        st_audit="$(check_and_record "$rc")"; maybe_fail_fast
      fi
      ;;

    *)
      log_fail "Unknown ecosystem repo name '$repo'. Valid names: ${ALL_REPOS[*]}"
      TOTAL_FAILED=$((TOTAL_FAILED + 1))
      record_repo_result "$repo" "FAIL" "-" "-" "-" "-"
      return 0
      ;;
  esac

  record_repo_result "$repo" "$st_build" "$st_test" "$st_lint" "$st_16kb" "$st_audit"
}

for r in "${SELECTED_REPOS[@]}"; do
  verify_repo "$r"
done

# ==============================================================================
# Final Matrix Report
# ==============================================================================
printf '\n%s================================================================================%s\n' "$C_CYAN" "$C_RESET"
printf '%sPICO Space Pro Ecosystem Verification Matrix%s\n' "$C_BOLD" "$C_RESET"
printf '%s================================================================================%s\n' "$C_CYAN" "$C_RESET"
printf '%-20s %-10s %-10s %-13s %-10s %-10s\n' "REPOSITORY" "BUILD" "TEST" "SPATIAL-LINT" "16KB-ELF" "ZERO-LEAK"
printf '%-20s %-10s %-10s %-13s %-10s %-10s\n' "--------------------" "----------" "----------" "-------------" "----------" "----------"

for row in "${SUMMARY_ROWS[@]}"; do
  IFS='|' read -r r_name r_build r_test r_lint r_16k r_audit <<< "$row"
  printf '%-20s %-10s %-10s %-13s %-10s %-10s\n' "$r_name" "$r_build" "$r_test" "$r_lint" "$r_16k" "$r_audit"
done

printf '\nFound repos: %d/%d | Failed check(s): %d\n' "$TOTAL_FOUND" "${#SELECTED_REPOS[@]}" "$TOTAL_FAILED"

if [[ "$TOTAL_FOUND" -eq 0 ]]; then
  log_fail "No target ecosystem repositories found locally. Pass --repos-root <dir>."
  exit 2
fi

if [[ "$TOTAL_FAILED" -gt 0 ]]; then
  exit 1
fi

log_pass "All executed ecosystem verification checks passed!"
