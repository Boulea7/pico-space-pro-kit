package offline

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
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
		Version:     "0.3.0",
	}
	return app, &out, &errOut
}

func makeSyntheticELF64(pAlign uint64) []byte {
	buf := make([]byte, 128)
	copy(buf[0:4], []byte{0x7f, 'E', 'L', 'F'})
	buf[4] = 2 // ELFCLASS64
	buf[5] = 1 // ELFDATA2LSB
	buf[6] = 1 // EV_CURRENT
	binary.LittleEndian.PutUint16(buf[16:18], 3)   // ET_DYN
	binary.LittleEndian.PutUint16(buf[18:20], 183) // EM_AARCH64
	binary.LittleEndian.PutUint32(buf[20:24], 1)   // EV_CURRENT
	binary.LittleEndian.PutUint64(buf[32:40], 64)  // e_phoff
	binary.LittleEndian.PutUint16(buf[52:54], 64)  // e_ehsize
	binary.LittleEndian.PutUint16(buf[54:56], 56)  // e_phentsize
	binary.LittleEndian.PutUint16(buf[56:58], 1)   // e_phnum
	// PT_LOAD at offset 64
	binary.LittleEndian.PutUint32(buf[64:68], 1) // PT_LOAD
	binary.LittleEndian.PutUint64(buf[64+48:64+56], pAlign)
	return buf
}

func buildTestAPK(t *testing.T, libEntry string, elfData []byte) string {
	t.Helper()
	apkPath := filepath.Join(t.TempDir(), "app.apk")
	f, err := os.Create(apkPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	hdr := &zip.FileHeader{Name: libEntry, Method: zip.Deflate}
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(elfData); err != nil {
		t.Fatal(err)
	}
	_ = zw.Close()
	_ = f.Close()
	return apkPath
}

func TestOfflineProbeAndTunnelProfiles(t *testing.T) {
	serial := "PB" + "3110" + "OFF0001"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n127.0.0.1:15555 device model:B3110\n",
	}, nil)
	runner.StubContains("getprop ro.product.model", cli.CmdResult{
		Stdout: "ro.product.model=B3110\nro.board.platform=sun\nro.soc.model=SM8850P\n",
	}, nil)
	runner.StubContains("/proc/meminfo", cli.CmdResult{
		Stdout: "MemTotal:       15360000 kB\nMemAvailable:    4352000 kB\n",
	}, nil)
	runner.StubContains("df -k /data", cli.CmdResult{
		Stdout: "/dev/block/dm-5 240000000 50000000 191889408 21% /data\n",
	}, nil)
	runner.StubContains("/dev/fastrpc-cdsp", cli.CmdResult{
		Stdout: "/dev/fastrpc-cdsp\n/vendor/lib64/libOpenCL.so\n",
	}, nil)
	runner.StubContains("CONFIG_(USB_CONFIGFS_NCM", cli.CmdResult{
		Stdout: "CONFIG_USB_CONFIGFS_NCM=y\nCONFIG_USB_NET_AX88179_178A=m\nCONFIG_EXFAT_FS=y\nCONFIG_USB_VIDEO_CLASS=y\n",
	}, nil)
	runner.StubContains("pm list packages com.google.android.gms", cli.CmdResult{Stdout: ""}, nil)
	runner.StubContains("pm list features", cli.CmdResult{Stdout: "feature:android.hardware.vulkan.level=1\n"}, nil)
	runner.StubContains("reverse tcp:", cli.CmdResult{}, nil)

	// 1. probe
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterOfflineCommands(root, app)
	root.SetArgs([]string{"offline", "probe", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("probe exit=%d out=%s", code, out.String())
	}
	var pEnv struct {
		OK   bool               `json:"ok"`
		Data OfflineProbeResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &pEnv); err != nil {
		t.Fatal(err)
	}
	if !pEnv.Data.AirgapReady || !pEnv.Data.FastRPCCDSP || !pEnv.Data.OpenCLAvailable || pEnv.Data.USBNCM != "y" || pEnv.Data.ExFATFS != "y" || pEnv.Data.GMSInstalled {
		t.Fatalf("unexpected probe result: %+v", pEnv.Data)
	}

	// 2. tunnel all 8 companion ports via wireless 127.0.0.1:15555
	app2, out2, _ := newTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterOfflineCommands(root2, app2)
	root2.SetArgs([]string{"offline", "tunnel", "--profile", "all", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("tunnel exit=%d out=%s", code, out2.String())
	}
	var tEnv struct {
		Data OfflineTunnelResult `json:"data"`
	}
	_ = json.Unmarshal(out2.Bytes(), &tEnv)
	if len(tEnv.Data.Ports) != 8 || tEnv.Data.DeviceSerial != "127.0.0.1:15555" {
		t.Fatalf("expected 8 companion ports on wireless 127.0.0.1:15555, got %+v", tEnv.Data)
	}
}

func TestOfflineSideload16KELFPreCheck(t *testing.T) {
	runner := cli.NewFakeRunner()

	// 1. 4 KB aligned .so MUST be rejected with ExitValidation (2) & ELF_16K_CHECK_FAILED!
	badAPK := buildTestAPK(t, "lib/arm64-v8a/libbad.so", makeSyntheticELF64(0x1000))
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterOfflineCommands(root, app)
	root.SetArgs([]string{"offline", "sideload", badAPK, "--dry-run", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2) for 4KB ELF APK, got %d; out=%s", code, out.String())
	}
	if !strings.Contains(out.String(), "ELF_16K_CHECK_FAILED") {
		t.Fatalf("expected ELF_16K_CHECK_FAILED in JSON output: %s", out.String())
	}

	// 2. 16 KB aligned .so passes cleanly in --dry-run!
	goodAPK := buildTestAPK(t, "lib/arm64-v8a/libgood.so", makeSyntheticELF64(0x4000))
	app2, out2, _ := newTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterOfflineCommands(root2, app2)
	root2.SetArgs([]string{"offline", "sideload", goodAPK, "--dry-run", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("expected exit 0 for 16KB ELF APK, got %d; out=%s", code, out2.String())
	}
	var sEnv struct {
		OK   bool           `json:"ok"`
		Data SideloadResult `json:"data"`
	}
	if err := json.Unmarshal(out2.Bytes(), &sEnv); err != nil || !sEnv.Data.ELFCheckOK {
		t.Fatalf("unexpected sideload result: %v %+v", err, sEnv)
	}
}
