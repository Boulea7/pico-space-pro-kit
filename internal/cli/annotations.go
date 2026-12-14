package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

const (
	AnnotationAccess          = "spacepro.access"           // "read" | "write"
	AnnotationMutating        = "spacepro.mutating"         // "true" | "false"
	AnnotationRequiresConfirm = "spacepro.requires_confirm" // "true" | "false"
	AnnotationMCP             = "spacepro.mcp"              // "true" | "false"
	AnnotationSafetyTier      = "spacepro.safety_tier"      // "safe" | "modify" | "high_risk"
	AnnotationGroup           = "spacepro.group"            // "true" for parent command groups
	// AnnotationMCPTimeout overrides the MCP per-call timeout for one tool, in seconds (e.g. "300").
	AnnotationMCPTimeout = "spacepro.mcp_timeout"
)

func ensureAnnotations(cmd *cobra.Command) {
	if cmd.Annotations == nil {
		cmd.Annotations = make(map[string]string)
	}
}

// AnnotateReadOnly marks a command as read-only and safe for MCP default --readonly mode.
func AnnotateReadOnly(cmd *cobra.Command) {
	ensureAnnotations(cmd)
	cmd.Annotations[AnnotationAccess] = "read"
	cmd.Annotations[AnnotationMutating] = "false"
	cmd.Annotations[AnnotationRequiresConfirm] = "false"
	cmd.Annotations[AnnotationSafetyTier] = "safe"
	if _, ok := cmd.Annotations[AnnotationMCP]; !ok {
		cmd.Annotations[AnnotationMCP] = "true"
	}
}

// AnnotateMutating marks a command as mutating and optionally requiring --confirm/--yes.
func AnnotateMutating(cmd *cobra.Command, requiresConfirm bool) {
	ensureAnnotations(cmd)
	cmd.Annotations[AnnotationAccess] = "write"
	cmd.Annotations[AnnotationMutating] = "true"
	if requiresConfirm {
		cmd.Annotations[AnnotationRequiresConfirm] = "true"
		cmd.Annotations[AnnotationSafetyTier] = "high_risk"
	} else {
		cmd.Annotations[AnnotationRequiresConfirm] = "false"
		cmd.Annotations[AnnotationSafetyTier] = "modify"
	}
	if _, ok := cmd.Annotations[AnnotationMCP]; !ok {
		cmd.Annotations[AnnotationMCP] = "true"
	}
}

// AnnotateNoMCP excludes a command from MCP tool exposure (e.g., interactive shells or mcp serve itself).
func AnnotateNoMCP(cmd *cobra.Command) {
	ensureAnnotations(cmd)
	cmd.Annotations[AnnotationMCP] = "false"
}

func IsMutating(cmd *cobra.Command) bool {
	if cmd == nil || cmd.Annotations == nil {
		return false
	}
	return cmd.Annotations[AnnotationMutating] == "true" || cmd.Annotations[AnnotationAccess] == "write"
}

func RequiresConfirm(cmd *cobra.Command) bool {
	if cmd == nil || cmd.Annotations == nil {
		return false
	}
	return cmd.Annotations[AnnotationRequiresConfirm] == "true"
}

func IsGroup(cmd *cobra.Command) bool {
	if cmd == nil {
		return false
	}
	if cmd.Annotations != nil && cmd.Annotations[AnnotationGroup] == "true" {
		return true
	}
	return cmd.RunE == nil && cmd.Run == nil && cmd.HasAvailableSubCommands()
}

func IsMCPExposed(cmd *cobra.Command) bool {
	if cmd == nil || cmd.Hidden || IsGroup(cmd) || (cmd.RunE == nil && cmd.Run == nil) {
		return false
	}
	if cmd.Annotations != nil && cmd.Annotations[AnnotationMCP] == "false" {
		return false
	}
	return true
}

// CommandName returns the canonical subcommand path without the root binary name (e.g. "wireless bootstrap").
func CommandName(cmd *cobra.Command) string {
	if cmd == nil {
		return ""
	}
	path := strings.TrimSpace(cmd.CommandPath())
	root := cmd.Root()
	if root != nil {
		prefix := root.Name() + " "
		if strings.HasPrefix(path, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(path, prefix))
		}
		if path == root.Name() {
			return root.Name()
		}
	}
	return path
}
