// Command spacepro is the PICO Space Pro (PICO OS 6 / Android 16) Super-CLI:
// One Static Go Binary with Three Ergonomic Interfaces:
// Human TTY, --json/--ndjson Envelopes, and Skill + Thin stdio MCP.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	appcmd "github.com/Boulea7/pico-space-pro-kit/internal/app"
	"github.com/Boulea7/pico-space-pro-kit/internal/apple"
	"github.com/Boulea7/pico-space-pro-kit/internal/build"
	"github.com/Boulea7/pico-space-pro-kit/internal/captions"
	"github.com/Boulea7/pico-space-pro-kit/internal/cast"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/device"
	"github.com/Boulea7/pico-space-pro-kit/internal/docs"
	"github.com/Boulea7/pico-space-pro-kit/internal/docssearch"
	"github.com/Boulea7/pico-space-pro-kit/internal/feedback"
	"github.com/Boulea7/pico-space-pro-kit/internal/gaming"
	"github.com/Boulea7/pico-space-pro-kit/internal/gazedrop"
	"github.com/Boulea7/pico-space-pro-kit/internal/mac"
	"github.com/Boulea7/pico-space-pro-kit/internal/mcp"
	"github.com/Boulea7/pico-space-pro-kit/internal/media"
	"github.com/Boulea7/pico-space-pro-kit/internal/netdeck"
	"github.com/Boulea7/pico-space-pro-kit/internal/offline"
	"github.com/Boulea7/pico-space-pro-kit/internal/picocli"
	"github.com/Boulea7/pico-space-pro-kit/internal/qa"
	"github.com/Boulea7/pico-space-pro-kit/internal/repo"
	"github.com/Boulea7/pico-space-pro-kit/internal/recipe"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
	"github.com/Boulea7/pico-space-pro-kit/internal/system"
	"github.com/Boulea7/pico-space-pro-kit/internal/toolchain"
	"github.com/Boulea7/pico-space-pro-kit/internal/vibelab"
	"github.com/Boulea7/pico-space-pro-kit/internal/wireless"
	"github.com/Boulea7/pico-space-pro-kit/internal/xr"
)

// version can be overridden at link time via -ldflags "-X main.version=v0.x.y".
var version = "0.3.0"

func buildRoot(app *cli.App) *cobra.Command {
	root := cli.NewRootCommand(app)

	// Core diagnostics & platform commands (cli-core)
	system.RegisterDoctorCommand(root, app)
	wireless.RegisterWirelessCommands(root, app)
	xr.RegisterXRCommands(root, app)
	// B-T36: official @picoxr/pico-cli first-class adapter (status/surface/
	// guide/run). Assembly line per docs/iterate/contracts/B-T36.md.
	picocli.RegisterPicoCLICommands(root, app)
	// B-T44: bilingual feedback report preview/authorized submit chain that
	// consumes the E-T35 bug report template fields. Assembly per
	// docs/iterate/contracts/B-T44.md.
	feedback.RegisterFeedbackCommands(root, app)
	system.RegisterSystemCommands(root, app)
	device.RegisterDeviceCommands(root, app)
	appcmd.RegisterAppCommands(root, app)

	// Domain & companion workflow modules (cli-modules)
	cast.RegisterCastCommands(root, app)
	gaming.RegisterGamingCommands(root, app)
	mac.RegisterMacCommands(root, app)
	apple.RegisterAppleCommands(root, app)
	captions.RegisterCaptionsCommands(root, app)
	netdeck.RegisterNetDeckCommands(root, app)
	gazedrop.RegisterGazeDropCommands(root, app)
	offline.RegisterOfflineCommands(root, app)
	media.RegisterMediaCommands(root, app)

	// Public-repository zero-leak gate: repo audit/ship planner and the redact filter
	repo.RegisterRepoCommands(root, app)

	// Reproducible builds and host toolchain discovery (P0 Top 5).
	// build.RegisterAppCommands attaches `app build` to the shared `app` group
	// created by internal/app above (its appGroup helper reuses an existing group).
	toolchain.RegisterToolchainCommands(root, app)
	build.RegisterAppCommands(root, app)
	vibelab.RegisterVibeLabCommands(root, app)

	// Agent discovery & orchestration: embedded offline docs search and the
	// declarative recipe library (recipe steps reuse the same Cobra tree).
	docssearch.RegisterDocsCommands(root, app)
	recipe.RegisterRecipeCommandsWithHooks(root, app, recipe.Hooks{BuildRoot: buildRoot})

	// Documentation link/anchor gate and declarative QA evidence galleries.
	// docs.RegisterDocsCommands attaches `docs check-links` to the shared `docs`
	// group created by docssearch above (its docsGroup helper reuses it).
	docs.RegisterDocsCommands(root, app)
	qa.RegisterQACommands(root, app)

	// Agent ergonomics: self-describing schema, SKILL.md export, and thin stdio MCP
	schema.RegisterSchemaCommands(root, app)
	mcp.RegisterMCPCommands(root, app, buildRoot)

	return root
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := cli.NewApp()
	app.Version = version
	root := buildRoot(app)
	root.SetContext(ctx)

	os.Exit(cli.Execute(root, app))
}
