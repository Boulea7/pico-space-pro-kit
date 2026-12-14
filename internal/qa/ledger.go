package qa

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// ErrLedgerMissing is returned when the ledger file does not exist.
var ErrLedgerMissing = errors.New("qa ledger file does not exist")

// SchemaError describes a ledger line that violates the event schema.
type SchemaError struct {
	Path string
	Line int
	Err  error
}

func (e *SchemaError) Error() string {
	if e == nil {
		return "qa ledger schema error"
	}
	return fmt.Sprintf("qa ledger %s line %d: %v", e.Path, e.Line, e.Err)
}

func (e *SchemaError) Unwrap() error { return e.Err }

// UnreadableError wraps an IO failure while reading the ledger or an evidence root.
type UnreadableError struct {
	Path string
	Op   string
	Err  error
}

func (e *UnreadableError) Error() string {
	if e == nil {
		return "qa ledger unreadable"
	}
	return fmt.Sprintf("qa %s %q unreadable: %v", e.Op, e.Path, e.Err)
}

func (e *UnreadableError) Unwrap() error { return e.Err }

// Ledger is an append-only JSONL event store. A single Ledger instance serializes
// appends in-process with a mutex; a POSIX flock on the ledger file additionally
// serializes concurrent processes. Every append is one O_APPEND write of one
// JSON line plus newline, so concurrent appends never interleave partial lines.
type Ledger struct {
	Path string
	now  Clock

	mu sync.Mutex
}

// OpenLedger returns a Ledger handle for path. The file is created on first append.
func OpenLedger(path string) *Ledger {
	return &Ledger{Path: path, now: defaultClock}
}

// SetClock overrides the timestamp clock (tests only).
func (l *Ledger) SetClock(c Clock) { l.now = c }

func (l *Ledger) clock() Clock {
	if l.now != nil {
		return l.now
	}
	return defaultClock
}

// AppendEvent validates and atomically appends one event. It fills TS when empty.
func (l *Ledger) AppendEvent(ev Event) error {
	if ev.Type == "" {
		return &SchemaError{Path: l.Path, Line: 0, Err: errors.New("event missing type")}
	}
	if !ValidEventTypes[ev.Type] {
		return &SchemaError{Path: l.Path, Line: 0, Err: fmt.Errorf("unknown event type %q", ev.Type)}
	}
	if ev.TS == "" {
		ev.TS = Timestamp(l.clock()())
	}
	line, err := json.Marshal(ev)
	if err != nil {
		return &SchemaError{Path: l.Path, Line: 0, Err: fmt.Errorf("marshal event: %w", err)}
	}
	line = append(line, '\n')

	l.mu.Lock()
	defer l.mu.Unlock()

	if dir := filepath.Dir(l.Path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return &UnreadableError{Path: dir, Op: "ledger directory", Err: err}
		}
	}

	// Cross-process advisory lock; no-op on platforms without flock.
	unlock, err := lockFile(l.Path)
	if err != nil {
		return &UnreadableError{Path: l.Path, Op: "ledger lock", Err: err}
	}
	defer unlock()

	f, err := os.OpenFile(l.Path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return &UnreadableError{Path: l.Path, Op: "open ledger", Err: err}
	}
	defer f.Close()

	n, err := f.Write(line)
	if err != nil {
		return &UnreadableError{Path: l.Path, Op: "append ledger", Err: err}
	}
	if n != len(line) {
		return &UnreadableError{Path: l.Path, Op: "append ledger", Err: io.ErrShortWrite}
	}
	if err := f.Sync(); err != nil {
		// Sync is best-effort for durability; report only real failures.
		return &UnreadableError{Path: l.Path, Op: "sync ledger", Err: err}
	}
	return nil
}

// LoadResult is the materialized ledger state.
type LoadResult struct {
	Path       string
	Events     []Event
	Claims     map[string]*Claim
	ClaimOrder []string
}

// LoadLedger reads and validates the JSONL ledger and materializes claims.
// A missing file returns ErrLedgerMissing (wrap with errors.Is).
func LoadLedger(path string) (*LoadResult, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrLedgerMissing, path)
		}
		return nil, &UnreadableError{Path: path, Op: "read ledger", Err: err}
	}

	res := &LoadResult{
		Path:   path,
		Events: make([]Event, 0),
		Claims: make(map[string]*Claim),
	}

	scanner := bufio.NewScanner(bytes.NewReader(raw))
	// Evidence lines can carry long claim text / many paths; allow up to 16 MiB.
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		rawLine := bytes.TrimSpace(scanner.Bytes())
		if len(rawLine) == 0 {
			continue
		}
		var ev Event
		dec := json.NewDecoder(bytes.NewReader(rawLine))
		if err := dec.Decode(&ev); err != nil {
			return nil, &SchemaError{Path: path, Line: lineNo, Err: fmt.Errorf("invalid JSON: %w", err)}
		}
		if ev.TS == "" {
			return nil, &SchemaError{Path: path, Line: lineNo, Err: errors.New("event missing ts")}
		}
		if !ValidEventTypes[ev.Type] {
			return nil, &SchemaError{Path: path, Line: lineNo, Err: fmt.Errorf("unknown event type %q", ev.Type)}
		}
		switch ev.Type {
		case EventClaim, EventVerify, EventWaive:
			if ev.ID == "" {
				return nil, &SchemaError{Path: path, Line: lineNo, Err: fmt.Errorf("type %s event missing id", ev.Type)}
			}
		}
		res.Events = append(res.Events, ev)
		if err := materialize(res, ev, lineNo); err != nil {
			return nil, err
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, &UnreadableError{Path: path, Op: "scan ledger", Err: err}
	}
	return res, nil
}

func materialize(res *LoadResult, ev Event, lineNo int) error {
	switch ev.Type {
	case EventClaim:
		c := claimFromEvent(ev)
		if existing, ok := res.Claims[ev.ID]; ok {
			c.EventCount = existing.EventCount + 1
			// Preserve lifecycle flags accumulated by later waive events only
			// when the new claim event does not reset them; claim events are
			// full restatements, so last-write-wins on claim fields.
			c.Waived = existing.Waived
			c.WaiverReason = existing.WaiverReason
			c.WaiverReviewer = existing.WaiverReviewer
		} else {
			c.EventCount = 1
			res.ClaimOrder = append(res.ClaimOrder, ev.ID)
		}
		res.Claims[ev.ID] = c
	case EventVerify:
		c, ok := res.Claims[ev.ID]
		if !ok {
			return &SchemaError{Path: res.Path, Line: lineNo, Err: fmt.Errorf("verify event references unknown claim %q", ev.ID)}
		}
		c.Status = StatusVerified
		if ev.Reviewer != "" {
			c.Reviewer = ev.Reviewer
		}
		if ev.VerifiedAt != "" {
			c.VerifiedAt = ev.VerifiedAt
		} else {
			c.VerifiedAt = ev.TS
		}
		c.UpdatedAt = ev.TS
		c.EventCount++
	case EventWaive:
		c, ok := res.Claims[ev.ID]
		if !ok {
			return &SchemaError{Path: res.Path, Line: lineNo, Err: fmt.Errorf("waive event references unknown claim %q", ev.ID)}
		}
		c.Waived = true
		c.WaiverReason = ev.Reason
		c.WaiverReviewer = ev.Reviewer
		c.UpdatedAt = ev.TS
		c.EventCount++
	case EventNote:
		// Notes are preserved in Events and counted; they do not mutate claims.
	}
	return nil
}

// claimFromEvent builds a materialized Claim from a claim event.
func claimFromEvent(ev Event) *Claim {
	evs := ev.Evidence
	if evs == nil {
		evs = []Evidence{}
	}
	return &Claim{
		ID:            ev.ID,
		PromptRef:     ev.PromptRef,
		Round:         ev.Round,
		HeadSHA:       ev.HeadSHA,
		Status:        ev.Status,
		Tier:          ev.Tier,
		ClaimText:     ev.ClaimText,
		Evidence:      evs,
		Reviewer:      ev.Reviewer,
		VerifiedAt:    ev.VerifiedAt,
		SourceCommand: ev.SourceCommand,
		UpdatedAt:     ev.TS,
	}
}

// ClaimsInOrder returns materialized claims in first-appearance order.
func (r *LoadResult) ClaimsInOrder() []*Claim {
	if r == nil {
		return nil
	}
	out := make([]*Claim, 0, len(r.ClaimOrder))
	for _, id := range r.ClaimOrder {
		if c, ok := r.Claims[id]; ok {
			out = append(out, c)
		}
	}
	return out
}
