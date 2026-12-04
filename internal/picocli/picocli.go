// Package picocli is the first-class adapter layer for the official PICO
// `pico-cli` (npm package @picoxr/pico-cli). It owns PATH/version probing,
// the stable capability-to-argv command surface map, install guidance, and a
// thin execution helper so the rest of the Go domain packages do not each
// re-implement detection and missing-binary remediation.
//
// The package is intentionally offline-testable: every subprocess interaction
// goes through cli.CommandRunner and tests use cli.FakeRunner with fixture
// outputs. Real command-surface parity against an installed pico-cli is a
// manual/real-machine check (see docs/iterate/contracts/B-T36.md).
package picocli

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// OfficialNPMPackage is the published package name used in install guidance.
const OfficialNPMPackage = "@picoxr/pico-cli"

// InstallCommand is the canonical install instruction shown to users/agents.
const InstallCommand = "npm install -g " + OfficialNPMPackage

// Installation describes a detected pico-cli binary.
type Installation struct {
	Installed  bool   `json:"installed"`
	Path       string `json:"path,omitempty"`
	Version    string `json:"version,omitempty"`
	VersionRaw string `json:"version_raw,omitempty"`
	ProbeNote  string `json:"probe_note,omitempty"`
}

var reSemVer = regexp.MustCompile(`v?(\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?)`)

// ParseVersion extracts a semantic version token from arbitrary `pico-cli
// --version` output (npm-style banners, plain "0.4.2", or "pico-cli v0.4.2").
func ParseVersion(raw string) string {
	m := reSemVer.FindStringSubmatch(raw)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

// Detect probes PATH for pico-cli and best-effort reads its version. It never
// returns an error for a missing binary; callers decide how to surface the
// not-installed state (status command reports it; execution commands return
// cli.OfflineError with install guidance).
func Detect(ctx context.Context, runner cli.CommandRunner) *Installation {
	path, err := runner.LookPath("pico-cli")
	if err != nil || strings.TrimSpace(path) == "" {
		return &Installation{Installed: false, ProbeNote: "pico-cli not found in PATH"}
	}
	inst := &Installation{Installed: true, Path: path}
	res, runErr := runner.Run(ctx, "pico-cli", "--version")
	raw := strings.TrimSpace(res.Stdout)
	if raw == "" {
		raw = strings.TrimSpace(res.Stderr)
	}
	inst.VersionRaw = raw
	inst.Version = ParseVersion(raw)
	if runErr != nil && inst.Version == "" {
		inst.ProbeNote = "pico-cli was found but its version probe did not return a parseable version"
	}
	return inst
}

// SurfaceEntry is one stable capability mapped to pico-cli argv.
type SurfaceEntry struct {
	Capability  string   `json:"capability"`
	Group       string   `json:"group"`
	Path        []string `json:"path"`
	ReadOnly    bool     `json:"read_only"`
	Mutating    bool     `json:"mutating"`
	Description string   `json:"description"`
}

// DefaultSurface returns the curated command surface the kit adapts. Paths
// are the argv tokens after the `pico-cli` binary; they are grounded in the
// wrappers already shipped under internal/xr and the documented official
// command groups. Entries marked Mutating are hidden by the MCP readonly
// gate when the tool is derived from the `pico-cli run` command annotation.
func DefaultSurface() []SurfaceEntry {
	return []SurfaceEntry{
		{
			Capability: "app-function-list", Group: "app-function",
			Path:        []string{"app-function", "list", "--format", "json"},
			ReadOnly:    true,
			Description: "List PICO OS 6 App Functions with package and schema metadata",
		},
		{
			Capability: "app-function-execute", Group: "app-function",
			Path:        []string{"app-function", "execute", "--format", "json"},
			Mutating:    true,
			Description: "Execute one App Function (append --function/--package/--params)",
		},
		{
			Capability: "system-status", Group: "app-function",
			Path:        []string{"app-function", "system", "status", "--format", "json"},
			ReadOnly:    true,
			Description: "High-level system status shortcut",
		},
		{
			Capability: "view-recenter", Group: "app-function",
			Path:        []string{"app-function", "view", "recenter", "--format", "json"},
			Mutating:    true,
			Description: "Recenter the headset view",
		},
		{
			Capability: "scene-inspector", Group: "scene-inspector",
			Path:        []string{"scene-inspector"},
			ReadOnly:    true,
			Description: "Inspect live Spatial Entity-Component scenes (append hierarchy/status/events/export)",
		},
		{
			Capability: "accessibility", Group: "accessibility",
			Path:        []string{"accessibility"},
			ReadOnly:    true,
			Description: "Contract-driven spatial accessibility audits (append runtime-audit/project-audit/inventory)",
		},
		{
			Capability: "capture-screenshot", Group: "capture",
			Path:        []string{"capture", "screenshot"},
			ReadOnly:    true,
			Description: "Capture a spatial FOV PNG (append --out/--spatial/--device)",
		},
		{
			Capability: "interact", Group: "interact",
			Path:        []string{"interact"},
			Mutating:    true,
			Description: "Observe and drive semantic UI nodes; query is read-only, act/perform mutate",
		},
		{
			Capability: "spatialml", Group: "spatialml",
			Path:        []string{"spatialml"},
			Mutating:    true,
			Description: "LiteRT/RelaxMR doctor, model, pipeline, onboard, setup workflows",
		},
		{
			Capability: "project", Group: "project",
			Path:        []string{"project"},
			Mutating:    true,
			Description: "Spatial project detect/compat/configure/create/icon",
		},
		{
			Capability: "emulator", Group: "emulator",
			Path:        []string{"emulator"},
			Mutating:    true,
			Description: "PICO Emulator status/list/doctor/setup/start/stop",
		},
		{
			Capability: "url-launch", Group: "url",
			Path:        []string{"url", "launch"},
			Mutating:    true,
			Description: "Launch a manifest URL on the headset (append --manifest-url)",
		},
		{
			Capability: "perf-trace-record", Group: "perf",
			Path:        []string{"perf", "trace", "record"},
			Mutating:    true,
			Description: "Record a Perfetto XR trace (append --package/--duration/--output)",
		},
	}
}

// SurfaceMap indexes the default surface by capability name.
func SurfaceMap() map[string]SurfaceEntry {
	entries := DefaultSurface()
	m := make(map[string]SurfaceEntry, len(entries))
	for _, e := range entries {
		m[e.Capability] = e
	}
	return m
}

// BuildArgs resolves a capability to its pico-cli argv and appends caller
// extra tokens (e.g. sub-action and flags). Unknown capabilities error.
func BuildArgs(capability string, extra ...string) ([]string, error) {
	entry, ok := SurfaceMap()[strings.TrimSpace(capability)]
	if !ok {
		known := make([]string, 0)
		for _, e := range DefaultSurface() {
			known = append(known, e.Capability)
		}
		return nil, fmt.Errorf("unknown pico-cli capability %q (known: %s)", capability, strings.Join(known, ", "))
	}
	args := make([]string, 0, len(entry.Path)+len(extra))
	args = append(args, entry.Path...)
	args = append(args, extra...)
	return args, nil
}

// InstallGuide returns the user/agent-facing install and PATH guidance.
func InstallGuide() []string {
	return []string{
		"Install the official PICO CLI: " + InstallCommand,
		"Verify the installation: pico-cli --version",
		"Ensure the npm global bin directory is on PATH (check with `npm prefix -g`; the bin directory is its `bin` subdirectory).",
		"On macOS with Homebrew Node, the global bin directory is typically under the Homebrew prefix; open a new shell after installing if `pico-cli` is not found.",
		"Then run `spacepro pico-cli status --json` to confirm detection and the adapted command surface.",
	}
}

// MissingRemediation is the shared remediation string for PICO_CLI_NOT_FOUND
// errors across the kit.
func MissingRemediation() string {
	return "Install via `" + InstallCommand + "` and ensure the npm global bin directory is on PATH."
}
