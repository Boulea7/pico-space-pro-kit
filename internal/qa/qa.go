package qa

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// RegisterQACommands registers the `spacepro qa` group and the
// `qa gallery build` leaf on root.
func RegisterQACommands(root *cobra.Command, app *cli.App) {
	qaCmd := cli.NewGroupCommand(
		"qa",
		"QA evidence workflows: declarative evidence galleries and report pipelines",
		"Build reviewable static evidence galleries from declarative manifests.",
	)

	galleryCmd := cli.NewGroupCommand(
		"gallery",
		"Declarative static HTML evidence gallery builder",
		"Generate an idempotent static HTML gallery plus index.json from a YAML/JSON manifest.",
	)
	galleryCmd.AddCommand(newGalleryBuildCmd(app))

	qaCmd.AddCommand(galleryCmd)
	registerQALedgerSubcommands(qaCmd, app)
	root.AddCommand(qaCmd)
}

func newGalleryBuildCmd(app *cli.App) *cobra.Command {
	var (
		manifestPath string
		outDir       string
		workdir      string
		thumbWidth   int
		checkOnly    bool
	)

	cmd := &cobra.Command{
		Use:   "build",
		Short: "Build an idempotent static HTML QA gallery and index.json from a manifest",
		Long: "Reads a declarative manifest (apps, media files, titles, source category " +
			"real-device/desktop/render/composite), asserts counts, file existence, SHA-256 " +
			"hashes and category labels, copies media into --out, makes sips thumbnails when " +
			"available, and writes index.html + index.json. Use --check to validate without " +
			"writing, or the global --dry-run to preview planned actions.",
		Example: "  spacepro qa gallery build --manifest gallery.yaml --out ./gallery --json\n" +
			"  spacepro qa gallery build --manifest gallery.json --out ./gallery --check --json\n" +
			"  spacepro qa gallery build --manifest gallery.yaml --out ./gallery --dry-run --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			res, err := RunGalleryBuild(cmd.Context(), BuildOptions{
				ManifestPath: manifestPath,
				OutDir:       outDir,
				Workdir:      workdir,
				ThumbWidth:   thumbWidth,
				CheckOnly:    checkOnly,
				DryRun:       app.Options.DryRun,
				Runner:       app.Runner,
			})
			render := func(w io.Writer, color bool) { renderGalleryHuman(w, color, res) }
			if err != nil {
				if res != nil {
					return app.WriteFailedResult(cmd, nil, res, err, render)
				}
				return err
			}
			return app.WriteResult(cmd, nil, res, render)
		},
	}

	cmd.Flags().StringVar(&manifestPath, "manifest", "", "Declarative manifest path (gallery.yaml or gallery.json)")
	cmd.Flags().StringVar(&outDir, "out", "", "Output directory for index.html, index.json, assets/ and thumbs/")
	cmd.Flags().StringVar(&workdir, "workdir", "", "Asset root for relative media paths (default: manifest directory)")
	cmd.Flags().IntVar(&thumbWidth, "thumb-width", 320, "Maximum thumbnail dimension via sips (0 disables thumbnails)")
	cmd.Flags().BoolVar(&checkOnly, "check", false, "Validate manifest, references, categories and existing output without writing")
	_ = cmd.MarkFlagRequired("manifest")
	_ = cmd.MarkFlagRequired("out")

	// Gallery generation writes only inside --out and is idempotent (overwrite
	// converge); it is a modify-tier command and does not require --confirm.
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderGalleryHuman(w io.Writer, color bool, res *GalleryBuildResult) {
	title := "QA Gallery Build"
	switch {
	case res.CheckOnly:
		title += " (Check Only)"
	case res.DryRun:
		title += " (Dry-Run)"
	}
	cli.PrintHeader(w, title, color)
	cli.PrintKV(w, "Title", res.Title)
	cli.PrintKV(w, "Manifest", res.ManifestPath)
	cli.PrintKV(w, "Asset root", res.Workdir)
	cli.PrintKV(w, "Output", res.OutDir)
	cli.PrintKV(w, "Counts", fmt.Sprintf("%d apps / %d media (%d images, %d videos, %d other); %d thumbnails via %s",
		res.Apps, res.Media, res.Images, res.Videos, res.OtherMedia, res.Thumbnails, thumbnailDisplay(res.ThumbnailTool)))
	if len(res.Categories) > 0 {
		cli.PrintKV(w, "Categories", formatCategoryCounts(res.Categories))
	}

	rows := make([][]string, 0, len(res.Checks))
	allOK := true
	for _, c := range res.Checks {
		if !c.OK {
			allOK = false
		}
		rows = append(rows, []string{cli.Badge(checkBadge(c.OK), color), c.Name, c.Detail})
	}
	cli.PrintTable(w, []string{"STATUS", "CHECK", "DETAIL"}, rows)

	if len(res.Warnings) > 0 {
		for _, msg := range res.Warnings {
			cli.PrintWarning(w, msg, color)
		}
	}
	if res.DryRun {
		cli.PrintKV(w, "Planned actions", strconv.Itoa(len(res.Planned)))
		cli.PrintHint(w, "Re-run without --dry-run to materialize the gallery.", color)
		return
	}
	if res.CheckOnly {
		if allOK {
			cli.PrintKV(w, "Result", cli.Badge("OK", color)+" manifest and output assertions passed; nothing written")
		}
		return
	}
	if res.HTMLPath != "" {
		cli.PrintKV(w, "HTML", fmt.Sprintf("%s (%d bytes, sha256:%s…)", res.HTMLPath, res.HTMLBytes, shortSHA(res.HTMLSHA256)))
		cli.PrintKV(w, "Index JSON", fmt.Sprintf("%s (%d bytes, sha256:%s…)", res.IndexJSONPath, res.IndexJSONBytes, shortSHA(res.IndexJSONSHA256)))
		cli.PrintHint(w, "Open index.html in a browser; the gallery is fully static with relative assets.", color)
	}
}

func checkBadge(ok bool) string {
	if ok {
		return "OK"
	}
	return "FAIL"
}

func thumbnailDisplay(tool string) string {
	if strings.TrimSpace(tool) == "" {
		return "skipped"
	}
	return tool
}

func shortSHA(sum string) string {
	if len(sum) >= 12 {
		return sum[:12]
	}
	return sum
}
