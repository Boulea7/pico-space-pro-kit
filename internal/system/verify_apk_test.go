package system

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type verifyAPKEnvelope struct {
	OK     bool             `json:"ok"`
	Device *cli.DeviceInfo  `json:"device"`
	Data   apkVerification  `json:"data"`
	Error  *cli.ErrorDetail `json:"error"`
}

func runVerifyAPK(t *testing.T, runner *cli.FakeRunner, args ...string) (int, verifyAPKEnvelope) {
	t.Helper()
	app, stdout, _ := newSystemTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterSystemCommands(root, app)
	root.SetArgs(append([]string{"system", "verify-apk", "--ndjson"}, args...))
	code := cli.Execute(root, app)
	var env verifyAPKEnvelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil || strings.Count(stdout.String(), "\n") != 1 {
		t.Fatalf("expected one NDJSON envelope, got %q (%v)", stdout.String(), err)
	}
	return code, env
}

func sampleAPK(t *testing.T, name string) (string, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	body := []byte("sample bytes for " + name)
	if err := os.WriteFile(p, body, 0600); err != nil {
		t.Fatal(err)
	}
	return p, fmt.Sprintf("%x", sha256.Sum256(body))
}

func TestVerifyAPKMultipleBuildsOnSelectedAlias(t *testing.T) {
	fileA, shaA := sampleAPK(t, "app,one.apk")
	fileB, shaB := sampleAPK(t, "app two.apk")
	r := cli.NewFakeRunner()
	const wireless = "sample._adb-tls-connect._tcp"
	const shell = "adb -s " + wireless + " shell "
	r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample-usb device\n" + wireless + " device"}, nil)
	r.StubExact(shell+"pm path --user current org.example.one", cli.CmdResult{
		Stdout: "package:/data/app/one/base.apk\r\npackage:/data/app/one/split_config.en.apk\r\n",
	}, nil)
	r.StubExact(shell+"sha256sum < '/data/app/one/base.apk'", cli.CmdResult{Stdout: strings.ToUpper(shaA) + "  -"}, nil)
	r.StubExact(shell+"pm path --user current org.example.two", cli.CmdResult{
		Stdout: "package:/product/app/Reader's App/Reader.apk",
	}, nil)
	r.StubExact(shell+`sha256sum < '/product/app/Reader'\''s App/Reader.apk'`, cli.CmdResult{Stdout: shaB}, nil)
	code, env := runVerifyAPK(t, r, "-s", wireless, "--package", "org.example.one", "--apk", fileA, "--package", "org.example.two", "--apk", fileB)
	if code != cli.ExitOK || !env.OK || env.Device == nil || env.Device.Transport != "wifi" ||
		env.Data.Scope != "base_apk" || env.Data.SignatureVerification != "not_checked" || len(env.Data.Packages) != 2 {
		t.Fatalf("unexpected verification envelope: %d %+v", code, env)
	}
	a, b := env.Data.Packages[0], env.Data.Packages[1]
	if a.Status != "base_match" || a.LocalSHA256 != shaA || a.InstalledBaseSHA256 != shaA || a.UncheckedSplits != 1 ||
		b.Status != "base_match" || b.LocalSHA256 != shaB || b.InstalledBaseSHA256 != shaB || b.UncheckedSplits != 0 {
		t.Fatalf("unexpected package receipts: %+v", env.Data.Packages)
	}
	if calls := r.Calls(); len(calls) != 7 {
		t.Fatalf("wanted one selection, two path reads and one base hash per package: %+v", calls)
	}
}

func TestVerifyAPKDeviceReadFailures(t *testing.T) {
	file, sha := sampleAPK(t, "app.apk")
	const pkg = "org.example.app"
	const lookup = "adb -s sample shell pm path --user current " + pkg
	const digest = "adb -s sample shell sha256sum < '/data/app/p/base.apk'"
	listing := cli.CmdResult{Stdout: "package:/data/app/p/base.apk"}
	different := strings.Repeat("0", 64)
	tests := []struct {
		name      string
		paths     cli.CmdResult
		hash      cli.CmdResult
		wantExit  int
		wantError string
	}{
		{"not installed", cli.CmdResult{ExitCode: 1}, cli.CmdResult{}, cli.ExitValidation, "PACKAGE_NOT_INSTALLED"},
		{"query denied", cli.CmdResult{ExitCode: 255, Stderr: "java.lang.SecurityException: Permission Denial"}, cli.CmdResult{}, cli.ExitAuthOrConfirm, "APK_READ_DENIED"},
		{"package manager failed", cli.CmdResult{ExitCode: 1, Stderr: "Can't find service: package"}, cli.CmdResult{}, cli.ExitRuntime, "APK_PATH_QUERY_FAILED"},
		{"incomplete path list", cli.CmdResult{Stdout: listing.Stdout + "\npackage:relative.apk"}, cli.CmdResult{}, cli.ExitRuntime, "INVALID_APK_PATHS"},
		{"empty successful response", cli.CmdResult{}, cli.CmdResult{}, cli.ExitRuntime, "INVALID_APK_PATHS"},
		{"not an APK", cli.CmdResult{Stdout: "package:/apex/module.apex"}, cli.CmdResult{}, cli.ExitRuntime, "INVALID_APK_PATHS"},
		{"base unreadable", listing, cli.CmdResult{ExitCode: 1, Stderr: "cannot open base.apk: Permission denied"}, cli.ExitAuthOrConfirm, "APK_READ_DENIED"},
		{"hash utility failed", listing, cli.CmdResult{ExitCode: 127, Stderr: "sha256sum: not found"}, cli.ExitRuntime, "APK_HASH_FAILED"},
		{"ADB disconnected", listing, cli.CmdResult{ExitCode: 1, Stderr: "error: device offline"}, cli.ExitOffline, "DEVICE_OFFLINE"},
		{"ADB transport closed", cli.CmdResult{ExitCode: 1, Stderr: "error: closed"}, cli.CmdResult{}, cli.ExitOffline, "DEVICE_OFFLINE"},
		{"malformed digest", listing, cli.CmdResult{Stdout: strings.Repeat("x", 64) + "  -"}, cli.ExitRuntime, "INVALID_DEVICE_DIGEST"},
		{"extra digest output", listing, cli.CmdResult{Stdout: sha + "  -\ntruncated"}, cli.ExitRuntime, "INVALID_DEVICE_DIGEST"},
		{"failed command with plausible digest", listing, cli.CmdResult{ExitCode: 1, Stdout: sha + "  -"}, cli.ExitRuntime, "APK_HASH_FAILED"},
		{"different build", listing, cli.CmdResult{Stdout: different + "  -"}, cli.ExitConflict, "APK_HASH_MISMATCH"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := cli.NewFakeRunner()
			r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
			for line, response := range map[string]cli.CmdResult{lookup: tt.paths, digest: tt.hash} {
				var err error
				if response.ExitCode != 0 {
					err = errors.New("remote command failed")
				}
				r.StubExact(line, response, err)
			}
			code, env := runVerifyAPK(t, r, "--package", pkg, "--apk", file)
			if code != tt.wantExit || env.OK || env.Error == nil || env.Error.Code != tt.wantError || len(env.Data.Packages) != 1 {
				t.Fatalf("unexpected failure: %d %+v", code, env)
			}
			got := env.Data.Packages[0]
			if got.Error == nil || got.Error.Code != tt.wantError || got.LocalSHA256 != sha {
				t.Fatalf("unexpected package result: %+v", got)
			}
			if tt.wantError == "APK_HASH_MISMATCH" {
				if got.Status != "base_mismatch" || got.InstalledBaseSHA256 != different {
					t.Fatalf("missing conflicting hashes: %+v", got)
				}
			} else if got.Status != "not_compared" || got.InstalledBaseSHA256 != "" {
				t.Fatalf("claimed comparison with incomplete evidence: %+v", got)
			}
		})
	}
}

func TestVerifyAPKBatchStopsAtTransportLoss(t *testing.T) {
	file, _ := sampleAPK(t, "app.apk")
	r := cli.NewFakeRunner()
	r.StubExact("adb devices -l", cli.CmdResult{Stdout: "sample device"}, nil)
	const shell = "adb -s sample shell "
	r.StubExact(shell+"pm path --user current org.example.one", cli.CmdResult{Stdout: "package:/data/app/one/base.apk"}, nil)
	r.StubExact(shell+"sha256sum < '/data/app/one/base.apk'", cli.CmdResult{Stdout: strings.Repeat("0", 64)}, nil)
	r.StubExact(shell+"pm path --user current org.example.two", cli.CmdResult{ExitCode: 1, Stderr: "error: closed"}, errors.New("transport closed"))
	code, env := runVerifyAPK(t, r, "--apk", file, "--package", "org.example.one",
		"--apk", file, "--package", "org.example.two", "--apk", file, "--package", "org.example.three")
	if code != cli.ExitOffline || env.Error == nil || env.Error.Code != "DEVICE_OFFLINE" ||
		len(env.Data.Packages) != 3 || len(r.Calls()) != 5 {
		t.Fatalf("unexpected partial batch: %d %+v", code, env)
	}
	p := env.Data.Packages
	if p[0].Status != "base_mismatch" || p[1].Error == nil || p[1].Error.Code != "DEVICE_OFFLINE" || p[2].Status != "not_compared" {
		t.Fatalf("inaccurate partial receipts: %+v", p)
	}
}

func TestVerifyAPKRejectsChangingInstall(t *testing.T) {
	file, sha := sampleAPK(t, "app.apk")
	for _, second := range []cli.CmdResult{{Stdout: "package:/data/app/new/base.apk"}, {ExitCode: 1}} {
		r := cli.NewFakeRunner()
		pathQueries := 0
		r.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
			switch {
			case name == "adb" && slices.Equal(args, []string{"devices", "-l"}):
				return cli.CmdResult{Stdout: "sample device"}, nil
			case slices.Equal(args, []string{"-s", "sample", "shell", "pm path --user current org.example.app"}):
				pathQueries++
				if pathQueries == 1 {
					return cli.CmdResult{Stdout: "package:/data/app/old/base.apk"}, nil
				}
				if second.ExitCode != 0 {
					return second, errors.New("package removed")
				}
				return second, nil
			case slices.Equal(args, []string{"-s", "sample", "shell", "sha256sum < '/data/app/old/base.apk'"}):
				return cli.CmdResult{Stdout: sha + "  -"}, nil
			default:
				t.Fatalf("unexpected command %s %v", name, args)
				return cli.CmdResult{}, nil
			}
		}
		code, env := runVerifyAPK(t, r, "--package", "org.example.app", "--apk", file)
		if code != cli.ExitConflict || env.Error == nil || env.Error.Code != "APK_INSTALL_CHANGED" ||
			env.Data.Packages[0].Status != "not_compared" || env.Data.Packages[0].InstalledBaseSHA256 != "" {
			t.Fatalf("changed install produced an invalid receipt: %+v", env)
		}
	}
}

func TestVerifyAPKDeviceSelectionAndLocalErrors(t *testing.T) {
	file, _ := sampleAPK(t, "app.apk")
	for _, test := range []struct{ devices, want string }{
		{"a device\nb device", "MULTIPLE_DEVICES"},
		{"a offline", "NO_DEVICE"},
		{"a unauthorized", "ADB_UNAUTHORIZED"},
	} {
		r := cli.NewFakeRunner()
		r.StubExact("adb devices -l", cli.CmdResult{Stdout: test.devices}, nil)
		_, env := runVerifyAPK(t, r, "--package", "org.example.app", "--apk", file)
		if env.OK || env.Error == nil || env.Error.Code != test.want || len(r.Calls()) != 1 {
			t.Fatalf("unexpected result for unavailable target %q: %+v", test.want, env)
		}
	}
	for _, args := range [][]string{
		{},
		{"--package", "org.example.one", "--package", "org.example.two", "--apk", file},
		{"--package", "bad id", "--apk", file},
		{"--package", "org.example.app", "--apk", filepath.Join(t.TempDir(), "missing.apk")},
		{"--package", "org.example.app", "--apk", t.TempDir()},
	} {
		r := cli.NewFakeRunner()
		code, env := runVerifyAPK(t, r, args...)
		if code != cli.ExitValidation || env.OK || len(r.Calls()) != 0 {
			t.Fatalf("invalid input reached ADB: %d %+v", code, env)
		}
	}
}
