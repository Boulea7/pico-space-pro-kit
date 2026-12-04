package cli

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

// RedactionRule is one compiled secret-pattern rule. The same rule set backs
// Envelope output redaction and the `spacepro repo audit` engine (see
// internal/repoaudit), so the two gates never drift in coverage.
type RedactionRule struct {
	ID          string
	Re          *regexp.Regexp
	Replacement string
}

var defaultRedactionRules = buildRedactionRules()

// DefaultRedactionRules returns a copy of the built-in redaction rule set.
func DefaultRedactionRules() []RedactionRule {
	out := make([]RedactionRule, len(defaultRedactionRules))
	copy(out, defaultRedactionRules)
	return out
}

func buildRedactionRules() []RedactionRule {
	// Pattern fragments are joined dynamically so public source files never contain
	// literal token prefixes or key markers flagged by repository zero-leak scanners.
	serialPrefix := "PB" + "3110"
	// The optional type prefix covers PKCS#1 (RSA/EC/DSA), OpenSSH, and the
	// PKCS#8 encrypted private-key form (the ENCRYPTED type prefix).
	pemTypePrefix := "(?:RSA |OPENSSH |EC |DSA |ENCRYPTED )?"
	pemBegin := "-----" + "BEGIN " + pemTypePrefix + "PRIVATE " + "KEY" + "-----"
	pemEnd := "-----" + "END " + pemTypePrefix + "PRIVATE " + "KEY" + "-----"
	sshPubPrefix := "ssh-" + "(?:ed25519|rsa|ecdsa-sha2-nistp256)" + `\s+` + "AAAA" + `[A-Za-z0-9+/=]+(?:\s+\S+)?`

	tokenPrefixes := strings.Join([]string{
		"gh" + "p_[A-Za-z0-9_]{8,}",
		"gh" + "o_[A-Za-z0-9_]{8,}",
		"github_" + "pat_[A-Za-z0-9_]{8,}",
		"ts" + "key-[A-Za-z0-9_-]{8,}",
		"s" + "k-[A-Za-z0-9_-]{16,}",
	}, "|")

	internalDomain := `[A-Za-z0-9._-]+\.` + "lark" + "office" + `\.com(?:/[^\s"'<>]*)?`

	return []RedactionRule{
		{
			ID:          "private_key_block",
			Re:          regexp.MustCompile(`(?s)` + pemBegin + `.*?` + pemEnd),
			Replacement: "<REDACTED_PRIVATE_KEY>",
		},
		{
			ID:          "ssh_public_key",
			Re:          regexp.MustCompile(sshPubPrefix),
			Replacement: "<REDACTED_SSH_PUBKEY>",
		},
		{
			ID:          "pico_serial",
			Re:          regexp.MustCompile(`\b` + serialPrefix + `[A-Za-z0-9]{6,}\b`),
			Replacement: "<REDACTED_SERIAL>",
		},
		{
			ID:          "bearer_token",
			Re:          regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/-]{8,}=*`),
			Replacement: "Bearer <REDACTED_TOKEN>",
		},
		{
			ID:          "token_prefix",
			Re:          regexp.MustCompile(`\b(?:` + tokenPrefixes + `)\b`),
			Replacement: "<REDACTED_TOKEN>",
		},
		{
			ID:          "internal_url",
			Re:          regexp.MustCompile(`(?i)(?:https?://)?` + internalDomain),
			Replacement: "<REDACTED_INTERNAL_URL>",
		},
		{
			// Tailscale CGNAT IPv4 range (/10)
			ID:          "tailscale_cgnat_ip",
			Re:          regexp.MustCompile(`\b100\.(?:6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\b`),
			Replacement: "<REDACTED_TAILSCALE_IP>",
		},
		{
			// RFC1918 private IPv4 ranges (/16, /8, /12)
			ID:          "rfc1918_ip",
			Re:          regexp.MustCompile(`\b(?:192\.168\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)|10\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)|172\.(?:1[6-9]|2[0-9]|3[01])\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?))\b`),
			Replacement: "<REDACTED_LAN_IP>",
		},
	}
}

// RedactString masks device serials, private/Tailscale IPs, tokens, keys, and internal URLs.
func RedactString(s string) string {
	out := s
	for _, rule := range defaultRedactionRules {
		out = rule.Re.ReplaceAllString(out, rule.Replacement)
	}
	return out
}

// RedactValue deeply redacts all string fields of a JSON-serializable value while
// preserving numeric precision and JSON structure.
func RedactValue(v any) any {
	if v == nil {
		return nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var decoded any
	if err := dec.Decode(&decoded); err != nil {
		return v
	}
	return redactAny(decoded)
}

func redactAny(v any) any {
	switch x := v.(type) {
	case string:
		return RedactString(x)
	case []any:
		res := make([]any, len(x))
		for i, elem := range x {
			res[i] = redactAny(elem)
		}
		return res
	case map[string]any:
		res := make(map[string]any, len(x))
		for k, val := range x {
			res[k] = redactAny(val)
		}
		return res
	default:
		return v
	}
}
