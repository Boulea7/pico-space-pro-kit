package qa

import (
	"errors"
	"fmt"
	"os"
	"sort"
)

// ReconcileCheck is the per-claim reconciliation result.
type ReconcileCheck struct {
	ClaimID string   `json:"claim_id"`
	OK      bool     `json:"ok"`
	Issues  []string `json:"issues"`
}

// Link is one evidence link checked against disk.
type Link struct {
	Ref      string `json:"ref"`
	Target   string `json:"target"`
	Exists   bool   `json:"exists"`
	SHAMatch bool   `json:"sha_match"`
	Volatile bool   `json:"volatile"`
}

// ReconcileReport is the canonical `qa reconcile --json` data payload.
type ReconcileReport struct {
	LedgerPath  string         `json:"ledger_path"`
	Events      int            `json:"events"`
	ClaimsTotal int            `json:"claims_total"`
	ByStatus    map[string]int `json:"by_status"`
	ByTier      map[string]int `json:"by_tier"`
	Checks      []ReconcileCheck `json:"checks"`
	Links       []Link         `json:"links"`
	Matrix      MatrixStatus   `json:"matrix"`
	Verdict     string         `json:"verdict"`

	// Optional context for humans / agents.
	Strict       bool     `json:"strict,omitempty"`
	CurrentHead  string   `json:"current_head,omitempty"`
	GeneratedAt  string   `json:"generated_at"`
	HardFailures []string `json:"hard_failures,omitempty"`
}

// ReconcileOptions controls a reconciliation run.
type ReconcileOptions struct {
	LedgerPath     string
	MatrixPath     string
	BaseDir        string
	Strict         bool
	CurrentHeadSHA string
	AllowVolatile  []string
	Now            Clock
}

// Reconcile loads the ledger and matrix and evaluates every claim and evidence
// link. It returns a report whose Verdict is "contradiction" when a hard
// integrity / completion rule fails. Schema and IO errors are returned typed
// so the CLI can map them to exit codes 2 and 3.
func Reconcile(opts ReconcileOptions) (*ReconcileReport, error) {
	if opts.LedgerPath == "" {
		return nil, fmt.Errorf("ledger path is required")
	}
	now := opts.Now
	if now == nil {
		now = defaultClock
	}

	loaded, err := LoadLedger(opts.LedgerPath)
	if err != nil {
		// A missing ledger is an unreadable root for reconcile purposes.
		if errors.Is(err, ErrLedgerMissing) {
			return nil, &UnreadableError{Path: opts.LedgerPath, Op: "read ledger", Err: err}
		}
		return nil, err
	}

	matrix, err := LoadMatrix(opts.MatrixPath)
	if err != nil {
		return nil, err
	}

	claims := loaded.ClaimsInOrder()
	rep := &ReconcileReport{
		LedgerPath:  opts.LedgerPath,
		Events:      len(loaded.Events),
		ClaimsTotal: len(claims),
		ByStatus:    map[string]int{StatusVerified: 0, StatusWarn: 0, StatusUnverified: 0},
		ByTier:      map[string]int{},
		Checks:      []ReconcileCheck{},
		Links:       []Link{},
		Matrix:      matrix.Coverage(claims),
		Verdict:     VerdictReconciled,
		Strict:      opts.Strict,
		CurrentHead: opts.CurrentHeadSHA,
		GeneratedAt: Timestamp(now()),
	}

	hard := map[string]bool{}
	addHard := func(claimID, code, detail string) {
		key := claimID + ":" + code + ":" + detail
		if !hard[key] {
			hard[key] = true
			rep.HardFailures = append(rep.HardFailures, fmt.Sprintf("%s: %s (%s)", claimID, code, detail))
		}
	}

	for _, c := range claims {
		rep.ByStatus[c.Status]++
		rep.ByTier[c.Tier]++

		issues := []string{}
		addIssue := func(code string) {
			for _, existing := range issues {
				if existing == code {
					return
				}
			}
			issues = append(issues, code)
		}

		// Tier contract.
		if !ValidTiers[c.Tier] {
			addIssue(IssueBadTier)
			if c.Status == StatusVerified {
				addHard(c.ID, IssueBadTier, fmt.Sprintf("claim tier %q is not one of the six primary tiers", c.Tier))
			}
		}

		// Head generation drift (advisory: evidence may predate current HEAD).
		if opts.CurrentHeadSHA != "" && c.HeadSHA != "" && !HeadSHAsMatch(c.HeadSHA, opts.CurrentHeadSHA) {
			addIssue(IssueHeadSHADrift)
		}

		// Evidence links.
		primaryCount := 0
		for _, ev := range c.Evidence {
			if ev.Tier != "" && !ValidTiers[ev.Tier] {
				addIssue(IssueBadTier)
			}
			if ValidTiers[ev.Tier] || (ev.Tier == "" && ValidTiers[c.Tier]) {
				primaryCount++
			}

			volatile, volReason := ClassifyPath(ev.Path, opts.AllowVolatile)
			link := Link{
				Ref:      c.ID,
				Target:   ev.Path,
				Exists:   false,
				SHAMatch: false,
				Volatile: volatile,
			}

			resolved := ResolveEvidencePath(ev.Path, opts.BaseDir)
			if info, statErr := os.Stat(resolved); statErr == nil && !info.IsDir() {
				link.Exists = true
				sum, _, hashErr := HashFile(resolved)
				if hashErr == nil && SHAsEqual(sum, ev.SHA256) {
					link.SHAMatch = true
				}
			}

			if !link.Exists {
				addIssue(IssueFileMissing)
				addHard(c.ID, IssueFileMissing, ev.Path)
			} else if !link.SHAMatch {
				addIssue(IssueHashMismatch)
				addHard(c.ID, IssueHashMismatch, ev.Path)
			}
			if volatile {
				addIssue(IssueVolatilePath)
				if c.Status == StatusVerified {
					addHard(c.ID, IssueVolatilePath, volReason)
				}
			}
			rep.Links = append(rep.Links, link)
		}

		// Completion rule: a verified claim must rest on >=1 existing,
		// hash-matching, non-volatile primary evidence item.
		if c.Status == StatusVerified {
			if len(c.Evidence) == 0 {
				addIssue(IssueMissingEvidence)
				addIssue(IssueDoneWithoutPrimary)
				addHard(c.ID, IssueDoneWithoutPrimary, "verified claim has no evidence attached")
			} else if primaryCount == 0 {
				addIssue(IssueDoneWithoutPrimary)
				addHard(c.ID, IssueDoneWithoutPrimary, "no evidence carries a valid primary tier")
			}
		}

		// Strict gate: warn counts as failure.
		if opts.Strict && c.Status == StatusWarn {
			addIssue(IssueStrictWarnFailure)
			addHard(c.ID, IssueStrictWarnFailure, "--strict treats warn status as failure")
		}

		rep.Checks = append(rep.Checks, ReconcileCheck{
			ClaimID: c.ID,
			OK:      len(issues) == 0,
			Issues:  issues,
		})
	}

	sort.Strings(rep.HardFailures)
	if len(rep.HardFailures) > 0 {
		rep.Verdict = VerdictContradiction
	}
	return rep, nil
}
