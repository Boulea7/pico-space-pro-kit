package system

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/spf13/cobra"
)

type smokeResult struct {
	Preflight    apkPreflight    `json:"preflight"`
	Stage        string          `json:"stage"`
	PID          string          `json:"pid,omitempty"`
	PSSKB        int64           `json:"pss_kb"`
	Fatal        int             `json:"fatal"`
	ANR          int             `json:"anr"`
	Screenshot   *adb.Screenshot `json:"screenshot,omitempty"`
	Stopped      bool            `json:"stopped"`
	Error        string          `json:"error,omitempty"`
	CleanupError string          `json:"cleanup_error,omitempty"`
}

func smokeOne(ctx context.Context, c *adb.Client, file, shot string, delay time.Duration, r *smokeResult) (err error) {
	pkg := r.Preflight.Package
	if !apkClassName.MatchString(r.Preflight.Launcher) {
		return cli.ValidationError("SMOKE_NO_LAUNCHER", "No valid launchable activity found in the APK.")
	}
	r.Stage = "install"
	out, err := c.Install(ctx, file, true)
	if err != nil {
		return err
	}
	if fieldsLastLine(out) != "Success" {
		return cli.RuntimeError("SMOKE_INSTALL_FAILED", "Android did not confirm installation.", nil)
	}
	r.Stage = "cold_start"
	if _, err = c.Shell(ctx, "am force-stop "+pkg); err != nil {
		return err
	}
	if err = c.Wake(ctx); err != nil {
		return err
	}
	start, err := c.LogTime(ctx)
	if err != nil {
		return err
	}
	// am start may have launched the process even when the caller was interrupted.
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, stopErr := c.Shell(cleanup, "am force-stop "+pkg)
		r.Stopped = stopErr == nil
		if stopErr != nil {
			r.CleanupError = "SMOKE_STOP_FAILED"
			if err == nil {
				r.Stage = "stop"
				err = cli.RuntimeError(r.CleanupError, "Could not stop the package after the smoke run.", stopErr)
			}
		}
	}()
	// Android accepts a single quoted component, including nested Java class names.
	out, err = c.Shell(ctx, "am start -W -n '"+pkg+"/"+r.Preflight.Launcher+"'")
	if err != nil {
		return err
	}
	if !strings.Contains(out, "Status: ok") || strings.Contains(out, "Error:") {
		return cli.RuntimeError("SMOKE_LAUNCH_FAILED", "Android did not confirm activity startup.", nil)
	}
	r.Stage = "observe"
	if err = adb.Wait(ctx, delay); err != nil {
		return err
	}
	end, err := c.LogTime(ctx)
	if err != nil {
		return err
	}
	r.Fatal, r.ANR, err = c.AppEvents(ctx, pkg, start, end)
	if err != nil {
		return err
	}
	r.PID, err = c.Shell(ctx, "pidof "+pkg+" || true")
	if err != nil {
		return err
	}
	mem, err := c.Shell(ctx, "dumpsys meminfo "+pkg)
	if err != nil {
		return err
	}
	r.PSSKB = adb.TotalPSSKB(mem)
	r.Stage = "screenshot"
	if err = c.Wake(ctx); err != nil {
		return err
	}
	image, err := c.CapturePNG(ctx, shot, 0, 0)
	if err != nil {
		return err
	}
	r.Screenshot = &image
	if r.PID == "" || r.PSSKB <= 0 || r.Fatal+r.ANR > 0 {
		r.Stage = "observe"
		return cli.RuntimeError("SMOKE_UNHEALTHY", "Process, PSS or crash/ANR checks failed.", nil)
	}
	r.Stage = "complete"
	return nil
}

func fieldsLastLine(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func newSmokeCmd(app *cli.App) *cobra.Command {
	var wait int
	var dir string
	var files []string
	cmd := &cobra.Command{
		Use:   "smoke APK [APK...]",
		Short: "Verify, install, cold-launch, observe, capture and stop each APK",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			inputs := append(append([]string{}, files...), args...)
			if len(inputs) == 0 || wait < 0 || wait > 86400 || dir == "" {
				return cli.ValidationError("INVALID_SMOKE_INPUT", "Supply APKs, a destination directory and --wait between 0 and 86400 seconds.")
			}
			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, map[string]any{"dry_run": true, "apks": len(inputs), "wait_sec": wait, "steps": []string{"preflight", "install", "cold_start", "observe", "screenshot", "stop"}}, nil)
			}
			if err := app.RequireConfirm("install and exercise these APKs", "spacepro system smoke <apk> --confirm"); err != nil {
				return err
			}
			report := make([]smokeResult, 0, len(inputs))
			tc := resolveApkToolchain(app.Runner, app.Getenv)
			var firstErr error
			var client *adb.Client
			for i, file := range inputs {
				p, err := inspectReleaseAPK(cmd.Context(), file, tc)
				r := smokeResult{Preflight: p, Stage: "preflight"}
				if err == nil && client == nil {
					r.Stage = "device"
					var resolved *adb.Client
					resolved, _, err = adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(cmd.Context())
					if err == nil {
						client = resolved
					}
				}
				if err == nil {
					r.Stage = "output"
					if err = os.MkdirAll(dir, 0700); err == nil {
						// One output per input, including repeated runs of the same package in a batch.
						shot := filepath.Join(dir, fmt.Sprintf("%02d-%s.png", i+1, p.Package))
						file, err = filepath.Abs(file)
						if err == nil {
							err = smokeOne(cmd.Context(), client, file, shot, time.Duration(wait)*time.Second, &r)
						}
					}
				}
				if err != nil {
					r.Error = cli.AsCLIError(err).Detail.Code
					if firstErr == nil {
						firstErr = err
					}
				}
				report = append(report, r)
				if cmd.Context().Err() != nil {
					break
				}
			}
			if firstErr != nil {
				return app.WriteFailedResult(cmd, nil, report, cli.NewError(cli.ExitCodeOf(firstErr), "SMOKE_FAILED", "One or more smoke runs failed. Inspect the per-APK results."), func(w io.Writer, _ bool) { _ = json.NewEncoder(w).Encode(cli.RedactValue(report)) })
			}
			return app.WriteResult(cmd, nil, report, nil)
		},
	}
	cmd.Flags().StringArrayVar(&files, "apk", nil, "Input APK (repeatable)")
	cmd.Flags().StringVar(&dir, "out-dir", "smoke-shots", "Screenshot directory")
	cmd.Flags().IntVar(&wait, "wait", 5, "Seconds after startup before sampling")
	cli.AnnotateMutating(cmd, true)
	return cmd
}
