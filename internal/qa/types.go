// Package qa implements the claim–evidence append-only ledger and the
// three-state reconciliation (verified / warn / unverified) for PICO Space Pro
// QA campaigns.
//
// The ledger is a JSONL event stream (one event per line, append-only). A
// `claim` event materializes into a Claim with hashed evidence entries;
// `verify` / `waive` / `note` events carry the review lifecycle. Reconcile
// rebuilds the materialized claims and checks every evidence link against the
// bytes on disk, so completion wording can never run ahead of evidence.
package qa

import "time"

// LedgerSchemaVersion is the on-disk JSONL event schema identifier.
const LedgerSchemaVersion = "qa-ledger/v1"

// Event types stored in the append-only ledger.
const (
	EventClaim  = "claim"
	EventVerify = "verify"
	EventWaive  = "waive"
	EventNote   = "note"
)

// Claim three-state statuses.
const (
	StatusVerified   = "verified"
	StatusWarn       = "warn"
	StatusUnverified = "unverified"
)

// Evidence tiers. All six are first-hand (primary) evidence tiers: an evidence
// item carrying one of these tiers is a direct observation or a host-side
// execution artifact, never a second-hand statement.
const (
	TierDeviceCapture   = "device-capture"   // real-headset screenshots / recordings / logs
	TierReceiverConfirm = "receiver-confirm" // device-side read-back / install / hash confirmation
	TierHostJVM         = "host-jvm"         // host JVM/Go/unit-test execution artifacts
	TierBrowserFixture  = "browser-fixture"  // headless browser / Ego fixture captures
	TierOfflineDSP      = "offline-dsp"      // offline DSP / model inference evidence
	TierProcessLiveness = "process-liveness" // process alive / port listening probes
)

// Reconcile verdicts.
const (
	VerdictReconciled    = "reconciled"
	VerdictContradiction = "contradiction"
)

// Reconcile issue codes (stable machine codes surfaced in checks[].issues).
const (
	IssueMissingEvidence    = "missing_evidence"
	IssueHashMismatch       = "hash_mismatch"
	IssueFileMissing        = "file_missing"
	IssueBadTier            = "bad_tier"
	IssueDoneWithoutPrimary = "done_without_primary_evidence"
	IssueHeadSHADrift       = "head_sha_drift"
	IssueVolatilePath       = "volatile_path"
	IssueStrictWarnFailure  = "strict_warn_failure"
)

// ValidStatuses is the closed set of claim statuses accepted by `qa claim add`.
var ValidStatuses = map[string]bool{
	StatusVerified:   true,
	StatusWarn:       true,
	StatusUnverified: true,
}

// ValidTiers is the closed set of first-hand evidence tiers.
var ValidTiers = map[string]bool{
	TierDeviceCapture:   true,
	TierReceiverConfirm: true,
	TierHostJVM:         true,
	TierBrowserFixture:  true,
	TierOfflineDSP:      true,
	TierProcessLiveness: true,
}

// ValidEventTypes is the closed set of ledger event types.
var ValidEventTypes = map[string]bool{
	EventClaim:  true,
	EventVerify: true,
	EventWaive:  true,
	EventNote:   true,
}

// Evidence is one hashed artifact attached to a claim.
type Evidence struct {
	Path   string `json:"path"`   // path as recorded (repo-relative preferred)
	SHA256 string `json:"sha256"` // lowercase hex SHA-256 of the artifact at claim time
	Bytes  int64  `json:"bytes"`  // artifact size in bytes at claim time
	Tier   string `json:"tier"`   // one of the six primary tiers
}

// Claim is the materialized, single-source-of-truth record for one claim id.
type Claim struct {
	ID            string     `json:"id"`
	PromptRef     string     `json:"prompt_ref"`
	Round         int        `json:"round"`
	HeadSHA       string     `json:"head_sha"`
	Status        string     `json:"status"`
	Tier          string     `json:"tier"`
	ClaimText     string     `json:"claim_text"`
	Evidence      []Evidence `json:"evidence"`
	Reviewer      string     `json:"reviewer"`
	VerifiedAt    string     `json:"verified_at,omitempty"`
	SourceCommand string     `json:"source_command,omitempty"`

	// Materialization / lifecycle metadata (not part of the claim-add flags).
	UpdatedAt      string `json:"updated_at,omitempty"`
	Waived         bool   `json:"waived,omitempty"`
	WaiverReason   string `json:"waiver_reason,omitempty"`
	WaiverReviewer string `json:"waiver_reviewer,omitempty"`
	EventCount     int    `json:"event_count,omitempty"`
}

// Event is one append-only ledger line. The claim fields are flattened onto the
// event so a `claim` line is self-contained; verify/waive/note use the shared
// envelope fields plus Reason/Note.
type Event struct {
	TS   string `json:"ts"`
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`

	// Claim payload (type=claim).
	PromptRef     string     `json:"prompt_ref,omitempty"`
	Round         int        `json:"round,omitempty"`
	HeadSHA       string     `json:"head_sha,omitempty"`
	Status        string     `json:"status,omitempty"`
	Tier          string     `json:"tier,omitempty"`
	ClaimText     string     `json:"claim_text,omitempty"`
	Evidence      []Evidence `json:"evidence,omitempty"`
	Reviewer      string     `json:"reviewer,omitempty"`
	VerifiedAt    string     `json:"verified_at,omitempty"`
	SourceCommand string     `json:"source_command,omitempty"`

	// Lifecycle payload (type=verify|waive|note).
	Reason string `json:"reason,omitempty"`
	Note   string `json:"note,omitempty"`
}

// Clock returns the current UTC time; tests override via Ledger.Now / options.
type Clock func() time.Time

func defaultClock() time.Time { return time.Now().UTC() }

// Timestamp renders a clock as the canonical RFC3339 UTC ledger timestamp.
func Timestamp(now time.Time) string {
	return now.UTC().Format(time.RFC3339)
}
