package cast

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// castFixtureSet holds deterministic ffmpeg-lavfi media built once per test
// binary. All fixtures are synthetic (testsrc/color/tpad/setpts) and contain
// no device identifiers or network addresses.
type castFixtureSet struct {
	dir         string
	ffmpeg      string
	clean30     string // 6s 30fps testsrc, exactly 180 frames, continuous motion
	badSegments string // 3s motion + 1.5s black + 2s freeze + 2s PTS gap, 225 frames
	rot180      string // 2s/6s testsrc with a 180-degree Display Matrix side data
	sampleFLV   string // 2s 30fps testsrc encoded as FLV with coded video tags
}

var (
	castFixturesOnce sync.Once
	castFixtures     *castFixtureSet
	castFixturesOK   bool
)

func castTestFixtures(t *testing.T) *castFixtureSet {
	t.Helper()
	castFixturesOnce.Do(func() {
		ff, err := exec.LookPath("ffmpeg")
		if err != nil {
			return
		}
		dir, err := os.MkdirTemp("", "spacepro-cast-fixtures-")
		if err != nil {
			return
		}
		f := &castFixtureSet{dir: dir, ffmpeg: ff}
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()

		mustRun := func(args ...string) {
			t.Helper()
			cmd := exec.CommandContext(ctx, ff, args...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				panic("fixture ffmpeg failed: ffmpeg " + joinArgs(args) + "\n" + string(out))
			}
		}

		f.clean30 = filepath.Join(dir, "clean30.mp4")
		mustRun("-y", "-v", "error", "-f", "lavfi",
			"-i", "testsrc=size=320x240:rate=30:duration=6",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "20", "-g", "30", f.clean30)

		segA := filepath.Join(dir, "seg-a.mp4")
		segB := filepath.Join(dir, "seg-b.mp4")
		segC := filepath.Join(dir, "seg-c.mp4")
		mustRun("-y", "-v", "error", "-f", "lavfi",
			"-i", "testsrc=size=320x240:rate=30:duration=3",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "20", "-g", "30", segA)
		mustRun("-y", "-v", "error", "-f", "lavfi",
			"-i", "color=c=black:size=320x240:rate=30:duration=1.5",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "20", "-g", "30", segB)
		mustRun("-y", "-v", "error", "-f", "lavfi",
			"-i", "testsrc=size=320x240:rate=30:duration=1",
			"-vf", "tpad=stop_mode=clone:stop_duration=2",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "20", "-g", "30", segC)

		listPath := filepath.Join(dir, "concat.txt")
		if err := os.WriteFile(listPath, []byte(
			"file '"+segA+"'\n"+
				"file '"+segB+"'\n"+
				"file '"+segC+"'\n"), 0o644); err != nil {
			panic(err)
		}
		concat := filepath.Join(dir, "concat.mp4")
		mustRun("-y", "-v", "error", "-f", "concat", "-safe", "0", "-i", listPath, "-c", "copy", concat)

		f.badSegments = filepath.Join(dir, "bad-segments.mp4")
		// Frames N>=135 (after the 90 motion + 45 black frames) get a +2s PTS
		// shift, inserting a ~2.033s presentation gap at the boundary.
		mustRun("-y", "-v", "error", "-i", concat,
			"-vf", "setpts='if(lt(N\\,135),PTS,PTS+2/TB)'",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "20", "-g", "30", f.badSegments)

		f.rot180 = filepath.Join(dir, "rot180.mp4")
		mustRun("-y", "-v", "error", "-display_rotation", "180", "-i", f.clean30, "-c", "copy", f.rot180)

		f.sampleFLV = filepath.Join(dir, "sample.flv")
		mustRun("-y", "-v", "error", "-f", "lavfi",
			"-i", "testsrc=size=320x240:rate=30:duration=2",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "20", "-g", "30",
			"-f", "flv", f.sampleFLV)

		castFixtures = f
		castFixturesOK = true
	})
	if !castFixturesOK || castFixtures == nil {
		t.Skip("ffmpeg not available; cast measure/diagnose fixture tests require FFmpeg")
	}
	return castFixtures
}

func joinArgs(args []string) string {
	out := ""
	for i, a := range args {
		if i > 0 {
			out += " "
		}
		out += a
	}
	return out
}
