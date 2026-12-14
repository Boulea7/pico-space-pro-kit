#!/usr/bin/env bash
#
# install.sh — one-click installer for the PICO Space Pro Kit `spacepro` CLI.
#
# It downloads the prebuilt release binary for the current platform, verifies
# its SHA-256 against the release SHA256SUMS manifest, and installs it into a
# user-writable directory (default ~/.local/bin). No Go toolchain is required.
#
# Usage:
#   curl -fsSL https://github.com/Boulea7/pico-space-pro-kit/releases/latest/download/install.sh | bash
#   # or from a checkout:
#   ./install.sh [--version v0.3.0] [--install-dir "$HOME/.local/bin"] [--add-path] [--dry-run]
#
# Environment overrides (mainly for offline tests/mirrors):
#   SPACEPRO_INSTALL_BASE_URL  directory URL containing <asset> and SHA256SUMS
#
# The installer never disables checksum verification. On mismatch it aborts
# without installing anything.

set -euo pipefail

REPO_SLUG="Boulea7/pico-space-pro-kit"
GITHUB_RELEASES="https://github.com/${REPO_SLUG}/releases"

VERSION="latest"
INSTALL_DIR="${SPACEPRO_INSTALL_DIR:-$HOME/.local/bin}"
DRY_RUN=0
ADD_PATH=0

usage() {
	cat <<'EOF'
Usage: install.sh [options]

Options:
  --version <tag>      Release tag to install (default: latest, e.g. v0.3.0)
  --install-dir <dir>  Destination directory for the spacepro binary
                       (default: $HOME/.local/bin or SPACEPRO_INSTALL_DIR)
  --add-path           Append the install directory to the shell profile
                       (idempotent; default: print PATH guidance only)
  --dry-run            Print the plan and detected platform without downloading
  -h, --help           Show this help
EOF
}

info() { printf 'spacepro-install: %s\n' "$*" >&2; }
die() { printf 'spacepro-install: ERROR: %s\n' "$*" >&2; exit 1; }

while [ $# -gt 0 ]; do
	case "$1" in
		--version)
			[ $# -ge 2 ] || die "--version requires a tag argument"
			VERSION="$2"; shift 2 ;;
		--version=*)
			VERSION="${1#--version=}"; shift ;;
		--install-dir)
			[ $# -ge 2 ] || die "--install-dir requires a directory argument"
			INSTALL_DIR="$2"; shift 2 ;;
		--install-dir=*)
			INSTALL_DIR="${1#--install-dir=}"; shift ;;
		--add-path)
			ADD_PATH=1; shift ;;
		--dry-run)
			DRY_RUN=1; shift ;;
		-h|--help)
			usage; exit 0 ;;
		*)
			usage >&2; die "unknown argument: $1" ;;
	esac
done

# --- Platform / architecture detection -------------------------------------
OS_RAW="$(uname -s 2>/dev/null || echo unknown)"
ARCH_RAW="$(uname -m 2>/dev/null || echo unknown)"

case "$OS_RAW" in
	Darwin) OS="darwin" ;;
	Linux)  OS="linux" ;;
	MINGW*|MSYS*|CYGWIN*)
		cat >&2 <<'EOF'
spacepro-install: Windows is supported via the release ZIP (spacepro-windows-amd64.zip).
  1. Download it from https://github.com/Boulea7/pico-space-pro-kit/releases
  2. Extract spacepro.exe into a directory on your PATH (for example %USERPROFILE%\\bin)
  3. Open a new terminal and run: spacepro --version
The macOS/Linux install.sh automates the tarball flow; a PowerShell installer is
tracked separately. See the release notes for the Windows asset and SHA256SUMS.
EOF
		exit 0 ;;
	*)
		die "unsupported operating system: ${OS_RAW}; use macOS or Linux, or download a release asset manually" ;;
esac

case "$ARCH_RAW" in
	arm64|aarch64) ARCH="arm64" ;;
	x86_64|amd64)  ARCH="amd64" ;;
	*) die "unsupported architecture: ${ARCH_RAW}" ;;
esac

ASSET_NAME="spacepro-${OS}-${ARCH}"

# --- Resolve asset base URL -------------------------------------------------
if [ -n "${SPACEPRO_INSTALL_BASE_URL:-}" ]; then
	ASSET_BASE="${SPACEPRO_INSTALL_BASE_URL%/}"
	VERSION_LABEL="$VERSION"
else
	if [ "$VERSION" = "latest" ]; then
		ASSET_BASE="${GITHUB_RELEASES}/latest/download"
		VERSION_LABEL="latest"
	else
		case "$VERSION" in
			v*) TAG="$VERSION" ;;
			*)  TAG="v${VERSION}" ;;
		esac
		ASSET_BASE="${GITHUB_RELEASES}/download/${TAG}"
		VERSION_LABEL="$TAG"
	fi
fi

info "platform=${OS}/${ARCH} asset=${ASSET_NAME} version=${VERSION_LABEL}"
info "asset base: ${ASSET_BASE}"
info "install directory: ${INSTALL_DIR}"

if [ "$DRY_RUN" -eq 1 ]; then
	if [ "$ADD_PATH" -eq 1 ]; then
		PATH_STEP="Append ${INSTALL_DIR} to the shell profile (idempotent)"
	else
		PATH_STEP="Print PATH guidance if ${INSTALL_DIR} is not on PATH"
	fi
	cat <<EOF
[dry-run] Would perform the following steps:
  1. Download ${ASSET_BASE}/${ASSET_NAME}
  2. Download ${ASSET_BASE}/SHA256SUMS
  3. Verify the SHA-256 of ${ASSET_NAME} against SHA256SUMS (abort on mismatch)
  4. Install the verified binary as ${INSTALL_DIR}/spacepro (chmod 0755)
  5. ${PATH_STEP}
No files were downloaded or changed.
EOF
	exit 0
fi

# --- Download and verify ----------------------------------------------------
command -v curl >/dev/null 2>&1 || command -v wget >/dev/null 2>&1 \
	|| die "either curl or wget is required to download release assets"

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/spacepro-install.XXXXXX")"
cleanup() { rm -rf -- "$TMP_DIR"; }
trap cleanup EXIT

download() {
	local url="$1" out="$2"
	if command -v curl >/dev/null 2>&1; then
		curl -fL --retry 3 --connect-timeout 15 -sS -o "$out" "$url"
	else
		wget -q --tries=3 -O "$out" "$url"
	fi
}

ASSET_PATH="${TMP_DIR}/${ASSET_NAME}"
SUMS_PATH="${TMP_DIR}/SHA256SUMS"

info "downloading ${ASSET_NAME} ..."
download "${ASSET_BASE}/${ASSET_NAME}" "$ASSET_PATH" \
	|| die "download failed for ${ASSET_NAME} (check the version and network)"

# Release manifests have shipped as both SHA256SUMS.txt (v0.3.0) and
# SHA256SUMS; accept either. The manifest is mandatory for verification.
sums_downloaded=0
for sums_name in SHA256SUMS.txt SHA256SUMS; do
	if download "${ASSET_BASE}/${sums_name}" "$SUMS_PATH" 2>/dev/null; then
		sums_downloaded=1
		info "downloading ${sums_name} ..."
		break
	fi
done
[ "$sums_downloaded" -eq 1 ] \
	|| die "download failed for SHA256SUMS(.txt); refusing to install without verification"

[ -s "$ASSET_PATH" ] || die "downloaded asset is empty: ${ASSET_NAME}"
[ -s "$SUMS_PATH" ] || die "SHA256SUMS manifest is empty"

expected_hash="$(awk -v name="$ASSET_NAME" '{
	line=$0
	hash=$1
	file=$2
	sub(/^\*/, "", file)
	if (file == name) { print hash; exit }
}' "$SUMS_PATH")"
[ -n "$expected_hash" ] || die "SHA256SUMS has no entry for ${ASSET_NAME}"

if command -v sha256sum >/dev/null 2>&1; then
	actual_hash="$(sha256sum "$ASSET_PATH" | awk '{print $1}')"
else
	command -v shasum >/dev/null 2>&1 || die "neither sha256sum nor shasum is available"
	actual_hash="$(shasum -a 256 "$ASSET_PATH" | awk '{print $1}')"
fi

if [ "$expected_hash" != "$actual_hash" ]; then
	die "SHA-256 verification failed for ${ASSET_NAME}: expected ${expected_hash}, got ${actual_hash}. The download may be corrupted or tampered; aborting."
fi
info "SHA-256 verified: ${actual_hash}"

# --- Install ----------------------------------------------------------------
mkdir -p "$INSTALL_DIR"
if command -v install >/dev/null 2>&1; then
	install -m 0755 "$ASSET_PATH" "${INSTALL_DIR}/spacepro"
else
	cp "$ASSET_PATH" "${INSTALL_DIR}/spacepro"
	chmod 0755 "${INSTALL_DIR}/spacepro"
fi
info "installed ${INSTALL_DIR}/spacepro"

# --- PATH guidance / optional profile update --------------------------------
case ":${PATH}:" in
	*":${INSTALL_DIR}:"*)
		info "${INSTALL_DIR} is already on PATH." ;;
	*)
		if [ "$ADD_PATH" -eq 1 ]; then
			shell_name="$(basename "${SHELL:-/bin/sh}")"
			case "$shell_name" in
				zsh) rc_file="${HOME}/.zshrc" ;;
				bash) rc_file="${HOME}/.bashrc" ;;
				*) rc_file="${HOME}/.profile" ;;
			esac
			marker="# spacepro installer (added by install.sh)"
			if [ -f "$rc_file" ] && grep -qF "$INSTALL_DIR" "$rc_file"; then
				info "${rc_file} already references ${INSTALL_DIR}; not modifying."
			else
				printf '\n%s\nexport PATH="%s:$PATH"\n' "$marker" "$INSTALL_DIR" >> "$rc_file"
				info "added PATH export to ${rc_file}; open a new shell or run: source ${rc_file}"
			fi
		else
			cat >&2 <<EOF
spacepro-install: ${INSTALL_DIR} is not on your PATH.
Add this line to your shell profile (~/.zshrc for zsh, ~/.bashrc for bash):
  export PATH="${INSTALL_DIR}:\$PATH"
Then open a new terminal or run: source <your profile>
Or re-run with --add-path to append it automatically.
EOF
		fi
		;;
esac

"${INSTALL_DIR}/spacepro" --version 2>/dev/null && info "spacepro is ready." \
	|| info "installed; run 'spacepro --help' in a new shell to verify."
