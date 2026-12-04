package system

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestReleasePreflight(t *testing.T) {
	file := filepath.Join(t.TempDir(), "release.apk")
	icon := filepath.Join(t.TempDir(), "background.png")
	writeSolidPNG(t, icon, 1024, 1024, color.NRGBA{A: 255}, false)
	raw, err := os.ReadFile(icon)
	if err != nil {
		t.Fatal(err)
	}
	writeZipFixture(t, file, []zipFixtureEntry{{name: "AndroidManifest.xml"}, {name: "res/drawable/icon_3d_layer_0.png", data: raw}, {name: "lib/arm64-v8a/example.so", data: minimalELFFixture(t, 0x4000)}})
	digest := strings.Repeat("ab", 32)
	for _, tc := range []struct {
		name   string
		tools  bool
		signer string
		exit   int
	}{
		{"debug", true, strings.Replace(apkSignerFixture(digest), "CN=Example", "CN=Android Debug", 1), 0},
		{"unsigned", true, "DOES NOT VERIFY", 2}, {"missing", false, "", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cli.NewFakeRunner()
			if tc.tools {
				stubApkTools(t, r, file, apkBadgingFixture()+"\nuses-permission: name='android.permission.CAMERA'\n", tc.signer, cli.CmdResult{})
			}
			app, out, _ := newSystemTestApp(r)
			root := cli.NewRootCommand(app)
			RegisterSystemCommands(root, app)
			root.SetArgs([]string{"apk", "preflight", file, "--json"})
			if code := cli.Execute(root, app); code != tc.exit {
				t.Fatalf("exit %d: %s", code, out)
			}
			var env struct {
				OK   bool
				Data apkPreflight
			}
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			v := env.Data
			if tc.exit == 0 && (!env.OK || !v.DebugSigned || v.CertSHA256 != digest || v.TargetSDK != "35" || len(v.Permissions) != 1 || v.ELF.AlignedCount != 1 || v.Checks[len(v.Checks)-1].Status != "ok") {
				t.Fatalf("report: %+v", v)
			}
			if strings.Contains(out.String(), filepath.Dir(file)) {
				t.Fatal("local path in report")
			}
		})
	}
}

func TestSmokeLifecycle(t *testing.T) {
	for _, mode := range []string{"pass", "batch", "bad-signature", "bad-elf", "bad-png", "launch-fail", "dry", "confirm"} {
		t.Run(mode, func(t *testing.T) {
			file := fixtureGoodAPK(t)
			r := cli.NewFakeRunner()
			signer := apkSignerFixture(strings.Repeat("a1", 32))
			if mode == "bad-signature" {
				signer = "DOES NOT VERIFY"
			}
			if mode == "bad-elf" {
				writeZipFixture(t, file, []zipFixtureEntry{{name: "AndroidManifest.xml"}, {name: "lib/arm64-v8a/sample.so", data: minimalELFFixture(t, 0x1000)}})
			}
			stubApkTools(t, r, file, apkBadgingFixture(), signer, cli.CmdResult{})
			stub := func(part, answer string) { r.StubContains(part, cli.CmdResult{Stdout: answer}, nil) }
			stub("devices -l", "fixture device")
			stub("install -r", "Success")
			stub("am force-stop", "")
			stub("KEYCODE_WAKEUP", "")
			stub("dumpsys power", "mWakefulness=Awake")
			stub("date +%s.%3N", "1800000000.100")
			if mode == "launch-fail" {
				stub("am start", "Error: activity not found")
			} else {
				stub("am start", "Status: ok")
			}
			stub("logcat -d", "")
			stub("pidof", "123")
			stub("dumpsys meminfo", "TOTAL PSS: 12345")
			stub("dumpsys window", "")
			var img bytes.Buffer
			if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 12, 8))); err != nil {
				t.Fatal(err)
			}
			if mode == "bad-png" {
				stub("screencap", "Failed to take take screenshot. Capturing failed.")
			} else {
				stub("screencap", img.String())
			}
			app, out, _ := newSystemTestApp(r)
			root := cli.NewRootCommand(app)
			RegisterSystemCommands(root, app)
			dir := filepath.Join(t.TempDir(), "shots")
			args := []string{"system", "smoke", "--json", "--wait", "0", "--out-dir", dir}
			if mode == "batch" {
				args = append(args, filepath.Join(t.TempDir(), "absent.apk"))
			}
			args = append(args, file)
			exit := 0
			switch mode {
			case "dry":
				args = append(args, "--dry-run")
			case "confirm":
				exit = 4
			default:
				args = append(args, "--confirm")
			}
			if mode == "bad-png" || mode == "launch-fail" {
				exit = 1
			}
			if mode == "batch" || mode == "bad-signature" || mode == "bad-elf" {
				exit = 2
			}
			root.SetArgs(args)
			if code := cli.Execute(root, app); code != exit {
				t.Fatalf("exit %d: %s", code, out)
			}
			if mode == "dry" || mode == "confirm" {
				if len(r.Calls()) != 0 {
					t.Fatal("side effects before confirmation")
				}
				return
			}
			var env struct {
				OK   bool
				Data []smokeResult
			}
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			rows := env.Data
			if mode == "batch" && (len(rows) != 2 || rows[0].Stage != "preflight" || rows[0].Error == "") {
				t.Fatalf("bad batch: %+v", rows)
			}
			last := rows[len(rows)-1]
			calls := r.Calls()
			stops, installs := 0, 0
			for _, c := range calls {
				if strings.Contains(c.CommandLine(), "am force-stop") {
					stops++
				}
				if strings.Contains(c.CommandLine(), "install -r") {
					installs++
				}
			}
			if mode == "bad-signature" || mode == "bad-elf" {
				if last.Stage != "preflight" || last.Error == "" || installs != 0 || stops != 0 {
					t.Fatalf("invalid APK reached device: %+v", last)
				}
				return
			}
			if !last.Stopped || installs != 1 || stops != 2 || !strings.Contains(calls[len(calls)-1].CommandLine(), "am force-stop") {
				t.Fatalf("cleanup calls: %+v", calls)
			}
			if mode == "pass" || mode == "batch" {
				if last.PSSKB != 12345 || last.Screenshot == nil || last.Stage != "complete" {
					t.Fatalf("report: %+v", last)
				}
				if _, err := os.Stat(filepath.Join(dir, last.Screenshot.File)); err != nil {
					t.Fatal(err)
				}
			} else if last.Error == "" || last.Screenshot != nil {
				t.Fatalf("false success: %+v", last)
			}
		})
	}
}

func TestDoctorSleepingWithOfflineTunnel(t *testing.T) {
	r := cli.NewFakeRunner()
	r.StubExact("adb devices -l", cli.CmdResult{Stdout: "fixture device\nbridge.test:5555 offline"}, nil)
	r.StubContains("dumpsys power", cli.CmdResult{Stdout: "mWakefulness=Asleep"}, nil)
	app, out, _ := newSystemTestApp(r)
	root := cli.NewRootCommand(app)
	RegisterDoctorCommand(root, app)
	root.SetArgs([]string{"doctor", "--json"})
	if code := cli.Execute(root, app); code != 0 {
		t.Fatalf("exit %d", code)
	}
	var e struct{ Data DoctorReport }
	if err := json.Unmarshal(out.Bytes(), &e); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range e.Data.Checks {
		if c.Remediation != "" {
			got[c.ID] = c.Status
		}
	}
	if got["wireless_tunnel_offline"] != "offline" || got["screenshot_wakefulness"] != "warn" {
		t.Fatalf("checks: %+v", got)
	}
}
