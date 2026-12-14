package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// makeBuildMCPFixture creates a temp HOME with fake JDK 17/21 and Android SDK
// plus a minimal Gradle project, so the MCP-driven toolchain resolve and
// app build --dry-run handlers run fully offline against FakeRunner.
func makeBuildMCPFixture(t *testing.T) (home, cache, project string) {
	t.Helper()
	root := t.TempDir()
	home = filepath.Join(root, "home")
	cache = filepath.Join(root, "cache")
	project = filepath.Join(root, "project")

	writeMCPTestFile(t, filepath.Join(home, ".local/share/mise/installs/java/temurin-17.0.21.1+2/bin/java"), "x")
	writeMCPTestFile(t, filepath.Join(home, ".local/share/mise/installs/java/temurin-21.0.13.1+2.0.LTS/bin/java"), "x")
	sdk := filepath.Join(home, "Library/Android/sdk")
	writeMCPTestFile(t, filepath.Join(sdk, "platform-tools/adb"), "x")
	writeMCPTestFile(t, filepath.Join(sdk, "build-tools/35.0.0/aapt2"), "x")
	writeMCPTestFile(t, filepath.Join(sdk, "platforms/android-35/android.jar"), "x")

	writeMCPTestFile(t, filepath.Join(project, "gradlew"), "#!/bin/sh\n", 0o755)
	writeMCPTestFile(t, filepath.Join(project, "settings.gradle.kts"), "rootProject.name = \"mcp-fixture\"\n")
	writeMCPTestFile(t, filepath.Join(project, "build.gradle.kts"), "plugins { id(\"com.android.application\") }\n")
	writeMCPTestFile(t, filepath.Join(project, "gradle/wrapper/gradle-wrapper.properties"),
		"distributionUrl=https\\://services.gradle.org/distributions/gradle-8.13-bin.zip\n")
	return home, cache, project
}

func writeMCPTestFile(t *testing.T, path, content string, modes ...os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	mode := os.FileMode(0o644)
	if len(modes) > 0 {
		mode = modes[0]
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func buildMCPFakeRunner() *cli.FakeRunner {
	runner := cli.NewFakeRunner()
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		base := filepath.Base(name)
		switch {
		case base == "java" || strings.HasSuffix(name, "/bin/java"):
			if strings.Contains(name, "temurin-21") {
				return cli.CmdResult{Stderr: `openjdk version "21.0.13"` + "\n"}, nil
			}
			return cli.CmdResult{Stderr: `openjdk version "17.0.21"` + "\n"}, nil
		case base == "adb":
			return cli.CmdResult{Stdout: "Android Debug Bridge version 1.0.41\nVersion 35.0.0-1\n"}, nil
		case base == "pico-cli":
			return cli.CmdResult{Stdout: "1.0.0\n"}, nil
		case strings.HasSuffix(name, "gradlew"):
			return cli.CmdResult{ExitCode: 0, Stdout: "BUILD SUCCESSFUL\n"}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + name}, nil
		}
	}
	return runner
}

func mcpGetenv(home, cache string) func(string) string {
	return func(key string) string {
		switch key {
		case "HOME":
			return home
		case "SPACEPRO_CACHE_DIR":
			return cache
		default:
			return ""
		}
	}
}

func TestMCPBuildAndToolchainTools(t *testing.T) {
	home, cache, project := makeBuildMCPFixture(t)
	runner := buildMCPFakeRunner()
	getenv := mcpGetenv(home, cache)

	roSrv := &Server{AllowWrite: false, BuildRoot: buildMCPTestRoot, Runner: runner, Getenv: getenv, Version: "0.3.0"}

	// tools/list in readonly exposes toolchain resolve but not the mutating app build.
	listResp := roSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	if listResp == nil || listResp.Error != nil {
		t.Fatalf("tools/list failed: %+v", listResp)
	}
	listRaw, _ := json.Marshal(listResp.Result)
	if !strings.Contains(string(listRaw), "spacepro_toolchain_resolve") {
		t.Fatalf("readonly list must include spacepro_toolchain_resolve: %s", string(listRaw))
	}
	if strings.Contains(string(listRaw), "spacepro_app_build") {
		t.Fatalf("mutating spacepro_app_build must be hidden in readonly list: %s", string(listRaw))
	}

	// Calling the read-only toolchain resolve through MCP returns a valid OK envelope.
	callResolve := roSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"spacepro_toolchain_resolve","arguments":{}}}`))
	if callResolve == nil || callResolve.Error != nil {
		t.Fatalf("call toolchain resolve failed: %+v", callResolve)
	}
	resResolve := callResolve.Result.(*callToolResult)
	if resResolve.IsError {
		t.Fatalf("toolchain resolve MCP call should succeed: %+v", resResolve)
	}
	var env cli.Envelope
	if err := json.Unmarshal([]byte(resResolve.Content[0]["text"].(string)), &env); err != nil || !env.OK {
		t.Fatalf("expected OK envelope from MCP resolve, err=%v text=%s", err, resResolve.Content[0]["text"])
	}

	// The mutating app build is blocked by the readonly MCP boundary.
	callBlocked := roSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"spacepro_app_build","arguments":{"project":"`+project+`","dry_run":true}}}`))
	resBlocked := callBlocked.Result.(*callToolResult)
	if !resBlocked.IsError || !strings.Contains(resBlocked.Content[0]["text"].(string), "MCP_READONLY_BLOCKED") {
		t.Fatalf("expected MCP_READONLY_BLOCKED for app build, got %+v", resBlocked)
	}

	// --allow-write lists app build and a dry-run call executes the same handler.
	rwSrv := &Server{AllowWrite: true, BuildRoot: buildMCPTestRoot, Runner: runner, Getenv: getenv, Version: "0.3.0"}
	rwList := rwSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":4,"method":"tools/list"}`))
	rwListRaw, _ := json.Marshal(rwList.Result)
	if !strings.Contains(string(rwListRaw), "spacepro_app_build") {
		t.Fatalf("allow-write list must include spacepro_app_build: %s", string(rwListRaw))
	}

	callBuild := rwSrv.HandleMessage(context.Background(), []byte(
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"spacepro_app_build","arguments":{"project":"`+project+`","jdk":"17","dry_run":true}}}`))
	if callBuild == nil || callBuild.Error != nil {
		t.Fatalf("call app build dry-run failed at RPC layer: %+v", callBuild)
	}
	resBuild := callBuild.Result.(*callToolResult)
	if resBuild.IsError {
		t.Fatalf("app build dry-run via MCP should succeed: %+v", resBuild)
	}
	buildText := resBuild.Content[0]["text"].(string)
	var buildEnv struct {
		OK   bool `json:"ok"`
		Data struct {
			DryRun bool   `json:"dry_run"`
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(buildText), &buildEnv); err != nil {
		t.Fatalf("decode build envelope: %v text=%s", err, buildText)
	}
	if !buildEnv.OK || !buildEnv.Data.DryRun || buildEnv.Data.Status != "planned" {
		t.Fatalf("expected planned dry-run envelope via MCP, got %+v", buildEnv)
	}
}
