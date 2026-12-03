package system

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type apkCompareEnvelope struct {
	OK     bool             `json:"ok"`
	Device *cli.DeviceInfo  `json:"device"`
	Data   ApkCompareReport `json:"data"`
	Error  *cli.ErrorDetail `json:"error"`
}

func runApkCompare(t *testing.T, r *cli.FakeRunner, args ...string) (int, apkCompareEnvelope, string) {
	t.Helper()
	app, stdout, _ := newSystemTestApp(r)
	root := cli.NewRootCommand(app)
	RegisterSystemCommands(root, app)
	root.SetArgs(append([]string{"system", "apk-compare", "--ndjson"}, args...))
	code := cli.Execute(root, app)
	var env apkCompareEnvelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid NDJSON envelope %q: %v", stdout.String(), err)
	}
	if strings.Count(stdout.String(), "\n") != 1 {
		t.Fatalf("expected exactly one NDJSON line: %s", stdout.String())
	}
	return code, env, stdout.String()
}

func compareFixturePair(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	a := dir + "/a.apk"
	b := dir + "/b.apk"
	sharedHTML := []byte("<html>same index</html>")
	sharedSo := minimalELFFixture(t, 0x4000)
	writeZipFixture(t, a, []zipFixtureEntry{
		{name: "assets/spatial-web/index.html", data: sharedHTML},
		{name: "assets/spatial-web/app.js", data: []byte("console.log('a version')")},
		{name: "lib/arm64-v8a/libcore.so", data: sharedSo},
		{name: "only-a.txt", data: []byte("a-only")},
	})
	writeZipFixture(t, b, []zipFixtureEntry{
		{name: "assets/spatial-web/index.html", data: sharedHTML},
		{name: "assets/spatial-web/app.js", data: []byte("console.log('b version changed')")},
		{name: "lib/arm64-v8a/libcore.so", data: sharedSo},
		{name: "only-b.txt", data: []byte("b-only")},
	})
	return a, b
}

func TestApkComparePrefixMismatchExit1(t *testing.T) {
	a, b := compareFixturePair(t)
	r := cli.NewFakeRunner()
	code, env, stdout := runApkCompare(t, r, a, b, "--prefix", "assets/spatial-web", "--prefix", "lib")
	if code != cli.ExitRuntime || env.OK || env.Error == nil || env.Error.Code != "APK_CONTENT_MISMATCH" {
		t.Fatalf("expected exit 1 APK_CONTENT_MISMATCH, got code=%d env=%+v stdout=%s", code, env.Error, stdout)
	}
	d := env.Data
	if d.Match || d.Compared != 3 || d.SameCount != 2 || d.ChangedCount != 1 || d.OnlyInA != 0 || d.OnlyInB != 0 || d.DifferenceCount != 1 {
		t.Fatalf("unexpected prefix compare counts: %+v", d)
	}
	if len(d.Differences) != 1 || d.Differences[0].Name != "assets/spatial-web/app.js" || d.Differences[0].Kind != "changed" {
		t.Fatalf("unexpected differences: %+v", d.Differences)
	}
	if len(r.Calls()) != 0 {
		t.Fatalf("compare is pure host logic and must not spawn subprocesses: %+v", r.Calls())
	}
}

func TestApkCompareIdenticalPrefixesExit0(t *testing.T) {
	dir := t.TempDir()
	a := dir + "/same-a.apk"
	b := dir + "/same-b.apk"
	entries := []zipFixtureEntry{
		{name: "assets/spatial-web/index.html", data: []byte("same")},
		{name: "lib/arm64-v8a/libcore.so", data: minimalELFFixture(t, 0x4000)},
	}
	writeZipFixture(t, a, append(append([]zipFixtureEntry{}, entries...), zipFixtureEntry{name: "root-a.txt", data: []byte("a")}))
	writeZipFixture(t, b, append(append([]zipFixtureEntry{}, entries...), zipFixtureEntry{name: "root-b.txt", data: []byte("b")}))
	r := cli.NewFakeRunner()
	code, env, _ := runApkCompare(t, r, a, b, "--prefix", "assets/spatial-web", "--prefix", "lib")
	if code != cli.ExitOK || !env.OK || env.Error != nil {
		t.Fatalf("expected identical prefixes success, got %d %+v", code, env.Error)
	}
	if !env.Data.Match || env.Data.SameCount != 2 || env.Data.DifferenceCount != 0 {
		t.Fatalf("expected match on prefixed entries: %+v", env.Data)
	}
}

func TestApkCompareAllEntriesListsFirstFour(t *testing.T) {
	a, b := compareFixturePair(t)
	r := cli.NewFakeRunner()
	code, env, _ := runApkCompare(t, r, a, b)
	if code != cli.ExitRuntime || env.Error == nil || env.Error.Code != "APK_CONTENT_MISMATCH" {
		t.Fatalf("expected mismatch exit 1, got %d %+v", code, env.Error)
	}
	d := env.Data
	if d.Compared != 5 || d.SameCount != 2 || d.ChangedCount != 1 || d.OnlyInA != 1 || d.OnlyInB != 1 || d.DifferenceCount != 3 {
		t.Fatalf("unexpected full compare counts: %+v", d)
	}
	wantNames := []string{"assets/spatial-web/app.js", "only-a.txt", "only-b.txt"}
	if len(d.Differences) != 3 {
		t.Fatalf("expected all 3 diffs (under cap 4), got %+v", d.Differences)
	}
	for i, want := range wantNames {
		if d.Differences[i].Name != want {
			t.Fatalf("diff[%d]=%q want %q (sorted)", i, d.Differences[i].Name, want)
		}
	}
}

func TestApkCompareCapsDifferencesAtFour(t *testing.T) {
	dir := t.TempDir()
	a := dir + "/a.zip"
	b := dir + "/b.zip"
	var ea, eb []zipFixtureEntry
	for i := 0; i < 6; i++ {
		name := "dir/file-" + string(rune('a'+i)) + ".txt"
		ea = append(ea, zipFixtureEntry{name: name, data: []byte("a-" + name)})
		eb = append(eb, zipFixtureEntry{name: name, data: []byte("b-" + name)})
	}
	writeZipFixture(t, a, ea)
	writeZipFixture(t, b, eb)
	r := cli.NewFakeRunner()
	_, env, _ := runApkCompare(t, r, a, b)
	if env.Data.DifferenceCount != 6 || len(env.Data.Differences) != apkCompareMaxDiffs {
		t.Fatalf("expected total 6 and capped 4, got total=%d listed=%d", env.Data.DifferenceCount, len(env.Data.Differences))
	}
}

func TestApkCompareInputErrors(t *testing.T) {
	existing := filepath.Join(t.TempDir(), "a.apk")
	writeZipFixture(t, existing, []zipFixtureEntry{{name: "x.txt", data: []byte("x")}})
	plain := filepath.Join(t.TempDir(), "plain.apk")
	if err := os.WriteFile(plain, []byte("not a zip"), 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing.apk")

	tests := []struct {
		name string
		args []string
		code int
		err  string
	}{
		{"missing file", []string{missing, existing}, cli.ExitValidation, "APK_COMPARE_FILE_NOT_FOUND"},
		{"not archive", []string{plain, existing}, cli.ExitValidation, "APK_COMPARE_NOT_ARCHIVE"},
		{"too few args", []string{existing}, cli.ExitValidation, "INVALID_USAGE"},
		{"too many args", []string{existing, existing, existing}, cli.ExitValidation, "INVALID_USAGE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := cli.NewFakeRunner()
			code, env, _ := runApkCompare(t, r, tt.args...)
			if code != tt.code || env.Error == nil || env.Error.Code != tt.err {
				t.Fatalf("wanted code=%d error=%s, got code=%d env=%+v", tt.code, tt.err, code, env.Error)
			}
		})
	}
}
