package cast

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type diagnoseCase struct {
	name                 string
	scenario             string
	transport            string
	useServerPortAsLocal bool
	localPort            int // when useServerPortAsLocal=false
	remotePort           int // 0 -> default 3342; wifi cases set to server port
	host                 string
	forwardRule          bool
	conflictPS           bool
	wifi24               bool
	stubFFmpeg           bool
	wantCode             int
	wantVerdict          string
}

func TestDiagnoseVerdictTable(t *testing.T) {
	fx := castTestFixtures(t)

	cases := []diagnoseCase{
		{
			name: "happy_all_stages_ok", scenario: "ok", transport: "usb",
			useServerPortAsLocal: true, forwardRule: true, stubFFmpeg: true,
			wantCode: cli.ExitOK, wantVerdict: VerdictOK,
		},
		{
			name: "wake_code0_media_404", scenario: "media404", transport: "usb",
			useServerPortAsLocal: true, forwardRule: true,
			wantCode: cli.ExitRuntime, wantVerdict: VerdictWakeOKMedia404,
		},
		{
			name: "single_slot_busy_code_minus4", scenario: "busy", transport: "usb",
			useServerPortAsLocal: true, forwardRule: true,
			wantCode: cli.ExitRuntime, wantVerdict: VerdictSingleSlotBusy,
		},
		{
			name: "forward_missing_no_rule_and_dead_port", scenario: "ok", transport: "usb",
			localPort: 54321, forwardRule: false,
			wantCode: cli.ExitRuntime, wantVerdict: VerdictForwardMissing,
		},
		{
			name: "pdc_connect_conflict_exit5", scenario: "ok", transport: "usb",
			useServerPortAsLocal: true, forwardRule: true, conflictPS: true, stubFFmpeg: true,
			wantCode: cli.ExitConflict, wantVerdict: VerdictPDCConnectConflict,
		},
		{
			name: "wifi_24g_bottleneck", scenario: "ok", transport: "wifi",
			host: "127.0.0.1", remotePort: -1, // -1 -> server port
			forwardRule: false, wifi24: true, stubFFmpeg: true,
			wantCode: cli.ExitRuntime, wantVerdict: VerdictWiFi24GBottleneck,
		},
		{
			name: "flv_stall_invalid_tags", scenario: "mediaNoVideo", transport: "usb",
			useServerPortAsLocal: true, forwardRule: true,
			wantCode: cli.ExitRuntime, wantVerdict: VerdictFLVStall,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newDiagnoseScenarioServer(t, fx.sampleFLV, tc.scenario)
			defer srv.Close()
			serverPort := diagnoseServerPort(t, srv)

			localPort := tc.localPort
			if tc.useServerPortAsLocal {
				localPort = serverPort
			}
			remotePort := tc.remotePort
			if remotePort == -1 {
				remotePort = serverPort
			}
			if remotePort == 0 {
				remotePort = defaultCastRemotePort
			}

			runner := cli.NewFakeRunner()
			if tc.stubFFmpeg {
				runner.Binaries["ffmpeg"] = "/opt/homebrew/bin/ffmpeg"
				runner.StubContains("ffmpeg", cli.CmdResult{
					Stdout: "ffmpeg version 9.1 Copyright (c) 2026",
					Stderr: "frame=  60 fps=30 time=00:00:02.00",
				}, nil)
			}
			if tc.transport == "usb" {
				if tc.forwardRule {
					rule := fmt.Sprintf("TESTDEV001             device\nTESTDEV001 tcp:%d tcp:%d\n", localPort, remotePort)
					runner.StubContains("forward --list", cli.CmdResult{Stdout: rule}, nil)
				} else {
					runner.StubContains("forward --list", cli.CmdResult{Stdout: ""}, nil)
				}
			}
			if tc.wifi24 {
				runner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: "203.0.113.42"}, nil)
				runner.StubContains("cmd wifi status", cli.CmdResult{
					Stdout: "Wifi is connected to \"Lab24\"\nFrequency: 2437 MHz\nLink speed: 258 Mbps\nRSSI: -55\n",
				}, nil)
			}
			if tc.conflictPS {
				runner.StubExact("ps -eo pid,comm,args", cli.CmdResult{
					Stdout: "101 /Applications/PICO Developer Center.app/Contents/MacOS/PDC\n" +
						"202 /Applications/PICO Connect.app/Contents/MacOS/PICO Connect\n",
				}, nil)
			}

			app, out, _ := newTestApp(runner)
			root := cli.NewRootCommand(app)
			RegisterCastCommandsWithHooks(root, app, Hooks{HTTPClient: srv.Client()})

			args := []string{"cast", "diagnose", "--transport", tc.transport,
				"--duration-sec", "1", "--json"}
			if tc.transport == "usb" {
				args = append(args, "--local-port", strconv.Itoa(localPort),
					"--remote-port", strconv.Itoa(remotePort))
			} else {
				args = append(args, "--host", tc.host,
					"--remote-port", strconv.Itoa(remotePort))
			}
			root.SetArgs(args)

			code := cli.Execute(root, app)
			if code != tc.wantCode {
				t.Fatalf("exit code=%d want %d; stdout=%s", code, tc.wantCode, out.String())
			}

			var env struct {
				OK    bool             `json:"ok"`
				Data  DiagnoseReport   `json:"data"`
				Error *cli.ErrorDetail `json:"error"`
			}
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatalf("invalid envelope JSON: %v\n%s", err, out.String())
			}
			if env.Data.VerdictCode != tc.wantVerdict {
				t.Fatalf("verdict_code=%q want %q; stages=%+v; error=%+v",
					env.Data.VerdictCode, tc.wantVerdict, env.Data.Stages, env.Error)
			}
			wantStages := []string{
				StageLoopbackForward, StageForwardHealth, StageWakeBusinessCode,
				StageCastPage, StageMediaGet, StageFLVTags, StageSampleDecode,
			}
			if len(env.Data.Stages) != len(wantStages) {
				t.Fatalf("stage count=%d want %d: %+v", len(env.Data.Stages), len(wantStages), env.Data.Stages)
			}
			for i, id := range wantStages {
				if env.Data.Stages[i].ID != id {
					t.Fatalf("stage[%d]=%q want %q", i, env.Data.Stages[i].ID, id)
				}
				if env.Data.Stages[i].Status == "" {
					t.Fatalf("stage %s has empty status", id)
				}
			}
			if len(env.Data.Remediation) == 0 && tc.wantVerdict != VerdictOK {
				t.Fatalf("verdict %s must carry remediation entries", tc.wantVerdict)
			}
			if len(env.Data.PitRefs) == 0 {
				t.Fatalf("verdict %s must carry pit_refs", tc.wantVerdict)
			}

			switch tc.name {
			case "wake_code0_media_404":
				var media, flv, decode *DiagnoseStage
				for i := range env.Data.Stages {
					switch env.Data.Stages[i].ID {
					case StageMediaGet:
						media = &env.Data.Stages[i]
					case StageFLVTags:
						flv = &env.Data.Stages[i]
					case StageSampleDecode:
						decode = &env.Data.Stages[i]
					}
				}
				if media.Status != "fail" || !strings.Contains(media.Evidence, "404") {
					t.Fatalf("media stage should fail on 404: %+v", media)
				}
				if flv.Status != "skipped" || decode.Status != "skipped" {
					t.Fatalf("downstream stages must be skipped after 404: flv=%s decode=%s", flv.Status, decode.Status)
				}
				if env.Error == nil || env.Error.Code != "CAST_DIAGNOSE_FAILED" {
					t.Fatalf("expected CAST_DIAGNOSE_FAILED envelope error, got %+v", env.Error)
				}
			case "pdc_connect_conflict_exit5":
				if env.Error == nil || env.Error.Code != "CAST_PDC_CONNECT_CONFLICT" {
					t.Fatalf("expected CAST_PDC_CONNECT_CONFLICT error, got %+v", env.Error)
				}
				if env.Data.Conflict == nil || !env.Data.Conflict.Conflict {
					t.Fatalf("conflict block missing: %+v", env.Data.Conflict)
				}
			case "happy_all_stages_ok":
				for _, s := range env.Data.Stages {
					if s.Status != "ok" {
						t.Fatalf("happy scenario stage %s status=%s evidence=%s", s.ID, s.Status, s.Evidence)
					}
				}
				if !env.OK {
					t.Fatalf("happy envelope ok=false: %s", out.String())
				}
			}
		})
	}
}

func TestDiagnoseValidationErrors(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterCastCommands(root, app)
	root.SetArgs([]string{"cast", "diagnose", "--transport", "bluetooth", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("bad transport exit=%d want 2; out=%s", code, out.String())
	}

	app2, out2, _ := newTestApp(cli.NewFakeRunner())
	root2 := cli.NewRootCommand(app2)
	RegisterCastCommands(root2, app2)
	root2.SetArgs([]string{"cast", "diagnose", "--duration-sec", "999", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitValidation {
		t.Fatalf("bad duration exit=%d want 2; out=%s", code, out2.String())
	}
}

func TestScanFLVTagsRealFixture(t *testing.T) {
	fx := castTestFixtures(t)
	f, err := os.Open(fx.sampleFLV)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan, err := ScanFLVTags(f, 2<<20)
	if err != nil {
		t.Fatalf("ScanFLVTags error: %v", err)
	}
	if !scan.ValidHeader || scan.Status != "video_packet" || scan.CodedVideoTags < 1 {
		t.Fatalf("real FLV fixture scan unexpected: %+v", scan)
	}
	if scan.VideoTags < 1 || scan.FirstVideoCodec == "" {
		t.Fatalf("expected video tags/codec: %+v", scan)
	}

	// A plain 404 body is not FLV.
	scan2, err := ScanFLVTags(strings.NewReader("404 Not Found"), 4096)
	if err != nil {
		t.Fatal(err)
	}
	if scan2.Status != "not_flv" || scan2.ValidHeader {
		t.Fatalf("404 body scan=%+v want not_flv", scan2)
	}
}

func TestParseLastFrameCount(t *testing.T) {
	log := "frame=  12 fps= 30\rframe=  60 fps= 30\r"
	if got := parseLastFrameCount(log); got != 60 {
		t.Fatalf("parseLastFrameCount=%d want 60", got)
	}
	if got := parseLastFrameCount("nothing here"); got != 0 {
		t.Fatalf("empty log count=%d want 0", got)
	}
}

func newDiagnoseScenarioServer(t *testing.T, flvPath, scenario string) *httptest.Server {
	t.Helper()
	flvBytes, err := os.ReadFile(flvPath)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/cast_initiative", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if scenario == "busy" {
			_, _ = io.WriteString(w, `{"code":-4,"message":"session already active"}`)
			return
		}
		_, _ = io.WriteString(w, `{"code":0,"message":"success"}`)
	})
	mux.HandleFunc("/cast", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if scenario == "cast404" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "<html><body>not found</body></html>")
			return
		}
		_, _ = io.WriteString(w, `<html><body><div id="cast-page">PICO Cast /cast</div></body></html>`)
	})
	mux.HandleFunc("/test.flv", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/x-flv")
		switch scenario {
		case "media404":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "404 Not Found")
		case "mediaNoVideo":
			// Valid FLV header + PreviousTagSize0 followed by zero tag bytes:
			// the scanner must reject the tag structure / find no coded video.
			body := append([]byte("FLV\x01\x05\x00\x00\x00\x09"), make([]byte, 128)...)
			_, _ = w.Write(body)
		default:
			_, _ = w.Write(flvBytes)
		}
	})
	return httptest.NewServer(mux)
}

func diagnoseServerPort(t *testing.T, srv *httptest.Server) int {
	t.Helper()
	hostPort := strings.TrimPrefix(srv.URL, "http://")
	_, portStr, err := splitHostPort(hostPort)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func splitHostPort(hp string) (string, string, error) {
	i := strings.LastIndex(hp, ":")
	if i < 0 {
		return "", "", fmt.Errorf("no port in %q", hp)
	}
	return hp[:i], hp[i+1:], nil
}
