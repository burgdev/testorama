// Package template is the placeholder template engine for links, URLs and
// text bodies (port of the PoC's template.py, openspec add-link-templates).
//
// Deliberately not a programming language: a template is literal text with
// `{namespace.key}` placeholders and a few value filters. No control flow,
// no expressions, no attribute walking — that keeps templates safe to store
// in the database, completable in the UI and reportable ("unknown
// placeholder x") on save instead of on render.
//
//	https://git/{var.gitlab_host}/{props.project}/-/commit/{props.git_hash}
//	{testrun.message|first_line|raw}
//
// Values are percent-encoded by default because templates are URLs; `|raw`
// opts out for text bodies (an issue description, a note). A placeholder
// that cannot be resolved renders as an empty string and is reported in
// Rendered.Missing, so the caller can drop the whole link. `{x?}` marks a
// placeholder optional (never reported), `{{` and `}}` are literal braces.
package template

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Context maps namespace → key → value. Values may be strings, []string,
// []any (joined), numbers, bools or nil (renders empty).
type Context map[string]map[string]any

// Rendered is the result of Render: the text plus the placeholders that
// stayed empty (reported, never fatal — a link with missing pieces is
// dropped by the caller).
type Rendered struct {
	Text    string
	Missing []string
}

// Complete reports whether every non-optional placeholder resolved.
func (r Rendered) Complete() bool { return len(r.Missing) == 0 }

// TemplateError is an invalid template: unknown namespace, unknown filter,
// bad filter argument, or a stray brace (raised by Validate and by Render
// on templates that were never validated).
type TemplateError struct{ msg string }

func (e *TemplateError) Error() string { return e.msg }

func errf(format string, args ...any) *TemplateError {
	return &TemplateError{msg: fmt.Sprintf(format, args...)}
}

// tokenRe matches `{`/`}` doubled (literal braces) or one placeholder:
// namespace, key (dots allowed), optional `?`, then `|filter` segments.
// Group indexes: 1 literal, 2 ns, 3 key, 4 optional, 5 filters.
var tokenRe = regexp.MustCompile(`(\{\{|\}\})|\{([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z0-9_][A-Za-z0-9_.\-]*)(\?)?((?:\|[^|{}]*)*)\}`)

// groupVarRe matches the group-var shorthand `{gN…}` (add-requirements-
// traceability): capture-group placeholders written without the dot —
// `{g1}` is sugar for `{g.1}`. g0 is the whole match (Go submatch
// indexing). Normalized before tokenizing, so Render, Placeholders and
// Validate all accept the shorthand with zero parser changes; plain
// `{g.<key>}` namespace lookups keep working exactly as before.
var groupVarRe = regexp.MustCompile(`\{g(\d+)(\?)?((?:\|[^|{}]*)*)\}`)

// normalizeGroupVars rewrites `{gN[?][|filters…]}` to `{g.N[?][|filters…]}`
// so the standard tokenizer resolves it as namespace "g", key N.
func normalizeGroupVars(tpl string) string {
	return groupVarRe.ReplaceAllString(tpl, "{g.$1$2$3}")
}

// GroupNamespace is the namespace group-var placeholders resolve against
// ("g": {"0": whole match, "1": capture group 1, …}).
const GroupNamespace = "g"

// AllowedURLSchemes is the link-template URL law (openspec
// add-security-gates, link-templates delta 8.4): a template's literal
// prefix (the text before the first variable) may only open one of
// these schemes, and a rendered link outside the set is dropped by the
// caller. A variable value can never widen it — the prefix decides the
// scheme, and a template that STARTS with a variable (empty prefix,
// like `{props.link}`) leaves the scheme entirely to the render-side
// gate.
var AllowedURLSchemes = []string{"http", "https", "mailto"}

// SchemeAllowed reports whether scheme is in AllowedURLSchemes.
func SchemeAllowed(scheme string) bool {
	for _, s := range AllowedURLSchemes {
		if s == scheme {
			return true
		}
	}
	return false
}

// urlPrefix returns the literal text before the first placeholder (an
// empty string when the template opens with a variable). `{{` literal
// braces are skipped — only a real `{namespace.key}` token cuts.
func urlPrefix(tpl string) string {
	tpl = normalizeGroupVars(tpl)
	for i := 0; i < len(tpl); i++ {
		switch tpl[i] {
		case '{':
			if i+1 < len(tpl) && tpl[i+1] == '{' { // literal brace
				i++
				continue
			}
			return tpl[:i]
		case '}':
			// a stray lone brace never carries a placeholder — keep scanning
		}
	}
	return tpl
}

// ValidateURLTemplateScheme enforces the save-time half of the scheme
// law: the template's literal prefix must parse as a URL whose scheme
// is http, https or mailto (or be EMPTY — the scheme then rides a
// variable and the render-side gate owns it). A `javascript:` or
// `data:` prefix never stores; a schemeless prefix ("example.com/…")
// never renders a link either (the render gate needs an absolute
// http(s) URL or a mailto:), so refusing it HERE names the problem at
// save time instead of as a silently dead link.
func ValidateURLTemplateScheme(tpl string) error {
	prefix := strings.TrimSpace(urlPrefix(tpl))
	if prefix == "" {
		return nil // opens with a variable: the render-side gate decides
	}
	u, err := url.Parse(prefix)
	if err != nil {
		return errf("the URL template must start with an http(s) or mailto: URL before the first variable; %q does not parse as one", prefix)
	}
	if !SchemeAllowed(u.Scheme) {
		if u.Scheme == "" {
			return errf("the URL template's literal prefix %q has no scheme; it must start with http://, https:// or mailto: before the first variable", prefix)
		}
		return errf("the URL template's literal prefix uses the disallowed scheme %q; allowed schemes are http, https and mailto", u.Scheme)
	}
	return nil
}

// Filters is the closed filter vocabulary (validation surface for the UI).
var Filters = []string{"raw", "first_line", "first", "lower", "upper", "strip",
	"truncate", "join", "default"}

// argFilters need an argument after ':'.
var argFilters = map[string]bool{"truncate": true, "join": true, "default": true}

// filter is one parsed `name:arg` pair.
type filter struct {
	name string
	arg  string
}

// parseFilters validates a raw `|a|b:c` spec (where: the placeholder text,
// for error messages).
func parseFilters(spec, where string) ([]filter, error) {
	var parsed []filter
	for _, part := range strings.Split(spec, "|") {
		if part == "" {
			continue
		}
		name, arg, _ := strings.Cut(part, ":")
		name = strings.TrimSpace(name)
		known := false
		for _, f := range Filters {
			if f == name {
				known = true
				break
			}
		}
		if !known {
			return nil, errf("Unknown filter %q in %s", name, where)
		}
		if argFilters[name] && arg == "" {
			return nil, errf("Filter %q in %s needs an argument, e.g. %s:…", name, where, name)
		}
		if name == "truncate" {
			// All-digit argument only (PoC isdigit()): Atoi would take
			// "-3"/"+2", and a negative limit is meaningless.
			if arg == "" || strings.Trim(arg, "0123456789") != "" {
				return nil, errf("Filter 'truncate' in %s needs a whole number of characters, got %q", where, arg)
			}
		}
		parsed = append(parsed, filter{name: name, arg: arg})
	}
	return parsed, nil
}

// stringify flattens a value to text; a list joins with ", " unless the
// `first`/`join` filters say otherwise (PoC _stringify semantics).
func stringify(value any, filters []filter) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case []string:
		return joinList(len(v), func(i int) string { return v[i] }, filters)
	case []any:
		return joinList(len(v), func(i int) string { return stringify(v[i], nil) }, filters)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func joinList(n int, at func(int) string, filters []filter) string {
	hasFirst := false
	sep := ", "
	for _, f := range filters {
		switch f.name {
		case "first":
			hasFirst = true
		case "join":
			sep = f.arg
		}
	}
	if hasFirst {
		if n == 0 {
			return ""
		}
		return at(0)
	}
	parts := make([]string, n)
	for i := 0; i < n; i++ {
		parts[i] = at(i)
	}
	return strings.Join(parts, sep)
}

// apply runs the filters in order; returns (text, encode) — `raw` opts the
// VALUE out of percent-encoding even when the template encodes.
func apply(text string, filters []filter) (string, bool) {
	encode := true
	for _, f := range filters {
		switch f.name {
		case "raw":
			encode = false
		case "first_line":
			text = firstLine(text)
		case "truncate":
			limit, _ := strconv.Atoi(f.arg)
			text = truncateRunes(text, limit)
		case "lower":
			text = strings.ToLower(text)
		case "upper":
			text = strings.ToUpper(text)
		case "strip":
			text = strings.TrimSpace(text)
		case "default":
			if text == "" {
				text = f.arg
			}
		}
	}
	return text, encode
}

// firstLine returns the first non-blank line, stripped.
func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			return t
		}
	}
	return ""
}

// truncateRunes caps at limit runes, appending the ellipsis when cut
// (Python len()/slicing are rune-based; so is this).
func truncateRunes(s string, limit int) string {
	runes := 0
	for range s {
		runes++
	}
	if runes <= limit {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= limit {
			break
		}
		b.WriteRune(r)
		n++
	}
	b.WriteString("…")
	return b.String()
}

// Render resolves tpl against ctx. Templates that were never validated can
// fail (unknown filter, bad argument) — callers that validate at save time
// never see the error.
func Render(tpl string, ctx Context) (Rendered, error) {
	return RenderOpts(tpl, ctx, true)
}

// RenderOpts is Render with the percent-encoding default overridden
// (encode=false renders a text body, not a URL).
func RenderOpts(tpl string, ctx Context, encode bool) (Rendered, error) {
	tpl = normalizeGroupVars(tpl)
	var missing []string
	var b strings.Builder
	last := 0
	for _, m := range tokenRe.FindAllStringSubmatchIndex(tpl, -1) {
		b.WriteString(tpl[last:m[0]])
		last = m[1]
		if m[2] >= 0 { // literal {{ or }}
			b.WriteByte(tpl[m[2]])
			continue
		}
		ns, key := tpl[m[4]:m[5]], tpl[m[6]:m[7]]
		optional := m[8] >= 0
		where := "{" + ns + "." + key + "}"
		filters, err := parseFilters(tpl[m[10]:m[11]], where)
		if err != nil {
			return Rendered{}, err
		}
		var raw any
		if nsMap := ctx[ns]; nsMap != nil {
			raw = nsMap[key]
		}
		text, doEncode := apply(stringify(raw, filters), filters)
		if text == "" && !optional {
			missing = append(missing, ns+"."+key)
		}
		if encode && doEncode {
			b.WriteString(pctEncode(text))
		} else {
			b.WriteString(text)
		}
	}
	b.WriteString(tpl[last:])
	return Rendered{Text: b.String(), Missing: missing}, nil
}

// pctEncode is Python's urllib.parse.quote(s, safe=""): unreserved
// characters (letters, digits, -._~) stay literal, every other UTF-8 byte
// becomes %XX (uppercase hex — including / and :).
func pctEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9',
			c == '-', c == '.', c == '_', c == '~':
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0x0f])
		}
	}
	return b.String()
}

// Placeholders lists every `namespace.key` referenced by the template, in
// order of appearance, deduplicated.
func Placeholders(tpl string) []string {
	tpl = normalizeGroupVars(tpl)
	var found []string
	seen := map[string]bool{}
	for _, m := range tokenRe.FindAllStringSubmatchIndex(tpl, -1) {
		if m[2] >= 0 {
			continue
		}
		name := tpl[m[4]:m[5]] + "." + tpl[m[6]:m[7]]
		if !seen[name] {
			seen[name] = true
			found = append(found, name)
		}
	}
	return found
}

// Validate rejects an unknown namespace, an unknown filter or a stray
// brace (the save-time check — unknown KEY placeholders are fine, they are
// reported at render time and can be completed later).
func Validate(tpl string, namespaces ...string) error {
	tpl = normalizeGroupVars(tpl)
	known := make(map[string]bool, len(namespaces))
	for _, ns := range namespaces {
		known[ns] = true
	}
	var leftover strings.Builder
	last := 0
	for _, m := range tokenRe.FindAllStringSubmatchIndex(tpl, -1) {
		leftover.WriteString(tpl[last:m[0]])
		last = m[1]
		if m[2] >= 0 {
			continue
		}
		ns, key := tpl[m[4]:m[5]], tpl[m[6]:m[7]]
		where := "{" + ns + "." + key + "}"
		if !known[ns] {
			names := make([]string, 0, len(known))
			for k := range known {
				names = append(names, k)
			}
			sortStrings(names)
			return errf("Unknown namespace %q in %s; known: %s", ns, where, strings.Join(names, ", "))
		}
		if _, err := parseFilters(tpl[m[10]:m[11]], where); err != nil {
			return err
		}
	}
	leftover.WriteString(tpl[last:])
	if strings.ContainsRune(leftover.String(), '{') || strings.ContainsRune(leftover.String(), '}') {
		return errf("Unbalanced or malformed placeholder; use {{ and }} for literal braces")
	}
	return nil
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
