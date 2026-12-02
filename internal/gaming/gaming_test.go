package gaming

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &out,
		ErrOut:      &errOut,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
	}
	return app, &out, &errOut
}

func TestGamingAuditParsesHIDKeylayoutsAndUVC(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001             device usb:1-1 model:SpacePro\n",
	}, nil)
	runner.StubContains("/proc/config.gz", cli.CmdResult{
		Stdout: strings.Join([]string{
			"CONFIG_HID_PLAYSTATION=y",
			"CONFIG_PLAYSTATION_FF=y",
			"CONFIG_JOYSTICK_XPAD=y",
			"CONFIG_USB_VIDEO_CLASS=y",
			"CONFIG_MEDIA_USB_SUPPORT=y",
		}, "\n"),
	}, nil)
	runner.StubContains("/sys/bus/hid/drivers", cli.CmdResult{
		Stdout: "playstation sony nintendo hid-steam apple wacom\n",
	}, nil)
	runner.StubContains("keylayout", cli.CmdResult{
		Stdout: strings.Join([]string{
			"/system/usr/keylayout/Vendor_054c_Product_0ce6.kl",
			"/system/usr/keylayout/Vendor_045e_Product_0b12.kl",
			"/system/usr/keylayout/Vendor_057e_Product_2009.kl",
		}, "\n"),
	}, nil)
	runner.StubContains("pm list features", cli.CmdResult{
		Stdout: "feature:android.hardware.usb.host\nfeature:android.software.midi\n",
	}, nil)
	runner.StubContains("/dev/video*", cli.CmdResult{Stdout: "/dev/video0\n"}, nil)

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterGamingCommands(root, app)
	root.SetArgs([]string{"gaming", "audit", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}

	var env struct {
		OK   bool        `json:"ok"`
		Data AuditReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !env.Data.HIDPlayStation || !env.Data.HIDXpad || !env.Data.HIDNintendo || !env.Data.UVCKernelReady || !env.Data.USBHostFeature {
		t.Fatalf("expected all HID/UVC flags true, got %+v", env.Data)
	}
	if len(env.Data.Keylayouts["playstation"]) != 1 || len(env.Data.Keylayouts["xbox"]) != 1 || len(env.Data.Keylayouts["switch"]) != 1 {
		t.Fatalf("unexpected keylayouts: %+v", env.Data.Keylayouts)
	}
}

func TestGamingInstallDryRunAndSHA256Verification(t *testing.T) {
	apkBytes := []byte("PK\x03\x04fake-apk-payload-for-test")
	sum := sha256.Sum256(apkBytes)
	expectedSHA := hex.EncodeToString(sum[:])

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/ClassicOldSong/moonlight-android/releases/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v20.2.6",
				Assets: []githubAsset{{
					Name:               "artemis-nonRoot_game-release.apk",
					BrowserDownloadURL: srv.URL + "/download/artemis.apk",
					Digest:             "sha256:" + expectedSHA,
					Size:               int64(len(apkBytes)),
				}},
			})
		case "/repos/WiVRn/WiVRn-APK/releases/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "apk-test",
				Assets: []githubAsset{{
					Name:               "org.meumeu.wivrn-release.apk",
					BrowserDownloadURL: srv.URL + "/download/wivrn.apk",
					Digest:             "sha256:" + expectedSHA,
				}},
			})
		case "/repos/SalamiTheMan/chiaki-ng-android-extended/releases":
			_ = json.NewEncoder(w).Encode([]githubRelease{{
				TagName:    "v1.9.9.1",
				Prerelease: true,
				Assets: []githubAsset{{
					Name:               "app-debug.apk",
					BrowserDownloadURL: srv.URL + "/download/chiaki-ng.apk",
					Digest:             "sha256:" + expectedSHA,
				}},
			}})
		case "/download/artemis.apk":
			_, _ = w.Write(apkBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	hooks := Hooks{HTTPClient: srv.Client(), APIBaseURL: srv.URL}

	// 1. Dry-run across artemis, chiaki-ng (prerelease), and wivrn (Linux host only).
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterGamingCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"gaming", "install", "artemis", "chiaki-ng", "wivrn", "--dry-run", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("dry-run expected exit 0, got %d; out=%s", code, out.String())
	}
	var env struct {
		OK   bool          `json:"ok"`
		Data InstallResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(env.Data.Packages) != 3 {
		t.Fatalf("expected 3 packages, got %d", len(env.Data.Packages))
	}
	if !strings.Contains(env.Data.Packages[0].HostCompat, "Apollo") || !strings.Contains(env.Data.Packages[0].HostCompat, "Sunshine") {
		t.Fatalf("expected Artemis Apollo/Sunshine tag, got %q", env.Data.Packages[0].HostCompat)
	}
	if !env.Data.Packages[2].LinuxHostOnly || !strings.Contains(strings.ToUpper(env.Data.Packages[2].HostCompat), "LINUX HOST ONLY") {
		t.Fatalf("expected WiVRn LinuxHostOnly tag, got %+v", env.Data.Packages[2])
	}
	if env.Data.Packages[0].UpstreamSHA256 != expectedSHA {
		t.Fatalf("expected upstream SHA-256 %s, got %s", expectedSHA, env.Data.Packages[0].UpstreamSHA256)
	}
	if !strings.Contains(env.Data.PXPlayGuideNote, "DualSense") {
		t.Fatalf("expected PXPlay DualSense guide note")
	}

	// 2. Non-dry-run install verifies downloaded SHA-256 and runs `adb install -r`.
	runner2 := cli.NewFakeRunner()
	runner2.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001             device usb:1-1\n",
	}, nil)
	runner2.StubContains("install -r", cli.CmdResult{Stdout: "Success\n"}, nil)

	app2, out2, _ := newTestApp(runner2)
	root2 := cli.NewRootCommand(app2)
	RegisterGamingCommandsWithHooks(root2, app2, hooks)
	root2.SetArgs([]string{"gaming", "install", "artemis", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("install expected exit 0, got %d; out=%s", code, out2.String())
	}
	var env2 struct {
		OK   bool          `json:"ok"`
		Data InstallResult `json:"data"`
	}
	if err := json.Unmarshal(out2.Bytes(), &env2); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(env2.Data.Packages) != 1 || !env2.Data.Packages[0].Installed || !env2.Data.Packages[0].SHA256Verified {
		t.Fatalf("expected installed & sha256_verified=true, got %+v", env2.Data.Packages)
	}
}

func TestControllerCheckDetectsDualSenseHijackAndSwitchProLatency(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001             device usb:1-1\n",
	}, nil)
	runner.StubContains("dumpsys audio", cli.CmdResult{
		Stdout: "- STREAM_MUSIC:\n   Devices: AUDIO_DEVICE_OUT_USB_HEADSET (DualSense Wireless Controller)\n   Volume Group: AUDIO_STREAM_MUSIC\n",
	}, nil)
	runner.StubContains("/proc/bus/input/devices", cli.CmdResult{
		Stdout: "I: Bus=0003 Vendor=054c Product=0ce6\nN: Name=\"Sony Interactive Entertainment DualSense Wireless Controller\"\nI: Bus=0005 Vendor=057e Product=2009\nN: Name=\"Nintendo Switch Pro Controller\"\n",
	}, nil)
	runner.StubContains("enabled_accessibility_services", cli.CmdResult{
		Stdout: "com.example.a11y/.Service\n",
	}, nil)

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterGamingCommands(root, app)
	root.SetArgs([]string{"gaming", "controller-check", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}
	var env struct {
		OK   bool                  `json:"ok"`
		Data ControllerCheckReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.Data.DualSenseAudioHijack || !env.Data.SwitchProDetected || env.Data.Status != "warn" {
		t.Fatalf("expected DualSense hijack + Switch Pro warn, got %+v", env.Data)
	}
}

func TestUVCCheckUSB2VsUSB3MS2130(t *testing.T) {
	cases := []struct {
		name           string
		speed          int
		expectedStatus string
		expectFormat   string
	}{
		{"USB3_SuperSpeed_YUY2", 5000, "ok", "YUY2"},
		{"USB2_HighSpeed_MJPEG", 480, "warn", "MJPEG"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := cli.NewFakeRunner()
			runner.StubExact("adb devices -l", cli.CmdResult{
				Stdout: "List of devices attached\nTESTDEV001             device usb:1-1\n",
			}, nil)
			runner.StubContains("/sys/bus/usb/devices", cli.CmdResult{
				Stdout: fmt.Sprintf("345f|2130|%d|MacroSilicon|MS2130 USB3 Video\n", tc.speed),
			}, nil)
			runner.StubContains("/dev/video*", cli.CmdResult{Stdout: "/dev/video2\n"}, nil)

			app, out, _ := newTestApp(runner)
			root := cli.NewRootCommand(app)
			RegisterGamingCommands(root, app)
			root.SetArgs([]string{"gaming", "uvc-check", "--json"})

			if code := cli.Execute(root, app); code != cli.ExitOK {
				t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
			}
			var env struct {
				OK   bool           `json:"ok"`
				Data UVCCheckReport `json:"data"`
			}
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatalf("invalid json: %v", err)
			}
			if !env.Data.MS2130Detected || env.Data.Status != tc.expectedStatus {
				t.Fatalf("unexpected UVC status: %+v", env.Data)
			}
			if !strings.Contains(env.Data.RecommendedPixelFormat, tc.expectFormat) {
				t.Fatalf("expected %s recommendation, got %q", tc.expectFormat, env.Data.RecommendedPixelFormat)
			}
			if !strings.Contains(env.Data.BandwidthGuidance, "248.8 MB/s") || !strings.Contains(env.Data.SwitchEDIDTip, "1080p") {
				t.Fatalf("missing 248.8 MB/s or Switch 1080p EDID tip: %+v", env.Data)
			}
		})
	}
}

func TestGamingUnknownSubcommandReturnsValidationError(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterGamingCommands(root, app)
	root.SetArgs([]string{"gaming", "typo", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2), got %d; out=%s", code, out.String())
	}
	if !strings.Contains(out.String(), `"UNKNOWN_COMMAND"`) {
		t.Fatalf("expected UNKNOWN_COMMAND JSON error: %s", out.String())
	}
}
