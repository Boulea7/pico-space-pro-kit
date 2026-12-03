package gaming

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type gameDemo struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

var demoTitles = map[string]string{
	"echo-garden":           "Echo Garden · 回声花园",
	"orbit-courier":         "Orbit Courier · 引力邮差",
	"perspective-postcards": "Perspective Postcards · 借景邮票",
}

var demoID = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func newDemoCmd(app *cli.App) *cobra.Command {
	var list bool
	var repo string
	var port int
	cmd := &cobra.Command{
		Use:   "demo [id]",
		Short: "List checked-out games or play one offline in this computer's browser",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if list && len(args) != 0 {
				return cli.ValidationError("DEMO_LIST_WITH_ID", "Use --list by itself, or give a game ID to start a preview.")
			}
			if port < 0 || port > 65535 {
				return cli.ValidationError("INVALID_PORT", "Pass a TCP port from 1 to 65535, or 0 for an available port.")
			}
			root, err := demoCheckout(repo)
			if err != nil {
				return err
			}
			defer root.Close()
			games, err := discoverDemos(root)
			if err != nil {
				return err
			}
			if len(args) == 0 {
				return app.WriteResult(cmd, nil, struct {
					Games []gameDemo `json:"games"`
				}{games}, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "Local game demos", color)
					var rows [][]string
					for _, game := range games {
						rows = append(rows, []string{game.ID, game.Title})
					}
					cli.PrintTable(w, []string{"ID", "GAME"}, rows)
					if len(rows) == 0 {
						cli.PrintHint(w, "This checkout contains no examples/<id>/web/index.html games.", color)
					} else {
						cli.PrintHint(w, "Start a desktop preview: spacepro gaming demo "+games[0].ID, color)
					}
				})
			}
			for _, game := range games {
				if game.ID == args[0] {
					return serveDemo(cmd, app, root, game, port)
				}
			}
			return cli.ValidationError("DEMO_NOT_FOUND", "This checkout has no playable game with that ID.").WithNextCommands("spacepro gaming demo --list")
		},
	}
	cmd.Flags().BoolVar(&list, "list", false, "List the playable local game IDs (also the default without an ID)")
	cmd.Flags().StringVar(&repo, "repo", "", "Kit checkout root (auto-detected from the current directory or the CLI binary)")
	cmd.Flags().IntVar(&port, "port", 0, "Local port (default: choose an available port)")
	cli.AnnotateReadOnly(cmd)
	// Preview keeps the process alive until the terminal sends Ctrl-C.
	cli.AnnotateNoMCP(cmd)
	return cmd
}

func demoCheckout(explicit string) (*os.Root, error) {
	var candidates []string
	if explicit != "" {
		candidates = []string{explicit}
	} else {
		cwd, _ := os.Getwd()
		exe, _ := os.Executable()
		resolved, _ := filepath.EvalSymlinks(exe)
		for _, start := range []string{cwd, filepath.Dir(resolved)} {
			for dir := start; filepath.IsAbs(dir); dir = filepath.Dir(dir) {
				candidates = append(candidates, dir)
				if dir == filepath.Dir(dir) {
					break
				}
			}
		}
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(filepath.Join(candidate, "cmd", "spacepro", "main.go")); err != nil {
			continue
		}
		mod, err := os.ReadFile(filepath.Join(candidate, "go.mod"))
		first, _, _ := strings.Cut(string(mod), "\n")
		if err != nil || strings.TrimSpace(first) != "module github.com/Boulea7/pico-space-pro-kit" {
			continue
		}
		root, err := os.OpenRoot(filepath.Join(candidate, "examples"))
		if err == nil {
			return root, nil
		}
	}
	return nil, cli.ValidationError("DEMO_CHECKOUT_NOT_FOUND", "Could not find the kit checkout and its examples.").WithRemediation("Run inside the checkout or pass --repo /path/to/pico-space-pro-kit.")
}

func discoverDemos(examples *os.Root) ([]gameDemo, error) {
	entries, err := fs.ReadDir(examples.FS(), ".")
	if err != nil {
		return nil, cli.RuntimeError("DEMO_CATALOG_UNAVAILABLE", "Could not read the examples directory.", err)
	}
	games := make([]gameDemo, 0)
	for _, entry := range entries {
		id := entry.Name()
		if !entry.IsDir() || !demoID.MatchString(id) {
			continue
		}
		index, err := examples.Stat(filepath.Join(id, "web", "index.html"))
		if err != nil || !index.Mode().IsRegular() {
			continue
		}
		title := demoTitles[id]
		if title == "" {
			title = strings.ReplaceAll(id, "-", " ")
		}
		games = append(games, gameDemo{ID: id, Title: title})
	}
	return games, nil
}

func serveDemo(cmd *cobra.Command, app *cli.App, examples *os.Root, game gameDemo, port int) error {
	type preview struct {
		Game   gameDemo `json:"game"`
		Mode   string   `json:"mode"`
		URL    string   `json:"url,omitempty"`
		DryRun bool     `json:"dry_run,omitempty"`
	}
	out := preview{Game: game, Mode: "desktop", DryRun: app.Options.DryRun}
	if app.Options.DryRun {
		return app.WriteResult(cmd, nil, out, func(w io.Writer, color bool) {
			cli.PrintHint(w, "Would serve "+game.Title+" in this computer's browser.", color)
		})
	}
	web, err := examples.OpenRoot(filepath.Join(game.ID, "web"))
	if err != nil {
		return cli.RuntimeError("DEMO_ASSETS_UNAVAILABLE", "Could not open this game's web directory.", err)
	}
	defer web.Close()
	ln, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return cli.ConflictError("DEMO_LISTEN_FAILED", "Could not open the local preview port.", "Use --port 0 to select an available port.")
	}
	defer ln.Close()
	out.URL = "http://" + ln.Addr().String() + "/"
	if err := app.WriteResult(cmd, nil, out, func(w io.Writer, color bool) {
		cli.PrintHeader(w, game.Title, color)
		cli.PrintKV(w, "Desktop browser", out.URL)
		cli.PrintHint(w, "Open the URL on this computer. Press Ctrl-C here to stop.", color)
	}); err != nil {
		return err
	}
	server := &http.Server{Handler: http.FileServerFS(web.FS()), ReadHeaderTimeout: 5 * time.Second}
	// Close releases both the listener and any idle browser connection on Ctrl-C.
	stop := context.AfterFunc(cmd.Context(), func() { _ = server.Close() })
	defer stop()
	if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return cli.RuntimeError("DEMO_SERVER_FAILED", "The local game preview stopped unexpectedly.", err)
	}
	return nil
}
