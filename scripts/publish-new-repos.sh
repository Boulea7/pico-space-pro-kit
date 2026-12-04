#!/usr/bin/env bash
#
# publish-new-repos.sh — 安全发布 10 个本机新仓库到个人 GitHub
# Safe publisher for the ten local app repositories under ~/Developer/Personal.
#
# 默认是干跑（dry-run）：只执行只读预检并打印「将要执行的命令」，
# 绝不创建仓库、绝不添加 origin、绝不 push、绝不调用任何对外写接口。
# The default mode is DRY-RUN: read-only prechecks plus a printed plan only.
#
# 用法 / Usage:
#   scripts/publish-new-repos.sh                      # 干跑全部 10 个仓库
#   scripts/publish-new-repos.sh <repo> [<repo> ...] # 只处理指定仓库（名字见下）
#   scripts/publish-new-repos.sh --yes                # 授权后真正执行发布
#   scripts/publish-new-repos.sh --yes --interactive   # 每个仓库执行前 y/N 询问
#   scripts/publish-new-repos.sh --owner <login>      # 覆盖 owner（默认 Boulea7）
#   scripts/publish-new-repos.sh -h | --help
#
# 仓库清单 / Repositories (all under REPOS_ROOT, default ~/Developer/Personal):
#   vibelab-starter wordspace-xr cloudbreath-xr gaze-repel-xr lamp-letters-xr
#   meme-museum-xr focusspace-xr tracespace-xr laser-party-xr spatialfiles-xr
#
# 安全约定 / Safety guarantees:
#   * 只有带 --yes 才会运行 `gh repo create`、`git remote add`、`git push`、
#     `gh api` 等对外动作；干跑模式不产生任何外部状态变化。
#   * 推送只使用 `git push -u origin main`：永远不推 --tags / --all。
#     4 个仓库的本地备份标签 backup/pre-trailer-normalize 指向尾注改写前的
#     旧提交，只存在于本地，不会被推送。
#   * 尾注审计与泄漏扫描只遍历 `main`（`git rev-list main` / `git log -p main`），
#     不使用 --all，避免触及备份标签上的改写前提交。
#   * 泄漏命中只输出 仓库名 / 文件路径或提交短 SHA / 行号，绝不打印命中内容；
#     gh auth 原始输出（可能含令牌行）也绝不打印，只解析活跃账号名。
#   * 不使用 `rm -rf`；所有变量加引号。
#
# 预检项 / Prechecks per repo (any failure -> BLOCKED, repo skipped):
#   1. 目录存在、是 git 仓库、当前分支 main、porcelain 为空、无 origin
#      （已有 origin 时报告并跳过创建；仅当 URL 匹配 github.com/<owner>/<repo>
#       才允许走推送步骤）。
#   2. main 上每个提交恰好一行标准尾注
#      `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` 或
#      `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`（12-04 中午起
#      主模型换成 Sonnet 5.5，新提交用后者）且无其他 Co-Authored-By 行。
#   3. HEAD 跟踪文件 + main 全历史泄漏模式扫描；白名单见
#      scripts/publish-leak-allowlist.txt（每行 `repo:path`）。
#   4. 根目录有 vibelab.yaml 的 Android 仓库运行 vibelab_check.py，
#      要求退出码 0 且汇总行含 `FAIL 0`；laser-party-xr 无 vibelab.yaml，跳过。
#   5. `gh auth status` 活跃账号必须等于 --owner（默认 Boulea7）。
#   6. 体积守卫：跟踪文件 > 95 MiB 阻断；> 50 MiB 警告。
#
# 退出码 / Exit codes:
#   0  没有 BLOCKED / 失败（干跑时表示全部预检通过）
#   1  存在 BLOCKED 仓库或发布/校验失败
#   2  参数或环境用法错误
#
set -euo pipefail

# ---------------------------------------------------------------------------
# 常量 / Constants
# ---------------------------------------------------------------------------

CANONICAL_REPOS=(
  vibelab-starter
  wordspace-xr
  cloudbreath-xr
  gaze-repel-xr
  lamp-letters-xr
  meme-museum-xr
  focusspace-xr
  tracespace-xr
  laser-party-xr
  spatialfiles-xr
)

OWNER_DEFAULT="Boulea7"
REPOS_ROOT="${REPOS_ROOT:-/Users/ln/Developer/Personal}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ALLOWLIST_FILE="${ALLOWLIST_FILE:-$SCRIPT_DIR/publish-leak-allowlist.txt}"
VIBELAB_CHECK="${VIBELAB_CHECK:-/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py}"
PYTHON_BIN="${PYTHON_BIN:-python3}"

SIZE_HARD_BYTES=$((95 * 1024 * 1024))   # 95 MiB 硬线（任务指定，低于 GitHub 100 MB 上限）
SIZE_WARN_BYTES=$((50 * 1024 * 1024))   # 50 MiB 警告线
DESC_MAX_CHARS=300

# 尾注审计正则（grep -E）。
TRAILER_EXACT='^Co-Authored-By: Claude (Opus|Sonnet) 5\.5 <noreply@anthropic\.com>$'
TRAILER_ANY='^Co-Authored-By:'

# 泄漏模式（ERE，与任务清单一致）。HEAD 扫描直接交给 `git grep -E`；
# 历史扫描用同一条模式经环境变量传给 awk（不能用 `awk -v` 传含反斜杠的
# 正则——-v 会处理转义，导致 `\.` 退化成通配 `.` 而误报）。
LEAK_PATTERN='(10\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}|192\.168\.[0-9]{1,3}\.[0-9]{1,3}|172\.(1[6-9]|2[0-9]|3[01])\.[0-9]{1,3}\.[0-9]{1,3}|100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\.[0-9]{1,3}\.[0-9]{1,3}|PB3110[A-Z0-9]{6,}|gh[p]_[A-Za-z0-9]{20,}|github[_]pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY-----|AKIA[0-9A-Z]{16})'

# ---------------------------------------------------------------------------
# 参数 / Arguments
# ---------------------------------------------------------------------------

YES=0
INTERACTIVE=0
OWNER="$OWNER_DEFAULT"
SELECTED=()

usage() {
  cat <<'USAGE'
用法 / Usage: publish-new-repos.sh [options] [repo ...]

默认干跑（只预检 + 打印计划）。/ Dry-run by default (prechecks + plan only).

选项 / Options:
  --yes                真正执行 gh repo create / remote add / push / api 校验
                       / Actually create repos and push main (outward actions).
  --interactive        每个仓库动作前 y/N 询问；必须与 --yes 一起使用
                       / Prompt per repo; requires --yes.
  --owner <login>      GitHub owner（默认 Boulea7）/ Expected active account.
  -h, --help           显示本帮助 / Show this help.

位置参数 / Positional args:
  可选的仓库名子集，必须是以下之一 / Optional subset of:
  vibelab-starter wordspace-xr cloudbreath-xr gaze-repel-xr lamp-letters-xr
  meme-museum-xr focusspace-xr tracespace-xr laser-party-xr spatialfiles-xr
USAGE
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --yes)
      YES=1
      shift
      ;;
    --interactive)
      INTERACTIVE=1
      shift
      ;;
    --owner)
      if [[ $# -lt 2 || -z "${2:-}" ]]; then
        echo "ERROR: --owner 需要一个账号名 / --owner requires a login" >&2
        exit 2
      fi
      OWNER="$2"
      shift 2
      ;;
    --owner=*)
      OWNER="${1#--owner=}"
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    --)
      shift
      while [[ $# -gt 0 ]]; do
        SELECTED+=("$1")
        shift
      done
      ;;
    -*)
      echo "ERROR: 未知选项 / unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
    *)
      SELECTED+=("$1")
      shift
      ;;
  esac
done

if [[ "${#SELECTED[@]}" -eq 0 ]]; then
  SELECTED=("${CANONICAL_REPOS[@]}")
fi

for name in "${SELECTED[@]}"; do
  name_ok=0
  for canonical in "${CANONICAL_REPOS[@]}"; do
    if [[ "$name" == "$canonical" ]]; then
      name_ok=1
      break
    fi
  done
  if [[ "$name_ok" -ne 1 ]]; then
    echo "ERROR: 未知仓库名 / unknown repo name: $name" >&2
    echo "可选 / valid: ${CANONICAL_REPOS[*]}" >&2
    exit 2
  fi
done

# ---------------------------------------------------------------------------
# 日志 / Logging（短行，中英双语；不输出任何命中内容或令牌）
# ---------------------------------------------------------------------------

c_info() { printf '[INFO] %s\n' "$*"; }
c_ok()   { printf '[ OK ] %s\n' "$*"; }
c_warn() { printf '[WARN] %s\n' "$*"; }
c_err()  { printf '[BLOCK] %s\n' "$*" >&2; }

trim_ws() {
  local s="$1"
  s="${s#"${s%%[![:space:]]*}"}"
  s="${s%"${s##*[![:space:]]}"}"
  printf '%s' "$s"
}

# ---------------------------------------------------------------------------
# 白名单 / Allowlist（repo:path 精确匹配）
# ---------------------------------------------------------------------------

declare -A ALLOWED_ENTRIES=()
if [[ -f "$ALLOWLIST_FILE" ]]; then
  while IFS= read -r allow_raw || [[ -n "$allow_raw" ]]; do
    allow_line="$(trim_ws "$allow_raw")"
    [[ -z "$allow_line" || "$allow_line" == \#* ]] && continue
    if [[ "$allow_line" != *:* ]]; then
      c_warn "白名单行格式错误，已忽略 / bad allowlist line ignored: $allow_line"
      continue
    fi
    allow_repo="${allow_line%%:*}"
    allow_path="${allow_line#*:}"
    ALLOWED_ENTRIES["$allow_repo:$allow_path"]=1
  done < "$ALLOWLIST_FILE"
  c_info "白名单已加载 / allowlist loaded: $ALLOWLIST_FILE（${#ALLOWED_ENTRIES[@]} 条规则 / entries）"
else
  c_warn "白名单文件不存在 / allowlist file missing: $ALLOWLIST_FILE"
fi

# ---------------------------------------------------------------------------
# gh 账号预检（全局一次；绝不打印 gh auth 原始输出）
# ---------------------------------------------------------------------------

GH_ACTIVE_ACCOUNT=""
GH_CHECK_OK=0
GH_REASON=""

if command -v gh >/dev/null 2>&1; then
  gh_auth_out="$(gh auth status 2>&1 || true)"
  GH_ACTIVE_ACCOUNT="$(printf '%s\n' "$gh_auth_out" | awk '
    /Logged in to github\.com account/ {
      acct = ""
      if (match($0, /account [^ (]+/)) {
        acct = substr($0, RSTART + 8, RLENGTH - 8)
      }
    }
    /Active account: true/ {
      if (acct != "") { print acct; exit }
    }
  ')"
fi

if [[ -z "$GH_ACTIVE_ACCOUNT" ]]; then
  GH_CHECK_OK=0
  GH_REASON="gh auth status 未报告活跃 github.com 账号 / no active gh account"
  c_err "$GH_REASON"
elif [[ "$GH_ACTIVE_ACCOUNT" != "$OWNER" ]]; then
  GH_CHECK_OK=0
  GH_REASON="gh 活跃账号 '$GH_ACTIVE_ACCOUNT' 与 --owner '$OWNER' 不一致 / active account mismatch"
  c_err "$GH_REASON"
else
  GH_CHECK_OK=1
  c_ok "gh 活跃账号 / active gh account: $GH_ACTIVE_ACCOUNT（owner=$OWNER）"
fi

for required_tool in git gh; do
  if ! command -v "$required_tool" >/dev/null 2>&1; then
    echo "ERROR: 缺少必需工具 / required tool not found: $required_tool" >&2
    exit 2
  fi
done

# ---------------------------------------------------------------------------
# 结果汇总 / Summary state
# ---------------------------------------------------------------------------

SUMMARY_REPOS=()
SUMMARY_STATUS=()
SUMMARY_REASON=()
BLOCKED_TOTAL=0
PASS_TOTAL=0
PUBLISHED_TOTAL=0
ACTION_FAIL_TOTAL=0
SKIPPED_TOTAL=0

SCAN_HEAD_HITS=0
SCAN_HIST_HITS=0
SCAN_ALLOWED=0
PUB_OUTCOME="FAILED"
PUB_REASON=""

finish_repo() {
  local repo="$1" status="$2" reason="$3"
  SUMMARY_REPOS+=("$repo")
  SUMMARY_STATUS+=("$status")
  SUMMARY_REASON+=("$reason")
  case "$status" in
    BLOCKED)
      BLOCKED_TOTAL=$((BLOCKED_TOTAL + 1))
      c_err "$repo => BLOCKED: $reason"
      ;;
    PUBLISH-FAIL|VERIFY-MISMATCH|VERIFY-FAIL)
      ACTION_FAIL_TOTAL=$((ACTION_FAIL_TOTAL + 1))
      c_err "$repo => $status: $reason"
      ;;
    SKIPPED)
      SKIPPED_TOTAL=$((SKIPPED_TOTAL + 1))
      c_warn "$repo => SKIPPED: $reason"
      ;;
    PUBLISHED)
      PUBLISHED_TOTAL=$((PUBLISHED_TOTAL + 1))
      c_ok "$repo => PUBLISHED: $reason"
      ;;
    PASS)
      PASS_TOTAL=$((PASS_TOTAL + 1))
      c_ok "$repo => PASS（干跑预检通过 / dry-run prechecks OK）"
      ;;
    *)
      c_warn "$repo => $status: $reason"
      ;;
  esac
}

# ---------------------------------------------------------------------------
# 工具函数 / Helpers
# ---------------------------------------------------------------------------

# 去掉远程 URL 中的 userinfo（可能含令牌），仅用于日志。
sanitize_remote_url() {
  local u="$1"
  printf '%s' "$u" \
    | sed -E 's#(https?://)[^/@[:space:]]+@#\1#g; s#(ssh://)[^/@[:space:]]+@#\1#g'
}

# 已有 origin 时，判断 URL 是否指向期望的 github.com/<owner>/<repo>。
origin_url_matches() {
  local u="$1" owner="$2" repo="$3" c
  local candidates=(
    "https://github.com/$owner/$repo"
    "https://github.com/$owner/$repo.git"
    "http://github.com/$owner/$repo"
    "http://github.com/$owner/$repo.git"
    "git@github.com:$owner/$repo"
    "git@github.com:$owner/$repo.git"
    "ssh://git@github.com/$owner/$repo"
    "ssh://git@github.com/$owner/$repo.git"
  )
  for c in "${candidates[@]}"; do
    if [[ "$u" == "$c" ]]; then
      return 0
    fi
  done
  return 1
}

# 从 README.md 提取描述：H1 标题之后第一个非空行，去除 markdown，截断 300 字符。
extract_description() {
  local readme="$1"
  if [[ ! -f "$readme" ]]; then
    return 0
  fi
  # 反引号用变量构造，避免在单引号 sed 表达式里直接写 ` 触发 shellcheck SC2016。
  local bt
  bt="$(printf '\140')"
  awk '
    BEGIN { h1seen = 0 }
    /^#([[:space:]]|$)/ {
      if (h1seen == 0) { h1seen = 1; next }
    }
    h1seen {
      if ($0 ~ /^[[:space:]]*$/) next
      print $0
      exit
    }
  ' "$readme" \
    | sed -E \
        -e 's/^[[:space:]]*>[[:space:]]?//' \
        -e 's/!\[([^]]*)\]\([^)]*\)/\1/g' \
        -e 's/\[([^]]*)\]\([^)]*\)/\1/g' \
        -e 's/<[^>]*>/ /g' \
        -e "s/${bt}([^${bt}]*)${bt}/\\1/g" \
        -e 's/[*_~#]+//g' \
        -e 's/[[:space:]]+/ /g' \
        -e 's/^ //; s/ $//' \
    | cut -c1-"$DESC_MAX_CHARS"
}

# 泄漏扫描：HEAD 跟踪文件（git grep）+ main 全历史（git log -p | awk 同模式）。
# 只输出位置，不输出命中内容；白名单条目按 repo:path 精确放行。
scan_leaks() {
  local repo="$1" repo_dir="$2"
  SCAN_HEAD_HITS=0
  SCAN_HIST_HITS=0
  SCAN_ALLOWED=0

  # --- HEAD：git grep -n -I -E <pattern> HEAD ---
  local hit rest lpath lno key
  while IFS= read -r hit; do
    [[ -z "$hit" ]] && continue
    rest="${hit#HEAD:}"
    lpath="${rest%%:*}"
    lno="${rest#*:}"
    lno="${lno%%:*}"
    key="$repo:$lpath"
    if [[ -n "${ALLOWED_ENTRIES[$key]:-}" ]]; then
      SCAN_ALLOWED=$((SCAN_ALLOWED + 1))
      printf '  [allowlist] %s %s:%s\n' "$repo" "$lpath" "$lno"
    else
      SCAN_HEAD_HITS=$((SCAN_HEAD_HITS + 1))
      printf '  LEAK-HEAD   %s %s:%s\n' "$repo" "$lpath" "$lno"
    fi
  done < <(git -C "$repo_dir" grep -n -I -E "$LEAK_PATTERN" HEAD 2>/dev/null || true)

  # --- 历史：git log -p main 的完整补丁流，用同一 ERE 逐行匹配，
  #     并标注提交短 SHA 与 diff 内文件/行号；匹配内容绝不打印。 ---
  local hsha hloc hfile
  while IFS=$'\t' read -r hsha hloc; do
    [[ -z "$hsha" ]] && continue
    hfile="${hloc%%:*}"
    if [[ "$hfile" != "commit-msg" && -n "${ALLOWED_ENTRIES["$repo:$hfile"]:-}" ]]; then
      SCAN_ALLOWED=$((SCAN_ALLOWED + 1))
      printf '  [allowlist] %s %s %s\n' "$repo" "$hsha" "$hloc"
    else
      SCAN_HIST_HITS=$((SCAN_HIST_HITS + 1))
      printf '  LEAK-HIST   %s %s %s\n' "$repo" "$hsha" "$hloc"
    fi
  done < <(
    git -C "$repo_dir" log -p main \
      | LEAK_PAT="$LEAK_PATTERN" awk '
        BEGIN { pat = ENVIRON["LEAK_PAT"] }
        /^commit [0-9a-f]{7,40}/ {
          commit = substr($2, 1, 7); file = ""; newln = 0; oldln = 0; next
        }
        /^diff --git / {
          orig = $0
          a = orig; sub(/^diff --git a\//, "", a); sub(/ b\/.*$/, "", a)
          b = orig; sub(/^diff --git a\/.* b\//, "", b)
          file = (b == "dev/null") ? a : b
          next
        }
        /^@@/ {
          oldstart = 0; newstart = 0
          if (match($0, /-[0-9]+/)) oldstart = substr($0, RSTART + 1, RLENGTH - 1) + 0
          if (match($0, /\+[0-9]+/)) newstart = substr($0, RSTART + 1, RLENGTH - 1) + 0
          oldln = oldstart; newln = newstart
          next
        }
        /^\+\+\+ / { next }
        /^--- / { next }
        {
          line = $0; c = substr(line, 1, 1)
          if (c == " ") { cur = newln; oldcur = oldln; newln++; oldln++ }
          else if (c == "+") { cur = newln; newln++ }
          else if (c == "-") { cur = oldln; oldcur = oldln; oldln++ }
          else { cur = newln; oldcur = oldln }
          if (line ~ pat) {
            if (file == "") {
              print commit "\tcommit-msg:" NR
            } else if (c == "-") {
              print commit "\t" file ":" oldcur
            } else {
              print commit "\t" file ":" cur
            }
          }
        }
      '
  )
}

print_dry_plan() {
  local repo="$1" repo_dir="$2" desc="$3" origin_state="$4"
  printf '  [DRY-RUN] 授权 --yes 后将执行 / commands that would run:\n'
  if [[ "$origin_state" == "absent" ]]; then
    printf '    gh repo create %s/%s --public --description "<%d chars>"\n' \
      "$OWNER" "$repo" "${#desc}"
    printf '    git -C %q remote add origin https://github.com/%s/%s.git\n' \
      "$repo_dir" "$OWNER" "$repo"
  else
    printf '    (origin 已存在且匹配，跳过 gh repo create 与 remote add / origin matches; skip create+add)\n'
  fi
  printf '    git -C %q push -u origin main   # 只推 main；绝不 --tags/--all\n' "$repo_dir"
  printf '    gh api repos/%s/%s/commits/main --jq .sha   # 与 git rev-parse main 比对\n' \
    "$OWNER" "$repo"
}

# 真正发布一个已通过预检的仓库。仅在 YES=1 时被调用。
# 结果写入全局 PUB_OUTCOME（PUBLISHED/SKIPPED/FAILED）与 PUB_REASON。
publish_repo() {
  local repo="$1" repo_dir="$2" desc="$3" origin_state="$4"
  PUB_OUTCOME="FAILED"
  PUB_REASON=""

  if [[ "$INTERACTIVE" -eq 1 ]]; then
    local ans=""
    printf '\n[ASK] %s: 创建公开仓库 github.com/%s/%s 并推送 main？[y/N] ' \
      "$repo" "$OWNER" "$repo"
    read -r ans || true
    case "${ans:-}" in
      y|Y|yes|YES) ;;
      *)
        PUB_OUTCOME="SKIPPED"
        PUB_REASON="用户在交互提示中选择不执行 / declined at prompt"
        return 0
        ;;
    esac
  fi

  # 1) 创建仓库（无 --source/--push），随后添加 origin。
  if [[ "$origin_state" == "absent" ]]; then
    c_info "$repo: gh repo create $OWNER/$repo --public"
    if ! gh repo create "$OWNER/$repo" --public --description "$desc"; then
      PUB_REASON="gh repo create 失败 / gh repo create failed"
      return 1
    fi
    c_ok "$repo: 远端仓库已创建 / remote repo created"

    if ! git -C "$repo_dir" remote add origin "https://github.com/$OWNER/$repo.git"; then
      PUB_REASON="git remote add origin 失败 / remote add failed"
      return 1
    fi
    c_ok "$repo: origin 已添加 / origin remote added"
  else
    c_info "$repo: origin 已存在且匹配，跳过创建与 remote add / reuse existing origin"
  fi

  # 2) 只推送 main。
  c_info "$repo: git push -u origin main（不推 tags/all）"
  if ! git -C "$repo_dir" push -u origin main; then
    PUB_REASON="git push main 失败 / push main failed"
    return 1
  fi
  c_ok "$repo: main 已推送 / main pushed"

  # 3) 校验远端 main SHA 与本地一致。
  local local_sha remote_sha
  local_sha="$(git -C "$repo_dir" rev-parse main)"
  if ! remote_sha="$(gh api "repos/$OWNER/$repo/commits/main" --jq .sha)"; then
    PUB_REASON="gh api 校验失败 / SHA verification API failed"
    return 1
  fi
  if [[ "$local_sha" == "$remote_sha" ]]; then
    c_ok "$repo: SHA 校验一致 / SHA match: ${local_sha:0:7}"
    PUB_OUTCOME="PUBLISHED"
    PUB_REASON="远端 main SHA 与本地一致 / remote main SHA matches local"
    return 0
  fi

  c_err "$repo: SHA 不一致 / SHA mismatch local=${local_sha:0:7} remote=${remote_sha:0:7}"
  PUB_OUTCOME="FAILED"
  PUB_REASON="SHA 不一致 / SHA mismatch (local ${local_sha:0:7}, remote ${remote_sha:0:7})"
  return 1
}

# ---------------------------------------------------------------------------
# 单仓库预检 + （授权时）发布
# ---------------------------------------------------------------------------

process_repo() {
  local repo="$1"
  local repo_dir="$REPOS_ROOT/$repo"
  local blocked=0
  local reasons=()
  local origin_state="absent"
  local reason_str=""

  printf '\n======================================================================\n'
  c_info "仓库 / repo: $repo"
  c_info "路径 / path: $repo_dir"

  # --- 预检 1：目录 / git 仓库 / 分支 / 干净度 / origin ---
  if [[ ! -d "$repo_dir" ]]; then
    reasons+=("目录不存在 / directory missing: $repo_dir")
    reason_str="$(IFS='; '; printf '%s' "${reasons[*]}")"
    finish_repo "$repo" "BLOCKED" "$reason_str"
    return 0
  fi
  if ! git -C "$repo_dir" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    reasons+=("不是 git 仓库 / not a git repository")
    reason_str="$(IFS='; '; printf '%s' "${reasons[*]}")"
    finish_repo "$repo" "BLOCKED" "$reason_str"
    return 0
  fi

  local branch porcelain origin_url origin_sanitized dirty_count
  branch="$(git -C "$repo_dir" branch --show-current 2>/dev/null || true)"
  if [[ "$branch" != "main" ]]; then
    reasons+=("当前分支='$branch'，要求 main / current branch is not main")
    blocked=1
  else
    c_ok "当前分支 / branch: main"
  fi

  porcelain="$(git -C "$repo_dir" status --porcelain 2>/dev/null || true)"
  if [[ -n "$porcelain" ]]; then
    dirty_count="$(printf '%s\n' "$porcelain" | grep -c . || true)"
    reasons+=("工作区不干净 / dirty worktree ($dirty_count entries)")
    blocked=1
  else
    c_ok "工作区干净 / git status --porcelain empty"
  fi

  origin_url="$(git -C "$repo_dir" remote get-url origin 2>/dev/null || true)"
  if [[ -n "$origin_url" ]]; then
    origin_sanitized="$(sanitize_remote_url "$origin_url")"
    c_warn "已存在 origin / origin exists: $origin_sanitized"
    if origin_url_matches "$origin_url" "$OWNER" "$repo"; then
      origin_state="matching"
      c_ok "origin 匹配期望地址 / origin matches https://github.com/$OWNER/$repo（仅允许推送步骤）"
    else
      origin_state="mismatch"
      reasons+=("origin URL 不匹配 / origin URL mismatch: $origin_sanitized")
      blocked=1
    fi
  else
    c_ok "无 origin 远程 / no origin remote yet"
  fi

  # --- 预检 2：main 尾注审计（仅 main，不含 --all/备份标签） ---
  c_info "尾注审计 / trailer audit on git rev-list main only"
  local trailer_total=0 trailer_bad=0 trailer_sha tmsg texact tany
  while IFS= read -r trailer_sha; do
    [[ -z "$trailer_sha" ]] && continue
    trailer_total=$((trailer_total + 1))
    tmsg="$(git -C "$repo_dir" log -1 --format=%B "$trailer_sha" 2>/dev/null || true)"
    texact="$(printf '%s\n' "$tmsg" | grep -cE "$TRAILER_EXACT" || true)"
    tany="$(printf '%s\n' "$tmsg" | grep -cE "$TRAILER_ANY" || true)"
    if [[ "$texact" -ne 1 || "$tany" -ne 1 ]]; then
      trailer_bad=$((trailer_bad + 1))
      printf '  TRAILER-BAD %s exact=%s other-total=%s\n' "${trailer_sha:0:7}" "$texact" "$tany"
    fi
  done < <(git -C "$repo_dir" rev-list main)
  if [[ "$trailer_bad" -gt 0 ]]; then
    reasons+=("尾注审计失败 / trailer audit: $trailer_bad/$trailer_total commits 缺少唯一标准尾注")
    blocked=1
  else
    c_ok "尾注审计通过 / trailer audit OK（$trailer_total commits，均为唯一标准尾注）"
  fi

  # --- 预检 3：泄漏扫描（HEAD + main 历史） ---
  c_info "泄漏扫描 / leak scan（位置-only 输出，不打印命中内容）"
  scan_leaks "$repo" "$repo_dir"
  if [[ $((SCAN_HEAD_HITS + SCAN_HIST_HITS)) -gt 0 ]]; then
    reasons+=("泄漏命中 / leak findings: HEAD=$SCAN_HEAD_HITS HIST=$SCAN_HIST_HITS（白名单放行 $SCAN_ALLOWED）")
    blocked=1
  else
    c_ok "泄漏扫描通过 / leak scan clean（白名单放行 $SCAN_ALLOWED 条）"
  fi

  # --- 预检 4：Vibe Lab 检查器（仅有 vibelab.yaml 的 Android 仓库） ---
  if [[ -f "$repo_dir/vibelab.yaml" ]]; then
    c_info "Vibe Lab 自检 / vibelab_check.py"
    if [[ ! -f "$VIBELAB_CHECK" ]]; then
      reasons+=("Vibe Lab 检查器不存在 / checker missing: $VIBELAB_CHECK")
      blocked=1
    elif ! command -v "$PYTHON_BIN" >/dev/null 2>&1; then
      reasons+=("找不到 Python 解释器 / python3 not found in PATH")
      blocked=1
    else
      local vout vrc vsum
      if vout="$("$PYTHON_BIN" -I "$VIBELAB_CHECK" "$repo_dir" 2>&1)"; then
        vrc=0
      else
        vrc=$?
      fi
      vsum="$(printf '%s\n' "$vout" | grep -E '^汇总:' | tail -n 1 || true)"
      printf '  vibelab %s\n' "$vsum"
      if [[ "$vrc" -ne 0 || "$vsum" != *"FAIL 0"* ]]; then
        reasons+=("Vibe Lab 自检未通过 / vibelab_check rc=$vrc，${vsum:-无汇总行 / no summary}")
        blocked=1
      else
        c_ok "Vibe Lab 检查通过 / vibelab_check exit=0 且汇总含 FAIL 0"
      fi
    fi
  else
    c_info "无 vibelab.yaml，跳过 Vibe Lab 检查 / no Android app manifest, skip checker"
  fi

  # --- 预检 5：gh 活跃账号（全局检查结果应用到本仓库） ---
  if [[ "$GH_CHECK_OK" -eq 1 ]]; then
    c_ok "GitHub 账号预检通过 / gh active account == owner ($OWNER)"
  else
    reasons+=("$GH_REASON")
    blocked=1
  fi

  # --- 预检 6：文件体积守卫 ---
  c_info "体积守卫 / size guard（硬线 95 MiB，警告线 50 MiB）"
  local f sz size_over=0 size_warn_n=0
  while IFS= read -r -d '' f; do
    [[ -z "$f" ]] && continue
    sz="$(stat -f '%z' "$repo_dir/$f" 2>/dev/null || true)"
    [[ -z "$sz" ]] && sz=0
    if [[ "$sz" -gt "$SIZE_HARD_BYTES" ]]; then
      size_over=$((size_over + 1))
      printf '  SIZE-OVER  %s %s (%s bytes > 95 MiB)\n' "$repo" "$f" "$sz"
    elif [[ "$sz" -gt "$SIZE_WARN_BYTES" ]]; then
      size_warn_n=$((size_warn_n + 1))
      printf '  SIZE-WARN  %s %s (%s bytes > 50 MiB)\n' "$repo" "$f" "$sz"
    fi
  done < <(git -C "$repo_dir" ls-files -z)
  if [[ "$size_over" -gt 0 ]]; then
    reasons+=("体积守卫阻断 / size guard: $size_over 个跟踪文件超过 95 MiB")
    blocked=1
  elif [[ "$size_warn_n" -gt 0 ]]; then
    c_warn "体积警告 / size warning: $size_warn_n 个跟踪文件超过 50 MiB（不阻断）"
  else
    c_ok "体积守卫通过 / size guard OK（无超过 50 MiB 的跟踪文件）"
  fi

  # --- 汇总本仓库预检结论 ---
  if [[ "${#reasons[@]}" -gt 0 ]]; then
    reason_str="$(IFS='; '; printf '%s' "${reasons[*]}")"
  fi

  if [[ "$blocked" -eq 1 ]]; then
    finish_repo "$repo" "BLOCKED" "$reason_str"
    return 0
  fi

  # 描述提取（只读；干跑也展示将使用的描述）。
  local desc
  desc="$(extract_description "$repo_dir/README.md")"
  if [[ -z "$desc" ]]; then
    finish_repo "$repo" "BLOCKED" "README.md 未提取到描述 / empty description from README.md"
    return 0
  fi
  c_ok "仓库描述 / description（${#desc} chars，上限 $DESC_MAX_CHARS）: $desc"

  if [[ "$YES" -ne 1 ]]; then
    print_dry_plan "$repo" "$repo_dir" "$desc" "$origin_state"
    finish_repo "$repo" "PASS" "全部预检通过 / all prechecks OK"
    return 0
  fi

  # --- 授权执行 ---
  if publish_repo "$repo" "$repo_dir" "$desc" "$origin_state"; then
    if [[ "$PUB_OUTCOME" == "SKIPPED" ]]; then
      finish_repo "$repo" "SKIPPED" "$PUB_REASON"
    else
      finish_repo "$repo" "PUBLISHED" "$PUB_REASON"
    fi
  else
    finish_repo "$repo" "PUBLISH-FAIL" "$PUB_REASON"
  fi
  return 0
}

# ---------------------------------------------------------------------------
# 主流程 / Main
# ---------------------------------------------------------------------------

if [[ "$YES" -eq 1 ]]; then
  c_warn "模式 MODE=EXECUTE（--yes）：将真实创建公开仓库并推送 main / outward actions ENABLED"
else
  c_info "模式 MODE=DRY-RUN（默认）：只做预检并打印计划，无任何对外写操作 / prechecks only"
  if [[ "$INTERACTIVE" -eq 1 ]]; then
    c_info "--interactive 仅在 --yes 下生效；干跑忽略 / --interactive ignored in dry-run"
  fi
fi
c_info "owner=$OWNER  repos_root=$REPOS_ROOT  选中 ${#SELECTED[@]} 个仓库 / selected repos"

for repo in "${SELECTED[@]}"; do
  process_repo "$repo"
done

# ---------------------------------------------------------------------------
# 汇总表 / Summary table
# ---------------------------------------------------------------------------

printf '\n======================================================================\n'
printf '发布预检汇总 / PUBLISH SUMMARY（owner=%s, mode=%s）\n' "$OWNER" \
  "$( [[ "$YES" -eq 1 ]] && echo EXECUTE || echo DRY-RUN )"
printf '%-16s %-16s %s\n' "REPO" "STATUS" "REASON"
printf '%-16s %-16s %s\n' "----------------" "----------------" "----------------------------------------"
for i in "${!SUMMARY_REPOS[@]}"; do
  printf '%-16s %-16s %s\n' \
    "${SUMMARY_REPOS[$i]}" "${SUMMARY_STATUS[$i]}" "${SUMMARY_REASON[$i]}"
done

printf '\n计数 / counts: PASS(dry)=%d  BLOCKED=%d  PUBLISHED=%d  PUBLISH-FAIL=%d  SKIPPED=%d\n' \
  "$PASS_TOTAL" "$BLOCKED_TOTAL" "$PUBLISHED_TOTAL" "$ACTION_FAIL_TOTAL" "$SKIPPED_TOTAL"

printf '\n[REMINDER] 以下步骤相互独立，本脚本不代劳 / Separate follow-up steps:\n'
printf '  1. Release 资产（APK、海报等）上传与 Release 发布 / Release assets upload.\n'
printf '  2. 版本标签 / Git tags：本脚本只推 main，不推任何 tag；\n'
printf '     backup/pre-trailer-normalize 等本地备份标签永远不会被推送。\n'
printf '  3. PICO Vibe Lab 提交（一个仓库一个应用，使用 vibelab 发布流程）。\n'

if [[ "$BLOCKED_TOTAL" -gt 0 || "$ACTION_FAIL_TOTAL" -gt 0 ]]; then
  c_err "存在 BLOCKED/失败仓库，请按上面的位置与原因处理后重跑 / blocked or failed repos present"
  exit 1
fi

if [[ "$YES" -ne 1 ]]; then
  c_info "干跑结束：未做任何对外修改。确认无误后加 --yes 执行 / dry-run finished; re-run with --yes to publish."
fi
exit 0
