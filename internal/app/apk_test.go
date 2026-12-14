package app

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const aapt2BadgingFixture = "" +
	"package: name='com.demo.app' versionCode='10' versionName='1.0.0' platformBuildVersionName='16'\n" +
	"sdkVersion:'35'\n" +
	"targetSdkVersion:'35'\n" +
	"launchable-activity: name='com.demo.app.MainActivity'  label='Demo' icon=''\n"

func TestParseAAPT2Badging(t *testing.T) {
	info, ok := ParseAAPT2Badging(aapt2BadgingFixture)
	if !ok {
		t.Fatal("expected parse ok")
	}
	if info.Package != "com.demo.app" || info.VersionCode != 10 || info.VersionName != "1.0.0" {
		t.Fatalf("badging parse wrong: %+v", info)
	}
	if info.LaunchActivity != "com.demo.app.MainActivity" {
		t.Fatalf("launch activity wrong: %q", info.LaunchActivity)
	}
	if _, ok := ParseAAPT2Badging("nothing useful\n"); ok {
		t.Fatal("expected failure on unrelated output")
	}
}

func TestParseAPKAnalyzerSummary(t *testing.T) {
	pkg, vn, vc, ok := ParseAPKAnalyzerSummary("com.demo.app\t10\t1.0.0\n")
	if !ok || pkg != "com.demo.app" || vn != "1.0.0" || vc != 10 {
		t.Fatalf("summary parse wrong: %q %q %d %v", pkg, vn, vc, ok)
	}
	// Homebrew wrapper may emit leading noise lines.
	noise := "WARNING: some sdk note\ncom.example.persona.spacepro\t1\tV1.0.0\n"
	pkg, vn, vc, ok = ParseAPKAnalyzerSummary(noise)
	if !ok || pkg != "com.example.persona.spacepro" || vn != "V1.0.0" || vc != 1 {
		t.Fatalf("noisy summary parse wrong: %q %q %d %v", pkg, vn, vc, ok)
	}
	if _, _, _, ok := ParseAPKAnalyzerSummary("Verb must be one of:\n"); ok {
		t.Fatal("usage text should not parse")
	}
}

func TestParseManifestText(t *testing.T) {
	pkg, vn, vc := ParseManifestText([]byte(demoManifestXML))
	if pkg != "com.demo.app" || vn != "1.0.0" || vc != 10 {
		t.Fatalf("text manifest parse wrong: %q %q %d", pkg, vn, vc)
	}
	// Regex fallback for a manifest without namespace-aware XML attributes.
	raw := []byte(`<manifest package="com.regex.app" android:versionCode="7" android:versionName="2.1">`)
	pkg, vn, vc = ParseManifestText(raw)
	if pkg != "com.regex.app" || vn != "2.1" || vc != 7 {
		t.Fatalf("regex manifest parse wrong: %q %q %d", pkg, vn, vc)
	}
}

// buildAXMLStringPool constructs a minimal binary AXML document containing one
// string-pool chunk with the given strings (UTF-8 or UTF-16).
func buildAXMLStringPool(t *testing.T, pool []string, utf8 bool) []byte {
	t.Helper()
	var data []byte

	// Encode string payloads and offsets relative to the string data block.
	var payload []byte
	offsets := make([]uint32, len(pool))
	for i, s := range pool {
		offsets[i] = uint32(len(payload))
		if utf8 {
			payload = appendPoolLen(payload, len([]rune(s)))
			payload = appendPoolLen(payload, len(s))
			payload = append(payload, []byte(s)...)
			payload = append(payload, 0x00)
		} else {
			payload = appendPoolLen(payload, len(s))
			for _, r := range s {
				b := make([]byte, 2)
				binary.LittleEndian.PutUint16(b, uint16(r))
				payload = append(payload, b...)
			}
			payload = append(payload, 0x00, 0x00)
		}
	}

	headerSize := uint32(28)
	offsetsBytes := len(pool) * 4
	stringsStart := headerSize + uint32(offsetsBytes)
	chunkSize := stringsStart + uint32(len(payload))
	poolChunk := make([]byte, 0, int(chunkSize))
	poolChunk = appendU16(poolChunk, 0x0001) // RES_STRING_POOL_TYPE
	poolChunk = appendU16(poolChunk, 28)     // headerSize
	poolChunk = appendU32(poolChunk, chunkSize)
	poolChunk = appendU32(poolChunk, uint32(len(pool))) // stringCount
	poolChunk = appendU32(poolChunk, 0)                 // styleCount
	flags := uint32(0)
	if utf8 {
		flags = 1 << 8
	}
	poolChunk = appendU32(poolChunk, flags)
	poolChunk = appendU32(poolChunk, stringsStart)
	poolChunk = appendU32(poolChunk, 0) // stylesStart
	for _, off := range offsets {
		poolChunk = appendU32(poolChunk, off)
	}
	poolChunk = append(poolChunk, payload...)

	xmlHeader := appendU16(nil, 0x0003) // RES_XML_TYPE
	xmlHeader = appendU16(xmlHeader, 8) // headerSize
	xmlHeader = appendU32(xmlHeader, uint32(8+len(poolChunk)))
	data = append(data, xmlHeader...)
	data = append(data, poolChunk...)
	return data
}

func appendPoolLen(b []byte, n int) []byte {
	if n < 0x80 {
		return append(b, byte(n))
	}
	return append(b, byte(0x80|(n>>8)), byte(n&0xff))
}

func appendU16(b []byte, v uint16) []byte {
	tmp := make([]byte, 2)
	binary.LittleEndian.PutUint16(tmp, v)
	return append(b, tmp...)
}

func appendU32(b []byte, v uint32) []byte {
	tmp := make([]byte, 4)
	binary.LittleEndian.PutUint32(tmp, v)
	return append(b, tmp...)
}

func TestExtractAXMLStringsRoundTrip(t *testing.T) {
	pool := []string{"com.demo.app", "1.0.0", "com.demo.app.MainActivity", "android.permission.CAMERA", "Demo"}
	for _, utf8 := range []bool{true, false} {
		t.Run(map[bool]string{true: "utf8", false: "utf16"}[utf8], func(t *testing.T) {
			data := buildAXMLStringPool(t, pool, utf8)
			got := ExtractAXMLStrings(data)
			if !reflect.DeepEqual(got, pool) {
				t.Fatalf("ExtractAXMLStrings = %#v, want %#v", got, pool)
			}
			pkg, vn := IdentifyManifestStrings(got)
			if pkg != "com.demo.app" {
				t.Fatalf("identified package = %q", pkg)
			}
			if vn != "1.0.0" {
				t.Fatalf("identified version = %q", vn)
			}
		})
	}
}

func TestExtractAXMLStringsMalformed(t *testing.T) {
	if got := ExtractAXMLStrings([]byte("not an axml")); got != nil {
		t.Fatalf("expected nil for non-XML, got %v", got)
	}
	if got := ExtractAXMLStrings(nil); got != nil {
		t.Fatalf("expected nil for empty, got %v", got)
	}
}

func TestInspectAPKZipTextManifestFallback(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	runner := cli.NewFakeRunner() // no aapt2/apkanalyzer binaries -> zip fallback
	info, err := InspectAPK(context.Background(), runner, apk)
	if err != nil {
		t.Fatalf("InspectAPK error: %v", err)
	}
	if info.Tool != "zip-manifest" || info.Package != "com.demo.app" ||
		info.VersionName != "1.0.0" || info.VersionCode != 10 {
		t.Fatalf("zip fallback info wrong: %+v", info)
	}
	if info.SizeBytes <= 0 {
		t.Fatal("expected size populated")
	}
}

func TestInspectAPKUsesAAPT2(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	runner := cli.NewFakeRunner()
	runner.Binaries["aapt2"] = "/usr/local/bin/aapt2"
	runner.StubExact("aapt2 dump badging "+apk, cli.CmdResult{Stdout: aapt2BadgingFixture}, nil)

	info, err := InspectAPK(context.Background(), runner, apk)
	if err != nil {
		t.Fatalf("InspectAPK error: %v", err)
	}
	if info.Tool != "aapt2" || info.Package != "com.demo.app" || info.LaunchActivity != "com.demo.app.MainActivity" {
		t.Fatalf("aapt2 path info wrong: %+v", info)
	}
	calls := runner.Calls()
	if len(calls) != 1 || calls[0].Name != "aapt2" {
		t.Fatalf("expected one aapt2 call, got %+v", calls)
	}
}

func TestInspectAPKUsesAPKAnalyzer(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	runner := cli.NewFakeRunner()
	runner.Binaries["apkanalyzer"] = "/opt/homebrew/bin/apkanalyzer"
	runner.StubExact("apkanalyzer apk summary "+apk, cli.CmdResult{Stdout: "com.demo.app\t10\t1.0.0\n"}, nil)

	info, err := InspectAPK(context.Background(), runner, apk)
	if err != nil {
		t.Fatalf("InspectAPK error: %v", err)
	}
	if info.Tool != "apkanalyzer" || info.Package != "com.demo.app" || info.VersionCode != 10 {
		t.Fatalf("apkanalyzer path info wrong: %+v", info)
	}
}

func TestInspectAPKMissingFileExit2(t *testing.T) {
	runner := cli.NewFakeRunner()
	_, err := InspectAPK(context.Background(), runner, filepath.Join(t.TempDir(), "nope.apk"))
	if err == nil {
		t.Fatal("expected error for missing APK")
	}
	ce := cli.AsCLIError(err)
	if ce.ExitCode != cli.ExitValidation || ce.Detail.Code != "LOCAL_APK_UNREADABLE" {
		t.Fatalf("expected LOCAL_APK_UNREADABLE exit 2, got %+v", ce.Detail)
	}
}

func TestInspectAPKInvalidZipExit2(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notzip.apk")
	if err := os.WriteFile(path, []byte("this is not a zip or apk"), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := cli.NewFakeRunner()
	_, err := InspectAPK(context.Background(), runner, path)
	if err == nil {
		t.Fatal("expected error for non-zip APK")
	}
	ce := cli.AsCLIError(err)
	if ce.ExitCode != cli.ExitValidation || ce.Detail.Code != "APK_INVALID" {
		t.Fatalf("expected APK_INVALID exit 2, got %+v", ce.Detail)
	}
}
