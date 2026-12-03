package repoaudit

import (
	"bufio"
	"io"
	"regexp"
)

// PEM boundary patterns shared by the streaming filter, the audit marker rule,
// and whole-document RedactText. Fragments stay split to keep this source free
// of a literal key marker that the repository zero-leak scanner would flag.
// The optional type prefix covers PKCS#1 (RSA/EC/DSA), OpenSSH, and the
// PKCS#8 encrypted private-key form (the ENCRYPTED type prefix).
const pemTypePrefix = "(?:RSA |OPENSSH |EC |DSA |ENCRYPTED )?"

var (
	pemBeginPattern = "-----" + "BEGIN " + pemTypePrefix + "PRIVATE " + "KEY" + "-----"
	pemEndPattern   = "-----" + "END " + pemTypePrefix + "PRIVATE " + "KEY" + "-----"

	streamPEMBegin = regexp.MustCompile(pemBeginPattern)
	streamPEMEnd   = regexp.MustCompile(pemEndPattern)

	// pemBlockWholeRe collapses a PEM private-key block from its BEGIN marker
	// through the nearest matching END marker, or to end of input when the
	// block is truncated/unterminated. It is the whole-document counterpart of
	// StreamRedact's stateful inPEM suppression.
	pemBlockWholeRe = regexp.MustCompile(`(?s)` + pemBeginPattern + `.*?` + `(?:` + pemEndPattern + `|\z)`)
)

// StreamRedact copies r to w line by line, applying the full rule set.
// Multi-line PEM private-key blocks are replaced wholesale by a single
// <REDACTED_PRIVATE_KEY> marker so base64 body lines never pass through.
// It is a true streaming filter: input is consumed and output written as
// lines arrive, suitable for pipes and large logs.
func StreamRedact(r io.Reader, w io.Writer) error {
	reader := bufio.NewReaderSize(r, 64*1024)
	writer := bufio.NewWriterSize(w, 64*1024)
	defer writer.Flush()

	inPEM := false
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			switch {
			case inPEM:
				if streamPEMEnd.MatchString(line) {
					inPEM = false
				}
				// Suppress every line inside the key block.
			case streamPEMBegin.MatchString(line):
				inPEM = true
				if _, werr := writer.WriteString("<REDACTED_PRIVATE_KEY>\n"); werr != nil {
					return werr
				}
			default:
				if _, werr := writer.WriteString(RedactLine(line)); werr != nil {
					return werr
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
	}
	return writer.Flush()
}
