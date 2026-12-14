// Result-description HTML handling (openspec add-case-descriptions-
// versions): the server-side sanitizer + html→markdown extraction for
// descriptionHtml sources.
//
// THE LAW: the sanitizer belongs SERVER-SIDE because the STORED
// html→text extraction must never trust the raw html — a result file
// is untrusted upload content. The allowlist is GitLab-style (the
// surface Allure's descriptionHtml imitates): a fixed element
// vocabulary, per-element attribute vocabulary, URL schemes gated,
// unknown elements UNWRAPPED (their inner text survives, the tag does
// not — loofah/GitLab semantics), and code-bearing elements
// (script/style/…) dropped WITH their content. The frontend renderer
// decision is unchanged and out of scope here: this pass produces the
// stored MARKDOWN (the description column is markdown by spec); it
// never emits html.
//
// Stdlib-only by design (no new dependency): a strict lexer over the
// token grammar (tags, attributes with quoted values, comments,
// raw-text elements) — NOT a forgiving browser parser. Anything the
// lexer cannot read as a well-formed token is TEXT, and text can only
// ever land in the output as markdown text.
package model

import (
	"html"
	"strings"
)

// deschtmlElements is the element allowlist (GitLab's description-ish
// vocabulary). Everything not listed is unwrapped: the tag disappears,
// its children keep flowing.
var deschtmlElements = map[string]bool{
	"a": true, "abbr": true, "b": true, "blockquote": true, "br": true,
	"code": true, "dd": true, "del": true, "details": true, "div": true,
	"dl": true, "dt": true, "em": true, "h1": true, "h2": true, "h3": true,
	"h4": true, "h5": true, "h6": true, "hr": true, "i": true, "img": true,
	"ins": true, "kbd": true, "li": true, "ol": true, "p": true, "pre": true,
	"q": true, "rp": true, "rt": true, "ruby": true, "s": true, "samp": true,
	"small": true, "span": true, "strong": true, "sub": true, "summary": true,
	"sup": true, "table": true, "tbody": true, "td": true, "tfoot": true,
	"th": true, "thead": true, "tr": true, "ul": true, "var": true,
}

// deschtmlDropContent elements never contribute anything — their
// CONTENT is code or foreign markup, not description text.
var deschtmlDropContent = map[string]bool{
	"script": true, "style": true, "iframe": true, "object": true,
	"embed": true, "noscript": true, "svg": true, "math": true,
	"template": true, "title": true, "head": true, "frameset": true,
	"applet": true, "form": true, "input": true, "button": true,
	"select": true, "textarea": true, "video": true, "audio": true,
	"canvas": true, "link": true, "meta": true, "base": true,
}

// deschtmlURLAttr is the attribute vocabulary that can carry a URL,
// per element. Every other attribute is dropped — the markdown output
// has room for exactly one URL per link/image.
var deschtmlURLAttr = map[string]string{
	"a":   "href",
	"img": "src",
}

// deschtmlSchemes is the URL scheme allowlist (lowercased). Relative
// URLs (no scheme) pass; every other scheme is dropped — the element
// survives with its text, its dangerous href does not.
var deschtmlSchemes = map[string]bool{
	"http": true, "https": true, "mailto": true,
}

// deschtmlToken is one lexed token.
type deschtmlToken struct {
	kind        int // deschtmlText | deschtmlStart | deschtmlEnd
	name        string
	attrs       map[string]string
	text        string
	selfClosing bool // "<x/>" form: the element never has separate content
}

// deschtmlVoid elements have no closing tag by HTML grammar (input,
// meta, link, …): they are skipped AS A TAG ONLY — waiting for a close
// that never comes would swallow the rest of the document (the review's
// fix 1: a GitLab task list's <input> checkboxes ate every list item
// after the first, and a stray <meta> ate everything).
var deschtmlVoid = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"param": true, "source": true, "track": true, "wbr": true,
}

const (
	deschtmlText = iota
	deschtmlStart
	deschtmlEnd
)

// deschtmlexHTML tokenizes src. Tolerant: anything unreadable as a
// tag/comment becomes text. It does NOT decode entities (the converter
// decodes at emission).
func deschtmlexHTML(src string) []deschtmlToken {
	var out []deschtmlToken
	i := 0
	for i < len(src) {
		lt := strings.IndexByte(src[i:], '<')
		if lt < 0 {
			out = append(out, deschtmlToken{kind: deschtmlText, text: src[i:]})
			return out
		}
		if lt > 0 {
			out = append(out, deschtmlToken{kind: deschtmlText, text: src[i : i+lt]})
		}
		i += lt
		tok, next := deschtmlLexTag(src, i)
		if next <= i {
			// '<' with nothing readable after it: a literal character.
			out = append(out, deschtmlToken{kind: deschtmlText, text: "<"})
			i++
			continue
		}
		if tok != nil {
			out = append(out, *tok)
		}
		i = next
	}
	return out
}

// deschtmlLexTag reads one markup construct at '<'. Returns (token,
// next-index); a nil token means the construct was skipped (comment,
// doctype) — the caller still advances. next <= at means "unreadable".
func deschtmlLexTag(src string, at int) (*deschtmlToken, int) {
	rest := src[at:]
	if strings.HasPrefix(rest, "<!--") {
		if end := strings.Index(rest[4:], "-->"); end >= 0 {
			return nil, at + 4 + end + 3
		}
		return nil, len(src) // unterminated comment: the rest is comment
	}
	if strings.HasPrefix(rest, "<!") || strings.HasPrefix(rest, "<?") {
		if end := strings.IndexByte(rest, '>'); end >= 0 {
			return nil, at + end + 1
		}
		return nil, len(src)
	}
	end := false
	p := 1
	if p < len(rest) && rest[p] == '/' {
		end = true
		p++
	}
	start := p
	for p < len(rest) && isASCIILetterOrDigit(rest[p]) {
		p++
	}
	name := strings.ToLower(rest[start:p])
	if name == "" {
		return nil, at // no tag name: unreadable
	}
	if end {
		// End tags carry no attributes — skip to the '>' and return
		// (the old fall-through mis-read them as unterminated tags and
		// swallowed the REST OF THE DOCUMENT; every close tag ate its
		// siblings).
		if gt := strings.IndexByte(rest[p:], '>'); gt >= 0 {
			return &deschtmlToken{kind: deschtmlEnd, name: name}, at + p + gt + 1
		}
		return nil, len(src)
	}
	attrs := map[string]string{}
	// Attribute scan (start tags only).
	for !end && p < len(rest) {
		for p < len(rest) && isDescHTMLSpace(rest[p]) {
			p++
		}
		if p >= len(rest) {
			// Unterminated tag: degrade the REST OF THE SOURCE to text —
			// never swallow it silently (the review fix-1 family: a
			// truncated upload must not eat the whole description).
			return &deschtmlToken{kind: deschtmlText, text: html.UnescapeString(rest)}, len(src)
		}
		if rest[p] == '>' {
			return &deschtmlToken{kind: tokenKind(end), name: name, attrs: attrs}, at + p + 1
		}
		if rest[p] == '/' && p+1 < len(rest) && rest[p+1] == '>' {
			return &deschtmlToken{kind: tokenKind(end), name: name, attrs: attrs, selfClosing: true}, at + p + 2
		}
		// Attribute name.
		as := p
		for p < len(rest) && !isDescHTMLSpace(rest[p]) && rest[p] != '=' && rest[p] != '>' {
			p++
		}
		aname := strings.ToLower(rest[as:p])
		aval := ""
		if p < len(rest) && rest[p] == '=' {
			p++
			if p < len(rest) && (rest[p] == '"' || rest[p] == '\'') {
				q := rest[p]
				p++
				vs := p
				for p < len(rest) && rest[p] != q {
					p++
				}
				aval = rest[vs:p]
				if p < len(rest) {
					p++ // closing quote
				}
			} else {
				vs := p
				for p < len(rest) && !isDescHTMLSpace(rest[p]) && rest[p] != '>' {
					p++
				}
				aval = rest[vs:p]
			}
		}
		if aname != "" {
			attrs[aname] = html.UnescapeString(aval)
		}
	}
	// Ran out of source inside the tag (e.g. an unterminated attribute
	// quote): degrade to text, same as above.
	return &deschtmlToken{kind: deschtmlText, text: html.UnescapeString(rest)}, len(src)
}

func tokenKind(end bool) int {
	if end {
		return deschtmlEnd
	}
	return deschtmlStart
}

func isASCIILetterOrDigit(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func isDescHTMLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

// sanitizeDescHTMLURL gates one attribute URL: allowlisted schemes and
// relative references pass (markdown-renderable), everything else
// reads as absent. The scheme test runs on the text BEFORE any ':' —
// entities were already decoded at lex time, so `java&#115;cript:`
// shapes arrive here as real characters and fail the gate honestly.
func sanitizeDescHTMLURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ""
	}
	if i := strings.IndexByte(u, ':'); i >= 0 {
		scheme := strings.ToLower(u[:i])
		if !deschtmlSchemes[scheme] {
			return ""
		}
	}
	if strings.HasPrefix(u, "//") {
		return "" // protocol-relative: no honest scheme to vouch for
	}
	// Markdown link targets cannot carry ')' unescaped; drop anything
	// that would break out of the (...) form.
	if strings.ContainsAny(u, "() \t\r\n") {
		return ""
	}
	return u
}

// deschtmlConverter is the markdown extraction state.
type deschtmlConverter struct {
	b        strings.Builder
	lineHead bool // at line start (block markers stay flush)
	pre      bool // inside <pre>: content buffers verbatim until </pre>
	preBuf   strings.Builder
	link     string // open <a href>: the text until </a> wraps in it
}

// HTMLDescriptionToMarkdown converts one descriptionHtml payload into
// the stored markdown: sanitize (allowlist) + extract, one pass. The
// output never contains html tags — only markdown structure and text.
func HTMLDescriptionToMarkdown(raw string) string {
	toks := deschtmlexHTML(raw)
	c := &deschtmlConverter{lineHead: true}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch t.kind {
		case deschtmlText:
			c.text(html.UnescapeString(t.text))
		case deschtmlStart:
			if deschtmlDropContent[t.name] {
				if t.selfClosing || deschtmlVoid[t.name] {
					// void/self-closed: the tag alone is gone; bare
					// continue lets the loop's i++ land on the NEXT
					// token (an i++ here would eat it — the same
					// off-by-one the close-tag skip once had).
					continue
				}
				// Skip until the matching close tag — the content of a
				// dropped element contributes NOTHING. The -1 compensates
				// the loop's i++ so the token AFTER the close survives
				// (the skip once ate it: every dropped element swallowed
				// its next sibling).
				i = deschtmlSkipElement(toks, i) - 1
				continue
			}
			c.startTag(t)
		case deschtmlEnd:
			c.endTag(t.name)
		}
	}
	return strings.TrimSpace(c.b.String())
}

// deschtmlSkipElement advances past one dropped element (from its
// start token, inclusive) — returns the index AFTER its close token.
func deschtmlSkipElement(toks []deschtmlToken, at int) int {
	name := toks[at].name
	depth := 1
	i := at + 1
	for i < len(toks) {
		switch toks[i].kind {
		case deschtmlStart:
			if toks[i].name == name {
				depth++
			}
		case deschtmlEnd:
			if toks[i].name == name {
				depth--
				if depth == 0 {
					return i + 1
				}
			}
		}
		i++
	}
	return len(toks) // never closed: everything after is inside it
}

// deschtmlBlocks are the elements that end the current line when they
// open (and again when they close).
var deschtmlBlocks = map[string]bool{
	"p": true, "div": true, "summary": true, "details": true, "table": true,
	"tbody": true, "thead": true, "tfoot": true, "dl": true, "ol": true,
	"ul": true, "dt": true, "dd": true, "li": true, "tr": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"blockquote": true,
}

// startTag renders one allowed element's markdown contribution.
// Unlisted elements are unwrapped: nothing emitted, children flow.
func (c *deschtmlConverter) startTag(t deschtmlToken) {
	if c.pre && t.name != "pre" {
		return // inside <pre>: everything but text is literal
	}
	if !deschtmlElements[t.name] {
		return // unwrapped
	}
	switch t.name {
	case "br":
		c.newline()
		return
	case "hr":
		c.newline()
		c.marker("---")
		c.newline()
		return
	case "pre":
		c.pre, c.preBuf = true, strings.Builder{}
		return
	case "a":
		// The markdown link form: [ opens at the anchor, ](url) closes
		// it. A dropped href (bad scheme) unwraps to plain text — the
		// link text survives, the dangerous URL does not.
		c.link = sanitizeDescHTMLURL(t.attrs[deschtmlURLAttr["a"]])
		if c.link != "" {
			c.marker("[")
		}
		return
	case "img":
		src := sanitizeDescHTMLURL(t.attrs[deschtmlURLAttr["img"]])
		if src == "" {
			return // no safe URL: the image contributes nothing
		}
		c.text("![" + t.attrs["alt"] + "](" + src + ")")
		return
	case "li":
		c.newline()
		c.marker("- ")
		return
	case "dd":
		c.newline()
		c.marker("  ") // definition body: indented under the term
		return
	case "h1", "h2", "h3", "h4", "h5", "h6":
		c.newline()
		c.marker(strings.Repeat("#", int(t.name[1]-'0')) + " ")
		return
	case "blockquote":
		c.newline()
		c.marker("> ")
		return
	case "strong", "b":
		c.marker("**")
	case "em", "i", "cite":
		c.marker("*")
	case "del", "s":
		c.marker("~~")
	case "ins", "u":
		c.marker("_") // underline has no markdown: emphasis is the honest neighbor
	case "code", "kbd", "samp", "var":
		c.marker("`")
	case "q":
		c.marker("\"")
	case "td", "th":
		// A cell's content is fenced with a separator on BOTH sides of
		// the row: "<td>Step</td><td>Expected</td>" reads
		// "| Step | Expected |" — never the glued "StepExpected" (fix 3).
		c.cell()
	default:
		// Block-boundary elements without their own marker: softline —
		// directly after a li/blockquote marker the wrapper JOINS the
		// line (fix 3), elsewhere it breaks it.
		if deschtmlBlocks[t.name] {
			c.softline()
		}
	}
}

// endTag closes the markdown contribution of one allowed element.
func (c *deschtmlConverter) endTag(name string) {
	if c.pre && name != "pre" {
		return // inside <pre>: everything but text is literal
	}
	if !deschtmlElements[name] {
		return
	}
	switch name {
	case "pre":
		// The fence outgrows any backtick run inside the content (fix 3b:
		// stray ``` in a code sample used to terminate the fence early
		// and leak the rest of the description as pseudo-markup).
		content := c.preBuf.String()
		fence := strings.Repeat("`", maxDescHTMLBacktickRun(content)+1)
		if len(fence) < 3 {
			fence = "```"
		}
		c.newline()
		c.marker(fence)
		c.newline()
		c.marker(strings.TrimRight(content, "\n"))
		c.newline()
		c.marker(fence)
		c.newline()
		c.pre = false
	case "a":
		if c.link != "" {
			c.marker("](" + c.link + ")")
			c.link = ""
		}
	case "strong", "b":
		c.marker("**")
	case "em", "i", "cite":
		c.marker("*")
	case "del", "s":
		c.marker("~~")
	case "ins", "u":
		c.marker("_")
	case "code", "kbd", "samp", "var":
		c.marker("`")
	case "q":
		c.marker("\"")
	case "td", "th":
		c.cellEnd()
	default:
		if deschtmlBlocks[name] {
			c.softline()
		}
	}
}

// text appends description text; whitespace collapses outside pre
// (html semantics: any run of spaces/tabs/newlines is one space —
// including at token boundaries, so the space between `</i> <em>`
// survives and a literal '<' mid-line keeps its surrounding spaces).
func (c *deschtmlConverter) text(s string) {
	if s == "" {
		return
	}
	if c.pre {
		c.preBuf.WriteString(s)
		return
	}
	ws := func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == '\f' || r == '\v'
	}
	// endsWS: the line is closed (empty) or already ends in whitespace —
	// no second space is ever appended.
	endsWS := func() bool {
		b := c.b.String()
		if b == "" {
			return true
		}
		last := b[len(b)-1]
		return last == ' ' || last == '\n'
	}
	runes := []rune(s)
	leadWS := len(runes) > 0 && ws(runes[0])
	trailWS := len(runes) > 0 && ws(runes[len(runes)-1])
	// Body: internal whitespace runs collapse to single spaces; the
	// ends are handled by the lead/trail rules below.
	var body []rune
	inSpace := false
	for _, r := range runes {
		if ws(r) {
			inSpace = true
			continue
		}
		if inSpace && len(body) > 0 {
			body = append(body, ' ')
		}
		inSpace = false
		body = append(body, r)
	}
	// Leading space survives only mid-line onto an unspaced end; at a
	// line head block markers must stay flush.
	if leadWS && !c.lineHead && !endsWS() {
		c.b.WriteString(" ")
	}
	if len(body) > 0 {
		c.b.WriteString(string(body))
		c.lineHead = false
	}
	if trailWS && len(body) > 0 && !endsWS() {
		c.b.WriteString(" ")
	}
}

// cell opens one table cell: "| " at a row start, nothing between
// cells (the previous cellEnd already placed the separator).
func (c *deschtmlConverter) cell() {
	b := c.b.String()
	if i := strings.LastIndexByte(b, '\n'); i == len(b)-1 || b == "" {
		c.marker("| ")
	}
}

// cellEnd closes one table cell with the GFM separator.
func (c *deschtmlConverter) cellEnd() {
	c.marker("| ")
}

// maxDescHTMLBacktickRun returns the longest backtick run in s.
func maxDescHTMLBacktickRun(s string) int {
	best, cur := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == '`' {
			cur++
			if cur > best {
				best = cur
			}
		} else {
			cur = 0
		}
	}
	return best
}

// marker appends a structural marker verbatim (no whitespace collapse).
func (c *deschtmlConverter) marker(s string) {
	if s == "" {
		return
	}
	c.b.WriteString(s)
	c.lineHead = strings.HasSuffix(s, "\n")
}

// softline ends the current line UNLESS it still holds only block
// markers ("> ", "- ", "# ", "|"): a wrapper element opening directly
// after a marker joins the marker's line — "<li><p>x</p></li>" is the
// list ITEM "- x", never "- \nx" (review fix 3).
func (c *deschtmlConverter) softline() {
	b := c.b.String()
	i := strings.LastIndexByte(b, '\n')
	line := b[i+1:]
	if line == "" {
		c.newline() // already broken: newline()'s own dedup decides the blank
		return
	}
	for _, r := range line {
		switch r {
		case ' ', '>', '-', '|', '#':
			continue // marker characters only: the line is still "open"
		}
		c.newline() // real content on the line: a normal break
		return
	}
	// marker-only line: keep it open, no newline
}

// newline ends the current line (at most one blank line between blocks).
func (c *deschtmlConverter) newline() {
	s := c.b.String()
	if s == "" || strings.HasSuffix(s, "\n\n") {
		return
	}
	c.b.WriteString("\n")
	c.lineHead = true
}

// EffectiveResultDescription picks one result's stored description:
// the PLAIN description wins when present — it is the markdown SOURCE,
// byte-exact what the adapter's author wrote, so storing anything else
// makes every report import lossy while the exact markdown sits right
// there. descriptionHtml is the RENDERED form: it converts (sanitized,
// server-side) ONLY when it is the sole source. (The report UI shows
// html over plain — a RENDERING convention; storage keeps the source.)
func EffectiveResultDescription(description, descriptionHTML string) string {
	if strings.TrimSpace(description) != "" {
		return description
	}
	return HTMLDescriptionToMarkdown(descriptionHTML)
}
