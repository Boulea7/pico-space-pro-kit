package apple

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	defaultShortcutsOutDir = "./spacepro-apple-shortcuts"
	defaultBridgeBaseURL   = "http://127.0.0.1:18765"
)

// ExportedTemplate describes one sanitized companion file written (or planned) by shortcuts-export.
type ExportedTemplate struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Mode        string `json:"mode"`
	Bytes       int    `json:"bytes"`
	SHA256      string `json:"sha256"`
	Description string `json:"description"`
	Written     bool   `json:"written"`
}

// ShortcutsExportResult is returned by `spacepro apple shortcuts-export`.
type ShortcutsExportResult struct {
	DryRun    bool               `json:"dry_run"`
	OutDir    string             `json:"out_dir"`
	BridgeURL string             `json:"bridge_url"`
	Overwrite bool               `json:"overwrite"`
	Files     []ExportedTemplate `json:"files"`
}

type shortcutTemplateDef struct {
	name        string
	perm        os.FileMode
	description string
	content     string
}

func newShortcutsExportCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		outDir    string
		bridgeURL string
		overwrite bool
	)

	cmd := &cobra.Command{
		Use:   "shortcuts-export",
		Short: "Export sanitized Apple Watch Shortcuts, iOS Share Sheet Drop, macOS Focus Hook, Finder Quick Action, and LaunchAgent templates",
		RunE: func(cmd *cobra.Command, _ []string) error {
			outDir = strings.TrimSpace(outDir)
			if outDir == "" {
				return cli.ValidationError("INVALID_OUT_DIR", "--out directory must not be empty.")
			}
			bridgeURL = strings.TrimRight(strings.TrimSpace(bridgeURL), "/")
			if err := validateBridgeBaseURL(bridgeURL); err != nil {
				return cli.ValidationError("INVALID_BRIDGE_URL", err.Error())
			}

			defs := buildShortcutTemplates(bridgeURL)
			res := ShortcutsExportResult{
				DryRun:    app.Options.DryRun,
				OutDir:    outDir,
				BridgeURL: bridgeURL,
				Overwrite: overwrite,
				Files:     make([]ExportedTemplate, 0, len(defs)),
			}

			if !app.Options.DryRun {
				if err := hooks.mkdirAll(outDir, 0o755); err != nil {
					return cli.RuntimeError("SHORTCUTS_MKDIR_FAILED", fmt.Sprintf("Failed to create output directory %s: %v", outDir, err), err)
				}
				if !overwrite {
					for _, d := range defs {
						target := filepath.Join(outDir, d.name)
						if hooks.pathExists(target) {
							return cli.ConflictError(
								"SHORTCUTS_FILE_EXISTS",
								fmt.Sprintf("Target template already exists: %s", target),
								"Pass --overwrite to replace existing template files, or choose a fresh --out directory.",
								fmt.Sprintf("spacepro apple shortcuts-export --out %s --overwrite", outDir),
							)
						}
					}
				}
			}

			for _, d := range defs {
				target := filepath.Join(outDir, d.name)
				raw := []byte(d.content)
				sum := sha256.Sum256(raw)
				entry := ExportedTemplate{
					Name:        d.name,
					Path:        target,
					Mode:        fmt.Sprintf("%04o", d.perm),
					Bytes:       len(raw),
					SHA256:      hex.EncodeToString(sum[:]),
					Description: d.description,
				}
				if !app.Options.DryRun {
					if err := hooks.writeFile(target, raw, d.perm); err != nil {
						return cli.RuntimeError("SHORTCUTS_WRITE_FAILED", fmt.Sprintf("Failed to write %s: %v", target, err), err)
					}
					entry.Written = true
				}
				res.Files = append(res.Files, entry)
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				renderShortcutsExportHuman(w, res, color)
			})
		},
	}

	cmd.Flags().StringVar(&outDir, "out", defaultShortcutsOutDir, "Output directory for companion templates")
	cmd.Flags().StringVar(&bridgeURL, "bridge-url", defaultBridgeBaseURL, "Watch bridge base URL used inside generated templates")
	cmd.Flags().BoolVar(&overwrite, "overwrite", false, "Overwrite existing files in --out directory")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func validateBridgeBaseURL(raw string) error {
	if raw == "" {
		return fmt.Errorf("--bridge-url must not be empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid --bridge-url %q: %w", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("--bridge-url must use http or https scheme")
	}
	if u.Host == "" {
		return fmt.Errorf("--bridge-url must include host[:port]")
	}
	return nil
}

func buildShortcutTemplates(bridgeURL string) []shortcutTemplateDef {
	return []shortcutTemplateDef{
		{
			name:        "watch-shortcuts-recipes.md",
			perm:        0o644,
			description: "Apple Watch Shortcuts (`Get Contents of URL`) POST recipes for Recenter, Screenshot, Ping, Focus Sync, and Quick Launch",
			content:     renderWatchShortcutsRecipes(bridgeURL),
		},
		{
			name:        "ios-share-sheet-drop.md",
			perm:        0o644,
			description: "iOS/iPadOS Share Sheet Shortcut recipe to drop Photos, MV-HEVC spatial videos, APKs, or URLs to Space Pro",
			content:     renderIOSShareSheetDrop(bridgeURL),
		},
		{
			name:        "macos-focus-hook.sh",
			perm:        0o755,
			description: "Zero-FDA macOS Focus Automation shell hook toggling headset Do-Not-Disturb via Watch Bridge",
			content:     renderMacOSFocusHook(bridgeURL),
		},
		{
			name:        "macos-quick-action-drop.sh",
			perm:        0o755,
			description: "macOS Finder Quick Action script pushing selected files (including Apple MV-HEVC spatial videos) to Space Pro",
			content:     renderMacOSQuickActionDrop(bridgeURL),
		},
		{
			name:        "com.spacepro.watch-bridge.plist.template",
			perm:        0o600,
			description: "Sanitized macOS LaunchAgent plist template for `spacepro apple watch-bridge serve` (placeholder token only)",
			content:     renderWatchBridgePlistTemplate(),
		},
	}
}

func renderWatchShortcutsRecipes(bridgeURL string) string {
	return fmt.Sprintf(`# Apple Watch Shortcuts Recipes for PICO Space Pro

> **Design constraints (Apple TN3135 & watchOS Shortcuts)**:
> - Use **Get Contents of URL** (HTTP/HTTPS JSON) — avoid Watch Shortcuts "Run Script Over SSH", which is restricted/unreliable on watchOS.
> - Keep every Watch action under **3–5 seconds** so watchOS does not suspend the Shortcut when you lower your wrist.
> - Prefer exposing your Mac bridge via **Tailscale Serve HTTPS** or trusted local HTTPS; never hardcode real tokens in shared docs.

## Prerequisites

1. Generate a strong secret token on your Mac:
   `+"```bash"+`
   export SPACEPRO_BRIDGE_TOKEN="$(openssl rand -hex 24)"
   spacepro apple watch-bridge serve --bind 127.0.0.1:18765 --confirm
   `+"```"+`
2. In every Shortcut below, replace `+"`<SET_SPACEPRO_BRIDGE_TOKEN>`"+` with your token and replace `+"`%s`"+` with your Mac's reachable HTTPS/LAN bridge URL (for example `+"`https://mac.example.ts.net`"+` or `+"`http://192.0.2.10:18765`"+`).
3. Enable **"Show on Apple Watch"** in each Shortcut's details inspector and grant **Local Network** permission on iPhone/Watch when prompted.

---

## Recipe 1: Recenter View (`+"`POST /v1/action/recenter`"+`)

1. Add **Get Contents of URL**
   - **URL**: `+"`%s/v1/action/recenter`"+`
   - **Method**: `+"`POST`"+`
   - **Headers**:
     - `+"`Authorization`"+` = `+"`Bearer <SET_SPACEPRO_BRIDGE_TOKEN>`"+`
2. Add **Show Notification** (optional): `+"`Space Pro view recentered`"+`

## Recipe 2: Capture Screenshot (`+"`POST /v1/action/screenshot`"+`)

1. Add **Get Contents of URL**
   - **URL**: `+"`%s/v1/action/screenshot`"+`
   - **Method**: `+"`POST`"+`
   - **Headers**:
     - `+"`Authorization`"+` = `+"`Bearer <SET_SPACEPRO_BRIDGE_TOKEN>`"+`
2. Add **Get Dictionary Value** for key `+"`filename`"+` and **Show Notification**: `+"`Saved: [Dictionary Value]`"+`

## Recipe 3: Find My Headset Ping (`+"`POST /v1/action/ping`"+`)

1. Add **Get Contents of URL**
   - **URL**: `+"`%s/v1/action/ping`"+`
   - **Method**: `+"`POST`"+`
   - **Headers**:
     - `+"`Authorization`"+` = `+"`Bearer <SET_SPACEPRO_BRIDGE_TOKEN>`"+`

## Recipe 4: Toggle Headset Focus / Do Not Disturb (`+"`POST /v1/action/focus`"+`)

1. Add **Get Contents of URL**
   - **URL**: `+"`%s/v1/action/focus`"+`
   - **Method**: `+"`POST`"+`
   - **Headers**:
     - `+"`Authorization`"+` = `+"`Bearer <SET_SPACEPRO_BRIDGE_TOKEN>`"+`
     - `+"`Content-Type`"+` = `+"`application/json`"+`
   - **Request Body (JSON)**:
     - `+"`mode`"+` (Text): `+"`Work`"+`
     - `+"`active`"+` (Boolean): `+"`true`"+` (create a companion Shortcut with `+"`false`"+` to turn DND off)

## Recipe 5: Quick Launch Allowlisted App (`+"`POST /v1/action/launch`"+`)

> Only package names explicitly passed via `+"`--allow-package`"+` on the Mac bridge are accepted (HTTP 403 otherwise).

1. Start bridge with your allowlisted packages, e.g. `+"`--allow-package com.example.spatialapp`"+`.
2. Add **Get Contents of URL**
   - **URL**: `+"`%s/v1/action/launch`"+`
   - **Method**: `+"`POST`"+`
   - **Headers**:
     - `+"`Authorization`"+` = `+"`Bearer <SET_SPACEPRO_BRIDGE_TOKEN>`"+`
     - `+"`Content-Type`"+` = `+"`application/json`"+`
   - **Request Body (JSON)**:
     - `+"`package`"+` (Text): `+"`com.example.spatialapp`"+`

## Recipe 6: Quick Headset & Battery Status (`+"`GET /v1/status`"+`)

1. Add **Get Contents of URL**
   - **URL**: `+"`%s/v1/status`"+`
   - **Method**: `+"`GET`"+`
   - **Headers**:
     - `+"`Authorization`"+` = `+"`Bearer <SET_SPACEPRO_BRIDGE_TOKEN>`"+`
2. Parse `+"`headset.battery_level`"+` and `+"`headset.wakefulness`"+` to display on your Watch face or notification.
`, bridgeURL, bridgeURL, bridgeURL, bridgeURL, bridgeURL, bridgeURL, bridgeURL)
}

func renderIOSShareSheetDrop(bridgeURL string) string {
	return fmt.Sprintf(`# iOS / iPadOS Share Sheet Drop to PICO Space Pro

Send iPhone Photos, **Apple MV-HEVC Spatial Videos** (`+"`.mov`"+`, natively playable on PICO OS 6!), PDFs, APKs, or Safari URLs directly to PICO Space Pro via your Mac companion bridge — zero jailbreak required.

## File / Photo / Spatial Video Drop (`+"`POST /v1/drop`"+`)

1. Open **Shortcuts** on iPhone/iPad -> tap **+** -> name it `+"`Drop to Space Pro`"+`.
2. Tap **(i)** -> enable **Show in Share Sheet**.
3. Configure input: **Receive Images, Media, Files from Share Sheet**.
4. Add **Repeat with Each** item in **Shortcut Input**:
   - Add **Get Contents of URL**:
     - **URL**: `+"`%s/v1/drop`"+`
     - **Method**: `+"`POST`"+`
     - **Headers**:
       - `+"`Authorization`"+` = `+"`Bearer <SET_SPACEPRO_BRIDGE_TOKEN>`"+`
     - **Request Body**: **Form** (`+"`multipart/form-data`"+`)
       - Field `+"`file`"+` (Type: **File**) = **Repeat Item**
   - Add **Get Dictionary Value** for key `+"`remote_path`"+`
5. Add **Show Notification**: `+"`Dropped to Space Pro: [remote_path]`"+`.

## URL / Plain-Text Drop (`+"`POST /v1/clipboard/push`"+`)

For Safari links or notes (protected by the bridge's built-in secret/OTP guard):

1. Create a second Share Sheet Shortcut receiving **URLs and Text**.
2. Add **Get Contents of URL**:
   - **URL**: `+"`%s/v1/clipboard/push`"+`
   - **Method**: `+"`POST`"+`
   - **Headers**:
     - `+"`Authorization`"+` = `+"`Bearer <SET_SPACEPRO_BRIDGE_TOKEN>`"+`
     - `+"`Content-Type`"+` = `+"`application/json`"+`
   - **Request Body (JSON)**:
     - `+"`text`"+` (Text) = **Shortcut Input**

> **Note**: PICO Space Pro natively plays Apple MV-HEVC spatial `+"`.mov`"+` recordings dropped into `+"`/sdcard/Download/AppleDrop`"+` without SBS transcoding.
`, bridgeURL, bridgeURL)
}

func renderMacOSFocusHook(bridgeURL string) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
# Zero-FDA macOS Focus Automation hook for PICO Space Pro.
#
# Wire this script inside Apple Shortcuts -> Automation -> Focus (On / Off)
# with "Run Immediately" -> "Run Shell Script":
#   ./macos-focus-hook.sh "Work" on
#   ./macos-focus-hook.sh "Work" off
#
# Token lookup order (never hardcode real secrets in this script):
#   1. SPACEPRO_BRIDGE_TOKEN environment variable
#   2. macOS Keychain generic password item named "spacepro-watch-bridge"
#      (store once via: security add-generic-password -a "$USER" -s spacepro-watch-bridge -w)

set -euo pipefail

MODE="${1:-Do Not Disturb}"
STATE="${2:-on}"
BRIDGE_URL="${SPACEPRO_BRIDGE_URL:-%s}"

case "$STATE" in
  on|true|1)   ACTIVE="true" ;;
  off|false|0) ACTIVE="false" ;;
  *)
    echo "Usage: $0 <focus-mode> <on|off>" >&2
    exit 2
    ;;
esac

TOKEN="${SPACEPRO_BRIDGE_TOKEN:-}"
if [[ -z "$TOKEN" ]] && command -v security >/dev/null 2>&1; then
  TOKEN="$(security find-generic-password -s spacepro-watch-bridge -w 2>/dev/null || true)"
fi
if [[ -z "$TOKEN" ]]; then
  echo "ERROR: Set SPACEPRO_BRIDGE_TOKEN or store keychain item 'spacepro-watch-bridge'." >&2
  exit 1
fi

# Safely escape MODE via python3 if present, otherwise strip quotes/backslashes.
if command -v python3 >/dev/null 2>&1; then
  PAYLOAD="$(python3 -c 'import json,sys; print(json.dumps({"mode": sys.argv[1], "active": sys.argv[2] == "true"}))' "$MODE" "$ACTIVE")"
else
  SAFE_MODE="${MODE//\"/}"
  SAFE_MODE="${SAFE_MODE//\\/}"
  PAYLOAD="{\"mode\":\"${SAFE_MODE}\",\"active\":${ACTIVE}}"
fi

curl --silent --show-error --fail --max-time 3 \
  -X POST "${BRIDGE_URL}/v1/action/focus" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d "$PAYLOAD"
echo
`, bridgeURL)
}

func renderMacOSQuickActionDrop(bridgeURL string) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
# macOS Finder Quick Action: Push selected files (including Apple MV-HEVC spatial
# videos, photos, PDFs, or APKs) to PICO Space Pro via the authenticated Watch Bridge.
#
# Setup in macOS Shortcuts or Automator:
#   1. Create Quick Action receiving "files or folders" in "Finder"
#   2. Add "Run Shell Script" (Pass input: as arguments)
#   3. Call this script with "$@"

set -euo pipefail

BRIDGE_URL="${SPACEPRO_BRIDGE_URL:-%s}"
TOKEN="${SPACEPRO_BRIDGE_TOKEN:-}"
if [[ -z "$TOKEN" ]] && command -v security >/dev/null 2>&1; then
  TOKEN="$(security find-generic-password -s spacepro-watch-bridge -w 2>/dev/null || true)"
fi
if [[ -z "$TOKEN" ]]; then
  echo "ERROR: Set SPACEPRO_BRIDGE_TOKEN or add keychain item 'spacepro-watch-bridge'." >&2
  exit 1
fi

if [[ "$#" -eq 0 ]]; then
  echo "Usage: $0 <file1> [file2 ...]" >&2
  exit 2
fi

for f in "$@"; do
  if [[ ! -f "$f" ]]; then
    echo "Skipping non-regular file: $f" >&2
    continue
  fi
  echo "Dropping $(basename "$f") -> Space Pro..."
  curl --silent --show-error --fail --max-time 60 \
    -X POST "${BRIDGE_URL}/v1/drop" \
    -H "Authorization: Bearer ${TOKEN}" \
    -F "file=@${f}"
  echo
done
`, bridgeURL)
}

func renderWatchBridgePlistTemplate() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<!--
  Sanitized macOS LaunchAgent template for ` + "`spacepro apple watch-bridge serve`" + `.
  1. Replace <SET_SPACEPRO_BINARY_PATH>, <SET_SPACEPRO_BRIDGE_TOKEN>, and <SET_HOME_DIR>.
  2. Copy to ~/Library/LaunchAgents/com.spacepro.watch-bridge.plist with mode 0600.
  3. Load via: launchctl bootstrap "gui/$(id -u)" ~/Library/LaunchAgents/com.spacepro.watch-bridge.plist
  4. Never commit the filled plist (contains your personal bridge token).
-->
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.spacepro.watch-bridge</string>
    <key>ProgramArguments</key>
    <array>
        <string>&lt;SET_SPACEPRO_BINARY_PATH&gt;</string>
        <string>apple</string>
        <string>watch-bridge</string>
        <string>serve</string>
        <string>--bind</string>
        <string>127.0.0.1:18765</string>
        <string>--confirm</string>
    </array>
    <key>EnvironmentVariables</key>
    <dict>
        <key>PATH</key>
        <string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin</string>
        <key>SPACEPRO_BRIDGE_TOKEN</key>
        <string>&lt;SET_SPACEPRO_BRIDGE_TOKEN&gt;</string>
    </dict>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>ThrottleInterval</key>
    <integer>10</integer>
    <key>StandardOutPath</key>
    <string>&lt;SET_HOME_DIR&gt;/Library/Logs/spacepro-watch-bridge.log</string>
    <key>StandardErrorPath</key>
    <string>&lt;SET_HOME_DIR&gt;/Library/Logs/spacepro-watch-bridge.log</string>
</dict>
</plist>
`
}

func renderShortcutsExportHuman(w io.Writer, r ShortcutsExportResult, color bool) {
	title := "Apple Companion Shortcuts & Automation Templates"
	if r.DryRun {
		title += " (Dry Run)"
	}
	cli.PrintHeader(w, title, color)
	cli.PrintKV(w, "Output Dir", r.OutDir)
	cli.PrintKV(w, "Bridge URL", r.BridgeURL)
	cli.PrintKV(w, "Templates", fmt.Sprintf("%d files", len(r.Files)))
	fmt.Fprintln(w)

	rows := make([][]string, 0, len(r.Files))
	for _, f := range r.Files {
		state := "planned"
		if f.Written {
			state = "written"
		}
		rows = append(rows, []string{cli.Badge(state, color), f.Name, f.Mode, fmt.Sprintf("%dB", f.Bytes), f.Description})
	}
	cli.PrintTable(w, []string{"STATE", "FILE", "MODE", "SIZE", "PURPOSE"}, rows)
	fmt.Fprintln(w)
	if r.DryRun {
		cli.PrintHint(w, "Dry run: no files written. Re-run without --dry-run to materialize templates.", color)
	} else {
		cli.PrintHint(w, "Replace <SET_SPACEPRO_BRIDGE_TOKEN> with a secret generated via `openssl rand -hex 24`.", color)
	}
}
