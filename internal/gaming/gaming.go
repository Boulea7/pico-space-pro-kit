package gaming

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Hooks enables offline testing of GitHub Release API calls and APK downloads.
type Hooks struct {
	HTTPClient *http.Client
	APIBaseURL string
}

var defaultHooks = Hooks{}

func (h Hooks) httpClient() *http.Client {
	if h.HTTPClient != nil {
		return h.HTTPClient
	}
	return &http.Client{Timeout: 30 * time.Second}
}

func (h Hooks) apiBaseURL() string {
	if strings.TrimSpace(h.APIBaseURL) != "" {
		return strings.TrimRight(h.APIBaseURL, "/")
	}
	return "https://api.github.com"
}

// RegisterGamingCommands registers `spacepro gaming` and its subcommands on root.
func RegisterGamingCommands(root *cobra.Command, app *cli.App) {
	RegisterGamingCommandsWithHooks(root, app, defaultHooks)
}

// RegisterGamingCommandsWithHooks registers gaming commands with injectable test hooks.
func RegisterGamingCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	gamingCmd := cli.NewGroupCommand(
		"gaming",
		"Local game previews, controller HID/UVC audit, verified gaming APK sideloader, and DualSense/Switch diagnostics",
		"",
	)

	gamingCmd.AddCommand(
		newDemoCmd(app),
		newAuditCmd(app),
		newInstallCmd(app, hooks),
		newControllerCheckCmd(app),
		newUVCCheckCmd(app),
	)

	root.AddCommand(gamingCmd)
}

// APKTarget describes a verified open-source gaming/streaming APK source.
type APKTarget struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Repo            string `json:"repo"`
	AssetPattern    string `json:"asset_pattern"`
	AllowPrerelease bool   `json:"allow_prerelease"`
	HostCompat      string `json:"host_compatibility"`
	LinuxHostOnly   bool   `json:"linux_host_only,omitempty"`
	Category        string `json:"category"`
	Notes           string `json:"notes"`
}

// PXPlayGuideNote documents PlayStation DualSense USB-C OTG adaptive triggers & haptics via PXPlay.
const PXPlayGuideNote = "PXPlay (commercial third-party PS5/PS4 Remote Play client; install from official vendor/Play Store) supports full DualSense USB-C OTG adaptive triggers and haptic feedback on PICO Space Pro. Note: plugging DualSense via USB-C OTG may hijack STREAM_MUSIC to the controller jack—run `spacepro gaming controller-check` if speaker audio drops."

// Catalog returns the verified list of open-source gaming/streaming APK targets.
func Catalog() []APKTarget {
	return []APKTarget{
		{
			ID:           "artemis",
			Name:         "Artemis (Moonlight Fork)",
			Repo:         "ClassicOldSong/moonlight-android",
			AssetPattern: `(?i)(artemis|app)-nonRoot(_game)?(-arm64-v8a)?-(pre-)?release\.apk$`,
			HostCompat:   "Windows Apollo / macOS Sunshine",
			Category:     "pc-streaming",
			Notes:        "Low-latency Moonlight fork with virtual display & ultra-low-latency decoding (pair with Apollo on Windows or Sunshine on macOS).",
		},
		{
			ID:           "moonlight-xr",
			Name:         "Moonlight Android XR (OpenXR 3D Stereo)",
			Repo:         "Gilleece/moonlight-android-xr",
			AssetPattern: `(?i)moonlight_XR.*\.apk$`,
			HostCompat:   "Windows / macOS / Linux (Sunshine / Apollo — OpenXR native + real-time 2D-to-3D stereo)",
			Category:     "pc-streaming",
			Notes:        "OpenXR-native Moonlight client for XR headsets with real-time 2D-to-3D stereo depth conversion (alias: moonlight-android-xr).",
		},
		{
			ID:           "moonlight",
			Name:         "Moonlight Android (Vanilla)",
			Repo:         "moonlight-stream/moonlight-android",
			AssetPattern: `(?i)app-nonRoot-release\.apk$`,
			HostCompat:   "Windows / macOS / Linux (Sunshine / Apollo)",
			Category:     "pc-streaming",
			Notes:        "Upstream vanilla Moonlight Android client.",
		},
		{
			ID:           "better-xcloud",
			Name:         "Better xCloud Android",
			Repo:         "redphx/better-xcloud-android",
			AssetPattern: `(?i)\.apk$`,
			HostCompat:   "Xbox Cloud Gaming + Xbox Remote Play",
			Category:     "xbox-streaming",
			Notes:        "Supports both Xbox Cloud Gaming and local Xbox Console Remote Play with 1080p HQ & codec selection.",
		},
		{
			ID:              "chiaki-ng",
			Name:            "Chiaki-ng Android Extended",
			Repo:            "SalamiTheMan/chiaki-ng-android-extended",
			AssetPattern:    `(?i)\.apk$`,
			AllowPrerelease: true,
			HostCompat:      "PS5 / PS4 Remote Play",
			Category:        "playstation-streaming",
			Notes:           "Active chiaki-ng Android extended fork (uses prerelease channel). For full DualSense USB-C OTG haptics/triggers, see PXPlay note.",
		},
		{
			ID:           "chiaki",
			Name:         "Chiaki Classic",
			Repo:         "thestr4ng3r/chiaki",
			AssetPattern: `(?i)Chiaki-.*-Android\.apk$`,
			HostCompat:   "PS5 / PS4 Remote Play",
			Category:     "playstation-streaming",
			Notes:        "Classic upstream Chiaki Android APK (v1.3.0). For DualSense USB-C OTG haptics/triggers, see PXPlay note.",
		},
		{
			ID:           "alvr",
			Name:         "ALVR Client",
			Repo:         "alvr-org/ALVR",
			AssetPattern: `(?i)alvr_client_android\.apk$`,
			HostCompat:   "Windows / Linux SteamVR",
			Category:     "pcvr",
			Notes:        "Open-source wireless SteamVR PCVR streaming client.",
		},
		{
			ID:            "wivrn",
			Name:          "WiVRn OpenXR Client",
			Repo:          "WiVRn/WiVRn-APK",
			AssetPattern:  `(?i)org\.meumeu\.wivrn-release\.apk$`,
			HostCompat:    "LINUX HOST ONLY (Monado/WiVRn server — NOT Windows/macOS)",
			LinuxHostOnly: true,
			Category:      "pcvr",
			Notes:         "STRICTLY Linux host only (requires WiVRn/Monado server on Linux; incompatible with Windows or macOS hosts).",
		},
	}
}

func lookupTarget(id string) (APKTarget, bool) {
	norm := strings.ToLower(strings.TrimSpace(id))
	if norm == "moonlight-android-xr" {
		norm = "moonlight-xr"
	}
	for _, t := range Catalog() {
		if t.ID == norm {
			return t, true
		}
	}
	return APKTarget{}, false
}

// AuditReport summarizes kernel HID drivers, controller keylayouts, and USB-C UVC host readiness.
type AuditReport struct {
	KernelConfig     map[string]string   `json:"kernel_config"`
	HIDPlayStation   bool                `json:"hid_playstation"`
	HIDXpad          bool                `json:"hid_xpad"`
	HIDNintendo      bool                `json:"hid_nintendo"`
	UVCKernelReady   bool                `json:"uvc_kernel_ready"`
	USBHostFeature   bool                `json:"usb_host_feature"`
	ActiveHIDDrivers []string            `json:"active_hid_drivers"`
	Keylayouts       map[string][]string `json:"keylayouts"`
	VideoNodes       []string            `json:"video_nodes,omitempty"`
	Features         []string            `json:"features,omitempty"`
	Ready            bool                `json:"ready"`
}

func newAuditCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "audit",
		Short: "Audit kernel HID (hid_playstation/xpad/nintendo), DualSense/Xbox/Switch keylayouts, and USB-C UVC host support",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			client := adb.NewClient(app.Runner, app.DeviceSerial())
			pinned, dev, err := client.ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			kcfgOut, _ := pinned.Shell(ctx, `if [ -r /proc/config.gz ]; then zcat /proc/config.gz | grep -E 'CONFIG_(HID_PLAYSTATION|PLAYSTATION_FF|HID_SONY|HID_NINTENDO|JOYSTICK_XPAD|INPUT_UINPUT|UHID|USB_VIDEO_CLASS|MEDIA_USB_SUPPORT)=' || true; fi`)
			driversOut, _ := pinned.Shell(ctx, `ls /sys/bus/hid/drivers 2>/dev/null || true`)
			klOut, _ := pinned.Shell(ctx, `find /system/usr/keylayout /vendor/usr/keylayout /product/usr/keylayout -type f \( -iname '*054c*' -o -iname '*045e*' -o -iname '*057e*' \) 2>/dev/null | sort || true`)
			featOut, _ := pinned.Shell(ctx, `pm list features 2>/dev/null | grep -iE 'usb\.host|bluetooth_le\.channel_sounding|vulkan\.version|software\.midi' | sort || true`)
			videoOut, _ := pinned.Shell(ctx, `ls /dev/video* 2>/dev/null || true`)

			report := parseAuditReport(kcfgOut, driversOut, klOut, featOut, videoOut)

			return app.WriteResult(cmd, devInfo, report, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro Gaming HID / Keylayout / UVC Audit", color)
				status := func(ok bool) string {
					if ok {
						return cli.Badge("OK", color)
					}
					return cli.Badge("WARN", color)
				}
				cli.PrintKV(w, "hid_playstation", fmt.Sprintf("%s (Sony DualSense/DualShock kernel driver)", status(report.HIDPlayStation)))
				cli.PrintKV(w, "xpad", fmt.Sprintf("%s (Xbox wired/dongle kernel driver)", status(report.HIDXpad)))
				cli.PrintKV(w, "nintendo", fmt.Sprintf("%s (Switch Pro/Joy-Con HID driver)", status(report.HIDNintendo)))
				cli.PrintKV(w, "USB-C UVC Host", fmt.Sprintf("%s (CONFIG_USB_VIDEO_CLASS + usb.host=%v)", status(report.UVCKernelReady && report.USBHostFeature), report.USBHostFeature))
				cli.PrintKV(w, "PlayStation Layouts", fmt.Sprintf("%d profile(s) (VID 054c)", len(report.Keylayouts["playstation"])))
				cli.PrintKV(w, "Xbox Layouts", fmt.Sprintf("%d profile(s) (VID 045e)", len(report.Keylayouts["xbox"])))
				cli.PrintKV(w, "Switch Layouts", fmt.Sprintf("%d profile(s) (VID 057e)", len(report.Keylayouts["switch"])))
				if len(report.ActiveHIDDrivers) > 0 {
					cli.PrintKV(w, "Active HID Drivers", strings.Join(report.ActiveHIDDrivers, ", "))
				}
				if len(report.VideoNodes) > 0 {
					cli.PrintKV(w, "UVC Video Nodes", strings.Join(report.VideoNodes, ", "))
				}
				cli.PrintHint(w, PXPlayGuideNote, color)
			})
		},
	}

	cli.AnnotateReadOnly(cmd)
	return cmd
}

func parseAuditReport(kcfgOut, driversOut, klOut, featOut, videoOut string) AuditReport {
	report := AuditReport{
		KernelConfig: make(map[string]string),
		Keylayouts: map[string][]string{
			"playstation": {},
			"xbox":        {},
			"switch":      {},
		},
	}

	for _, line := range strings.Split(kcfgOut, "\n") {
		line = strings.TrimSpace(line)
		if k, v, ok := strings.Cut(line, "="); ok && strings.HasPrefix(k, "CONFIG_") {
			report.KernelConfig[k] = v
		}
	}

	driverSet := map[string]bool{}
	for _, tok := range strings.Fields(driversOut) {
		low := strings.ToLower(tok)
		driverSet[low] = true
		for _, interesting := range []string{"playstation", "sony", "nintendo", "steam", "xpad", "apple", "wacom", "logitech"} {
			if strings.Contains(low, interesting) {
				report.ActiveHIDDrivers = append(report.ActiveHIDDrivers, tok)
				break
			}
		}
	}
	sort.Strings(report.ActiveHIDDrivers)

	isEnabled := func(k string) bool {
		v := report.KernelConfig[k]
		return v == "y" || v == "m"
	}

	report.HIDPlayStation = isEnabled("CONFIG_HID_PLAYSTATION") || driverSet["playstation"] || driverSet["hid-playstation"]
	report.HIDXpad = isEnabled("CONFIG_JOYSTICK_XPAD") || driverSet["xpad"]
	report.HIDNintendo = isEnabled("CONFIG_HID_NINTENDO") || driverSet["nintendo"] || driverSet["hid-nintendo"]
	report.UVCKernelReady = isEnabled("CONFIG_USB_VIDEO_CLASS")

	for _, line := range strings.Split(klOut, "\n") {
		p := strings.TrimSpace(line)
		if p == "" {
			continue
		}
		low := strings.ToLower(p)
		switch {
		case strings.Contains(low, "054c"):
			report.Keylayouts["playstation"] = append(report.Keylayouts["playstation"], p)
		case strings.Contains(low, "045e"):
			report.Keylayouts["xbox"] = append(report.Keylayouts["xbox"], p)
		case strings.Contains(low, "057e"):
			report.Keylayouts["switch"] = append(report.Keylayouts["switch"], p)
		}
	}

	for _, line := range strings.Split(featOut, "\n") {
		f := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "feature:"))
		if f == "" {
			continue
		}
		report.Features = append(report.Features, f)
		if strings.EqualFold(f, "android.hardware.usb.host") {
			report.USBHostFeature = true
		}
	}

	for _, tok := range strings.Fields(videoOut) {
		if strings.HasPrefix(tok, "/dev/video") {
			report.VideoNodes = append(report.VideoNodes, tok)
		}
	}

	report.Ready = report.HIDPlayStation && report.USBHostFeature && report.UVCKernelReady
	return report
}

// ResolvedAPK describes a single resolved (and optionally installed) GitHub Release APK.
type ResolvedAPK struct {
	Target          string `json:"target"`
	Name            string `json:"name"`
	Repo            string `json:"repo"`
	HostCompat      string `json:"host_compatibility"`
	LinuxHostOnly   bool   `json:"linux_host_only,omitempty"`
	ReleaseTag      string `json:"release_tag"`
	AssetName       string `json:"asset_name"`
	DownloadURL     string `json:"download_url"`
	SizeBytes       int64  `json:"size_bytes,omitempty"`
	UpstreamSHA256  string `json:"upstream_sha256,omitempty"`
	ComputedSHA256  string `json:"computed_sha256,omitempty"`
	SHA256Verified  bool   `json:"sha256_verified"`
	DryRun          bool   `json:"dry_run"`
	Installed       bool   `json:"installed"`
	InstallOutput   string `json:"install_output,omitempty"`
	Notes           string `json:"notes,omitempty"`
}

// InstallResult is returned by `spacepro gaming install`.
type InstallResult struct {
	DryRun          bool          `json:"dry_run"`
	Catalog         []APKTarget   `json:"catalog,omitempty"`
	Packages        []ResolvedAPK `json:"packages,omitempty"`
	PXPlayGuideNote string        `json:"pxplay_guide_note"`
}

type githubRelease struct {
	TagName    string        `json:"tag_name"`
	Prerelease bool          `json:"prerelease"`
	Assets     []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
}

func newInstallCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		listOnly bool
		all      bool
	)

	cmd := &cobra.Command{
		Use:   "install [artemis|moonlight-xr|moonlight|better-xcloud|chiaki-ng|chiaki|alvr|wivrn|pxplay...]",
		Short: "Fetch official GitHub Release gaming APKs with --dry-run, host tags, SHA-256 verification, and PXPlay DualSense guide",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			if listOnly || (len(args) == 0 && !all) {
				res := InstallResult{
					DryRun:          app.Options.DryRun,
					Catalog:         Catalog(),
					PXPlayGuideNote: PXPlayGuideNote,
				}
				return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "Verified Open-Source Gaming / Streaming APK Catalog", color)
					rows := make([][]string, 0, len(res.Catalog))
					for _, t := range res.Catalog {
						rows = append(rows, []string{t.ID, t.Repo, t.HostCompat})
					}
					cli.PrintTable(w, []string{"TARGET", "GITHUB REPO", "HOST COMPATIBILITY"}, rows)
					fmt.Fprintln(w)
					cli.PrintHint(w, res.PXPlayGuideNote, color)
					cli.PrintHint(w, "Preview release URLs & SHA-256 without installing: spacepro gaming install artemis wivrn --dry-run", color)
				})
			}

			var targets []APKTarget
			seen := map[string]bool{}
			requestedPXPlay := false
			if all {
				targets = Catalog()
			} else {
				for _, raw := range args {
					id := strings.ToLower(strings.TrimSpace(raw))
					if id == "pxplay" || id == "psplay" {
						requestedPXPlay = true
						continue
					}
					t, ok := lookupTarget(id)
					if !ok {
						return cli.ValidationError(
							"UNKNOWN_GAMING_TARGET",
							fmt.Sprintf("Unknown gaming target %q. Valid targets: artemis, moonlight-xr (moonlight-android-xr), moonlight, better-xcloud, chiaki-ng, chiaki, alvr, wivrn (or pxplay for guide).", raw),
						).WithNextCommands("spacepro gaming install --list")
					}
					if !seen[t.ID] {
						seen[t.ID] = true
						targets = append(targets, t)
					}
				}
			}

			if len(targets) == 0 && requestedPXPlay {
				res := InstallResult{
					DryRun:          app.Options.DryRun,
					PXPlayGuideNote: PXPlayGuideNote,
				}
				return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "PXPlay DualSense USB-C OTG Guide", color)
					cli.PrintHint(w, PXPlayGuideNote, color)
				})
			}

			var (
				pinned  *adb.Client
				devInfo *cli.DeviceInfo
			)
			if !app.Options.DryRun {
				client := adb.NewClient(app.Runner, app.DeviceSerial())
				c, dev, err := client.ResolveClient(ctx)
				if err != nil {
					return err
				}
				pinned = c
				devInfo = adb.ToDeviceInfo(dev, "")
				app.SetLastDevice(devInfo)
			}

			token := ""
			if app.Getenv != nil {
				token = strings.TrimSpace(app.Getenv("GITHUB_TOKEN"))
				if token == "" {
					token = strings.TrimSpace(app.Getenv("GH_TOKEN"))
				}
			}

			res := InstallResult{
				DryRun:          app.Options.DryRun,
				Packages:        make([]ResolvedAPK, 0, len(targets)),
				PXPlayGuideNote: PXPlayGuideNote,
			}

			for _, target := range targets {
				resolved, err := resolveGitHubReleaseAsset(ctx, hooks, token, target)
				if err != nil {
					return err
				}
				resolved.DryRun = app.Options.DryRun

				if !app.Options.DryRun {
					tmpPath, shaHex, err := downloadAndHashAPK(ctx, hooks.httpClient(), resolved.DownloadURL, target.ID)
					if err != nil {
						return err
					}
					defer os.Remove(tmpPath)

					resolved.ComputedSHA256 = shaHex
					if resolved.UpstreamSHA256 != "" {
						if !strings.EqualFold(resolved.UpstreamSHA256, shaHex) {
							return cli.RuntimeError(
								"SHA256_MISMATCH",
								fmt.Sprintf("SHA-256 mismatch for %s: expected %s, got %s.", resolved.AssetName, resolved.UpstreamSHA256, shaHex),
								nil,
							)
						}
						resolved.SHA256Verified = true
					}
					out, err := pinned.Install(ctx, tmpPath, true)
					if err != nil {
						return err
					}
					resolved.Installed = true
					resolved.InstallOutput = out
				}
				res.Packages = append(res.Packages, resolved)
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				title := "Gaming APK Sideload"
				if res.DryRun {
					title += " (Dry-Run)"
				}
				cli.PrintHeader(w, title, color)
				for _, p := range res.Packages {
					fmt.Fprintf(w, "\n%s %s (%s)\n", cli.Badge(p.Target, color), p.Name, p.Repo)
					cli.PrintKV(w, "Host Compatibility", p.HostCompat)
					if p.LinuxHostOnly {
						cli.PrintWarning(w, "WiVRn requires a LINUX host (Monado/WiVRn server) — NOT supported on Windows or macOS.", color)
					}
					cli.PrintKV(w, "Release / Asset", fmt.Sprintf("%s / %s", p.ReleaseTag, p.AssetName))
					cli.PrintKV(w, "URL", p.DownloadURL)
					switch {
					case p.ComputedSHA256 != "":
						tag := ""
						if p.SHA256Verified {
							tag = " (verified vs GitHub API)"
						}
						cli.PrintKV(w, "SHA-256", p.ComputedSHA256+tag)
					case p.UpstreamSHA256 != "":
						cli.PrintKV(w, "GitHub SHA-256", p.UpstreamSHA256)
					default:
						cli.PrintKV(w, "SHA-256", "(not published upstream; computed during download)")
					}
					if p.Installed {
						cli.PrintKV(w, "Install", cli.Badge("OK", color)+" "+p.InstallOutput)
					} else {
						cli.PrintKV(w, "Install", "skipped (--dry-run)")
					}
				}
				fmt.Fprintln(w)
				cli.PrintHint(w, res.PXPlayGuideNote, color)
			})
		},
	}

	cmd.Flags().BoolVar(&listOnly, "list", false, "List verified open-source gaming/streaming APK catalog and host compatibility tags")
	cmd.Flags().BoolVar(&all, "all", false, "Resolve (or install) all catalog APK targets")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func resolveGitHubReleaseAsset(ctx context.Context, hooks Hooks, token string, target APKTarget) (ResolvedAPK, error) {
	re, err := regexp.Compile(target.AssetPattern)
	if err != nil {
		return ResolvedAPK{}, cli.RuntimeError("INVALID_ASSET_PATTERN", "Internal asset pattern error.", err)
	}

	var releases []githubRelease
	if !target.AllowPrerelease {
		if rel, ok, err := fetchLatestRelease(ctx, hooks, token, target.Repo); err == nil && ok {
			releases = append(releases, rel)
		}
	}
	if len(releases) == 0 {
		list, err := fetchReleaseList(ctx, hooks, token, target.Repo)
		if err != nil {
			return ResolvedAPK{}, err
		}
		releases = list
	}

	for _, rel := range releases {
		for _, asset := range rel.Assets {
			if asset.Name != "" && asset.BrowserDownloadURL != "" && re.MatchString(asset.Name) {
				sha := strings.TrimPrefix(strings.TrimSpace(asset.Digest), "sha256:")
				return ResolvedAPK{
					Target:         target.ID,
					Name:           target.Name,
					Repo:           target.Repo,
					HostCompat:     target.HostCompat,
					LinuxHostOnly:  target.LinuxHostOnly,
					ReleaseTag:     rel.TagName,
					AssetName:      asset.Name,
					DownloadURL:    asset.BrowserDownloadURL,
					SizeBytes:      asset.Size,
					UpstreamSHA256: sha,
					Notes:          target.Notes,
				}, nil
			}
		}
	}

	return ResolvedAPK{}, cli.OfflineError(
		"APK_ASSET_NOT_FOUND",
		fmt.Sprintf("No matching APK asset found in GitHub releases for %s.", target.Repo),
	).WithRemediation("Check GitHub connectivity or set GITHUB_TOKEN if API rate-limited.")
}

func doGitHubGET(ctx context.Context, hooks Hooks, token, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, hooks.apiBaseURL()+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "spacepro-cli")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return hooks.httpClient().Do(req)
}

func fetchLatestRelease(ctx context.Context, hooks Hooks, token, repo string) (githubRelease, bool, error) {
	resp, err := doGitHubGET(ctx, hooks, token, "/repos/"+repo+"/releases/latest")
	if err != nil {
		return githubRelease{}, false, cli.OfflineError("GITHUB_API_UNREACHABLE", fmt.Sprintf("Failed to query GitHub API for %s: %v", repo, err)).WithCause(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return githubRelease{}, false, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return githubRelease{}, false, cli.OfflineError("GITHUB_API_HTTP_ERROR", fmt.Sprintf("GitHub API returned HTTP %d for %s.", resp.StatusCode, repo)).
			WithRemediation("Set GITHUB_TOKEN if hitting unauthenticated GitHub rate limits.")
	}
	var rel githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel); err != nil {
		return githubRelease{}, false, cli.RuntimeError("GITHUB_API_DECODE_ERROR", "Failed to decode GitHub release JSON.", err)
	}
	return rel, true, nil
}

func fetchReleaseList(ctx context.Context, hooks Hooks, token, repo string) ([]githubRelease, error) {
	resp, err := doGitHubGET(ctx, hooks, token, "/repos/"+repo+"/releases?per_page=10")
	if err != nil {
		return nil, cli.OfflineError("GITHUB_API_UNREACHABLE", fmt.Sprintf("Failed to query GitHub releases for %s: %v", repo, err)).WithCause(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, cli.OfflineError("GITHUB_API_HTTP_ERROR", fmt.Sprintf("GitHub API returned HTTP %d for %s.", resp.StatusCode, repo)).
			WithRemediation("Set GITHUB_TOKEN if hitting unauthenticated GitHub rate limits.")
	}
	var list []githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&list); err != nil {
		return nil, cli.RuntimeError("GITHUB_API_DECODE_ERROR", "Failed to decode GitHub releases JSON.", err)
	}
	return list, nil
}

func downloadAndHashAPK(ctx context.Context, client *http.Client, url, targetID string) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", "", cli.RuntimeError("APK_DOWNLOAD_REQUEST_ERROR", "Failed to create APK download request.", err)
	}
	req.Header.Set("User-Agent", "spacepro-cli")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", cli.OfflineError("APK_DOWNLOAD_FAILED", fmt.Sprintf("Failed to download %s APK: %v", targetID, err)).WithCause(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", cli.OfflineError("APK_DOWNLOAD_HTTP_ERROR", fmt.Sprintf("APK download returned HTTP %d.", resp.StatusCode))
	}

	f, err := os.CreateTemp("", fmt.Sprintf("spacepro-%s-*.apk", targetID))
	if err != nil {
		return "", "", cli.RuntimeError("APK_TEMPFILE_FAILED", "Failed to create temporary APK file.", err)
	}
	tmpPath := f.Name()

	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, h), resp.Body); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return "", "", cli.RuntimeError("APK_WRITE_FAILED", "Failed writing downloaded APK.", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", "", cli.RuntimeError("APK_CLOSE_FAILED", "Failed closing temporary APK.", err)
	}
	return tmpPath, hex.EncodeToString(h.Sum(nil)), nil
}

// ControllerCheckReport summarizes DualSense USB-C audio-hijack and Switch Pro BT latency checks.
type ControllerCheckReport struct {
	Status                       string   `json:"status"` // ok | warn
	DetectedControllers          []string `json:"detected_controllers,omitempty"`
	StreamMusicSummary           string   `json:"stream_music_summary,omitempty"`
	DualSenseAudioHijack         bool     `json:"dualsense_audio_hijack"`
	USBAudioRoutingActive        bool     `json:"usb_audio_routing_active"`
	SwitchProDetected            bool     `json:"switch_pro_detected"`
	EnabledAccessibilityServices []string `json:"enabled_accessibility_services,omitempty"`
	Warnings                     []string `json:"warnings,omitempty"`
	Hints                        []string `json:"hints,omitempty"`
}

func newControllerCheckCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "controller-check",
		Short: "Detect DualSense USB-C audio hijack in dumpsys audio and Switch Pro BT SSR/Accessibility latency hazards",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			client := adb.NewClient(app.Runner, app.DeviceSerial())
			pinned, dev, err := client.ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			audioOut, _ := pinned.Shell(ctx, `dumpsys audio 2>/dev/null || true`)
			inputOut, _ := pinned.Shell(ctx, `cat /proc/bus/input/devices 2>/dev/null || true`)
			a11yOut, _ := pinned.Shell(ctx, `settings get secure enabled_accessibility_services 2>/dev/null || true`)

			report := parseControllerCheck(audioOut, inputOut, a11yOut)

			return app.WriteResult(cmd, devInfo, report, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Controller Audio-Hijack & Latency Check", color)
				cli.PrintKV(w, "Status", cli.Badge(report.Status, color))
				if len(report.DetectedControllers) > 0 {
					cli.PrintKV(w, "Controllers", strings.Join(report.DetectedControllers, ", "))
				} else {
					cli.PrintKV(w, "Controllers", "none currently connected")
				}
				cli.PrintKV(w, "DualSense USB Hijack", fmt.Sprintf("%v", report.DualSenseAudioHijack))
				cli.PrintKV(w, "Switch Pro Detected", fmt.Sprintf("%v", report.SwitchProDetected))
				if len(report.EnabledAccessibilityServices) > 0 {
					cli.PrintKV(w, "Accessibility Svcs", strings.Join(report.EnabledAccessibilityServices, ", "))
				}
				for _, warn := range report.Warnings {
					cli.PrintWarning(w, warn, color)
				}
				for _, hint := range report.Hints {
					cli.PrintHint(w, hint, color)
				}
			})
		},
	}

	cli.AnnotateReadOnly(cmd)
	return cmd
}

func parseControllerCheck(audioOut, inputOut, a11yOut string) ControllerCheckReport {
	report := ControllerCheckReport{Status: "ok"}

	// Extract STREAM_MUSIC block from dumpsys audio.
	var streamLines []string
	inMusic := false
	for _, line := range strings.Split(audioOut, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "- STREAM_MUSIC:") {
			inMusic = true
		}
		if inMusic {
			streamLines = append(streamLines, strings.TrimSpace(line))
			if strings.Contains(line, "Volume Group:") {
				inMusic = false
			}
		}
	}
	report.StreamMusicSummary = strings.Join(streamLines, " | ")

	lowerAudio := strings.ToLower(audioOut)
	lowerMusic := strings.ToLower(report.StreamMusicSummary)
	lowerInput := strings.ToLower(inputOut)

	// Parse input device names.
	for _, line := range strings.Split(inputOut, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "N: Name=") {
			name := strings.Trim(strings.TrimPrefix(line, "N: Name="), "\"")
			low := strings.ToLower(name)
			if strings.Contains(low, "dualsense") || strings.Contains(low, "wireless controller") ||
				strings.Contains(low, "xbox") || strings.Contains(low, "pro controller") ||
				strings.Contains(low, "nintendo") || strings.Contains(low, "gamepad") {
				report.DetectedControllers = append(report.DetectedControllers, name)
			}
		}
	}

	if strings.Contains(lowerMusic, "usb_headset") || strings.Contains(lowerMusic, "usb_device") ||
		strings.Contains(lowerMusic, "audio_device_out_usb") {
		report.USBAudioRoutingActive = true
	}

	hasDualSense := strings.Contains(lowerAudio, "dualsense") ||
		strings.Contains(lowerAudio, "wireless controller") ||
		strings.Contains(lowerAudio, "054c") ||
		strings.Contains(lowerInput, "dualsense") ||
		strings.Contains(lowerInput, "054c")

	if report.USBAudioRoutingActive && hasDualSense {
		report.DualSenseAudioHijack = true
		report.Status = "warn"
		report.Warnings = append(report.Warnings,
			"DualSense USB-C audio hijack detected: Android routed STREAM_MUSIC to the controller's USB audio/headset endpoint instead of Space Pro speakers.",
		)
		report.Hints = append(report.Hints,
			"Fix DualSense hijack: open Settings -> Sound and select headset built-in speakers (or enable 'Disable USB audio routing' in Developer Options).",
		)
	} else if report.USBAudioRoutingActive {
		report.Status = "warn"
		report.Warnings = append(report.Warnings,
			"STREAM_MUSIC is currently routed to a USB audio device; verify this is intentional (not a USB-C gamepad stealing speaker output).",
		)
	}

	if strings.Contains(lowerInput, "pro controller") || strings.Contains(lowerInput, "057e") {
		report.SwitchProDetected = true
	}

	trimmedA11y := strings.TrimSpace(a11yOut)
	if trimmedA11y != "" && trimmedA11y != "null" && trimmedA11y != "none" {
		for _, svc := range strings.Split(trimmedA11y, ":") {
			svc = strings.TrimSpace(svc)
			if svc != "" {
				report.EnabledAccessibilityServices = append(report.EnabledAccessibilityServices, svc)
			}
		}
	}

	if report.SwitchProDetected || len(report.EnabledAccessibilityServices) > 0 {
		if report.SwitchProDetected && len(report.EnabledAccessibilityServices) > 0 {
			report.Status = "warn"
			report.Warnings = append(report.Warnings,
				fmt.Sprintf("Switch Pro Controller detected while %d Android Accessibility service(s) are enabled; Android Accessibility + Bluetooth SSR (Sniff Subrating) frequently cause 100-300ms periodic input lag spikes.", len(report.EnabledAccessibilityServices)),
			)
		}
		report.Hints = append(report.Hints,
			"Switch Pro Bluetooth latency tip: disable non-essential Accessibility services, re-toggle Bluetooth if polling drops due to BT SSR (Sniff Subrating), or connect Switch Pro via USB-C OTG for deterministic low latency.",
		)
	} else {
		report.Hints = append(report.Hints,
			"Switch Pro BT tip: if experiencing periodic lag spikes over Bluetooth, check Android Accessibility services and Bluetooth SSR (Sniff Subrating), or switch to USB-C OTG.",
		)
	}

	return report
}

// UVCDevice represents a USB device discovered from /sys/bus/usb/devices.
type UVCDevice struct {
	VendorID     string `json:"vendor_id"`
	ProductID    string `json:"product_id"`
	Product      string `json:"product,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	SpeedMbps    int    `json:"speed_mbps"`
	USBGeneration string `json:"usb_generation"` // USB 3.0+ | USB 2.0 | USB 1.x | unknown
	IsMS2130     bool   `json:"is_ms2130"`
}

// UVCCheckReport is returned by `spacepro gaming uvc-check`.
type UVCCheckReport struct {
	Status                string      `json:"status"` // ok | warn | none_connected
	Devices               []UVCDevice `json:"devices,omitempty"`
	VideoNodes            []string    `json:"video_nodes,omitempty"`
	MS2130Detected        bool        `json:"ms2130_detected"`
	RecommendedPixelFormat string     `json:"recommended_pixel_format"`
	BandwidthGuidance     string      `json:"bandwidth_guidance"`
	SwitchEDIDTip         string      `json:"switch_1080p_edid_tip"`
	Warnings              []string    `json:"warnings,omitempty"`
}

const (
	switchEDIDTip = "Nintendo Switch EDID tip: set Switch TV Settings -> TV Resolution explicitly to 1080p (not Automatic) and match RGB Range when using an MS2130 UVC capture card to prevent 480p/720p handshake fallback or black screens."
	yuy2Guidance  = "USB 3.0 (5000 Mbps SuperSpeed) supports uncompressed YUY2 1080p60 (~248.8 MB/s = 1920x1080x2x60 B/s) with zero MJPEG compression artifacts and lowest latency. USB 2.0 (480 Mbps High-Speed) cannot carry 248.8 MB/s YUY2 and must fall back to MJPEG 1080p60 (swap to a 5Gbps+ USB 3.0 cable/adapter)."
)

func newUVCCheckCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uvc-check",
		Short: "Detect MS2130 USB 3.0 vs 2.0 UVC speed (YUY2 248.8 MB/s vs MJPEG 1080p60) and Switch 1080p EDID tips",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			client := adb.NewClient(app.Runner, app.DeviceSerial())
			pinned, dev, err := client.ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			usbScript := `for d in /sys/bus/usb/devices/*; do [ -f "$d/idVendor" ] || continue; printf '%s|%s|%s|%s|%s\n' "$(cat "$d/idVendor" 2>/dev/null)" "$(cat "$d/idProduct" 2>/dev/null)" "$(cat "$d/speed" 2>/dev/null)" "$(cat "$d/manufacturer" 2>/dev/null)" "$(cat "$d/product" 2>/dev/null)"; done`
			usbOut, _ := pinned.Shell(ctx, usbScript)
			videoOut, _ := pinned.Shell(ctx, `ls /dev/video* 2>/dev/null || true`)

			report := parseUVCCheck(usbOut, videoOut)

			return app.WriteResult(cmd, devInfo, report, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "USB-C UVC Capture Card Diagnostics (MS2130)", color)
				cli.PrintKV(w, "Status", cli.Badge(report.Status, color))
				cli.PrintKV(w, "MS2130 Detected", fmt.Sprintf("%v", report.MS2130Detected))
				cli.PrintKV(w, "Recommended Format", report.RecommendedPixelFormat)
				if len(report.Devices) > 0 {
					rows := make([][]string, 0, len(report.Devices))
					for _, d := range report.Devices {
						rows = append(rows, []string{
							d.VendorID + ":" + d.ProductID,
							d.Product,
							fmt.Sprintf("%d Mbps (%s)", d.SpeedMbps, d.USBGeneration),
						})
					}
					fmt.Fprintln(w)
					cli.PrintTable(w, []string{"VID:PID", "PRODUCT", "LINK SPEED"}, rows)
				}
				if len(report.VideoNodes) > 0 {
					cli.PrintKV(w, "Video Nodes", strings.Join(report.VideoNodes, ", "))
				}
				for _, warn := range report.Warnings {
					cli.PrintWarning(w, warn, color)
				}
				cli.PrintHint(w, report.BandwidthGuidance, color)
				cli.PrintHint(w, report.SwitchEDIDTip, color)
			})
		},
	}

	cli.AnnotateReadOnly(cmd)
	return cmd
}

func parseUVCCheck(usbOut, videoOut string) UVCCheckReport {
	report := UVCCheckReport{
		Status:                 "none_connected",
		RecommendedPixelFormat: "YUY2 1080p60 on USB 3.0 (248.8 MB/s) / MJPEG 1080p60 on USB 2.0",
		BandwidthGuidance:      yuy2Guidance,
		SwitchEDIDTip:          switchEDIDTip,
	}

	for _, tok := range strings.Fields(videoOut) {
		if strings.HasPrefix(tok, "/dev/video") {
			report.VideoNodes = append(report.VideoNodes, tok)
		}
	}

	for _, line := range strings.Split(usbOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 3 {
			continue
		}
		vid := strings.ToLower(strings.TrimSpace(parts[0]))
		pid := strings.ToLower(strings.TrimSpace(parts[1]))
		speed, _ := strconv.Atoi(strings.TrimSpace(parts[2]))
		mfr := ""
		prod := ""
		if len(parts) > 3 {
			mfr = strings.TrimSpace(parts[3])
		}
		if len(parts) > 4 {
			prod = strings.TrimSpace(parts[4])
		}

		// Filter out root hubs (1d6b:*) unless named video/capture.
		if vid == "1d6b" {
			continue
		}

		lowProd := strings.ToLower(prod + " " + mfr)
		isMS2130 := (vid == "345f" && pid == "2130") || strings.Contains(lowProd, "ms2130")
		isCapture := isMS2130 || (vid == "534d" && pid == "2109") ||
			strings.Contains(lowProd, "capture") || strings.Contains(lowProd, "uvc") ||
			strings.Contains(lowProd, "hdmi") || strings.Contains(lowProd, "macrosilicon")
		if !isCapture {
			continue
		}

		gen := classifyUSBSpeed(speed)
		dev := UVCDevice{
			VendorID:      vid,
			ProductID:     pid,
			Product:       prod,
			Manufacturer:  mfr,
			SpeedMbps:     speed,
			USBGeneration: gen,
			IsMS2130:      isMS2130,
		}
		report.Devices = append(report.Devices, dev)
		if isMS2130 {
			report.MS2130Detected = true
		}

		if speed >= 5000 {
			if report.Status != "warn" {
				report.Status = "ok"
			}
			report.RecommendedPixelFormat = "YUY2 1080p60 uncompressed (~248.8 MB/s over USB 3.0 SuperSpeed)"
		} else {
			report.Status = "warn"
			report.RecommendedPixelFormat = "MJPEG 1080p60 (USB 2.0 480 Mbps link cannot sustain 248.8 MB/s YUY2)"
			report.Warnings = append(report.Warnings, fmt.Sprintf(
				"UVC capture card %s:%s (%s) negotiated at %d Mbps (%s). Uncompressed YUY2 1080p60 needs ~248.8 MB/s (USB 3.0 5000 Mbps); use MJPEG 1080p60 or swap to a certified USB 3.0/3.2 5Gbps+ cable.",
				vid, pid, prod, speed, gen,
			))
		}
	}

	return report
}

func classifyUSBSpeed(speedMbps int) string {
	switch {
	case speedMbps >= 10000:
		return "USB 3.1/3.2 (10Gbps+)"
	case speedMbps >= 5000:
		return "USB 3.0 SuperSpeed"
	case speedMbps >= 480:
		return "USB 2.0 High-Speed"
	case speedMbps > 0:
		return "USB 1.x Full/Low-Speed"
	default:
		return "unknown"
	}
}
