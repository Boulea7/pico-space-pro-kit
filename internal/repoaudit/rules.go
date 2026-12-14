// Package repoaudit implements the zero-leak repository gate shared by
// `spacepro repo audit` and `spacepro redact`.
//
// Rule patterns are assembled from concatenated fragments on purpose: this
// package's own source is scanned by scripts/zero-leak-audit.sh, so no rule
// definition may contain a literal matchable secret shape (the same convention
// as internal/cli/redact.go).
package repoaudit

import (
	"regexp"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Severity classifies a finding for summaries and human output.
type Severity string

const (
	SeverityHigh   Severity = "high"
	SeverityMedium Severity = "medium"
	SeverityLow    Severity = "low"
)

// Rule is a line-oriented leak detection rule with a redaction mask.
// Every rule id is stable and appears in audit output as `hits[].rule`.
type Rule struct {
	ID          string
	Severity    Severity
	Description string
	Re          *regexp.Regexp
	Mask        string
}

// Fragment pieces kept split so the rule source never contains a literal
// serial/key marker that the repository's own zero-leak scanner would match.
// The PEM boundary patterns are shared with the streaming redactor in stream.go.
var (
	serialPrefix = "PB" + "3110"
)

// DefaultRules returns the canonical extended rule set. The core secret
// patterns are the same compiled rules used by cli.RedactString (Envelope
// redaction), extended with PII / local-path / Wi-Fi-credential rules that
// scripts/zero-leak-audit.sh only partially covers.
func DefaultRules() []Rule {
	return defaultRules
}

var defaultRules = buildDefaultRules()

func buildDefaultRules() []Rule {
	rules := make([]Rule, 0, len(cli.DefaultRedactionRules())+6)

	// Line marker for private key material: flags the BEGIN line even when a
	// block is truncated; the streaming/whole-document redactors additionally
	// drop whole blocks. The compiled boundary regex is shared with StreamRedact.
	rules = append(rules, Rule{
		ID:          "private_key_marker",
		Severity:    SeverityHigh,
		Description: "PEM private key block marker",
		Re:          streamPEMBegin,
		Mask:        "<REDACTED_PRIVATE_KEY>",
	})

	// Reuse the exact cli redaction patterns for the shared core set. The
	// multi-line whole-block PEM rule is handled by private_key_marker here and
	// by cli.RedactString for whole-text redaction.
	for _, cr := range cli.DefaultRedactionRules() {
		if cr.ID == "private_key_block" {
			continue
		}
		meta, ok := ruleMetadata[cr.ID]
		if !ok {
			meta = ruleMeta{severity: SeverityHigh, description: cr.ID}
		}
		rules = append(rules, Rule{
			ID:          cr.ID,
			Severity:    meta.severity,
			Description: meta.description,
			Re:          cr.Re,
			Mask:        cr.Replacement,
		})
	}

	rules = append(rules, extendedRuleList...)
	return rules
}

type ruleMeta struct {
	severity    Severity
	description string
}

var ruleMetadata = map[string]ruleMeta{
	"ssh_public_key":     {SeverityHigh, "SSH public key material"},
	"pico_serial":        {SeverityHigh, "PICO Space Pro device serial"},
	"bearer_token":       {SeverityHigh, "HTTP Authorization Bearer scheme header"},
	"token_prefix":       {SeverityHigh, "API token with known prefix"},
	"internal_url":       {SeverityHigh, "Internal corporate URL"},
	"tailscale_cgnat_ip": {SeverityHigh, "Tailscale CGNAT IPv4 /10 range"},
	"rfc1918_ip":         {SeverityHigh, "RFC1918 private IPv4 address"},
}

// extendedRuleList adds the repository-specific patterns from the audit spec:
// IPv6 private ranges, /Users home paths, email addresses, CN mobile numbers,
// and Wi-Fi credential assignments.
var extendedRuleList = []Rule{
	{
		ID:          "ipv6_private",
		Severity:    SeverityMedium,
		Description: "IPv6 ULA (fc00::/7) or link-local (fe80::) address",
		Re: regexp.MustCompile(
			`\b(?:[Ff][CcDd][0-9A-Fa-f]{0,2}|[Ff][Ee]80):(?:[0-9A-Fa-f]{1,4}:){1,4}[0-9A-Fa-f]{1,4}\b` +
				`|\b(?:[Ff][CcDd][0-9A-Fa-f]{0,2}|[Ff][Ee]80)::[0-9A-Fa-f:]{1,}\b`,
		),
		Mask: "<REDACTED_IPV6>",
	},
	{
		ID:          "personal_path",
		Severity:    SeverityMedium,
		Description: "Absolute local home path (/Users/<name>/...)",
		Re:          regexp.MustCompile("/" + "Users/" + `[A-Za-z0-9._-]+(?:/[^\s"'<>|]*)?`),
		Mask:        "<REDACTED_LOCAL_PATH>",
	},
	{
		ID:          "email_address",
		Severity:    SeverityMedium,
		Description: "Email address",
		Re:          regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`),
		Mask:        "<REDACTED_EMAIL>",
	},
	{
		ID:          "phone_cn_mobile",
		Severity:    SeverityMedium,
		Description: "Chinese mainland mobile number (1[3-9]xxxxxxxxx)",
		Re:          regexp.MustCompile(`\b1[3-9][0-9]{9}\b`),
		Mask:        "<REDACTED_PHONE>",
	},
	{
		ID:          "wifi_credential",
		Severity:    SeverityHigh,
		Description: "Hardcoded Wi-Fi password / PSK assignment",
		Re: regexp.MustCompile(
			`(?i)(psk|passphrase|password|pwd|wpa[_-]?psk|wifi[_-]?password)` +
				`(\s*[=:]\s*["']?)[^\s"',;}{]{6,}`,
		),
		Mask: "${1}${2}<REDACTED_WIFI_SECRET>",
	},
}

// RedactLine applies every line rule to a single physical line. It is used to
// build redacted snippets so audit output never echoes the raw match.
func RedactLine(line string) string {
	out := line
	for _, r := range defaultRules {
		out = r.Re.ReplaceAllString(out, r.Mask)
	}
	return out
}

// RedactText redacts a whole input document: PEM private-key blocks are
// collapsed first (including truncated blocks without an END marker, which the
// cli multi-line rule would leave untouched), then the shared cli rules, then
// the line-oriented extensions.
func RedactText(text string) string {
	out := pemBlockWholeRe.ReplaceAllString(text, "<REDACTED_PRIVATE_KEY>")
	out = cli.RedactString(out)
	for _, r := range extendedRuleList {
		out = r.Re.ReplaceAllString(out, r.Mask)
	}
	return out
}
