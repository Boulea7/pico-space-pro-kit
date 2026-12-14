#!/usr/bin/env bash
# Render the README diagram sources (docs/media/diagrams/*.mmd) to SVG.
#
# The .mmd files are the canonical Mermaid sources for the three diagrams
# embedded in README.md (architecture / wireless-bridge / agent-workflow).
# This script renders standalone SVG copies with a cool-white liquid-glass
# theme (cyan + amber, matching docs/media/hero.png).
#
# Usage:
#   bash tools/render-diagrams.sh
#
# Requirements: node and npx. @mermaid-js/mermaid-cli is fetched on demand
# with `npx -y @mermaid-js/mermaid-cli` (no repository dependency added).
# A system Google Chrome is reused as the headless browser when present;
# otherwise mermaid-cli's normal Puppeteer browser download is used.
#
# Failure policy: rendering is a best-effort build step. If npx/network or a
# browser is unavailable, the .mmd sources are kept (they are the source of
# truth and render inline on GitHub) and the script prints the exact manual
# command. The script never deletes the .mmd files.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
DIAG_DIR="${ROOT}/docs/media/diagrams"
MMDC_PKG="${MMDC_PKG:-@mermaid-js/mermaid-cli}"
SYSTEM_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

cd "${ROOT}"

if [[ ! -d "${DIAG_DIR}" ]]; then
  echo "render-diagrams: directory not found: ${DIAG_DIR}" >&2
  exit 2
fi
if ! command -v node >/dev/null 2>&1; then
  echo "render-diagrams: node not found on PATH; install Node.js 20+ first." >&2
  exit 2
fi
if ! command -v npx >/dev/null 2>&1; then
  echo "render-diagrams: npx not found on PATH; install Node.js (npm) first." >&2
  exit 2
fi

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/kit-render-diagrams.XXXXXX")"
MCONF="${TMP_DIR}/mermaid-config.json"
PCONF="${TMP_DIR}/puppeteer-config.json"

# Cool-white theme aligned with the hero banner palette.
cat > "${MCONF}" <<'JSON'
{
  "theme": "base",
  "themeVariables": {
    "fontFamily": "'Noto Sans SC', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', Inter, sans-serif",
    "fontSize": "16px",
    "background": "#ffffff",
    "primaryColor": "#EAF6FC",
    "primaryTextColor": "#123047",
    "primaryBorderColor": "#2E9BC4",
    "lineColor": "#4E9CC4",
    "secondaryColor": "#FFF3DF",
    "tertiaryColor": "#FFFFFF",
    "edgeLabelBackground": "#FFFFFF",
    "clusterBkg": "#F3FAFD",
    "clusterBorder": "#B7D9EA",
    "actorBkg": "#EAF6FC",
    "actorBorder": "#2E9BC4",
    "actorTextColor": "#123047",
    "signalColor": "#2E6E8E",
    "signalTextColor": "#123047",
    "labelBoxBkgColor": "#FFF3DF",
    "labelBoxBorderColor": "#E8932F",
    "labelTextColor": "#123047",
    "activationBkgColor": "#D8EEF9",
    "activationBorderColor": "#2E9BC4",
    "noteBkgColor": "#FFF3DF",
    "noteBorderColor": "#E8932F"
  },
  "flowchart": {
    "htmlLabels": true,
    "curve": "basis",
    "nodeSpacing": 45,
    "rankSpacing": 60,
    "padding": 14
  },
  "sequence": {
    "actorMargin": 70,
    "boxMargin": 14,
    "messageMargin": 40,
    "mirrorActors": false,
    "useMaxWidth": false
  }
}
JSON

if [[ -x "${SYSTEM_CHROME}" ]]; then
  cat > "${PCONF}" <<JSON
{
  "executablePath": "${SYSTEM_CHROME}",
  "args": ["--no-sandbox", "--disable-gpu", "--force-color-profile=srgb"]
}
JSON
else
  cat > "${PCONF}" <<'JSON'
{
  "args": ["--no-sandbox", "--disable-gpu", "--force-color-profile=srgb"]
}
JSON
fi

cleanup() {
  rm -f "${MCONF}" "${PCONF}"
  rmdir "${TMP_DIR}" 2>/dev/null || true
}
trap cleanup EXIT

shopt -s nullglob
sources=("${DIAG_DIR}"/*.mmd)
if [[ ${#sources[@]} -eq 0 ]]; then
  echo "render-diagrams: no .mmd sources found in ${DIAG_DIR}" >&2
  exit 2
fi

rendered=0
failed=0
for src in "${sources[@]}"; do
  name="$(basename "${src}" .mmd)"
  out="${DIAG_DIR}/${name}.svg"
  echo "==> ${name}.mmd -> ${name}.svg"
  # Skip Puppeteer's own Chrome download: the puppeteer config points at the
  # system Google Chrome on macOS; on other systems Puppeteer fetches its own.
  if PUPPETEER_SKIP_DOWNLOAD=true npx -y "${MMDC_PKG}" \
        -i "${src}" \
        -o "${out}" \
        -c "${MCONF}" \
        -p "${PCONF}" \
        -b "#ffffff"; then
    if [[ -s "${out}" ]] && head -c 200 "${out}" | grep -q "<svg"; then
      echo "    ok: docs/media/diagrams/${name}.svg ($(wc -c < "${out}" | tr -d ' ') bytes)"
      rendered=$((rendered + 1))
    else
      echo "    FAIL: ${name}.svg missing or not an SVG" >&2
      failed=$((failed + 1))
    fi
  else
    echo "    FAIL: mermaid-cli exited non-zero for ${name}.mmd" >&2
    failed=$((failed + 1))
  fi
done

echo
if [[ "${failed}" -eq 0 ]]; then
  echo "render-diagrams: rendered ${rendered}/${#sources[@]} diagrams to ${DIAG_DIR}"
  exit 0
fi

echo "render-diagrams: ${failed}/${#sources[@]} diagram(s) failed to render." >&2
echo "The .mmd sources in docs/media/diagrams/ are complete and are the" >&2
echo "canonical sources embedded in README.md (GitHub renders them inline)." >&2
echo "To render manually once network/browser is available:" >&2
echo "  npx -y @mermaid-js/mermaid-cli -i docs/media/diagrams/architecture.mmd \\" >&2
echo "    -o docs/media/diagrams/architecture.svg" >&2
echo "Re-run: bash tools/render-diagrams.sh" >&2
exit 0
