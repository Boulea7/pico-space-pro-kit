package media

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"math/bits"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ErrIconProvenanceInput marks user-input problems for icon-provenance (exit 2).
var ErrIconProvenanceInput = errors.New("icon-provenance invalid input")

// IconProvenanceOptions configures the optional icon-provenance comparison.
//
// The deterministic offline mode compares an authoritative source icon with a
// generated/read-back icon via a 64-bit difference hash. The app/repo mode
// additionally discovers the authoritative source in a local checkout and can
// drive `pico-cli project icon` generation plus an `aapt2 dump badging`
// read-back when those tools are installed.
type IconProvenanceOptions struct {
	App       string
	Repo      string
	Source    string
	Generated string
	APK       string
	Threshold int
}

// DefaultIconHashThreshold is the maximum dHash Hamming distance (0..64)
// treated as the same icon after generation/resizing/compression.
const DefaultIconHashThreshold = 8

// DHash64 computes the 64-bit difference hash of an image: the image is
// reduced to 9x8 grayscale and each row's adjacent column pairs are compared
// (left darker than right => bit 1).
func DHash64(img image.Image) uint64 {
	g := areaScale(img, 9, 8)
	var h uint64
	bit := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			l := grayAt(g, x, y)
			r := grayAt(g, x+1, y)
			if l < r {
				h |= 1 << bit
			}
			bit++
		}
	}
	return h
}

func grayAt(img *image.RGBA, x, y int) int {
	// Use the stored non-premultiplied RGBA bytes for a stable luma.
	c := img.RGBAAt(x, y)
	return int(0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B))
}

// Hamming64 returns the Hamming distance between two hashes.
func Hamming64(a, b uint64) int { return bits.OnesCount64(a ^ b) }

// CompareIconFiles decodes two icon files and compares their dHash values.
func (e *Engine) CompareIconFiles(ctx context.Context, source, generated string, threshold int) (*IconCompareResult, error) {
	if threshold <= 0 {
		threshold = DefaultIconHashThreshold
	}
	srcSHA, _, err := HashFile(source)
	if err != nil {
		return nil, fmt.Errorf("hash source icon: %w", err)
	}
	genSHA, _, err := HashFile(generated)
	if err != nil {
		return nil, fmt.Errorf("hash generated icon: %w", err)
	}
	srcImg, _, err := e.decodeImageFile(ctx, source)
	if err != nil {
		return nil, fmt.Errorf("%w: decode source icon %s: %v", ErrUndecodable, source, err)
	}
	genImg, _, err := e.decodeImageFile(ctx, generated)
	if err != nil {
		return nil, fmt.Errorf("%w: decode generated icon %s: %v", ErrUndecodable, generated, err)
	}
	sh := DHash64(srcImg)
	gh := DHash64(genImg)
	dist := Hamming64(sh, gh)
	return &IconCompareResult{
		Source:         source,
		Generated:      generated,
		SourceSHA:      srcSHA,
		GeneratedSHA:   genSHA,
		SourcePHash:    formatHash(sh),
		GeneratedPHash: formatHash(gh),
		HammingDist:    dist,
		Threshold:      threshold,
		Match:          dist <= threshold,
		Method:         "dhash64",
	}, nil
}

func formatHash(h uint64) string {
	b := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		b[i] = byte(h >> (uint(7-i) * 8))
	}
	return hex.EncodeToString(b)
}

// RunIconProvenance executes the optional provenance pipeline and returns the
// comparison report.
func RunIconProvenance(ctx context.Context, e *Engine, opts IconProvenanceOptions) (*IconProvenanceReport, error) {
	if opts.Threshold <= 0 {
		opts.Threshold = DefaultIconHashThreshold
	}
	rep := &IconProvenanceReport{
		App:     opts.App,
		Repo:    opts.Repo,
		Results: []IconCompareResult{},
		Notes:   []string{},
	}

	source := strings.TrimSpace(opts.Source)
	generated := strings.TrimSpace(opts.Generated)

	// Resolve the authoritative source from a local repo checkout.
	if source == "" && strings.TrimSpace(opts.Repo) != "" {
		info, err := os.Stat(opts.Repo)
		if err != nil {
			return nil, fmt.Errorf("%w: icon-provenance repo %s: %v", ErrIconProvenanceInput, opts.Repo, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%w: --repo must be a local checkout directory: %s", ErrIconProvenanceInput, opts.Repo)
		}
		found, ferr := DiscoverAuthoritativeIcon(opts.Repo)
		if ferr != nil {
			return nil, fmt.Errorf("%w: %v", ErrIconProvenanceInput, ferr)
		}
		source = found
		rep.Notes = append(rep.Notes, "authoritative source discovered in repo: "+source)
	}
	if source == "" {
		return nil, fmt.Errorf("%w: icon-provenance requires --source/--generated or --repo (local checkout with an ic_launcher/icon asset)", ErrIconProvenanceInput)
	}

	// Optionally drive pico-cli generation into a temp directory.
	if generated == "" && strings.TrimSpace(opts.App) != "" {
		if _, err := e.Runner.LookPath("pico-cli"); err != nil {
			return nil, fmt.Errorf("pico-cli not found in PATH; pass --generated <icon> to compare an existing generated/read-back icon, or install @picoxr/pico-cli")
		}
		dir, err := os.MkdirTemp("", "spacepro-icon-*")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(dir)
		out := filepath.Join(dir, "ic_launcher.png")
		res, runErr := e.Runner.Run(ctx, "pico-cli", "project", "icon",
			"--app", opts.App, "--source", source, "--out", out)
		if runErr != nil && res.ExitCode == 0 {
			return nil, fmt.Errorf("pico-cli invocation failed: %w", runErr)
		}
		if res.ExitCode != 0 {
			return nil, fmt.Errorf("pico-cli project icon failed (exit %d): %s", res.ExitCode, truncate(res.Stderr, 300))
		}
		if _, statErr := os.Stat(out); statErr != nil {
			// pico-cli may choose its own output name; take the newest PNG in dir.
			if png := newestPNG(dir); png != "" {
				generated = png
			} else {
				return nil, fmt.Errorf("pico-cli produced no icon under %s", dir)
			}
		} else {
			generated = out
		}
		rep.Generated = true
		rep.Notes = append(rep.Notes, "generated icon via `pico-cli project icon`")
	}
	if generated == "" {
		return nil, fmt.Errorf("%w: icon-provenance requires --generated <icon> (or --app with pico-cli installed to generate it)", ErrIconProvenanceInput)
	}

	// Optional aapt2 read-back of the built APK badging (package identity).
	if strings.TrimSpace(opts.APK) != "" {
		rep.APK = opts.APK
		if aapt2 := ResolveAAPT2(e.Runner); aapt2 != "" {
			res, err := e.Runner.Run(ctx, aapt2, "dump", "badging", opts.APK)
			if err == nil && res.ExitCode == 0 {
				rep.Package = ParseBadgingPackage(res.Stdout)
				rep.Notes = append(rep.Notes, "aapt2 badging read-back package="+rep.Package)
			} else {
				rep.Notes = append(rep.Notes, "aapt2 dump badging unavailable or failed; pixel comparison still ran on the supplied generated icon")
			}
		} else {
			rep.Notes = append(rep.Notes, "aapt2 not found (set ANDROID_HOME or add build-tools to PATH); skipped APK read-back")
		}
	}

	cmp, err := e.CompareIconFiles(ctx, source, generated, opts.Threshold)
	if err != nil {
		return nil, err
	}
	rep.Results = append(rep.Results, *cmp)
	rep.Passed = cmp.Match
	return rep, nil
}

// iconCandidate is a discovered authoritative icon with a ranking score.
type iconCandidate struct {
	path  string
	score int
	area  int
}

// DiscoverAuthoritativeIcon walks a local repo for the best authoritative
// launcher/icon source. Deterministic ordering makes tests stable.
func DiscoverAuthoritativeIcon(repo string) (string, error) {
	var cands []iconCandidate
	_ = filepath.WalkDir(repo, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "build" || name == ".gradle" {
				return filepath.SkipDir
			}
			return nil
		}
		low := strings.ToLower(filepath.Base(path))
		ext := filepath.Ext(low)
		if ext != ".png" && ext != ".webp" {
			return nil
		}
		score := 0
		rel := strings.ToLower(path)
		switch {
		case strings.Contains(rel, "mipmap-xxxhdpi"):
			score += 8
		case strings.Contains(rel, "mipmap-xxhdpi"):
			score += 6
		case strings.Contains(rel, "mipmap-xhdpi"):
			score += 5
		case strings.Contains(rel, "drawable-xxxhdpi"):
			score += 7
		case strings.Contains(rel, "drawable-xxhdpi"):
			score += 5
		case strings.Contains(rel, "mipmap") || strings.Contains(rel, "drawable"):
			score += 3
		}
		switch {
		case strings.HasPrefix(low, "ic_launcher_round"):
			score += 2
		case strings.HasPrefix(low, "ic_launcher"):
			score += 4
		case low == "icon.png" || low == "icon.webp":
			score += 3
		case low == "logo.png" || low == "logo.webp":
			score += 2
		}
		if ext == ".png" {
			score++
		}
		if score == 0 {
			return nil
		}
		area := 0
		if w, h, cerr := DecodeConfigSafe(path); cerr == nil {
			area = w * h
		}
		cands = append(cands, iconCandidate{path: path, score: score, area: area})
		return nil
	})
	if len(cands) == 0 {
		return "", fmt.Errorf("no authoritative icon (ic_launcher/icon/logo .png/.webp) found under %s", repo)
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		if cands[i].area != cands[j].area {
			return cands[i].area > cands[j].area
		}
		return cands[i].path < cands[j].path
	})
	return cands[0].path, nil
}

func newestPNG(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var best string
	var bestMod int64
	for _, en := range entries {
		if en.IsDir() || !strings.HasSuffix(strings.ToLower(en.Name()), ".png") {
			continue
		}
		info, err := en.Info()
		if err != nil {
			continue
		}
		if best == "" || info.ModTime().UnixNano() > bestMod {
			best = filepath.Join(dir, en.Name())
			bestMod = info.ModTime().UnixNano()
		}
	}
	return best
}

// ResolveAAPT2 locates aapt2 via PATH or the Android SDK build-tools (newest).
func ResolveAAPT2(r ToolRunner) string {
	if r != nil {
		if p, err := r.LookPath("aapt2"); err == nil && p != "" {
			return p
		}
	}
	home := strings.TrimSpace(os.Getenv("ANDROID_HOME"))
	if home == "" {
		home = strings.TrimSpace(os.Getenv("ANDROID_SDK_ROOT"))
	}
	if home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = filepath.Join(h, "Library", "Android", "sdk")
		}
	}
	bt := filepath.Join(home, "build-tools")
	entries, err := os.ReadDir(bt)
	if err != nil {
		return ""
	}
	versions := make([]string, 0, len(entries))
	for _, en := range entries {
		if en.IsDir() {
			if _, err := strconv.Atoi(strings.Split(en.Name(), ".")[0]); err == nil {
				versions = append(versions, en.Name())
			}
		}
	}
	sort.Slice(versions, func(i, j int) bool {
		return compareVersion(versions[i], versions[j]) < 0
	})
	for i := len(versions) - 1; i >= 0; i-- {
		cand := filepath.Join(bt, versions[i], "aapt2")
		if info, err := os.Stat(cand); err == nil && !info.IsDir() {
			return cand
		}
	}
	return ""
}

func compareVersion(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		na, nb := 0, 0
		if i < len(pa) {
			na, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			nb, _ = strconv.Atoi(pb[i])
		}
		if na != nb {
			return na - nb
		}
	}
	return 0
}

// ParseBadgingPackage extracts the package name from `aapt2 dump badging`
// output. It parses the `package: name='com.example.app' ...` line without
// pulling any other metadata into the report.
func ParseBadgingPackage(badging string) string {
	for _, line := range strings.Split(badging, "\n") {
		if !strings.HasPrefix(line, "package:") {
			continue
		}
		// package: name='com.example.app' versionCode='1' ...
		for _, field := range strings.Fields(line) {
			if strings.HasPrefix(field, "name='") {
				return strings.TrimSuffix(strings.TrimPrefix(field, "name='"), "'")
			}
		}
		// Fallback: XML-ish or quoted form.
		if m := badgingPackageRe.FindStringSubmatch(line); len(m) == 2 {
			return m[1]
		}
	}
	return ""
}

var badgingPackageRe = regexp.MustCompile(`package:\s*name='([^']+)'`)
