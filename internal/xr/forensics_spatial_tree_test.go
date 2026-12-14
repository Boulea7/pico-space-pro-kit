package xr

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newForensicsTestRoot(runner *cli.FakeRunner) (*cli.App, *cobra.Command, *bytes.Buffer, *bytes.Buffer) {
	app, stdout, stderr := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	xrGroup := cli.NewGroupCommand("xr", "xr group", "")
	xrGroup.AddCommand(newOTAForensicsCmd(app), newSpatialTreeCmd(app))
	root.AddCommand(xrGroup)
	return app, root, stdout, stderr
}

func TestXROTAForensicsSilentSlotFlipShipModeAndLowBatteryL2(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001 device model:B3110\n",
	}, nil)
	runner.StubContains("ro.pui.build.version", cli.CmdResult{
		Stdout: strings.Join([]string{
			"ro.pui.build.version=6.3.1-202612040221-RELEASE-user-swan-b19307",
			"ro.pvr.internal.version=c000_rf01_bv1.0.1_sv6.3.1_202612040221_swan_b19307_user",
			"ro.boot.slot_suffix=_a",
			"ro.boot.bootreason=reboot,shell",
			"persist.sys.boot.reason.history=shutdown,shell,1764880191\nreboot,ota,1764840000",
			"ro.product.model=B3110",
			"ro.build.version.release=16",
			"ro.build.version.security_patch=2026-11-01",
			"ro.product.cpu.abilist32=",
			"ro.product.cpu.pagesize.max=16384",
		}, "\n"),
	}, nil)
	runner.StubContains("dumpsys battery", cli.CmdResult{
		Stdout: strings.Join([]string{
			"Current Battery Service state:",
			"  AC powered: true",
			"  USB powered: false",
			"  status: 2",
			"  level: 9",
			"  scale: 100",
			"  voltage: 7755",
			"  temperature: 325",
		}, "\n"),
	}, nil)
	runner.StubContains("dumpsys power", cli.CmdResult{
		Stdout: "  mWakefulness=Awake\n  mProximityPositive=false\n  PARTIAL_WAKE_LOCK 'soc:hmd_power_manager'\n",
	}, nil)

	app, root, stdout, _ := newForensicsTestRoot(runner)
	otaCmd, _, err := root.Find([]string{"xr", "ota-forensics"})
	if err != nil || cli.IsMutating(otaCmd) {
		t.Fatalf("expected xr ota-forensics to be read-only (err=%v)", err)
	}

	root.SetArgs([]string{"xr", "ota-forensics", "--expected-slot", "_b", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}

	var env struct {
		OK   bool               `json:"ok"`
		Data OTAForensicsReport `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, stdout.String())
	}
	d := env.Data
	if !env.OK || d.Status != "critical" {
		t.Fatalf("expected status=critical (Ship Mode), got %+v", d)
	}
	if !d.SilentOTAFlipSuspect || !d.ShipModeDetected || !d.ShellRebootDetected {
		t.Fatalf("expected silent OTA flip + Ship Mode + shell reboot flags, got %+v", d)
	}
	if !d.Pure64Bit || d.PageSizeMax != "16384" {
		t.Fatalf("expected pure 64-bit & 16384 pagesize, got pure64=%v max=%q", d.Pure64Bit, d.PageSizeMax)
	}
	if d.Battery.ThrottleTier != "L2" || d.Battery.LevelPercent == nil || *d.Battery.LevelPercent != 9 {
		t.Fatalf("expected L2 battery throttle tier at 9%%, got %+v", d.Battery)
	}
	if !strings.Contains(d.Battery.ChargingCapNote, "36W") || !strings.Contains(strings.Join(d.ChargingNotes, " "), "100W") {
		t.Fatalf("expected 36W/100W charging notes, got %+v", d.ChargingNotes)
	}
	if !d.Power.HMDWakeLockActive || d.Power.Wakefulness != "Awake" {
		t.Fatalf("expected Awake + hmd wakelock parsed, got %+v", d.Power)
	}
}

func TestXROTAForensicsBatteryTiers(t *testing.T) {
	cases := []struct {
		level int
		tier  string
	}{
		{4, "L3"},
		{5, "L3"},
		{10, "L2"},
		{15, "L1"},
		{20, "L1"},
		{55, "none"},
	}
	for _, tc := range cases {
		bf := parseBatteryForensics("level: " + strings.TrimSpace(strconvItoa(tc.level)) + "\nscale: 100\nstatus: 3\n")
		if bf.ThrottleTier != tc.tier {
			t.Errorf("level=%d: got tier %q, want %q", tc.level, bf.ThrottleTier, tc.tier)
		}
	}
}

func strconvItoa(n int) string {
	return json.Number(string(rune('0'+n/10)) + string(rune('0'+n%10))).String()
}

func TestXRSpatialTreeParsesOcclusionAndDisplayMismatch(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001 device model:B3110\n",
	}, nil)
	runner.StubContains("dumpsys accessibility", cli.CmdResult{
		Stdout: strings.Join([]string{
			"Windows:",
			"SpaceAccessibilityWindowInfo{containerId=MR_STAGE_0, id=101, packageName=dev.example.portal, title=\"Passthrough Stage\", layerId=10, displayId=2, freeform=false, captionBar=false, focused=true, active=true, boundsInScreen=Rect(0, 0 - 2560, 1440)}",
			"SpaceAccessibilityWindowInfo{containerId=GALLERY_PANEL_1, id=102, packageName=dev.example.portal, title=\"Photo Gallery Overlay\", layerId=25, displayId=2, freeform=true, captionBar=true, focused=false, active=true, boundsInScreen=Rect(100, 100 - 2460, 1340)}",
			"SpaceAccessibilityWindowInfo{containerId=COMPANION_PANEL_2, id=103, packageName=dev.example.portal, title=\"Pairing Helper\", layerId=15, displayId=0, freeform=true, captionBar=true, focused=false, active=true, boundsInScreen=Rect(0, 0 - 1200, 800)}",
		}, "\n"),
	}, nil)
	runner.StubContains("dumpsys window", cli.CmdResult{
		Stdout: strings.Join([]string{
			"  mCurrentFocus=Window{a1b2c3d u0 dev.example.portal/dev.example.portal.StageActivity}",
			"  Window #0 Window{a1b2c3d u0 dev.example.portal/dev.example.portal.StageActivity}:",
			"    mDisplayId=2",
			"    mFrame=[0,0][2560,1440]",
			"    isOnScreen=true",
		}, "\n"),
	}, nil)

	app, root, stdout, _ := newForensicsTestRoot(runner)
	stCmd, _, err := root.Find([]string{"xr", "spatial-tree"})
	if err != nil || cli.IsMutating(stCmd) {
		t.Fatalf("expected xr spatial-tree to be read-only (err=%v)", err)
	}

	root.SetArgs([]string{"xr", "spatial-tree", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}

	var env struct {
		OK   bool              `json:"ok"`
		Data SpatialTreeReport `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, stdout.String())
	}
	d := env.Data
	if !env.OK || d.WindowCount != 3 || d.Status != "warn" {
		t.Fatalf("unexpected spatial-tree report: %+v", d)
	}
	if len(d.OccludedPanels) == 0 {
		t.Fatalf("expected occluded passthrough panel detection, got none: %+v", d)
	}
	if len(d.DisplayMismatches) < 2 {
		t.Fatalf("expected virtual displayId=2 focus mismatch + multi-display package mismatch, got %v", d.DisplayMismatches)
	}
	if d.Windows[1].ContainerID != "GALLERY_PANEL_1" || !d.Windows[1].Freeform || !d.Windows[1].CaptionBar || d.Windows[1].LayerID != 25 {
		t.Fatalf("unexpected parsed SpaceAccessibilityWindowInfo fields: %+v", d.Windows[1])
	}
}
