package cast

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestCastWakeApplicationAcknowledgement(t *testing.T) {
	for _, tc := range []struct{ name, body, code string }{
		{"accepted", `{"code":0}`, ""},
		{"busy", `{"code":-2,"message":"DEVICE_BUSY"}`, "CAST_WAKE_REJECTED"},
		{"unknown-status", `{"code":37}`, "CAST_WAKE_REJECTED"},
		{"missing-code", `{"message":"success"}`, "CAST_WAKE_UNCONFIRMED"},
		{"null", `{"code":null}`, "CAST_WAKE_UNCONFIRMED"},
		{"player-html", "<html>Ready</html>", "CAST_WAKE_UNCONFIRMED"},
		{"oversize", `{"code":0,"message":"` + strings.Repeat("x", 4096) + `"}`, "CAST_WAKE_UNCONFIRMED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/cast_initiative" {
					t.Errorf("unexpected endpoint %s %s", r.Method, r.URL.Path)
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			u, _ := url.Parse(srv.URL)
			app, out, _ := newTestApp(cli.NewFakeRunner())
			root := cli.NewRootCommand(app)
			RegisterCastCommandsWithHooks(root, app, Hooks{HTTPClient: srv.Client()})
			root.SetArgs([]string{"cast", "flv-start", "--transport", "wifi", "--host", u.Hostname(), "--remote-port", u.Port(), "--json"})
			exit := cli.Execute(root, app)
			var env struct {
				OK    bool
				Error struct{ Code string }
			}
			if err := json.Unmarshal(out.Bytes(), &env); err != nil || env.OK != (tc.code == "") || env.Error.Code != tc.code || (exit == cli.ExitOK) != env.OK {
				t.Fatalf("unexpected exit %d and response %s", exit, out)
			}
		})
	}
}

func TestSampleMetadataAndDryRun(t *testing.T) {
	for _, bad := range []string{"frame:0 pts:0 pts_time:NOPTS", "frame:0 pts:0 pts_time:0\nlavfi.signalstats.YDIF=0", "frame:0 pts:0 pts_time:0\nlavfi.signalstats.YDIF=NaN"} {
		if _, err := readMeasurements(bad, false); err == nil {
			t.Fatalf("accepted malformed measurement %q", bad)
		}
	}
	v := sampleVideo{}
	v.measure([]measurement{{at: 0}, {at: 0.5, value: 2}, {at: 0.4, value: 2}}, 1)
	if v.BackwardsPTS != 1 {
		t.Fatalf("backward timestamps: %+v", v)
	}
	app, out, _ := newTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterCastCommands(root, app)
	root.SetArgs([]string{"cast", "sample-check", "--sample", "does-not-exist.mkv", "--dry-run", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK || !strings.Contains(out.String(), `"status": "not_checked"`) || len(app.Runner.(*cli.FakeRunner).Calls()) > 0 {
		t.Fatalf("dry-run touched media or failed: %s", out)
	}
}

func TestSampleCheckDecodedMedia(t *testing.T) {
	for _, bin := range []string{"ffprobe", "ffmpeg"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " unavailable")
		}
	}
	const moving = "testsrc2=s=128x72:r=30:d=3"
	const tone = "sine=f=440:r=48000:d=3"
	for _, tc := range []struct {
		name, video, audio string
		filters            []string
		want, wantAudio    string
	}{
		{"moving", moving, tone, nil, "sample_meets_thresholds", "signal_present"},
		{"fixed", "color=c=white:s=128x72:r=30:d=3", tone, nil, "unchanged_picture", "signal_present"},
		{"repeated-pts", moving, tone, []string{"-vf", "setpts=floor(N/2)*2/(30*TB)", "-fps_mode", "passthrough"}, "nonadvancing_timestamps", "signal_present"},
		{"half-motion", "testsrc2=s=128x72:r=15:d=3", tone, []string{"-vf", "fps=30"}, "motion_below_target", "signal_present"},
		{"pts-gap", moving, tone, []string{"-vf", "select='lt(t,0.5)+gt(t,2)'", "-fps_mode", "passthrough"}, "video_stall", "signal_present"},
		{"video-stopped", "testsrc2=s=128x72:r=30:d=1", tone, nil, "video_stall", "signal_present"},
		{"missing-audio", moving, "", nil, "audio_requirement_unsatisfied", "track_missing"},
		{"muted", moving, "anullsrc=r=48000:cl=mono:d=3", nil, "audio_requirement_unsatisfied", "below_threshold"},
		{"deleted-audio", moving, tone, []string{"-af", "aselect='not(between(t,0.5,2))'"}, "audio_requirement_unsatisfied", "signal_with_gaps"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "generated.mkv")
			args := []string{"-nostdin", "-v", "error", "-f", "lavfi", "-i", tc.video}
			if tc.audio != "" {
				args = append(args, "-f", "lavfi", "-i", tc.audio)
			}
			args = append(args, tc.filters...)
			args = append(args, "-c:v", "ffv1", "-threads", "1", "-c:a", "pcm_s16le", p)
			if data, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
				t.Fatalf("generate fixture: %v %s", err, data)
			}
			app, out, _ := newTestApp(cli.NewFakeRunner())
			app.Runner = cli.OSRunner{}
			root := cli.NewRootCommand(app)
			RegisterCastCommands(root, app)
			root.SetArgs([]string{"cast", "sample-check", "--sample", p, "--seconds", "3", "--min-motion-fps", "25", "--require-audio", "--json"})
			code := cli.Execute(root, app)
			var env struct {
				OK   bool
				Data sampleReport
			}
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			v, a := env.Data.Video, env.Data.Audio
			if (code == cli.ExitOK) != env.OK || env.OK != (tc.want == "sample_meets_thresholds") || env.Data.Status != tc.want || env.Data.Receiver != "not_observed" || a.Status != tc.wantAudio {
				t.Fatalf("unexpected exit %d and report %s", code, out)
			}
			switch tc.name {
			case "moving":
				if v.Frames != 90 || v.Changes != 89 {
					t.Errorf("unexpected motion: %+v", v)
				}
			case "fixed":
				if v.Frames != 90 || v.Changes != 0 {
					t.Errorf("unexpected fixed scene: %+v", v)
				}
			case "repeated-pts":
				if v.RepeatedPTS != 45 {
					t.Errorf("expected 45 repeated timestamps: %+v", v)
				}
			case "half-motion":
				if v.Changes != 44 {
					t.Errorf("expected 44 changes: %+v", v)
				}
			case "deleted-audio":
				if a.LongestQuiet < 1.4 {
					t.Errorf("missing audio gap: %+v", a)
				}
			}
			if strings.Contains(out.String(), p) || strings.Contains(out.String(), "lavfi.") {
				t.Fatalf("unexpected sample or decoder metadata in output: %v", out)
			}
		})
	}
}

func TestSampleCheckRejectsInvalidInputsBeforeOpeningFiles(t *testing.T) {
	for _, args := range [][]string{
		{"--sample", "https://example.test/live.flv"},
		{"--sample", "absent.mkv", "--min-motion-fps", "NaN"},
		{"--sample", "absent.mkv", "--min-size", "1080p"},
		{"--sample", "absent.mkv", "--audio-track", "0"},
		{"--sample", "absent.mkv", "--seconds", "0"},
	} {
		runner := cli.NewFakeRunner()
		app, _, _ := newTestApp(runner)
		root := cli.NewRootCommand(app)
		RegisterCastCommands(root, app)
		root.SetArgs(append([]string{"cast", "sample-check", "--dry-run", "--json"}, args...))
		if code := cli.Execute(root, app); code != cli.ExitValidation || len(runner.Calls()) != 0 {
			t.Fatalf("arguments %v opened an input or returned exit %d", args, code)
		}
	}
}
