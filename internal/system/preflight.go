package system

import (
	"archive/zip"
	"bytes"
	"debug/elf"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// PreflightCheck is a single PICO Store / Space Program 2026 release gate result.
type PreflightCheck struct {
	ID          string `json:"id"`
	Status      string `json:"status"` // ok | warn | fail | skip
	Summary     string `json:"summary"`
	Remediation string `json:"remediation,omitempty"`
}

// PreflightResult is the structured payload for `spacepro system preflight`.
type PreflightResult struct {
	Passed bool             `json:"passed"`
	Checks []PreflightCheck `json:"checks"`
}

func newPreflightCmd(app *cli.App) *cobra.Command {
	var (
		apkPath      string
		iconBGPath   string
		widePoster   string
		squarePoster string
	)
	cmd := &cobra.Command{
		Use:   "preflight",
		Short: "Verify PICO Store / Space Program 2026 release gates (16KB ELF, arm64-v8a, PXRC-R1001 opaque 3D icon, Vibe Lab posters)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if apkPath == "" && iconBGPath == "" && widePoster == "" && squarePoster == "" {
				return cli.ValidationError("PREFLIGHT_NO_INPUTS", "Pass at least one of --apk, --icon-bg, --wide-poster, or --square-poster.")
			}

			// Validate all explicitly supplied input files exist before rendering so missing paths
			// fail fast with ExitValidation (2) without partial/duplicate output.
			for flagName, path := range map[string]string{
				"--apk":           apkPath,
				"--icon-bg":       iconBGPath,
				"--wide-poster":   widePoster,
				"--square-poster": squarePoster,
			} {
				if path == "" {
					continue
				}
				if _, err := os.Stat(path); err != nil {
					return cli.ValidationError(
						"PREFLIGHT_FILE_NOT_FOUND",
						fmt.Sprintf("Input file for %s not accessible (%q): %v", flagName, path, err),
					)
				}
			}

			res := PreflightResult{
				Passed: true,
				Checks: []PreflightCheck{},
			}

			if apkPath != "" {
				abiCheck, elfCheck := inspectAPKPreflight(apkPath)
				res.Checks = append(res.Checks, abiCheck, elfCheck)
			}
			if iconBGPath != "" {
				res.Checks = append(res.Checks, inspectIconR1001(iconBGPath))
			}
			if widePoster != "" {
				res.Checks = append(res.Checks, inspectImageDimensions("vibelab_wide_poster", widePoster, 2560, 1440))
			}
			if squarePoster != "" {
				res.Checks = append(res.Checks, inspectImageDimensions("vibelab_square_poster", squarePoster, 1024, 1024))
			}

			var failedIDs []string
			for _, c := range res.Checks {
				if c.Status == "fail" {
					res.Passed = false
					failedIDs = append(failedIDs, c.ID)
				}
			}

			renderFn := func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Store / Space Program 2026 Preflight", color)
				rows := make([][]string, 0, len(res.Checks))
				for _, c := range res.Checks {
					rows = append(rows, []string{cli.Badge(c.Status, color), c.ID, c.Summary})
				}
				cli.PrintTable(w, []string{"STATUS", "GATE", "SUMMARY"}, rows)
				for _, c := range res.Checks {
					if c.Remediation != "" && c.Status != "ok" {
						cli.PrintHint(w, fmt.Sprintf("[%s] %s", c.ID, c.Remediation), color)
					}
				}
			}

			if !res.Passed {
				gateErr := cli.ValidationError(
					"PREFLIGHT_GATE_FAILED",
					fmt.Sprintf("PICO Store / Space Program preflight failed (%d gate(s): %s).", len(failedIDs), strings.Join(failedIDs, ", ")),
				).WithRemediation("Fix the failed release gates listed in data.checks and re-run `spacepro system preflight`.")
				return app.WriteFailedResult(cmd, nil, res, gateErr, renderFn)
			}

			return app.WriteResult(cmd, nil, res, renderFn)
		},
	}

	cmd.Flags().StringVar(&apkPath, "apk", "", "Path to built Android APK to verify arm64-v8a ABI and 16KB ELF page alignment")
	cmd.Flags().StringVar(&iconBGPath, "icon-bg", "", "Path to 1024x1024 3D launcher icon background PNG (PXRC-R1001 opaque inscribed circle check)")
	cmd.Flags().StringVar(&widePoster, "wide-poster", "", "Path to Vibe Lab wide poster image (expected 2560x1440)")
	cmd.Flags().StringVar(&squarePoster, "square-poster", "", "Path to Vibe Lab square poster image (expected 1024x1024)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func inspectAPKPreflight(apkPath string) (PreflightCheck, PreflightCheck) {
	zr, err := zip.OpenReader(apkPath)
	if err != nil {
		c := PreflightCheck{
			ID:      "apk_open",
			Status:  "fail",
			Summary: fmt.Sprintf("Cannot open APK %q: %v", apkPath, err),
		}
		return c, PreflightCheck{ID: "apk_elf_16kb", Status: "skip", Summary: "Skipped because APK could not be opened"}
	}
	defer zr.Close()

	abis := map[string]bool{}
	soCount := 0
	var unaligned []string
	var unreadable []string

	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "lib/") || !strings.HasSuffix(f.Name, ".so") {
			continue
		}
		parts := strings.Split(f.Name, "/")
		if len(parts) >= 3 {
			abis[parts[1]] = true
		}
		soCount++

		rc, err := f.Open()
		if err != nil {
			unreadable = append(unreadable, fmt.Sprintf("%s (open: %v)", f.Name, err))
			continue
		}
		raw, rerr := io.ReadAll(rc)
		_ = rc.Close()
		if rerr != nil {
			unreadable = append(unreadable, fmt.Sprintf("%s (read: %v)", f.Name, rerr))
			continue
		}
		ef, eerr := elf.NewFile(bytes.NewReader(raw))
		if eerr != nil {
			unreadable = append(unreadable, fmt.Sprintf("%s (invalid ELF: %v)", f.Name, eerr))
			continue
		}
		aligned := true
		for _, prog := range ef.Progs {
			if prog.Type == elf.PT_LOAD && prog.Align < 0x4000 {
				aligned = false
				break
			}
		}
		_ = ef.Close()
		if !aligned {
			unaligned = append(unaligned, f.Name)
		}
	}

	abiList := make([]string, 0, len(abis))
	nonArm64 := false
	for abi := range abis {
		abiList = append(abiList, abi)
		if abi != "arm64-v8a" {
			nonArm64 = true
		}
	}
	sortStrings(abiList)

	var abiCheck PreflightCheck
	if len(abiList) == 0 {
		abiCheck = PreflightCheck{
			ID:      "apk_abi_arm64",
			Status:  "ok",
			Summary: "Pure Kotlin/Java APK (no native .so libraries; arm64-v8a compatible)",
		}
	} else if nonArm64 {
		abiCheck = PreflightCheck{
			ID:          "apk_abi_arm64",
			Status:      "fail",
			Summary:     fmt.Sprintf("APK bundles non-arm64 ABIs: [%s]", strings.Join(abiList, ", ")),
			Remediation: "Restrict `ndk.abiFilters` to `arm64-v8a` for PICO Space Pro / Android 16.",
		}
	} else {
		abiCheck = PreflightCheck{
			ID:      "apk_abi_arm64",
			Status:  "ok",
			Summary: fmt.Sprintf("ABI clean: arm64-v8a only (%d native .so libraries)", soCount),
		}
	}

	var elfCheck PreflightCheck
	if soCount == 0 {
		elfCheck = PreflightCheck{
			ID:      "apk_elf_16kb",
			Status:  "ok",
			Summary: "No native .so files to align (16KB page-size safe)",
		}
	} else if len(unreadable) > 0 || len(unaligned) > 0 {
		var parts []string
		if len(unreadable) > 0 {
			parts = append(parts, fmt.Sprintf("%d unreadable/corrupt ELF .so: %s", len(unreadable), strings.Join(unreadable, ", ")))
		}
		if len(unaligned) > 0 {
			parts = append(parts, fmt.Sprintf("%d unaligned (p_align < 0x4000): %s", len(unaligned), strings.Join(unaligned, ", ")))
		}
		elfCheck = PreflightCheck{
			ID:          "apk_elf_16kb",
			Status:      "fail",
			Summary:     strings.Join(parts, "; "),
			Remediation: "Rebuild valid arm64-v8a ELF libraries with 16KB alignment (`-Wl,-z,max-page-size=16384`, `useLegacyPackaging = false`, sherpa-onnx >= v1.12.10).",
		}
	} else {
		elfCheck = PreflightCheck{
			ID:      "apk_elf_16kb",
			Status:  "ok",
			Summary: fmt.Sprintf("All %d native .so libraries satisfy 16KB ELF alignment (p_align >= 0x4000)", soCount),
		}
	}
	return abiCheck, elfCheck
}

// inspectIconR1001 verifies PXRC-Package-R1001: 1024x1024 icon background must have
// zero transparent or semi-transparent pixels (alpha == 255) inside its inscribed circle.
func inspectIconR1001(path string) PreflightCheck {
	f, err := os.Open(path)
	if err != nil {
		return PreflightCheck{ID: "pxrc_r1001_icon_bg", Status: "fail", Summary: "Cannot read the icon background file."}
	}
	defer f.Close()

	return inspectIconBackground(f)
}

func inspectIconBackground(src io.Reader) PreflightCheck {
	var header bytes.Buffer
	cfg, format, err := image.DecodeConfig(io.TeeReader(src, &header))
	if err != nil || format != "png" {
		return PreflightCheck{ID: "pxrc_r1001_icon_bg", Status: "fail", Summary: "Cannot decode background layer as PNG."}
	}
	w, h := cfg.Width, cfg.Height
	if w != 1024 || h != 1024 {
		return PreflightCheck{
			ID:          "pxrc_r1001_icon_bg",
			Status:      "fail",
			Summary:     fmt.Sprintf("Icon background size is %dx%d (PXRC-R1001 requires 1024x1024)", w, h),
			Remediation: "Export the 3D icon background layer at exactly 1024x1024 PNG.",
		}
	}

	img, _, err := image.Decode(io.MultiReader(&header, src))
	if err != nil {
		return PreflightCheck{ID: "pxrc_r1001_icon_bg", Status: "fail", Summary: "Corrupt PNG background layer."}
	}
	b := img.Bounds()
	cx, cy := float64(b.Min.X)+float64(w)/2.0-0.5, float64(b.Min.Y)+float64(h)/2.0-0.5
	// Classify each pixel by its center relative to the inscribed circle.
	r := float64(w) / 2.0
	r2 := r * r
	transparentCount := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		dy := float64(y) - cy
		for x := b.Min.X; x < b.Max.X; x++ {
			dx := float64(x) - cx
			if dx*dx+dy*dy <= r2 {
				_, _, _, a := img.At(x, y).RGBA()
				if a < 0xffff {
					transparentCount++
				}
			}
		}
	}

	if transparentCount > 0 {
		return PreflightCheck{
			ID:          "pxrc_r1001_icon_bg",
			Status:      "fail",
			Summary:     fmt.Sprintf("PXRC-R1001 VIOLATION: %d transparent/semi-transparent pixel(s) found inside inscribed circle of 1024x1024 icon background", transparentCount),
			Remediation: "Fill the entire 1024x1024 background layer with 100% opaque pixels (alpha == 255) and remove baked shadows/highlights.",
		}
	}
	return PreflightCheck{
		ID:      "pxrc_r1001_icon_bg",
		Status:  "ok",
		Summary: "PXRC-R1001 passed: 1024x1024 icon background is 100% opaque (alpha == 255) inside its inscribed circle",
	}
}

func inspectImageDimensions(id, path string, wantW, wantH int) PreflightCheck {
	f, err := os.Open(path)
	if err != nil {
		return PreflightCheck{ID: id, Status: "fail", Summary: fmt.Sprintf("Cannot open image %q: %v", path, err)}
	}
	defer f.Close()

	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return PreflightCheck{ID: id, Status: "fail", Summary: fmt.Sprintf("Cannot decode image header %q: %v", path, err)}
	}
	if cfg.Width != wantW || cfg.Height != wantH {
		return PreflightCheck{
			ID:          id,
			Status:      "fail",
			Summary:     fmt.Sprintf("Image is %dx%d (expected %dx%d)", cfg.Width, cfg.Height, wantW, wantH),
			Remediation: fmt.Sprintf("Export %s at exact %dx%d dimensions for Vibe Lab / PICO Store submission.", id, wantW, wantH),
		}
	}
	return PreflightCheck{
		ID:      id,
		Status:  "ok",
		Summary: fmt.Sprintf("Dimensions verified: %dx%d", cfg.Width, cfg.Height),
	}
}
