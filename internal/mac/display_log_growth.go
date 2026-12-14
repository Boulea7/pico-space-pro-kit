package mac

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

type psLogGrowth struct {
	Status    string   `json:"status"`
	Requested int64    `json:"requested_ms"`
	Elapsed   int64    `json:"elapsed_ms"`
	EndedAt   string   `json:"ended_at,omitempty"`
	Bytes     *int64   `json:"growth_bytes,omitempty"`
	Rate      *float64 `json:"bytes_per_second,omitempty"`
	Rotated   bool     `json:"rotation_observed,omitempty"`
	Truncated bool     `json:"truncation_observed,omitempty"`
}

var psLogName = regexp.MustCompile(`^ps_server(?:\.[0-9]+)?\.log$`)

func psServerLogDir(home string) string {
	return filepath.Join(home, "Library", "Application Support", "PICO Streaming Service", "swan")
}

// Inspect directory entries and stat matching regular files. No log file is opened.
func psLogSizes(dir string) ([]os.FileInfo, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, os.IsNotExist(err)
	}
	var files []os.FileInfo
	for _, entry := range entries {
		if !psLogName.MatchString(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil, false
		}
		// A hard link or a rename during enumeration can expose a file twice.
		i := findPSFile(files, info)
		if i < 0 {
			files = append(files, info)
		} else if info.Name() == "ps_server.log" {
			files[i] = info
		}
	}
	return files, true
}

func findPSFile(files []os.FileInfo, want os.FileInfo) int {
	return slices.IndexFunc(files, func(f os.FileInfo) bool { return os.SameFile(f, want) })
}

func samplePSLogGrowth(ctx context.Context, hooks Hooks, duration time.Duration) *psLogGrowth {
	r := &psLogGrowth{Status: "unavailable", Requested: duration.Milliseconds()}
	if ctx.Err() != nil {
		r.Status = "canceled"
		return r
	}
	home := hooks.homeDir()
	if home == "" {
		return r
	}
	dir := psServerLogDir(home)
	start := hooks.now()
	before, haveBaseline := psLogSizes(dir)
	known := slices.Clone(before)
	partial, measured := !haveBaseline, false
	sawFile := len(before) > 0
	var total int64
	for remaining := duration; remaining > 0; {
		step := min(remaining, time.Second)
		if ctx.Err() != nil || hooks.sleep(ctx, step) != nil || ctx.Err() != nil {
			end := hooks.now()
			r.Status, r.EndedAt, r.Elapsed = "canceled", streamStamp(end), end.Sub(start).Milliseconds()
			return r
		}
		remaining -= step
		next, ok := psLogSizes(dir)
		if !ok {
			partial = true
			continue
		}
		sawFile = sawFile || len(next) > 0
		if !haveBaseline {
			known, before, haveBaseline = slices.Clone(next), next, true
			continue
		}
		for _, old := range before {
			if old.Name() == "ps_server.log" && findPSFile(next, old) < 0 {
				// The old active log disappeared before its final size could be observed.
				partial = true
				r.Rotated = r.Rotated || slices.ContainsFunc(next, func(f os.FileInfo) bool { return f.Name() == "ps_server.log" })
			}
		}
		for _, f := range next {
			i := findPSFile(known, f)
			if i < 0 {
				if f.Name() == "ps_server.log" {
					total += f.Size()
					measured = true
				} else if f.Size() > 0 {
					// An archive first seen mid-window may be a copy of preexisting bytes.
					// Start tracking it here without crediting its initial size as growth.
					partial = true
				}
				known = append(known, f)
				continue
			}
			prev := known[i]
			r.Rotated = r.Rotated || prev.Name() != f.Name()
			if f.Size() < prev.Size() {
				r.Truncated, partial = true, true
			} else {
				total += f.Size() - prev.Size()
				measured = true
			}
			known[i] = f
		}
		before = next
	}
	end := hooks.now()
	elapsed := end.Sub(start)
	r.EndedAt = streamStamp(end)
	r.Elapsed = elapsed.Milliseconds()
	switch {
	case measured:
		r.Status, r.Bytes = "observed", &total
		if partial {
			r.Status = "partial"
		}
		if elapsed > 0 {
			rate := float64(total) / elapsed.Seconds()
			r.Rate = &rate
		}
	case partial && sawFile:
		r.Status = "partial"
	case !partial && !sawFile:
		r.Status = "no_files"
	}
	return r
}

func (r psLogGrowth) render(w io.Writer) {
	if r.Bytes == nil {
		fmt.Fprintf(w, "ps_server log file growth: %s (%.2f s).\n", r.Status, float64(r.Elapsed)/1000)
	} else {
		fmt.Fprintf(w, "ps_server log file growth: %d bytes over %.2f s", *r.Bytes, float64(r.Elapsed)/1000)
		if r.Rate != nil {
			fmt.Fprintf(w, " (%.2f MB/s)", *r.Rate/1e6)
		}
		fmt.Fprintf(w, ", %s.\n", r.Status)
	}
	if r.Rotated || r.Truncated {
		fmt.Fprintf(w, "File rotation observed: %t. Truncation observed: %t.\n", r.Rotated, r.Truncated)
	}
}
