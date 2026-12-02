package cli

import (
	"errors"
	"fmt"
)

// Deterministic exit codes for spacepro CLI (0..6).
const (
	ExitOK            = 0 // Success
	ExitRuntime       = 1 // General runtime or execution failure
	ExitValidation    = 2 // Invalid flags, arguments, or input validation error
	ExitOffline       = 3 // Device offline, ADB/network unreachable, or required tool missing
	ExitAuthOrConfirm = 4 // Authentication, user permission, or explicit --confirm/--yes required
	ExitConflict      = 5 // Mutual-exclusion conflict (e.g. PDC vs PICO Connect, dual VPN, OBS lock)
	ExitLockedRetail  = 6 // Restricted on locked retail firmware (ro.boot.flash.locked=1 / ro.debuggable=0)
)

// Error categories aligned with exit codes.
const (
	CategoryRuntime      = "runtime"
	CategoryValidation   = "validation"
	CategoryOffline      = "offline"
	CategoryAuthConfirm  = "auth_or_confirm"
	CategoryConflict     = "conflict"
	CategoryLockedRetail = "locked_retail"
)

// ErrorDetail is the structured machine-readable error payload in Envelope.
type ErrorDetail struct {
	Code               string   `json:"code"`
	Category           string   `json:"category"`
	Message            string   `json:"message"`
	Retryable          bool     `json:"retryable"`
	RequiresUserAction bool     `json:"requires_user_action"`
	Remediation        string   `json:"remediation,omitempty"`
	NextCommands       []string `json:"next_commands,omitempty"`
}

// CLIError is a typed error carrying a deterministic exit code and ErrorDetail.
type CLIError struct {
	ExitCode int
	Detail   ErrorDetail
	Cause    error
}

func (e *CLIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Detail.Message != "" {
		return e.Detail.Message
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return e.Detail.Code
}

func (e *CLIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func (e *CLIError) WithRemediation(r string) *CLIError {
	e.Detail.Remediation = r
	return e
}

func (e *CLIError) WithNextCommands(cmds ...string) *CLIError {
	e.Detail.NextCommands = append(e.Detail.NextCommands, cmds...)
	return e
}

func (e *CLIError) WithRetryable(v bool) *CLIError {
	e.Detail.Retryable = v
	return e
}

func (e *CLIError) WithRequiresUserAction(v bool) *CLIError {
	e.Detail.RequiresUserAction = v
	return e
}

func (e *CLIError) WithCause(err error) *CLIError {
	e.Cause = err
	return e
}

// CategoryForExitCode maps an exit code to its canonical error category.
func CategoryForExitCode(exitCode int) string {
	switch exitCode {
	case ExitValidation:
		return CategoryValidation
	case ExitOffline:
		return CategoryOffline
	case ExitAuthOrConfirm:
		return CategoryAuthConfirm
	case ExitConflict:
		return CategoryConflict
	case ExitLockedRetail:
		return CategoryLockedRetail
	default:
		return CategoryRuntime
	}
}

// NewError creates a CLIError with the given exit code, machine code, and message.
func NewError(exitCode int, code, message string) *CLIError {
	return &CLIError{
		ExitCode: exitCode,
		Detail: ErrorDetail{
			Code:     code,
			Category: CategoryForExitCode(exitCode),
			Message:  message,
		},
	}
}

func RuntimeError(code, message string, cause error) *CLIError {
	e := NewError(ExitRuntime, code, message)
	e.Cause = cause
	return e
}

func ValidationError(code, message string) *CLIError {
	return NewError(ExitValidation, code, message)
}

func OfflineError(code, message string) *CLIError {
	e := NewError(ExitOffline, code, message)
	e.Detail.Retryable = true
	e.Detail.RequiresUserAction = true
	return e
}

func ConfirmRequiredError(code, message string, nextCmds ...string) *CLIError {
	e := NewError(ExitAuthOrConfirm, code, message)
	e.Detail.RequiresUserAction = true
	e.Detail.Remediation = "Re-run with --confirm (or --yes) after reviewing the dry-run plan."
	e.Detail.NextCommands = nextCmds
	return e
}

func AuthError(code, message, remediation string, nextCmds ...string) *CLIError {
	e := NewError(ExitAuthOrConfirm, code, message)
	e.Detail.RequiresUserAction = true
	e.Detail.Remediation = remediation
	e.Detail.NextCommands = nextCmds
	return e
}

func ConflictError(code, message, remediation string, nextCmds ...string) *CLIError {
	e := NewError(ExitConflict, code, message)
	e.Detail.RequiresUserAction = true
	e.Detail.Remediation = remediation
	e.Detail.NextCommands = nextCmds
	return e
}

func LockedRetailError(code, message, remediation string, nextCmds ...string) *CLIError {
	e := NewError(ExitLockedRetail, code, message)
	e.Detail.Retryable = false
	e.Detail.RequiresUserAction = false
	e.Detail.Remediation = remediation
	e.Detail.NextCommands = nextCmds
	return e
}

// AsCLIError unwraps err into a *CLIError, or wraps unknown errors as ExitRuntime.
func AsCLIError(err error) *CLIError {
	if err == nil {
		return nil
	}
	var ce *CLIError
	if errors.As(err, &ce) {
		if ce.Detail.Category == "" {
			ce.Detail.Category = CategoryForExitCode(ce.ExitCode)
		}
		return ce
	}
	return &CLIError{
		ExitCode: ExitRuntime,
		Detail: ErrorDetail{
			Code:     "RUNTIME_ERROR",
			Category: CategoryRuntime,
			Message:  fmt.Sprintf("%v", err),
		},
		Cause: err,
	}
}

// ExitCodeOf returns the deterministic exit code for err (0 if nil).
func ExitCodeOf(err error) int {
	if err == nil {
		return ExitOK
	}
	return AsCLIError(err).ExitCode
}
