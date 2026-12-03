#!/usr/bin/env bash
#
# license-audit.sh — read-only asset-ledger coverage and trademark-term audit.
#
# Given a repository path this script performs two checks and prints tables:
#
#   1. Asset ledger coverage.
#      Lists asset files with extensions
#        png jpg jpeg webp glb gltf hdr ogg wav mp3 ttf otf
#      whose file basename is NOT referenced by any asset ledger found in the
#      scanned tree. Ledger file name families (case-insensitive):
#        ASSET_CREDITS*.md, CREDITS.json, CREDITS.md, CREDITS.txt,
#        LICENSE_NOTES*, THIRD_PARTY_NOTICES*, third-party-notices*
#      A file counts as credited when its basename occurs (case-insensitive,
#      fixed string) anywhere in the concatenated ledger contents.
#
#   2. Trademark / IP term scan.
#      Scans text and code files (grep -I skips binary files) for a
#      configurable fixed-string term list, case-insensitive. With --apk the
#      extracted APK is additionally scanned through `strings` on binary
#      entries (classes*.dex, resources.arsc, *.so, jars, fonts, media, ...).
#
#   3. Optional APK audit (--apk <file>).
#      The APK is unzipped (or extracted with tar) into a private mktemp
#      directory and the same two checks run against the extracted tree.
#
# Read-only with respect to the target repository: every write happens inside a
# private mktemp working directory (term list, file lists, extracted APK).
#
# Exit codes:
#   0  no findings (every asset is ledger-referenced and no term hits)
#   1  findings present (uncredited assets and/or trademark hits)
#   2  usage or environment error (bad path, missing APK, empty word list)
#
# Usage:
#   scripts/license-audit.sh [options] <repo-path>
#
# Options:
#   -w, --words-file <file>  Term list, one fixed string per line. Lines whose
#                            first non-space character is '#' and blank lines
#                            are ignored. Also honored via
#                            LICENSE_AUDIT_WORDS_FILE.
#       --apk <apk-file>     Also audit an APK: extract to temp and scan.
#   -h, --help               Show this help.
#
# The built-in default term list is the task-specified list plus the
# documented variant 岐路司 (U+5C90) recorded in docs/IP_RENAME_MAP.md:59.
# The fuller core word list (荒坂/三体/Sophon/ctOS identifiers/...) is kept in
# docs/IP_RENAME_MAP.md section 1 and can be passed with --words-file.
#
# Known limits (see docs/ASSET_LICENSE_POLICY.md section 9.4): this script does
# not perform OCR, image/video frame inspection, audio fingerprinting, or
# Android binary-XML/arsc decoding beyond `strings`. Visual IP content inside
# images, posters, videos and APK resources must be checked manually / with
# OCR and is marked 待实测 in the policy document.

set -euo pipefail

# Deterministic byte-oriented behavior for grep/cut/sort/awk. Term matching for
# CJK strings is fixed-string byte matching against UTF-8 files, which is exact;
# ASCII case folding (-i) is unaffected in the C locale.
export LC_ALL=C

ASSET_EXTS="png jpg jpeg webp glb gltf hdr ogg wav mp3 ttf otf"
# Extensions for the `strings` pass inside an extracted APK.
BIN_STRINGS_EXTS="dex arsc so jar aar class bin dat proto pb png jpg jpeg webp gif ico glb hdr ttf otf woff woff2 ogg wav mp3 mp4 zip apk"
# Lockfiles carry integrity hashes in which short digit terms (e.g. 2077) can
# occur as base64/hex substrings; the proven scan methodology in
# docs/IP_RENAME_MAP.md section 1 excludes them.
SCAN_SKIP_BASENAMES="package-lock.json yarn.lock pnpm-lock.yaml"

DEFAULT_TERMS=$'Cyberpunk\n2077\nNight City\nKiroshi\nArasaka\nctOS\nHogwarts\n霍格沃茨\n奶龙\n奶蛙\n夜之城\n歧路司\n岐路司'

WORK="$(mktemp -d "${TMPDIR:-/tmp}/license-audit.XXXXXX")"
# shellcheck disable=SC2329  # cleanup is invoked by the EXIT trap below
cleanup() {
  if [[ -n "${WORK:-}" && -d "$WORK" ]]; then
    rm -rf -- "$WORK" 2>/dev/null || true
  fi
}
trap cleanup EXIT

die() {
  printf 'license-audit: %s\n' "$*" >&2
  exit 2
}

usage() {
  cat <<'EOF'
license-audit.sh — read-only asset ledger coverage + trademark term scan

Usage:
  scripts/license-audit.sh [options] <repo-path>

Options:
  -w, --words-file <file>  Term list, one fixed string per line (# comments
                            and blank lines ignored). Also honors
                            LICENSE_AUDIT_WORDS_FILE.
      --apk <apk-file>     Also audit an APK: extract to a private temp dir
                            and run the same asset + term checks (including
                            `strings` on dex/arsc/so/binaries).
  -h, --help               Show this help.

Exit codes: 0 = no findings; 1 = uncredited assets and/or term hits;
            2 = usage/environment error.

See docs/ASSET_LICENSE_POLICY.md for the two-track license policy, metadata
schema, CC-BY attribution rules and the pre-release checklist.
EOF
}

WORDS_FILE="${LICENSE_AUDIT_WORDS_FILE:-}"
APK_FILE=""
ROOT_ARG=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    -w|--words-file)
      [[ $# -ge 2 ]] || die "--words-file requires a path"
      WORDS_FILE="$2"; shift 2 ;;
    --apk)
      [[ $# -ge 2 ]] || die "--apk requires a path"
      APK_FILE="$2"; shift 2 ;;
    -h|--help)
      usage; exit 0 ;;
    --)
      shift; ROOT_ARG="${1:-}"; shift || true; break ;;
    -*)
      die "unknown option: $1 (see --help)" ;;
    *)
      if [[ -z "$ROOT_ARG" ]]; then ROOT_ARG="$1"; else die "unexpected argument: $1"; fi
      shift ;;
  esac
done

[[ -n "$ROOT_ARG" ]] || { usage >&2; die "missing <repo-path>"; }
[[ -d "$ROOT_ARG" ]] || die "repo path is not a directory: $ROOT_ARG"
ROOT="$(cd "$ROOT_ARG" && pwd)"

if [[ -n "$APK_FILE" ]]; then
  [[ -f "$APK_FILE" ]] || die "APK file not found: $APK_FILE"
  APK_FILE_ABS="$(cd "$(dirname "$APK_FILE")" && pwd)/$(basename "$APK_FILE")"
else
  APK_FILE_ABS=""
fi

# Build the cleaned term list (one fixed string per line).
TERMS_FILE="$WORK/terms.txt"
if [[ -n "$WORDS_FILE" ]]; then
  [[ -f "$WORDS_FILE" ]] || die "words file not found: $WORDS_FILE"
  grep -vE '^[[:space:]]*(#|$)' "$WORDS_FILE" | tr -d '\r' > "$TERMS_FILE" || true
else
  printf '%s\n' "$DEFAULT_TERMS" > "$TERMS_FILE"
fi
TERM_COUNT="$(grep -c . "$TERMS_FILE" || true)"
[[ "$TERM_COUNT" -gt 0 ]] || die "term list is empty"

# The auditor script itself embeds the term list; when auditing the kit repo
# that contains this script, exclude its own path from trademark hits (the
# zero-leak auditor applies the same self-exclusion).
SCRIPT_SELF=""
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" 2>/dev/null && pwd || true)"
if [[ -n "$SCRIPT_DIR" ]]; then
  SCRIPT_SELF="$SCRIPT_DIR/$(basename "${BASH_SOURCE[0]}")"
fi
SELF_REL=""
case "$SCRIPT_SELF" in
  "$ROOT"/*) SELF_REL="${SCRIPT_SELF#"$ROOT"/}" ;;
esac

TOTAL_UNCRED=0
TOTAL_HIT_LINES=0
TOTAL_HIT_FILES=0
OVERALL_FAIL=0

sanitize_snippet() {
  # Keep one physical line in a Markdown table cell: drop CR/tabs and the
  # table delimiter. Length truncation happens at display time.
  tr '\t\r' '  ' | tr '|' '/'
}

truncate_snippet() {
  # Byte cap (LC_ALL=C); a multibyte character may be split at the cut point,
  # which only affects the cosmetic tail of the displayed snippet.
  awk '{
    line = $0;
    if (length(line) > 200) {
      print substr(line, 1, 200) " ...[truncated]";
    } else {
      print line;
    }
  }'
}

file_size_bytes() {
  local p="$1" s
  if s="$(stat -c '%s' "$p" 2>/dev/null)"; then
    printf '%s' "$s"
  elif s="$(stat -f '%z' "$p" 2>/dev/null)"; then
    printf '%s' "$s"
  else
    wc -c < "$p" | tr -d ' '
  fi
}

lower_ext() {
  local f="$1" ext
  ext="${f##*.}"
  printf '%s' "$ext" | tr '[:upper:]' '[:lower:]'
}

is_asset_file() {
  local ext
  ext="$(lower_ext "$1")"
  local e
  for e in $ASSET_EXTS; do
    [[ "$ext" == "$e" ]] && return 0
  done
  return 1
}

is_bin_strings_file() {
  local rel="$1" base ext
  base="$(basename "$rel")"
  case "$base" in
    resources.arsc|AndroidManifest.xml) return 0 ;;
  esac
  ext="$(lower_ext "$rel")"
  local e
  for e in $BIN_STRINGS_EXTS; do
    [[ "$ext" == "$e" ]] && return 0
  done
  return 1
}

is_ledger_file() {
  local lc
  lc="$(basename "$1" | tr '[:upper:]' '[:lower:]')"
  case "$lc" in
    asset_credits*.md|credits.json|credits.md|credits.txt|license_notes*|third_party_notices*|third-party-notices*)
      return 0 ;;
    *)
      return 1 ;;
  esac
}

is_scan_skipped_basename() {
  local lc b
  b="$(basename "$1")"
  lc="$(printf '%s' "$b" | tr '[:upper:]' '[:lower:]')"
  local s
  for s in $SCAN_SKIP_BASENAMES; do
    [[ "$lc" == "$s" ]] && return 0
  done
  return 1
}

# Enumerate regular files as NUL-delimited absolute-or-root-relative paths.
# mode: git (tracked + untracked non-ignored), walk (find with prune), apk (all).
enumerate_files() {
  local root="$1" out="$2" mode="$3"
  if [[ "$mode" == "git" ]]; then
    if git -C "$root" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
      git -C "$root" ls-files --cached --others --exclude-standard -z > "$out" 2>/dev/null || true
      # git ls-files emits nothing for a repo with no commits but untracked
      # files are still listed by --others; guard against an empty list.
      if [[ ! -s "$out" ]]; then
        find "$root" -type f -print0 > "$out"
      fi
      return 0
    fi
  fi
  if [[ "$mode" == "apk" ]]; then
    find "$root" -type f -print0 > "$out"
  else
    find "$root" \
      \( -name .git -o -name node_modules -o -name build -o -name dist \
         -o -name .gradle -o -name Pods -o -name DerivedData -o -name target \
         -o -name out -o -name .next -o -name captures -o -name .capture-out \
         -o -name .idea -o -name .vscode \) -prune -o -type f -print0 > "$out"
  fi
}

# Return the comma-joined list of configured terms matched by the given text.
matched_terms() {
  local content="$1" out="" t
  while IFS= read -r t; do
    [[ -z "$t" ]] && continue
    if printf '%s' "$content" | grep -Fqi -- "$t" 2>/dev/null; then
      if [[ -n "$out" ]]; then out="${out},${t}"; else out="$t"; fi
    fi
  done < "$TERMS_FILE"
  printf '%s' "$out"
}

audit_root() {
  local root="$1" label="$2" mode="$3" apk_mode="${4:-0}"
  local files ledger_corpus uncred hits ledger_list
  files="$(mktemp "$WORK/files.XXXXXX")"
  ledger_corpus="$(mktemp "$WORK/ledger.XXXXXX")"
  uncred="$(mktemp "$WORK/uncred.XXXXXX")"
  hits="$(mktemp "$WORK/hits.XXXXXX")"
  ledger_list="$(mktemp "$WORK/ledgers.XXXXXX")"

  enumerate_files "$root" "$files" "$mode"

  local asset_total=0 asset_credited=0 uncred_count=0
  local hit_lines=0 hit_term_matches=0

  # Phase 1: collect every ledger's contents into one corpus BEFORE matching,
  # so results do not depend on directory traversal order.
  local f rel abs base sz
  while IFS= read -r -d '' f; do
    if [[ "$f" == /* ]]; then abs="$f"; rel="${f#"$root"/}"; else abs="$root/$f"; rel="$f"; fi
    [[ -z "$rel" ]] && rel="$(basename "$abs")"
    [[ -f "$abs" ]] || continue

    if is_ledger_file "$rel"; then
      printf '%s\n' "$rel" >> "$ledger_list"
      {
        printf '\n### LEDGER: %s\n' "$rel"
        cat -- "$abs" 2>/dev/null || true
      } >> "$ledger_corpus"
    fi
  done < "$files"

  # Phase 2: asset ledger coverage against the complete corpus.
  while IFS= read -r -d '' f; do
    if [[ "$f" == /* ]]; then abs="$f"; rel="${f#"$root"/}"; else abs="$root/$f"; rel="$f"; fi
    [[ -z "$rel" ]] && rel="$(basename "$abs")"
    [[ -f "$abs" ]] || continue

    if is_asset_file "$rel"; then
      asset_total=$((asset_total + 1))
      base="$(basename "$rel")"
      if grep -Fqi -- "$base" "$ledger_corpus" 2>/dev/null; then
        asset_credited=$((asset_credited + 1))
      else
        sz="$(file_size_bytes "$abs")"
        printf '%s\t%s\t%s\n' "$(lower_ext "$rel")" "$sz" "$rel" >> "$uncred"
        uncred_count=$((uncred_count + 1))
      fi
    fi
  done < "$files"

  # Phase 3: trademark scan over text files.
  while IFS= read -r -d '' f; do
    if [[ "$f" == /* ]]; then abs="$f"; rel="${f#"$root"/}"; else abs="$root/$f"; rel="$f"; fi
    [[ -z "$rel" ]] && rel="$(basename "$abs")"
    [[ -f "$abs" ]] || continue

    [[ "$rel" == "$SELF_REL" ]] && continue
    is_scan_skipped_basename "$rel" && continue

    # Text/code pass (grep -I skips binary content).
    local grep_line lineno content terms_hit snip loc
    while IFS= read -r grep_line; do
      [[ -z "$grep_line" ]] && continue
      lineno="${grep_line%%:*}"
      content="${grep_line#*:}"
      terms_hit="$(matched_terms "$content")"
      [[ -z "$terms_hit" ]] && terms_hit="?"
      snip="$(printf '%s' "$content" | sanitize_snippet)"
      loc="${rel}:${lineno}"
      printf '%s\t%s\t%s\t%s\n' "$rel" "$loc" "$terms_hit" "$snip" >> "$hits"
      hit_lines=$((hit_lines + 1))
      hit_term_matches=$((hit_term_matches + 1))
    done < <(grep -I -n -F -i -f "$TERMS_FILE" -- "$abs" 2>/dev/null || true)

    # Binary strings pass (APK extraction only; strings may be absent).
    if [[ "$apk_mode" == "1" ]] && is_bin_strings_file "$rel" && command -v strings >/dev/null 2>&1; then
      local sline snum scontent sterms ssnip sloc
      while IFS= read -r sline; do
        [[ -z "$sline" ]] && continue
        snum="${sline%%:*}"
        scontent="${sline#*:}"
        sterms="$(matched_terms "$scontent")"
        [[ -z "$sterms" ]] && continue
        ssnip="$(printf '%s' "$scontent" | sanitize_snippet)"
        sloc="${rel}:strings:${snum}"
        printf '%s\t%s\t%s\t%s\n' "$rel" "$sloc" "$sterms" "$ssnip" >> "$hits"
        hit_lines=$((hit_lines + 1))
        hit_term_matches=$((hit_term_matches + 1))
      done < <(strings -a -n 4 -- "$abs" 2>/dev/null | grep -n -F -i -f "$TERMS_FILE" 2>/dev/null || true)
    fi
  done < "$files"

  # Unique hit files.
  local hit_file_count
  hit_file_count="$(cut -f1 "$hits" | sort -u | grep -c . || true)"

  # ---- Report ----
  printf '\n============================================================\n'
  printf 'license-audit target: %s\n' "$label"
  printf 'root: %s\n' "$root"
  printf 'scan mode: %s | terms: %s (%s configured)\n' "$mode" "$TERM_COUNT" "${WORDS_FILE:-built-in}"
  printf 'asset extensions: %s\n' "$ASSET_EXTS"
  printf 'ledger families: ASSET_CREDITS*.md, CREDITS.json/.md, LICENSE_NOTES*, THIRD_PARTY_NOTICES*\n'

  printf '\n[1] Asset ledger coverage\n'
  printf '| asset_total | credited_in_ledger | uncredited |\n'
  printf '|---:|---:|---:|\n'
  printf '| %s | %s | %s |\n' "$asset_total" "$asset_credited" "$uncred_count"

  printf '\nLedger files found (%s):\n' "$(wc -l < "$ledger_list" | tr -d ' ')"
  if [[ -s "$ledger_list" ]]; then
    sort -u "$ledger_list" | sed 's/^/  - /'
  else
    printf '  (none — create ASSET_CREDITS.md + CREDITS.json per docs/ASSET_LICENSE_POLICY.md)\n'
  fi

  if [[ "$uncred_count" -gt 0 ]]; then
    printf '\nUnreferenced asset files (not found in any ledger):\n'
    printf '| TYPE | BYTES | PATH |\n'
    printf '|---|---:|---|\n'
    sort -t "$(printf '\t')" -k3,3 "$uncred" | while IFS=$'\t' read -r ty sz p; do
      printf '| %s | %s | %s |\n' "$ty" "$sz" "$p"
    done
  else
    printf '\nAll asset files are referenced by a ledger.\n'
  fi

  printf '\n[2] Trademark term scan (case-insensitive fixed strings)\n'
  printf '| term_match_records | hit_locations | hit_files |\n'
  printf '|---:|---:|---:|\n'
  printf '| %s | %s | %s |\n' "$hit_term_matches" "$hit_lines" "$hit_file_count"

  if [[ "$hit_lines" -gt 0 ]]; then
    printf '\nTrademark hits (file:line, matched terms, truncated snippet):\n'
    printf '| TERMS | LOCATION | SNIPPET |\n'
    printf '|---|---|---|\n'
    sort -t "$(printf '\t')" -k1,1 -k2,2 "$hits" | while IFS=$'\t' read -r _hp hl ht hs; do
      printf '| %s | %s | %s |\n' "$ht" "$hl" "$(printf '%s' "$hs" | truncate_snippet)"
    done
  else
    printf '\nNo trademark term hits.\n'
  fi

  printf '\nSUMMARY[%s] asset_total=%s credited=%s uncredited=%s trademark_records=%s trademark_locations=%s trademark_files=%s\n' \
    "$label" "$asset_total" "$asset_credited" "$uncred_count" \
    "$hit_term_matches" "$hit_lines" "$hit_file_count"

  TOTAL_UNCRED=$((TOTAL_UNCRED + uncred_count))
  TOTAL_HIT_LINES=$((TOTAL_HIT_LINES + hit_lines))
  TOTAL_HIT_FILES=$((TOTAL_HIT_FILES + hit_file_count))
  if [[ "$uncred_count" -gt 0 || "$hit_lines" -gt 0 ]]; then
    OVERALL_FAIL=1
  fi
}

# ---- Main: repository ----
if git -C "$ROOT" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  REPO_MODE="git"
else
  REPO_MODE="walk"
fi
audit_root "$ROOT" "repo:$(basename "$ROOT")" "$REPO_MODE" 0

# ---- Optional APK ----
if [[ -n "$APK_FILE_ABS" ]]; then
  APK_EXTRACT="$(mktemp -d "$WORK/apk.XXXXXX")"
  printf '\n[3] APK audit: %s\n' "$APK_FILE"
  if command -v unzip >/dev/null 2>&1; then
    unzip -q -o -- "$APK_FILE_ABS" -d "$APK_EXTRACT"
  elif command -v tar >/dev/null 2>&1; then
    tar -xf "$APK_FILE_ABS" -C "$APK_EXTRACT"
  else
    die "neither unzip nor tar available to extract APK"
  fi
  audit_root "$APK_EXTRACT" "apk:$(basename "$APK_FILE")" "apk" 1
fi

printf '\n============================================================\n'
if [[ "$OVERALL_FAIL" -ne 0 ]]; then
  printf 'RESULT: FAIL — uncredited_assets=%s trademark_locations=%s trademark_files=%s\n' \
    "$TOTAL_UNCRED" "$TOTAL_HIT_LINES" "$TOTAL_HIT_FILES"
  printf 'Triage hits against docs/ASSET_LICENSE_POLICY.md section 7.2 categories\n'
  printf '(A-track blockers vs B-class generic terms, C-class technical\n'
  printf 'identifiers, D-class analysis references and legacy aliases).\n'
  exit 1
fi
printf 'RESULT: PASS — every asset is ledger-referenced and no trademark hits.\n'
exit 0
