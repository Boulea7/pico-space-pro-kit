package system

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// PrefixDiff is one differing entry between two archives under the selected prefixes.
type PrefixDiff struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"` // changed | only_a | only_b
	ASHA256 string `json:"a_sha256,omitempty"`
	BSHA256 string `json:"b_sha256,omitempty"`
	ABytes  int64  `json:"a_bytes,omitempty"`
	BBytes  int64  `json:"b_bytes,omitempty"`
}

// ApkCompareReport is the Envelope data for `system apk-compare`.
type ApkCompareReport struct {
	A               string       `json:"a"`
	B               string       `json:"b"`
	Prefixes        []string     `json:"prefixes"`
	EntriesA        int          `json:"entries_a"`
	EntriesB        int          `json:"entries_b"`
	Compared        int          `json:"compared_entries"`
	SameCount       int          `json:"same_count"`
	ChangedCount    int          `json:"changed_count"`
	OnlyInA         int          `json:"only_in_a_count"`
	OnlyInB         int          `json:"only_in_b_count"`
	DifferenceCount int          `json:"difference_count"`
	Differences     []PrefixDiff `json:"differences"` // first up to 4, sorted by name
	Match           bool         `json:"match"`
}

const apkCompareMaxDiffs = 4

func newApkCompareCmd(app *cli.App) *cobra.Command {
	var prefixes []string
	cmd := &cobra.Command{
		Use:   "apk-compare <a.apk> <b.apk>",
		Short: "Compare two APK/ZIP archives entry-by-entry by SHA-256 under repeatable prefixes",
		Long: "Hashes every entry matching each --prefix (boundary-aware, e.g. assets/spatial-web or lib) in both archives and " +
			"reports changed and one-sided files. Entry names are normalized (./ prefixes tolerated). Without --prefix the whole archives are compared.\n\n" +
			"Identical selected content exits 0. Any difference exits 1 with code APK_CONTENT_MISMATCH and lists the first " +
			"four differing files (counts cover all differences). An explicit --prefix that matches no entry in either archive " +
			"exits 2 with APK_COMPARE_NO_MATCHED_ENTRIES instead of a false identical result.",
		Example: "  spacepro system apk-compare app-7.apk app-32.apk --prefix assets/spatial-web --prefix lib --json",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, b := args[0], args[1]
			for label, p := range map[string]string{"a": a, "b": b} {
				if err := ensureRegularFile(p); err != nil {
					return cli.ValidationError("APK_COMPARE_FILE_NOT_FOUND", fmt.Sprintf("Compare input %s (%q) is not a readable regular file: %v", label, p, err))
				}
			}

			report, err := compareZipPrefixes(a, b, prefixes)
			if err != nil {
				return cli.ValidationError("APK_COMPARE_NOT_ARCHIVE", fmt.Sprintf("Could not read compare inputs as ZIP/APK archives: %v", err))
			}
			// Fail closed: a typo'd or stale prefix must not look like a perfect
			// identical comparison (compared_entries=0, match=true, exit 0).
			if len(prefixes) > 0 && report.Compared == 0 {
				return cli.ValidationError(
					"APK_COMPARE_NO_MATCHED_ENTRIES",
					fmt.Sprintf("No archive entries match --prefix %s in either %s or %s; check the prefix spelling and remember prefixes are boundary-aware (do not start with '/').", strings.Join(prefixes, ", "), a, b),
				)
			}
			render := apkCompareRender(report)
			if !report.Match {
				mismatch := cli.RuntimeError(
					"APK_CONTENT_MISMATCH",
					fmt.Sprintf("Selected prefix content differs: %d difference(s) between %s and %s.", report.DifferenceCount, a, b),
					nil,
				).WithRemediation("Inspect data.differences (first four) and the per-entry hashes; rebuild the differing assets or native libraries.")
				return app.WriteFailedResult(cmd, nil, report, mismatch, render)
			}
			return app.WriteResult(cmd, nil, report, render)
		},
	}
	cmd.Flags().StringArrayVar(&prefixes, "prefix", nil, "Only compare entries under this zip prefix (repeatable; e.g. assets/spatial-web or lib); default compares all entries")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func ensureRegularFile(p string) error {
	info, err := os.Stat(p)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file")
	}
	return nil
}

// compareZipPrefixes computes the deterministic prefix-scoped hash diff.
func compareZipPrefixes(aPath, bPath string, prefixes []string) (*ApkCompareReport, error) {
	hashesA, totalA, err := hashZipEntriesUnderPrefix(aPath, prefixes)
	if err != nil {
		return nil, err
	}
	hashesB, totalB, err := hashZipEntriesUnderPrefix(bPath, prefixes)
	if err != nil {
		return nil, err
	}

	prefixList := make([]string, 0, len(prefixes))
	prefixList = append(prefixList, prefixes...)
	report := &ApkCompareReport{
		A:           aPath,
		B:           bPath,
		Prefixes:    prefixList,
		EntriesA:    totalA,
		EntriesB:    totalB,
		Differences: []PrefixDiff{},
	}

	names := make(map[string]struct{}, len(hashesA)+len(hashesB))
	for n := range hashesA {
		names[n] = struct{}{}
	}
	for n := range hashesB {
		names[n] = struct{}{}
	}
	sortedNames := make([]string, 0, len(names))
	for n := range names {
		sortedNames = append(sortedNames, n)
	}
	sort.Strings(sortedNames)
	report.Compared = len(sortedNames)

	allDiffs := []PrefixDiff{}
	for _, name := range sortedNames {
		ea, inA := hashesA[name]
		eb, inB := hashesB[name]
		switch {
		case inA && inB && ea.SHA256 == eb.SHA256:
			report.SameCount++
		case inA && inB:
			report.ChangedCount++
			allDiffs = append(allDiffs, PrefixDiff{Name: name, Kind: "changed", ASHA256: ea.SHA256, BSHA256: eb.SHA256, ABytes: ea.Bytes, BBytes: eb.Bytes})
		case inA:
			report.OnlyInA++
			allDiffs = append(allDiffs, PrefixDiff{Name: name, Kind: "only_a", ASHA256: ea.SHA256, ABytes: ea.Bytes})
		default:
			report.OnlyInB++
			allDiffs = append(allDiffs, PrefixDiff{Name: name, Kind: "only_b", BSHA256: eb.SHA256, BBytes: eb.Bytes})
		}
	}
	report.DifferenceCount = len(allDiffs)
	report.Match = report.DifferenceCount == 0
	if len(allDiffs) > apkCompareMaxDiffs {
		report.Differences = append(report.Differences, allDiffs[:apkCompareMaxDiffs]...)
	} else {
		report.Differences = allDiffs
	}
	return report, nil
}

func apkCompareRender(r *ApkCompareReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		renderApkCompareHuman(w, color, r)
	}
}

func renderApkCompareHuman(w io.Writer, color bool, r *ApkCompareReport) {
	cli.PrintHeader(w, "APK / ZIP Prefix Compare", color)
	cli.PrintKV(w, "A", r.A)
	cli.PrintKV(w, "B", r.B)
	if len(r.Prefixes) > 0 {
		cli.PrintKV(w, "Prefixes", strings.Join(r.Prefixes, ", "))
	} else {
		cli.PrintKV(w, "Prefixes", "(all entries)")
	}
	cli.PrintKV(w, "Compared entries", fmt.Sprint(r.Compared))
	cli.PrintKV(w, "Same hash", fmt.Sprint(r.SameCount))
	cli.PrintKV(w, "Changed", fmt.Sprint(r.ChangedCount))
	cli.PrintKV(w, "Only in A / B", fmt.Sprintf("%d / %d", r.OnlyInA, r.OnlyInB))

	if len(r.Differences) > 0 {
		rows := make([][]string, 0, len(r.Differences))
		for _, d := range r.Differences {
			rows = append(rows, []string{cli.Badge("FAIL", color), d.Kind, d.Name, shortHash(d.ASHA256), shortHash(d.BSHA256)})
		}
		cli.PrintTable(w, []string{"STATUS", "KIND", "ENTRY", "A SHA-256", "B SHA-256"}, rows)
		if r.DifferenceCount > len(r.Differences) {
			cli.PrintHint(w, fmt.Sprintf("Showing first %d of %d differences; see data.differences counts in JSON.", len(r.Differences), r.DifferenceCount), color)
		}
	}

	if r.Match {
		fmt.Fprintf(w, "\n%s Selected prefix content is identical (%d entries).\n", cli.Badge("PASS", color), r.SameCount)
	} else {
		fmt.Fprintf(w, "\n%s Content mismatch: %d difference(s).\n", cli.Badge("FAIL", color), r.DifferenceCount)
	}
}

func shortHash(h string) string {
	if len(h) <= 12 {
		return h
	}
	return h[:12] + "..."
}
