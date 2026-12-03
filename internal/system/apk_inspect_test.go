package system

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	newFormat := stringsJoin([]string{
		"Verifies",
		"Verified using v2 scheme (APK Signature Scheme v2): false",
		"Verified using v3 scheme (APK Signature Scheme v3): true",
		"Verified using v3.2 scheme (APK Signature Scheme v3.2): false",
		"Number of signers: 1",
		"V3.0 Signer: certificate DN: CN=Pico.aosp.app.platform, O=ByteDance, C=CN",
		"V3.0 Signer: certificate SHA-256 digest: 6b:54:b7:db:81:dd:14:ea:85:b7:9b:60:ca:59:69:68:23:64:16:fd:39:67:37:d0:b6:3a:8b:f1:33:0e:6f:c9",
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
