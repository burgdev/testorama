// highlight.go — the TUI's lightweight syntax highlighter (add-tui-v2
// 4.1/4.5): token-level styling for json, yaml, and python-style
// tracebacks. Hand-rolled ON PURPOSE — no chroma/dependency (go.mod is
// a one-owner shared file, and a terminal needs ~40 tokens of
// highlighting, not a parser generator). One pass per LINE: the viewer
// scrolls line slices, the trace renderer styles single lines.
package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// hlKind is one highlighted language.
type hlKind int

const (
	hlPlain hlKind = iota
	hlJSON
	hlYAML
	hlTraceback
)

// detectKind picks the language from a mime type / file extension (the
// attachment's identity) with a content sniff fallback (editors strip
// extensions; the first bytes rarely lie).
func detectKind(mime, name string, head []byte) hlKind {
	m := strings.ToLower(strings.TrimSpace(mime))
	ext := strings.ToLower(name)
	if i := strings.LastIndexByte(ext, '.'); i >= 0 {
		ext = ext[i:]
	}
	switch {
	case m == "application/json" || ext == ".json" || ext == ".jsonl":
		return hlJSON
	case m == "application/yaml" || m == "text/yaml" || m == "text/x-yaml" ||
		ext == ".yaml" || ext == ".yml":
		return hlYAML
	case m == "text/html" || ext == ".html" || ext == ".htm":
		return hlPlain // HTML renders as text + the web link (never native)
	case m == "text/x-python-traceback" || ext == ".py" || strings.Contains(strings.ToLower(string(head)), "traceback (most recent call last)"):
		return hlTraceback
	}
	// content sniff: a json document starts with { or [; yaml keys read
	// "word:" at line starts
	s := strings.TrimSpace(string(head))
	switch {
	case strings.HasPrefix(s, "{") || strings.HasPrefix(s, "["):
		return hlJSON
	case strings.Contains(s, "\n") && yamlish(s):
		return hlYAML
	case strings.Contains(strings.ToLower(s), "traceback (most recent call last)"):
		return hlTraceback
	}
	return hlPlain
}

// yamlish: at least one "key:" line and no json punctuation lead.
func yamlish(s string) bool {
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimLeft(l, " -")
		if i := strings.IndexByte(t, ':'); i > 0 && !strings.HasPrefix(t, "{") {
			return true
		}
	}
	return false
}

// highlight styles one line in its language. Widths are untouched (the
// viewer truncates); only colors ride.
func (m *Model) highlight(kind hlKind, line string) string {
	switch kind {
	case hlJSON:
		return m.hlJSON(line)
	case hlYAML:
		return m.hlYAML(line)
	case hlTraceback:
		return m.hlTrace(line)
	default:
		return line
	}
}

// splitJSON walks one line into (key, string, number, punct) spans.
func (m *Model) hlJSON(line string) string {
	var b strings.Builder
	i := 0
	for i < len(line) {
		c := line[i]
		switch {
		case c == '"':
			// a string; a KEY is one followed (ignoring spaces) by ':'
			j := i + 1
			for j < len(line) && line[j] != '"' {
				if line[j] == '\\' {
					j++
				}
				j++
			}
			if j < len(line) {
				j++ // closing quote
			}
			lit := line[i:j]
			k := j
			for k < len(line) && (line[k] == ' ' || line[k] == '\t') {
				k++
			}
			if k < len(line) && line[k] == ':' {
				b.WriteString(m.theme.keyHint.Render(lit))
			} else {
				b.WriteString(m.theme.passed.Render(lit))
			}
			i = j
		case c >= '0' && c <= '9' || c == '-':
			j := i
			for j < len(line) && (line[j] >= '0' && line[j] <= '9' || line[j] == '.' ||
				line[j] == 'e' || line[j] == 'E' || line[j] == '+' || line[j] == '-') {
				if j > i && (line[j] == '+' || line[j] == '-') &&
					line[j-1] != 'e' && line[j-1] != 'E' {
					break
				}
				j++
			}
			b.WriteString(m.theme.accent.Render(line[i:j]))
			i = j
		case strings.HasPrefix(line[i:], "true") || strings.HasPrefix(line[i:], "false") ||
			strings.HasPrefix(line[i:], "null"):
			b.WriteString(m.theme.bold.Render(line[i : i+4]))
			i += 4
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// hlYAML: comments dim, "key:" accent before the value, quoted strings
// colored, plain scalars left alone.
func (m *Model) hlYAML(line string) string {
	if strings.HasPrefix(strings.TrimSpace(line), "#") {
		return m.theme.dim.Render(line)
	}
	// the key span: leading dashes/spaces, then word chars, then ':'
	// (a value-side colon inside quotes does not count)
	t := strings.TrimLeft(line, " ")
	lead := line[:len(line)-len(t)]
	if i := yamlKeyEnd(t); i > 0 {
		key := t[:i+1] // include the colon
		rest := t[i+1:]
		if c := strings.Index(rest, "#"); c >= 0 && !strings.Contains(rest[:c], "\"") {
			return lead + m.theme.keyHint.Render(key) + rest[:c] + m.theme.dim.Render(rest[c:])
		}
		return lead + m.theme.keyHint.Render(key) + m.hlScalar(rest)
	}
	if c := strings.Index(line, " #"); c >= 0 {
		return line[:c] + m.theme.dim.Render(line[c:])
	}
	return m.hlScalar(line)
}

// yamlKeyEnd finds the key's colon index (-1 when the line has no key).
func yamlKeyEnd(t string) int {
	if strings.HasPrefix(t, "- ") {
		t = t[2:]
	}
	inQ := false
	for i := 0; i < len(t); i++ {
		switch t[i] {
		case '"', '\'':
			inQ = !inQ
		case ':':
			if !inQ && (i+1 == len(t) || t[i+1] == ' ') {
				return i
			}
		}
	}
	return -1
}

// hlScalar colors quoted strings + numbers inside a value.
func (m *Model) hlScalar(s string) string {
	if strings.HasPrefix(s, " \"") || strings.HasPrefix(s, " '") {
		if end := strings.LastIndexAny(s, "\"'"); end > 1 {
			return " " + m.theme.passed.Render(s[1:end+1]) + s[end+1:]
		}
	}
	return s
}

// hlTrace styles a python traceback line: the frames' File "path":NN in
// dim with the line number accent, code lines plain, the final
// "Exception: message" line in the failure color, the header dim.
func (m *Model) hlTrace(line string) string {
	t := line
	indent := ""
	if strings.HasPrefix(t, "    ") {
		indent = "    "
		t = t[4:]
	}
	switch {
	case strings.HasPrefix(t, "Traceback (most recent call last):"):
		return indent + m.theme.dim.Render(t)
	case strings.HasPrefix(t, "File \""):
		if end := strings.Index(t, "\", line "); end > 0 {
			path := t[:end+1]
			rest := t[end+1:]
			if li := strings.IndexByte(rest, ':'); li > 0 {
				num := rest[:li]
				tail := rest[li:]
				if sp := strings.Index(tail, ", in "); sp > 0 {
					fn := tail[sp:]
					return indent + m.theme.dim.Render("File "+path) +
						m.theme.dim.Render(", line ") + m.theme.accent.Render(num) +
						m.theme.dim.Render(tail[:sp]) + m.theme.bold.Render(fn)
				}
				return indent + m.theme.dim.Render("File "+path) +
					m.theme.dim.Render(", line ") + m.theme.accent.Render(num) + m.theme.dim.Render(tail)
			}
		}
		return indent + m.theme.dim.Render(t)
	case strings.HasPrefix(t, "During handling") || strings.HasPrefix(t, "The above exception"):
		return indent + m.theme.dim.Render(t)
	default:
		// the verdict line: "ExceptionType: message" (possibly indented
		// under a cause) renders in the failure color
		if colon := strings.Index(t, ": "); colon > 0 && !strings.HasPrefix(t, " ") {
			name := t[:colon]
			if name != "" && strings.ToUpper(name[:1]) == name[:1] && !strings.Contains(name, " ") {
				return indent + m.theme.failed.Render(name) + m.theme.errStyle.Render(t[colon:])
			}
		}
		return indent + t
	}
}

// mWidth measures one rendered line's cell width (test seam; the
// highlight law: styling never changes the width).
func mWidth(s string) int { return lipgloss.Width(s) }
