package system

import (
	"archive/zip"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/spf13/cobra"
)

type apkPreflight struct {
	File        string           `json:"file"`
	Package     string           `json:"package,omitempty"`
	Launcher    string           `json:"launcher,omitempty"`
	TargetSDK   string           `json:"target_sdk,omitempty"`
	Permissions []string         `json:"permissions"`
	CertSHA256  string           `json:"cert_sha256,omitempty"`
	DebugSigned bool             `json:"debug_signed"`
	ELF         *ElfAlignResult  `json:"elf_16kb,omitempty"`
	Checks      []PreflightCheck `json:"checks"`
}

func (r apkPreflight) RenderHuman(w io.Writer, color bool) {
	cli.PrintHeader(w, r.File, color)
	if r.Package != "" {
		cli.PrintKV(w, "Package / target SDK", fmt.Sprintf("%s / %s", r.Package, r.TargetSDK))
	}
	if r.CertSHA256 != "" {
		cli.PrintKV(w, "Certificate SHA-256", r.CertSHA256)
	}
	cli.PrintKV(w, "Requested permissions", strings.Join(r.Permissions, ", "))
	for _, c := range r.Checks {
		fmt.Fprintf(w, "%s  %s  %s\n", cli.Badge(c.Status, color), c.ID, c.Summary)
	}
}

var permissionLine = regexp.MustCompile(`(?m)^uses-permission(?:-sdk-\d+)?(?:-m)?\s*:\s*(?:name=)?'([^']+)'`)

func inspectReleaseAPK(ctx context.Context, filename string, tc *apkToolchain) (apkPreflight, error) {
	r := apkPreflight{File: filepath.Base(filename), Permissions: []string{}}
	file, err := filepath.Abs(filename)
	if err != nil {
		return r, cli.ValidationError("INVALID_APK", "Cannot resolve APK input.")
	}
	scan, err := scanZipArchive(file, false)
	if err != nil || scan.kind != "apk" || scan.integrity.Status != "ok" {
		return r, cli.ValidationError("INVALID_APK", "Expected a readable APK with AndroidManifest.xml and intact ZIP entries.")
	}
	r.ELF = &scan.elf
	missing := false
	add := func(id string, ok bool, summary string) {
		status := "ok"
		if !ok {
			status = "fail"
		}
		r.Checks = append(r.Checks, PreflightCheck{ID: id, Status: status, Summary: summary})
	}
	add("apk_elf_16kb", scan.elf.Status == "ok", elfAlignSummary(&scan.elf))
	for _, tool := range []struct{ name, exe string }{{"aapt2", tc.AAPT2}, {"apksigner", tc.ApkSigner}, {"zipalign", tc.Zipalign}} {
		if tool.exe == "" {
			missing = true
			add(tool.name, false, "Required Android SDK build-tool is missing.")
		}
	}
	if tc.AAPT2 != "" {
		out, err := tc.run(ctx, nil, tc.AAPT2, "dump", "badging", file)
		b := parseBadging(out.Stdout)
		ok := err == nil && out.ExitCode == 0 && !out.StdoutTruncated && apkPackageName.MatchString(b.Package) && b.TargetSDK != ""
		add("manifest", ok, "Read package, target SDK and requested permissions with aapt2.")
		if ok {
			r.Package, r.TargetSDK, r.Launcher = b.Package, b.TargetSDK, b.LauncherActivity
			for _, m := range permissionLine.FindAllStringSubmatch(out.Stdout, -1) {
				r.Permissions = append(r.Permissions, m[1])
			}
		}
	}
	if tc.Zipalign != "" {
		var receipt ApkAuditReceipt
		auditZipalign(ctx, &receipt, file, tc)
		add("zipalign_16k", receipt.Zipalign16K.Status == "ok", "Verify APK entry alignment with zipalign -c -P 16 4.")
	}
	if tc.ApkSigner != "" {
		var receipt ApkAuditReceipt
		auditSigner(ctx, &receipt, file, tc)
		signer := receipt.Signer
		digest, err := hex.DecodeString(signer.CertSHA256)
		ok := signer.Status == "ok" && err == nil && len(digest) == 32
		add("signature", ok, "Verify APK signature and read SHA-256 certificate fingerprint.")
		if ok {
			r.CertSHA256 = signer.CertSHA256
			r.DebugSigned = strings.Contains(strings.ToLower(signer.CertDN), "cn=android debug")
			if r.DebugSigned {
				r.Checks = append(r.Checks, PreflightCheck{ID: "debug_signature", Status: "warn", Summary: "APK uses an Android debug certificate."})
			}
		}
	}
	if missing {
		return r, cli.OfflineError("APK_TOOL_MISSING", "Install Android SDK build-tools (aapt2, apksigner, zipalign).")
	}
	for _, c := range r.Checks {
		if c.Status == "fail" {
			return r, cli.ValidationError("APK_PREFLIGHT_FAILED", "Review the failed APK checks.")
		}
	}
	return r, nil
}

func packagedIcon(file string) PreflightCheck {
	fail := PreflightCheck{ID: "pxrc_r1001_icon_bg", Status: "fail", Summary: "Background layer unavailable. Supply --icon-bg for custom resource names."}
	z, err := zip.OpenReader(file)
	if err != nil {
		return fail
	}
	defer z.Close()
	found := false
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, "res/drawable") || path.Base(f.Name) != "icon_3d_layer_0.png" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return fail
		}
		check := inspectIconBackground(rc)
		rc.Close()
		if check.Status != "ok" {
			return check
		}
		found = true
	}
	if !found {
		return fail
	}
	return PreflightCheck{ID: fail.ID, Status: "ok", Summary: "Packaged layer 0 satisfies the R1001 background size and opacity checks."}
}

func registerAPK(root *cobra.Command, app *cli.App) {
	group := cli.NewGroupCommand("apk", "Check APK release artifacts", "Offline APK validation.")
	var icon, file string
	cmd := &cobra.Command{
		Use:   "preflight [APK]",
		Short: "Inspect APK signature, 16 KB alignment, manifest and spatial icon",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := file
			if len(args) == 1 && input == "" {
				input = args[0]
			} else if len(args) == 1 || input == "" {
				return cli.ValidationError("INVALID_APK_INPUT", "Pass one APK as an argument or via --apk.")
			}
			r, err := inspectReleaseAPK(cmd.Context(), input, resolveApkToolchain(app.Runner, app.Getenv))
			var c PreflightCheck
			if icon != "" {
				c = inspectIconR1001(icon)
			} else {
				c = packagedIcon(input)
			}
			r.Checks = append(r.Checks, c)
			if err == nil && c.Status == "fail" {
				err = cli.ValidationError("APK_ICON_FAILED", "Review the PXRC-Package-R1001 background layer.")
			}
			if err != nil {
				return app.WriteFailedResult(cmd, nil, r, err, nil)
			}
			return app.WriteResult(cmd, nil, r, nil)
		},
	}
	cmd.Flags().StringVar(&file, "apk", "", "Input APK")
	cmd.Flags().StringVar(&icon, "icon-bg", "", "Explicit R1001 background PNG")
	cli.AnnotateReadOnly(cmd)
	group.AddCommand(cmd)
	root.AddCommand(group)
}
