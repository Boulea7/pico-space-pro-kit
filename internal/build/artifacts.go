package build

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/toolchain"
)

var apkPackageRe = regexp.MustCompile(`package:\s+name='([^']+)'`)

// collectAndroidArtifacts finds APK outputs for the requested variant under
// the app module and the root project, hashes them and optionally reads the
// package id via aapt2 from the resolved Android SDK build-tools.
func collectAndroidArtifacts(ctx context.Context, runner cli.CommandRunner, tc *toolchain.Report, projectAbs, variant string) []Artifact {
	var arts []Artifact
	roots := []string{
		filepath.Join(projectAbs, "app", "build", "outputs", "apk", variant),
		filepath.Join(projectAbs, "build", "outputs", "apk", variant),
	}
	aapt2 := findAAPT2(tc)
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".apk") {
				return nil
			}
			art, hashErr := hashArtifact(path, "apk", variant)
			if hashErr != nil {
				return nil
			}
			if aapt2 != "" {
				art.Package = extractAPKPackage(ctx, runner, aapt2, path)
			}
			arts = append(arts, art)
			return nil
		})
	}
	sort.Slice(arts, func(i, j int) bool { return arts[i].Path < arts[j].Path })
	return arts
}

// collectGoArtifacts reports the reproducible Go binary produced by the
// assemble/build stage when it exists.
func collectGoArtifacts(binaryPath string) []Artifact {
	if strings.TrimSpace(binaryPath) == "" || !fileExists(binaryPath) {
		return []Artifact{}
	}
	art, err := hashArtifact(binaryPath, "binary", "")
	if err != nil {
		return []Artifact{}
	}
	return []Artifact{art}
}

func hashArtifact(path, kind, variant string) (Artifact, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Artifact{}, err
	}
	f, err := os.Open(path)
	if err != nil {
		return Artifact{}, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return Artifact{}, err
	}
	return Artifact{
		Kind:    kind,
		Variant: variant,
		Path:    path,
		Bytes:   info.Size(),
		SHA256:  hex.EncodeToString(h.Sum(nil)),
	}, nil
}

// findAAPT2 locates the newest resolved build-tools aapt2 binary.
func findAAPT2(tc *toolchain.Report) string {
	if tc == nil || tc.AndroidSDK.Root == "" || len(tc.AndroidSDK.BuildTools) == 0 {
		return ""
	}
	bt := tc.AndroidSDK.BuildTools[len(tc.AndroidSDK.BuildTools)-1]
	p := filepath.Join(tc.AndroidSDK.Root, "build-tools", bt, "aapt2")
	if fileExists(p) {
		return p
	}
	return ""
}

// extractAPKPackage runs `aapt2 dump badging` with a short timeout and parses
// the package id. Failures are non-fatal: the artifact is still reported.
func extractAPKPackage(ctx context.Context, runner cli.CommandRunner, aapt2, apkPath string) string {
	probeCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	res, _ := runner.Run(probeCtx, aapt2, "dump", "badging", apkPath)
	out := res.Stdout + "\n" + res.Stderr
	if m := apkPackageRe.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ""
}

// ensureGoOutputDir creates the directory for the Go -o target before build.
func ensureGoOutputDir(binaryPath string) error {
	return os.MkdirAll(filepath.Dir(binaryPath), 0o755)
}
