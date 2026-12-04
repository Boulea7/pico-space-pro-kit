package system

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const sampleLauncherPackage = "org.example.viewer"

const sampleVersionDump = `Activity Resolver Table:
  versionCode=999

Packages:
  Package [org.example.viewer] (f00):
    versionCode=123 minSdk=30 targetSdk=35
    versionName=1.2.3 public preview
    User 10: installed=true hidden=false
  Package [org.example.other] (f01):
    versionCode=666
    versionName=unrelated

Hidden system packages:
  Package [org.example.viewer] (f02):
    versionCode=12
    versionName=0.1
`

func TestVerifyAPKLauncherReceipts(t *testing.T) {
	file, sha := sampleAPK(t, "public local fixture.apk")
	different := strings.Repeat("0", 64)
	for _, tc := range []struct {
		name, requestedUser, reportedUser, digest, resolve string
		expectedExit                                       int
		errorCode, byteStatus, launcherStatus              string
		explicitFlags, missing, split                      bool
	}{
		{name: "normal current user", reportedUser: "10", digest: sha, resolve: "priority=0 preferredOrder=0 match=0x108000\norg.example.viewer/.MainActivity", byteStatus: "base_match", launcherStatus: "resolved"},
		{name: "explicit Android user and flags", requestedUser: "0", reportedUser: "0", digest: sha, resolve: "org.example.viewer/org.example.viewer.ui.Home$Alias", byteStatus: "base_match", launcherStatus: "resolved", explicitFlags: true},
		{name: "matched base with unverified split", reportedUser: "10", digest: sha, resolve: "org.example.viewer/.Viewer", byteStatus: "base_match", launcherStatus: "resolved", split: true},
		{name: "no launcher", reportedUser: "10", digest: sha, resolve: "No activity found", expectedExit: cli.ExitConflict, errorCode: "APK_LAUNCHER_MISSING", byteStatus: "base_match", launcherStatus: "absent"},
		{name: "system chooser", reportedUser: "10", digest: sha, resolve: "android/com.android.internal.app.ResolverActivity", expectedExit: cli.ExitConflict, errorCode: "APK_LAUNCHER_AMBIGUOUS", byteStatus: "base_match", launcherStatus: "system_chooser"},
		{name: "other component", reportedUser: "10", digest: sha, resolve: "org.example.other/.Main", expectedExit: cli.ExitRuntime, errorCode: "APK_LAUNCHER_UNRECOGNIZED", byteStatus: "base_match"},
		{name: "digest mismatch", reportedUser: "10", digest: different, resolve: "org.example.viewer/.Main", expectedExit: cli.ExitConflict, errorCode: "APK_HASH_MISMATCH", byteStatus: "base_mismatch", launcherStatus: "resolved"},
		{name: "missing for pinned user", reportedUser: "10", missing: true, expectedExit: cli.ExitValidation, errorCode: "PACKAGE_NOT_INSTALLED", byteStatus: "not_compared"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cli.NewFakeRunner()
			r.StubExact("adb devices -l", cli.CmdResult{Stdout: "test-device device"}, nil)
			shell := "adb -s test-device shell "
			r.StubExact(shell+"am get-current-user", cli.CmdResult{Stdout: tc.reportedUser}, nil)
			cmd := shell + "pm path --user " + tc.reportedUser + " " + sampleLauncherPackage
			if tc.missing {
				r.StubExact(cmd, cli.CmdResult{ExitCode: 1}, errors.New("not installed"))
			} else {
				paths := "package:/data/app/fixture/base.apk"
				if tc.split {
					paths += "\npackage:/data/app/fixture/split_config.en.apk"
				}
				r.StubExact(cmd, cli.CmdResult{Stdout: paths}, nil)
				r.StubExact(shell+"sha256sum < '/data/app/fixture/base.apk'", cli.CmdResult{Stdout: tc.digest + "  -"}, nil)
				r.StubExact(shell+"dumpsys package "+sampleLauncherPackage, cli.CmdResult{Stdout: sampleVersionDump}, nil)
				r.StubExact(shell+"cmd package resolve-activity --brief --user "+tc.reportedUser+" -a android.intent.action.MAIN -c android.intent.category.LAUNCHER -p "+sampleLauncherPackage, cli.CmdResult{Stdout: tc.resolve}, nil)
			}
			args := []string{sampleLauncherPackage, file}
			if tc.explicitFlags {
				args = []string{"--package", sampleLauncherPackage, "--apk", file, "--launcher"}
			}
			if tc.requestedUser != "" {
				args = append(args, "--user", tc.requestedUser)
			}
			code, env := runVerifyAPK(t, r, args...)
			if code != tc.expectedExit || env.OK != (code == 0) || env.Data.AndroidUser == nil || fmt.Sprint(*env.Data.AndroidUser) != tc.reportedUser || env.Data.SignatureVerification != "not_checked" {
				t.Fatalf("wrong receipt %d %+v", code, env)
			}
			check := env.Data.Packages[0]
			if check.Status != tc.byteStatus || (check.UncheckedSplits > 0) != tc.split || tc.errorCode != "" && (env.Error == nil || env.Error.Code != tc.errorCode) {
				t.Fatalf("unexpected per-package evidence %+v", env)
			}
			if !tc.missing && (check.InstalledVersion == nil || check.InstalledVersion.Code != "123" || check.InstalledVersion.Name != "1.2.3 public preview") {
				t.Fatalf("wrong active version: %+v", check)
			}
			if tc.launcherStatus != "" && (check.Launcher == nil || check.Launcher.Status != tc.launcherStatus) {
				t.Fatalf("wrong launcher: %+v", check)
			}
			for _, call := range r.Calls() {
				if strings.Contains(call.CommandLine(), "am start") || strings.Contains(call.CommandLine(), "monkey") || strings.Contains(call.CommandLine(), " install ") || tc.requestedUser != "" && strings.Contains(call.CommandLine(), "get-current-user") {
					t.Fatal("unexpected state mutation or user query")
				}
			}
		})
	}
}

func TestVerifyAPKLauncherRejectsBadInputBeforeADB(t *testing.T) {
	file, _ := sampleAPK(t, "viewer.apk")
	for _, args := range [][]string{{"only-one"}, {"org.example.app", file, "--package", "org.example.other"}, {sampleLauncherPackage, file, "--user", "all"}, {sampleLauncherPackage, file, "--user", "10;id"}, {sampleLauncherPackage, file, "--user", "-1"}} {
		r := cli.NewFakeRunner()
		code, env := runVerifyAPK(t, r, args...)
		if code != cli.ExitValidation || env.OK || len(r.Calls()) != 0 {
			t.Fatalf("invalid arguments reached device: %+v %d", args, code)
		}
	}
}

func TestVerifyAPKLauncherRejectsPackageReplacement(t *testing.T) {
	file, sha := sampleAPK(t, "public.apk")
	r := cli.NewFakeRunner()
	reads := 0
	r.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name != "adb" {
			return cli.CmdResult{}, errors.New("unexpected executable")
		}
		if slices.Equal(args, []string{"devices", "-l"}) {
			return cli.CmdResult{Stdout: "test-device device"}, nil
		}
		if len(args) != 4 {
			return cli.CmdResult{}, errors.New("unexpected device command")
		}
		switch v := args[3]; {
		case strings.HasPrefix(v, "pm path"):
			reads++
			return cli.CmdResult{Stdout: fmt.Sprintf("package:/data/app/revision%d/base.apk", reads)}, nil
		case strings.HasPrefix(v, "sha256sum"):
			return cli.CmdResult{Stdout: sha}, nil
		case strings.HasPrefix(v, "dumpsys package"):
			return cli.CmdResult{Stdout: sampleVersionDump}, nil
		case strings.HasPrefix(v, "cmd package resolve-activity"):
			return cli.CmdResult{Stdout: "org.example.viewer/.Real"}, nil
		default:
			return cli.CmdResult{}, errors.New("unexpected device command")
		}
	}
	code, env := runVerifyAPK(t, r, sampleLauncherPackage, file, "--user", "0")
	check := env.Data.Packages[0]
	if code != cli.ExitConflict || env.Error.Code != "APK_INSTALL_CHANGED" || check.InstalledVersion != nil || check.Launcher != nil || check.InstalledBaseSHA256 != "" {
		t.Fatalf("reported details from two revisions: %+v", env)
	}
}
