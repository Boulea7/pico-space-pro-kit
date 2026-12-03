package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// SchemaVersion is the JSON Envelope contract version.
const SchemaVersion = "1.0.0"

// DeviceInfo describes the active PICO Space Pro headset for Envelope metadata.
type DeviceInfo struct {
	Serial    string `json:"serial,omitempty"`
	Model     string `json:"model,omitempty"`
	Transport string `json:"transport,omitempty"` // usb | wifi | none
	State     string `json:"state,omitempty"`     // device | offline | unauthorized | none
	LANIP     string `json:"lan_ip,omitempty"`
}

// Envelope is the canonical stdout JSON response contract for every spacepro command.
type Envelope struct {
	OK            bool         `json:"ok"`
	SchemaVersion string       `json:"schema_version"`
	Command       string       `json:"command"`
	Device        *DeviceInfo  `json:"device,omitempty"`
	Data          any          `json:"data,omitempty"`
	Error         *ErrorDetail `json:"error,omitempty"`
}

// HumanRenderer is optionally implemented by result data structs for human TTY display.
type HumanRenderer interface {
	RenderHuman(w io.Writer, color bool)
}

// Options stores global persistent flags shared by every command.
type Options struct {
	JSON     bool
	NDJSON   bool
	DryRun   bool
	Confirm  bool
	Yes      bool
	Device   string
	NoRedact bool
	NoColor  bool
}

// App holds runtime dependencies, streams, and global options for a spacepro invocation.
type App struct {
	Options     Options
	Runner      CommandRunner
	In          io.Reader
	Out         io.Writer
	ErrOut      io.Writer
	Getenv      func(string) string
	IsStdinTTY  func() bool
	IsStdoutTTY func() bool
	Version     string
	RawArgs     []string

	lastRendered bool
	lastDevice   *DeviceInfo
}

// NewApp constructs an App with production OS defaults.
func NewApp() *App {
	return &App{
		Runner:      OSRunner{},
		In:          os.Stdin,
		Out:         os.Stdout,
		ErrOut:      os.Stderr,
		Getenv:      os.Getenv,
		IsStdinTTY:  func() bool { return isFileTTY(os.Stdin) },
		IsStdoutTTY: func() bool { return isFileTTY(os.Stdout) },
		Version:     "0.3.0",
	}
}

// Format returns "json", "ndjson", or "human" honoring flags and SPACEPRO_FORMAT.
func (a *App) Format() string {
	if a.Options.NDJSON {
		return "ndjson"
	}
	if a.Options.JSON {
		return "json"
	}
	if a.Getenv != nil {
		switch strings.ToLower(strings.TrimSpace(a.Getenv("SPACEPRO_FORMAT"))) {
		case "json":
			return "json"
		case "ndjson":
			return "ndjson"
		}
	}
	return "human"
}

// IsJSON reports whether stdout must contain strictly machine-readable JSON or NDJSON.
func (a *App) IsJSON() bool {
	f := a.Format()
	return f == "json" || f == "ndjson"
}

// UseColor reports whether ANSI styling should be emitted in human TTY output.
func (a *App) UseColor() bool {
	if a.Options.NoColor || a.IsJSON() {
		return false
	}
	if a.Getenv != nil && a.Getenv("NO_COLOR") != "" {
		return false
	}
	if a.IsStdoutTTY != nil {
		return a.IsStdoutTTY()
	}
	return false
}

// Confirmed reports whether the caller passed --confirm or --yes.
func (a *App) Confirmed() bool {
	return a.Options.Confirm || a.Options.Yes
}

// DeviceSerial returns the explicitly selected device serial (--device or ADB_SERIAL).
func (a *App) DeviceSerial() string {
	if strings.TrimSpace(a.Options.Device) != "" {
		return strings.TrimSpace(a.Options.Device)
	}
	if a.Getenv != nil {
		return strings.TrimSpace(a.Getenv("ADB_SERIAL"))
	}
	return ""
}

// Redact redacts PII/secrets unless --no-redact was explicitly set.
func (a *App) Redact(s string) string {
	if a.Options.NoRedact {
		return s
	}
	return RedactString(s)
}

// SetLastDevice records active device metadata so error envelopes also include device context.
func (a *App) SetLastDevice(d *DeviceInfo) {
	a.lastDevice = d
}

// RequireConfirm enforces explicit confirmation for mutating/high-risk actions.
// Never hangs on non-interactive stdin (!isatty): returns ExitAuthOrConfirm (exit 4) immediately.
func (a *App) RequireConfirm(action, nextCmd string) error {
	if a.Confirmed() {
		return nil
	}
	isTTY := a.IsStdinTTY != nil && a.IsStdinTTY()
	if !isTTY {
		var next []string
		if nextCmd != "" {
			next = append(next, nextCmd)
		}
		return ConfirmRequiredError(
			"CONFIRMATION_REQUIRED",
			fmt.Sprintf("Refusing to %s in non-interactive mode without --confirm or --yes.", action),
			next...,
		)
	}
	fmt.Fprintf(a.ErrOut, "Confirm action: %s [y/N]: ", action)
	reader := bufio.NewReader(a.In)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return ConfirmRequiredError("CONFIRMATION_DECLINED", fmt.Sprintf("Confirmation cancelled for: %s.", action))
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	if ans == "y" || ans == "yes" {
		return nil
	}
	var next []string
	if nextCmd != "" {
		next = append(next, nextCmd)
	}
	return ConfirmRequiredError("CONFIRMATION_DECLINED", fmt.Sprintf("User declined action: %s.", action), next...)
}

// WriteResult renders a successful command result in either JSON/NDJSON Envelope or Human TTY form.
func (a *App) WriteResult(cmd *cobra.Command, device *DeviceInfo, data any, renderHuman func(w io.Writer, color bool)) error {
	a.lastRendered = true
	if device != nil {
		a.lastDevice = device
	}
	format := a.Format()
	if format == "json" || format == "ndjson" {
		env := Envelope{
			OK:            true,
			SchemaVersion: SchemaVersion,
			Command:       CommandName(cmd),
			Device:        device,
			Data:          data,
		}
		return a.encodeJSON(env, format == "json")
	}

	if renderHuman != nil {
		renderHuman(a.Out, a.UseColor())
		return nil
	}
	if hr, ok := data.(HumanRenderer); ok {
		hr.RenderHuman(a.Out, a.UseColor())
		return nil
	}
	return a.encodeJSON(data, true)
}

// WriteFailedResult renders a failed command result that includes structured Data AND Error
// in a single JSON/NDJSON Envelope (or human output + stderr summary) and returns the CLIError
// with lastRendered=true so Execute exits with its code without printing a second envelope.
func (a *App) WriteFailedResult(cmd *cobra.Command, device *DeviceInfo, data any, err error, renderHuman func(w io.Writer, color bool)) error {
	ce := AsCLIError(err)
	a.lastRendered = true
	if device != nil {
		a.lastDevice = device
	}
	format := a.Format()
	if format == "json" || format == "ndjson" {
		env := Envelope{
			OK:            false,
			SchemaVersion: SchemaVersion,
			Command:       CommandName(cmd),
			Device:        device,
			Data:          data,
			Error:         &ce.Detail,
		}
		_ = a.encodeJSON(env, format == "json")
		return ce
	}

	if renderHuman != nil {
		renderHuman(a.Out, a.UseColor())
	} else if hr, ok := data.(HumanRenderer); ok {
		hr.RenderHuman(a.Out, a.UseColor())
	}
	a.writeHumanError(ce)
	return ce
}

// WriteNDJSON writes a single compact JSON line (for streaming commands like captions).
func (a *App) WriteNDJSON(event any) error {
	return a.encodeJSON(event, false)
}

// WriteError renders an error in JSON Envelope (stdout) or human summary (stderr) and returns exit code 0..6.
func (a *App) WriteError(cmdPath string, device *DeviceInfo, err error) int {
	if err == nil {
		return ExitOK
	}
	ce := AsCLIError(err)
	if device == nil {
		device = a.lastDevice
	}
	format := a.Format()
	if format == "json" || format == "ndjson" {
		env := Envelope{
			OK:            false,
			SchemaVersion: SchemaVersion,
			Command:       cmdPath,
			Device:        device,
			Error:         &ce.Detail,
		}
		_ = a.encodeJSON(env, format == "json")
		return ce.ExitCode
	}

	a.writeHumanError(ce)
	return ce.ExitCode
}

func (a *App) writeHumanError(ce *CLIError) {
	color := a.UseColor()
	prefix := "ERROR"
	if color {
		prefix = "\x1b[31;1mERROR\x1b[0m"
	}
	fmt.Fprintf(a.ErrOut, "%s [%s / exit %d]: %s\n", prefix, ce.Detail.Code, ce.ExitCode, a.Redact(ce.Detail.Message))
	if ce.Detail.Remediation != "" {
		fmt.Fprintf(a.ErrOut, "Remediation: %s\n", a.Redact(ce.Detail.Remediation))
	}
	if len(ce.Detail.NextCommands) > 0 {
		fmt.Fprintln(a.ErrOut, "Next commands:")
		for _, c := range ce.Detail.NextCommands {
			fmt.Fprintf(a.ErrOut, "  %s\n", a.Redact(c))
		}
	}
}

func (a *App) encodeJSON(v any, pretty bool) error {
	payload := v
	if !a.Options.NoRedact {
		payload = RedactValue(v)
	}
	var b []byte
	var err error
	if pretty {
		b, err = json.MarshalIndent(payload, "", "  ")
	} else {
		b, err = json.Marshal(payload)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(a.Out, string(b))
	return err
}

// NewRootCommand builds the base `spacepro` cobra command with all global flags bound to app.Options.
func NewRootCommand(app *App) *cobra.Command {
	root := &cobra.Command{
		Use:           "spacepro",
		Short:         "PICO Space Pro (PICO OS 6 / Android 16) Super-CLI for humans and agents",
		Long:          "One static Go binary with three ergonomic interfaces: Human TTY, --json/--ndjson Envelopes, and Skill + Thin MCP.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       app.Version,
	}
	root.SetIn(app.In)
	root.SetOut(app.Out)
	root.SetErr(app.ErrOut)

	pf := root.PersistentFlags()
	pf.BoolVar(&app.Options.JSON, "json", false, "Emit machine-readable JSON Envelope on stdout")
	pf.BoolVar(&app.Options.NDJSON, "ndjson", false, "Emit newline-delimited JSON on stdout")
	pf.BoolVar(&app.Options.DryRun, "dry-run", false, "Preview actions without mutating device or host state")
	pf.BoolVar(&app.Options.Confirm, "confirm", false, "Confirm mutating or high-risk operations")
	pf.BoolVarP(&app.Options.Yes, "yes", "y", false, "Alias for --confirm (non-interactive approval)")
	pf.StringVarP(&app.Options.Device, "device", "s", "", "Target ADB serial or host:port (fallback: ADB_SERIAL)")
	pf.BoolVar(&app.Options.NoRedact, "no-redact", false, "Disable default PII/IP/serial redaction in output")
	pf.BoolVar(&app.Options.NoColor, "no-color", false, "Disable ANSI colors in human TTY output")

	return root
}

// GroupRunE is the shared handler for parent command groups: prints help when invoked
// with no subcommand, and rejects unknown subcommand typos with ExitValidation (2).
func GroupRunE(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		path := CommandName(cmd)
		return ValidationError(
			"UNKNOWN_COMMAND",
			fmt.Sprintf("Unknown subcommand %q for %q.", args[0], cmd.CommandPath()),
		).WithRemediation(fmt.Sprintf("Run `%s --help` to list valid subcommands.", cmd.CommandPath())).
			WithNextCommands(fmt.Sprintf("spacepro schema %s --json", path))
	}
	return cmd.Help()
}

// NewGroupCommand constructs a parent command group that validates unknown subcommand typos.
func NewGroupCommand(use, short, long string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Long:  long,
		Args:  cobra.ArbitraryArgs,
		RunE:  GroupRunE,
	}
	ensureAnnotations(cmd)
	cmd.Annotations[AnnotationGroup] = "true"
	return cmd
}

// Execute runs the Cobra command tree and maps all errors (including Cobra flag/arg errors)
// to deterministic exit codes 0..6 with structured output.
func Execute(root *cobra.Command, app *App) int {
	app.lastRendered = false
	app.lastDevice = nil

	executedCmd, err := root.ExecuteC()
	if err == nil {
		return ExitOK
	}

	// If the command already rendered a single structured failure envelope via WriteFailedResult,
	// return its deterministic exit code without emitting a duplicate error envelope.
	if app.lastRendered {
		return ExitCodeOf(err)
	}

	// When Cobra fails before parsing persistent flags (e.g. `spacepro --json typo`),
	// inspect raw argv before `--` so JSON/NDJSON formatting is still honored cleanly.
	applyPreParseFormatFlags(app)

	cmdPath := CommandName(executedCmd)
	if cmdPath == "" {
		cmdPath = root.Name()
	}

	// Map Cobra argument/flag validation errors to ExitValidation (2) instead of ExitRuntime (1).
	if !isCLIError(err) && isFlagOrArgError(err) {
		helpCmd := root.Name() + " --help"
		if cmdPath != "" && cmdPath != root.Name() {
			helpCmd = root.Name() + " " + cmdPath + " --help"
		}
		ce := ValidationError("INVALID_USAGE", err.Error()).
			WithRemediation("Run `" + helpCmd + "` to inspect valid flags and arguments.")
		return app.WriteError(cmdPath, app.lastDevice, ce)
	}
	return app.WriteError(cmdPath, app.lastDevice, err)
}

func applyPreParseFormatFlags(app *App) {
	raw := app.RawArgs
	if raw == nil && len(os.Args) > 1 {
		raw = os.Args[1:]
	}
	for _, arg := range raw {
		if arg == "--" {
			break
		}
		switch arg {
		case "--json", "--json=true":
			app.Options.JSON = true
		case "--ndjson", "--ndjson=true":
			app.Options.NDJSON = true
		case "--no-redact", "--no-redact=true":
			app.Options.NoRedact = true
		case "--no-color", "--no-color=true":
			app.Options.NoColor = true
		}
	}
}

func isCLIError(err error) bool {
	if err == nil {
		return false
	}
	var ce *CLIError
	if ok := errorsAsCLI(err, &ce); ok {
		return true
	}
	return false
}

func errorsAsCLI(err error, target **CLIError) bool {
	for err != nil {
		if ce, ok := err.(*CLIError); ok {
			*target = ce
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func isFlagOrArgError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	for _, pat := range []string{
		"unknown flag:",
		"unknown shorthand flag:",
		"flag needs an argument:",
		"invalid argument",
		"accepts ",
		"requires at least",
		"requires at most",
		"unknown command ",
		"required flag(s)",
	} {
		if strings.Contains(msg, pat) {
			return true
		}
	}
	return false
}
