package app

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/xml"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// APKInfo is the host-side metadata extracted from a local APK file.
type APKInfo struct {
	Path           string   `json:"path"`
	SizeBytes      int64    `json:"size_bytes"`
	Package        string   `json:"package,omitempty"`
	VersionName    string   `json:"version_name,omitempty"`
	VersionCode    int64    `json:"version_code,omitempty"`
	LaunchActivity string   `json:"launch_activity,omitempty"`
	Tool           string   `json:"tool,omitempty"` // aapt2 | apkanalyzer | zip-manifest
	Warnings       []string `json:"warnings,omitempty"`
}

var (
	aapt2PackageRe = regexp.MustCompile(`package:\s*name='([^']+)'\s+versionCode='([^']*)'\s+versionName='([^']*)'`)
	aapt2LaunchRe  = regexp.MustCompile(`launchable-activity:\s*name='([^']+)'`)
	apkSummaryLine = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)+)\s+(\d+)\s+(\S+)\s*$`)
	manifestPkgRe  = regexp.MustCompile(`package="([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)+)"`)
	manifestVNRe   = regexp.MustCompile(`android:versionName="([^"]+)"`)
	manifestVCCRe  = regexp.MustCompile(`android:versionCode="(\d+)"`)
	versionLikeRe  = regexp.MustCompile(`^[vV]?\d+(?:\.\d+){0,3}(?:[-_+][A-Za-z0-9.]+)?$`)
)

// InspectAPK validates a local APK and extracts package/version metadata.
// It prefers aapt2, then apkanalyzer, then a zip + AndroidManifest string-pool
// best effort. A structurally valid zip whose binary manifest cannot be parsed
// yields an APKInfo with a warning instead of failing (the device verifies the
// real package during install).
func InspectAPK(ctx context.Context, runner cli.CommandRunner, apkPath string) (APKInfo, error) {
	info := APKInfo{Path: apkPath, Warnings: []string{}}
	st, err := os.Stat(apkPath)
	if err != nil {
		return info, cli.ValidationError("LOCAL_APK_UNREADABLE", "Cannot read APK file: "+apkPath).WithCause(err)
	}
	if !st.Mode().IsRegular() {
		return info, cli.ValidationError("LOCAL_APK_UNREADABLE", "APK path is not a regular file: "+apkPath).
			WithRemediation("`app install` accepts one regular .apk; for a directory of APKs, split APKs, .apks/.xapk bundles, 16 KB ELF pre-checks, or downgrade (-d), use `spacepro offline sideload <apk-or-dir...> [--allow-downgrade] [--grant-permissions]`.")
	}
	info.SizeBytes = st.Size()

	// 1) aapt2 dump badging (richest metadata, includes launch activity).
	if _, lookErr := runner.LookPath("aapt2"); lookErr == nil {
		res, runErr := runner.Run(ctx, "aapt2", "dump", "badging", apkPath)
		if runErr == nil || res.ExitCode == 0 {
			if parsed, ok := ParseAAPT2Badging(res.Stdout); ok {
				parsed.Path = apkPath
				parsed.SizeBytes = info.SizeBytes
				parsed.Tool = "aapt2"
				parsed.Warnings = info.Warnings
				return parsed, nil
			}
		}
		info.Warnings = append(info.Warnings, "aapt2 produced no parseable badging output; trying next inspector")
	}

	// 2) apkanalyzer apk summary (Android SDK cmdline tool / Homebrew wrapper).
	if _, lookErr := runner.LookPath("apkanalyzer"); lookErr == nil {
		res, runErr := runner.Run(ctx, "apkanalyzer", "apk", "summary", apkPath)
		if runErr == nil || res.ExitCode == 0 {
			if pkg, vn, vc, ok := ParseAPKAnalyzerSummary(res.Stdout); ok {
				info.Package = pkg
				info.VersionName = vn
				info.VersionCode = vc
				info.Tool = "apkanalyzer"
				return info, nil
			}
		}
		info.Warnings = append(info.Warnings, "apkanalyzer produced no parseable summary; falling back to zip manifest")
	}

	// 3) Zip + AndroidManifest.xml best effort.
	zipInfo, zipErr := inspectAPKZip(apkPath)
	if zipErr != nil {
		return info, zipErr
	}
	info.Package = zipInfo.Package
	info.VersionName = zipInfo.VersionName
	info.VersionCode = zipInfo.VersionCode
	info.LaunchActivity = zipInfo.LaunchActivity
	info.Tool = "zip-manifest"
	if info.Package == "" {
		info.Warnings = append(info.Warnings,
			"Could not read package/version from the binary AndroidManifest; install will proceed and the headset will report the result. Install Android build-tools (aapt2) or apkanalyzer for pre-install version comparison.")
	}
	return info, nil
}

// ParseAAPT2Badging parses `aapt2 dump badging` stdout.
func ParseAAPT2Badging(out string) (APKInfo, bool) {
	info := APKInfo{Warnings: []string{}}
	m := aapt2PackageRe.FindStringSubmatch(out)
	if m == nil {
		return info, false
	}
	info.Package = m[1]
	info.VersionCode, _ = strconv.ParseInt(m[2], 10, 64)
	info.VersionName = m[3]
	if lm := aapt2LaunchRe.FindStringSubmatch(out); lm != nil {
		info.LaunchActivity = lm[1]
	}
	return info, true
}

// ParseAPKAnalyzerSummary parses `apkanalyzer apk summary` TSV output:
// `<applicationId>\t<versionCode>\t<versionName>`.
func ParseAPKAnalyzerSummary(out string) (pkg, versionName string, versionCode int64, ok bool) {
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "Verb ") || strings.Contains(line, "Usage:") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 3 {
			if m := apkSummaryLine.FindStringSubmatch(line); m != nil {
				pkg, versionName = m[1], m[3]
				versionCode, _ = strconv.ParseInt(m[2], 10, 64)
				return pkg, versionName, versionCode, true
			}
			continue
		}
		p := strings.TrimSpace(fields[0])
		vc, _ := strconv.ParseInt(strings.TrimSpace(fields[1]), 10, 64)
		vn := strings.TrimSpace(fields[2])
		if packageNameRe.MatchString(p) && vn != "" {
			return p, vn, vc, true
		}
	}
	return "", "", 0, false
}

// inspectAPKZip reads AndroidManifest.xml from the APK zip and extracts
// package/version from either plain-text XML (test fixtures / some tooling) or
// the binary AXML string pool.
func inspectAPKZip(apkPath string) (APKInfo, error) {
	info := APKInfo{Warnings: []string{}}
	zr, err := zip.OpenReader(apkPath)
	if err != nil {
		return info, cli.ValidationError("APK_INVALID", "File is not a readable APK/ZIP archive: "+apkPath).WithCause(err)
	}
	defer zr.Close()

	var manifest *zip.File
	for _, f := range zr.File {
		if f.Name == "AndroidManifest.xml" {
			manifest = f
			break
		}
	}
	if manifest == nil {
		info.Warnings = append(info.Warnings, "APK zip has no AndroidManifest.xml entry")
		return info, nil
	}
	rc, err := manifest.Open()
	if err != nil {
		return info, cli.RuntimeError("APK_MANIFEST_READ_FAILED", "Cannot open AndroidManifest.xml in APK.", err)
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return info, cli.RuntimeError("APK_MANIFEST_READ_FAILED", "Cannot read AndroidManifest.xml in APK.", err)
	}

	if len(bytes.TrimLeft(data, " \t\r\n")) > 0 && data[0] == '<' {
		info.Package, info.VersionName, info.VersionCode = ParseManifestText(data)
		return info, nil
	}

	strings := ExtractAXMLStrings(data)
	info.Package, info.VersionName = IdentifyManifestStrings(strings)
	info.VersionCode = 0
	return info, nil
}

// ParseManifestText extracts package/version from a plain-text AndroidManifest.xml.
func ParseManifestText(data []byte) (pkg, versionName string, versionCode int64) {
	var mf struct {
		Package     string `xml:"package,attr"`
		VersionCode string `xml:"http://schemas.android.com/apk/res/android versionCode,attr"`
		VersionName string `xml:"http://schemas.android.com/apk/res/android versionName,attr"`
	}
	if err := xml.Unmarshal(data, &mf); err == nil {
		pkg = mf.Package
		versionName = mf.VersionName
		versionCode, _ = strconv.ParseInt(mf.VersionCode, 10, 64)
	}
	// Regex fallback for manifests where namespace handling differs.
	if pkg == "" {
		if m := manifestPkgRe.FindSubmatch(data); m != nil {
			pkg = string(m[1])
		}
	}
	if versionName == "" {
		if m := manifestVNRe.FindSubmatch(data); m != nil {
			versionName = string(m[1])
		}
	}
	if versionCode == 0 {
		if m := manifestVCCRe.FindSubmatch(data); m != nil {
			versionCode, _ = strconv.ParseInt(string(m[1]), 10, 64)
		}
	}
	return pkg, versionName, versionCode
}

// ExtractAXMLStrings extracts the string pool entries from a binary
// AndroidManifest.xml (AXML). It is deliberately bounds-checked and returns
// whatever strings can be recovered from malformed input.
func ExtractAXMLStrings(data []byte) []string {
	if len(data) < 8 || binary.LittleEndian.Uint16(data[0:2]) != 0x0003 {
		return nil
	}
	// The string pool is the first chunk after the 8-byte XML header.
	off := 8
	if off+28 > len(data) {
		return nil
	}
	chunkType := binary.LittleEndian.Uint16(data[off : off+2])
	if chunkType != 0x0001 { // RES_STRING_POOL_TYPE
		return nil
	}
	chunkSize := int(binary.LittleEndian.Uint32(data[off+4 : off+8]))
	stringCount := int(binary.LittleEndian.Uint32(data[off+8 : off+12]))
	flags := binary.LittleEndian.Uint32(data[off+16 : off+20])
	stringsStart := int(binary.LittleEndian.Uint32(data[off+20 : off+24]))
	utf8 := flags&(1<<8) != 0

	if chunkSize <= 0 || off+chunkSize > len(data) || stringCount < 0 || stringCount > 1_000_000 {
		return nil
	}
	offsetsBase := off + 28 // headerSize for string pool is 28
	dataBase := off + stringsStart
	if dataBase > len(data) {
		return nil
	}

	out := make([]string, 0, min(stringCount, 4096))
	for i := 0; i < stringCount; i++ {
		offPos := offsetsBase + i*4
		if offPos+4 > len(data) {
			break
		}
		strOff := int(binary.LittleEndian.Uint32(data[offPos : offPos+4]))
		p := dataBase + strOff
		if p >= len(data) {
			continue
		}
		if utf8 {
			s, n, ok := readUTF8PoolString(data, p)
			if !ok {
				continue
			}
			_ = n
			out = append(out, s)
		} else {
			s, ok := readUTF16PoolString(data, p)
			if !ok {
				continue
			}
			out = append(out, s)
		}
	}
	return out
}

// readUTF8PoolString reads one UTF-8 string-pool entry (two length prefixes:
// UTF-16 unit count and UTF-8 byte count, each with the AXML high-bit
// continuation encoding).
func readUTF8PoolString(data []byte, p int) (string, int, bool) {
	_, n1, ok := readPoolLen(data, p)
	if !ok {
		return "", 0, false
	}
	p += n1
	byteLen, n2, ok := readPoolLen(data, p)
	if !ok {
		return "", 0, false
	}
	p += n2
	if p+byteLen > len(data) {
		return "", 0, false
	}
	s := string(data[p : p+byteLen])
	return s, n1 + n2 + byteLen + 1, true // +1 NUL terminator
}

// readUTF16PoolString reads one UTF-16LE string-pool entry.
func readUTF16PoolString(data []byte, p int) (string, bool) {
	units, n, ok := readPoolLen(data, p)
	if !ok {
		return "", false
	}
	p += n
	if p+units*2+2 > len(data) {
		return "", false
	}
	buf := make([]uint16, units)
	for i := 0; i < units; i++ {
		buf[i] = binary.LittleEndian.Uint16(data[p+i*2 : p+i*2+2])
	}
	return utf16ToString(buf), true
}

// readPoolLen decodes an AXML variable-length count prefix.
func readPoolLen(data []byte, p int) (int, int, bool) {
	if p >= len(data) {
		return 0, 0, false
	}
	first := data[p]
	if first&0x80 == 0 {
		return int(first), 1, true
	}
	if p+1 >= len(data) {
		return 0, 0, false
	}
	return (int(first&0x7f) << 8) | int(data[p+1]), 2, true
}

func utf16ToString(u []uint16) string {
	runes := make([]rune, 0, len(u))
	for i := 0; i < len(u); i++ {
		if u[i] >= 0xD800 && u[i] <= 0xDBFF && i+1 < len(u) && u[i+1] >= 0xDC00 && u[i+1] <= 0xDFFF {
			r := rune(0x10000) + (rune(u[i])-0xD800)*0x400 + (rune(u[i+1]) - 0xDC00)
			runes = append(runes, r)
			i++
		} else {
			runes = append(runes, rune(u[i]))
		}
	}
	return string(runes)
}

// IdentifyManifestStrings heuristically recovers package and versionName from
// binary AXML string-pool entries. The package is the shortest all-lowercase
// dotted id that is a prefix of another pool string (typically an Activity
// class); versionName is the first semver-like token.
func IdentifyManifestStrings(pool []string) (pkg, versionName string) {
	candidates := map[string]int{}
	for _, s := range pool {
		s = strings.TrimSpace(s)
		if packageNameRe.MatchString(s) && s == strings.ToLower(s) && strings.Count(s, ".") >= 1 && len(s) <= 64 {
			candidates[s]++
		}
	}
	best := ""
	bestScore := -1
	for cand := range candidates {
		score := len(cand) // prefer shorter ids on ties
		for _, s := range pool {
			if strings.HasPrefix(s, cand+".") && s != cand {
				score += 10
				if strings.ContainsAny(strings.TrimPrefix(s, cand+"."), "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
					score += 5
				}
			}
		}
		if score > bestScore {
			bestScore = score
			best = cand
		}
	}
	pkg = best
	for _, s := range pool {
		t := strings.TrimSpace(s)
		if versionLikeRe.MatchString(t) && (strings.Contains(t, ".") || strings.HasPrefix(t, "V") || strings.HasPrefix(t, "v")) {
			// Skip obvious SDK/build integers that happen to look numeric.
			if len(t) >= 3 {
				versionName = t
				break
			}
		}
	}
	return pkg, versionName
}

// CompareVersions builds the local-vs-installed version difference.
func CompareVersions(local APKInfo, installed PackageDetail) VersionDiff {
	diff := VersionDiff{
		LocalVersionName: local.VersionName,
		LocalVersionCode: local.VersionCode,
	}
	if !installed.Installed || installed.Name == "" {
		diff.Relation = "install"
		diff.Note = "Package is not installed on the device; this is a fresh install."
		return diff
	}
	diff.InstalledVersionName = installed.VersionName
	diff.InstalledVersionCode = installed.VersionCode

	switch {
	case local.VersionCode > 0 && installed.VersionCode > 0:
		switch {
		case local.VersionCode > installed.VersionCode:
			diff.Relation = "upgrade"
		case local.VersionCode < installed.VersionCode:
			diff.Relation = "downgrade"
			diff.Note = "Local versionCode is lower than the installed one; `adb install -r` rejects the downgrade unless -d is used. `app install` has no --allow-downgrade flag; use `spacepro offline sideload <apk> --allow-downgrade` (passes -d)."
		default:
			diff.Relation = "same"
		}
	case local.VersionName != "" && installed.VersionName != "":
		cmp := compareVersionNames(local.VersionName, installed.VersionName)
		switch {
		case cmp > 0:
			diff.Relation = "upgrade"
		case cmp < 0:
			diff.Relation = "downgrade"
		default:
			diff.Relation = "same"
		}
	default:
		diff.Relation = "unknown"
		diff.Note = "Version metadata is incomplete on one side; compare manually."
	}
	return diff
}

// VersionDiff describes the version comparison before an install.
type VersionDiff struct {
	LocalVersionName     string `json:"local_version_name,omitempty"`
	LocalVersionCode     int64  `json:"local_version_code,omitempty"`
	InstalledVersionName string `json:"installed_version_name,omitempty"`
	InstalledVersionCode int64  `json:"installed_version_code,omitempty"`
	Relation             string `json:"relation"` // install | upgrade | downgrade | same | unknown
	Note                 string `json:"note,omitempty"`
}

// compareVersionNames does a best-effort numeric segment comparison of
// version strings (ignoring leading v/V and non-numeric suffixes).
func compareVersionNames(a, b string) int {
	pa := versionSegments(a)
	pb := versionSegments(b)
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func versionSegments(v string) []int {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "V"), "v")
	// Cut at the first non-version separator after the numeric core.
	if i := strings.IndexAny(v, "-_+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, _ := strconv.Atoi(strings.TrimSpace(p))
		out = append(out, n)
	}
	return out
}
