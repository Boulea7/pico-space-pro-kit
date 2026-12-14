package qa

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Prompt is one row of the prompt/acceptance matrix (the single source of
// truth for the 100+ prompts and acceptance units used across QA campaigns).
// The importer accepts the common JSONL shape `{id, prompt, acceptance:[...],
// round}` as well as JSON arrays / `{prompts:[...]}` wrappers.
type Prompt struct {
	ID         string   `json:"id"`
	Ref        string   `json:"ref,omitempty"`
	Title      string   `json:"title,omitempty"`
	Prompt     string   `json:"prompt,omitempty"`
	Acceptance []string `json:"acceptance,omitempty"`
	Round      int      `json:"round,omitempty"`
	Source     string   `json:"source,omitempty"`
}

// MatrixFile is the normalized, importable matrix written by `qa matrix import`.
type MatrixFile struct {
	SchemaVersion string   `json:"schema_version"`
	GeneratedAt   string   `json:"generated_at"`
	Sources       []string `json:"sources"`
	Prompts       []Prompt `json:"prompts"`
}

// MatrixStatus is the reconcile coverage summary.
type MatrixStatus struct {
	Prompts      int      `json:"prompts"`
	Covered      int      `json:"covered"`
	Unmapped     int      `json:"unmapped"`
	UnmappedRefs []string `json:"unmapped_refs,omitempty"`
	OrphanRefs   []string `json:"orphan_refs,omitempty"`
}

// MatrixImportResult is the structured payload of `qa matrix import`.
type MatrixImportResult struct {
	Out        string   `json:"out"`
	Input      string   `json:"input"`
	Sources    []string `json:"sources"`
	Prompts    int      `json:"prompts"`
	Duplicates int      `json:"duplicates"`
	Bytes      int      `json:"bytes"`
	SHA256     string   `json:"sha256"`
	DryRun     bool     `json:"dry_run,omitempty"`
}

// MatrixInputError marks an unreadable or malformed matrix input (exit 2).
type MatrixInputError struct {
	Path string
	Err  error
}

func (e *MatrixInputError) Error() string {
	return fmt.Sprintf("qa matrix input %q: %v", e.Path, e.Err)
}
func (e *MatrixInputError) Unwrap() error { return e.Err }

// ImportMatrix reads a prompts.jsonl file or a directory of *.jsonl/*.json
// files, normalizes and deduplicates prompts, and writes the matrix JSON to
// outPath. When dryRun is true it returns the normalized matrix without writing.
func ImportMatrix(inputPath, outPath string, dryRun bool, now Clock) (*MatrixFile, *MatrixImportResult, error) {
	if now == nil {
		now = defaultClock
	}
	prompts, sources, dupes, err := readMatrixInputs(inputPath)
	if err != nil {
		return nil, nil, err
	}
	mf := &MatrixFile{
		SchemaVersion: LedgerSchemaVersion,
		GeneratedAt:   Timestamp(now()),
		Sources:       sources,
		Prompts:       prompts,
	}

	res := &MatrixImportResult{
		Out:        outPath,
		Input:      inputPath,
		Sources:    sources,
		Prompts:    len(prompts),
		Duplicates: dupes,
		DryRun:     dryRun,
	}

	payload, err := json.MarshalIndent(mf, "", "  ")
	if err != nil {
		return nil, nil, &MatrixInputError{Path: inputPath, Err: err}
	}
	payload = append(payload, '\n')
	sum := bytesSHA256Hex(payload)
	res.Bytes = len(payload)
	res.SHA256 = sum

	if dryRun {
		return mf, res, nil
	}
	if outPath == "" {
		return mf, res, nil
	}
	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, nil, &UnreadableError{Path: dir, Op: "matrix output directory", Err: err}
		}
	}
	if err := os.WriteFile(outPath, payload, 0o644); err != nil {
		return nil, nil, &UnreadableError{Path: outPath, Op: "write matrix", Err: err}
	}
	return mf, res, nil
}

// LoadMatrix reads a normalized matrix file. A missing file yields an empty
// matrix (reconcile then reports zero coverage rather than failing).
func LoadMatrix(path string) (*MatrixFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &MatrixFile{SchemaVersion: LedgerSchemaVersion, Prompts: []Prompt{}}, nil
		}
		return nil, &UnreadableError{Path: path, Op: "read matrix", Err: err}
	}
	var mf MatrixFile
	if err := json.Unmarshal(raw, &mf); err != nil {
		return nil, &SchemaError{Path: path, Line: 0, Err: fmt.Errorf("invalid matrix JSON: %w", err)}
	}
	if mf.Prompts == nil {
		mf.Prompts = []Prompt{}
	}
	return &mf, nil
}

// Coverage computes prompt coverage from materialized claims. A prompt is
// covered when a claim references its id or alias via prompt_ref.
func (m *MatrixFile) Coverage(claims []*Claim) MatrixStatus {
	st := MatrixStatus{Prompts: len(m.Prompts), OrphanRefs: []string{}, UnmappedRefs: []string{}}
	claimRefs := map[string]int{}
	for _, c := range claims {
		if ref := strings.TrimSpace(c.PromptRef); ref != "" {
			claimRefs[ref]++
		}
	}

	knownKeys := map[string]bool{}
	for _, p := range m.Prompts {
		keys := promptKeys(p)
		covered := false
		for _, k := range keys {
			knownKeys[k] = true
			if claimRefs[k] > 0 {
				covered = true
			}
		}
		if covered {
			st.Covered++
		} else {
			st.Unmapped++
			if primary := strings.TrimSpace(firstNonEmpty(p.ID, p.Ref)); primary != "" {
				st.UnmappedRefs = append(st.UnmappedRefs, primary)
			}
		}
	}
	st.Unmapped = st.Prompts - st.Covered
	sort.Strings(st.UnmappedRefs)

	orphanSet := map[string]bool{}
	for ref := range claimRefs {
		if !knownKeys[ref] {
			orphanSet[ref] = true
		}
	}
	for ref := range orphanSet {
		st.OrphanRefs = append(st.OrphanRefs, ref)
	}
	sort.Strings(st.OrphanRefs)
	return st
}

func promptKeys(p Prompt) []string {
	var keys []string
	if id := strings.TrimSpace(p.ID); id != "" {
		keys = append(keys, id)
	}
	if ref := strings.TrimSpace(p.Ref); ref != "" && ref != p.ID {
		keys = append(keys, ref)
	}
	return keys
}

func readMatrixInputs(inputPath string) ([]Prompt, []string, int, error) {
	st, err := os.Stat(inputPath)
	if err != nil {
		return nil, nil, 0, &MatrixInputError{Path: inputPath, Err: err}
	}

	var files []string
	if st.IsDir() {
		err := filepath.WalkDir(inputPath, func(path string, d os.DirEntry, werr error) error {
			if werr != nil {
				return werr
			}
			if d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".jsonl" || ext == ".ndjson" || ext == ".json" {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, nil, 0, &MatrixInputError{Path: inputPath, Err: err}
		}
		sort.Strings(files)
	} else {
		files = []string{inputPath}
	}

	byID := map[string]Prompt{}
	order := []string{}
	sources := []string{}
	dupes := 0
	for _, f := range files {
		sources = append(sources, f)
		ps, err := parseMatrixFile(f)
		if err != nil {
			return nil, nil, 0, err
		}
		for _, p := range ps {
			key := strings.TrimSpace(firstNonEmpty(p.ID, p.Ref))
			if key == "" {
				return nil, nil, 0, &MatrixInputError{Path: f, Err: fmt.Errorf("prompt record missing id/ref: %+v", p)}
			}
			if p.ID == "" {
				p.ID = key
			}
			if p.Source == "" {
				p.Source = filepath.Base(f)
			}
			if _, exists := byID[key]; exists {
				dupes++
			} else {
				order = append(order, key)
			}
			byID[key] = p // later source wins for duplicates
		}
	}
	prompts := make([]Prompt, 0, len(order))
	for _, key := range order {
		prompts = append(prompts, byID[key])
	}
	return prompts, sources, dupes, nil
}

func parseMatrixFile(path string) ([]Prompt, error) {
	ext := strings.ToLower(filepath.Ext(path))
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, &MatrixInputError{Path: path, Err: err}
	}
	switch ext {
	case ".jsonl", ".ndjson":
		var out []Prompt
		for i, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var p Prompt
			if err := json.Unmarshal([]byte(line), &p); err != nil {
				return nil, &MatrixInputError{Path: fmt.Sprintf("%s:%d", path, i+1), Err: fmt.Errorf("invalid JSONL record: %w", err)}
			}
			out = append(out, p)
		}
		return out, nil
	default: // .json
		var arr []Prompt
		if err := json.Unmarshal(raw, &arr); err == nil {
			return arr, nil
		}
		var wrapper struct {
			Prompts []Prompt `json:"prompts"`
			Items   []Prompt `json:"items"`
		}
		if err := json.Unmarshal(raw, &wrapper); err == nil && len(wrapper.Prompts)+len(wrapper.Items) > 0 {
			if len(wrapper.Prompts) > 0 {
				return wrapper.Prompts, nil
			}
			return wrapper.Items, nil
		}
		var single Prompt
		if err := json.Unmarshal(raw, &single); err != nil {
			return nil, &MatrixInputError{Path: path, Err: fmt.Errorf("expected prompt array, {prompts:[...]} or single prompt object: %w", err)}
		}
		return []Prompt{single}, nil
	}
}
