package gaming

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestLocalGameDemo(t *testing.T) {
	repo := t.TempDir()
	web := filepath.Join(repo, "examples", "practice", "web")
	if err := os.MkdirAll(web, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "cmd", "spacepro"), 0700); err != nil {
		t.Fatal(err)
	}
	for p, content := range map[string]string{
		filepath.Join(repo, "cmd", "spacepro", "main.go"): "package main\n",
		filepath.Join(repo, "go.mod"):                     "module github.com/Boulea7/pico-space-pro-kit\r\n",
		filepath.Join(web, "index.html"):                  "<html>Fixture game</html>",
		filepath.Join(web, "level.mjs"):                   "export const stage = 1;",
		filepath.Join(repo, "private"):                    "outside the selected game",
	} {
		if err := os.WriteFile(p, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	linked := os.Symlink(filepath.Join(repo, "private"), filepath.Join(web, "outside.txt")) == nil
	t.Chdir(web)
	run := func(args ...string) (int, string) {
		app, stdout, _ := newTestApp(cli.NewFakeRunner())
		root := cli.NewRootCommand(app)
		RegisterGamingCommands(root, app)
		root.SetArgs(append([]string{"gaming", "demo", "--json"}, args...))
		code := cli.Execute(root, app)
		return code, stdout.String()
	}
	// Discover a future game without a code change, including from a nested checkout path.
	if code, out := run(); code != 0 || !strings.Contains(out, `"id": "practice"`) {
		t.Fatalf("discovery failed: %d %s", code, out)
	}
	for _, args := range [][]string{{"--list", "practice"}, {"../practice"}, {"missing"}, {"practice", "--port", "-1"}, {"--repo", web}} {
		if code, _ := run(args...); code != cli.ExitValidation {
			t.Fatalf("%v should fail validation (exit %d)", args, code)
		}
	}
	if code, out := run("--repo", repo, "practice", "--dry-run"); code != 0 || !strings.Contains(out, `"dry_run": true`) || strings.Contains(out, `"url"`) {
		t.Fatalf("unexpected preview plan: %s", out)
	}

	app, _, _ := newTestApp(cli.NewFakeRunner())
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	app.Out = writer
	root := cli.NewRootCommand(app)
	RegisterGamingCommands(root, app)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	root.SetContext(ctx)
	root.SetArgs([]string{"gaming", "demo", "practice", "--repo", repo, "--ndjson"})
	exited := make(chan int, 1)
	go func() {
		exited <- cli.Execute(root, app)
		writer.Close()
	}()
	line, err := bufio.NewReader(reader).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Data struct{ URL string } `json:"data"`
	}
	if err := json.Unmarshal(line, &env); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(env.Data.URL)
	if err != nil || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.Port() == "0" {
		t.Fatalf("unexpected preview address: %s", env.Data.URL)
	}
	client := &http.Client{Timeout: 2 * time.Second}
	get := func(path string, want int, contains string) {
		t.Helper()
		res, err := client.Get(env.Data.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want || !strings.Contains(string(body), contains) {
			t.Fatalf("GET %q: status %d, body %s", path, res.StatusCode, body)
		}
	}
	get("", http.StatusOK, "Fixture game")
	get("level.mjs", http.StatusOK, "stage = 1")
	get("go.mod", http.StatusNotFound, "")
	if linked {
		res, err := client.Get(env.Data.URL + "outside.txt")
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode == http.StatusOK {
			t.Fatal("served a symlink outside the game directory")
		}
	}
	if code, _ := run("practice", "--port", u.Port()); code != cli.ExitConflict {
		t.Fatal("occupied port did not return a conflict")
	}
	cancel()
	if code := <-exited; code != cli.ExitOK {
		t.Fatalf("cancelled preview exited %d", code)
	}
	if conn, err := net.DialTimeout("tcp4", u.Host, time.Second); err == nil {
		conn.Close()
		t.Fatal("preview listener survived cancellation")
	}
}
