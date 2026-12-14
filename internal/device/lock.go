package device

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	defaultLeaseTTL   = 15 * time.Minute
	maxLeaseTTL       = 24 * time.Hour
	leaseRecordSchema = 1
)

var validLeaseIntents = []string{"read-only", "install", "qa", "reboot", "flash"}

// LeaseRecord is the on-disk JSON advisory lease written with 0600 permissions.
type LeaseRecord struct {
	Version    int       `json:"version"`
	Owner      string    `json:"owner"`
	Intent     string    `json:"intent"`
	PID        int       `json:"pid"`
	Device     string    `json:"device,omitempty"`
	AcquiredAt time.Time `json:"acquired_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	TTLSeconds int64     `json:"ttl_seconds"`
}

// LeaseStatusResult is the structured JSON payload of `spacepro device lock status`.
type LeaseStatusResult struct {
	LeaseFile        string     `json:"lease_file"`
	Locked           bool       `json:"locked"`
	Owner            string     `json:"owner,omitempty"`
	Intent           string     `json:"intent,omitempty"`
	PID              int        `json:"pid,omitempty"`
	Device           string     `json:"device,omitempty"`
	AcquiredAt       *time.Time `json:"acquired_at,omitempty"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
	RemainingSeconds int64      `json:"remaining_seconds,omitempty"`
	Stale            bool       `json:"stale"`
}

// LeaseMutationResult is the structured JSON payload of `device lock acquire` / `release`.
type LeaseMutationResult struct {
	Action        string     `json:"action"` // acquire | release
	DryRun        bool       `json:"dry_run,omitempty"`
	LeaseFile     string     `json:"lease_file"`
	Locked        bool       `json:"locked"`
	Acquired      bool       `json:"acquired,omitempty"`
	Released      bool       `json:"released,omitempty"`
	Renewed       bool       `json:"renewed,omitempty"`
	Forced        bool       `json:"forced,omitempty"`
	ReplacedStale bool       `json:"replaced_stale,omitempty"`
	Owner         string     `json:"owner,omitempty"`
	Intent        string     `json:"intent,omitempty"`
	PID           int        `json:"pid,omitempty"`
	Device        string     `json:"device,omitempty"`
	AcquiredAt    *time.Time `json:"acquired_at,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	PreviousOwner string     `json:"previous_owner,omitempty"`
	Stale         bool       `json:"stale,omitempty"`
}

func newLockCmd(app *cli.App, hooks Hooks) *cobra.Command {
	lockCmd := cli.NewGroupCommand(
		"lock",
		"Manage a file-backed advisory device lease to prevent multi-agent collisions on a shared PICO Space Pro",
		"Coordinates concurrent agents and humans sharing one headset by maintaining an atomic 0600 JSON lease file (~/.local/state/spacepro/device-lease.json). "+
			"Prevents surprise reboots, Ship Mode shutdowns, and interrupted soak/smoke runs across parallel sessions.",
	)

	lockCmd.AddCommand(
		newLockStatusCmd(app, hooks),
		newLockAcquireCmd(app, hooks),
		newLockReleaseCmd(app, hooks),
	)

	return lockCmd
}

func newLockStatusCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var leaseFile string

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Inspect the current shared-device advisory lease status and expiry",
		Example: "  spacepro device lock status --json\n" +
			"  spacepro device lock status --lease-file /tmp/headset.lease.json --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := resolveLeasePath(app, leaseFile)
			if err != nil {
				return err
			}
			now := lockNow(hooks)
			rec, exists, err := readLeaseFile(path)
			if err != nil {
				return err
			}
			res := buildLeaseStatus(path, rec, exists, now)
			return app.WriteResult(cmd, nil, res, renderLeaseStatusHuman(app, res))
		},
	}

	cmd.Flags().StringVar(&leaseFile, "lease-file", "", "Path to advisory lease JSON file (default: ~/.local/state/spacepro/device-lease.json)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newLockAcquireCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		owner     string
		intent    string
		ttl       time.Duration
		force     bool
		leaseFile string
	)

	cmd := &cobra.Command{
		Use:   "acquire",
		Short: "Acquire or renew the shared-device advisory lease (refuses if another active owner holds it)",
		Example: "  spacepro device lock acquire --owner codex-qa --intent qa --ttl 15m --json\n" +
			"  spacepro device lock acquire --owner human --intent reboot --force --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			resolvedOwner := resolveLeaseOwner(app, owner)
			if resolvedOwner == "" {
				return cli.ValidationError("INVALID_LOCK_OWNER", "--owner is required to acquire a device lease.").
					WithRemediation("Pass --owner <session-or-agent-id> or set SPACEPRO_LOCK_OWNER.")
			}

			intent = strings.ToLower(strings.TrimSpace(intent))
			if !slices.Contains(validLeaseIntents, intent) {
				return cli.ValidationError(
					"INVALID_LOCK_INTENT",
					fmt.Sprintf("Unsupported --intent %q (expected one of: %s).", intent, strings.Join(validLeaseIntents, ", ")),
				).WithRemediation("Pass --intent read-only|install|qa|reboot|flash.")
			}

			if ttl <= 0 || ttl > maxLeaseTTL {
				return cli.ValidationError(
					"INVALID_LOCK_TTL",
					fmt.Sprintf("--ttl must be > 0 and <= %s (got %s).", maxLeaseTTL, ttl),
				).WithRemediation("Pass a positive duration such as --ttl 15m or --ttl 30m.")
			}

			path, err := resolveLeasePath(app, leaseFile)
			if err != nil {
				return err
			}

			now := lockNow(hooks)
			existing, exists, err := readLeaseFile(path)
			if err != nil && !force {
				return err
			}

			stale := false
			active := false
			if exists && err == nil {
				stale = isLeaseStale(existing, now)
				active = !stale
			}

			if active && existing.Owner != resolvedOwner && !force {
				conflictData := buildLeaseStatus(path, existing, true, now)
				conflictErr := cli.ConflictError(
					"DEVICE_LEASE_CONFLICT",
					fmt.Sprintf("Device lease is held by %q (intent=%s, pid=%d, expires=%s).", existing.Owner, existing.Intent, existing.PID, existing.ExpiresAt.UTC().Format(time.RFC3339)),
					"Wait for the active lease to expire, coordinate with the owner, or re-run with --force only if that session is dead.",
					"spacepro device lock status --json",
				)
				return app.WriteFailedResult(cmd, nil, conflictData, conflictErr, renderLeaseStatusHuman(app, conflictData))
			}

			expiresAt := now.Add(ttl)
			rec := LeaseRecord{
				Version:    leaseRecordSchema,
				Owner:      resolvedOwner,
				Intent:     intent,
				PID:        os.Getpid(),
				Device:     app.DeviceSerial(),
				AcquiredAt: now,
				ExpiresAt:  expiresAt,
				TTLSeconds: int64(ttl.Seconds()),
			}

			res := LeaseMutationResult{
				Action:        "acquire",
				DryRun:        app.Options.DryRun,
				LeaseFile:     path,
				Locked:        true,
				Acquired:      !app.Options.DryRun,
				Renewed:       active && existing.Owner == resolvedOwner,
				Forced:        force && active && existing.Owner != resolvedOwner,
				ReplacedStale: stale,
				Owner:         rec.Owner,
				Intent:        rec.Intent,
				PID:           rec.PID,
				Device:        rec.Device,
				AcquiredAt:    &rec.AcquiredAt,
				ExpiresAt:     &rec.ExpiresAt,
			}
			if exists && err == nil && existing.Owner != "" {
				res.PreviousOwner = existing.Owner
			}

			if !app.Options.DryRun {
				if err := writeLeaseAtomic(path, rec); err != nil {
					return cli.RuntimeError("DEVICE_LEASE_WRITE_FAILED", fmt.Sprintf("Failed to write device lease %s: %v", path, err), err)
				}
			}

			return app.WriteResult(cmd, nil, res, renderLeaseMutationHuman(app, res))
		},
	}

	cmd.Flags().StringVar(&owner, "owner", "", "Session or agent identifier claiming the device lease (fallback: SPACEPRO_LOCK_OWNER)")
	cmd.Flags().StringVar(&intent, "intent", "qa", "Operation intent: read-only|install|qa|reboot|flash")
	cmd.Flags().DurationVar(&ttl, "ttl", defaultLeaseTTL, "Lease time-to-live (default: 15m, max: 24h)")
	cmd.Flags().BoolVar(&force, "force", false, "Override an active lease held by another owner")
	cmd.Flags().StringVar(&leaseFile, "lease-file", "", "Path to advisory lease JSON file (default: ~/.local/state/spacepro/device-lease.json)")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newLockReleaseCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		owner     string
		force     bool
		leaseFile string
	)

	cmd := &cobra.Command{
		Use:   "release",
		Short: "Release the shared-device advisory lease (requires matching --owner unless --force or expired)",
		Example: "  spacepro device lock release --owner codex-qa --json\n" +
			"  spacepro device lock release --force --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := resolveLeasePath(app, leaseFile)
			if err != nil {
				return err
			}

			now := lockNow(hooks)
			existing, exists, err := readLeaseFile(path)
			if err != nil {
				if !force {
					return err
				}
				if !app.Options.DryRun {
					if rerr := os.Remove(path); rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
						return cli.RuntimeError("DEVICE_LEASE_REMOVE_FAILED", fmt.Sprintf("Failed to remove corrupt lease %s: %v", path, rerr), rerr)
					}
				}
				res := LeaseMutationResult{
					Action:    "release",
					DryRun:    app.Options.DryRun,
					LeaseFile: path,
					Locked:    false,
					Released:  !app.Options.DryRun,
					Forced:    true,
				}
				return app.WriteResult(cmd, nil, res, renderLeaseMutationHuman(app, res))
			}

			if !exists {
				res := LeaseMutationResult{
					Action:    "release",
					DryRun:    app.Options.DryRun,
					LeaseFile: path,
					Locked:    false,
					Released:  false,
				}
				return app.WriteResult(cmd, nil, res, renderLeaseMutationHuman(app, res))
			}

			stale := isLeaseStale(existing, now)
			resolvedOwner := resolveLeaseOwner(app, owner)

			if !stale && !force {
				if resolvedOwner == "" {
					return cli.ValidationError("INVALID_LOCK_OWNER", "--owner is required to release an active lease (or pass --force).").
						WithRemediation("Pass --owner matching the lease holder, or pass --force if the previous session is confirmed dead.")
				}
				if existing.Owner != resolvedOwner {
					conflictData := buildLeaseStatus(path, existing, true, now)
					conflictErr := cli.ConflictError(
						"DEVICE_LEASE_CONFLICT",
						fmt.Sprintf("Cannot release device lease owned by %q as %q.", existing.Owner, resolvedOwner),
						"Release using the matching --owner, wait for expiry, or re-run with --force.",
						"spacepro device lock status --json",
					)
					return app.WriteFailedResult(cmd, nil, conflictData, conflictErr, renderLeaseStatusHuman(app, conflictData))
				}
			}

			if !app.Options.DryRun {
				if rerr := os.Remove(path); rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
					return cli.RuntimeError("DEVICE_LEASE_REMOVE_FAILED", fmt.Sprintf("Failed to remove lease %s: %v", path, rerr), rerr)
				}
			}

			res := LeaseMutationResult{
				Action:        "release",
				DryRun:        app.Options.DryRun,
				LeaseFile:     path,
				Locked:        app.Options.DryRun && !stale,
				Released:      !app.Options.DryRun,
				Forced:        force && !stale && existing.Owner != resolvedOwner,
				PreviousOwner: existing.Owner,
				Owner:         resolvedOwner,
				Intent:        existing.Intent,
				Stale:         stale,
			}
			return app.WriteResult(cmd, nil, res, renderLeaseMutationHuman(app, res))
		},
	}

	cmd.Flags().StringVar(&owner, "owner", "", "Owner releasing the lease (must match active holder unless --force)")
	cmd.Flags().BoolVar(&force, "force", false, "Force release even if held by another owner or corrupt")
	cmd.Flags().StringVar(&leaseFile, "lease-file", "", "Path to advisory lease JSON file (default: ~/.local/state/spacepro/device-lease.json)")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func lockNow(hooks Hooks) time.Time {
	if hooks.Now != nil {
		return hooks.Now().UTC()
	}
	return time.Now().UTC()
}

func resolveLeaseOwner(app *cli.App, flagOwner string) string {
	if s := strings.TrimSpace(flagOwner); s != "" {
		return s
	}
	if app != nil && app.Getenv != nil {
		return strings.TrimSpace(app.Getenv("SPACEPRO_LOCK_OWNER"))
	}
	return ""
}

func resolveLeasePath(app *cli.App, flagPath string) (string, error) {
	if p := strings.TrimSpace(flagPath); p != "" {
		return p, nil
	}
	if app != nil && app.Getenv != nil {
		if envPath := strings.TrimSpace(app.Getenv("SPACEPRO_LEASE_FILE")); envPath != "" {
			return envPath, nil
		}
		if home := strings.TrimSpace(app.Getenv("HOME")); home != "" {
			return filepath.Join(home, ".local", "state", "spacepro", "device-lease.json"), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", cli.RuntimeError("LEASE_PATH_UNAVAILABLE", "Cannot determine home directory for device-lease.json", err).
			WithRemediation("Pass --lease-file <path> explicitly.")
	}
	return filepath.Join(home, ".local", "state", "spacepro", "device-lease.json"), nil
}

func readLeaseFile(path string) (LeaseRecord, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return LeaseRecord{}, false, nil
		}
		return LeaseRecord{}, false, cli.RuntimeError("DEVICE_LEASE_READ_FAILED", fmt.Sprintf("Cannot read device lease %s: %v", path, err), err)
	}
	var rec LeaseRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return LeaseRecord{}, true, cli.RuntimeError("DEVICE_LEASE_CORRUPT", fmt.Sprintf("Device lease file %s contains invalid JSON: %v", path, err), err).
			WithRemediation("Clear the corrupt lease with `spacepro device lock release --force`.")
	}
	return rec, true, nil
}

func isLeaseStale(rec LeaseRecord, now time.Time) bool {
	if rec.ExpiresAt.IsZero() {
		return true
	}
	return !now.Before(rec.ExpiresAt)
}

func buildLeaseStatus(path string, rec LeaseRecord, exists bool, now time.Time) LeaseStatusResult {
	res := LeaseStatusResult{
		LeaseFile: path,
		Locked:    false,
		Stale:     false,
	}
	if !exists {
		return res
	}
	stale := isLeaseStale(rec, now)
	acq := rec.AcquiredAt.UTC()
	exp := rec.ExpiresAt.UTC()
	res.Owner = rec.Owner
	res.Intent = rec.Intent
	res.PID = rec.PID
	res.Device = rec.Device
	if !acq.IsZero() {
		res.AcquiredAt = &acq
	}
	if !exp.IsZero() {
		res.ExpiresAt = &exp
	}
	res.Stale = stale
	res.Locked = !stale
	if !stale {
		rem := int64(exp.Sub(now).Seconds())
		if rem < 0 {
			rem = 0
		}
		res.RemainingSeconds = rem
	}
	return res
}

func writeLeaseAtomic(path string, rec LeaseRecord) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	payload, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal lease: %w", err)
	}
	payload = append(payload, '\n')

	tmp, err := os.CreateTemp(dir, ".device-lease-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp lease: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp lease: %w", err)
	}
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp lease: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp lease: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp lease: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename lease: %w", err)
	}
	cleanup = false
	return nil
}

func renderLeaseStatusHuman(app *cli.App, s LeaseStatusResult) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Shared Device Advisory Lease Status", color)
		cli.PrintKV(w, "Lease file", app.Redact(s.LeaseFile))
		switch {
		case s.Locked:
			cli.PrintKV(w, "State", cli.Badge("LOCKED", color))
			cli.PrintKV(w, "Owner", s.Owner)
			cli.PrintKV(w, "Intent", s.Intent)
			cli.PrintKV(w, "PID", fmt.Sprintf("%d", s.PID))
			if s.ExpiresAt != nil {
				cli.PrintKV(w, "Expires (UTC)", fmt.Sprintf("%s (%ds remaining)", s.ExpiresAt.Format(time.RFC3339), s.RemainingSeconds))
			}
		case s.Stale:
			cli.PrintKV(w, "State", cli.Badge("WARN", color)+" stale/expired lease present")
			cli.PrintKV(w, "Last owner", s.Owner)
			if s.ExpiresAt != nil {
				cli.PrintKV(w, "Expired (UTC)", s.ExpiresAt.Format(time.RFC3339))
			}
		default:
			cli.PrintKV(w, "State", cli.Badge("OK", color)+" unlocked")
		}
	}
}

func renderLeaseMutationHuman(app *cli.App, r LeaseMutationResult) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, fmt.Sprintf("Device Lease %s", strings.ToUpper(r.Action)), color)
		cli.PrintKV(w, "Lease file", app.Redact(r.LeaseFile))
		if r.DryRun {
			cli.PrintKV(w, "Mode", "dry-run (no filesystem changes)")
		}
		cli.PrintKV(w, "Locked", fmt.Sprintf("%t", r.Locked))
		if r.Owner != "" {
			cli.PrintKV(w, "Owner", r.Owner)
		}
		if r.Intent != "" {
			cli.PrintKV(w, "Intent", r.Intent)
		}
		if r.ExpiresAt != nil {
			cli.PrintKV(w, "Expires (UTC)", r.ExpiresAt.Format(time.RFC3339))
		}
		if r.Forced {
			cli.PrintWarning(w, fmt.Sprintf("Forced %s over previous owner %q.", r.Action, r.PreviousOwner), color)
		}
	}
}
