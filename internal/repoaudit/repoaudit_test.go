package repoaudit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// All "secret" samples are obviously fictional and assembled from fragments so
// the repository zero-leak scanner never sees a literal matchable shape.
func fakeSamples() map[string]string {
	return map[string]string{
		"pico_serial":   "PB" + "3110" + "QAFAKE001",
		"rfc1918_ip":    "192." + "168.77.88",
		"rfc1918_10_ip": "10." + "20.30.40",
		"tailscale_ip":  "100." + "99.88.77",
		"token":         "gh" + "p_FakeTokenValue1234567890",
		"ssh_pub":       "ssh-" + "ed25519 " + "AAAA" + "C3NzaC1lZDI1NTE5AAAAIFakeQaTestKey user@fakeqa",
		"personal_path": "/" + "Users/" + "fakeqa" + "/projects/demo/notes.txt",
		"email":         "qa-fake@" + "example.invalid",
		"phone":         "1" + "39" + "00000000",
		"ipv6_ula":      "fd" + "00:abcd:1234:5678::1",
		"wifi":          "wifi_password = \"" + "FictionalWifiPass" + "99\"",
		"pem_begin":     "-----" + "BEGIN OPENSSH " + "PRIVATE " + "KEY" + "-----",
		"pem_body":      "FAKEKEYBODYLINE0123456789",
		"pem_end":       "-----" + "END OPENSSH " + "PRIVATE " + "KEY" + "-----",
	}
}

func TestDefaultRulesDetectEveryFamily(t *testing.T) {
	s := fakeSamples()
	cases := []struct {
		name   string
		line   string
		ruleID string
	}{
		{"serial", "serial=" + s["pico_serial"], "pico_serial"},
		{"rfc1918", "lan=" + s["rfc1918_ip"], "rfc1918_ip"},
		{"rfc1918-10", "lan=" + s["rfc1918_10_ip"], "rfc1918_ip"},
		{"cgNAT", "ts=" + s["tailscale_ip"], "tailscale_cgnat_ip"},
		{"token", "tok=" + s["token"], "token_prefix"},
		{"ssh pubkey", s["ssh_pub"], "ssh_public_key"},
		{"home path", "path=" + s["personal_path"], "personal_path"},
		{"email", "mail=" + s["email"], "email_address"},
		{"phone", "tel=" + s["phone"], "phone_cn_mobile"},
		{"ipv6", "addr=" + s["ipv6_ula"], "ipv6_private"},
		{"wifi", s["wifi"], "wifi_credential"},
		{"pem marker", s["pem_begin"], "private_key_marker"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hits, scanned, err := ScanReader("fixture.txt", strings.NewReader(tc.line+"\n"), DefaultRules())
			if err != nil || !scanned {
				t.Fatalf("scan failed: hits=%v scanned=%v err=%v", hits, scanned, err)
			}
			found := false
			for _, h := range hits {
				if h.RuleID == tc.ruleID {
					found = true
					if h.Line != 1 {
						t.Fatalf("expected line 1, got %d", h.Line)
					}
					if strings.Contains(h.RedactedSnippet, tc.line) {
						t.Fatalf("snippet must be redacted: %q", h.RedactedSnippet)
					}
				}
			}
			if !found {
				ids := []string{}
				for _, h := range hits {
					ids = append(ids, h.RuleID)
				}
				t.Fatalf("expected rule %s to fire for %q, got %v", tc.ruleID, tc.line, ids)
			}
		})
	}
}

func TestCleanLineHasNoHits(t *testing.T) {
	clean := "this is a normal source line with version 1.24 and port 2222\n" +
		"func main() { fmt.Println(\"hello\") }\n"
	hits, _, err := ScanReader("clean.go", strings.NewReader(clean), DefaultRules())
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("expected no hits on clean content, got %+v", hits)
	}
}

func TestRedactLineAndTextMasksSecrets(t *testing.T) {
	s := fakeSamples()
	line := strings.Join([]string{
		s["pico_serial"], s["rfc1918_ip"], s["tailscale_ip"], s["token"],
		s["email"], s["phone"], s["personal_path"], s["wifi"],
	}, " | ")
	masked := RedactLine(line)
	for _, secret := range []string{
		s["pico_serial"], s["rfc1918_ip"], s["tailscale_ip"], s["token"],
		s["email"], s["phone"], s["personal_path"], "FictionalWifiPass99",
	} {
		if strings.Contains(masked, secret) {
			t.Fatalf("RedactLine leaked %q in %q", secret, masked)
		}
	}
	for _, marker := range []string{"<REDACTED_SERIAL>", "<REDACTED_LAN_IP>", "<REDACTED_TAILSCALE_IP>",
		"<REDACTED_TOKEN>", "<REDACTED_EMAIL>", "<REDACTED_PHONE>", "<REDACTED_LOCAL_PATH>",
		"<REDACTED_WIFI_SECRET>"} {
		if !strings.Contains(masked, marker) {
			t.Fatalf("expected marker %s in %q", marker, masked)
		}
	}

	doc := strings.Join([]string{s["pem_begin"], s["pem_body"], s["pem_end"], s["ssh_pub"]}, "\n")
	full := RedactText(doc)
	if strings.Contains(full, s["pem_body"]) || strings.Contains(full, "FAKEQaTestKey") {
		t.Fatalf("RedactText leaked key material: %s", full)
	}
	if !strings.Contains(full, "<REDACTED_PRIVATE_KEY>") || !strings.Contains(full, "<REDACTED_SSH_PUBKEY>") {
		t.Fatalf("expected key markers in %s", full)
	}
}

func TestStreamRedactCollapsesPEMBlock(t *testing.T) {
	s := fakeSamples()
	input := strings.Join([]string{
		"prefix " + s["pico_serial"],
		s["pem_begin"],
		s["pem_body"],
		"another body line",
		s["pem_end"],
		"after key " + s["rfc1918_ip"],
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := StreamRedact(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, leaked := range []string{s["pico_serial"], s["pem_body"], "another body line", s["rfc1918_ip"]} {
		if strings.Contains(got, leaked) {
			t.Fatalf("stream output leaked %q:\n%s", leaked, got)
		}
	}
	if strings.Count(got, "<REDACTED_PRIVATE_KEY>") != 1 {
		t.Fatalf("PEM block should collapse to exactly one marker, got:\n%s", got)
	}
	if !strings.Contains(got, "<REDACTED_SERIAL>") || !strings.Contains(got, "<REDACTED_LAN_IP>") {
		t.Fatalf("expected line markers in stream output:\n%s", got)
	}
}

// pemMarkerSamples assembles every accepted BEGIN/END type prefix from
// fragments so this test source never contains a literal scanner-matchable
// key marker.
func pemMarkerSamples() map[string]struct {
	begin string
	end   string
} {
	begin := func(prefix string) string {
		return "-----" + "BEGIN " + prefix + "PRIVATE " + "KEY" + "-----"
	}
	end := func(prefix string) string {
		return "-----" + "END " + prefix + "PRIVATE " + "KEY" + "-----"
	}
	return map[string]struct {
		begin string
		end   string
	}{
		"bare":      {begin(""), end("")},
		"rsa":       {begin("RSA "), end("RSA ")},
		"openssh":   {begin("OPENSSH "), end("OPENSSH ")},
		"ec":        {begin("EC "), end("EC ")},
		"dsa":       {begin("DSA "), end("DSA ")},
		"encrypted": {begin("ENCRYPTED "), end("ENCRYPTED ")},
	}
}

func TestPrivateKeyMarkerMatchesAllPEMTypePrefixes(t *testing.T) {
	for name, m := range pemMarkerSamples() {
		t.Run(name, func(t *testing.T) {
			hits, scanned, err := ScanReader("key.pem", strings.NewReader(m.begin+"\n"), DefaultRules())
			if err != nil || !scanned {
				t.Fatalf("scan failed: hits=%v scanned=%v err=%v", hits, scanned, err)
			}
			found := false
			for _, h := range hits {
				if h.RuleID == "private_key_marker" {
					found = true
				}
			}
			if !found {
				t.Fatalf("expected private_key_marker for %q, got %+v", m.begin, hits)
			}
		})
	}
}

func TestPEMEncryptedBlockRedactionPaths(t *testing.T) {
	body := "MIIEoQIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQFAKE"
	for name, m := range pemMarkerSamples() {
		t.Run("stream-"+name, func(t *testing.T) {
			input := m.begin + "\n" + body + "\n" + m.end + "\n"
			var out bytes.Buffer
			if err := StreamRedact(strings.NewReader(input), &out); err != nil {
				t.Fatal(err)
			}
			got := out.String()
			if strings.Contains(got, body) || strings.Contains(got, m.begin) || strings.Contains(got, m.end) {
				t.Fatalf("stream leaked PEM block for %s:\n%s", name, got)
			}
			if strings.Count(got, "<REDACTED_PRIVATE_KEY>") != 1 {
				t.Fatalf("stream must emit exactly one marker for %s:\n%s", name, got)
			}
		})
		t.Run("text-complete-"+name, func(t *testing.T) {
			input := m.begin + "\n" + body + "\n" + m.end + "\n"
			got := RedactText(input)
			if strings.Contains(got, body) || strings.Contains(got, m.begin) || strings.Contains(got, m.end) {
				t.Fatalf("RedactText leaked PEM block for %s:\n%s", name, got)
			}
			if strings.Count(got, "<REDACTED_PRIVATE_KEY>") != 1 {
				t.Fatalf("RedactText must collapse complete block to one marker for %s:\n%s", name, got)
			}
		})
		t.Run("text-truncated-"+name, func(t *testing.T) {
			// No END marker: the whole-document collapse must still suppress to EOF.
			input := m.begin + "\n" + body + "\n"
			got := RedactText(input)
			if strings.Contains(got, body) || strings.Contains(got, m.begin) {
				t.Fatalf("RedactText leaked truncated PEM block for %s:\n%s", name, got)
			}
			if strings.Count(got, "<REDACTED_PRIVATE_KEY>") != 1 {
				t.Fatalf("RedactText must collapse truncated block to one marker for %s:\n%s", name, got)
			}
		})
	}
}

func TestScanDirSkipsGeneratedDirsAndBinariesAndAppliesAllowlist(t *testing.T) {
	s := fakeSamples()
	root := t.TempDir()

	mustWrite(t, filepath.Join(root, "src", "secret.txt"), "serial="+s["pico_serial"]+"\ntok="+s["token"]+"\n")
	mustWrite(t, filepath.Join(root, "src", "clean.txt"), "all good\n")
	mustWrite(t, filepath.Join(root, "node_modules", "pkg", "index.js"), "serial="+s["pico_serial"]+"\n")
	mustWrite(t, filepath.Join(root, "build", "out.txt"), "serial="+s["pico_serial"]+"\n")
	mustWrite(t, filepath.Join(root, ".git", "config"), "serial="+s["pico_serial"]+"\n")
	// Binary file with a NUL byte plus a serial-shaped string: must be skipped.
	binPath := filepath.Join(root, "assets", "blob.bin")
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binPath, []byte{0x00, 0x01, 's', 'e', 'r', 'i', 'a', 'l', '=', s["pico_serial"][0]}, 0o644); err != nil {
		t.Fatal(err)
	}
	// Worktree-style .git pointer file must be skipped too.
	mustWrite(t, filepath.Join(root, "worktree-git-pointer"), "gitdir: /some/where/.git/worktrees/x\n")
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: /main/.git/worktrees/x\n"), 0o644); err == nil {
		// In a real checkout .git is a directory; creating a file at that path
		// fails because the directory already exists. Ignore either outcome.
	}

	report, err := ScanDir(root, Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if report.Summary.Total != 2 {
		t.Fatalf("expected exactly 2 hits in src/secret.txt, got %d: %+v", report.Summary.Total, report.Hits)
	}
	for _, h := range report.Hits {
		if h.File != filepath.ToSlash("src/secret.txt") {
			t.Fatalf("unexpected hit file %q", h.File)
		}
		if strings.Contains(h.RedactedSnippet, s["pico_serial"]) || strings.Contains(h.RedactedSnippet, s["token"]) {
			t.Fatalf("snippet leaked raw secret: %+v", h)
		}
	}
	if report.ScannedFiles < 2 {
		t.Fatalf("expected at least src files scanned, got %d", report.ScannedFiles)
	}
	if report.SkippedFiles < 1 {
		t.Fatalf("expected binary skip counted, got skipped=%d", report.SkippedFiles)
	}

	// Allowlist the secret file by glob -> zero findings.
	allowPath := filepath.Join(root, "allow.txt")
	mustWrite(t, allowPath, "src/secret.txt\n# comment\n\n")
	patterns, err := LoadAllowlist(allowPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(patterns) != 1 || patterns[0] != "src/secret.txt" {
		t.Fatalf("unexpected patterns: %v", patterns)
	}
	allowed, err := ScanDir(root, Options{Root: root, Allowlist: patterns})
	if err != nil {
		t.Fatal(err)
	}
	if allowed.Summary.Total != 0 {
		t.Fatalf("allowlist should suppress all hits, got %+v", allowed.Hits)
	}
}

func TestLoadAllowlistMissingFile(t *testing.T) {
	if _, err := LoadAllowlist(filepath.Join(t.TempDir(), "nope.txt")); err == nil {
		t.Fatal("expected error for missing allowlist")
	}
	p, err := LoadAllowlist("")
	if err != nil || p != nil {
		t.Fatalf("empty allowlist should return nil, got %v %v", p, err)
	}
}

func TestAllowlistedMatching(t *testing.T) {
	patterns := []string{"internal/repo/*_test.go", "scripts/zero-leak-audit.sh", "*.md"}
	cases := map[string]bool{
		"internal/repo/audit_test.go":     true, // slash glob matches rel path
		"internal/repo/audit.go":          false,
		"scripts/zero-leak-audit.sh":      true,
		"README.md":                       true, // bare glob matches base name at root
		"docs/WIRELESS_AND_NETWORKING.md": true, // bare glob also matches any base name
	}
	for rel, want := range cases {
		if got := Allowlisted(rel, patterns); got != want {
			t.Fatalf("Allowlisted(%q)=%v want %v", rel, got, want)
		}
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
