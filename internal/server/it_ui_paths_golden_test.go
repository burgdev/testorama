// it_ui_paths_golden_test.go — the UI-path ⊆ golden contract test
// (add-integration-hardening Tier 1.2).
//
// The server's OpenAPI golden is bidirectionally enforced against the mux
// (TestOpenAPIGolden + TestOpenAPITableMatchesMountedRoutes), but the WEB
// side was unanchored: hand-written path strings in views/stores could
// drift from the API silently. This test walks every string and template
// literal under web/src that is a path (its first non-empty static text
// begins with /api/v1, a leading base-URL interpolation skipped — a
// string that merely quotes a URL is not a call site), normalizes
// interpolations to path parameters, resolves the HTTP verb from the
// call site (a path constant outside every bracket reads the client
// default GET; or the attribute contract), and asserts every
// UI-emittable (method, path) exists in the committed golden
// api/openapi-v1.json. A route rename, a
// removed endpoint, or a new UI call against an undocumented surface
// reds this test — UI and API can no longer drift apart quietly.
//
// Extraction is a small state-machine lexer (not grep): comments are
// skipped so doc-comment examples like "/api/v1/projects/{p}/filters"
// never count as call sites, and template literals are parsed with
// ${…} nesting so a ternary inside an interpolation
// (`/…/${hidden ? 'hide' : 'unhide'}`) expands to its concrete segment
// alternatives instead of a false wildcard.
package server_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// --- golden side ---------------------------------------------------------

type goldenAPI struct {
	// shapes maps normalized shape ("api/v1/projects/*/filters") to the
	// concrete golden path and its documented methods.
	shapes map[string]goldenPath
}

type goldenPath struct {
	raw     string
	methods map[string]bool
}

func loadGolden(t *testing.T) goldenAPI {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "api", "openapi-v1.json"))
	if err != nil {
		t.Fatalf("read openapi golden: %v", err)
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse openapi golden: %v", err)
	}
	g := goldenAPI{shapes: map[string]goldenPath{}}
	for path, ops := range doc.Paths {
		methods := map[string]bool{}
		for m := range ops {
			switch strings.ToUpper(m) {
			case "GET", "POST", "PUT", "PATCH", "DELETE":
				methods[strings.ToUpper(m)] = true
			}
		}
		if len(methods) == 0 {
			continue
		}
		g.shapes[shapeKey(splitSegments(path))] = goldenPath{raw: path, methods: methods}
	}
	if len(g.shapes) < 100 {
		t.Fatalf("golden looks wrong: only %d paths", len(g.shapes))
	}
	return g
}

// splitSegments breaks a path into segments, dropping empties and
// mapping every {param} (golden) or * (UI wildcard) to "*".
func splitSegments(path string) []string {
	cut := path
	if i := strings.Index(cut, "?"); i >= 0 {
		cut = cut[:i]
	}
	segs := strings.Split(cut, "/")
	out := make([]string, 0, len(segs))
	for _, s := range segs {
		if s == "" {
			continue
		}
		if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
			s = "*"
		}
		out = append(out, s)
	}
	return out
}

func shapeKey(segs []string) string { return strings.Join(segs, "/") }

// match reports whether a UI shape matches this golden shape: same
// length, and per segment a wildcard on EITHER side absorbs the other
// (a UI ${…} is an unknown instantiation; a golden {param} is
// instantiated by a concrete UI segment like default_dashboard).
func uiMatches(ui, gold []string) bool {
	if len(ui) != len(gold) {
		return false
	}
	for i := range ui {
		if ui[i] == "*" || gold[i] == "*" {
			continue
		}
		if ui[i] != gold[i] {
			return false
		}
	}
	return true
}

// --- JS lexer: literal extraction with comment/template awareness -------

type litPart struct {
	text     string // static text (possibly "")
	interp   string // interpolation expression ("" for text parts)
	isInterp bool
}

type literal struct {
	file  string
	line  int
	raw   string
	parts []litPart // template literals only; plain strings get one text part
	isTpl bool
}

type token struct {
	kind tokenKind // code | literal | comment
	text string
	lit  literal
}

type tokenKind int

const (
	tokCode tokenKind = iota
	tokLiteral
	tokComment
)

var httpVerbs = map[string]bool{"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}

// lexJS tokenizes JavaScript/TypeScript source: comments are skipped as
// tokens, strings and template literals become literal tokens (template
// interiors lexed with ${} nesting), everything else accumulates as code
// tokens. Offsets are tracked so call sites can be reported file:line.
// regexStartsHere decides the / at the cursor: regex or division. A
// / opens a regex in EXPRESSION position — the previous significant
// code byte is an operator, separator, or opening bracket, or the code
// tail is a keyword (return /…/, typeof /…/). After an identifier, a
// literal, or a closing bracket it is division (len / 2, url/path).
func regexStartsHere(code string, toks []token) bool {
	lastCode := func(text string) (byte, bool) {
		t := strings.TrimRight(text, " \t\r\n")
		if t == "" {
			return 0, false
		}
		return t[len(t)-1], true
	}
	for k := len(toks) - 1; k >= 0; k-- {
		switch toks[k].kind {
		case tokComment:
			continue // comments carry no position
		case tokLiteral:
			return false // literal / … → division
		default:
			// keyword tail? (return, typeof, case, in, of, …)
			t := strings.TrimRight(toks[k].text+code, " \t\r\n")
			j := len(t)
			for j > 0 {
				c := t[j-1]
				if c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
					j--
					continue
				}
				break
			}
			if j < len(t) {
				switch t[j:] {
				case "return", "typeof", "case", "in", "of", "delete", "void",
					"instanceof", "new", "do", "else", "yield", "await":
					return true
				}
			}
			if b, ok := lastCode(toks[k].text + code); ok {
				switch b {
				case '(', ',', '=', ':', '[', '!', '&', '|', '?', '{', ';', '+', '-', '*', '%', '<', '>', '~', '^':
					return true
				}
			}
			return false
		}
	}
	// nothing significant before — expression start
	if b, ok := lastCode(code); ok {
		switch b {
		case '(', ',', '=', ':', '[', '!', '&', '|', '?', '{', ';', '+', '-', '*', '%', '<', '>', '~', '^':
			return true
		}
		return false
	}
	return true
}

// scanRegex scans one regex literal starting at src[i] (the opening
// /) and returns the end index EXCLUSIVE (past any flags), or -1 when
// it is not a well-formed single-line regex (then the caller treats
// the byte as division). […] classes swallow a literal /; a newline
// aborts — regexes never span lines.
func scanRegex(src string, i int) int {
	n := len(src)
	j := i + 1
	inClass := false
	for j < n {
		ch := src[j]
		switch {
		case ch == '\\' && j+1 < n:
			j += 2
		case ch == '\n':
			return -1
		case inClass:
			if ch == ']' {
				inClass = false
			}
			j++
		case ch == '[':
			inClass = true
			j++
		case ch == '/':
			j++
			for j < n {
				f := src[j]
				if f == 'g' || f == 'i' || f == 'm' || f == 's' || f == 'u' || f == 'y' || f == 'd' || f == 'v' {
					j++
					continue
				}
				break
			}
			return j
		default:
			j++
		}
	}
	return -1
}

func lexJS(src, file string) []token {
	var toks []token
	line := 1
	i := 0
	n := len(src)
	var code strings.Builder
	codeLine := line
	flushCode := func() {
		if code.Len() > 0 {
			toks = append(toks, token{kind: tokCode, text: code.String()})
			_ = codeLine
			code.Reset()
		}
	}
	addLine := func(s string) { line += strings.Count(s, "\n") }

	for i < n {
		c := src[i]
		switch {
		case c == '/' && i+1 < n && src[i+1] == '/':
			// Line comment — but not a protocol-relative URL ("//host")
			// inside code; those only occur inside strings, already lexed.
			flushCode()
			j := strings.IndexByte(src[i:], '\n')
			if j < 0 {
				j = n - i
			}
			addLine(src[i : i+j])
			toks = append(toks, token{kind: tokComment, text: src[i : i+j]})
			i += j
		case c == '/' && i+1 < n && src[i+1] == '*':
			flushCode()
			j := strings.Index(src[i+2:], "*/")
			end := n
			if j >= 0 {
				end = i + 2 + j + 2
			}
			addLine(src[i:end])
			toks = append(toks, token{kind: tokComment, text: src[i:end]})
			i = end
		case c == '/' && regexStartsHere(code.String(), toks):
			// Regex literal (/…/flags): a quote inside it is NOT a string
			// delimiter. Without this arm, /'/g opens a string that
			// swallows the rest of the script block (the rsql escapers in
			// the report view) and every later template mis-lexes as plain
			// text — their ${…} interps stop wildcards, the golden drifts.
			if end := scanRegex(src, i); end > 0 {
				flushCode()
				toks = append(toks, token{kind: tokCode, text: src[i:end]})
				i = end
			} else {
				// not a well-formed single-line regex — division after all
				code.WriteByte(c)
				i++
			}
		case c == '\'' || c == '"':
			flushCode()
			quote := c
			j := i + 1
			var val strings.Builder
			for j < n {
				if src[j] == '\\' && j+1 < n {
					val.WriteByte(src[j+1])
					if src[j+1] == '\n' {
						line++
					}
					j += 2
					continue
				}
				if src[j] == quote {
					break
				}
				if src[j] == '\n' {
					line++
				}
				val.WriteByte(src[j])
				j++
			}
			lit := literal{file: file, line: line, raw: "'" + val.String(), parts: []litPart{{text: val.String()}}}
			toks = append(toks, token{kind: tokLiteral, text: val.String(), lit: lit})
			i = j + 1
		case c == '`':
			flushCode()
			startLine := line
			parts, consumed := lexTemplate(src, i, &line)
			var raw strings.Builder
			for _, p := range parts {
				if p.isInterp {
					raw.WriteString("${" + p.interp + "}")
				} else {
					raw.WriteString(p.text)
				}
			}
			lit := literal{file: file, line: startLine, raw: "`" + raw.String(), parts: parts, isTpl: true}
			toks = append(toks, token{kind: tokLiteral, text: raw.String(), lit: lit})
			i += consumed
		default:
			if code.Len() == 0 {
				codeLine = line
			}
			if c == '\n' {
				line++
			}
			code.WriteByte(c)
			i++
		}
	}
	flushCode()
	return toks
}

// lexTemplate parses a template literal starting at src[start]=='`',
// returning its parts (text and ${expr} interleaved, exprs lexed with
// nested brace/string awareness) and the total consumed length
// (including both backticks).
func lexTemplate(src string, start int, line *int) ([]litPart, int) {
	var parts []litPart
	i := start + 1
	n := len(src)
	var text strings.Builder
	for i < n {
		c := src[i]
		if c == '\\' && i+1 < n {
			text.WriteByte(src[i+1])
			i += 2
			continue
		}
		if c == '`' {
			parts = append(parts, litPart{text: text.String()})
			return parts, i + 1 - start
		}
		if c == '\n' {
			*line++
		}
		if c == '$' && i+1 < n && src[i+1] == '{' {
			parts = append(parts, litPart{text: text.String()})
			text.Reset()
			expr, consumed := lexBraced(src, i+2, line)
			parts = append(parts, litPart{interp: expr, isInterp: true})
			i += 2 + consumed
			continue
		}
		text.WriteByte(c)
		i++
	}
	parts = append(parts, litPart{text: text.String()})
	return parts, n - start
}

// lexBraced consumes a balanced {...} block (the interior of ${…}),
// tracking nested braces and nested strings, templates and REGEX
// literals so a brace, a quote or a backtick inside one never closes
// the block early. A `/` opens a regex in expression position — the
// set regexStartsHere judges for the top level: at the start of the
// block, after an operator, a separator or an opening bracket, or
// after a keyword tail (return, typeof, case, in, of, …); after an
// identifier's, a literal's or a closing bracket's byte it is
// division. A slash that does not scan whole as a regex (a newline
// inside, no closing slash) was division after all. Before this arm
// (fix-micro-2026-12-05-tools, R3) the escaper's `/'/g` inside an
// interpolation opened a string that swallowed the rest of the
// template, and with it every path literal after it in the script.
func lexBraced(src string, start int, line *int) (string, int) {
	depth := 1
	i := start
	n := len(src)
	// prev is the last byte read as code (outside strings, templates
	// and regexes): 0 at the start of the block.
	var prev byte
	for i < n {
		c := src[i]
		switch c {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return src[start:i], i + 1 - start
			}
		case '\n':
			*line++
		case '\'', '"':
			quote := c
			i++
			for i < n && src[i] != quote {
				if src[i] == '\\' && i+1 < n {
					i++
				}
				if src[i] == '\n' {
					*line++
				}
				i++
			}
			prev = quote // a literal: a slash after it is division
			i++
			continue
		case '`':
			// Nested template literal inside the expression.
			_, consumed := lexTemplate(src, i, line)
			i += consumed
			prev = '`'
			continue
		case '/':
			if end := scanRegex(src, i); end > 0 && regexOpensInBraced(src, i, start, prev) {
				i = end
				prev = src[end-1]
				continue
			}
		}
		if c == '\n' || c == ' ' || c == '\t' || c == '\r' {
			i++
			continue // whitespace moves the cursor, not the position
		}
		prev = c
		i++
	}
	return src[start:], n - start
}

// bracedIdentByte reports a byte of an identifier (a keyword's tail is
// read back from the slash to the word's start).
func bracedIdentByte(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// regexOpensInBraced reports whether the slash at src[i] (which scans
// whole as a regex) opens a regex literal inside the braced block that
// starts at src[start]: by the last code byte before it (regexStartsHere's
// set — nothing yet, an operator, a separator or an opening bracket),
// or by the keyword tail that ends right before it (the word is read
// back from the slash, inside the block).
func regexOpensInBraced(src string, i, start int, prev byte) bool {
	if prev == 0 {
		return true
	}
	switch prev {
	case '(', ',', '=', ':', '[', '!', '&', '|', '?', '{', ';', '+', '-', '*', '%', '<', '>', '~', '^':
		return true
	}
	if !bracedIdentByte(prev) {
		return false
	}
	j := i
	for j > start && (src[j-1] == ' ' || src[j-1] == '\t') {
		j--
	}
	end := j
	for j > start && bracedIdentByte(src[j-1]) {
		j--
	}
	if j == end {
		return false
	}
	switch src[j:end] {
	case "return", "typeof", "case", "in", "of", "delete", "void", "instanceof", "new", "do", "else", "yield", "await":
		return true
	}
	return false
}

// --- UI side: extract (method, shape) uses ------------------------------

type uiUse struct {
	file   string
	line   int
	method string
	shapes [][]string
	raw    string
}

// extractUIPaths walks web/src (.ts/.js/.vue) and returns every
// /api/v1-bearing literal the UI can emit as a call site.
func extractUIPaths(t *testing.T, root string) []uiUse {
	t.Helper()
	var uses []uiUse
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		switch filepath.Ext(path) {
		case ".ts", ".js":
		case ".vue":
		default:
			return nil
		}
		raw, rerr := os.ReadFile(path) //nolint:gosec // G304: the test's own path, a file of the repository's web sources it walks; G122: the walked path of the test's own WalkDir over a directory no network client writes (fix-lint-gosec, R-LG-4, R-LG-5)
		if rerr != nil {
			return rerr
		}
		rel, _ := filepath.Rel(root, path)
		uses = append(uses, extractFromFile(string(raw), rel)...)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	return uses
}

// extractFromFile splits .vue files into script blocks (lexed as JS) and
// template blocks (attribute scan); .ts/.js files lex whole.
func extractFromFile(src, file string) []uiUse {
	var uses []uiUse
	if strings.HasSuffix(file, ".vue") {
		scriptRe := regexp.MustCompile(`(?s)<script[^>]*>(.*?)</script>`)
		scriptSpans := [][2]int{}
		for _, m := range scriptRe.FindAllStringSubmatchIndex(src, -1) {
			scriptSpans = append(scriptSpans, [2]int{m[2], m[3]})
			body := src[m[2]:m[3]]
			baseLine := 1 + strings.Count(src[:m[2]], "\n")
			uses = append(uses, usesFromTokens(lexJS(body, file), baseLine, src[m[2]:m[3]], file)...)
		}
		uses = append(uses, templateAttrUses(src, file, scriptSpans)...)
		return uses
	}
	uses = append(uses, usesFromTokens(lexJS(src, file), 1, src, file)...)
	return uses
}

// methodPrevCodeRe matches a code token ending in `method:` — the object
// key right before a verb string literal (e.g. api(path, { method:
// 'POST' })). Bound to the token end so `myMethod:` etc. don't match.
var methodPrevCodeRe = regexp.MustCompile(`(?:^|[^\w$.])method\s*:\s*$`)

// pathPrevCodeRe is methodPrevCodeRe's sibling for `path:` — the signal
// that a /api/v1 literal is an OBJECT KEY VALUE (deferred.defer's
// request: { method: 'POST', path: `…` }), not a positional api() argument.
var pathPrevCodeRe = regexp.MustCompile(`(?:^|[^\w$.])path\s*:\s*$`)

// siblingMethodBefore resolves the verb for call shapes that declare
// `method:` as an EARLIER SIBLING KEY of `path:` in the same object
// literal (the deferred.defer request object used by the defect
// workflows: request: { method: 'POST', path: `/api/v1/…` }). The
// forward scan in usesFromTokens cannot see those — the verb literal
// precedes the path. It walks back from the path literal's token index,
// only after confirming the `path:` key (so positional api(path, …)
// calls never match), and stops at the first scope closer (`)]}`) or an
// earlier /api/v1 literal — only tokens within the path's own object
// can attribute a verb, so a verb from an enclosing or neighboring call
// is never stolen.
func siblingMethodBefore(toks []token, idx int) (string, bool) {
	// The first code token before the literal must be the `path:` key;
	// anything else (a positional argument, another key) means the
	// method: sibling shape does not apply.
	for k := idx - 1; k >= 0 && k >= idx-4; k-- {
		if toks[k].kind == tokCode {
			if !pathPrevCodeRe.MatchString(strings.TrimRight(toks[k].text, " \t\n\r")) {
				return "", false
			}
			break
		}
	}
	for j := idx - 1; j >= 0 && j >= idx-12; j-- {
		tk := toks[j]
		if tk.kind == tokLiteral {
			// An earlier call site is an earlier PATH literal (pathLiteral's
			// predicate, fix-web-followups design 7): a prose field quoting
			// a URL between `method:` and `path:` does not end the scan.
			if _, _, ok := pathLiteral(tk.lit); ok {
				return "", false // an earlier call site owns this span
			}
			if httpVerbs[strings.ToUpper(tk.text)] {
				for k := j - 1; k >= 0 && k >= idx-12; k-- {
					if toks[k].kind == tokCode {
						if methodPrevCodeRe.MatchString(strings.TrimRight(toks[k].text, " \t\n\r")) {
							return strings.ToUpper(tk.text), true
						}
						break // the first code token before the literal decides
					}
				}
			}
			continue
		}
		if tk.kind == tokCode && strings.ContainsAny(tk.text, ")]}") {
			return "", false // left the path's own object literal
		}
	}
	return "", false
}

// bracketDelta is the net bracket depth a code token carries: each
// ( [ { opens one, each ) ] } closes one.
func bracketDelta(code string) int {
	d := 0
	for _, r := range code {
		switch r {
		case '(', '[', '{':
			d++
		case ')', ']', '}':
			d--
		}
	}
	return d
}

// pathLiteral reports whether a literal is a PATH — read only where a
// path can start — and returns that anchor: the first non-empty static
// text, which must BEGIN with /api/v1. Leading interpolations and empty
// texts are skipped (a base URL is a prefix, not the path: the
// `${apiBase()}/api/v1/…` shape anchors after it). A literal whose
// /api/v1 sits later in its text QUOTES a URL — a failing test's title
// specimen, a hint — and is not a call site. One predicate serves the
// usesFromTokens filter and templateShapes's anchor, so the two cannot
// disagree on what a path is.
func pathLiteral(lit literal) (anchorIdx, anchorOff int, ok bool) {
	for i, p := range lit.parts {
		if p.isInterp || p.text == "" {
			continue
		}
		if strings.HasPrefix(p.text, "/api/v1") {
			return i, 0, true
		}
		return -1, -1, false
	}
	return -1, -1, false
}

// usesFromTokens collects path literals and resolves each one's HTTP
// verb by scanning forward through the same call expression: the first
// `method: 'VERB'` before the call's closing paren (or the next path
// literal) wins; otherwise the client default GET applies. A literal
// outside every bracket (absolute depth 0: a module- or script-level
// path constant, the expression-bodied helper's prefix) reads with the
// client default GET alone — no call of its own carries a verb, and
// the calls that USE the constant are not its call.
func usesFromTokens(toks []token, baseLine int, src, file string) []uiUse {
	var uses []uiUse
	// The ABSOLUTE bracket depth at the next token: every code token's
	// brackets, counted since the source's start (a .vue script block is
	// lexed as its own source, so its depth is the block's own).
	depth := 0
	for idx, tk := range toks {
		if tk.kind == tokCode {
			depth += bracketDelta(tk.text)
			continue
		}
		if tk.kind != tokLiteral {
			continue
		}
		if _, _, ok := pathLiteral(tk.lit); !ok {
			continue
		}
		use := uiUse{file: file, line: baseLine + tk.lit.line - 1, method: "GET", raw: tk.lit.raw}
		use.shapes = templateShapes(tk.lit)
		if len(use.shapes) == 0 {
			continue
		}
		if depth == 0 {
			// Outside every bracket: neither the sibling scan nor the
			// forward walk runs — the client default GET stands, whatever
			// verbs the calls below declare.
			uses = append(uses, use)
			continue
		}
		// Verb resolution, sibling-first: deferred.defer's request object
		// declares `method:` BEFORE `path:` — a shape the forward scan
		// below cannot see (it only finds verbs AFTER the path). Resolve
		// the sibling key first; the positional api(path, { method })
		// shape falls through to the forward walk.
		if verb, ok := siblingMethodBefore(toks, idx); ok {
			use.method = verb
			uses = append(uses, use)
			continue
		}
		// Verb resolution: walk forward, tracking bracket depth over code
		// tokens; a depth-negative ')' closes the call.
		depth := 0
		for j := idx + 1; j < len(toks) && j < idx+400; j++ {
			nx := toks[j]
			if nx.kind == tokLiteral {
				// The next call site is the next PATH literal (pathLiteral's
				// own predicate, fix-web-followups design 7): a prose string that
				// merely QUOTES a URL inside this call's option span does not
				// end the walk before the verb that follows it.
				if _, _, ok := pathLiteral(nx.lit); ok {
					break // next call site owns what follows
				}
				if httpVerbs[strings.ToUpper(nx.text)] {
					// The preceding code token must end with `method:`.
					for k := j - 1; k > idx; k-- {
						if toks[k].kind == tokCode {
							if methodPrevCodeRe.MatchString(strings.TrimRight(toks[k].text, " \t\n\r")) {
								use.method = strings.ToUpper(nx.text)
							}
							break
						}
					}
				}
				continue
			}
			if nx.kind != tokCode {
				continue
			}
			depth += bracketDelta(nx.text)
			if depth < 0 {
				break
			}
		}
		uses = append(uses, use)
	}
	return uses
}

// templateShapes normalizes a literal's parts into concrete path-shape
// variants. Each ${expr} interpolation becomes one segment: the quoted
// string alternatives inside the expression (ternary branches like
// ${hidden ? 'hide' : 'unhide'}) expand to one variant each; any other
// expression becomes a wildcard segment. The path is anchored where a
// path can start (pathLiteral: the first non-empty static text, which
// begins with /api/v1 — a leading ${apiBase()} is dropped) and cut at
// the first text-level '?' (query strings are the params option's
// job, not path shape).
func templateShapes(lit literal) [][]string {
	anchorIdx, anchorOff, ok := pathLiteral(lit)
	if !ok {
		// /api/v1 only inside an interpolation expression, or later in a
		// text that does not begin with it — not a path literal this
		// contract can reason about; treat as no use.
		return nil
	}
	start := lit.parts[anchorIdx].text[anchorOff:]
	if q := strings.Index(start, "?"); q >= 0 {
		start = start[:q] // query string — the params option's job, not shape
	}
	variants := [][]string{splitSegments(start)}
	queryStarted := strings.Contains(lit.parts[anchorIdx].text[anchorOff:], "?")
	for k := anchorIdx + 1; k < len(lit.parts); k++ {
		p := lit.parts[k]
		if queryStarted {
			break // everything past the first '?' is query material
		}
		if !p.isInterp {
			text := p.text
			if q := strings.Index(text, "?"); q >= 0 {
				text = text[:q]
				queryStarted = true
			}
			for i, v := range variants {
				variants[i] = append(v, splitSegments(text)...)
			}
			continue
		}
		// An interpolation whose preceding static text already reached
		// the '?' is query material (e.g. `series?${qs.toString()}`), not a
		// path segment.
		if prev := lit.parts[k-1]; !prev.isInterp && strings.Contains(prev.text, "?") {
			break // query interpolation — not a path segment
		}
		alts := quotedAlternatives(p.interp)
		var next [][]string
		for _, v := range variants {
			if len(alts) > 0 {
				for _, a := range alts {
					nv := make([]string, 0, len(v)+1)
					nv = append(nv, v...)
					nv = append(nv, splitSegments(a)...)
					next = append(next, nv)
				}
			} else {
				nv := make([]string, 0, len(v)+1)
				nv = append(nv, v...)
				nv = append(nv, "*")
				next = append(next, nv)
			}
		}
		variants = next
		if len(variants) > 64 {
			return nil // pathological generator; refuse to guess
		}
	}
	out := variants[:0]
	for _, v := range variants {
		if len(v) > 0 {
			out = append(out, v)
		}
	}
	return out
}

// quotedAlternatives returns the quoted string literals inside an
// interpolation expression — the concrete segment choices of a ternary
// or || chain. Empty means "not enumerable" (wildcard).
func quotedAlternatives(expr string) []string {
	quoteRe := regexp.MustCompile(`'([^']*)'|"([^"]*)"`)
	var alts []string
	for _, m := range quoteRe.FindAllStringSubmatch(expr, 4) {
		if m[1] != "" {
			alts = append(alts, m[1])
		} else if m[2] != "" {
			alts = append(alts, m[2])
		}
	}
	return alts
}

// templateAttrUses scans .vue template blocks for path-carrying
// attributes the browser or a child component fetches: href/src
// navigation (GET) and export/import path bindings (the ExportImportCard
// contract: export GET, import POST). Display-only attributes (hint
// texts) are intentionally not in the allowlist.
var vuePathAttrRe = regexp.MustCompile(`(?i)([:\w-]*(?:href|src|export-path|import-path))\s*=\s*"([^"]*)"`)

func templateAttrUses(src, file string, scriptSpans [][2]int) []uiUse {
	inScript := func(i int) bool {
		for _, s := range scriptSpans {
			if i >= s[0] && i < s[1] {
				return true
			}
		}
		return false
	}
	var uses []uiUse
	for _, m := range vuePathAttrRe.FindAllStringSubmatchIndex(src, -1) {
		if inScript(m[0]) {
			continue
		}
		attr := src[m[2]:m[3]]
		val := src[m[4]:m[5]]
		if !strings.Contains(val, "/api/v1") {
			continue
		}
		method := "GET"
		if strings.Contains(strings.ToLower(attr), "import") {
			method = "POST" // ExportImportCard POSTs the import path
		}
		line := 1 + strings.Count(src[:m[0]], "\n")
		lit := literal{file: file, line: line, raw: attr + `="` + val + `"`, parts: []litPart{{text: val}}}
		if strings.HasPrefix(strings.TrimSpace(val), "`") {
			inner := "`" + strings.TrimSpace(val)
			l := 1
			parts, _ := lexTemplate(inner, 0, &l)
			lit.parts = parts
			lit.isTpl = true
		}
		shapes := templateShapes(lit)
		if len(shapes) == 0 {
			continue
		}
		uses = append(uses, uiUse{file: file, line: line, method: method, shapes: shapes, raw: lit.raw})
	}
	return uses
}

// uiPathKnownInflight tolerates UI call sites whose server side rides an
// OPEN openspec change in this shared worktree (parallel lanes ship web
// pieces ahead of the golden). Every entry names its owning change and
// is SELF-CLEANING: once the route lands in the golden, the entry turns
// stale and fails the test until removed — the allowlist only shrinks.
var uiPathKnownInflight = map[string]string{
	// shape + "|" + method -> owning openspec change, e.g.
	// "api/v1/admin/spaces|GET": "add-spaces",
	// (entries are removed the moment the golden gains the route — the
	// staleness assertion below enforces it)
}

// --- the contract test ---------------------------------------------------

func TestUIPathsSubsetOfGolden(t *testing.T) {
	t.Parallel()
	webSrc := filepath.Join("..", "..", "web", "src")
	if _, err := os.Stat(webSrc); err != nil {
		t.Skipf("web/src not present (%v) — UI contract test needs the SPA sources", err)
	}
	golden := loadGolden(t)
	uses := extractUIPaths(t, webSrc)
	if len(uses) < 40 {
		t.Fatalf("extraction found only %d API call sites — the lexer is broken", len(uses))
	}

	drift := 0
	inflight := 0
	for _, u := range uses {
		for _, shape := range u.shapes {
			matched := false
			for _, gp := range golden.shapes {
				if uiMatches(shape, splitSegments(gp.raw)) && gp.methods[u.method] {
					matched = true
					break
				}
			}
			if matched {
				continue
			}
			if owner, ok := uiPathKnownInflight[shapeKey(shape)+"|"+u.method]; ok {
				inflight++
				_ = owner
				continue
			}
			drift++
			t.Errorf("UI path not in golden: %s %s (%s:%d near %s)",
				u.method, "/"+shapeKey(shape), u.file, u.line, truncateFor(u.raw, 90))
		}
	}
	// Self-cleaning: an allowlist entry whose route HAS landed in the
	// golden is stale — remove it (this is how the list only shrinks).
	for key, owner := range uiPathKnownInflight {
		parts := strings.SplitN(key, "|", 2)
		shape, method := parts[0], parts[1]
		for _, gp := range golden.shapes {
			if uiMatches(splitSegments(shape), splitSegments(gp.raw)) && gp.methods[method] {
				t.Errorf("stale in-flight allowlist entry %q (%s): %s %s IS in the golden now — remove the entry",
					key, owner, method, gp.raw)
			}
		}
	}
	if drift == 0 {
		t.Logf("contract holds: %d UI call sites ⊆ golden (%d paths, %d in-flight allowances)", len(uses), len(golden.shapes), inflight)
	}
}

// TestUIPathsCoverConsumerSurfaces is the reverse direction's smoke: the
// surfaces the dispatch names (testruns list/detail, results, tree,
// cases, dashboards data, suggest, metrics) must each have at least one
// live UI call site — a surface silently dropping its UI wiring (the
// hand-written-path failure mode) can't hide behind an empty view.
func TestUIPathsCoverConsumerSurfaces(t *testing.T) {
	t.Parallel()
	webSrc := filepath.Join("..", "..", "web", "src")
	if _, err := os.Stat(webSrc); err != nil {
		t.Skipf("web/src not present (%v)", err)
	}
	uses := extractUIPaths(t, webSrc)
	surfaces := []struct {
		name  string
		match func(method, shape string) bool
	}{
		{"testruns list", func(m, s string) bool {
			return m == "GET" && s == "api/v1/projects/*/testruns"
		}},
		{"testrun detail", func(m, s string) bool {
			return m == "GET" && s == "api/v1/projects/*/testruns/*"
		}},
		{"results", func(m, s string) bool {
			return m == "GET" && s == "api/v1/projects/*/testruns/*/results"
		}},
		{"results tree", func(m, s string) bool {
			return m == "GET" && s == "api/v1/projects/*/testruns/*/results/tree"
		}},
		{"cases", func(m, s string) bool {
			return m == "GET" && s == "api/v1/projects/*/testcases"
		}},
		{"dashboards data", func(m, s string) bool {
			return m == "POST" && s == "api/v1/projects/*/dashboards/data"
		}},
		{"query suggest", func(m, s string) bool {
			return m == "GET" && s == "api/v1/query/suggest"
		}},
		{"metrics", func(m, s string) bool {
			return m == "GET" && s == "api/v1/projects/*/metrics"
		}},
	}
	for _, surf := range surfaces {
		found := false
		for _, u := range uses {
			for _, shape := range u.shapes {
				if surf.match(u.method, shapeKey(shape)) {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("surface %q has no UI call site — the view wiring is gone", surf.name)
		}
	}
}

// TestExtractFromFileSyntheticSources pins the lexer's drift-catching
// properties on synthetic sources (review item 5.1) — a regression in
// any of the three would make the golden contract test pass VACUOUSLY
// instead of catching drift:
//
//   - a commented-out /api/v1 path is NOT a call site (the lexer must
//     stay comment-aware — a grep regression would count it);
//   - a nested ternary interpolation expands to BOTH concrete branches
//     (a wildcard regression would collapse 'hide'/'unhide' into one
//     '*' variant and stop pinning the segment);
//   - a path no golden knows is still EMITTED — emission is the drift
//     signal; a regression that filtered uses by known routes would
//     silently break the whole contract;
//   - a string that merely QUOTES a URL is not a call site (the path
//     boundary: a literal is a path only where a path can start — a
//     grep-style Contains would count a failing test's title specimen);
//   - a path constant outside every bracket reads the client default GET
//     whatever verbs follow it (the verb bound: an unbounded forward
//     walk would steal the last verb in range — the red that cut this
//     law read DELETE on a helper's prefix from the DELETE below it);
//   - a base-URL interpolation before the path keeps it a call site
//     (the boundary skips leading interpolations; an over-tight one
//     would drop the `${apiBase()}/api/v1/…` shape).
func TestExtractFromFileSyntheticSources(t *testing.T) {
	t.Parallel()
	type wantUse struct {
		method string
		shape  string
		line   int
	}
	cases := []struct {
		name string
		file string
		src  string
		want []wantUse
	}{
		{
			name: "a string quoting a URL is not a call site (the path boundary)",
			file: "synthetic.ts",
			src: "export const title = 'AssertionError: expected 200, got 502 on /api/v1/login'\n" +
				"export const hint = `see /api/v1/docs for the shape`\n" +
				"export const live = () => api('/api/v1/live/path');\n",
			want: []wantUse{{method: "GET", shape: "api/v1/live/path", line: 3}},
		},
		{
			name: "a path constant outside every bracket reads GET (the verb bound)",
			file: "synthetic.ts",
			src: "const base = (project: string): string =>\n" +
				"  `/api/v1/projects/${encodeURIComponent(project)}/widgets`\n" +
				"\n" +
				"export async function zap(project: string, id: string): Promise<void> {\n" +
				"  await api(`${base(project)}/${encodeURIComponent(id)}`, { method: 'DELETE' })\n" +
				"}\n",
			want: []wantUse{{method: "GET", shape: "api/v1/projects/*/widgets", line: 2}},
		},
		{
			name: "a base-URL interpolation before the path keeps it a call site",
			file: "synthetic.ts",
			src: "export const probe = (apiBase: string) =>\n" +
				"  api(`${apiBase}/api/v1/things?limit=1`, { method: 'POST' })\n",
			want: []wantUse{{method: "POST", shape: "api/v1/things", line: 2}},
		},
		{
			name: "commented-out paths are not call sites",
			file: "synthetic.ts",
			src: "// retired: fetch('/api/v1/ghost/retired', { method: 'POST' })\n" +
				"/* '/api/v1/ghost/blocked' — kept for archaeology only */\n" +
				"export const live = () => fetch('/api/v1/live/path');\n",
			want: []wantUse{{method: "GET", shape: "api/v1/live/path", line: 3}},
		},
		{
			name: "nested ternary interpolation expands both branches",
			file: "synthetic.ts",
			src: "const hideUnhide = (pid, rid, hidden) =>\n" +
				"  api(`/api/v1/projects/${pid}/testruns/${rid}/${hidden ? 'hide' : 'unhide'}`, { method: 'POST' });\n",
			want: []wantUse{
				{method: "POST", shape: "api/v1/projects/*/testruns/*/hide", line: 2},
				{method: "POST", shape: "api/v1/projects/*/testruns/*/unhide", line: 2},
			},
		},
		{
			name: "unknown path is emitted (drift signal)",
			file: "synthetic.ts",
			src:  "export const driftProbe = () => fetch('/api/v1/never/shipped/endpoint');\n",
			want: []wantUse{{method: "GET", shape: "api/v1/never/shipped/endpoint", line: 1}},
		},
		{
			// fix-web-followups, design 7 (d): a prose string quoting a URL
			// inside the call's option span does not end the forward walk
			// before the verb.
			name: "a prose string quoting a URL before method: reads the verb (the forward walk ends only at a path literal)",
			file: "synthetic.ts",
			src: "export const ping = () =>\n" +
				"  api('/api/v1/things', { note: 'the old client called /api/v1/things/legacy', method: 'POST' });\n",
			want: []wantUse{{method: "POST", shape: "api/v1/things", line: 2}},
		},
		{
			// fix-web-followups, design 7 (e): the same shape inside a
			// request object, between `method:` and `path:`.
			name: "a request object with method:, a prose field quoting a URL, then path: reads the verb (the backward scan ends only at a path literal)",
			file: "synthetic.ts",
			src: "export const defer = () =>\n" +
				"  api({ method: 'POST', hint: 'see /api/v1/docs for the shape', path: `/api/v1/jobs` });\n",
			want: []wantUse{{method: "POST", shape: "api/v1/jobs", line: 2}},
		},
	}
	keyOf := func(u wantUse) string { return u.method + " " + u.shape }
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			uses := extractFromFile(tc.src, tc.file)
			got := map[string]wantUse{}
			for _, u := range uses {
				for _, shape := range u.shapes {
					k := keyOf(wantUse{method: u.method, shape: shapeKey(shape)})
					if prev, dup := got[k]; dup {
						t.Errorf("duplicate use %s (lines %d and %d)", k, prev.line, u.line)
					}
					got[k] = wantUse{method: u.method, shape: shapeKey(shape), line: u.line}
				}
			}
			for _, w := range tc.want {
				g, ok := got[keyOf(w)]
				if !ok {
					t.Errorf("missing use %s — the lexer dropped a drift-relevant call site (got %v)",
						keyOf(w), got)
					continue
				}
				if g.line != w.line {
					t.Errorf("use %s attributed to line %d, want %d (file:line attribution drifted)",
						keyOf(w), g.line, w.line)
				}
				delete(got, keyOf(w))
			}
			for k := range got {
				t.Errorf("unexpected use %s — a commented-out or fabricated path counted as a call site", k)
			}
		})
	}
}

// escaperJS is the rsql escaper's template as web/src writes it (twice:
// ComposedResultDetail.vue, CompareModeView.vue): the `/'/g` inside the
// interpolation is the regex lexBraced misread before R3.
const escaperJS = "return `'${v.replace(/\\\\/g, '\\\\\\\\').replace(/'/g, \"\\\\'\")}'`\n"

// escaperInterp is the interpolation read whole once the regex arm is in.
const escaperInterp = "v.replace(/\\\\/g, '\\\\\\\\').replace(/'/g, \"\\\\'\")"

// templateParts lexes src as a script and returns the parts of its ONE
// template literal token (isTpl): the test's reading of the lexer.
func templateParts(t *testing.T, src string) []litPart {
	t.Helper()
	var found []litPart
	for _, tok := range lexJS(src, "synthetic.ts") {
		if tok.kind == tokLiteral && tok.lit.isTpl {
			if found != nil {
				t.Fatalf("two template literals in %q; the fixture wants one", src)
			}
			found = tok.lit.parts
		}
	}
	if found == nil {
		t.Fatalf("no template literal token in %q", src)
	}
	return found
}

// TestLexBracedSkipsRegexes pins lexBraced's regex arm (fix-micro-2026-12-05-tools,
// R3): inside an interpolation a regex literal is skipped as a string
// is — its quote, brace or backtick never ends the interpolation early —
// while a division stays a division and a keyword still opens a regex.
// THE NAMED MUTANTS. M6: the arm removed, the escaper's `/'/g` opens a
// string that swallows the rest of the template — the rows whose regex
// carries a quote or a backtick red, the path literal after the escaper
// is no longer read, and the two real files' escaper is no longer ONE
// literal (eight reds: the escaper, the backtick, the quotes, the start
// of the block, the keyword tail, the path, both files); a regex with a
// balanced brace pair lexes the same without the arm. M6b: the
// start-of-block clause answering false reds its row. M6c: the keyword
// tail answering false reds its row.
func TestLexBracedSkipsRegexes(t *testing.T) {
	t.Parallel()
	part := func(text, interp string) litPart {
		return litPart{text: text, interp: interp, isInterp: interp != ""}
	}
	cases := []struct {
		name string
		src  string
		want []litPart
	}{
		{name: "the escaper's template", src: escaperJS,
			want: []litPart{part("'", ""), part("", escaperInterp), part("'", "")}},
		{name: "a brace inside a class", src: "const c = (x: string) => `${x.replace(/[{}]/g, '')}`\n",
			want: []litPart{part("", ""), part("", "x.replace(/[{}]/g, '')"), part("", "")}},
		{name: "a backtick inside a regex", src: "const b = (x: string) => `${x.replace(/`/g, '')}`\n",
			want: []litPart{part("", ""), part("", "x.replace(/`/g, '')"), part("", "")}},
		{name: "quotes inside a class", src: "const q = (x: string) => `${x.replace(/['\"]/g, '')}`\n",
			want: []litPart{part("", ""), part("", "x.replace(/['\"]/g, '')"), part("", "")}},
		// the start and the keyword tail carry a quote inside the regex:
		// the arm's two clauses are the only thing that reads them (a bare
		// /a/ lexes the same with or without the arm: M6b, M6c).
		{name: "a regex at the start of the block", src: "const r = (x: string) => `${/'/.test(x) ? 'y' : 'n'}`\n",
			want: []litPart{part("", ""), part("", "/'/.test(x) ? 'y' : 'n'"), part("", "")}},
		{name: "a regex after a keyword tail", src: "const k = (x: unknown) => `${typeof /'/ === 'object' ? 'y' : 'n'}`\n",
			want: []litPart{part("", ""), part("", "typeof /'/ === 'object' ? 'y' : 'n'"), part("", "")}},
		{name: "a division stays a division", src: "const d = (a: number, b: number) => `${a / b}`\n",
			want: []litPart{part("", ""), part("", "a / b"), part("", "")}},
		{name: "a division after a closing bracket", src: "const e = (x: { a: number }) => `${(x.a) / 2}`\n",
			want: []litPart{part("", ""), part("", "(x.a) / 2"), part("", "")}},
		{name: "a slash that does not scan whole is division", src: "const s = (a: number) => `${a /\n 2}`\n",
			want: []litPart{part("", ""), part("", "a /\n 2"), part("", "")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := templateParts(t, tc.src)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parts = %+v\n  want %+v", got, tc.want)
			}
		})
	}

	// The drift signal the arm protects: a path literal AFTER the escaper
	// in the same script is still read as a call site.
	src := "const rsqlQuote = (v: string) => `'${v.replace(/\\\\/g, '\\\\\\\\').replace(/'/g, \"\\\\'\")}'`\n" +
		"export const load = (p: string) => api(`/api/v1/projects/${p}/widgets?filter=${rsqlQuote('a')}`)\n"
	uses := extractFromFile(src, "synthetic.ts")
	if len(uses) != 1 || len(uses[0].shapes) != 1 || shapeKey(uses[0].shapes[0]) != "api/v1/projects/*/widgets" || uses[0].line != 2 || uses[0].method != "GET" {
		t.Errorf("the path literal after the escaper: got %+v; want one GET use api/v1/projects/*/widgets at line 2", uses)
	}

	// The two real files the ledger named: the escaper is ONE literal.
	for _, rel := range []string{
		filepath.Join("..", "..", "web", "src", "components", "report", "ComposedResultDetail.vue"),
		filepath.Join("..", "..", "web", "src", "views", "CompareModeView.vue"),
	} {
		rel := rel
		t.Run(filepath.Base(rel), func(t *testing.T) {
			raw, err := os.ReadFile(rel) //nolint:gosec // G304: a path of the test's own list, a file of the repository's web sources; G122: no network client writes it (fix-lint-gosec, R-LG-4, R-LG-5)
			if err != nil {
				t.Fatal(err)
			}
			scriptRe := regexp.MustCompile(`(?s)<script[^>]*>(.*?)</script>`)
			m := scriptRe.FindAllStringSubmatchIndex(string(raw), -1)
			if len(m) == 0 {
				t.Fatalf("%s: no script block", rel)
			}
			body := string(raw[m[len(m)-1][2]:m[len(m)-1][3]])
			baseLine := 1 + strings.Count(string(raw)[:m[len(m)-1][2]], "\n")
			at := strings.Index(body, "replace(/'/g")
			if at < 0 {
				t.Fatalf("%s: the escaper's regex is gone; repin this test to the file's current shape", rel)
			}
			wantLine := baseLine + strings.Count(body[:at], "\n")
			var got []litPart
			var gotLine int
			for _, tok := range lexJS(body, filepath.Base(rel)) {
				if tok.kind == tokLiteral && tok.lit.isTpl && strings.HasPrefix(tok.lit.raw, "`'${v.replace(/\\\\/g") {
					got, gotLine = tok.lit.parts, tok.lit.line
				}
			}
			want := []litPart{part("'", ""), part("", escaperInterp), part("'", "")}
			if !reflect.DeepEqual(got, want) || gotLine != wantLine {
				t.Fatalf("%s: the escaper's template at line %d read as %+v (line %d); want %+v: the interpolation whole, the template closed at its own backtick", rel, wantLine, got, gotLine, want)
			}
		})
	}
}

func truncateFor(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
