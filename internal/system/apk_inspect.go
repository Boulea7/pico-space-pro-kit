package system

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// apkELFRequiredAlign is the 16 KiB PT_LOAD alignment required for Android 15+ /
// PICO Space Pro (Android 16) native libraries.
const apkELFRequiredAlign int64 = 0x4000

// apkToolTimeout bounds a single host build-tool invocation (aapt2/apksigner/zipalign).
const apkToolTimeout = 2 * time.Minute

var (
	apkBadgingPackageRe   = regexp.MustCompile(`(?m)^package:\s+(.*)$`)
	apkBadgingKVRe        = regexp.MustCompile(`([A-Za-z0-9_]+)='([^']*)'`)
	apkMinSDKRe           = regexp.MustCompile(`(?m)^(?:minSdkVersion|sdkVersion):'([^']+)'`)
	apkTargetSDKRe        = regexp.MustCompile(`(?m)^targetSdkVersion:'([^']+)'`)
	apkLabelRe            = regexp.MustCompile(`(?m)^application-label:'([^']*)'`)
	apkApplicationLabelRe = regexp.MustCompile(`(?m)^application:\s+label='([^']*)'`)
	apkLauncherRe         = regexp.MustCompile(`(?m)^launchable-activity:\s+name='([^']*)'`)
	apkNativeCodeRe       = regexp.MustCompile(`(?m)^native-code:\s+(.+)$`)
	apkQuotedTokenRe      = regexp.MustCompile(`'([^']+)'`)
	apkSignerSchemeRe     = regexp.MustCompile(`Verified using v(\d+(?:\.\d+)?) scheme \([^)]*\):\s*(true|false)`)
	apkSignerDNRe         = regexp.MustCompile(`(?m)^(?:Signer #\d+ certificate DN|V\d+(?:\.\d+)? Signer: certificate DN):\s*(.+)$`)
	apkSignerCertSHA256Re = regexp.MustCompile(`(?m)^(?:Signer #\d+ certificate SHA-256 digest|V\d+(?:\.\d+)? Signer: certificate SHA-256 digest):\s*([0-9A-Fa-f:]+)`)
	apkVersionCodeDumpRe  = regexp.MustCompile(`versionCode=(\d+)`)
	apkSHA256LineRe       = regexp.MustCompile(`^([0-9a-fA-F]{64})(?:\s+\*?\s*)(.+)$`)
)

// apkBadging is the parsed subset of `aapt2 dump badging` (and legacy `aapt`).
type apkBadging struct {
	Package          string
	Split            string // split marker from the package line, e.g. config.arm64_v8a; empty for the base APK
	VersionName      string
	VersionCode      string
	MinSDK           string
	TargetSDK        string
	Label            string
	LauncherActivity string
	ABIs             []string
}

// parseBadging extracts the delivery metadata the audit receipt needs. It accepts
// both aapt2 output (minSdkVersion:'30') and legacy aapt output (sdkVersion:'24').
// The label is read from the classic application-label line and falls back to the
// build-tools 37 `application: label='...'` form (the `feature-group: label=`
// line is not matched because the regex anchors on the application: prefix).
func parseBadging(out string) apkBadging {
	var b apkBadging
	if m := apkBadgingPackageRe.FindStringSubmatch(out); len(m) == 2 {
		for _, kv := range apkBadgingKVRe.FindAllStringSubmatch(m[1], -1) {
			switch kv[1] {
			case "name":
				b.Package = kv[2]
			case "split":
				b.Split = kv[2]
			case "versionCode":
				b.VersionCode = kv[2]
			case "versionName":
				b.VersionName = kv[2]
			}
		}
	}
	if m := apkMinSDKRe.FindStringSubmatch(out); len(m) == 2 {
		b.MinSDK = m[1]
	}
	if m := apkTargetSDKRe.FindStringSubmatch(out); len(m) == 2 {
		b.TargetSDK = m[1]
	}
	if m := apkLabelRe.FindStringSubmatch(out); len(m) == 2 {
		b.Label = m[1]
	}
	if b.Label == "" {
		if m := apkApplicationLabelRe.FindStringSubmatch(out); len(m) == 2 {
			b.Label = m[1]
		}
	}
	if m := apkLauncherRe.FindStringSubmatch(out); len(m) == 2 {
		b.LauncherActivity = m[1]
	}
	if m := apkNativeCodeRe.FindStringSubmatch(out); len(m) == 2 {
		for _, tok := range apkQuotedTokenRe.FindAllStringSubmatch(m[1], -1) {
			b.ABIs = append(b.ABIs, tok[1])
		}
		sort.Strings(b.ABIs)
	}
	return b
}

// apkSignerOutput is the parsed `apksigner verify --verbose --print-certs` result.
type apkSignerOutput struct {
	Verified   bool
	SchemeV2   bool
	SchemeV3   bool
	SchemeV31  bool
	CertSHA256 string
	CertDN     string
}

// parseApkSignerOutput parses apksigner's human-readable verification report.
func parseApkSignerOutput(out string) apkSignerOutput {
	s := apkSignerOutput{Verified: strings.Contains(out, "Verifies")}
	for _, m := range apkSignerSchemeRe.FindAllStringSubmatch(out, -1) {
		ok := m[2] == "true"
		switch m[1] {
		case "2":
			s.SchemeV2 = ok
		case "3":
			s.SchemeV3 = ok
		case "3.1":
			s.SchemeV31 = ok
		}
	}
	if m := apkSignerDNRe.FindStringSubmatch(out); len(m) == 2 {
		s.CertDN = strings.TrimSpace(m[1])
	}
	if m := apkSignerCertSHA256Re.FindStringSubmatch(out); len(m) == 2 {
		s.CertSHA256 = strings.ToLower(strings.ReplaceAll(m[1], ":", ""))
	}
	if strings.Contains(out, "DOES NOT VERIFY") || strings.Contains(out, "Verification failed") {
		s.Verified = false
	}
	return s
}

// apkToolchain resolves aapt2/apksigner/zipalign from Android SDK roots
// ($ANDROID_HOME then $ANDROID_SDK_ROOT, followed by the platform-default
// ~/Library/Android/sdk on macOS and ~/Android/Sdk on Linux — the same root
// order as internal/wireless/flclash_picker.go), newest build-tools version
// first, and falls back to PATH via the runner's LookPath.
type apkToolchain struct {
	runner      cli.CommandRunner
	getenv      func(string) string
	androidHome string
	buildTools  string
	AAPT2       string
	ApkSigner   string
	Zipalign    string
}

// apkSDKRoots returns candidate Android SDK roots in precedence order. All
// environment access goes through the injected getenv (production wires
// os.Getenv), so unit tests with an empty getenv stay hermetic and reach the
// runner's LookPath fallback with bare tool names.
func apkSDKRoots(getenv func(string) string) []string {
	var roots []string
	for _, key := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			roots = append(roots, v)
		}
	}
	if home := strings.TrimSpace(getenv("HOME")); home != "" {
		roots = append(roots,
			filepath.Join(home, "Library", "Android", "sdk"),
			filepath.Join(home, "Android", "Sdk"),
		)
	}
	return roots
}

func resolveApkToolchain(runner cli.CommandRunner, getenv func(string) string) *apkToolchain {
	if runner == nil {
		runner = cli.OSRunner{}
	}
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	tc := &apkToolchain{runner: runner, getenv: getenv}
	for _, root := range apkSDKRoots(getenv) {
		if bt := latestBuildToolsDir(filepath.Join(root, "build-tools")); bt != "" {
			tc.androidHome = root
			tc.buildTools = bt
			tc.AAPT2 = existingRegularFile(filepath.Join(bt, "aapt2"))
			tc.ApkSigner = existingRegularFile(filepath.Join(bt, "apksigner"))
			tc.Zipalign = existingRegularFile(filepath.Join(bt, "zipalign"))
			break
		}
	}
	tc.AAPT2 = tc.resolvePATH("aapt2", tc.AAPT2)
	tc.ApkSigner = tc.resolvePATH("apksigner", tc.ApkSigner)
	tc.Zipalign = tc.resolvePATH("zipalign", tc.Zipalign)
	return tc
}

func (tc *apkToolchain) resolvePATH(name, candidate string) string {
	if candidate != "" {
		return candidate
	}
	if p, err := tc.runner.LookPath(name); err == nil && strings.TrimSpace(p) != "" {
		return p
	}
	return ""
}

// statuses reports resolved tool paths for the Envelope payload.
func (tc *apkToolchain) statuses() []ApkToolStatus {
	mk := func(name, exe string) ApkToolStatus {
		st := ApkToolStatus{Name: name}
		if exe != "" {
			st.Path = exe
			st.Status = "available"
		} else {
			st.Status = "missing"
			st.Note = "Set ANDROID_HOME with build-tools or add the tool to PATH; related checks are skipped."
		}
		return st
	}
	return []ApkToolStatus{mk("aapt2", tc.AAPT2), mk("apksigner", tc.ApkSigner), mk("zipalign", tc.Zipalign)}
}

// run executes a build-tool with a bounded context. env is passed through
// RunWithEnv (used for JAVA_TOOL_OPTIONS around apksigner).
func (tc *apkToolchain) run(ctx context.Context, env []string, exe string, args ...string) (cli.CmdResult, error) {
	if exe == "" {
		return cli.CmdResult{ExitCode: 127, Stderr: "tool not resolved"}, cli.OfflineError("APK_TOOL_MISSING", "Required Android build-tool is not available.").
			WithRemediation("Install Android SDK build-tools or set ANDROID_HOME.")
	}
	cctx, cancel := context.WithTimeout(ctx, apkToolTimeout)
	defer cancel()
	if len(env) > 0 {
		return tc.runner.RunWithEnv(cctx, env, exe, args...)
	}
	return tc.runner.Run(cctx, exe, args...)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func existingRegularFile(p string) string {
	info, err := os.Stat(p)
	if err != nil || info.IsDir() {
		return ""
	}
	return p
}

// latestBuildToolsDir returns the highest semantic-version build-tools directory
// (e.g. .../build-tools/37.0.0) or "" when none is present.
func latestBuildToolsDir(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	type candidate struct {
		path string
		ver  [3]int
	}
	var cands []candidate
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		parts := strings.Split(e.Name(), ".")
		if len(parts) != 3 {
			continue
		}
		var ver [3]int
		ok := true
		for i, p := range parts {
			n, err := strconv.Atoi(p)
			if err != nil || n < 0 {
				ok = false
				break
			}
			ver[i] = n
		}
		if ok {
			cands = append(cands, candidate{path: filepath.Join(dir, e.Name()), ver: ver})
		}
	}
	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool {
		for k := 0; k < 3; k++ {
			if cands[i].ver[k] != cands[j].ver[k] {
				return cands[i].ver[k] < cands[j].ver[k]
			}
		}
		return false
	})
	return cands[len(cands)-1].path
}

// hashFileSHA256 streams a whole file and returns size plus lowercase SHA-256.
func hashFileSHA256(filename string) (int64, string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return 0, "", err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return 0, "", err
	}
	return info.Size(), hex.EncodeToString(h.Sum(nil)), nil
}

func isLibSo(name string) bool {
	name = normalizeZipMember(name)
	return strings.HasPrefix(name, "lib/") && strings.HasSuffix(name, ".so")
}

func zipMethodName(method uint16) string {
	switch method {
	case zip.Store:
		return "store"
	case zip.Deflate:
		return "deflate"
	default:
		return strconv.Itoa(int(method))
	}
}

// entryMatchesPrefix applies boundary-aware prefix matching: prefix "lib" matches
// "lib/arm64-v8a/x.so" but not "library/x". An empty prefix list matches all.
// Entry names are normalized first so "./lib/x.so" (created by `zip -r .`) matches.
func entryMatchesPrefix(name string, prefixes []string) bool {
	if len(prefixes) == 0 {
		return true
	}
	name = normalizeZipMember(name)
	for _, raw := range prefixes {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		base := strings.TrimSuffix(p, "/")
		if name == base || strings.HasPrefix(name, base+"/") {
			return true
		}
	}
	return false
}

func normalizeZipMember(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.TrimPrefix(name, "/")
	name = path.Clean(name)
	if name == "." {
		return ""
	}
	return strings.TrimPrefix(name, "./")
}

// inspectELFBytes checks every PT_LOAD segment's p_align against the 16 KiB rule.
// It returns aligned=false (without error) for a parseable ELF that violates it.
func inspectELFBytes(raw []byte) (bool, error) {
	ef, err := elf.NewFile(bytes.NewReader(raw))
	if err != nil {
		return false, err
	}
	defer ef.Close()
	hasLoad := false
	for _, prog := range ef.Progs {
		if prog.Type != elf.PT_LOAD {
			continue
		}
		hasLoad = true
		if prog.Align < uint64(apkELFRequiredAlign) || prog.Align&(prog.Align-1) != 0 || prog.Off%uint64(apkELFRequiredAlign) != prog.Vaddr%uint64(apkELFRequiredAlign) {
			return false, nil
		}
	}
	if !hasLoad {
		return false, fmt.Errorf("ELF has no PT_LOAD segments")
	}
	return true, nil
}

// zipScan is the single-pass result of scanning an APK or delivery ZIP.
type zipScan struct {
	kind            string // apk | zip
	integrity       ZipIntegrityResult
	entries         []ZipEntryHash
	elf             ElfAlignResult
	hasPackagesJSON bool
	hasSHA256SUMS   bool
	packagesJSON    []byte
	sha256sums      []byte
}

// scanZipArchive verifies every entry's CRC (by reading it fully), hashes entries
// when includeHashes is set, and checks lib/*.so PT_LOAD alignment.
func scanZipArchive(filename string, includeHashes bool) (*zipScan, error) {
	zr, err := zip.OpenReader(filename)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	scan := &zipScan{
		kind: "zip",
		elf:  ElfAlignResult{Status: "ok", RequiredAlign: apkELFRequiredAlign},
	}
	var integrityProblems []string
	var uncompressed int64

	for _, f := range zr.File {
		// Normalize once so "./packages.json" and "./lib/x.so" (archives built
		// with `zip -r bundle.zip .`) resolve to the same members as bare names.
		name := normalizeZipMember(f.Name)
		switch name {
		case "AndroidManifest.xml":
			scan.kind = "apk"
		case "packages.json":
			scan.hasPackagesJSON = true
		case "SHA256SUMS":
			scan.hasSHA256SUMS = true
		}

		rc, openErr := f.Open()
		if openErr != nil {
			integrityProblems = append(integrityProblems, fmt.Sprintf("%s (open: %v)", f.Name, openErr))
			continue
		}

		var entryHash string
		var readErr error
		if isLibSo(name) {
			raw, rerr := io.ReadAll(rc)
			_ = rc.Close()
			if rerr != nil {
				readErr = rerr
			} else {
				sum := sha256.Sum256(raw)
				entryHash = hex.EncodeToString(sum[:])
				scan.elf.SoCount++
				aligned, elfErr := inspectELFBytes(raw)
				switch {
				case elfErr != nil:
					scan.elf.Unreadable = append(scan.elf.Unreadable, name)
				case !aligned:
					scan.elf.Unaligned = append(scan.elf.Unaligned, name)
				default:
					scan.elf.AlignedCount++
				}
			}
		} else if includeHashes {
			h := sha256.New()
			_, readErr = io.Copy(h, rc)
			_ = rc.Close()
			if readErr == nil {
				entryHash = hex.EncodeToString(h.Sum(nil))
			}
		} else {
			_, readErr = io.Copy(io.Discard, rc)
			_ = rc.Close()
		}

		if readErr != nil {
			integrityProblems = append(integrityProblems, fmt.Sprintf("%s (read: %v)", f.Name, readErr))
			continue
		}
		uncompressed += int64(f.UncompressedSize64)
		if includeHashes && name != "" {
			scan.entries = append(scan.entries, ZipEntryHash{
				Name:   name,
				Bytes:  int64(f.UncompressedSize64),
				SHA256: entryHash,
				Method: zipMethodName(f.Method),
			})
		}

		// Capture manifest payloads for reconciliation (small text files).
		switch name {
		case "packages.json", "SHA256SUMS":
			if rc2, openErr := f.Open(); openErr == nil {
				raw, readErr := io.ReadAll(rc2)
				_ = rc2.Close()
				if readErr == nil {
					if name == "packages.json" {
						scan.packagesJSON = raw
					} else {
						scan.sha256sums = raw
					}
				}
			}
		}
	}

	sort.Slice(scan.entries, func(i, j int) bool { return scan.entries[i].Name < scan.entries[j].Name })

	scan.integrity = ZipIntegrityResult{Entries: len(zr.File), UncompressedBytes: uncompressed}
	if len(integrityProblems) > 0 {
		scan.integrity.Status = "fail"
		scan.integrity.Error = strings.Join(firstStrings(integrityProblems, 5), "; ")
	} else {
		scan.integrity.Status = "ok"
	}

	switch {
	case scan.elf.SoCount == 0:
		scan.elf.Status = "ok"
	case len(scan.elf.Unaligned) > 0 || len(scan.elf.Unreadable) > 0:
		scan.elf.Status = "fail"
	default:
		scan.elf.Status = "ok"
	}
	return scan, nil
}

func firstStrings(in []string, n int) []string {
	if len(in) <= n {
		return in
	}
	return in[:n]
}

// hashZipEntriesUnderPrefix returns name->hash for entries matching prefixes and
// the total entry count of the archive.
func hashZipEntriesUnderPrefix(filename string, prefixes []string) (map[string]ZipEntryHash, int, error) {
	zr, err := zip.OpenReader(filename)
	if err != nil {
		return nil, 0, err
	}
	defer zr.Close()
	out := make(map[string]ZipEntryHash)
	for _, f := range zr.File {
		name := normalizeZipMember(f.Name)
		if name == "" || !entryMatchesPrefix(f.Name, prefixes) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, len(zr.File), err
		}
		h := sha256.New()
		if _, err := io.Copy(h, rc); err != nil {
			_ = rc.Close()
			return nil, len(zr.File), err
		}
		_ = rc.Close()
		out[name] = ZipEntryHash{
			Name:   name,
			Bytes:  int64(f.UncompressedSize64),
			SHA256: hex.EncodeToString(h.Sum(nil)),
			Method: zipMethodName(f.Method),
		}
	}
	return out, len(zr.File), nil
}

// packagesManifest is the packages.json shape written by the delivery freeze step
// (planned for a later round): {"packages":[{"package":"...","file":"app.apk","sha256":"..."}]}.
type packagesManifest struct {
	Packages []struct {
		Package string `json:"package"`
		File    string `json:"file"`
		Path    string `json:"path"`
		Name    string `json:"name"`
		SHA256  string `json:"sha256"`
	} `json:"packages"`
}

// reconcilePackagesJSON checks every declared member digest against the archive.
func reconcilePackagesJSON(raw []byte, hashes map[string]ZipEntryHash) *ManifestReconcile {
	rec := &ManifestReconcile{Path: "packages.json", Status: "ok"}
	var manifest packagesManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		rec.Status = "invalid"
		rec.Error = err.Error()
		return rec
	}
	rec.Declared = len(manifest.Packages)
	seenPackages := make(map[string]struct{}, len(manifest.Packages))
	for _, e := range manifest.Packages {
		if pkg := strings.TrimSpace(e.Package); pkg != "" {
			if _, ok := seenPackages[pkg]; !ok {
				seenPackages[pkg] = struct{}{}
				rec.PackageIDs = append(rec.PackageIDs, pkg)
			}
		}
		member := normalizeZipMember(firstNonEmpty(e.File, e.Path, e.Name))
		if member == "" {
			rec.Mismatches = append(rec.Mismatches, "entry without file/path")
			continue
		}
		got, ok := hashes[member]
		if !ok {
			rec.Mismatches = append(rec.Mismatches, member+": member missing from archive")
			continue
		}
		if want := strings.ToLower(strings.TrimSpace(e.SHA256)); want != "" && want != got.SHA256 {
			rec.Mismatches = append(rec.Mismatches, member+": sha256 mismatch")
			continue
		}
		rec.Matched++
	}
	if len(rec.Mismatches) > 0 {
		rec.Status = "mismatch"
	}
	return rec
}

// reconcileChecksumsFile parses a SHA256SUMS-style manifest and verifies members.
func reconcileChecksumsFile(raw []byte, manifestName string, hashes map[string]ZipEntryHash) *ManifestReconcile {
	rec := &ManifestReconcile{Path: manifestName, Status: "ok"}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rec.Declared++
		m := apkSHA256LineRe.FindStringSubmatch(line)
		if m == nil {
			rec.Mismatches = append(rec.Mismatches, "unparsable line: "+truncateForReport(line, 80))
			continue
		}
		member := normalizeZipMember(m[2])
		got, ok := hashes[member]
		if !ok {
			rec.Mismatches = append(rec.Mismatches, member+": member missing from archive")
			continue
		}
		if !strings.EqualFold(m[1], got.SHA256) {
			rec.Mismatches = append(rec.Mismatches, member+": sha256 mismatch")
			continue
		}
		rec.Matched++
	}
	if len(rec.Mismatches) > 0 {
		rec.Status = "mismatch"
	}
	return rec
}

func truncateForReport(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
