#!/usr/bin/env bash
# 用本机发行密钥给一个应用仓库的 release APK 签名，输出到仓库之外的 _release 目录。
# 用法：scripts/sign-release.sh <应用仓库目录> [APK 路径]
# 前提：仓库已用 ./gradlew assembleRelease 构建；工作区干净；密钥库口令在 macOS 钥匙串。
# 不推送、不改仓库；只读取密钥库和钥匙串条目，口令不会打印。
set -euo pipefail

REPO="${1:?用法: sign-release.sh <应用仓库目录> [APK 路径]}"
REPO="$(cd "$REPO" && pwd)"
NAME="$(basename "$REPO")"
KS="${PICO_KEYSTORE:-$HOME/.local/share/pico-signing/boulea7-release.p12}"
ALIAS="${PICO_KEY_ALIAS:-boulea7-release}"
KC_SERVICE="${PICO_KEYCHAIN_SERVICE:-pico-release-keystore}"
OUT_ROOT="${PICO_RELEASE_DIR:-$HOME/Developer/Personal/_release}"
SDK="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
BT="$(ls -1 "$SDK/build-tools" | sort -V | tail -1)"
ZIPALIGN="$SDK/build-tools/$BT/zipalign"
APKSIGNER="$SDK/build-tools/$BT/apksigner"
export JAVA_HOME="${JAVA_HOME:-$HOME/.local/share/mise/installs/java/temurin-21}"
export PATH="$JAVA_HOME/bin:$PATH"

[ -f "$KS" ] || { echo "找不到密钥库: $KS" >&2; exit 2; }
[ -x "$ZIPALIGN" ] && [ -x "$APKSIGNER" ] || { echo "找不到 build-tools: $BT" >&2; exit 2; }

if [ -n "$(git -C "$REPO" status --porcelain)" ]; then
  echo "工作区不干净，先提交或清理: $REPO" >&2; exit 3
fi
SHA="$(git -C "$REPO" rev-parse HEAD)"
SHORT="${SHA:0:7}"

IN="${2:-}"
if [ -z "$IN" ]; then
  # shellcheck disable=SC2012
  IN="$(ls -t "$REPO"/app/build/outputs/apk/release/*.apk 2>/dev/null | head -1 || true)"
fi
[ -n "$IN" ] && [ -f "$IN" ] || { echo "没有 release APK，先运行 ./gradlew assembleRelease" >&2; exit 4; }
COMMIT_TS="$(git -C "$REPO" log -1 --format=%ct)"
APK_TS="$(stat -f %m "$IN")"
if [ "$APK_TS" -lt "$COMMIT_TS" ] && [ -z "${ALLOW_STALE:-}" ]; then
  echo "警告: APK 早于当前提交，可能不是这个 Commit 的产物；确认后设 ALLOW_STALE=1 继续" >&2; exit 5
fi

OUT_DIR="$OUT_ROOT/$NAME/$SHORT"
mkdir -p "$OUT_DIR"
ALIGNED="$OUT_DIR/$NAME-$SHORT-aligned.apk"
SIGNED="$OUT_DIR/$NAME-$SHORT-release-signed.apk"
rm -f "$ALIGNED" "$SIGNED" "$SIGNED.idsig"

# 16KB 页对齐（Vibe Lab 要求），再签名
"$ZIPALIGN" -P 16 -f 4 "$IN" "$ALIGNED"
KS_PASS="$(security find-generic-password -a "$USER" -s "$KC_SERVICE" -w)"
export KS_PASS
"$APKSIGNER" sign --ks "$KS" --ks-key-alias "$ALIAS" --ks-pass env:KS_PASS --key-pass env:KS_PASS \
  --v1-signing-enabled true --v2-signing-enabled true --v3-signing-enabled true --out "$SIGNED" "$ALIGNED"
unset KS_PASS
rm -f "$ALIGNED" "$SIGNED.idsig"

"$ZIPALIGN" -c -P 16 4 "$SIGNED" && echo "16KB 对齐: OK"
"$APKSIGNER" verify --verbose --print-certs "$SIGNED" | egrep 'Verifies|Verified using|certificate SHA-256 digest' | head -6
APK_SHA="$(shasum -a 256 "$SIGNED" | cut -d' ' -f1)"
SIZE="$(stat -f %z "$SIGNED")"
printf '%s\t%s\t%s\t%s\t%s\n' "$NAME" "$SHA" "$APK_SHA" "$SIZE" "$SIGNED" >> "$OUT_ROOT/MANIFEST.tsv"
echo "已签名: $SIGNED"
echo "Commit ID: $SHA"
echo "APK SHA-256: $APK_SHA"
