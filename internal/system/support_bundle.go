package system

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

var (
	reBundleWifiConnected = regexp.MustCompile(`(?i)(Wifi is connected to\s+)"[^"]*"`)
	reBundleSSIDQuoted    = regexp.MustCompile(`(?i)\b(SSID:\s*)"[^"]*"`)
	reBundleSSIDBare      = regexp.MustCompile(`(?i)\b(SSID:\s*)([^,\r\n]+)`)
	reBundleMAC           = regexp.MustCompile(`\b(?:[0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}\b`)
	reBundleADBDeviceLine = regexp.MustCompile(`^(\S+)(\s+(?:device|offline|unauthorized|recovery|sideload)\b.*)$`)
)

// redactSupportBundleText strictly strips secrets, IPs, Wi-Fi SSID/BSSID/MACs, and all ADB device serials.
func redactSupportBundleText(s string) string {
	out := cli.RedactString(s)
	out = reBundleWifiConnected.ReplaceAllString(out, `${1}"<REDACTED_SSID>"`)
	out = reBundleSSIDQuoted.ReplaceAllString(out, `${1}"<REDACTED_SSID>"`)
	out = reBundleSSIDBare.ReplaceAllStringFunc(out, func(m string) string {
		if strings.Contains(m, "<REDACTED_SSID>") {
			return m
		}
		parts := reBundleSSIDBare.FindStringSubmatch(m)
		if len(parts) < 3 {
			return m
		}
		return parts[1] + "<REDACTED_SSID>"
	})
	out = reBundleMAC.ReplaceAllString(out, "<REDACTED_MAC>")

	lines := strings.Split(out, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "List of devices") || trimmed == "" {
			continue
		}
		if m := reBundleADBDeviceLine.FindStringSubmatch(trimmed); len(m) == 3 {
			lines[i] = "<REDACTED_SERIAL>" + m[2]
		}
	}
	return strings.Join(lines, "\n")
}

// SupportBundleFile records one redacted file inside a generated support zip.
type SupportBundleFile struct {
	Name   string `json:"name"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// SupportBundleResult is the structured payload for `spacepro system support-bundle`.
type SupportBundleResult struct {
	DryRun      bool                `json:"dry_run,omitempty"`
	OutputPath  string              `json:"output_path"`
	Redacted    bool                `json:"redacted"`
	FileCount   int                 `json:"file_count"`
	Files       []SupportBundleFile `json:"files"`
	DeviceFound bool                `json:"device_found"`
}

func newSupportBundleCmd(app *cli.App) *cobra.Command {
	var (
		outPath     string
		includeHost bool
	)
	cmd := &cobra.Command{
		Use:   "support-bundle",
		Short: "Create a zero-leak redacted diagnostic zip bundle (serials, IPs, tokens, and keys always redacted)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if outPath == "" {
				outPath = fmt.Sprintf("spacepro-support-bundle-%s.zip", time.Now().UTC().Format("20060102-150405"))
			}

			type bundleProbe struct {
				filename string
				shellCmd string
			}
			deviceProbes := []bundleProbe{
				{filename: "device/props.txt", shellCmd: `for p in ro.product.model ro.pxr.product.name ro.product.board ro.build.version.release ro.build.version.sdk ro.build.display.id ro.build.type ro.debuggable ro.boot.flash.locked ro.boot.verifiedbootstate ro.boot.vbmeta.device_state ro.boot.hypervisor.version ro.boot.hypervisor.protected_vm.supported; do printf '%s=%s\n' "$p" "$(getprop $p)"; done`},
				{filename: "device/wifi.txt", shellCmd: `cmd wifi status 2>/dev/null || true`},
				{filename: "device/display.txt", shellCmd: `dumpsys display 2>/dev/null | grep -m1 'DisplayDeviceInfo{' || true`},
				{filename: "device/audio.txt", shellCmd: `dumpsys audio 2>/dev/null | awk '/^- STREAM_MUSIC:/{s=1} s{print; if(/Volume Group:/){s=0}}' || true`},
				{filename: "device/sensors.txt", shellCmd: `/system_ext/bin/SensorTest getcaminfo 2>/dev/null || true`},
				{filename: "device/openxr_manifest.json", shellCmd: `cat /vendor/etc/openxr/1/active_runtime.json 2>/dev/null || true`},
				{filename: "device/avf_vm_info.txt", shellCmd: `/apex/com.android.virt/bin/vm info 2>&1 || true`},
				{filename: "device/ports.txt", shellCmd: `awk 'NR>1 && $4=="0A" { split($2,a,":"); p=strtonum("0x" a[2]); if(p>0) printf "LISTEN :%d\n", p }' /proc/net/tcp /proc/net/tcp6 2>/dev/null | sort -u || true`},
			}

			if app.Options.DryRun {
				planned := make([]SupportBundleFile, 0, len(deviceProbes)+2)
				for _, p := range deviceProbes {
					planned = append(planned, SupportBundleFile{Name: p.filename})
				}
				if includeHost {
					planned = append(planned, SupportBundleFile{Name: "host/environment.txt"})
				}
				planned = append(planned, SupportBundleFile{Name: "manifest.json"})
				res := SupportBundleResult{
					DryRun:     true,
					OutputPath: outPath,
					Redacted:   true,
					FileCount:  len(planned),
					Files:      planned,
				}
				return renderSupportBundle(cmd, app, nil, res)
			}

			collected := map[string]string{}
			var devInfo *cli.DeviceInfo
			deviceFound := false

			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err == nil {
				deviceFound = true
				devInfo = adb.ToDeviceInfo(dev, "")
				app.SetLastDevice(devInfo)
				for _, p := range deviceProbes {
					out, _ := client.Shell(ctx, p.shellCmd)
					// Always force strict redaction on support bundles even if --no-redact was set globally.
					collected[p.filename] = redactSupportBundleText(out) + "\n"
				}
			} else {
				collected["device/status.txt"] = redactSupportBundleText(fmt.Sprintf("No online ADB device attached during collection: %v\n", err))
			}

			if includeHost {
				adbOut, _ := app.Runner.Run(ctx, "adb", "devices", "-l")
				picoOut, _ := app.Runner.Run(ctx, "pico-cli", "--version")
				hostText := fmt.Sprintf("host_os=%s\nhost_arch=%s\nadb_devices:\n%s\npico_cli_version:\n%s\n",
					runtime.GOOS, runtime.GOARCH, adbOut.Stdout, picoOut.Stdout)
				collected["host/environment.txt"] = redactSupportBundleText(hostText)
			}

			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil && filepath.Dir(outPath) != "." {
				return cli.RuntimeError("BUNDLE_DIR_ERROR", fmt.Sprintf("Failed to create output directory: %v", err), err)
			}
			f, err := os.Create(outPath)
			if err != nil {
				return cli.RuntimeError("BUNDLE_CREATE_ERROR", fmt.Sprintf("Failed to create %s: %v", outPath, err), err)
			}
			defer f.Close()

			zw := zip.NewWriter(f)
			var fileRecords []SupportBundleFile

			// Deterministic order
			orderedNames := make([]string, 0, len(collected))
			for k := range collected {
				orderedNames = append(orderedNames, k)
			}
			sortStrings(orderedNames)

			for _, name := range orderedNames {
				safeBody := redactSupportBundleText(collected[name])
				w, err := zw.Create(name)
				if err != nil {
					_ = zw.Close()
					return cli.RuntimeError("BUNDLE_WRITE_ERROR", "Failed to add entry to zip", err)
				}
				if _, err := io.WriteString(w, safeBody); err != nil {
					_ = zw.Close()
					return cli.RuntimeError("BUNDLE_WRITE_ERROR", "Failed to write entry to zip", err)
				}
				sum := sha256.Sum256([]byte(safeBody))
				fileRecords = append(fileRecords, SupportBundleFile{
					Name:   name,
					Bytes:  len(safeBody),
					SHA256: hex.EncodeToString(sum[:]),
				})
			}

			manifestObj := map[string]any{
				"schema_version": cli.SchemaVersion,
				"generated_at":   time.Now().UTC().Format(time.RFC3339),
				"redacted":       true,
				"device_found":   deviceFound,
				"files":          fileRecords,
			}
			manifestBytes, _ := json.MarshalIndent(manifestObj, "", "  ")
			mw, err := zw.Create("manifest.json")
			if err != nil {
				_ = zw.Close()
				return cli.RuntimeError("BUNDLE_WRITE_ERROR", "Failed to create manifest.json in zip", err)
			}
			if _, err := mw.Write(manifestBytes); err != nil {
				_ = zw.Close()
				return cli.RuntimeError("BUNDLE_WRITE_ERROR", "Failed to write manifest.json", err)
			}
			msum := sha256.Sum256(manifestBytes)
			fileRecords = append(fileRecords, SupportBundleFile{
				Name:   "manifest.json",
				Bytes:  len(manifestBytes),
				SHA256: hex.EncodeToString(msum[:]),
			})

			if err := zw.Close(); err != nil {
				return cli.RuntimeError("BUNDLE_CLOSE_ERROR", "Failed to finalize zip archive", err)
			}

			res := SupportBundleResult{
				OutputPath:  outPath,
				Redacted:    true,
				FileCount:   len(fileRecords),
				Files:       fileRecords,
				DeviceFound: deviceFound,
			}
			return renderSupportBundle(cmd, app, devInfo, res)
		},
	}

	cmd.Flags().StringVar(&outPath, "out", "", "Output zip path (default: ./spacepro-support-bundle-<timestamp>.zip)")
	cmd.Flags().BoolVar(&includeHost, "include-host", true, "Include redacted host adb/pico-cli environment summary")
	cli.AnnotateReadOnly(cmd)
	// Exclude from MCP because support-bundle creates/truncates --out zip files on host disk.
	cli.AnnotateNoMCP(cmd)
	return cmd
}

func renderSupportBundle(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res SupportBundleResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		title := "Zero-Leak Support Bundle Ready"
		if res.DryRun {
			title = "Zero-Leak Support Bundle Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "Output Zip", res.OutputPath)
		cli.PrintKV(w, "Redacted", fmt.Sprintf("%t (serials/IPs/tokens/keys stripped)", res.Redacted))
		cli.PrintKV(w, "Files", fmt.Sprintf("%d", res.FileCount))
	})
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}
