package system

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// ApkCheck is one deterministic audit assertion attached to an artifact receipt.
type ApkCheck struct {
	ID      string `json:"id"`
	Status  string `json:"status"` // ok | warn | fail | skip
	Summary string `json:"summary"`
}

// ApkToolStatus reports whether a host build-tool was resolved.
type ApkToolStatus struct {
	Name   string `json:"name"`
	Path   string `json:"path,omitempty"`
	Status string `json:"status"` // available | missing
	Note   string `json:"note,omitempty"`
}

// ApkSignerInfo is the signing-scheme/certificate portion of an APK receipt.
type ApkSignerInfo struct {
	Status     string `json:"status"` // not_checked | skipped | ok | fail
	SchemeV2   bool   `json:"scheme_v2,omitempty"`
	SchemeV3   bool   `json:"scheme_v3,omitempty"`
	SchemeV31  bool   `json:"scheme_v3_1,omitempty"`
	CertSHA256 string `json:"cert_sha256,omitempty"`
	CertDN     string `json:"cert_dn,omitempty"`
	Tool       string `json:"tool,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

// ElfAlignResult summarizes lib/*.so PT_LOAD alignment.
type ElfAlignResult struct {
	Status        string   `json:"status"` // ok | fail
	RequiredAlign int64    `json:"required_align"`
	SoCount       int      `json:"so_count"`
	AlignedCount  int      `json:"aligned_count"`
	Unaligned     []string `json:"unaligned,omitempty"`
	Unreadable    []string `json:"unreadable,omitempty"`
}

// ZipIntegrityResult reports full-archive CRC/read verification.
type ZipIntegrityResult struct {
	Status            string `json:"status"` // ok | fail
	Entries           int    `json:"entries"`
	UncompressedBytes int64  `json:"uncompressed_bytes,omitempty"`
	Error             string `json:"error,omitempty"`
}

// ZipEntryHash is one entry-level hash for delivery ZIP receipts.
type ZipEntryHash struct {
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
	Method string `json:"method,omitempty"`
}

// ManifestReconcile is the packages.json / SHA256SUMS reconciliation result.
type ManifestReconcile struct {
	Path       string   `json:"path"`
	Status     string   `json:"status"` // absent | ok | mismatch | invalid
	Declared   int      `json:"declared"`
	Matched    int      `json:"matched"`
	PackageIDs []string `json:"package_ids,omitempty"` // declared package IDs (packages.json only)
	Mismatches []string `json:"mismatches,omitempty"`
	Error      string   `json:"error,omitempty"`
}

// InstalledMatch is the optional read-only device comparison for one APK artifact.
type InstalledMatch struct {
	Package      string           `json:"package"`
	Status       string           `json:"status"` // matched | mismatch | not_installed | query_failed | skip
	VersionCode  string           `json:"version_code,omitempty"`
	LocalSHA256  string           `json:"local_sha256"`
	DeviceSHA256 string           `json:"device_sha256,omitempty"`
	DevicePath   string           `json:"device_path,omitempty"`
	Match        bool             `json:"match"`
	Error        *cli.ErrorDetail `json:"error,omitempty"`
}

// ApkAuditReceipt is the per-artifact structured audit result.
type ApkAuditReceipt struct {
	File              string              `json:"file"`
	Kind              string              `json:"kind"` // apk | zip
	Bytes             int64               `json:"bytes"`
	SHA256            string              `json:"sha256"`
	Package           string              `json:"package,omitempty"`
	Split             string              `json:"split,omitempty"` // badging split marker for split APKs
	VersionName       string              `json:"version_name,omitempty"`
	VersionCode       string              `json:"version_code,omitempty"`
	MinSDK            string              `json:"min_sdk,omitempty"`
	TargetSDK         string              `json:"target_sdk,omitempty"`
	Label             string              `json:"label,omitempty"`
	LauncherActivity  string              `json:"launcher_activity,omitempty"`
	ABIs              []string            `json:"abis,omitempty"`
	Signer            *ApkSignerInfo      `json:"signer,omitempty"`
	Zipalign16K       *ApkCheck           `json:"zipalign_16k,omitempty"`
	ElfPageAlign      *ElfAlignResult     `json:"elf_page_align,omitempty"`
	ArchiveIntegrity  *ZipIntegrityResult `json:"archive_integrity,omitempty"`
	ZipEntries        []ZipEntryHash      `json:"zip_entries,omitempty"`
	PackagesJSON      *ManifestReconcile  `json:"packages_json,omitempty"`
	SHA256SUMS        *ManifestReconcile  `json:"sha256sums,omitempty"`
	InstalledOnDevice *InstalledMatch     `json:"installed_on_device,omitempty"`
	Checks            []ApkCheck          `json:"checks"`
	Passed            bool                `json:"passed"`
	Error             *cli.ErrorDetail    `json:"error,omitempty"`
}

// ApkAuditSummary aggregates receipt verdicts.
type ApkAuditSummary struct {
	Total         int  `json:"total"`
	Passed        int  `json:"passed"`
	Failed        int  `json:"failed"`
	SkippedChecks int  `json:"skipped_checks"`
	AllPassed     bool `json:"all_passed"`
}

// ApkAuditReport is the Envelope data for `system apk-audit`.
type ApkAuditReport struct {
	Scope          string            `json:"scope"` // apk_audit
	Tools          []ApkToolStatus   `json:"tools"`
	Artifacts      []ApkAuditReceipt `json:"artifacts"`
	Summary        ApkAuditSummary   `json:"summary"`
	ArtifactPath   string            `json:"artifact_path,omitempty"`
	ArtifactSHA256 string            `json:"artifact_sha256,omitempty"`
	ArtifactBytes  int64             `json:"artifact_bytes,omitempty"`
}

type apkAuditOptions struct {
	paths          []string
	expectPackage  string
	expectSHA      string
	matchInstalled bool
	checkSigner    bool
	outPath        string
}

func newApkAuditCmd(app *cli.App) *cobra.Command {
	var (
		apkFiles       []string
		expectPackage  string
		expectSHA      string
		matchInstalled bool
		checkSigner    bool
		outPath        string
	)
	cmd := &cobra.Command{
		Use:   "apk-audit [apk-or-zip...]",
		Short: "Audit APK/delivery ZIP metadata, signer, zipalign 16K, ELF alignment, archive integrity, and optional installed-device match",
		Long: "Runs the per-build delivery audit that QA campaigns otherwise assemble by hand:\n" +
			"whole-file SHA-256 and size; aapt2 badging (package, versionName/versionCode, minSdk, label,\n" +
			"launcher activity, ABIs); apksigner scheme/certificate SHA-256 with --check-signer;\n" +
			"`zipalign -c -P 16 4`; Go debug/elf PT_LOAD p_align >= 0x4000 for every lib/*.so;\n" +
			"full ZIP CRC verification; entry-level hashes plus packages.json/SHA256SUMS reconciliation for delivery ZIPs.\n\n" +
			"Build-tools are resolved from $ANDROID_HOME or $ANDROID_SDK_ROOT build-tools (newest version), " +
			"then the default ~/Library/Android/sdk (macOS) or ~/Android/Sdk, then PATH; a missing tool marks its check skipped.\n" +
			"With --match-installed the selected device is queried read-only (pm path + dumpsys + sha256sum, no pull).\n" +
			"Audit findings return exit code 2 with code APK_AUDIT_FAILED; device resolution/transport/auth/conflict failures return 3/4/5, and device read errors that are not classified return 1.",
		Example: "  spacepro system apk-audit ./app-release.apk --check-signer --json\n" +
			"  spacepro system apk-audit ./delivery.zip --expect-package org.example.app --json\n" +
			"  spacepro system apk-audit ./app-release.apk --expect-sha256 <64-hex> --json\n" +
			"  spacepro system apk-audit --apk app.apk --apk split_config.arm64_v8a.apk --match-installed -s <serial> --ndjson",
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := apkAuditOptions{
				paths:          append(append([]string{}, apkFiles...), args...),
				expectPackage:  strings.TrimSpace(expectPackage),
				expectSHA:      strings.ToLower(strings.TrimSpace(expectSHA)),
				matchInstalled: matchInstalled,
				checkSigner:    checkSigner,
				outPath:        strings.TrimSpace(outPath),
			}
			if err := validateApkAuditInputs(opts); err != nil {
				return err
			}

			tc := resolveApkToolchain(app.Runner, app.Getenv)
			report := &ApkAuditReport{Scope: "apk_audit", Tools: tc.statuses(), Artifacts: []ApkAuditReceipt{}}
			ctx := cmd.Context()

			for _, p := range opts.paths {
				receipt := auditOneArtifact(ctx, p, opts, tc)
				report.Artifacts = append(report.Artifacts, receipt)
			}

			// Device matching is best-effort per artifact but its transport errors
			// abort the batch with the classified exit code. The report is finalized
			// (expectation checks, summary, --out) on every terminal path below.
			var device *cli.DeviceInfo
			var deviceErr error
			if opts.matchInstalled {
				client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
				device = adb.ToDeviceInfo(dev, "")
				if err != nil {
					deviceErr = err
				} else {
					deviceErr = matchInstalledBatch(ctx, client, report)
				}
			}

			if err := finalizeApkAuditReport(report, opts); err != nil {
				return app.WriteFailedResult(cmd, device, report, err, apkAuditRender(report))
			}
			if deviceErr != nil {
				return app.WriteFailedResult(cmd, device, report, deviceErr, apkAuditRender(report))
			}

			if !report.Summary.AllPassed {
				gateErr := cli.ValidationError(
					"APK_AUDIT_FAILED",
					fmt.Sprintf("APK audit found %d failing artifact(s) across %d input(s); see data.artifacts[].checks.", report.Summary.Failed, report.Summary.Total),
				).WithRemediation("Inspect the failed check IDs (archive_integrity, apk_elf_16kb, zipalign_16k, apk_signer, expect_*, installed_match) and rebuild or re-deliver the artifact.")
				return app.WriteFailedResult(cmd, device, report, gateErr, apkAuditRender(report))
			}
			return app.WriteResult(cmd, device, report, apkAuditRender(report))
		},
	}

	cmd.Flags().StringArrayVar(&apkFiles, "apk", nil, "APK or delivery ZIP to audit (repeatable; positional paths are also accepted)")
	cmd.Flags().StringVar(&expectPackage, "expect-package", "", "Require an APK's badging package ID, or a delivery ZIP's packages.json to declare this package ID")
	cmd.Flags().StringVar(&expectSHA, "expect-sha256", "", "Require every audited artifact whole-file SHA-256 to equal this 64-hex digest (one global digest; audit distinct base/split files in separate invocations)")
	cmd.Flags().BoolVar(&matchInstalled, "match-installed", false, "Compare each APK (base and splits) with the installed package on the selected device using read-only adb; delivery ZIPs record an explicit skip")
	cmd.Flags().BoolVar(&checkSigner, "check-signer", false, "Run apksigner verify --verbose --print-certs and record signing schemes and certificate SHA-256")
	cmd.Flags().StringVar(&outPath, "out", "", "Write the full audit report JSON to this file (the Envelope still prints the report; the file is written even when device matching aborts)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func validateApkAuditInputs(opts apkAuditOptions) error {
	if len(opts.paths) == 0 {
		return cli.ValidationError("APK_AUDIT_NO_INPUTS", "Provide at least one APK or delivery ZIP as a positional argument or repeated --apk flag.")
	}
	if opts.expectSHA != "" && !apkStdinDigest.MatchString(opts.expectSHA+"  -") {
		return cli.ValidationError("APK_AUDIT_BAD_EXPECT_SHA256", "The --expect-sha256 value must be a 64-character hexadecimal SHA-256 digest.")
	}
	if opts.expectPackage != "" && !apkPackageName.MatchString(opts.expectPackage) {
		return cli.ValidationError("INVALID_PACKAGE_NAME", fmt.Sprintf("Invalid Android package ID in --expect-package: %q.", opts.expectPackage))
	}
	for i, p := range opts.paths {
		info, err := os.Stat(p)
		if err != nil {
			return cli.ValidationError("APK_AUDIT_FILE_NOT_FOUND", fmt.Sprintf("Audit input number %d is not accessible (%q): %v", i+1, p, err))
		}
		if !info.Mode().IsRegular() {
			return cli.ValidationError("APK_AUDIT_FILE_NOT_REGULAR", fmt.Sprintf("Audit input %q must be a regular APK or ZIP file.", p))
		}
	}
	return nil
}

// auditOneArtifact runs all host-side checks for one path and returns a receipt.
// Per-artifact problems are recorded in the receipt; only unexpected local IO
// failures surface as receipt.Error and fail the batch verdict.
func auditOneArtifact(ctx context.Context, filename string, opts apkAuditOptions, tc *apkToolchain) ApkAuditReceipt {
	rec := ApkAuditReceipt{File: filename, Checks: []ApkCheck{}}
	size, digest, err := hashFileSHA256(filename)
	if err != nil {
		ce := cli.RuntimeError("APK_AUDIT_HASH_FAILED", fmt.Sprintf("Could not hash %q: %v", filename, err), err)
		rec.Error = &ce.Detail
		rec.Checks = append(rec.Checks, ApkCheck{ID: "file_hash", Status: "fail", Summary: ce.Detail.Message})
		rec.Passed = false
		return rec
	}
	rec.Bytes = size
	rec.SHA256 = digest

	scan, err := scanZipArchive(filename, true)
	if err != nil {
		rec.Kind = "unknown"
		rec.ArchiveIntegrity = &ZipIntegrityResult{Status: "fail", Error: err.Error()}
		rec.Checks = append(rec.Checks, ApkCheck{ID: "archive_integrity", Status: "fail", Summary: fmt.Sprintf("Cannot open as ZIP/APK: %v", err)})
		rec.Passed = false
		return rec
	}
	rec.Kind = scan.kind
	rec.ArchiveIntegrity = &scan.integrity
	rec.ElfPageAlign = &scan.elf
	rec.Checks = append(rec.Checks, ApkCheck{
		ID:      "archive_integrity",
		Status:  scan.integrity.Status,
		Summary: archiveIntegritySummary(&scan.integrity),
	})
	rec.Checks = append(rec.Checks, ApkCheck{
		ID:      "apk_elf_16kb",
		Status:  scan.elf.Status,
		Summary: elfAlignSummary(&scan.elf),
	})

	if rec.Kind == "apk" {
		auditBadging(ctx, &rec, filename, tc)
		auditZipalign(ctx, &rec, filename, tc)
		if opts.checkSigner {
			auditSigner(ctx, &rec, filename, tc)
		} else {
			rec.Signer = &ApkSignerInfo{Status: "not_checked"}
			rec.Checks = append(rec.Checks, ApkCheck{ID: "apk_signer", Status: "skip", Summary: "Signer not checked; pass --check-signer to run apksigner."})
		}
	} else {
		// Delivery ZIP: entry-level hashes and manifest reconciliation.
		rec.ZipEntries = scan.entries
		hashes := make(map[string]ZipEntryHash, len(scan.entries))
		for _, e := range scan.entries {
			hashes[e.Name] = e
		}
		if scan.hasPackagesJSON {
			rec.PackagesJSON = reconcilePackagesJSON(scan.packagesJSON, hashes)
			rec.Checks = append(rec.Checks, ApkCheck{ID: "packages_json", Status: manifestCheckStatus(rec.PackagesJSON), Summary: manifestSummary(rec.PackagesJSON)})
		}
		if scan.hasSHA256SUMS {
			rec.SHA256SUMS = reconcileChecksumsFile(scan.sha256sums, "SHA256SUMS", hashes)
			rec.Checks = append(rec.Checks, ApkCheck{ID: "sha256sums", Status: manifestCheckStatus(rec.SHA256SUMS), Summary: manifestSummary(rec.SHA256SUMS)})
		}
	}

	rec.Passed = receiptHasNoFail(rec)
	return rec
}

func archiveIntegritySummary(r *ZipIntegrityResult) string {
	if r.Status == "ok" {
		return fmt.Sprintf("All %d ZIP entries read and CRC-verified", r.Entries)
	}
	return "ZIP integrity verification failed: " + r.Error
}

func elfAlignSummary(r *ElfAlignResult) string {
	if r.SoCount == 0 {
		return "No native .so libraries (16KB ELF alignment not applicable)"
	}
	if r.Status == "ok" {
		return fmt.Sprintf("All %d .so PT_LOAD segments satisfy p_align >= 0x%X", r.SoCount, apkELFRequiredAlign)
	}
	var parts []string
	if len(r.Unaligned) > 0 {
		parts = append(parts, fmt.Sprintf("%d unaligned: %s", len(r.Unaligned), strings.Join(firstStrings(r.Unaligned, 4), ", ")))
	}
	if len(r.Unreadable) > 0 {
		parts = append(parts, fmt.Sprintf("%d corrupt/unreadable ELF: %s", len(r.Unreadable), strings.Join(firstStrings(r.Unreadable, 4), ", ")))
	}
	return strings.Join(parts, "; ")
}

func manifestCheckStatus(r *ManifestReconcile) string {
	if r == nil {
		return "skip"
	}
	switch r.Status {
	case "ok":
		return "ok"
	case "mismatch", "invalid":
		return "fail"
	default:
		return "skip"
	}
}

func manifestSummary(r *ManifestReconcile) string {
	if r == nil {
		return ""
	}
	if r.Status == "ok" {
		return fmt.Sprintf("%s reconciled: %d/%d declared digests match", r.Path, r.Matched, r.Declared)
	}
	return fmt.Sprintf("%s reconciliation %s: %s", r.Path, r.Status, strings.Join(firstStrings(r.Mismatches, 4), "; "))
}

func auditBadging(ctx context.Context, rec *ApkAuditReceipt, filename string, tc *apkToolchain) {
	if tc.AAPT2 == "" {
		rec.Checks = append(rec.Checks, ApkCheck{ID: "apk_badging", Status: "skip", Summary: "aapt2 unavailable; package metadata not extracted (set ANDROID_HOME or PATH)."})
		return
	}
	res, _ := tc.run(ctx, nil, tc.AAPT2, "dump", "badging", filename)
	b := parseBadging(res.Stdout)
	if res.ExitCode != 0 || b.Package == "" {
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" {
			detail = strings.TrimSpace(res.Stdout)
		}
		rec.Checks = append(rec.Checks, ApkCheck{ID: "apk_badging", Status: "fail", Summary: "aapt2 dump badging failed: " + truncateForReport(detail, 200)})
		return
	}
	rec.Package = b.Package
	rec.Split = b.Split
	rec.VersionName = b.VersionName
	rec.VersionCode = b.VersionCode
	rec.MinSDK = b.MinSDK
	rec.TargetSDK = b.TargetSDK
	rec.Label = b.Label
	rec.LauncherActivity = b.LauncherActivity
	rec.ABIs = b.ABIs
	abiSummary := "no native-code ABI declared"
	abiStatus := "ok"
	if len(b.ABIs) > 0 {
		abiSummary = "ABIs: " + strings.Join(b.ABIs, ", ")
		for _, abi := range b.ABIs {
			if abi != "arm64-v8a" {
				abiStatus = "warn"
			}
		}
	}
	rec.Checks = append(rec.Checks, ApkCheck{ID: "apk_badging", Status: "ok", Summary: fmt.Sprintf("package=%s versionName=%s versionCode=%s minSdk=%s", b.Package, b.VersionName, b.VersionCode, b.MinSDK)})
	rec.Checks = append(rec.Checks, ApkCheck{ID: "apk_abi", Status: abiStatus, Summary: abiSummary})
}

func auditZipalign(ctx context.Context, rec *ApkAuditReceipt, filename string, tc *apkToolchain) {
	check := &ApkCheck{ID: "zipalign_16k"}
	if tc.Zipalign == "" {
		check.Status = "skip"
		check.Summary = "zipalign unavailable; skipped (set ANDROID_HOME or PATH)."
		rec.Zipalign16K = check
		rec.Checks = append(rec.Checks, *check)
		return
	}
	res, err := tc.run(ctx, nil, tc.Zipalign, "-c", "-P", "16", "4", filename)
	if err == nil && res.ExitCode == 0 {
		check.Status = "ok"
		check.Summary = "zipalign -c -P 16 4 passed (4-byte entries and 16KiB .so page alignment)"
	} else {
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" {
			detail = strings.TrimSpace(res.Stdout)
		}
		check.Status = "fail"
		check.Summary = "zipalign verification failed: " + truncateForReport(detail, 200)
	}
	rec.Zipalign16K = check
	rec.Checks = append(rec.Checks, *check)
}

func auditSigner(ctx context.Context, rec *ApkAuditReceipt, filename string, tc *apkToolchain) {
	info := &ApkSignerInfo{Tool: "apksigner"}
	if tc.ApkSigner == "" {
		info.Status = "skipped"
		info.Detail = "apksigner unavailable; skipped (set ANDROID_HOME or PATH)."
		rec.Signer = info
		rec.Checks = append(rec.Checks, ApkCheck{ID: "apk_signer", Status: "skip", Summary: info.Detail})
		return
	}
	// Suppress the JNA restricted-access warning on newer JDKs; harmless on JDK 21.
	env := []string{"JAVA_TOOL_OPTIONS=--enable-native-access=ALL-UNNAMED"}
	res, err := tc.run(ctx, env, tc.ApkSigner, "verify", "--verbose", "--print-certs", filename)
	parsed := parseApkSignerOutput(res.Stdout)
	info.SchemeV2 = parsed.SchemeV2
	info.SchemeV3 = parsed.SchemeV3
	info.SchemeV31 = parsed.SchemeV31
	info.CertSHA256 = parsed.CertSHA256
	info.CertDN = parsed.CertDN
	if res.ExitCode == 0 && err == nil && parsed.Verified && parsed.CertSHA256 != "" {
		info.Status = "ok"
		rec.Checks = append(rec.Checks, ApkCheck{
			ID:      "apk_signer",
			Status:  "ok",
			Summary: fmt.Sprintf("apksigner verified; v2=%t v3=%t; cert SHA-256 %s", parsed.SchemeV2, parsed.SchemeV3, parsed.CertSHA256),
		})
	} else {
		info.Status = "fail"
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" {
			detail = strings.TrimSpace(res.Stdout)
		}
		info.Detail = truncateForReport(detail, 300)
		rec.Checks = append(rec.Checks, ApkCheck{ID: "apk_signer", Status: "fail", Summary: "apksigner verification failed: " + info.Detail})
	}
	rec.Signer = info
}

// apkPackageGroup groups APK receipts that share one badging package ID so the
// device is queried once per unique package (a base + split batch shares the
// pm path list, dumpsys, and race re-check).
type apkPackageGroup struct {
	pkg     string
	indexes []int
}

// matchInstalledBatch runs read-only device matching for every APK receipt.
// Package-level evidence (pm path list, versionCode, per-path digests) is
// gathered once per unique package and shared by its base and split receipts.
// Delivery ZIPs and APKs without a parsed package get an explicit skip check.
// It returns the first classified transport/abort error so the RunE can surface
// the matching exit code; per-artifact findings are recorded on the receipts.
func matchInstalledBatch(ctx context.Context, client *adb.Client, report *ApkAuditReport) error {
	groups := make([]*apkPackageGroup, 0)
	byPackage := make(map[string]*apkPackageGroup)
	for i := range report.Artifacts {
		rec := &report.Artifacts[i]
		switch {
		case rec.Kind == "zip":
			appendInstalledSkip(rec, "", "Delivery ZIPs are not device-matched; audit the contained APKs individually.")
		case rec.Kind == "apk" && rec.Package == "":
			appendInstalledSkip(rec, "", "No package ID from aapt2 badging; device match skipped (aapt2 unavailable or badging failed).")
		case rec.Kind == "apk":
			g, ok := byPackage[rec.Package]
			if !ok {
				g = &apkPackageGroup{pkg: rec.Package}
				byPackage[rec.Package] = g
				groups = append(groups, g)
			}
			g.indexes = append(g.indexes, i)
		}
	}

	var firstErr error
	for _, g := range groups {
		if ctx.Err() != nil {
			break
		}
		if err := matchInstalledPackage(ctx, client, report, g); err != nil {
			ce := cli.AsCLIError(err)
			for _, idx := range g.indexes {
				rec := &report.Artifacts[idx]
				rec.Error = &ce.Detail
				if rec.InstalledOnDevice == nil {
					rec.InstalledOnDevice = &InstalledMatch{Package: g.pkg, Status: "query_failed", Error: &ce.Detail}
				} else {
					rec.InstalledOnDevice.Status = "query_failed"
					rec.InstalledOnDevice.Error = &ce.Detail
				}
			}
			if firstErr == nil {
				firstErr = err
			}
			// Losing the selected transport invalidates all remaining package reads.
			if ce.ExitCode == cli.ExitOffline || ce.ExitCode == cli.ExitAuthOrConfirm || ce.ExitCode == cli.ExitConflict || ctx.Err() != nil {
				break
			}
		}
	}
	return firstErr
}

// appendInstalledSkip records an explicit non-failing installed_match skip.
func appendInstalledSkip(rec *ApkAuditReceipt, pkg, summary string) {
	rec.InstalledOnDevice = &InstalledMatch{Package: pkg, Status: "skip", Match: false}
	rec.Checks = append(rec.Checks, ApkCheck{ID: "installed_match", Status: "skip", Summary: summary})
}

// matchInstalledPackage gathers device evidence for one package and verdicts
// every receipt in the group with role-mapped base/split path comparison.
// A missing installed package is an audit finding (match=false); transport/auth/
// race failures return a classified CLIError so the batch can abort with the
// right exit code.
func matchInstalledPackage(ctx context.Context, client *adb.Client, report *ApkAuditReport, g *apkPackageGroup) error {
	pkg := g.pkg
	// The package ID comes from the audited (possibly untrusted) APK badging; validate
	// the charset before interpolating it into adb shell fragments.
	if !apkPackageName.MatchString(pkg) {
		detail := cli.ErrorDetail{Code: "INVALID_PACKAGE_NAME", Category: cli.CategoryValidation, Message: "Badging reported an invalid package ID; device match skipped."}
		for _, idx := range g.indexes {
			rec := &report.Artifacts[idx]
			rec.InstalledOnDevice = &InstalledMatch{Package: pkg, Status: "query_failed", Error: &detail}
			rec.Checks = append(rec.Checks, ApkCheck{ID: "installed_match", Status: "fail", Summary: "Badging package ID failed validation; read-only device query skipped."})
		}
		return nil
	}

	paths, err := installedAPKPaths(ctx, client, pkg, "current")
	if err != nil {
		if ce := cli.AsCLIError(err); ce.Detail.Code == "PACKAGE_NOT_INSTALLED" {
			for _, idx := range g.indexes {
				rec := &report.Artifacts[idx]
				rec.InstalledOnDevice = &InstalledMatch{Package: pkg, Status: "not_installed", Match: false}
				rec.Checks = append(rec.Checks, ApkCheck{ID: "installed_match", Status: "fail", Summary: pkg + " is not installed for the current Android user."})
			}
			return nil
		}
		return err
	}

	// versionCode from dumpsys package (first versionCode= occurrence in the package block).
	versionCode := ""
	if res, derr := client.ShellResult(ctx, "dumpsys package "+pkg); derr == nil {
		if m := apkVersionCodeDumpRe.FindStringSubmatch(res.Stdout); len(m) == 2 {
			versionCode = m[1]
		}
	}

	// Hash every returned path: pm path prints the base sourceDir first and the
	// splitSourceDirs afterwards. Each hash reads via stdin redirection so the
	// device output is a single "<digest>  -" line.
	digests := make(map[string]string, len(paths))
	for _, p := range paths {
		quoted := "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
		res, err := client.ShellResult(ctx, "sha256sum < "+quoted)
		if err != nil || res.Stderr != "" {
			return apkReadError(res, err, "APK_HASH_FAILED", "The device could not compute SHA-256 for an installed APK.")
		}
		digest := apkStdinDigest.FindStringSubmatch(res.Stdout)
		if digest == nil {
			return apkReadError(res, nil, "INVALID_DEVICE_DIGEST", "The device returned an invalid SHA-256 digest.")
		}
		digests[p] = strings.ToLower(digest[1])
	}

	// A concurrent package replacement can swap the base/split paths mid-audit; treat as conflict.
	current, err := installedAPKPaths(ctx, client, pkg, "current")
	if err != nil && cli.AsCLIError(err).Detail.Code != "PACKAGE_NOT_INSTALLED" {
		return err
	}
	if !stringsEqual(paths, current) {
		return cli.ConflictError("APK_INSTALL_CHANGED", "The installed APK paths changed during hashing.", "Retry after the package update finishes.")
	}

	for _, idx := range g.indexes {
		rec := &report.Artifacts[idx]
		match := &InstalledMatch{Package: pkg, VersionCode: versionCode, LocalSHA256: rec.SHA256}
		rec.InstalledOnDevice = match

		devicePath, mapped := mapArtifactToDevicePath(rec, paths)
		if !mapped {
			match.Status = "skip"
			rec.Checks = append(rec.Checks, ApkCheck{
				ID:      "installed_match",
				Status:  "skip",
				Summary: fmt.Sprintf("Cannot map %s (badging split=%q) to one installed split path among %d device path(s); no digest comparison for this artifact.", displayPath(rec.File), rec.Split, len(paths)-1),
			})
			continue
		}
		match.DevicePath = devicePath
		match.DeviceSHA256 = digests[devicePath]
		role := "base"
		if rec.Split != "" {
			role = "split " + rec.Split
		}
		if rec.SHA256 == match.DeviceSHA256 {
			match.Status = "matched"
			match.Match = true
			rec.Checks = append(rec.Checks, ApkCheck{ID: "installed_match", Status: "ok", Summary: fmt.Sprintf("Installed %s APK SHA-256 matches local artifact (versionCode=%s).", role, versionCode)})
		} else {
			match.Status = "mismatch"
			match.Match = false
			rec.Checks = append(rec.Checks, ApkCheck{ID: "installed_match", Status: "fail", Summary: fmt.Sprintf("Local %s APK SHA-256 differs from the installed %s path.", role, role)})
		}
	}
	return nil
}

// mapArtifactToDevicePath pairs one local APK receipt with its device path using
// base<->base (the first pm path line) and split<->split mapping. Split mapping
// prefers an exact basename match with the local file, then the badging split
// marker as a substring of the device basename (e.g. split='config.arm64_v8a'
// matches split_config.arm64_v8a.apk). It returns false when the mapping is
// absent or ambiguous so the caller can record an explicit skip instead of a
// false mismatch.
func mapArtifactToDevicePath(rec *ApkAuditReceipt, paths []string) (string, bool) {
	if rec.Split == "" {
		if len(paths) == 0 {
			return "", false
		}
		return paths[0], true
	}
	localBase := filepath.Base(rec.File)
	var exact []string
	for _, p := range paths {
		if filepath.Base(p) == localBase {
			exact = append(exact, p)
		}
	}
	if len(exact) == 1 {
		return exact[0], true
	}
	var hits []string
	for _, p := range paths {
		base := strings.TrimSuffix(filepath.Base(p), ".apk")
		if strings.Contains(base, rec.Split) {
			hits = append(hits, p)
		}
	}
	if len(hits) == 1 {
		return hits[0], true
	}
	return "", false
}

func stringsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// applyApkExpectations adds command-level assertion checks to each receipt.
func applyApkExpectations(report *ApkAuditReport, opts apkAuditOptions) {
	for i := range report.Artifacts {
		rec := &report.Artifacts[i]
		if opts.expectPackage != "" {
			switch rec.Kind {
			case "apk":
				if rec.Package == opts.expectPackage {
					rec.Checks = append(rec.Checks, ApkCheck{ID: "expect_package", Status: "ok", Summary: "Package matches --expect-package " + opts.expectPackage})
				} else {
					rec.Checks = append(rec.Checks, ApkCheck{ID: "expect_package", Status: "fail", Summary: fmt.Sprintf("Package %q does not match --expect-package %q", rec.Package, opts.expectPackage)})
				}
			case "zip":
				appendZipExpectPackageCheck(rec, opts.expectPackage)
			}
		}
		if opts.expectSHA != "" {
			if rec.SHA256 == opts.expectSHA {
				rec.Checks = append(rec.Checks, ApkCheck{ID: "expect_sha256", Status: "ok", Summary: "Whole-file SHA-256 matches --expect-sha256"})
			} else {
				rec.Checks = append(rec.Checks, ApkCheck{ID: "expect_sha256", Status: "fail", Summary: "Whole-file SHA-256 does not match --expect-sha256"})
			}
		}
		rec.Passed = receiptHasNoFail(*rec)
	}
}

// appendZipExpectPackageCheck asserts --expect-package against the packages.json
// manifest carried by a delivery ZIP. It is fail-closed: a missing or invalid
// packages.json cannot prove the expected package ID.
func appendZipExpectPackageCheck(rec *ApkAuditReceipt, want string) {
	switch {
	case rec.PackagesJSON == nil:
		rec.Checks = append(rec.Checks, ApkCheck{ID: "expect_package", Status: "fail", Summary: fmt.Sprintf("Delivery ZIP has no packages.json; cannot assert package %q", want)})
	case rec.PackagesJSON.Status == "invalid":
		rec.Checks = append(rec.Checks, ApkCheck{ID: "expect_package", Status: "fail", Summary: fmt.Sprintf("packages.json is invalid (%s); cannot assert package %q", rec.PackagesJSON.Error, want)})
	default:
		for _, got := range rec.PackagesJSON.PackageIDs {
			if got == want {
				rec.Checks = append(rec.Checks, ApkCheck{ID: "expect_package", Status: "ok", Summary: "packages.json declares package " + want + " matching --expect-package"})
				return
			}
		}
		declared := strings.Join(rec.PackagesJSON.PackageIDs, ", ")
		if declared == "" {
			declared = "(no package IDs)"
		}
		rec.Checks = append(rec.Checks, ApkCheck{ID: "expect_package", Status: "fail", Summary: fmt.Sprintf("packages.json declares [%s]; none matches --expect-package %q", declared, want)})
	}
}

// finalizeApkAuditReport applies command expectations, recomputes the summary,
// and persists --out. It is the single terminal finalization used by every RunE
// path so expect_* checks and the out file exist even when device resolution or
// transport aborts the run.
func finalizeApkAuditReport(report *ApkAuditReport, opts apkAuditOptions) error {
	applyApkExpectations(report, opts)
	finalizeApkAuditSummary(report)
	return writeAuditOut(report, opts.outPath)
}

func receiptHasNoFail(rec ApkAuditReceipt) bool {
	if rec.Error != nil {
		return false
	}
	for _, c := range rec.Checks {
		if c.Status == "fail" {
			return false
		}
	}
	return true
}

func finalizeApkAuditSummary(report *ApkAuditReport) {
	s := ApkAuditSummary{Total: len(report.Artifacts)}
	for i := range report.Artifacts {
		rec := &report.Artifacts[i]
		rec.Passed = receiptHasNoFail(*rec)
		if rec.Passed {
			s.Passed++
		} else {
			s.Failed++
		}
		for _, c := range rec.Checks {
			if c.Status == "skip" {
				s.SkippedChecks++
			}
		}
	}
	s.AllPassed = s.Failed == 0
	report.Summary = s
}

// writeAuditOut optionally persists the report JSON and records its digest/size.
func writeAuditOut(report *ApkAuditReport, outPath string) error {
	if strings.TrimSpace(outPath) == "" {
		return nil
	}
	payload, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return cli.RuntimeError("APK_AUDIT_OUT_FAILED", "Could not encode audit report.", err)
	}
	if err := os.WriteFile(outPath, payload, 0o644); err != nil {
		return cli.RuntimeError("APK_AUDIT_OUT_FAILED", fmt.Sprintf("Could not write audit report to %q: %v", outPath, err), err)
	}
	sum := sha256.Sum256(payload)
	report.ArtifactPath = outPath
	report.ArtifactSHA256 = hex.EncodeToString(sum[:])
	report.ArtifactBytes = int64(len(payload))
	return nil
}

func apkAuditRender(report *ApkAuditReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		renderApkAuditHuman(w, color, report)
	}
}

func renderApkAuditHuman(w io.Writer, color bool, r *ApkAuditReport) {
	cli.PrintHeader(w, "APK / Delivery ZIP Audit", color)
	rows := make([][]string, 0, len(r.Artifacts))
	for _, a := range r.Artifacts {
		verdict := "PASS"
		if !a.Passed {
			verdict = "FAIL"
		}
		abi := strings.Join(a.ABIs, ",")
		if abi == "" {
			abi = "-"
		}
		pkg := a.Package
		if pkg == "" {
			pkg = "-"
		}
		ver := a.VersionName
		if ver == "" {
			ver = "-"
		}
		rows = append(rows, []string{cli.Badge(verdict, color), a.Kind, displayPath(a.File), pkg, ver, abi})
	}
	cli.PrintTable(w, []string{"VERDICT", "KIND", "FILE", "PACKAGE", "VERSION", "ABI"}, rows)

	for _, a := range r.Artifacts {
		if a.Passed {
			continue
		}
		fmt.Fprintf(w, "\n%s %s\n", cli.Badge("FAIL", color), displayPath(a.File))
		cli.PrintKV(w, "SHA-256", a.SHA256)
		for _, c := range a.Checks {
			if c.Status == "fail" {
				cli.PrintKV(w, c.ID, c.Summary)
			}
		}
		if a.Error != nil {
			cli.PrintKV(w, a.Error.Code, a.Error.Message)
		}
	}

	fmt.Fprintf(w, "\nSummary: %d/%d artifacts passed, %d failed, %d skipped check(s).\n",
		r.Summary.Passed, r.Summary.Total, r.Summary.Failed, r.Summary.SkippedChecks)
	if !r.Summary.AllPassed {
		cli.PrintHint(w, "Fix the failed checks above and re-run; use `spacepro system apk-compare` for prefix-level file diffs.", color)
	}
	if r.ArtifactPath != "" {
		cli.PrintKV(w, "Report written", r.ArtifactPath)
	}
}

func displayPath(p string) string {
	if len(p) > 48 {
		return "..." + p[len(p)-45:]
	}
	return p
}
