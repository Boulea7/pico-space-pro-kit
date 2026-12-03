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
	"regexp"
	"slices"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const privatePickerPackage = "dev.spacepro.privateprofile.qa"

func findAPKSigner(runner cli.CommandRunner) string {
	if signer, err := runner.LookPath("apksigner"); err == nil {
		return signer
	}
	home, _ := os.UserHomeDir()
	roots := []string{os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT"), filepath.Join(home, "Library", "Android", "sdk"), filepath.Join(home, "Android", "Sdk")}
	for _, root := range roots {
		if root == "" {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(root, "build-tools", "*", "apksigner*"))
		slices.Reverse(matches)
		for _, path := range matches {
			if filepath.Base(path) != "apksigner" && filepath.Base(path) != "apksigner.bat" {
				continue
			}
			if signer, err := runner.LookPath(path); err == nil {
				return signer
			}
		}
	}
	return ""
}

func verifyPrivatePicker(ctx context.Context, app *cli.App, client *adb.Client, path string) error {
	signer := findAPKSigner(app.Runner)
	if signer == "" {
		return cli.ValidationError("FLCLASH_APKSIGNER_MISSING", "Install Android SDK Build Tools to verify the reviewed helper APK.")
	}
	// Verify and hash the same snapshot even if the caller's file changes.
	apk, err := os.Open(path)
	if err != nil {
		return cli.ValidationError("FLCLASH_PICKER_APK_UNREADABLE", "Choose the signed local helper APK you built from the reviewed source.")
	}
	defer apk.Close()
	stat, err := apk.Stat()
	if err != nil || !stat.Mode().IsRegular() {
		return cli.ValidationError("FLCLASH_PICKER_APK_UNREADABLE", "Choose a regular local helper APK.")
	}
	snapshot, err := os.CreateTemp("", "spacepro-picker-*.apk")
	if err != nil {
		return cli.RuntimeError("FLCLASH_PICKER_VERIFY_FAILED", "Unable to verify a private snapshot of the helper APK.", nil)
	}
	defer os.Remove(snapshot.Name())
	h := sha256.New()
	size, err := io.Copy(io.MultiWriter(h, snapshot), apk)
	closeErr := snapshot.Close()
	if err != nil || closeErr != nil || size == 0 {
		return cli.ValidationError("FLCLASH_PICKER_APK_UNREADABLE", "The local helper APK was incomplete.")
	}
	if _, err = app.Runner.Run(ctx, signer, "verify", snapshot.Name()); err != nil {
		return cli.ValidationError("FLCLASH_PICKER_SIGNATURE_INVALID", "Android signature verification failed for the reviewed helper APK.")
	}
	// One installed base APK is expected. Capture only its digest, never the
	// app's randomized install path or the signing certificate's subject.
	const digestCmd = `dumpsys package dev.spacepro.privateprofile.qa | grep -Eq "versionCode=2([[:space:]]|$)" || exit 1
p=$(pm path dev.spacepro.privateprofile.qa) || exit 1
[ "$(printf '%s\n' "$p" | grep -c '^package:')" = 1 ] || exit 1
case "$p" in package:*/base.apk) sha256sum "${p#package:}" | cut -d' ' -f1 ;; *) exit 1 ;; esac`
	remote, err := client.Shell(ctx, digestCmd)
	if err != nil || remote != hex.EncodeToString(h.Sum(nil)) {
		return cli.ValidationError("FLCLASH_PICKER_APK_MISMATCH", "Install the reviewed protocol-v2 helper and select its byte-for-byte identical local signed APK.")
	}
	return nil
}

func pickerCommand(script string) string {
	// Each caller constructs scripts exclusively from static text, checked
	// decimal inode numbers, or random/hashed hexadecimal tokens.
	return "run-as " + privatePickerPackage + " sh -c '" + script + "'"
}

func handoffFlClashPicker(ctx context.Context, app *cli.App, client *adb.Client, snapshot, digest string, timeout time.Duration) (outcome string, resultErr error) {
	runner, ok := app.Runner.(cli.InteractiveRunner)
	if !ok {
		return "", cli.RuntimeError("FLCLASH_ADB_STREAM_UNAVAILABLE", "This ADB runner cannot stream private data to the file picker.", nil)
	}
	var nonce [12]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", cli.RuntimeError("FLCLASH_TEMP_FAILED", "Could not allocate a unique private delivery.", nil)
	}
	part := fmt.Sprintf("files/.delivery-%x", nonce)
	owner := fmt.Sprintf("files/.pickup-lock/%x", nonce)
	input, err := os.Open(snapshot)
	if err != nil {
		return "", cli.RuntimeError("FLCLASH_SNAPSHOT_FAILED", "Cannot read the prepared private snapshot.", nil)
	}
	defer input.Close()
	defer func() {
		cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		// Only the caller holding its unique token can clear the shared slot.
		cleanup := "set -e; if [ -f " + owner + " ]; then " +
			"if [ -f files/pending.yaml ]; then i=$(stat -c %i files/pending.yaml); rm -f files/pending.yaml files/read-$i files/end-$i; fi; " +
			"rm -f " + owner + "; rmdir files/.pickup-lock; fi; rm -f " + part
		if _, err := client.Shell(cleanCtx, pickerCommand(cleanup)); err != nil {
			resultErr = cli.RuntimeError("FLCLASH_PICKER_CLEANUP_UNCONFIRMED", "Reconnect the selected headset and remove only your temporary helper to clear its private copy.", nil)
		}
	}()
	write := "umask 077; mkdir -p files && cat > " + part + " && chmod 600 " + part
	err = runner.RunAttached(ctx, input, io.Discard, io.Discard, client.Binary, client.Args("shell", "-T", pickerCommand(write))...)
	if err != nil {
		return "", cli.RuntimeError("FLCLASH_PICKER_PUSH_FAILED", "The private file provider did not receive the complete stream.", nil)
	}
	// Android SELinux can deny hard links even in an app's own data. mkdir
	// claims the slot atomically; rename makes only verified bytes visible.
	publish := "set -e; h=$(sha256sum " + part + "); [ \"${h%% *}\" = " + digest + " ] || { echo mismatch; exit 0; }; " +
		"mkdir files/.pickup-lock 2>/dev/null || { echo occupied; exit 0; }; " +
		"if [ -e files/pending.yaml ]; then rmdir files/.pickup-lock; echo occupied; exit 0; fi; " +
		": > " + owner + "; mv " + part + " files/pending.yaml; stat -c %i files/pending.yaml"
	inode, err := client.Shell(ctx, pickerCommand(publish))
	if err != nil || !validPickerInode.MatchString(inode) {
		if inode == "occupied" {
			return "", cli.ConflictError("FLCLASH_PICKER_BUSY", "The private picker already has a pending document.", "Finish or cancel that delivery before trying this one.")
		}
		return "", cli.RuntimeError("FLCLASH_PICKER_BYTES_UNVERIFIED", "The private file provider could not verify and publish the exact local bytes.", nil)
	}
	fmt.Fprintln(app.ErrOut, "FlClash → Profiles → Add → File → PICO 私有配置 → PICO-personal-matched.yaml")
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(350 * time.Millisecond)
	defer ticker.Stop()
	check := "if [ -f files/end-" + inode + " ]; then echo end; elif [ -f files/read-" + inode + " ]; then echo closed; else echo waiting; fi"
	for {
		select {
		case <-waitCtx.Done():
			return "", cli.RuntimeError("FLCLASH_PICKER_TIMEOUT", "FlClash did not acknowledge the selected file before the pickup window closed.", nil)
		case <-ticker.C:
			state, err := client.Shell(waitCtx, pickerCommand(check))
			if err != nil {
				return "", cli.OfflineError("FLCLASH_PICKER_STATUS_UNAVAILABLE", "The selected headset could not confirm the file pickup.")
			}
			switch state {
			case "end":
				return "read_to_end", nil
			case "closed":
				return "opened_and_closed", nil
			case "waiting":
			default:
				return "", cli.RuntimeError("FLCLASH_PICKER_STATUS_INVALID", "The helper returned an unexpected pickup status.", nil)
			}
		}
	}
}

var validPickerInode = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)
