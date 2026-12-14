package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// installScriptPath locates the repository-root install.sh from this test
// file (cmd/spacepro/).
func installScriptPath(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Join(filepath.Dir(thisFile), "..", "..", "install.sh")
}

// installAssetName mirrors install.sh's platform/arch asset naming for the
// host running the test (CI runs linux/amd64; local dev may be darwin/arm64).
func installAssetName(t *testing.T) string {
	t.Helper()
	osName := map[string]string{"darwin": "darwin", "linux": "linux"}[runtime.GOOS]
	archName := map[string]string{"arm64": "arm64", "amd64": "amd64"}[runtime.GOARCH]
	if osName == "" || archName == "" {
		t.Skipf("install.sh has no automated flow for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	return "spacepro-" + osName + "-" + archName
}

// writeFakeRelease creates a release directory containing a tiny executable
// stand-in for the platform asset and a SHA256SUMS manifest. When tamper is
// true the manifest carries a wrong hash.
func writeFakeRelease(t *testing.T, dir, asset string, tamper bool) {
	t.Helper()
	assetPath := filepath.Join(dir, asset)
	fake := "#!/bin/sh\necho \"spacepro fake release " + asset + "\"\n"
	if err := os.WriteFile(assetPath, []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(assetPath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:])
	if tamper {
		hash = strings.Repeat("0", 64)
	}
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"),
		[]byte(hash+"  "+asset+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runInstallScript(t *testing.T, script string, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("run install.sh: %v", err)
	}
	return stdout.String(), stderr.String(), code
}

func installTestEnv(t *testing.T, baseURL, home string) []string {
	t.Helper()
	return append(os.Environ(),
		"SPACEPRO_INSTALL_BASE_URL="+baseURL,
		"HOME="+home,
		"TMPDIR="+t.TempDir(),
	)
}

func TestInstallShSyntax(t *testing.T) {
	script := installScriptPath(t)
	cmd := exec.Command("bash", "-n", script)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("bash -n install.sh failed: %v\n%s", err, out)
	}
}

func TestInstallShDryRun(t *testing.T) {
	script := installScriptPath(t)
	installDir := filepath.Join(t.TempDir(), "bin")
	env := installTestEnv(t, "http://127.0.0.1:0", t.TempDir())
	out, errOut, code := runInstallScript(t, script, env, "--dry-run", "--install-dir", installDir)
	if code != 0 {
		t.Fatalf("dry-run exit=%d\nstdout=%s\nstderr=%s", code, out, errOut)
	}
	combined := out + errOut
	asset := installAssetName(t)
	if !strings.Contains(combined, "[dry-run]") || !strings.Contains(combined, asset) {
		t.Fatalf("dry-run output missing plan/asset %s:\n%s", asset, combined)
	}
	if _, err := os.Stat(filepath.Join(installDir, "spacepro")); !os.IsNotExist(err) {
		t.Fatalf("dry-run must not install anything, stat err=%v", err)
	}
}

func TestInstallShFakeReleaseSuccess(t *testing.T) {
	script := installScriptPath(t)
	asset := installAssetName(t)
	releaseDir := t.TempDir()
	writeFakeRelease(t, releaseDir, asset, false)
	srv := httptest.NewServer(http.FileServer(http.Dir(releaseDir)))
	defer srv.Close()

	home := t.TempDir()
	installDir := filepath.Join(t.TempDir(), "bin")
	env := installTestEnv(t, srv.URL, home)

	out, errOut, code := runInstallScript(t, script, env, "--install-dir", installDir)
	if code != 0 {
		t.Fatalf("install exit=%d\nstdout=%s\nstderr=%s", code, out, errOut)
	}
	if !strings.Contains(errOut, "SHA-256 verified") {
		t.Fatalf("expected checksum verification log, stderr:\n%s", errOut)
	}
	installed := filepath.Join(installDir, "spacepro")
	info, err := os.Stat(installed)
	if err != nil {
		t.Fatalf("installed binary missing: %v\nstderr=%s", err, errOut)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatalf("installed binary not executable: %v", info.Mode())
	}
	ver := exec.Command(installed, "--version")
	verOut, err := ver.CombinedOutput()
	if err != nil {
		t.Fatalf("installed fake binary failed: %v\n%s", err, verOut)
	}
	if !strings.Contains(string(verOut), "spacepro fake release "+asset) {
		t.Fatalf("unexpected installed binary output: %s", verOut)
	}
}

func TestInstallShChecksumFailureAborts(t *testing.T) {
	script := installScriptPath(t)
	asset := installAssetName(t)
	releaseDir := t.TempDir()
	writeFakeRelease(t, releaseDir, asset, true)
	srv := httptest.NewServer(http.FileServer(http.Dir(releaseDir)))
	defer srv.Close()

	home := t.TempDir()
	installDir := filepath.Join(t.TempDir(), "bin")
	env := installTestEnv(t, srv.URL, home)

	out, errOut, code := runInstallScript(t, script, env, "--install-dir", installDir)
	if code == 0 {
		t.Fatalf("tampered checksum must abort with non-zero exit; stdout=%s stderr=%s", out, errOut)
	}
	combined := out + errOut
	if !strings.Contains(combined, "SHA-256 verification failed") {
		t.Fatalf("expected checksum failure message, got:\n%s", combined)
	}
	if _, err := os.Stat(filepath.Join(installDir, "spacepro")); !os.IsNotExist(err) {
		t.Fatalf("no binary may be installed after checksum failure, stat err=%v", err)
	}
}
