package system

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type apkAuditEnvelope struct {
	OK     bool             `json:"ok"`
	Device *cli.DeviceInfo  `json:"device"`
	Data   ApkAuditReport   `json:"data"`
	Error  *cli.ErrorDetail `json:"error"`
}

func runApkAudit(t *testing.T, r *cli.FakeRunner, args ...string) (int, apkAuditEnvelope, string) {
	t.Helper()
	app, stdout, _ := newSystemTestApp(r)
	root := cli.NewRootCommand(app)
	RegisterSystemCommands(root, app)
	root.SetArgs(append([]string{"system", "apk-audit", "--ndjson"}, args...))
	code := cli.Execute(root, app)
	var env apkAuditEnvelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid NDJSON envelope %q: %v", stdout.String(), err)
	}
	if strings.Count(stdout.String(), "\n") != 1 {
		t.Fatalf("expected exactly one NDJSON line, got %d newlines: %s", strings.Count(stdout.String(), "\n"), stdout.String())
	}
	return code, env, stdout.String()
}

// minimalELFFixture builds a tiny parseable ELF64 little-endian file with one
// PT_LOAD whose p_align is configurable.
func minimalELFFixture(t *testing.T, align uint64) []byte {
	t.Helper()
	var buf bytesBuffer
	ident := make([]byte, 16)
	copy(ident[0:4], []byte{0x7f, 'E', 'L', 'F'})
	ident[4] = 2 // ELFCLASS64
	ident[5] = 1 // ELFDATA2LSB
	ident[6] = 1 // EV_CURRENT
	buf.Write(ident)
	put16 := func(v uint16) { var b [2]byte; binary.LittleEndian.PutUint16(b[:], v); buf.Write(b[:]) }
	put32 := func(v uint32) { var b [4]byte; binary.LittleEndian.PutUint32(b[:], v); buf.Write(b[:]) }
	put64 := func(v uint64) { var b [8]byte; binary.LittleEndian.PutUint64(b[:], v); buf.Write(b[:]) }
	put16(3)     // e_type = ET_DYN
	put16(183)   // e_machine = EM_AARCH64
	put32(1)     // e_version
	put64(0)     // e_entry
	put64(64)    // e_phoff
	put64(0)     // e_shoff
	put32(0)     // e_flags
	put16(64)    // e_ehsize
	put16(56)    // e_phentsize
	put16(1)     // e_phnum
	put16(64)    // e_shentsize
	put16(0)     // e_shnum
	put16(0)     // e_shstrndx
	put32(1)     // p_type = PT_LOAD
	put32(5)     // p_flags = PF_R | PF_X
	put64(0)     // p_offset
	put64(0)     // p_vaddr
	put64(0)     // p_paddr
	put64(64)    // p_filesz
	put64(64)    // p_memsz
	put64(align) // p_align
	if buf.Len() != 120 {
		t.Fatalf("unexpected ELF fixture size %d", buf.Len())
	}
	return buf.Bytes()
}

// bytesBuffer is a tiny alias to avoid importing bytes only for the builder.
type bytesBuffer struct{ b []byte }

func (b *bytesBuffer) Write(p []byte) (int, error) { b.b = append(b.b, p...); return len(p), nil }
func (b *bytesBuffer) Len() int                    { return len(b.b) }
func (b *bytesBuffer) Bytes() []byte               { return b.b }

type zipFixtureEntry struct {
	name  string
	data  []byte
	store bool
}

func writeZipFixture(t *testing.T, path string, entries []zipFixtureEntry) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, e := range entries {
		var w io.Writer
		if e.store {
			w, err = zw.CreateHeader(&zip.FileHeader{Name: e.name, Method: zip.Store})
		} else {
			w, err = zw.Create(e.name)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(e.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func sha256FileHex(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func apkBadgingFixture() string {
	return stringsJoin([]string{
		"package: name='com.example.app' versionCode='42' versionName='1.2.3' platformBuildVersionName='16'",
		"minSdkVersion:'30'",
		"targetSdkVersion:'35'",
		"application-label:'Example App'",
		"launchable-activity: name='com.example.app.MainActivity'  label='' icon=''",
		"native-code: 'arm64-v8a'",
	})
}

func apkSignerFixture(certHex string) string {
	colon := ""
	for i := 0; i < len(certHex); i += 2 {
		if i > 0 {
			colon += ":"
		}
		colon += certHex[i : i+2]
	}
	return stringsJoin([]string{
		"Verifies",
		"Verified using v1 scheme (JAR signing): false",
		"Verified using v2 scheme (APK Signature Scheme v2): false",
		"Verified using v3 scheme (APK Signature Scheme v3): true",
		"Verified using v3.1 scheme (APK Signature Scheme v3.1): false",
		"Signer #1 certificate DN: CN=Example, O=Test, C=US",
		"Signer #1 certificate SHA-256 digest: " + colon,
	})
}

func stubApkBadgingOnly(t *testing.T, r *cli.FakeRunner, apkPath string) {
	t.Helper()
	r.Binaries["aapt2"] = "aapt2"
	r.StubExact("aapt2 dump badging "+apkPath, cli.CmdResult{Stdout: apkBadgingFixture()}, nil)
}

func stubApkTools(t *testing.T, r *cli.FakeRunner, apkPath, badging, signer string, zipalign cli.CmdResult) {
	t.Helper()
	r.Binaries["aapt2"] = "aapt2"
	r.Binaries["apksigner"] = "apksigner"
	r.Binaries["zipalign"] = "zipalign"
	r.StubExact("aapt2 dump badging "+apkPath, cli.CmdResult{Stdout: badging}, nil)
	r.StubExact("zipalign -c -P 16 4 "+apkPath, zipalign, nil)
	if signer != "" {
		r.StubExact("apksigner verify --verbose --print-certs "+apkPath, cli.CmdResult{Stdout: signer}, nil)
	}
}

func fixtureGoodAPK(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "good.apk")
	writeZipFixture(t, p, []zipFixtureEntry{
		{name: "AndroidManifest.xml", data: []byte("binary-manifest")},
		{name: "classes.dex", data: []byte("dex-bytes")},
		{name: "lib/arm64-v8a/libgood.so", data: minimalELFFixture(t, 0x4000)},
		{name: "assets/spatial-web/index.html", data: []byte("<html>ok</html>")},
	})
	return p
}

func findCheck(rec ApkAuditReceipt, id string) *ApkCheck {
	for i := range rec.Checks {
		if rec.Checks[i].ID == id {
			return &rec.Checks[i]
		}
	}
	return nil
}

func TestApkAuditSuccessReceiptWithToolsAndOut(t *testing.T) {
	apkPath := fixtureGoodAPK(t)
	apkSHA := sha256FileHex(t, apkPath)
	cert := stringsRepeat("ab", 32)
	r := cli.NewFakeRunner()
	stubApkTools(t, r, apkPath, apkBadgingFixture(), apkSignerFixture(cert), cli.CmdResult{})
	outPath := filepath.Join(t.TempDir(), "verified-apks.json")

	code, env, stdout := runApkAudit(t, r,
		"--apk", apkPath,
		"--check-signer",
		"--expect-package", "com.example.app",
		"--expect-sha256", apkSHA,
		"--out", outPath,
	)
	if code != cli.ExitOK || !env.OK || env.Error != nil {
		t.Fatalf("expected success envelope, got code=%d env=%+v stdout=%s", code, env, stdout)
	}
	if len(env.Data.Artifacts) != 1 || !env.Data.Summary.AllPassed || env.Data.Summary.Passed != 1 {
		t.Fatalf("unexpected summary: %+v", env.Data.Summary)
	}
	rec := env.Data.Artifacts[0]
	if rec.Kind != "apk" || rec.SHA256 != apkSHA || rec.Bytes <= 0 {
		t.Fatalf("bad receipt identity: %+v", rec)
	}
	if rec.Package != "com.example.app" || rec.VersionCode != "42" || rec.VersionName != "1.2.3" ||
		rec.MinSDK != "30" || rec.TargetSDK != "35" || rec.Label != "Example App" ||
		rec.LauncherActivity != "com.example.app.MainActivity" || !equalStrings(rec.ABIs, []string{"arm64-v8a"}) {
		t.Fatalf("bad badging fields: %+v", rec)
	}
	if rec.Signer == nil || rec.Signer.Status != "ok" || !rec.Signer.SchemeV3 || rec.Signer.CertSHA256 != cert ||
		!strings.Contains(rec.Signer.CertDN, "CN=Example") {
		t.Fatalf("bad signer receipt: %+v", rec.Signer)
	}
	if rec.Zipalign16K == nil || rec.Zipalign16K.Status != "ok" {
		t.Fatalf("bad zipalign receipt: %+v", rec.Zipalign16K)
	}
	if rec.ElfPageAlign == nil || rec.ElfPageAlign.Status != "ok" || rec.ElfPageAlign.SoCount != 1 || rec.ElfPageAlign.AlignedCount != 1 {
		t.Fatalf("bad ELF receipt: %+v", rec.ElfPageAlign)
	}
	if rec.ArchiveIntegrity == nil || rec.ArchiveIntegrity.Status != "ok" || rec.ArchiveIntegrity.Entries != 4 {
		t.Fatalf("bad integrity receipt: %+v", rec.ArchiveIntegrity)
	}
	for _, id := range []string{"archive_integrity", "apk_badging", "apk_abi", "apk_elf_16kb", "zipalign_16k", "apk_signer", "expect_package", "expect_sha256"} {
		c := findCheck(rec, id)
		if c == nil || c.Status == "fail" {
			t.Fatalf("check %s missing/failed: %+v", id, c)
		}
	}
	if env.Data.ArtifactPath != outPath || env.Data.ArtifactSHA256 == "" || env.Data.ArtifactBytes == 0 {
		t.Fatalf("missing artifact metadata: %+v", env.Data)
	}
	fileRaw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("report file not written: %v", err)
	}
	fileSum := fmt.Sprintf("%x", sha256.Sum256(fileRaw))
	if fileSum != env.Data.ArtifactSHA256 || int64(len(fileRaw)) != env.Data.ArtifactBytes {
		t.Fatalf("artifact digest/size mismatch: file=%s/%d env=%s/%d", fileSum, len(fileRaw), env.Data.ArtifactSHA256, env.Data.ArtifactBytes)
	}
	var onDisk ApkAuditReport
	if err := json.Unmarshal(fileRaw, &onDisk); err != nil || onDisk.Scope != "apk_audit" || len(onDisk.Artifacts) != 1 {
		t.Fatalf("on-disk report invalid: %v", err)
	}

	calls := r.Calls()
	if len(calls) != 3 {
		t.Fatalf("wanted exactly aapt2/zipalign/apksigner calls, got %+v", calls)
	}
	var apksignerEnv []string
	for _, c := range calls {
		if c.Name == "apksigner" {
			apksignerEnv = c.Env
		}
	}
	if !slices.Contains(apksignerEnv, "JAVA_TOOL_OPTIONS=--enable-native-access=ALL-UNNAMED") {
		t.Fatalf("apksigner missing JAVA_TOOL_OPTIONS env: %v", apksignerEnv)
	}
}

func TestApkAuditFindingsFailWithAPKAuditFailed(t *testing.T) {
	badPath := filepath.Join(t.TempDir(), "bad.apk")
	writeZipFixture(t, badPath, []zipFixtureEntry{
		{name: "AndroidManifest.xml", data: []byte("manifest")},
		{name: "classes.dex", data: []byte("dex")},
		{name: "lib/arm64-v8a/libbad.so", data: minimalELFFixture(t, 0x1000)},
		{name: "lib/arm64-v8a/libcorrupt.so", data: []byte("not-an-elf-binary")},
	})
	r := cli.NewFakeRunner()
	stubApkTools(t, r, badPath, apkBadgingFixture(), "", cli.CmdResult{ExitCode: 1, Stderr: "Verification FAILED\nlib/arm64-v8a/libbad.so has bad alignment"})

	code, env, stdout := runApkAudit(t, r, "--apk", badPath)
	if code != cli.ExitValidation || env.OK || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
		t.Fatalf("expected exit 2 APK_AUDIT_FAILED, got code=%d env=%+v stdout=%s", code, env.Error, stdout)
	}
	if len(env.Data.Artifacts) != 1 || env.Data.Summary.Failed != 1 || env.Data.Summary.AllPassed {
		t.Fatalf("unexpected summary: %+v", env.Data.Summary)
	}
	rec := env.Data.Artifacts[0]
	if rec.Passed {
		t.Fatalf("receipt should not pass: %+v", rec)
	}
	if rec.ElfPageAlign == nil || rec.ElfPageAlign.Status != "fail" ||
		!slices.Contains(rec.ElfPageAlign.Unaligned, "lib/arm64-v8a/libbad.so") ||
		!slices.Contains(rec.ElfPageAlign.Unreadable, "lib/arm64-v8a/libcorrupt.so") {
		t.Fatalf("ELF findings wrong: %+v", rec.ElfPageAlign)
	}
	if rec.Zipalign16K == nil || rec.Zipalign16K.Status != "fail" {
		t.Fatalf("zipalign finding wrong: %+v", rec.Zipalign16K)
	}
	if rec.Signer == nil || rec.Signer.Status != "not_checked" {
		t.Fatalf("signer should be not_checked without flag: %+v", rec.Signer)
	}
	if c := findCheck(rec, "apk_elf_16kb"); c == nil || c.Status != "fail" {
		t.Fatalf("expected failing apk_elf_16kb check: %+v", c)
	}
	if c := findCheck(rec, "zipalign_16k"); c == nil || c.Status != "fail" {
		t.Fatalf("expected failing zipalign_16k check: %+v", c)
	}
	// No apksigner call without --check-signer.
	for _, c := range r.Calls() {
		if c.Name == "apksigner" {
			t.Fatalf("apksigner must not run without --check-signer: %+v", r.Calls())
		}
	}
}

func TestApkAuditExpectationMismatches(t *testing.T) {
	apkPath := fixtureGoodAPK(t)
	r := cli.NewFakeRunner()
	stubApkTools(t, r, apkPath, apkBadgingFixture(), "", cli.CmdResult{})
	code, env, _ := runApkAudit(t, r,
		"--apk", apkPath,
		"--expect-package", "com.other.pkg",
		"--expect-sha256", stringsRepeat("0", 64),
	)
	if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
		t.Fatalf("expected APK_AUDIT_FAILED exit 2, got %d %+v", code, env.Error)
	}
	rec := env.Data.Artifacts[0]
	if c := findCheck(rec, "expect_package"); c == nil || c.Status != "fail" {
		t.Fatalf("expect_package should fail: %+v", c)
	}
	if c := findCheck(rec, "expect_sha256"); c == nil || c.Status != "fail" {
		t.Fatalf("expect_sha256 should fail: %+v", c)
	}
}

func TestApkAuditInputValidationReachesNoRunner(t *testing.T) {
	existing := filepath.Join(t.TempDir(), "app.apk")
	if err := os.WriteFile(existing, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		code string
	}{
		{"no inputs", nil, "APK_AUDIT_NO_INPUTS"},
		{"bad expect sha", []string{"--apk", existing, "--expect-sha256", "zzz"}, "APK_AUDIT_BAD_EXPECT_SHA256"},
		{"bad expect package", []string{"--apk", existing, "--expect-package", "bad id"}, "INVALID_PACKAGE_NAME"},
		{"missing file", []string{"--apk", filepath.Join(t.TempDir(), "missing.apk")}, "APK_AUDIT_FILE_NOT_FOUND"},
		{"directory input", []string{"--apk", t.TempDir()}, "APK_AUDIT_FILE_NOT_REGULAR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := cli.NewFakeRunner()
			code, env, _ := runApkAudit(t, r, tt.args...)
			if code != cli.ExitValidation || env.Error == nil || env.Error.Code != tt.code {
				t.Fatalf("wanted exit 2 %s, got code=%d env=%+v", tt.code, code, env.Error)
			}
			if calls := r.Calls(); len(calls) != 0 {
				t.Fatalf("validation must fail before any subprocess, got %+v", calls)
			}
		})
	}
}

func TestApkAuditPositionalArgsAndMissingToolsSkip(t *testing.T) {
	apkPath := fixtureGoodAPK(t)
	r := cli.NewFakeRunner() // no aapt2/zipalign/apksigner binaries configured
	code, env, _ := runApkAudit(t, r, apkPath)
	if code != cli.ExitOK || !env.OK {
		t.Fatalf("positional audit with skipped tools should pass, got %d %+v", code, env.Error)
	}
	rec := env.Data.Artifacts[0]
	if rec.Package != "" {
		t.Fatalf("badging must be skipped without aapt2, got package %q", rec.Package)
	}
	if c := findCheck(rec, "apk_badging"); c == nil || c.Status != "skip" {
		t.Fatalf("apk_badging should be skip: %+v", c)
	}
	if rec.Zipalign16K == nil || rec.Zipalign16K.Status != "skip" {
		t.Fatalf("zipalign should be skip: %+v", rec.Zipalign16K)
	}
	for _, tool := range env.Data.Tools {
		if tool.Status != "missing" {
			t.Fatalf("expected all tools missing in bare FakeRunner, got %+v", env.Data.Tools)
		}
	}
	if calls := r.Calls(); len(calls) != 0 {
		t.Fatalf("missing tools must not spawn processes: %+v", calls)
	}
}

func TestApkAuditDeviceMatchMatrix(t *testing.T) {
	apkPath := fixtureGoodAPK(t)
	apkSHA := sha256FileHex(t, apkPath)
	const pkg = "com.example.app"
	const shell = "adb -s sample shell "
	lookup := shell + "pm path --user current " + pkg
	dump := shell + "dumpsys package " + pkg
	digest := shell + "sha256sum < '/data/app/com.example.app/base.apk'"

	t.Run("matched", func(t *testing.T) {
		r := cli.NewFakeRunner()
		stubApkBadgingOnly(t, r, apkPath)
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
		r.StubExact(lookup, cli.CmdResult{Stdout: "package:/data/app/com.example.app/base.apk"}, nil)
		r.StubExact(dump, cli.CmdResult{Stdout: "Package [com.example.app]\n  versionCode=42 minSdk=30"}, nil)
		r.StubExact(digest, cli.CmdResult{Stdout: apkSHA + "  -"}, nil)
		code, env, _ := runApkAudit(t, r, "-s", "sample", "--apk", apkPath, "--match-installed")
		if code != cli.ExitOK || !env.OK {
			t.Fatalf("expected match success, got %d %+v", code, env.Error)
		}
		m := env.Data.Artifacts[0].InstalledOnDevice
		if m == nil || m.Status != "matched" || !m.Match || m.VersionCode != "42" || m.DeviceSHA256 != apkSHA {
			t.Fatalf("bad installed match: %+v", m)
		}
		if calls := r.Calls(); len(calls) != 6 {
			t.Fatalf("wanted aapt2 + devices+2x pm path+dumpsys+sha (6), got %+v", calls)
		}
	})

	t.Run("digest mismatch is audit finding exit 2", func(t *testing.T) {
		r := cli.NewFakeRunner()
		stubApkBadgingOnly(t, r, apkPath)
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
		r.StubExact(lookup, cli.CmdResult{Stdout: "package:/data/app/com.example.app/base.apk"}, nil)
		r.StubExact(dump, cli.CmdResult{Stdout: "versionCode=42"}, nil)
		r.StubExact(digest, cli.CmdResult{Stdout: stringsRepeat("0", 64) + "  -"}, nil)
		code, env, _ := runApkAudit(t, r, "-s", "sample", "--apk", apkPath, "--match-installed")
		if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
			t.Fatalf("expected APK_AUDIT_FAILED exit 2, got %d %+v", code, env.Error)
		}
		m := env.Data.Artifacts[0].InstalledOnDevice
		if m == nil || m.Status != "mismatch" || m.Match {
			t.Fatalf("expected mismatch receipt: %+v", m)
		}
	})

	t.Run("not installed is finding", func(t *testing.T) {
		r := cli.NewFakeRunner()
		stubApkBadgingOnly(t, r, apkPath)
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
		r.StubExact(lookup, cli.CmdResult{ExitCode: 1}, nil)
		code, env, _ := runApkAudit(t, r, "-s", "sample", "--apk", apkPath, "--match-installed")
		if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
			t.Fatalf("expected audit failure for missing package, got %d %+v", code, env.Error)
		}
		m := env.Data.Artifacts[0].InstalledOnDevice
		if m == nil || m.Status != "not_installed" || m.Match {
			t.Fatalf("expected not_installed receipt: %+v", m)
		}
		if calls := r.Calls(); len(calls) != 3 {
			t.Fatalf("wanted aapt2+devices+pm path only, got %+v", calls)
		}
	})

	t.Run("device offline selection exit 3", func(t *testing.T) {
		r := cli.NewFakeRunner()
		stubApkBadgingOnly(t, r, apkPath)
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample offline"}, nil)
		code, env, _ := runApkAudit(t, r, "-s", "sample", "--apk", apkPath, "--match-installed")
		if code != cli.ExitOffline || env.Error == nil || env.Error.Code != "DEVICE_OFFLINE" {
			t.Fatalf("expected exit 3 DEVICE_OFFLINE, got %d %+v", code, env.Error)
		}
		if len(env.Data.Artifacts) != 1 {
			t.Fatalf("local receipts must survive device resolution failure: %+v", env.Data.Artifacts)
		}
	})

	t.Run("transport closed exit 3", func(t *testing.T) {
		r := cli.NewFakeRunner()
		stubApkBadgingOnly(t, r, apkPath)
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
		r.StubExact(lookup, cli.CmdResult{ExitCode: 1, Stderr: "error: closed"}, errors.New("transport closed"))
		code, env, _ := runApkAudit(t, r, "-s", "sample", "--apk", apkPath, "--match-installed")
		if code != cli.ExitOffline || env.Error == nil || env.Error.Code != "DEVICE_OFFLINE" {
			t.Fatalf("expected exit 3 DEVICE_OFFLINE, got %d %+v", code, env.Error)
		}
	})

	t.Run("permission denied exit 4", func(t *testing.T) {
		r := cli.NewFakeRunner()
		stubApkBadgingOnly(t, r, apkPath)
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
		r.StubExact(lookup, cli.CmdResult{ExitCode: 255, Stderr: "java.lang.SecurityException: Permission Denial"}, errors.New("denied"))
		code, env, _ := runApkAudit(t, r, "-s", "sample", "--apk", apkPath, "--match-installed")
		if code != cli.ExitAuthOrConfirm || env.Error == nil || env.Error.Code != "APK_READ_DENIED" {
			t.Fatalf("expected exit 4 APK_READ_DENIED, got %d %+v", code, env.Error)
		}
	})

	t.Run("install changed mid-hash exit 5", func(t *testing.T) {
		r := cli.NewFakeRunner()
		r.Binaries["aapt2"] = "aapt2"
		pathQueries := 0
		r.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
			switch {
			case name == "aapt2" && slices.Equal(args, []string{"dump", "badging", apkPath}):
				return cli.CmdResult{Stdout: apkBadgingFixture()}, nil
			case name == "adb" && slices.Equal(args, []string{"devices", "-l"}):
				return cli.CmdResult{Stdout: "sample device"}, nil
			case slices.Equal(args, []string{"-s", "sample", "shell", "pm path --user current " + pkg}):
				pathQueries++
				if pathQueries == 1 {
					return cli.CmdResult{Stdout: "package:/data/app/com.example.app/base.apk"}, nil
				}
				return cli.CmdResult{Stdout: "package:/data/app/com.example.app/base-new.apk"}, nil
			case slices.Equal(args, []string{"-s", "sample", "shell", "dumpsys package " + pkg}):
				return cli.CmdResult{Stdout: "versionCode=42"}, nil
			case slices.Equal(args, []string{"-s", "sample", "shell", "sha256sum < '/data/app/com.example.app/base.apk'"}):
				return cli.CmdResult{Stdout: apkSHA + "  -"}, nil
			default:
				t.Fatalf("unexpected command %s %v", name, args)
				return cli.CmdResult{}, nil
			}
		}
		code, env, _ := runApkAudit(t, r, "-s", "sample", "--apk", apkPath, "--match-installed")
		if code != cli.ExitConflict || env.Error == nil || env.Error.Code != "APK_INSTALL_CHANGED" {
			t.Fatalf("expected exit 5 APK_INSTALL_CHANGED, got %d %+v", code, env.Error)
		}
		if env.Data.Artifacts[0].InstalledOnDevice == nil || env.Data.Artifacts[0].InstalledOnDevice.Error == nil ||
			env.Data.Artifacts[0].InstalledOnDevice.Error.Code != "APK_INSTALL_CHANGED" {
			t.Fatalf("race detail missing on receipt: %+v", env.Data.Artifacts[0].InstalledOnDevice)
		}
	})
}

func TestApkAuditRedactsDeviceSerial(t *testing.T) {
	apkPath := fixtureGoodAPK(t)
	apkSHA := sha256FileHex(t, apkPath)
	serial := "PB" + "3110" + "AUDIT001" // split so this source file never contains the literal pattern
	r := cli.NewFakeRunner()
	stubApkBadgingOnly(t, r, apkPath)
	r.StubExact("adb devices -l", cli.CmdResult{Stdout: serial + " device"}, nil)
	shell := "adb -s " + serial + " shell "
	r.StubExact(shell+"pm path --user current com.example.app", cli.CmdResult{Stdout: "package:/data/app/com.example.app/base.apk"}, nil)
	r.StubExact(shell+"dumpsys package com.example.app", cli.CmdResult{Stdout: "versionCode=42"}, nil)
	r.StubExact(shell+"sha256sum < '/data/app/com.example.app/base.apk'", cli.CmdResult{Stdout: apkSHA + "  -"}, nil)

	code, env, stdout := runApkAudit(t, r, "-s", serial, "--apk", apkPath, "--match-installed")
	if code != cli.ExitOK {
		t.Fatalf("expected success, got %d %+v", code, env.Error)
	}
	if strings.Contains(stdout, serial) {
		t.Fatalf("raw serial leaked into NDJSON: %s", stdout)
	}
	if env.Device == nil || env.Device.Serial != "<REDACTED_SERIAL>" {
		t.Fatalf("serial was not redacted in envelope: device=%+v", env.Device)
	}
	if m := env.Data.Artifacts[0].InstalledOnDevice; m == nil || m.Status != "matched" {
		t.Fatalf("redaction test should still complete device match: %+v", m)
	}
}

func TestApkAuditRejectsUnsafePackageFromBadging(t *testing.T) {
	apkPath := fixtureGoodAPK(t)
	r := cli.NewFakeRunner()
	r.Binaries["aapt2"] = "aapt2"
	malicious := "package: name='com.evil;rm -rf /' versionCode='1' versionName='x'\n"
	r.StubExact("aapt2 dump badging "+apkPath, cli.CmdResult{Stdout: malicious}, nil)
	r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)

	code, env, _ := runApkAudit(t, r, "-s", "sample", "--apk", apkPath, "--match-installed")
	if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
		t.Fatalf("expected APK_AUDIT_FAILED exit 2, got %d %+v", code, env.Error)
	}
	m := env.Data.Artifacts[0].InstalledOnDevice
	if m == nil || m.Status != "query_failed" || m.Error == nil || m.Error.Code != "INVALID_PACKAGE_NAME" {
		t.Fatalf("expected guarded query_failed receipt: %+v", m)
	}
	for _, c := range r.Calls() {
		line := c.CommandLine()
		if strings.Contains(line, "pm path") || strings.Contains(line, "dumpsys package") {
			t.Fatalf("unsafe package must never reach an adb shell fragment: %s", line)
		}
	}
}

func TestApkAuditDeliveryZipPackagesJSON(t *testing.T) {
	memberSHA := fmt.Sprintf("%x", sha256.Sum256([]byte("fake-apk-bytes")))
	manifest := fmt.Sprintf(`{"packages":[{"package":"com.example.app","file":"app.apk","sha256":"%s"}]}`, memberSHA)
	sums := memberSHA + "  app.apk\n"

	t.Run("reconciled ok", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "delivery.zip")
		writeZipFixture(t, zipPath, []zipFixtureEntry{
			{name: "app.apk", data: []byte("fake-apk-bytes")},
			{name: "packages.json", data: []byte(manifest)},
			{name: "SHA256SUMS", data: []byte(sums)},
		})
		r := cli.NewFakeRunner()
		code, env, _ := runApkAudit(t, r, "--apk", zipPath)
		if code != cli.ExitOK || !env.OK {
			t.Fatalf("expected zip audit success, got %d %+v", code, env.Error)
		}
		rec := env.Data.Artifacts[0]
		if rec.Kind != "zip" || len(rec.ZipEntries) != 3 {
			t.Fatalf("bad zip receipt: kind=%s entries=%d", rec.Kind, len(rec.ZipEntries))
		}
		if rec.PackagesJSON == nil || rec.PackagesJSON.Status != "ok" || rec.PackagesJSON.Matched != 1 {
			t.Fatalf("packages.json reconcile wrong: %+v", rec.PackagesJSON)
		}
		if rec.SHA256SUMS == nil || rec.SHA256SUMS.Status != "ok" || rec.SHA256SUMS.Matched != 1 {
			t.Fatalf("SHA256SUMS reconcile wrong: %+v", rec.SHA256SUMS)
		}
	})

	t.Run("tampered manifest fails", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "delivery-bad.zip")
		badManifest := fmt.Sprintf(`{"packages":[{"package":"com.example.app","file":"app.apk","sha256":"%s"}]}`, stringsRepeat("0", 64))
		writeZipFixture(t, zipPath, []zipFixtureEntry{
			{name: "app.apk", data: []byte("fake-apk-bytes")},
			{name: "packages.json", data: []byte(badManifest)},
		})
		r := cli.NewFakeRunner()
		code, env, _ := runApkAudit(t, r, "--apk", zipPath)
		if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
			t.Fatalf("expected APK_AUDIT_FAILED, got %d %+v", code, env.Error)
		}
		rec := env.Data.Artifacts[0]
		if rec.PackagesJSON == nil || rec.PackagesJSON.Status != "mismatch" {
			t.Fatalf("expected mismatch reconcile: %+v", rec.PackagesJSON)
		}
		if c := findCheck(rec, "packages_json"); c == nil || c.Status != "fail" {
			t.Fatalf("packages_json check should fail: %+v", c)
		}
	})

	t.Run("not a zip fails integrity", func(t *testing.T) {
		badPath := filepath.Join(t.TempDir(), "notazip.apk")
		if err := os.WriteFile(badPath, []byte("this is not a zip archive"), 0o600); err != nil {
			t.Fatal(err)
		}
		r := cli.NewFakeRunner()
		code, env, _ := runApkAudit(t, r, "--apk", badPath)
		if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
			t.Fatalf("expected APK_AUDIT_FAILED for non-zip, got %d %+v", code, env.Error)
		}
		rec := env.Data.Artifacts[0]
		if rec.ArchiveIntegrity == nil || rec.ArchiveIntegrity.Status != "fail" {
			t.Fatalf("expected integrity failure: %+v", rec.ArchiveIntegrity)
		}
	})
}

func apkSplitBadgingFixture(split string) string {
	return stringsJoin([]string{
		"package: name='com.example.app' split='" + split + "' versionCode='42' versionName='1.2.3' platformBuildVersionName='16'",
		"minSdkVersion:'30'",
		"targetSdkVersion:'35'",
		"application-label:'Example Split App'",
		"launchable-activity: name='com.example.app.MainActivity'  label='' icon=''",
		"native-code: 'arm64-v8a'",
	})
}

// TestApkAuditSplitAPKMatchInstalled covers the documented base+split batch:
// pm path is queried once per unique package, every device path is hashed, and
// each local artifact matches its role-mapped path (base<->base, split<->split).
func TestApkAuditSplitAPKMatchInstalled(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "app.apk")
	splitPath := filepath.Join(dir, "split_config.arm64_v8a.apk")
	writeZipFixture(t, basePath, []zipFixtureEntry{
		{name: "AndroidManifest.xml", data: []byte("base-manifest")},
		{name: "classes.dex", data: []byte("base-dex")},
		{name: "lib/arm64-v8a/libgood.so", data: minimalELFFixture(t, 0x4000)},
	})
	writeZipFixture(t, splitPath, []zipFixtureEntry{
		{name: "AndroidManifest.xml", data: []byte("split-manifest")},
		{name: "lib/arm64-v8a/libconfig.so", data: minimalELFFixture(t, 0x4000)},
	})
	baseSHA := sha256FileHex(t, basePath)
	splitSHA := sha256FileHex(t, splitPath)
	const pkg = "com.example.app"
	const serial = "sample"
	shell := "adb -s " + serial + " shell "
	baseDevicePath := "/data/app/com.example.app-abc==/base.apk"
	splitDevicePath := "/data/app/com.example.app-abc==/split_config.arm64_v8a.apk"
	pathsOut := "package:" + baseDevicePath + "\npackage:" + splitDevicePath
	pmLine := shell + "pm path --user current " + pkg

	t.Run("base and split both matched with one package query", func(t *testing.T) {
		r := cli.NewFakeRunner()
		r.Binaries["aapt2"] = "aapt2"
		r.StubExact("aapt2 dump badging "+basePath, cli.CmdResult{Stdout: apkBadgingFixture()}, nil)
		r.StubExact("aapt2 dump badging "+splitPath, cli.CmdResult{Stdout: apkSplitBadgingFixture("config.arm64_v8a")}, nil)
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
		r.StubExact(pmLine, cli.CmdResult{Stdout: pathsOut}, nil)
		r.StubExact(shell+"dumpsys package "+pkg, cli.CmdResult{Stdout: "Package [com.example.app]\n  versionCode=42 minSdk=30"}, nil)
		r.StubExact(shell+"sha256sum < '"+baseDevicePath+"'", cli.CmdResult{Stdout: baseSHA + "  -"}, nil)
		r.StubExact(shell+"sha256sum < '"+splitDevicePath+"'", cli.CmdResult{Stdout: splitSHA + "  -"}, nil)

		code, env, stdout := runApkAudit(t, r, "-s", serial, "--apk", basePath, "--apk", splitPath, "--match-installed")
		if code != cli.ExitOK || !env.OK || env.Error != nil {
			t.Fatalf("expected base+split match success, got code=%d env=%+v stdout=%s", code, env.Error, stdout)
		}
		if len(env.Data.Artifacts) != 2 || !env.Data.Summary.AllPassed || env.Data.Summary.Passed != 2 {
			t.Fatalf("expected 2 passing receipts: %+v", env.Data.Summary)
		}
		byFile := map[string]ApkAuditReceipt{}
		for _, rec := range env.Data.Artifacts {
			byFile[rec.File] = rec
		}
		baseRec := byFile[basePath]
		splitRec := byFile[splitPath]
		if baseRec.Split != "" || splitRec.Split != "config.arm64_v8a" {
			t.Fatalf("split markers wrong: base=%q split=%q", baseRec.Split, splitRec.Split)
		}
		if baseRec.InstalledOnDevice == nil || baseRec.InstalledOnDevice.Status != "matched" ||
			baseRec.InstalledOnDevice.DeviceSHA256 != baseSHA || baseRec.InstalledOnDevice.DevicePath != baseDevicePath {
			t.Fatalf("base match wrong: %+v", baseRec.InstalledOnDevice)
		}
		if splitRec.InstalledOnDevice == nil || splitRec.InstalledOnDevice.Status != "matched" ||
			splitRec.InstalledOnDevice.DeviceSHA256 != splitSHA || splitRec.InstalledOnDevice.DevicePath != splitDevicePath {
			t.Fatalf("split match wrong: %+v", splitRec.InstalledOnDevice)
		}
		if c := findCheck(splitRec, "installed_match"); c == nil || c.Status != "ok" {
			t.Fatalf("split installed_match check should be ok: %+v", c)
		}

		var pmCalls, dumpCalls, shaCalls int
		var shaLines []string
		for _, c := range r.Calls() {
			line := c.CommandLine()
			switch {
			case strings.Contains(line, "pm path --user current"):
				pmCalls++
			case strings.Contains(line, "dumpsys package"):
				dumpCalls++
			case strings.Contains(line, "sha256sum"):
				shaCalls++
				shaLines = append(shaLines, line)
			}
		}
		if pmCalls != 2 || dumpCalls != 1 || shaCalls != 2 {
			t.Fatalf("wanted pm=2 (initial+race re-check), dumpsys=1, sha=2; got pm=%d dumpsys=%d sha=%d calls=%+v", pmCalls, dumpCalls, shaCalls, r.Calls())
		}
		if !slices.Contains(shaLines, shell+"sha256sum < '"+baseDevicePath+"'") ||
			!slices.Contains(shaLines, shell+"sha256sum < '"+splitDevicePath+"'") {
			t.Fatalf("expected hashes for both device paths: %v", shaLines)
		}
	})

	t.Run("unmapped split records skip with summary instead of fail", func(t *testing.T) {
		r := cli.NewFakeRunner()
		r.Binaries["aapt2"] = "aapt2"
		r.StubExact("aapt2 dump badging "+basePath, cli.CmdResult{Stdout: apkBadgingFixture()}, nil)
		r.StubExact("aapt2 dump badging "+splitPath, cli.CmdResult{Stdout: apkSplitBadgingFixture("config.arm64_v8a")}, nil)
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
		// The device reports only the base path; nothing carries the split marker.
		r.StubExact(pmLine, cli.CmdResult{Stdout: "package:" + baseDevicePath}, nil)
		r.StubExact(shell+"dumpsys package "+pkg, cli.CmdResult{Stdout: "versionCode=42"}, nil)
		r.StubExact(shell+"sha256sum < '"+baseDevicePath+"'", cli.CmdResult{Stdout: baseSHA + "  -"}, nil)

		code, env, stdout := runApkAudit(t, r, "-s", serial, "--apk", basePath, "--apk", splitPath, "--match-installed")
		if code != cli.ExitOK || !env.OK {
			t.Fatalf("unmapped split should be a skip (exit 0), got code=%d env=%+v stdout=%s", code, env.Error, stdout)
		}
		var splitRec ApkAuditReceipt
		for _, rec := range env.Data.Artifacts {
			if rec.File == splitPath {
				splitRec = rec
			}
		}
		if splitRec.InstalledOnDevice == nil || splitRec.InstalledOnDevice.Status != "skip" || splitRec.InstalledOnDevice.Match {
			t.Fatalf("expected skip InstalledMatch for unmapped split: %+v", splitRec.InstalledOnDevice)
		}
		c := findCheck(splitRec, "installed_match")
		if c == nil || c.Status != "skip" || !strings.Contains(c.Summary, "config.arm64_v8a") {
			t.Fatalf("expected explicit skip check naming the split marker: %+v", c)
		}
		if env.Data.Summary.Failed != 0 || !env.Data.Summary.AllPassed {
			t.Fatalf("skip must not fail the batch: %+v", env.Data.Summary)
		}
	})
}

// TestApkAuditDeliveryZipExpectPackage makes the advertised ZIP package
// assertion real: it is evaluated against packages.json and fails closed when
// the manifest is missing or invalid.
func TestApkAuditDeliveryZipExpectPackage(t *testing.T) {
	memberSHA := fmt.Sprintf("%x", sha256.Sum256([]byte("fake-apk-bytes")))
	manifestOK := fmt.Sprintf(`{"packages":[{"package":"com.example.app","file":"app.apk","sha256":"%s"}]}`, memberSHA)

	t.Run("matching package asserted ok", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "delivery.zip")
		writeZipFixture(t, zipPath, []zipFixtureEntry{
			{name: "app.apk", data: []byte("fake-apk-bytes")},
			{name: "packages.json", data: []byte(manifestOK)},
		})
		r := cli.NewFakeRunner()
		code, env, _ := runApkAudit(t, r, "--apk", zipPath, "--expect-package", "com.example.app")
		if code != cli.ExitOK || !env.OK {
			t.Fatalf("expected ZIP expect-package match success, got code=%d %+v", code, env.Error)
		}
		rec := env.Data.Artifacts[0]
		if c := findCheck(rec, "expect_package"); c == nil || c.Status != "ok" {
			t.Fatalf("expect_package should be ok for matching packages.json: %+v", c)
		}
		if rec.PackagesJSON == nil || !slices.Contains(rec.PackagesJSON.PackageIDs, "com.example.app") {
			t.Fatalf("declared package IDs should be retained on the reconcile: %+v", rec.PackagesJSON)
		}
	})

	t.Run("different declared package fails gate", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "delivery-other.zip")
		manifestOther := fmt.Sprintf(`{"packages":[{"package":"com.other.pkg","file":"app.apk","sha256":"%s"}]}`, memberSHA)
		writeZipFixture(t, zipPath, []zipFixtureEntry{
			{name: "app.apk", data: []byte("fake-apk-bytes")},
			{name: "packages.json", data: []byte(manifestOther)},
		})
		r := cli.NewFakeRunner()
		code, env, _ := runApkAudit(t, r, "--apk", zipPath, "--expect-package", "com.example.app")
		if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
			t.Fatalf("expected APK_AUDIT_FAILED for wrong ZIP package, got %d %+v", code, env.Error)
		}
		rec := env.Data.Artifacts[0]
		c := findCheck(rec, "expect_package")
		if c == nil || c.Status != "fail" || !strings.Contains(c.Summary, "com.other.pkg") {
			t.Fatalf("expect_package should fail and name the declared package: %+v", c)
		}
	})

	t.Run("missing packages.json fails closed", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "delivery-nomanifest.zip")
		writeZipFixture(t, zipPath, []zipFixtureEntry{
			{name: "app.apk", data: []byte("fake-apk-bytes")},
		})
		r := cli.NewFakeRunner()
		code, env, _ := runApkAudit(t, r, "--apk", zipPath, "--expect-package", "com.example.app")
		if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
			t.Fatalf("expected APK_AUDIT_FAILED for missing packages.json, got %d %+v", code, env.Error)
		}
		rec := env.Data.Artifacts[0]
		if rec.PackagesJSON != nil {
			t.Fatalf("PackagesJSON should be absent: %+v", rec.PackagesJSON)
		}
		c := findCheck(rec, "expect_package")
		if c == nil || c.Status != "fail" || !strings.Contains(c.Summary, "no packages.json") {
			t.Fatalf("expect_package should fail closed without a manifest: %+v", c)
		}
	})

	t.Run("invalid packages.json fails closed", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "delivery-badjson.zip")
		writeZipFixture(t, zipPath, []zipFixtureEntry{
			{name: "app.apk", data: []byte("fake-apk-bytes")},
			{name: "packages.json", data: []byte("{not json")},
		})
		r := cli.NewFakeRunner()
		code, env, _ := runApkAudit(t, r, "--apk", zipPath, "--expect-package", "com.example.app")
		if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
			t.Fatalf("expected APK_AUDIT_FAILED for invalid packages.json, got %d %+v", code, env.Error)
		}
		rec := env.Data.Artifacts[0]
		if c := findCheck(rec, "expect_package"); c == nil || c.Status != "fail" {
			t.Fatalf("expect_package should fail closed for invalid manifest: %+v", c)
		}
		if c := findCheck(rec, "packages_json"); c == nil || c.Status != "fail" {
			t.Fatalf("packages_json check should fail for invalid JSON: %+v", c)
		}
	})

	t.Run("match-installed on ZIP records explicit skip", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "delivery-device.zip")
		writeZipFixture(t, zipPath, []zipFixtureEntry{
			{name: "app.apk", data: []byte("fake-apk-bytes")},
			{name: "packages.json", data: []byte(manifestOK)},
		})
		r := cli.NewFakeRunner()
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
		code, env, stdout := runApkAudit(t, r, "-s", "sample", "--apk", zipPath, "--match-installed")
		if code != cli.ExitOK || !env.OK {
			t.Fatalf("ZIP match-installed should skip and pass, got code=%d %+v stdout=%s", code, env.Error, stdout)
		}
		rec := env.Data.Artifacts[0]
		c := findCheck(rec, "installed_match")
		if c == nil || c.Status != "skip" || !strings.Contains(c.Summary, "Delivery ZIPs") {
			t.Fatalf("ZIP should get an explicit installed_match skip check: %+v", c)
		}
		if rec.InstalledOnDevice == nil || rec.InstalledOnDevice.Status != "skip" {
			t.Fatalf("ZIP installed_on_device should be skip: %+v", rec.InstalledOnDevice)
		}
		for _, call := range r.Calls() {
			line := call.CommandLine()
			if strings.Contains(line, "pm path") || strings.Contains(line, "sha256sum") {
				t.Fatalf("ZIP must not trigger device package queries: %+v", r.Calls())
			}
		}
	})
}

// TestApkAuditDotSlashDeliveryZip proves archives created with `zip -r .`
// (./-prefixed member names) are recognized for manifest reconciliation and
// the 16KB ELF scan.
func TestApkAuditDotSlashDeliveryZip(t *testing.T) {
	zipPath := filepath.Join(t.TempDir(), "dot-slash-delivery.zip")
	memberSHA := fmt.Sprintf("%x", sha256.Sum256([]byte("fake-apk-bytes")))
	manifest := fmt.Sprintf(`{"packages":[{"package":"com.example.app","file":"./app.apk","sha256":"%s"}]}`, memberSHA)
	sums := memberSHA + "  ./app.apk\n"
	writeZipFixture(t, zipPath, []zipFixtureEntry{
		{name: "./app.apk", data: []byte("fake-apk-bytes")},
		{name: "./packages.json", data: []byte(manifest)},
		{name: "./SHA256SUMS", data: []byte(sums)},
		{name: "./lib/arm64-v8a/libbad.so", data: []byte("garbage-elf")},
	})
	r := cli.NewFakeRunner()
	code, env, stdout := runApkAudit(t, r, "--apk", zipPath)
	if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "APK_AUDIT_FAILED" {
		t.Fatalf("expected gate failure from the corrupt ./ lib, got code=%d %+v stdout=%s", code, env.Error, stdout)
	}
	rec := env.Data.Artifacts[0]
	if rec.Kind != "zip" {
		t.Fatalf("expected delivery zip kind, got %q", rec.Kind)
	}
	if c := findCheck(rec, "packages_json"); c == nil || c.Status != "ok" {
		t.Fatalf("./packages.json should be recognized and reconciled ok: %+v", c)
	}
	if c := findCheck(rec, "sha256sums"); c == nil || c.Status != "ok" {
		t.Fatalf("./SHA256SUMS should be recognized and reconciled ok: %+v", c)
	}
	if c := findCheck(rec, "apk_elf_16kb"); c == nil || c.Status != "fail" {
		t.Fatalf("./lib garbage .so should enter the ELF scan and fail: %+v", c)
	}
	if rec.ElfPageAlign == nil || !slices.Contains(rec.ElfPageAlign.Unreadable, "lib/arm64-v8a/libbad.so") {
		t.Fatalf("unreadable ELF list should carry the normalized name: %+v", rec.ElfPageAlign)
	}
}

// TestApkAuditMatchInstalledOutWrittenOnDeviceFailure covers the abort path:
// when device resolution fails, --out must still be written and the report must
// already contain the expect_* checks.
func TestApkAuditMatchInstalledOutWrittenOnDeviceFailure(t *testing.T) {
	apkPath := fixtureGoodAPK(t)
	outPath := filepath.Join(t.TempDir(), "audit-on-device-fail.json")
	r := cli.NewFakeRunner()
	delete(r.Binaries, "adb") // simulate an environment with no adb on PATH
	wantSHA := sha256FileHex(t, apkPath)

	code, env, stdout := runApkAudit(t, r,
		"--apk", apkPath,
		"--match-installed",
		"--expect-package", "com.example.app",
		"--expect-sha256", wantSHA,
		"--out", outPath,
	)
	if code != cli.ExitOffline || env.Error == nil || env.Error.Code != "ADB_NOT_FOUND" {
		t.Fatalf("expected exit 3 ADB_NOT_FOUND, got code=%d env=%+v stdout=%s", code, env.Error, stdout)
	}
	if env.Data.ArtifactPath != outPath {
		t.Fatalf("envelope report should carry artifact path even on device abort: %q", env.Data.ArtifactPath)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("--out file must be written when device resolution fails: %v", err)
	}
	var onDisk ApkAuditReport
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		t.Fatalf("on-disk report invalid: %v", err)
	}
	if len(onDisk.Artifacts) != 1 {
		t.Fatalf("on-disk report missing the local receipt: %+v", onDisk.Artifacts)
	}
	rec := onDisk.Artifacts[0]
	if c := findCheck(rec, "expect_package"); c == nil {
		t.Fatalf("expect_package check must be present in the aborted report: %+v", rec.Checks)
	}
	if c := findCheck(rec, "expect_sha256"); c == nil || c.Status != "ok" {
		t.Fatalf("expect_sha256 check must be present and ok: %+v", c)
	}
	if onDisk.Summary.Total != 1 {
		t.Fatalf("on-disk summary should cover the local artifact: %+v", onDisk.Summary)
	}
}
