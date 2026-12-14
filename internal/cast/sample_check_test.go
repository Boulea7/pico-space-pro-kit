package cast

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"path/filepath"
	"strconv"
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
		{"deleted-audio", moving, tone, []string{"-bsf:a", "noise=amount=0:drop='between(pts*tb,0.5,2)'"}, "audio_requirement_unsatisfied", "signal_with_gaps"},
		{"missing-exact-second", moving, tone, []string{"-af", "asetnsamples=n=480:p=0", "-bsf:a", "noise=amount=0:drop='gte(pts*tb,0.53)*lt(pts*tb,1.53)'"}, "audio_requirement_unsatisfied", "signal_with_gaps"},
		{"silent-exact-second", moving, tone, []string{"-af", "aeval='if(between(t,0.535,1.535),0,val(0))'"}, "audio_requirement_unsatisfied", "signal_with_gaps"},
		{"shorter-silence", moving, tone, []string{"-af", "aeval='if(between(t,0.535,1.485),0,val(0))'"}, "sample_meets_thresholds", "signal_present"},
		{"trailing-silence", moving, tone, []string{"-af", "aeval='if(gte(t,1.955),0,val(0))'"}, "audio_requirement_unsatisfied", "signal_with_gaps"},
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
			switch tc.name {
			case "deleted-audio":
				checkFixtureAudioGap(t, p, 1.49, 1.50)
			case "missing-exact-second":
				checkFixtureAudioGap(t, p, 0.999, 1.001)
			case "silent-exact-second":
				checkFixtureAudioGap(t, p, 0, 0.002)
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
			case "missing-exact-second", "silent-exact-second":
				if a.LongestQuiet < 1 || a.LongestQuiet > 1.001 {
					t.Errorf("expected one second without sound: %+v", a)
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

// Check container packet times separately from the decoder under test. Some
// FFmpeg builds let all PCM packets through an aselect-based fixture.
func checkFixtureAudioGap(t *testing.T, path string, low, high float64) {
	t.Helper()
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "a:0",
		"-show_entries", "packet=pts_time,duration_time", "-of", "csv=p=0", path).Output()
	if err != nil {
		t.Fatal(err)
	}
	lastEnd, longest := 0.0, 0.0
	for row := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		pts, duration, ok := strings.Cut(row, ",")
		start, ptsErr := strconv.ParseFloat(pts, 64)
		length, durErr := strconv.ParseFloat(duration, 64)
		if !ok || ptsErr != nil || durErr != nil || length <= 0 {
			t.Fatalf("invalid fixture packet timings: %q", row)
		}
		longest = max(longest, start-lastEnd)
		lastEnd = start + length
	}
	if lastEnd < 2.99 || longest < low || longest > high {
		t.Fatalf("invalid fixture: last audio ends at %.4fs, largest packet gap %.4fs, expected %.4f–%.4fs", lastEnd, longest, low, high)
	}
}
