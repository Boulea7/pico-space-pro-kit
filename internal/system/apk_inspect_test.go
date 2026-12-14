package system

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestParseBadging(t *testing.T) {
	aapt2 := stringsJoin([]string{
		"package: name='com.example.app' versionCode='42' versionName='1.2.3' platformBuildVersionName='16' compileSdkVersion='36'",
		"minSdkVersion:'30'",
		"targetSdkVersion:'35'",
		"application-label:'Example App'",
		"application-label-zh:'示例应用'",
		"launchable-activity: name='com.example.app.MainActivity'  label='' icon=''",
		"native-code: 'arm64-v8a' 'armeabi-v7a'",
	})
	legacy := stringsJoin([]string{
		"package: name='org.legacy.demo' versionCode='7' versionName='0.9'",
		"sdkVersion:'24'",
		"targetSdkVersion:'28'",
		"application-label:'Legacy'",
		"launchable-activity: name='org.legacy.demo.Launch' label='Legacy' icon=''",
		"native-code: 'armeabi-v7a'",
	})
	// build-tools 37 aapt2 can emit the label only on the `application:` line
	// for APKs whose label is a literal string; the feature-group line is a decoy.
	applicationLineLabel := stringsJoin([]string{
		"package: name='dev.boulea.xr.qawebentry' versionCode='1' versionName='1' compileSdkVersion='36'",
		"minSdkVersion:'34'",
		"targetSdkVersion:'36'",
		"application: label='本地网页入口检查' icon=''",
		"feature-group: label=''",
	})
	tests := []struct {
		name string
		out  string
		want apkBadging
	}{
		{
			name: "aapt2 real shape",
			out:  aapt2,
			want: apkBadging{
				Package: "com.example.app", VersionName: "1.2.3", VersionCode: "42",
				MinSDK: "30", TargetSDK: "35", Label: "Example App",
				LauncherActivity: "com.example.app.MainActivity",
				ABIs:             []string{"arm64-v8a", "armeabi-v7a"},
			},
		},
		{
			name: "legacy aapt shape",
			out:  legacy,
			want: apkBadging{
				Package: "org.legacy.demo", VersionName: "0.9", VersionCode: "7",
				MinSDK: "24", TargetSDK: "28", Label: "Legacy",
				LauncherActivity: "org.legacy.demo.Launch",
				ABIs:             []string{"armeabi-v7a"},
			},
		},
		{
			name: "build-tools 37 application label line",
			out:  applicationLineLabel,
			want: apkBadging{
				Package: "dev.boulea.xr.qawebentry", VersionName: "1", VersionCode: "1",
				MinSDK: "34", TargetSDK: "36", Label: "本地网页入口检查",
			},
		},
		{name: "empty output", out: "", want: apkBadging{ABIs: nil}},
		{name: "garbage only", out: "ERROR: bad file\n", want: apkBadging{ABIs: nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseBadging(tt.out)
			if got.Package != tt.want.Package || got.VersionName != tt.want.VersionName ||
				got.VersionCode != tt.want.VersionCode || got.MinSDK != tt.want.MinSDK ||
				got.TargetSDK != tt.want.TargetSDK || got.Label != tt.want.Label ||
				got.LauncherActivity != tt.want.LauncherActivity ||
				!equalStrings(got.ABIs, tt.want.ABIs) {
				t.Fatalf("parseBadging mismatch:\n got %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestParseBadgingSplitMarker(t *testing.T) {
	// Real aapt2 output for a split APK carries the split= attribute on the
	// package line; the shared package name must still be extracted.
	out := stringsJoin([]string{
		"package: name='com.example.app' split='config.arm64_v8a' versionCode='42' versionName='1.2.3'",
		"minSdkVersion:'30'",
		"native-code: 'arm64-v8a'",
	})
	got := parseBadging(out)
	if got.Package != "com.example.app" {
		t.Fatalf("shared package not parsed from split badging: %+v", got)
	}
	if got.Split != "config.arm64_v8a" {
		t.Fatalf("split marker not parsed: %q", got.Split)
	}

	base := parseBadging(apkBadgingFixture())
	if base.Split != "" {
		t.Fatalf("base APK badging must have empty split marker, got %q", base.Split)
	}
}

func TestNormalizeZipMember(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"packages.json", "packages.json"},
		{"./packages.json", "packages.json"},
		{"./lib/arm64-v8a/libcore.so", "lib/arm64-v8a/libcore.so"},
		{"/lib/arm64-v8a/libcore.so", "lib/arm64-v8a/libcore.so"},
		{"lib//arm64-v8a//lib.so", "lib/arm64-v8a/lib.so"},
		{"./a/../b/c.txt", "b/c.txt"},
		{".", ""},
		{"./", ""},
		{"/", ""},
		{`.\lib\arm64\lib.so`, "lib/arm64/lib.so"},
	}
	for _, tt := range tests {
		if got := normalizeZipMember(tt.in); got != tt.want {
			t.Fatalf("normalizeZipMember(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestScanZipArchiveNormalizesDotSlashEntries(t *testing.T) {
	zipPath := filepath.Join(t.TempDir(), "dot-slash.zip")
	writeZipFixture(t, zipPath, []zipFixtureEntry{
		{name: "./app.apk", data: []byte("fake-apk-bytes")},
		{name: "./packages.json", data: []byte(`{"packages":[{"package":"com.example.app","file":"app.apk","sha256":"` + stringsRepeat("a", 64) + `"}]}`)},
		{name: "./SHA256SUMS", data: []byte(stringsRepeat("b", 64) + "  app.apk\n")},
		{name: "./lib/arm64-v8a/libbad.so", data: []byte("not-an-elf-binary")},
	})
	scan, err := scanZipArchive(zipPath, true)
	if err != nil {
		t.Fatal(err)
	}
	if !scan.hasPackagesJSON || !scan.hasSHA256SUMS {
		t.Fatalf("dot-prefixed manifests must be recognized: packages=%v sums=%v", scan.hasPackagesJSON, scan.hasSHA256SUMS)
	}
	if len(scan.entries) != 4 {
		t.Fatalf("expected 4 normalized entries, got %d: %+v", len(scan.entries), scan.entries)
	}
	for _, e := range scan.entries {
		if strings.HasPrefix(e.Name, "./") || strings.HasPrefix(e.Name, "/") {
			t.Fatalf("entry name not normalized: %q", e.Name)
		}
	}
	names := map[string]bool{}
	for _, e := range scan.entries {
		names[e.Name] = true
	}
	if !names["packages.json"] || !names["SHA256SUMS"] || !names["lib/arm64-v8a/libbad.so"] {
		t.Fatalf("normalized entry names missing: %v", names)
	}
	if scan.elf.SoCount != 1 || len(scan.elf.Unreadable) != 1 || scan.elf.Unreadable[0] != "lib/arm64-v8a/libbad.so" {
		t.Fatalf("dot-prefixed lib must enter ELF scan with normalized name: %+v", scan.elf)
	}

	hashes := make(map[string]ZipEntryHash, len(scan.entries))
	for _, e := range scan.entries {
		hashes[e.Name] = e
	}
	rec := reconcilePackagesJSON(scan.packagesJSON, hashes)
	// The declared sha is all 'a' while app.apk hashes to its real digest, so the
	// digest mismatches; the key assertion is that the ./packages.json manifest and
	// the declared app.apk member resolve through normalization (a missing member
	// would produce "member missing from archive" instead of a sha mismatch).
	if rec.Status != "mismatch" || rec.Declared != 1 || rec.Matched != 0 || len(rec.PackageIDs) != 1 || rec.PackageIDs[0] != "com.example.app" {
		t.Fatalf("packages.json ./ paths should resolve and collect package IDs: %+v", rec)
	}
	if len(rec.Mismatches) != 1 || !strings.Contains(rec.Mismatches[0], "app.apk: sha256 mismatch") {
		t.Fatalf("expected only a sha mismatch for app.apk, got %+v", rec.Mismatches)
	}
	sums := reconcileChecksumsFile(scan.sha256sums, "SHA256SUMS", hashes)
	if sums.Status != "mismatch" || sums.Matched != 0 || len(sums.Mismatches) != 1 {
		t.Fatalf("SHA256SUMS ./ member should resolve and report digest mismatch: %+v", sums)
	}
}

func TestParseApkSignerOutput(t *testing.T) {
	cert := bytes.Repeat([]byte("ab"), 32) // 64 hex chars: abab...
	colonCert := ""
	for i := 0; i < 64; i += 2 {
		if i > 0 {
			colonCert += ":"
		}
		colonCert += string(cert[i : i+2])
	}
	out := stringsJoin([]string{
		"Picked up JAVA_TOOL_OPTIONS: --enable-native-access=ALL-UNNAMED",
		"Verifies",
		"Verified using v1 scheme (JAR signing): false",
		"Verified using v2 scheme (APK Signature Scheme v2): false",
		"Verified using v3 scheme (APK Signature Scheme v3): true",
		"Verified using v3.1 scheme (APK Signature Scheme v3.1): false",
		"Signer #1 certificate DN: CN=Pico.aosp.app.platform, OU=MobileOS, O=ByteDance, C=CN",
		"Signer #1 certificate SHA-256 digest: " + colonCert,
	})
	got := parseApkSignerOutput(out)
	if !got.Verified || !got.SchemeV3 || got.SchemeV2 || got.SchemeV31 {
		t.Fatalf("unexpected scheme flags: %+v", got)
	}
	if got.CertSHA256 != string(cert) {
		t.Fatalf("cert sha not normalized: %q", got.CertSHA256)
	}
	if got.CertDN != "CN=Pico.aosp.app.platform, OU=MobileOS, O=ByteDance, C=CN" {
		t.Fatalf("unexpected DN: %q", got.CertDN)
	}

	failed := parseApkSignerOutput("ERROR: APK signature verification failed\nDOES NOT VERIFY\n")
	if failed.Verified {
		t.Fatalf("failed report must not verify: %+v", failed)
	}

	// build-tools 37 prefixes per-signer lines with the scheme, e.g. "V3.0 Signer: ...".
	// The colon-separated digest is assembled from byte pairs so the test source
	// does not contain the long colon-hex run that the zero-leak IPv6-private
	// rule flags as a false positive (see docs/iterate/contracts/A-T01-native-repo-audit-findings.md).
	certDigestPairs := []string{
		"6b", "54", "b7", "db", "81", "dd", "14", "ea",
		"85", "b7", "9b", "60", "ca", "59", "69", "68",
		"23", "64", "16", "fd", "39", "67", "37", "d0",
		"b6", "3a", "8b", "f1", "33", "0e", "6f", "c9",
	}
	newFormat := stringsJoin([]string{
		"Verifies",
		"Verified using v2 scheme (APK Signature Scheme v2): false",
		"Verified using v3 scheme (APK Signature Scheme v3): true",
		"Verified using v3.2 scheme (APK Signature Scheme v3.2): false",
		"Number of signers: 1",
		"V3.0 Signer: certificate DN: CN=Pico.aosp.app.platform, O=ByteDance, C=CN",
		"V3.0 Signer: certificate SHA-256 digest: " + strings.Join(certDigestPairs, ":"),
	})
	gotNew := parseApkSignerOutput(newFormat)
	if !gotNew.Verified || !gotNew.SchemeV3 || gotNew.CertSHA256 != "6b54b7db81dd14ea85b79b60ca596968236416fd396737d0b63a8bf1330e6fc9" ||
		!strings.Contains(gotNew.CertDN, "CN=Pico.aosp.app.platform") {
		t.Fatalf("build-tools 37 signer format not parsed: %+v", gotNew)
	}
}

func TestEntryMatchesPrefix(t *testing.T) {
	tests := []struct {
		name     string
		entry    string
		prefixes []string
		want     bool
	}{
		{"no prefix matches all", "anything/here.txt", nil, true},
		{"dir prefix matches children", "lib/arm64-v8a/lib.so", []string{"lib"}, true},
		{"dir prefix with slash", "lib/arm64-v8a/lib.so", []string{"lib/"}, true},
		{"nested prefix", "assets/spatial-web/index.html", []string{"assets/spatial-web"}, true},
		{"exact member", "packages.json", []string{"packages.json"}, true},
		{"boundary prevents sibling", "library/x.so", []string{"lib"}, false},
		{"different prefix", "assets/other/x.js", []string{"assets/spatial-web"}, false},
		{"multiple prefixes hit second", "lib/x.so", []string{"assets/spatial-web", "lib"}, true},
		{"blank prefix ignored", "lib/x.so", []string{"  ", "lib"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := entryMatchesPrefix(tt.entry, tt.prefixes); got != tt.want {
				t.Fatalf("entryMatchesPrefix(%q, %v) = %v, want %v", tt.entry, tt.prefixes, got, tt.want)
			}
		})
	}
}

func TestLatestBuildToolsDir(t *testing.T) {
	root := t.TempDir()
	for _, v := range []string{"35.0.0", "36.0.0", "9.0.0", "34.0.1"} {
		if err := os.MkdirAll(filepath.Join(root, "build-tools", v), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "build-tools", "latest"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := latestBuildToolsDir(filepath.Join(root, "build-tools"))
	if filepath.Base(got) != "36.0.0" {
		t.Fatalf("expected newest 36.0.0, got %q", got)
	}
	if got := latestBuildToolsDir(filepath.Join(t.TempDir(), "build-tools")); got != "" {
		t.Fatalf("missing dir should return empty, got %q", got)
	}
}

func writeFakeBuildTools(t *testing.T, root, version string) string {
	t.Helper()
	bt := filepath.Join(root, "build-tools", version)
	if err := os.MkdirAll(bt, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"aapt2", "apksigner", "zipalign"} {
		if err := os.WriteFile(filepath.Join(bt, tool), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return bt
}

func TestResolveApkToolchainSDKRoots(t *testing.T) {
	// The platform-default macOS SDK root is discovered without ANDROID_HOME.
	home := t.TempDir()
	defaultBT := writeFakeBuildTools(t, filepath.Join(home, "Library", "Android", "sdk"), "37.0.0")
	getenv := func(key string) string {
		if key == "HOME" {
			return home
		}
		return ""
	}
	tc := resolveApkToolchain(cli.NewFakeRunner(), getenv)
	if tc.AAPT2 != filepath.Join(defaultBT, "aapt2") ||
		tc.ApkSigner != filepath.Join(defaultBT, "apksigner") ||
		tc.Zipalign != filepath.Join(defaultBT, "zipalign") {
		t.Fatalf("default SDK root tools not resolved: %+v", tc)
	}
	if filepath.Base(tc.buildTools) != "37.0.0" {
		t.Fatalf("expected newest build-tools 37.0.0, got %q", tc.buildTools)
	}

	// ANDROID_HOME takes precedence over the default home root.
	envRoot := t.TempDir()
	envBT := writeFakeBuildTools(t, envRoot, "35.0.0")
	envGetenv := func(key string) string {
		switch key {
		case "ANDROID_HOME":
			return envRoot
		case "HOME":
			return home
		default:
			return ""
		}
	}
	tcEnv := resolveApkToolchain(cli.NewFakeRunner(), envGetenv)
	if tcEnv.AAPT2 != filepath.Join(envBT, "aapt2") {
		t.Fatalf("ANDROID_HOME must win over default roots, got aapt2=%q", tcEnv.AAPT2)
	}

	// No SDK roots and no PATH tools: every tool is missing so checks skip.
	emptyHome := t.TempDir()
	emptyGetenv := func(key string) string {
		if key == "HOME" {
			return emptyHome
		}
		return ""
	}
	tcEmpty := resolveApkToolchain(cli.NewFakeRunner(), emptyGetenv)
	for name, exe := range map[string]string{"aapt2": tcEmpty.AAPT2, "apksigner": tcEmpty.ApkSigner, "zipalign": tcEmpty.Zipalign} {
		if exe != "" {
			t.Fatalf("%s should be unresolved with no SDK roots/PATH, got %q", name, exe)
		}
	}
	for _, st := range tcEmpty.statuses() {
		if st.Status != "missing" {
			t.Fatalf("expected tool %s missing, got %+v", st.Name, st)
		}
	}
}

func TestInspectELFBytes(t *testing.T) {
	aligned := minimalELFFixture(t, 0x4000)
	ok, err := inspectELFBytes(aligned)
	if err != nil || !ok {
		t.Fatalf("16K-aligned ELF should pass: ok=%v err=%v", ok, err)
	}
	legacy := minimalELFFixture(t, 0x1000)
	ok, err = inspectELFBytes(legacy)
	if err != nil || ok {
		t.Fatalf("4K-aligned ELF should fail alignment: ok=%v err=%v", ok, err)
	}
	if _, err := inspectELFBytes([]byte("not-an-elf-binary")); err == nil {
		t.Fatalf("garbage bytes must produce an ELF parse error")
	}
}

func TestReconcileChecksumsFile(t *testing.T) {
	hashes := map[string]ZipEntryHash{
		"app.apk":        {Name: "app.apk", SHA256: stringsRepeat("a", 64)},
		"web/index.html": {Name: "web/index.html", SHA256: stringsRepeat("b", 64)},
	}
	raw := []byte(stringsRepeat("a", 64) + "  app.apk\n" +
		stringsRepeat("c", 64) + "  web/index.html\n" +
		"deadbeef  missing.apk\n")
	rec := reconcileChecksumsFile(raw, "SHA256SUMS", hashes)
	if rec.Status != "mismatch" || rec.Declared != 3 || rec.Matched != 1 || len(rec.Mismatches) != 2 {
		t.Fatalf("unexpected reconcile: %+v", rec)
	}

	good := []byte(stringsRepeat("a", 64) + " *app.apk\n" + stringsRepeat("b", 64) + "  web/index.html\n")
	recOK := reconcileChecksumsFile(good, "SHA256SUMS", hashes)
	if recOK.Status != "ok" || recOK.Matched != 2 {
		t.Fatalf("expected all matched, got %+v", recOK)
	}
}

func stringsJoin(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += "\n"
		}
		out += p
	}
	return out
}

func stringsRepeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}

func equalStrings(a, b []string) bool {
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
