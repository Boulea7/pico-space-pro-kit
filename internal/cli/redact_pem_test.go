package cli

import (
	"strings"
	"testing"
)

// TestRedactStringEncryptedPEMBlock verifies the shared cli block rule accepts
// the ENCRYPTED type prefix (PKCS#8 encrypted private keys) in addition to
// RSA/OPENSSH/EC/DSA and the bare PRIVATE KEY form. Samples are assembled from
// fragments so this source never contains a literal matchable marker.
func TestRedactStringEncryptedPEMBlock(t *testing.T) {
	begin := "-----" + "BEGIN ENCRYPTED " + "PRIVATE " + "KEY" + "-----"
	end := "-----" + "END ENCRYPTED " + "PRIVATE " + "KEY" + "-----"
	body := "MIIEoQIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQFAKEBODY"
	doc := begin + "\n" + body + "\n" + end + "\n"

	got := RedactString(doc)
	if strings.Contains(got, body) || strings.Contains(got, begin) || strings.Contains(got, end) {
		t.Fatalf("ENCRYPTED PEM block must be fully redacted:\n%s", got)
	}
	if strings.Count(got, "<REDACTED_PRIVATE_KEY>") != 1 {
		t.Fatalf("expected exactly one block marker, got:\n%s", got)
	}

	// The bare PKCS#8 form and the legacy prefixed forms still collapse.
	for _, prefix := range []string{"", "RSA ", "OPENSSH ", "EC ", "DSA "} {
		b := "-----" + "BEGIN " + prefix + "PRIVATE " + "KEY" + "-----"
		e := "-----" + "END " + prefix + "PRIVATE " + "KEY" + "-----"
		out := RedactString(b + "\nFAKEBODY\n" + e + "\n")
		if strings.Contains(out, "FAKEBODY") || !strings.Contains(out, "<REDACTED_PRIVATE_KEY>") {
			t.Fatalf("prefix %q block not redacted: %s", prefix, out)
		}
	}
}
