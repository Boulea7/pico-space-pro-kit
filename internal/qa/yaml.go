package qa

import (
	"fmt"
	"strconv"
	"strings"
)

// yamlLine is one logical source line after comment stripping.
type yamlLine struct {
	indent int    // leading spaces
	raw    string // comment-stripped line without trailing CR
	text   string // trimmed content
	no     int    // 1-based source line number
}

// parseYAML parses the small YAML subset used by gallery manifests:
//   - nested maps via indentation (`key: value` / `key:`)
//   - sequences via `- item` and `- key: value` map items
//   - plain, single-quoted and double-quoted scalars
//   - `|` / `>` block scalars (with optional chomping indicators)
//   - full-line and trailing `#` comments outside quotes
//
// It returns map[string]any / []any / string values so the caller can
// JSON-round-trip into the typed Manifest. No external YAML dependency.
func parseYAML(data []byte) (any, error) {
	rawLines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	lines := make([]yamlLine, 0, len(rawLines))
	for i, raw := range rawLines {
		stripped := stripYAMLComment(raw)
		trimmedRight := strings.TrimRight(stripped, " \t")
		if strings.TrimSpace(trimmedRight) == "" {
			continue
		}
		indent := 0
		for indent < len(trimmedRight) && trimmedRight[indent] == ' ' {
			indent++
		}
		lines = append(lines, yamlLine{
			indent: indent,
			raw:    trimmedRight,
			text:   strings.TrimSpace(trimmedRight),
			no:     i + 1,
		})
	}
	if len(lines) == 0 {
		return map[string]any{}, nil
	}
	p := &yamlParser{lines: lines}
	node, err := p.parseNode(lines[0].indent)
	if err != nil {
		return nil, err
	}
	if p.pos < len(lines) {
		return nil, fmt.Errorf("yaml: unexpected indentation at line %d: %q", lines[p.pos].no, lines[p.pos].text)
	}
	return node, nil
}

type yamlParser struct {
	lines    []yamlLine
	pos      int
	pushback *yamlLine
}

func (p *yamlParser) peek() *yamlLine {
	if p.pushback != nil {
		return p.pushback
	}
	if p.pos >= len(p.lines) {
		return nil
	}
	return &p.lines[p.pos]
}

func (p *yamlParser) consume() yamlLine {
	if p.pushback != nil {
		l := *p.pushback
		p.pushback = nil
		return l
	}
	l := p.lines[p.pos]
	p.pos++
	return l
}

// parseNode parses a map or sequence whose entries sit at exactly indent.
func (p *yamlParser) parseNode(indent int) (any, error) {
	l := p.peek()
	if l == nil {
		return nil, nil
	}
	if isSequenceItem(l.text) {
		return p.parseSeq(indent)
	}
	return p.parseMap(indent, nil)
}

func (p *yamlParser) parseSeq(indent int) ([]any, error) {
	seq := []any{}
	for {
		l := p.peek()
		if l == nil || l.indent != indent || !isSequenceItem(l.text) {
			break
		}
		item := p.consume()
		rest := strings.TrimSpace(strings.TrimPrefix(item.text, "-"))
		contentCol := item.indent + 1
		// Column of the first non-space character after the dash in the raw line.
		if dashIdx := strings.IndexByte(item.raw, '-'); dashIdx >= 0 {
			contentCol = dashIdx + 1
			for contentCol < len(item.raw) && item.raw[contentCol] == ' ' {
				contentCol++
			}
		}

		switch {
		case rest == "":
			next := p.peek()
			if next != nil && next.indent > indent {
				v, err := p.parseNode(next.indent)
				if err != nil {
					return nil, err
				}
				seq = append(seq, v)
			} else {
				seq = append(seq, nil)
			}
		case isMapEntry(rest):
			// Inline first map key of a sequence item; feed it as a synthetic line.
			p.pushback = &yamlLine{indent: contentCol, raw: strings.Repeat(" ", contentCol) + rest, text: rest, no: item.no}
			m, err := p.parseMap(contentCol, nil)
			if err != nil {
				return nil, err
			}
			seq = append(seq, m)
		default:
			v, err := parseScalar(rest)
			if err != nil {
				return nil, fmt.Errorf("yaml line %d: %w", item.no, err)
			}
			seq = append(seq, v)
		}
	}
	return seq, nil
}

// parseMap parses map entries at mapIndent. first allows a synthetic leading line.
func (p *yamlParser) parseMap(mapIndent int, first *yamlLine) (map[string]any, error) {
	m := map[string]any{}
	cur := first
	for {
		var l yamlLine
		if cur != nil {
			l = *cur
			cur = nil
		} else {
			peek := p.peek()
			if peek == nil {
				break
			}
			if peek.indent < mapIndent {
				break
			}
			if peek.indent > mapIndent {
				return nil, fmt.Errorf("yaml line %d: unexpected indentation", peek.no)
			}
			if isSequenceItem(peek.text) {
				break
			}
			l = p.consume()
		}

		key, val, ok := splitMapEntry(l.text)
		if !ok {
			return nil, fmt.Errorf("yaml line %d: expected 'key: value', got %q", l.no, l.text)
		}
		key = unquoteKey(key)

		if _, style, isBlock := blockScalarMarker(val); isBlock {
			blockVal, err := p.parseBlockScalar(mapIndent, style, l.no)
			if err != nil {
				return nil, err
			}
			m[key] = blockVal
			continue
		}

		if strings.TrimSpace(val) != "" {
			v, err := parseScalar(strings.TrimSpace(val))
			if err != nil {
				return nil, fmt.Errorf("yaml line %d: %w", l.no, err)
			}
			m[key] = v
			continue
		}

		// Empty value: nested block or null. YAML allows a sequence to sit at
		// the same indentation as its parent key (`key:\n- item`).
		next := p.peek()
		if next != nil && (next.indent > mapIndent || (next.indent == mapIndent && isSequenceItem(next.text))) {
			v, err := p.parseNode(next.indent)
			if err != nil {
				return nil, err
			}
			m[key] = v
		} else {
			m[key] = nil
		}
	}
	return m, nil
}

// parseBlockScalar consumes indented text lines for `|`/`>` markers.
func (p *yamlParser) parseBlockScalar(parentIndent int, style byte, markerLine int) (string, error) {
	var block []string
	blockIndent := -1
	for {
		l := p.peek()
		if l == nil || l.indent <= parentIndent {
			break
		}
		if blockIndent < 0 {
			blockIndent = l.indent
		}
		if l.indent < blockIndent {
			break
		}
		p.consume()
		// Reconstruct content relative to the block indent; blank lines stay empty.
		content := l.raw
		if len(content) >= blockIndent {
			content = content[blockIndent:]
		}
		block = append(block, content)
	}
	if len(block) == 0 {
		return "", nil
	}
	if style == '>' {
		joined := ""
		for i, line := range block {
			if line == "" {
				joined += "\n"
				continue
			}
			if i > 0 && block[i-1] != "" {
				joined += " "
			}
			joined += line
		}
		return strings.TrimRight(joined, "\n") + "\n", nil
	}
	return strings.Join(block, "\n") + "\n", nil
}

func blockScalarMarker(val string) (string, byte, bool) {
	v := strings.TrimSpace(val)
	if v == "|" || v == "|-" || v == "|+" || v == ">" || v == ">-" || v == ">+" {
		return v, v[0], true
	}
	return "", 0, false
}

func isSequenceItem(text string) bool {
	return text == "-" || strings.HasPrefix(text, "- ") || strings.HasPrefix(text, "-\t")
}

// isMapEntry reports whether text starts with `key:` (key may be quoted).
func isMapEntry(text string) bool {
	_, _, ok := splitMapEntry(text)
	return ok
}

func splitMapEntry(text string) (key, val string, ok bool) {
	inSingle, inDouble := false, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '\'' && !inDouble:
			inSingle = !inSingle
		case c == '"' && !inSingle:
			inDouble = !inDouble
		case c == ':' && !inSingle && !inDouble:
			if i+1 == len(text) || text[i+1] == ' ' || text[i+1] == '\t' {
				return strings.TrimSpace(text[:i]), strings.TrimSpace(text[i+1:]), true
			}
		}
	}
	return "", "", false
}

func unquoteKey(k string) string {
	k = strings.TrimSpace(k)
	if len(k) >= 2 {
		if k[0] == '"' && k[len(k)-1] == '"' {
			if s, err := strconv.Unquote(k); err == nil {
				return s
			}
		}
		if k[0] == '\'' && k[len(k)-1] == '\'' {
			return strings.ReplaceAll(k[1:len(k)-1], "''", "'")
		}
	}
	return k
}

// parseScalar decodes a YAML scalar. Our manifest fields are strings, so bare
// scalars are returned as strings (numbers/booleans stay textual); quoted
// scalars honor YAML/Go escaping.
func parseScalar(s string) (any, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		v, err := strconv.Unquote(s)
		if err != nil {
			return nil, err
		}
		return v, nil
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'"), nil
	}
	return s, nil
}

// stripYAMLComment removes a trailing `#` comment that starts at line start or
// after whitespace, respecting single/double quoted spans.
func stripYAMLComment(line string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '\'' && !inDouble:
			inSingle = !inSingle
		case c == '"' && !inSingle:
			inDouble = !inDouble
		case c == '#' && !inSingle && !inDouble:
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return line[:i]
			}
		}
	}
	return line
}
