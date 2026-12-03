package repoaudit

import (
	"bufio"
	"io"
	"regexp"
)

// pemBeginRe / pemEndRe detect PEM block boundaries for the streaming filter.
// Fragments stay split to keep this source free of literal key markers.
var (
	streamPEMBegin = regexp.MustCompile("-----" + "BEGIN " + "(?:RSA |OPENSSH |EC |DSA )?" + "PRIVATE " + "KEY" + "-----")
	streamPEMEnd   = regexp.MustCompile("-----" + "END " + "(?:RSA |OPENSSH |EC |DSA )?" + "PRIVATE " + "KEY" + "-----")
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
