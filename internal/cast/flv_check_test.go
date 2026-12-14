package cast

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func flvFixtureTag(kind byte, data ...byte) []byte {
	n := len(data)
	tag := []byte{kind, byte(n >> 16), byte(n >> 8), byte(n), 0, 0, 0, 0, 0, 0, 0}
	return binary.BigEndian.AppendUint32(append(tag, data...), uint32(11+n))
}

func flvFixture(tags ...[]byte) []byte {
	body := []byte{'F', 'L', 'V', 1, 5, 0, 0, 0, 9, 0, 0, 0, 0}
	for _, tag := range tags {
		body = append(body, tag...)
	}
	return body
}

func runFLVCheck(t *testing.T, ctx context.Context, client *http.Client, args ...string) flvCheckResult {
	t.Helper()
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterCastCommandsWithHooks(root, app, Hooks{HTTPClient: client})
	root.SetContext(ctx)
	root.SetArgs(append([]string{"cast", "flv-check", "--json"}, args...))
	code := cli.Execute(root, app)
	if len(runner.Calls()) > 0 {
		t.Fatalf("unexpected external commands: %v", runner.Calls())
	}
	var result struct {
		OK   bool           `json:"ok"`
		Data flvCheckResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	wantOK := result.Data.Status == "not_checked" || result.Data.Status == "video_packet"
	if result.OK != wantOK || (code == cli.ExitOK) != wantOK {
		t.Fatalf("unexpected exit %d: %s", code, out.String())
	}
	return result.Data
}

func TestFLVCheckHTTP(t *testing.T) {
	avc := flvFixtureTag(9, 0x17, 1, 0, 0, 0, 0, 0, 0, 2, 0x65, 0xbc)
	config := flvFixtureTag(9, 0x17, 0, 0, 0, 0, 1, 0x64, 0, 0x1f)
	metadata := flvFixtureTag(18, 2, 0, 0)
	partial := flvFixture(avc)
	badSize := flvFixture(avc)
	badSize[len(badSize)-1]++
	for _, tc := range []struct {
		name, want string
		http       int
		body       []byte
	}{
		{"missing media", "http_error", 404, []byte("not found")},
		{"session redirect", "http_error", 302, nil},
		{"HTML player", "not_flv", 200, []byte("<html>player</html>")},
		{"incomplete header", "incomplete_flv", 200, []byte("FLV\x01")},
		{"header only", "no_video_packet", 200, flvFixture()},
		{"sequence header only", "no_video_packet", 200, flvFixture(metadata, config)},
		{"empty AVC packet", "no_video_packet", 200, flvFixture(flvFixtureTag(9, 0x17, 1, 0, 0, 0))},
		{"audio only", "no_video_packet", 200, flvFixture(flvFixtureTag(8, 0xaf, 1, 2))},
		{"truncated video", "incomplete_flv", 200, partial[:len(partial)-1]},
		{"bad tag boundary", "invalid_flv", 200, badSize},
		{"complete coded video", "video_packet", 200, flvFixture(metadata, config, avc)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != "/media" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/octet-stream")
				w.Header().Set("Location", "/another-session")
				w.WriteHeader(tc.http)
				_, _ = w.Write(tc.body)
			}))
			defer srv.Close()
			report := runFLVCheck(t, context.Background(), srv.Client(), "--idle-url", srv.URL+"/media")
			if report.Status != tc.want || report.HTTPStatus != tc.http || requests.Load() != 1 {
				t.Fatalf("report=%+v, requests=%d", report, requests.Load())
			}
			if tc.http != 200 && report.BytesRead != 0 {
				t.Fatalf("read %d bytes of an HTTP error response", report.BytesRead)
			}
		})
	}
}

func TestFLVCheckTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(flvFixture())
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	report := runFLVCheck(t, ctx, srv.Client(), "--idle-url", srv.URL)
	if report.Status != "timeout" || report.HTTPStatus != 200 || !report.ValidHeader {
		t.Fatalf("unexpected timeout report: %+v", report)
	}
}

func TestFLVCheckBoundsAndDryRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("dry-run contacted the source")
	}))
	defer srv.Close()
	report := runFLVCheck(t, context.Background(), srv.Client(), "--idle-url", srv.URL, "--dry-run")
	if report.Status != "not_checked" || report.HTTPStatus != 0 || report.BytesRead != 0 {
		t.Fatalf("unexpected dry-run report: %+v", report)
	}
	path := filepath.Join(t.TempDir(), "already-captured.flv")
	report = runFLVCheck(t, context.Background(), nil, "--sample", path, "--dry-run")
	if report.Source != "sample" || report.Status != "not_checked" {
		t.Fatalf("dry-run unexpectedly opened the local sample: %+v", report)
	}
	oversize := flvFixture(flvFixtureTag(18, make([]byte, flvCheckBytes)...))
	if err := os.WriteFile(path, oversize, 0600); err != nil {
		t.Fatal(err)
	}
	report = runFLVCheck(t, context.Background(), nil, "--sample", path)
	if report.Status != "byte_limit" || report.BytesRead != flvCheckBytes || report.HTTPStatus != 0 {
		t.Fatalf("unexpected local byte limit: %+v", report)
	}
	// A completed first coded tag ends the check immediately, even with more data.
	first := flvFixture(flvFixtureTag(9, 0x90, 'h', 'v', 'c', '1')) // Enhanced sequence header.
	frame := flvFixtureTag(9, 0x93, 'h', 'v', 'c', '1', 0x01, 0x02)
	first = append(first, frame...)
	withTail := append(bytes.Clone(first), make([]byte, 4096)...)
	if err := os.WriteFile(path, withTail, 0600); err != nil {
		t.Fatal(err)
	}
	report = runFLVCheck(t, context.Background(), nil, "--sample", path)
	if report.Status != "video_packet" || report.BytesRead != int64(len(first)) {
		t.Fatalf("did not stop at the first coded video tag: %+v", report)
	}
}
