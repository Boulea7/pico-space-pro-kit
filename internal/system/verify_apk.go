package system

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

var (
	apkPackageName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)*$`)
	apkStdinDigest = regexp.MustCompile(`^([[:xdigit:]]{64})([ \t]+-)?$`)
)

type apkVerification struct {
	Scope                 string     `json:"scope"`
	SignatureVerification string     `json:"signature_verification"`
	AndroidUser           *int       `json:"android_user,omitempty"`
	Packages              []apkCheck `json:"packages"`
}

type apkCheck struct {
	Package             string           `json:"package"`
	Status              string           `json:"status"`
	LocalSHA256         string           `json:"local_sha256"`
	InstalledBaseSHA256 string           `json:"installed_base_sha256,omitempty"`
	UncheckedSplits     int              `json:"unchecked_splits,omitempty"`
	InstalledVersion    *apkVersion      `json:"installed_version,omitempty"`
	Launcher            *apkLauncher     `json:"launcher,omitempty"`
	Error               *cli.ErrorDetail `json:"error,omitempty"`
}

func (r apkVerification) RenderHuman(w io.Writer, color bool) {
	cli.PrintHeader(w, "Installed base APK verification", color)
	if r.AndroidUser != nil {
		cli.PrintKV(w, "Android user", fmt.Sprint(*r.AndroidUser))
	}
	for _, p := range r.Packages {
		fmt.Fprintf(w, "%s  %s\n", p.Package, p.Status)
		cli.PrintKV(w, "Local SHA-256", p.LocalSHA256)
		if p.InstalledBaseSHA256 != "" {
			cli.PrintKV(w, "Installed base SHA-256", p.InstalledBaseSHA256)
		}
		if p.UncheckedSplits > 0 {
			cli.PrintKV(w, "Unchecked split APKs", fmt.Sprint(p.UncheckedSplits))
		}
		if p.InstalledVersion != nil {
			cli.PrintKV(w, "Installed version code", p.InstalledVersion.Code)
			if p.InstalledVersion.Name != "" {
				cli.PrintKV(w, "Installed version name", p.InstalledVersion.Name)
			}
		}
		if p.Launcher != nil {
			cli.PrintKV(w, "Launcher", strings.TrimSpace(p.Launcher.Status+" "+p.Launcher.Component))
		}
		if p.Error != nil {
			cli.PrintKV(w, p.Error.Code, p.Error.Message)
		}
	}
	cli.PrintKV(w, "APK signatures", "Unchecked")
}

func newVerifyAPKCmd(app *cli.App) *cobra.Command {
	var packages, files []string
	var user string
	var launcher bool
	cmd := &cobra.Command{
		Use:   "verify-apk [PACKAGE APK]",
		Short: "Verify an installed base APK and resolve its launcher without starting it",
		Long: "With PACKAGE APK, pin the selected Android user, compare SHA-256, report the installed version, and resolve MAIN/LAUNCHER without launching an activity.\n" +
			"The legacy --package/--apk form compares base bytes only unless --launcher is added. Repeat both flags in matching order for a batch.\n\n" +
			"Split APKs are counted separately. Signing certificates are not independently verified. A digest mismatch or a missing required launcher returns exit code 5.",
		Example: "  spacepro system verify-apk org.example.app ./app.apk --json\n  spacepro system verify-apk --package org.example.service --apk ./service.apk --user 10",
		Args:    cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			pkgs, apks := packages, files
			withLauncher := launcher
			if len(args) != 0 {
				if len(args) != 2 || len(packages) != 0 || len(files) != 0 {
					return cli.ValidationError("APK_INPUT_PAIRS", "Use PACKAGE APK or matching --package and --apk flags.")
				}
				pkgs, apks = []string{args[0]}, []string{args[1]}
				withLauncher = true
			}
			if user != "current" {
				if _, err := parseAPKUser(user); err != nil {
					return err
				}
			}
			checks, err := localAPKChecks(pkgs, apks)
			if err != nil {
				return err
			}
			report := apkVerification{Scope: "base_apk", SignatureVerification: "not_checked", Packages: checks}
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			device := adb.ToDeviceInfo(dev, "")
			if err != nil {
				return app.WriteFailedResult(cmd, device, report, err, nil)
			}
			selectedUser := "current"
			if withLauncher || cmd.Flags().Changed("user") {
				id, err := resolveAPKUser(ctx, client, user)
				if err != nil {
					return app.WriteFailedResult(cmd, device, report, err, nil)
				}
				selectedUser = fmt.Sprint(id)
				report.AndroidUser = &id
			}

			var firstErr error
			for i := range report.Packages {
				check := &report.Packages[i]
				if err := verifyInstalledBase(ctx, client, check, selectedUser, withLauncher); err != nil {
					ce := cli.AsCLIError(err)
					check.Error = &ce.Detail
					if firstErr == nil {
						firstErr = err
					}
					// Losing the selected transport invalidates all remaining device reads.
					if ce.ExitCode == cli.ExitOffline || ce.Detail.Code == "ADB_UNAUTHORIZED" || ctx.Err() != nil {
						firstErr = err
						break
					}
				}
			}
			if firstErr != nil {
				return app.WriteFailedResult(cmd, device, report, firstErr, nil)
			}
			return app.WriteResult(cmd, device, report, nil)
		},
	}
	cmd.Flags().StringArrayVar(&packages, "package", nil, "Installed Android package ID (repeat for each --apk)")
	cmd.Flags().StringArrayVar(&files, "apk", nil, "Local standalone or base APK (repeat for each --package)")
	cmd.Flags().StringVar(&user, "user", "current", "Android user ID or current")
	cmd.Flags().BoolVar(&launcher, "launcher", false, "Also check installed version and require a MAIN/LAUNCHER activity for this user")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func localAPKChecks(packages, files []string) ([]apkCheck, error) {
	if len(packages) == 0 || len(packages) != len(files) {
		return nil, cli.ValidationError("APK_INPUT_PAIRS", "Supply one --package and one --apk per build, in matching order.")
	}
	checks := make([]apkCheck, 0, len(packages))
	for i, pkg := range packages {
		if !apkPackageName.MatchString(pkg) {
			return nil, cli.ValidationError("INVALID_PACKAGE_NAME", fmt.Sprintf("Invalid Android package ID in --package number %d.", i+1))
		}
		hash, err := localAPKSHA256(files[i])
		if err != nil {
			return nil, cli.ValidationError("LOCAL_APK_UNREADABLE", "Supply a readable, regular APK file for "+pkg+".").WithCause(err)
		}
		checks = append(checks, apkCheck{Package: pkg, LocalSHA256: hash, Status: "not_compared"})
	}
	return checks, nil
}

func localAPKSHA256(filename string) (string, error) {
	info, err := os.Stat(filename)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("expected a regular file")
	}
	f, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func verifyInstalledBase(ctx context.Context, client *adb.Client, check *apkCheck, user string, withLauncher bool) error {
	paths, err := installedAPKPaths(ctx, client, check.Package, user)
	if err != nil {
		return err
	}
	// Android's pm path prints sourceDir first, followed by splitSourceDirs.
	// A preinstalled app's sourceDir may have a name other than base.apk.
	check.UncheckedSplits = len(paths) - 1
	quoted := "'" + strings.ReplaceAll(paths[0], "'", `'\''`) + "'"
	res, err := client.ShellResult(ctx, "sha256sum < "+quoted)
	if err != nil || res.Stderr != "" {
		return apkReadError(res, err, "APK_HASH_FAILED", "The device could not compute SHA-256 for the installed base APK.")
	}
	digest := apkStdinDigest.FindStringSubmatch(res.Stdout)
	if digest == nil {
		return apkReadError(res, nil, "INVALID_DEVICE_DIGEST", "The device returned an invalid SHA-256 digest.")
	}
	var version *apkVersion
	var launcher *apkLauncher
	var launchErr error
	if withLauncher {
		version, launcher, launchErr = installedAPKEntry(ctx, client, check.Package, user)
	}

	// A concurrent package replacement can leave the old base readable for a while.
	current, err := installedAPKPaths(ctx, client, check.Package, user)
	if err != nil && cli.AsCLIError(err).Detail.Code != "PACKAGE_NOT_INSTALLED" {
		return err
	}
	if !slices.Equal(paths, current) {
		return cli.ConflictError("APK_INSTALL_CHANGED", "The installed APK paths changed during hashing.", "Retry after the package update finishes.")
	}
	check.InstalledVersion, check.Launcher = version, launcher
	check.InstalledBaseSHA256 = strings.ToLower(digest[1])
	if check.LocalSHA256 != check.InstalledBaseSHA256 {
		check.Status = "base_mismatch"
		return cli.ConflictError("APK_HASH_MISMATCH", "The local APK and installed base APK have different SHA-256 digests.", "Check the package ID and the local build.")
	}
	check.Status = "base_match"
	return launchErr
}

func installedAPKPaths(ctx context.Context, client *adb.Client, pkg, user string) ([]string, error) {
	res, err := client.ShellResult(ctx, "pm path --user "+user+" "+pkg)
	if ctx.Err() != nil {
		return nil, cli.RuntimeError("APK_VERIFICATION_INTERRUPTED", "The device query was interrupted.", ctx.Err())
	}
	// Android PackageManager returns 1 with no output when the user has no such package.
	if res.ExitCode == 1 && res.Stdout == "" && res.Stderr == "" {
		return nil, cli.ValidationError("PACKAGE_NOT_INSTALLED", pkg+" is not installed for the selected Android user.")
	}
	if err != nil || res.Stderr != "" {
		return nil, apkReadError(res, err, "APK_PATH_QUERY_FAILED", "The device could not query the installed APK paths.")
	}
	var paths []string
	for _, line := range strings.Split(res.Stdout, "\n") {
		p, ok := strings.CutPrefix(line, "package:")
		if !ok || !path.IsAbs(p) || path.Clean(p) != p || !strings.HasSuffix(p, ".apk") || strings.IndexFunc(p, unicode.IsControl) >= 0 {
			return nil, apkReadError(res, nil, "INVALID_APK_PATHS", "PackageManager returned an unexpected APK path list.")
		}
		paths = append(paths, p)
	}
	return paths, nil
}

func apkReadError(res cli.CmdResult, err error, code, message string) *cli.CLIError {
	// Keep transport errors distinct from a package or file access decision.
	if err != nil {
		ce := cli.AsCLIError(err)
		if ce.ExitCode == cli.ExitOffline {
			return cli.OfflineError(ce.Detail.Code, "The selected ADB device became unreachable during verification.").WithCause(err)
		}
		if ce.Detail.Code == "ADB_UNAUTHORIZED" {
			return cli.AuthError(ce.Detail.Code, "The selected device requires ADB authorization.", "Approve ADB debugging on the device.").WithCause(err)
		}
	}
	diagnostic := strings.ToLower(res.Stderr + "\n" + res.Stdout)
	if strings.Contains(diagnostic, "error: closed") || strings.Contains(diagnostic, "connection reset by peer") ||
		strings.Contains(diagnostic, "protocol fault (no status)") {
		return cli.OfflineError("DEVICE_OFFLINE", "The ADB connection closed during verification.").WithCause(err)
	}
	if strings.Contains(diagnostic, "permission denied") || strings.Contains(diagnostic, "permission denial") ||
		strings.Contains(diagnostic, "securityexception") || strings.Contains(diagnostic, "operation not permitted") {
		return cli.AuthError("APK_READ_DENIED", "Android denied ADB shell access to the installed package.", "Use a device and Android user that permit reading this package.").WithCause(err)
	}
	return cli.RuntimeError(code, message, err)
}
