package xr

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// buildSyntheticEDID builds a valid 128-byte EDID base block describing a
// 3840x2160@30 preferred timing (297 MHz pixel clock) with manufacturer "GSM",
// plus an optional CTA extension carrying an HDMI VSDB (max TMDS 340 MHz).
func buildSyntheticEDID(t *testing.T, withExtension bool) []byte {
	t.Helper()
	edid := make([]byte, 128)
	copy(edid[0:8], []byte{0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x00})
	// Manufacturer "GSM": G=7 -> 7, S=19, M=13.
	edid[8] = (7 << 2) | (19 >> 3)    // 0x1E
	edid[9] = ((19 & 0x07) << 5) | 13 // 0x6D
	edid[10] = 0x34                   // product code 0x1234 little-endian
	edid[11] = 0x12
	edid[12] = 0x01 // serial number 1
	edid[18] = 1    // EDID version 1.4
	edid[19] = 4
	edid[21] = 60 // 60 cm wide
	edid[22] = 34 // 34 cm high

	// Monitor name descriptor at offset 72 (tag 0xFC).
	edid[72] = 0x00
	edid[73] = 0x00
	edid[74] = 0x00
	edid[75] = 0xFC
	name := "SYNTH-4K"
	copy(edid[77:77+len(name)], name)

	// First detailed timing descriptor at offset 54: 3840x2160@30, 297 MHz.
	pixelClock10k := 29700                // 297.0 MHz / 10 kHz
	edid[54] = byte(pixelClock10k & 0xFF) // 0x1C
	edid[55] = byte(pixelClock10k >> 8)   // 0x74
	edid[56] = 0x00                       // hActive low
	edid[57] = 0x30                       // hBlank low (560 = 0x0230)
	edid[58] = 0xF2                       // hActive high nibble 0xF, hBlank high 0x2
	edid[59] = 0x70                       // vActive low (2160 = 0x0870)
	edid[60] = 0x5A                       // vBlank low (90 = 0x005A)
	edid[61] = 0x80                       // vActive high 0x8, vBlank high 0x0

	edid[127] = edidChecksum(edid[:127])

	if withExtension {
		ext := make([]byte, 128)
		ext[0] = 0x02 // CTA extension tag
		ext[1] = 0x03 // revision
		ext[2] = 0x04 // DTD offset
		// Data block at ext[4]: header (payload len 5 << 5) | tag 3 (vendor specific).
		ext[4] = (5 << 5) | 0x03 // 0xA3
		ext[5] = 0x03            // HDMI OUI 0x000C03 little-endian
		ext[6] = 0x0C
		ext[7] = 0x00
		ext[8] = 0x01 // VSDB version
		ext[9] = 0x44 // max TMDS clock = 68 * 5 MHz = 340 MHz
		ext[127] = edidChecksum(ext[:127])
		return append(edid, ext...)
	}
	return edid
}

func edidChecksum(block []byte) byte {
	sum := 0
	for _, b := range block {
		sum = (sum + int(b)) & 0xFF
	}
	return byte((256 - sum) & 0xFF)
}

const dpInputBundleFixture = `===DPIN_CHANNELS===
info: 2097152, NV12, 3840, 2160, 60, DP_IN0
===DPIN_DISPLAYS===
DisplayDeviceInfo{"DP Input": uniqueId="dp:0", type EXTERNAL, state ON}
DisplayDeviceInfo{"Desk": uniqueId="local:1", type EXTERNAL, state ON}
===DPIN_TYPEC===
/sys/class/typec/port0/data_role=host /sys/class/typec/port0/usb_speed=10000000000
===DPIN_EDID===
EDID_FILE /sys/class/drm/card0-edid
EDID_HEX_BEGIN
__EDID_HEX__
EDID_HEX_END
===DPIN_LINK===
LINK_FILE /sys/class/drm/card0-link_status
LinkTraining state=trained lanes=4 rate=5.4Gbps retries=0 HPD=high
===DPIN_DONE===
DP_IN0 signal: 3840x2160@29.999Hz 8bit RGB pixel-clock=297.0MHz
`

func TestParseDPSignalTable(t *testing.T) {
	cases := []struct {
		name      string
		raw       string
		wantIface string
		wantCh    string
		w, h      int
		hz        float64
		depth     int
		clk       float64
		interlace bool
		nil_      bool
	}{
		{"dp 4k30", "DP_IN0: 3840x2160@30Hz 8bit RGB pixel-clock=297.0MHz", "DisplayPort", "DP_IN0", 3840, 2160, 30, 8, 297, false, false},
		{"hdmi 1080p60", "HDMI IN signal 1920x1080@60Hz 10bit pixel-clock=148.5MHz", "HDMI", "HDMI_IN", 1920, 1080, 60, 10, 148.5, false, false},
		{"usb-c 1440p90", "USB-C DP Alt: 2560x1440@90Hz", "USB-C DP Alt", "USB_C", 2560, 1440, 90, 0, 0, false, false},
		{"loose x separator", "signal 3840×2160 @ 29.999 Hz", "unknown", "", 3840, 2160, 29.999, 0, 0, false, false},
		{"interlaced", "1920x1080@50Hz interlaced", "unknown", "", 1920, 1080, 50, 0, 0, true, false},
		{"no signal", "all nodes empty", "", "", 0, 0, 0, 0, 0, false, true},
		{"empty", "", "", "", 0, 0, 0, 0, 0, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseDPSignal(tc.raw)
			if tc.nil_ {
				if got != nil {
					t.Fatalf("expected nil signal, got %+v", got)
				}
				return
			}
			if got == nil {
				t.Fatal("expected signal, got nil")
			}
			if got.Interface != tc.wantIface || got.Channel != tc.wantCh || got.Width != tc.w || got.Height != tc.h ||
				got.RefreshHz != tc.hz || got.ColorDepth != tc.depth || got.PixelClockMHz != tc.clk || got.Interlaced != tc.interlace {
				t.Fatalf("signal mismatch: %+v want iface=%s ch=%s %dx%d@%g depth=%d clk=%g interlace=%t",
					got, tc.wantIface, tc.wantCh, tc.w, tc.h, tc.hz, tc.depth, tc.clk, tc.interlace)
			}
		})
	}
}

func TestParseLinkTrainingTable(t *testing.T) {
	lt := ParseLinkTraining("LinkTraining state=trained lanes=4 rate=8.1Gbps retries=0 HPD=high")
	if lt.State != "trained" || lt.LaneCount != 4 || lt.LinkRateGbps != 8.1 || lt.Retries != 0 || lt.HPD == nil || !*lt.HPD {
		t.Fatalf("trained LT wrong: %+v", lt)
	}
	failed := ParseLinkTraining("LT state: failed, retries=3, HPD=low")
	if failed.State != "failed" || failed.Retries != 3 || failed.HPD == nil || *failed.HPD {
		t.Fatalf("failed LT wrong: %+v", failed)
	}
	if ParseLinkTraining("") != nil {
		t.Fatal("empty raw should yield nil")
	}
	unknown := ParseLinkTraining("some unrelated kernel log")
	if unknown == nil || unknown.State != "unknown" {
		t.Fatalf("unrelated raw should yield unknown LT, got %+v", unknown)
	}
}

func TestParseEDIDSynthetic(t *testing.T) {
	edid := buildSyntheticEDID(t, true)
	info, err := ParseEDIDBytes(edid)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ChecksumOK || info.Blocks != 2 {
		t.Fatalf("checksum/blocks wrong: %+v", info)
	}
	if info.ManufacturerCode != "GSM" || info.ProductCode != 0x1234 || info.SerialNumber != 1 || info.Version != "1.4" {
		t.Fatalf("identity wrong: %+v", info)
	}
	if info.DescriptorName != "SYNTH-4K" {
		t.Fatalf("descriptor name = %q", info.DescriptorName)
	}
	if info.NativeWidth != 3840 || info.NativeHeight != 2160 || info.NativeRefreshHz != 30 {
		t.Fatalf("native timing wrong: %+v", info)
	}
	if !info.HDMI || info.MaxTMDSClockMHz != 340 {
		t.Fatalf("HDMI VSDB parse wrong: %+v", info)
	}

	// Hex round-trip with spaces/newlines (od -An -tx1 style).
	hexStr := hex.EncodeToString(edid)
	var spaced strings.Builder
	for i, c := range hexStr {
		if i > 0 && i%2 == 0 {
			spaced.WriteByte(' ')
		}
		spaced.WriteRune(c)
	}
	infoHex, err := ParseEDIDHex(spaced.String())
	if err != nil {
		t.Fatal(err)
	}
	if infoHex.ManufacturerCode != "GSM" || infoHex.NativeWidth != 3840 || !infoHex.HDMI {
		t.Fatalf("hex EDID parse wrong: %+v", infoHex)
	}

	// Corrupt one payload byte -> checksum failure reported, parse still works.
	bad := append([]byte(nil), edid...)
	bad[40] ^= 0xFF
	badInfo, err := ParseEDIDBytes(bad)
	if err != nil {
		t.Fatal(err)
	}
	if badInfo.ChecksumOK {
		t.Fatal("corrupted EDID must fail checksum")
	}

	// Invalid magic.
	if _, err := ParseEDIDBytes(make([]byte, 128)); err == nil {
		t.Fatal("zero EDID should fail magic check")
	}
}

func TestParseDPInputBundleFixture(t *testing.T) {
	edidHex := hex.EncodeToString(buildSyntheticEDID(t, true))
	raw := strings.Replace(dpInputBundleFixture, "__EDID_HEX__", edidHex, 1)
	diag := ParseDPInputBundle(raw, "AUTO")

	if diag.Channel != "AUTO" || !diag.Detected {
		t.Fatalf("diagnosis not detected: %+v", diag)
	}
	if modes := diag.ChannelModes["DP_IN0"]; len(modes) != 1 || modes[0] != "3840x2160" {
		t.Fatalf("channel modes wrong: %v", diag.ChannelModes)
	}
	if diag.Signal == nil || diag.Signal.Interface != "DisplayPort" || diag.Signal.Width != 3840 ||
		diag.Signal.Height != 2160 || diag.Signal.RefreshHz != 29.999 || diag.Signal.ColorDepth != 8 {
		t.Fatalf("bundle signal wrong: %+v", diag.Signal)
	}
	if diag.LinkTraining == nil || diag.LinkTraining.State != "trained" || diag.LinkTraining.LaneCount != 4 ||
		diag.LinkTraining.LinkRateGbps != 5.4 || diag.LinkTraining.HPD == nil || !*diag.LinkTraining.HPD {
		t.Fatalf("bundle LT wrong: %+v", diag.LinkTraining)
	}
	if diag.EDID == nil || diag.EDID.ManufacturerCode != "GSM" || !diag.EDID.ChecksumOK ||
		diag.EDID.NativeRefreshHz != 30 || !diag.EDID.HDMI || diag.EDID.MaxTMDSClockMHz != 340 {
		t.Fatalf("bundle EDID wrong: %+v", diag.EDID)
	}
	if len(diag.ExternalDisplays) != 2 {
		t.Fatalf("external displays = %d", len(diag.ExternalDisplays))
	}
	cmp := diag.SourceComparison
	if cmp == nil || !cmp.Match || cmp.SourceReportedMode == "" {
		t.Fatalf("source comparison wrong: %+v", cmp)
	}
	recs := strings.Join(diag.Recommendations, "\n")
	if !strings.Contains(recs, "4K@25/30Hz") || !strings.Contains(recs, "TMDS") {
		t.Fatalf("expected 4K30/TMDS recommendations, got: %s", recs)
	}
}

func TestDockDPInputCommand(t *testing.T) {
	serial := "FAKE-T51-DP-01"
	edidHex := hex.EncodeToString(buildSyntheticEDID(t, true))
	bundle := strings.Replace(dpInputBundleFixture, "__EDID_HEX__", edidHex, 1)

	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("DPIN_EDID", cli.CmdResult{Stdout: bundle}, nil)

	app, out, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{"xr", "dock", "dp-input", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("dock dp-input exit=%d out=%s", code, out.String())
	}
	var env struct {
		OK   bool             `json:"ok"`
		Data DPInputDiagnosis `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || env.Data.Signal == nil || env.Data.Signal.RefreshHz != 29.999 ||
		env.Data.EDID == nil || env.Data.EDID.ManufacturerCode != "GSM" || !env.Data.SourceComparison.Match {
		t.Fatalf("unexpected command diagnosis: %+v", env.Data)
	}

	// Invalid channel -> validation exit 2.
	appBad, _, _ := newXRTestApp(runner)
	rootBad := cli.NewRootCommand(appBad)
	RegisterXRCommands(rootBad, appBad)
	rootBad.SetArgs([]string{"xr", "dock", "dp-input", "--channel", "DP_IN9", "--json"})
	if code := cli.Execute(rootBad, appBad); code != cli.ExitValidation {
		t.Fatalf("invalid channel expected exit 2, got %d", code)
	}

	// --edid-file with raw binary EDID overrides device parsing.
	edidPath := filepath.Join(t.TempDir(), "edid.bin")
	if err := os.WriteFile(edidPath, buildSyntheticEDID(t, false), 0o644); err != nil {
		t.Fatal(err)
	}
	runnerFile := cli.NewFakeRunner()
	runnerFile.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runnerFile.StubContains("DPIN_DONE", cli.CmdResult{Stdout: "no nodes here"}, nil)
	appFile, outFile, _ := newXRTestApp(runnerFile)
	rootFile := cli.NewRootCommand(appFile)
	RegisterXRCommands(rootFile, appFile)
	rootFile.SetArgs([]string{"xr", "dock", "dp-input", "--edid-file", edidPath, "--json"})
	if code := cli.Execute(rootFile, appFile); code != cli.ExitOK {
		t.Fatalf("edid-file exit=%d out=%s", code, outFile.String())
	}
	var fileEnv struct {
		Data DPInputDiagnosis `json:"data"`
	}
	if err := json.Unmarshal(outFile.Bytes(), &fileEnv); err != nil {
		t.Fatal(err)
	}
	if fileEnv.Data.EDID == nil || fileEnv.Data.EDID.ManufacturerCode != "GSM" ||
		fileEnv.Data.EDIDSource != "local-file" || fileEnv.Data.EDID.Blocks != 1 {
		t.Fatalf("local EDID override wrong: %+v", fileEnv.Data.EDID)
	}

	// Annotation: dp-input is read-only.
	dpCmd, _, err := root.Find(strings.Fields("xr dock dp-input"))
	if err != nil || dpCmd == nil {
		t.Fatalf("dp-input command missing: %v", err)
	}
	if cli.IsMutating(dpCmd) {
		t.Fatal("xr dock dp-input must be read-only")
	}
}

func TestBuildDPInputRecommendationsEmpty(t *testing.T) {
	recs := BuildDPInputRecommendations(DPInputDiagnosis{})
	if len(recs) == 0 || !strings.Contains(strings.Join(recs, " "), "No active DP_IN signal") {
		t.Fatalf("expected no-signal recommendation, got %v", recs)
	}
}
