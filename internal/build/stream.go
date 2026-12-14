package build

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// lineRedactWriter buffers partial lines and redacts each complete line
// before forwarding it. This lets streamed subprocess output land in the
// build log (and, in human mode, on stderr) in real time without bypassing
// the same secret/PII masking applied to the buffered log path.
type lineRedactWriter struct {
	w   io.Writer
	buf []byte
}

func (lw *lineRedactWriter) Write(p []byte) (int, error) {
	lw.buf = append(lw.buf, p...)
	for {
		idx := bytes.IndexByte(lw.buf, '\n')
		if idx < 0 {
			break
		}
		line := lw.buf[:idx+1]
		lw.buf = append([]byte(nil), lw.buf[idx+1:]...)
		if _, err := io.WriteString(lw.w, cli.RedactString(string(line))); err != nil {
			return 0, err
		}
	}
	return len(p), nil
}

// flush writes any trailing partial line (no trailing newline yet).
func (lw *lineRedactWriter) flush() {
	if len(lw.buf) == 0 {
		return
	}
	_, _ = io.WriteString(lw.w, cli.RedactString(string(lw.buf)))
	lw.buf = nil
}

// firstWritePrefixWriter writes prefix once before the first downstream write.
type firstWritePrefixWriter struct {
	w      io.Writer
	prefix []byte
	done   bool
}

func (pw *firstWritePrefixWriter) Write(p []byte) (int, error) {
	if !pw.done {
		pw.done = true
		if _, err := pw.w.Write(pw.prefix); err != nil {
			return 0, err
		}
	}
	return pw.w.Write(p)
}

// stageLogStream frames one stage's live output in the build log using the
// same header / [stderr] / [exit] layout as writeStageLog.
type stageLogStream struct {
	f      *os.File
	stdout *lineRedactWriter
	stderr *lineRedactWriter
}

func newStageLogStream(f *os.File, st plannedStage) *stageLogStream {
	fmt.Fprintf(f, "\n$ %s\n", cli.RedactString(strings.Join(st.Command, " ")))
	for _, e := range st.Env {
		fmt.Fprintf(f, "# env %s\n", cli.RedactString(e))
	}
	s := &stageLogStream{f: f}
	s.stdout = &lineRedactWriter{w: f}
	s.stderr = &lineRedactWriter{w: &firstWritePrefixWriter{
		w:      f,
		prefix: []byte("\n[stderr]\n"),
	}}
	return s
}

func (s *stageLogStream) finish(exitCode int) {
	s.stdout.flush()
	s.stderr.flush()
	fmt.Fprintf(s.f, "\n[exit=%d]\n", exitCode)
}

// humanStageProgress prints one progress line per stage transition to
// app.ErrOut in human format so a long Gradle/Go run never looks frozen.
// Machine formats keep using NDJSON phase events only.
func humanStageProgress(app *cli.App, color bool, status, name string, durationMS int64, exitCode int) {
	if app == nil || app.Format() != "human" || app.ErrOut == nil {
		return
	}
	switch status {
	case "start":
		fmt.Fprintf(app.ErrOut, "%s %s ...\n", cli.Badge("RUN", color), name)
	case "ok":
		fmt.Fprintf(app.ErrOut, "%s %s ok (%dms)\n", cli.Badge("OK", color), name, durationMS)
	case "failed":
		fmt.Fprintf(app.ErrOut, "%s %s failed (%dms, exit %d)\n",
			cli.Badge("FAIL", color), name, durationMS, exitCode)
	}
}

// stageRunResult is the normalized outcome of executing one planned stage,
// regardless of whether the runner supports streaming.
type stageRunResult struct {
	stdout   string
	stderr   string
	exitCode int
	err      error
	streamed bool
}

// runPlannedStage executes one stage, capturing output into buffers and
// teeing it live to the build log (and human stderr when applicable).
// Runners implementing cli.StreamingRunner get live streaming; other runners
// (notably the test FakeRunner) use the buffered CommandRunner path and the
// stage log is written afterwards via writeStageLog.
func runPlannedStage(ctx context.Context, app *cli.App, logFile *os.File, st plannedStage) stageRunResult {
	if sr, ok := app.Runner.(cli.StreamingRunner); ok {
		var stdoutBuf, stderrBuf bytes.Buffer
		logStream := newStageLogStream(logFile, st)
		stdoutWriters := []io.Writer{&stdoutBuf, logStream.stdout}
		stderrWriters := []io.Writer{&stderrBuf, logStream.stderr}
		if app.Format() == "human" {
			stdoutWriters = append(stdoutWriters, &lineRedactWriter{w: app.ErrOut})
			stderrWriters = append(stderrWriters, &lineRedactWriter{w: app.ErrOut})
		}
		res, err := sr.RunWithEnvStream(ctx, st.Env,
			io.MultiWriter(stdoutWriters...), io.MultiWriter(stderrWriters...),
			st.Command[0], st.Command[1:]...)
		logStream.finish(res.ExitCode)
		return stageRunResult{
			stdout:   stdoutBuf.String(),
			stderr:   stderrBuf.String(),
			exitCode: res.ExitCode,
			err:      err,
			streamed: true,
		}
	}

	res, err := app.Runner.RunWithEnv(ctx, st.Env, st.Command[0], st.Command[1:]...)
	writeStageLog(logFile, st, res)
	return stageRunResult{
		stdout:   res.Stdout,
		stderr:   res.Stderr,
		exitCode: res.ExitCode,
		err:      err,
	}
}
