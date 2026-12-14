package wireless

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const flClashPackage = "com.follow.clash"

// Scoped storage belongs to the installed app. This directory is distinct from
// the profile database and from the system file picker's shared Downloads.
const flClashStageDir = "/sdcard/Android/data/" + flClashPackage + "/files/spacepro-import"

type flClashState struct {
	Installed      bool   `json:"installed"`
	MainProcess    bool   `json:"main_process_running"`
	PrivateStaging string `json:"private_staging"`
	ProfileImport  string `json:"profile_import"`
	ActiveProfile  string `json:"active_profile"`
	Inbound        string `json:"proxy_inbound"`
	Picker         string `json:"picker,omitempty"`
	NextStep       string `json:"next_step"`
}

func newFlClashCmd(app *cli.App) *cobra.Command {
	group := cli.NewGroupCommand("flclash", "Check FlClash and deliver a private profile", "Manage FlClash on one authorized PICO Space Pro through its existing ADB connection.")
	status := &cobra.Command{
		Use: "status", Short: "Inspect the installed app and private staging without opening FlClash", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := flClashDevice(cmd.Context(), app)
			if err != nil {
				return err
			}
			state, err := readFlClashState(cmd.Context(), client)
			if err != nil {
				return err
			}
			return renderFlClash(cmd, app, state)
		},
	}
	cli.AnnotateReadOnly(status)
	var profile, pickerAPK string
	stage := &cobra.Command{
		Use: "stage --profile <local.yaml>", Short: "Deliver and verify a private YAML copy in FlClash's own external files directory", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			input, err := openFlClashProfile(profile)
			if err != nil {
				return err
			}
			defer input.Close()
			ctx := cmd.Context()
			client, err := flClashDevice(ctx, app)
			if err != nil {
				return err
			}
			state, err := readFlClashState(ctx, client)
			if err != nil {
				return err
			}
			if !state.Installed {
				return cli.ValidationError("FLCLASH_NOT_INSTALLED", "The selected headset does not have FlClash installed.")
			}
			if pickerAPK != "" {
				if err := verifyPrivatePicker(ctx, app, client, pickerAPK); err != nil {
					return err
				}
				state.Picker = "signed_apk_matched"
			}
			if app.Options.DryRun {
				state.PrivateStaging = "planned"
			} else {
				if err := app.RequireConfirm("stage a private profile on the selected headset", "spacepro wireless flclash stage --profile <local.yaml> --confirm"); err != nil {
					return err
				}
				snapshot, digest, cleanup, err := snapshotFlClashProfile(input)
				if err != nil {
					return err
				}
				defer cleanup()
				if pickerAPK == "" {
					state.PrivateStaging, err = stageFlClashProfile(ctx, client, snapshot, digest)
				} else {
					state.Picker, err = handoffFlClashPicker(ctx, app, client, snapshot, digest, 2*time.Minute)
					state.PrivateStaging = "cleared"
					state.NextStep = "In FlClash verify the saved profile, then check its active rules and HTTPS inbound."
				}
				if err != nil {
					return err
				}
			}
			return renderFlClash(cmd, app, state)
		},
	}
	stage.Flags().StringVar(&profile, "profile", "", "Local Android-ready YAML. Its original name and contents are omitted from output")
	stage.Flags().StringVar(&pickerAPK, "picker-apk", "", "Match the installed helper against your reviewed, signed local APK, then open FlClash's file picker within two minutes")
	_ = stage.MarkFlagRequired("profile")
	cli.AnnotateMutating(stage, true)
	group.AddCommand(status, stage, newFlClashProbeCmd(app))
	return group
}

func flClashDevice(ctx context.Context, app *cli.App) (*adb.Client, error) {
	target := adb.NewClient(app.Runner, app.DeviceSerial())
	if target.Serial == "" {
		devices, err := target.Devices(ctx)
		if err != nil {
			return nil, flClashDeviceError(err)
		}
		for _, device := range devices {
			if device.State != "device" {
				continue
			}
			if target.Serial != "" {
				return nil, cli.ValidationError("FLCLASH_SELECT_DEVICE", "Several ADB transports are online. Specify the intended headset with --device.")
			}
			target = target.WithSerial(device.Serial)
		}
	}
	client, device, err := target.ResolveClient(ctx)
	if err != nil {
		return nil, flClashDeviceError(err)
	}
	model := device.Model
	if model == "" {
		model, err = client.Shell(ctx, "getprop ro.product.model")
		if err != nil {
			return nil, cli.OfflineError("FLCLASH_MODEL_UNAVAILABLE", "The selected device model could not be verified.")
		}
	}
	if model != "B3110" && !strings.EqualFold(strings.ReplaceAll(model, "_", " "), "PICO Space Pro") {
		return nil, cli.ValidationError("FLCLASH_WRONG_DEVICE", "Select the authorized PICO Space Pro.")
	}
	return client, nil
}

func flClashDeviceError(err error) error {
	e := cli.AsCLIError(err)
	return cli.NewError(e.ExitCode, e.Detail.Code, "Select one online, authorized headset using an existing ADB transport.").WithRemediation("When several devices are connected, specify the target locally with --device.")
}

func readFlClashState(ctx context.Context, client *adb.Client) (flClashState, error) {
	// Emit only three tokens on-device. Package paths, process IDs, Wi-Fi,
	// profile contents and runtime connections never enter the output.
	const query = `pkgs=$(pm list packages com.follow.clash) || exit 1
if ! printf '%s\n' "$pkgs" | grep -qx 'package:com.follow.clash'; then echo 'absent stopped none'; exit 0; fi
process=stopped
if pidof com.follow.clash >/dev/null 2>&1; then process=running; fi
d='` + flClashStageDir + `'
staged=none
if [ -d "$d" ]; then
  if [ ! -r "$d" ]; then staged=unknown
  else for f in "$d"/profile-*.yaml; do if [ -f "$f" ]; then staged=present; break; fi; done; fi
fi
echo "installed $process $staged"`
	out, err := client.Shell(ctx, query)
	fields := strings.Fields(out)
	state := flClashState{ProfileImport: "unobserved", ActiveProfile: "unobserved", Inbound: "unmeasured",
		NextStep: "Open FlClash → Profiles → Add → File and select a document you control. Verify the active profile there, then use wireless flclash probe."}
	if err != nil || len(fields) != 3 ||
		(fields[0] != "installed" && fields[0] != "absent") ||
		(fields[1] != "running" && fields[1] != "stopped") ||
		(fields[2] != "none" && fields[2] != "present" && fields[2] != "unknown") {
		return state, cli.OfflineError("FLCLASH_STATUS_UNAVAILABLE", "The headset could not provide a valid FlClash status.")
	}
	state.Installed = fields[0] == "installed"
	state.MainProcess = fields[1] == "running"
	state.PrivateStaging = fields[2]
	if !state.Installed {
		state.NextStep = "Install the official Android build on the selected headset."
	}
	return state, nil
}

func openFlClashProfile(path string) (*os.File, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".yml" && ext != ".yaml" {
		return nil, cli.ValidationError("FLCLASH_YAML_REQUIRED", "Choose a local .yaml or .yml profile.")
	}
	src, err := os.Open(path)
	if err != nil {
		return nil, cli.ValidationError("FLCLASH_PROFILE_UNREADABLE", "The selected local profile cannot be read.")
	}
	info, err := src.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		src.Close()
		return nil, cli.ValidationError("FLCLASH_YAML_REQUIRED", "Choose a nonempty regular YAML file.")
	}
	return src, nil
}

// Snapshot once after confirmation so adb always reads the same bytes we hash.
func snapshotFlClashProfile(src *os.File) (string, string, func(), error) {
	tmp, err := os.CreateTemp("", "spacepro-flclash-*.yaml")
	if err != nil {
		return "", "", nil, cli.RuntimeError("FLCLASH_SNAPSHOT_FAILED", "Could not prepare a private local snapshot.", nil)
	}
	cleanup := func() { _ = os.Remove(tmp.Name()) }
	sum := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(tmp, sum), src)
	closeErr := tmp.Close()
	if copyErr != nil || closeErr != nil || size == 0 {
		cleanup()
		return "", "", nil, cli.RuntimeError("FLCLASH_SNAPSHOT_FAILED", "Could not read a complete private snapshot.", nil)
	}
	return tmp.Name(), hex.EncodeToString(sum.Sum(nil)), cleanup, nil
}

func stageFlClashProfile(ctx context.Context, client *adb.Client, snapshot, digest string) (string, error) {
	dest := flClashStageDir + "/profile-" + digest + ".yaml"
	existing, err := client.Shell(ctx, "if [ -f '"+dest+"' ]; then sha256sum '"+dest+"' | cut -d' ' -f1; else echo absent; fi")
	if err != nil {
		return "", cli.OfflineError("FLCLASH_STAGING_UNAVAILABLE", "Could not inspect FlClash's staging directory.")
	}
	if existing == digest {
		return "already_verified", nil
	}
	if existing != "absent" {
		return "", cli.ConflictError("FLCLASH_STAGING_CONFLICT", "An existing staged file failed verification.", "Inspect the staging copy before retrying.")
	}
	var nonce [12]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", cli.RuntimeError("FLCLASH_TEMP_FAILED", "Could not allocate a unique staging name.", nil)
	}
	part := fmt.Sprintf("%s/.partial-%x", flClashStageDir, nonce)
	if _, err := client.Shell(ctx, "umask 077; mkdir -p '"+flClashStageDir+"'"); err != nil {
		return "", cli.RuntimeError("FLCLASH_PRIVATE_STAGE_DENIED", "Android did not allow writing to the package-scoped directory.", nil)
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		_, _ = client.Shell(cleanupCtx, "rm -f '"+part+"'")
	}()
	if err := client.Push(ctx, snapshot, part); err != nil {
		return "", cli.RuntimeError("FLCLASH_PUSH_FAILED", "The selected headset did not receive the complete staging copy.", nil)
	}
	// Digest and names use hexadecimal generated here; no user-controlled path
	// or content is interpolated. Only a complete matching copy is committed.
	actual, err := client.Shell(ctx, "sha256sum '"+part+"' | cut -d' ' -f1")
	if err != nil || actual != digest {
		return "", cli.RuntimeError("FLCLASH_VERIFY_FAILED", "The staged file did not match the local snapshot.", nil)
	}
	if _, err := client.Shell(ctx, "mv '"+part+"' '"+dest+"'"); err != nil {
		return "", cli.RuntimeError("FLCLASH_COMMIT_FAILED", "Could not finalize the verified staging copy.", nil)
	}
	return "verified", nil
}

func renderFlClash(cmd *cobra.Command, app *cli.App, state flClashState) error {
	return app.WriteResult(cmd, nil, state, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "FlClash", color)
		cli.PrintKV(w, "Installed", fmt.Sprint(state.Installed))
		cli.PrintKV(w, "Main process running", fmt.Sprint(state.MainProcess))
		cli.PrintKV(w, "Private staging", state.PrivateStaging)
		if state.Picker != "" {
			cli.PrintKV(w, "Private file picker", state.Picker)
		}
		cli.PrintKV(w, "Profile import", state.ProfileImport)
		cli.PrintKV(w, "Active profile", state.ActiveProfile)
		cli.PrintKV(w, "Proxy inbound", state.Inbound)
		cli.PrintHint(w, state.NextStep, color)
	})
}
