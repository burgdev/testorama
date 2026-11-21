package triage

// categories.go — the Allure categories import (openspec
// add-categories-import, the owner's ask verbatim: "Yes using
// categories.json (I think for allure 3 it can also be js?) should be
// added, but optional. Per default on, but can be disabled in the
// settings.."). The INGEST seam hands this file the STORED RAW
// categories file of a committed batch (categories.json — an allure2
// context file — plus the .js/.mjs/.cjs spellings); everything here is
// best-effort: a refusal, a warning, or a settings-off NEVER fails the
// import.
//
// READER (task 1). Two shapes, both read STATICALLY:
//
//   - Allure 2's categories.json: an array of {name, messageRegex,
//     traceRegex, matchedStatuses, flaky}. Java's CategoriesPlugin
//     matches Pattern.compile(regex, DOTALL).matcher(text).matches() —
//     FULL match, case-sensitive, on the ANSI-stripped raw text; a null
//     regex side is a wildcard and empty matchedStatuses match any
//     status.
//   - Allure 3's config shape: categories: CategoryRule[] (or
//     {rules: [...]}) with matchers objects — {statuses, message,
//     trace, flaky, labels, transitions, environments} where strings
//     become regexes and matching is JS .test() — FIND semantics.
//     Function/expression/array matchers are dynamic by definition:
//     warn and skip.
//
// The .js variant is parsed by a tiny static tokenizer (strings, regex
// literals, numbers, booleans, null, nested object/array literals,
// trailing commas, comments) — NEVER executed. Anything dynamic (a
// computed export, an interpolated template, a function matcher,
// require()) parses to a dynamic sentinel: the entry (or the whole
// file, when the export itself is dynamic) warns and skips. This is
// the security law: arbitrary JS execution is refused.
//
// ADAPTATION (the engine's laws, stated honestly). Our override engine
// matches FIND-style over preNormalize'd halfway forms (per-line trim,
// LOWERCASE, quote-strip, whitespace collapse — signature.go), not
// Allure's raw case-sensitive text. The seeded draft therefore adapts
// each pattern so the eventual born override behaves like the category
// promised:
//
//   - v2 patterns anchor as (?i)(?s)^(?:src)$ — the anchor carries
//     Java's full-match, (?s) its DOTALL, and (?i) the halfway form's
//     lowercasing (wild lowercase patterns from the wild stay live).
//   - v3 patterns keep find semantics (no anchor) and gain (?i) for
//     the same reason; regex-literal flags map (s→(?s), m→(?m)).
//
// SEEDING (task 2). kind='category' rows on triage_suggestions — the
// category NAME as title, the adapted regexes as the persisted DRAFT
// pair (the lifecycle S4 columns), the first matching failure as the
// sample/result anchor. Idempotence: its OWN unique index —
// (project, title, draft pair) over ALL states (uq_suggestions_category,
// migration 00006) — re-importing the same report, a noop re-upload, or
// a new run from the same suite never duplicates; a CONFIRMED row
// never re-mints either (the pattern lives on the defect now). The
// match is BOUNDED to the importing run's failed/broken results —
// never a historical scan (the convergence pass after a confirm is the
// existing retriage machinery, kicked by the human's action, not by
// import).
//
// SETTING (task 3). import.categories, default ON, resolved project >
// global (the settings planes' law), never user-overridable. OFF skips
// the file entirely.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// ImportCategoriesSetting is the settings key on BOTH planes (project
// row + global row, same name — the cases.version_label law). The
// query package mirrors the key for shape validation (the two packages
// cannot import each other); keep the two spellings in lockstep.
const ImportCategoriesSetting = "import.categories"

// categoriesImportActor stamps draft_by on seeded rows (the queue's
// provenance line: the draft was written by the import, not a human).
const categoriesImportActor = "system:categories-import"

// --- the static .js tokenizer ----------------------------------------------

// jsRegex is a regex literal lifted verbatim from a .js module
// (/source/flags) — kept distinct from strings so v3 matchers can map
// their flags.
type jsRegex struct {
	source, flags string
}

// dynamicVal is the tokenizer's sentinel for anything not statically
// parseable (identifiers, calls, arrows, interpolated templates): the
// reader warns and skips, it never executes.
type dynamicVal struct{}

// jsParser walks the module source once.
type jsParser struct {
	src string
	pos int
}

// parseJSCategories scans the module's top level STATICALLY: only
// trivia, simple declarations with STATIC initializers, and the one
// export statement are tolerated — any other top-level code (an
// expression statement, a call, an IIFE, a dynamic initializer) means
// the module runs side effects on load, and the whole file refuses:
// parses nothing, executes nothing. The export's value itself must be
// a static literal (defineConfig(V) unwraps).
func parseJSCategories(content []byte) (any, []string) {
	src := string(content)
	p := &jsParser{src: src}
	for {
		if err := p.skipTrivia(); err != nil {
			return nil, []string{"categories.js: " + err.Error()}
		}
		if p.pos >= len(p.src) {
			return nil, []string{"categories.js: no module.exports / export default export found; nothing seeded"}
		}
		switch {
		case p.atWord("const") || p.atWord("let") || p.atWord("var"):
			kw := "const"
			switch {
			case p.atWord("let"):
				kw = "let"
			case p.atWord("var"):
				kw = "var"
			}
			p.pos += len(kw)
			// skip the declarator names
			for p.pos < len(p.src) && (isIdentByte(p.src[p.pos]) || p.src[p.pos] == ',' || p.src[p.pos] == ' ') {
				p.pos++
			}
			if p.peek() != '=' {
				return nil, []string{"categories.js: a declaration without a static initializer; nothing seeded"}
			}
			p.pos++
			val, err := p.parseValue()
			if err != nil {
				return nil, []string{"categories.js: a declaration's initializer is not a static literal (" + err.Error() + "); nothing executed, nothing seeded"}
			}
			if _, dyn := val.(dynamicVal); dyn {
				return nil, []string{"categories.js: a declaration's initializer is computed at runtime; refusing to execute anything, nothing seeded"}
			}
			p.skipStmtEnd()
		case p.atWord("module.exports") || p.atWord("export default") || p.atWord("export const categories"):
			marker := "module.exports"
			switch {
			case p.atWord("export default"):
				marker = "export default"
			case p.atWord("export const categories"):
				marker = "export const categories"
			}
			p.pos += len(marker)
			if err := p.skipTrivia(); err != nil {
				return nil, []string{"categories.js: " + err.Error()}
			}
			// `module.exports = V` / `export const categories = V`
			// carry an `=`; `export default V` does not.
			if marker != "export default" {
				if p.peek() != '=' {
					return nil, []string{"categories.js: malformed export; nothing seeded"}
				}
				p.pos++
			}
			val, err := p.parseValue()
			if err != nil {
				return nil, []string{"categories.js: the exported value is not a static literal (" + err.Error() + "); nothing executed, nothing seeded"}
			}
			if _, dyn := val.(dynamicVal); dyn {
				return nil, []string{"categories.js: the exported value is computed at runtime; refusing to execute anything, nothing seeded"}
			}
			// only trivia may follow the export
			p.skipStmtEnd()
			if err := p.skipTrivia(); err != nil || p.pos < len(p.src) {
				if p.pos < len(p.src) {
					return nil, []string{"categories.js: code after the export statement — a module with side effects refuses wholesale; nothing executed, nothing seeded"}
				}
				if err != nil {
					return nil, []string{"categories.js: " + err.Error()}
				}
			}
			return val, nil
		default:
			return nil, []string{"categories.js: top-level side-effect code (only static declarations and the export are tolerated); nothing executed, nothing seeded"}
		}
	}
}

// atWord reports whether the parser sits at marker as a standalone
// word.
func (p *jsParser) atWord(marker string) bool {
	if !strings.HasPrefix(p.src[p.pos:], marker) {
		return false
	}
	before := p.pos == 0 || !isIdentByte(p.src[p.pos-1])
	after := p.pos+len(marker) >= len(p.src) || !isIdentByte(p.src[p.pos+len(marker)])
	return before && after
}

// skipStmtEnd consumes an optional semicolon.
func (p *jsParser) skipStmtEnd() {
	if p.peek() == ';' {
		p.pos++
	}
}

func isIdentByte(b byte) bool {
	return b == '_' || b == '$' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
}

func (p *jsParser) peek() byte {
	if p.pos < len(p.src) {
		return p.src[p.pos]
	}
	return 0
}

// skipTrivia consumes whitespace and comments.
func (p *jsParser) skipTrivia() error {
	for p.pos < len(p.src) {
		switch c := p.src[p.pos]; {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			p.pos++
		case c == '/' && strings.HasPrefix(p.src[p.pos:], "//"):
			if end := strings.IndexByte(p.src[p.pos:], '\n'); end >= 0 {
				p.pos += end + 1
			} else {
				p.pos = len(p.src)
			}
		case c == '/' && strings.HasPrefix(p.src[p.pos:], "/*"):
			end := strings.Index(p.src[p.pos+2:], "*/")
			if end < 0 {
				return errors.New("unterminated comment")
			}
			p.pos += end + 4
		default:
			return nil
		}
	}
	return nil
}

// parseValue parses one statically-parseable JSON-like value at pos.
// Identifiers resolve to true/false/null, the defineConfig(V) wrapper
// unwraps to V, and every other dynamic expression becomes dynamicVal.
func (p *jsParser) parseValue() (any, error) {
	if err := p.skipTrivia(); err != nil {
		return nil, err
	}
	if p.pos >= len(p.src) {
		return nil, errors.New("unexpected end of file")
	}
	switch c := p.src[p.pos]; {
	case c == '{':
		return p.parseObject()
	case c == '[':
		return p.parseArray()
	case c == '"' || c == '\'' || c == '`':
		return p.parseString()
	case c == '/':
		return p.parseRegex()
	case c == '-' || c >= '0' && c <= '9':
		return p.parseNumber()
	case isIdentByte(c):
		start := p.pos
		for p.pos < len(p.src) && isIdentByte(p.src[p.pos]) {
			p.pos++
		}
		word := p.src[start:p.pos]
		switch word {
		case "true":
			return true, nil
		case "false":
			return false, nil
		case "null":
			return nil, nil
		}
		// The documented config wrapper unwraps to its argument; any
		// other identifier expression is dynamic (computed, a call, an
		// import) — skip its balanced region, never execute it.
		save := p.pos
		if err := p.skipTrivia(); err != nil {
			return nil, err
		}
		if word == "defineConfig" && p.peek() == '(' {
			p.pos++ // consume (
			inner, err := p.parseValue()
			if err != nil {
				return nil, err
			}
			if err := p.skipTrivia(); err != nil {
				return nil, err
			}
			if p.peek() != ')' {
				return nil, errors.New("defineConfig(…) argument is not a single value")
			}
			p.pos++
			return inner, nil
		}
		p.pos = save
		if err := p.skipDynamic(); err != nil {
			return nil, err
		}
		return dynamicVal{}, nil
	case c == '(' || c == '!' || c == '+' || c == '~' || c == '.' || c == '<' || c == '&':
		// a parenthesized/arrow/prefixed expression at a value position
		// is dynamic (computed at runtime): skip its balanced region,
		// never execute it.
		if err := p.skipDynamic(); err != nil {
			return nil, err
		}
		return dynamicVal{}, nil
	default:
		return nil, fmt.Errorf("unexpected %q at offset %d", string(c), p.pos)
	}
}

// parseObject parses an object literal (unquoted keys and trailing
// commas tolerated — JSON-compatible module shape, JS spellings).
func (p *jsParser) parseObject() (any, error) {
	p.pos++ // {
	out := map[string]any{}
	for {
		if err := p.skipTrivia(); err != nil {
			return nil, err
		}
		if p.peek() == '}' {
			p.pos++
			return out, nil
		}
		if p.pos >= len(p.src) {
			return nil, errors.New("unterminated object")
		}
		var key string
		if c := p.peek(); c == '"' || c == '\'' {
			v, err := p.parseString()
			if err != nil {
				return nil, err
			}
			key, _ = v.(string)
		} else if isIdentByte(c) {
			start := p.pos
			for p.pos < len(p.src) && isIdentByte(p.src[p.pos]) {
				p.pos++
			}
			key = p.src[start:p.pos]
		} else {
			return nil, fmt.Errorf("bad object key at offset %d", p.pos)
		}
		if err := p.skipTrivia(); err != nil {
			return nil, err
		}
		if p.peek() != ':' {
			return nil, fmt.Errorf("expected : after key %q", key)
		}
		p.pos++
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		out[key] = val
		if err := p.skipTrivia(); err != nil {
			return nil, err
		}
		switch p.peek() {
		case ',':
			p.pos++
		case '}':
		default:
			return nil, fmt.Errorf("expected , or } in object after key %q", key)
		}
	}
}

// parseArray parses an array literal (trailing commas tolerated).
func (p *jsParser) parseArray() (any, error) {
	p.pos++ // [
	var out []any
	for {
		if err := p.skipTrivia(); err != nil {
			return nil, err
		}
		if p.peek() == ']' {
			p.pos++
			return out, nil
		}
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		out = append(out, val)
		if err := p.skipTrivia(); err != nil {
			return nil, err
		}
		switch p.peek() {
		case ',':
			p.pos++
		case ']':
		default:
			return nil, fmt.Errorf("expected , or ] in array at offset %d", p.pos)
		}
	}
}

// parseString parses any quoted JS string. Backticks with ${…}
// interpolation are dynamic (computed at runtime).
func (p *jsParser) parseString() (any, error) {
	quote := p.src[p.pos]
	p.pos++
	var b strings.Builder
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch c {
		case '\\':
			if p.pos+1 >= len(p.src) {
				return nil, errors.New("unterminated escape")
			}
			e := p.src[p.pos+1]
			p.pos += 2
			switch e {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'v':
				b.WriteByte('\v')
			case '0':
				b.WriteByte(0)
			case '\n':
				// line continuation: nothing
			case 'x':
				if p.pos+2 > len(p.src) {
					return nil, errors.New("bad \\x escape")
				}
				b.WriteByte(p.src[p.pos]) // two hex digits kept verbatim (rare; fail-safe)
				b.WriteByte(p.src[p.pos+1])
				p.pos += 2
			case 'u':
				if p.pos+4 > len(p.src) {
					return nil, errors.New("bad \\u escape")
				}
				for k := 0; k < 4; k++ {
					b.WriteByte(p.src[p.pos+k])
				}
				p.pos += 4
			default:
				b.WriteByte(e)
			}
		case quote:
			p.pos++
			return b.String(), nil
		case '`':
			if quote == '`' && strings.HasPrefix(p.src[p.pos:], "${") {
				// interpolation: skip to the closing } and mark dynamic
				if err := p.skipDynamic(); err != nil {
					return nil, err
				}
				return dynamicVal{}, nil
			}
			b.WriteByte(c)
			p.pos++
		default:
			b.WriteByte(c)
			p.pos++
		}
	}
	return nil, errors.New("unterminated string")
}

// parseRegex parses a /regex/flags literal at a VALUE position.
func (p *jsParser) parseRegex() (any, error) {
	p.pos++ // /
	var b strings.Builder
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '\n' {
			return nil, errors.New("unterminated regex literal")
		}
		if c == '\\' && p.pos+1 < len(p.src) {
			b.WriteByte(c)
			b.WriteByte(p.src[p.pos+1])
			p.pos += 2
			continue
		}
		if c == '/' {
			p.pos++
			flagsStart := p.pos
			for p.pos < len(p.src) && isIdentByte(p.src[p.pos]) && p.src[p.pos] != '"' && p.src[p.pos] != '\'' {
				p.pos++
			}
			return jsRegex{source: b.String(), flags: p.src[flagsStart:p.pos]}, nil
		}
		b.WriteByte(c)
		p.pos++
	}
	return nil, errors.New("unterminated regex literal")
}

// parseNumber parses a decimal literal.
func (p *jsParser) parseNumber() (any, error) {
	start := p.pos
	if p.peek() == '-' {
		p.pos++
	}
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c >= '0' && c <= '9' || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-' {
			p.pos++
			continue
		}
		break
	}
	var f float64
	if _, err := fmt.Sscanf(p.src[start:p.pos], "%g", &f); err != nil {
		return nil, fmt.Errorf("bad number %q", p.src[start:p.pos])
	}
	return f, nil
}

// skipDynamic advances past one balanced dynamic expression (a call,
// an arrow, a spread, a computed value) so parsing can resume at the
// next , ] } — the region is SKIPPED, never interpreted.
func (p *jsParser) skipDynamic() error {
	depth := 0
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == '\'' || c == '"' || c == '`':
			// consume the string wholesale (its braces never count)
			quote := c
			p.pos++
			for p.pos < len(p.src) {
				if p.src[p.pos] == '\\' {
					p.pos += 2
					continue
				}
				if p.src[p.pos] == quote {
					p.pos++
					break
				}
				p.pos++
			}
		case c == '(' || c == '[' || c == '{':
			depth++
			p.pos++
		case c == ')' || c == ']' || c == '}':
			if depth == 0 {
				return nil // the enclosing delimiter: stop before it
			}
			depth--
			p.pos++
		case c == ',':
			if depth == 0 {
				return nil
			}
			p.pos++
		case c == '/' && strings.HasPrefix(p.src[p.pos:], "//"):
			if err := p.skipTrivia(); err != nil {
				return err
			}
		case c == '/' && strings.HasPrefix(p.src[p.pos:], "/*"):
			if err := p.skipTrivia(); err != nil {
				return err
			}
		default:
			p.pos++
		}
		// expression continuations (.prop, [index], (call), operators
		// incl. the arrow's =>) at depth 0 keep the skip going
		if depth == 0 {
			if err := p.skipTrivia(); err != nil {
				return err
			}
			switch pc := p.peek(); {
			case pc == '.' || pc == '[' || pc == '(' || isIdentByte(pc):
				continue
			case pc == '\'' || pc == '"' || pc == '`':
				// a string atom after an operator continues the expression
				// (=== 'failed'): an operand, not a delimiter
				continue
			case strings.ContainsRune("=!<>+-*/%&|^?:~", rune(pc)) && pc != 0:
				continue
			default:
				return nil
			}
		}
	}
	return nil
}

// --- shape conversion -------------------------------------------------------

// categoryRule is one seedable category after normalization: the name,
// the status gate (nil = any status), and the compiled draft pair
// (nil side = wildcard — dropped, never stored).
type categoryRule struct {
	name     string
	statuses map[string]bool // nil = any (Allure: empty matchedStatuses)
	msgRe    *regexp.Regexp
	traceRe  *regexp.Regexp
	draftMsg string
	draftTrc string
}

// parseCategoriesFile reads one stored raw categories file (JSON or
// the static .js module shape) into seedable rules. Every skip names
// itself in the warnings; nothing here can fail the import.
func parseCategoriesFile(name string, content []byte) ([]categoryRule, []string) {
	var tree any
	var warns []string
	switch {
	case strings.HasSuffix(name, ".js"), strings.HasSuffix(name, ".mjs"), strings.HasSuffix(name, ".cjs"):
		var w []string
		tree, w = parseJSCategories(content)
		warns = append(warns, w...)
		if tree == nil {
			return nil, warns
		}
	default:
		if err := json.Unmarshal(content, &tree); err != nil {
			return nil, append(warns, fmt.Sprintf("%s: not valid JSON (%v); the results import stands, categories skipped", name, err))
		}
	}
	return treeToRules(name, tree, warns)
}

// treeToRules unwraps the config shapes (v3 {categories:[...]} /
// {categories:{rules:[...]}} / bare rule array / v2 array) and converts
// each entry.
func treeToRules(name string, tree any, warns []string) ([]categoryRule, []string) {
	// unwrap loop: {categories: X} and {rules: X} chain (categories:
	// {rules: [...]}); `categories: false` disables categories entirely
	// in Allure 3 — nothing seeds, no warning needed.
	for {
		if _, ok := tree.([]any); ok {
			break
		}
		m, isMap := tree.(map[string]any)
		if !isMap {
			break
		}
		if cats, has := m["categories"]; has {
			tree = cats
			continue
		}
		if rules, has := m["rules"]; has {
			tree = rules
			continue
		}
		break
	}
	entries, ok := tree.([]any)
	if !ok {
		return nil, append(warns, fmt.Sprintf("%s: not a categories array (v2) or config shape (v3); nothing seeded", name))
	}
	var rules []categoryRule
	for i, e := range entries {
		r, w := entryToRule(i, e)
		warns = append(warns, w...)
		if r != nil {
			rules = append(rules, *r)
		}
	}
	return rules, warns
}

// entryToRule converts one entry (v2 category or v3 rule), returning
// nil + a warning for every skip class.
func entryToRule(idx int, e any) (*categoryRule, []string) {
	m, ok := e.(map[string]any)
	if !ok {
		return nil, []string{fmt.Sprintf("categories entry %d: not an object, skipped", idx)}
	}
	// name: required, plain, not an expression
	name, _ := m["name"].(string)
	name = strings.TrimSpace(name)
	where := fmt.Sprintf("category %q", orUnknown(name, idx))
	if name == "" {
		if _, dyn := m["name"].(dynamicVal); dyn {
			return nil, []string{fmt.Sprintf("categories entry %d: name is computed at runtime, skipped", idx)}
		}
		return nil, []string{fmt.Sprintf("categories entry %d: no name, skipped", idx)}
	}
	if strings.Contains(name, "{{") {
		return nil, []string{fmt.Sprintf("%s: name is an expression ({{…}}), skipped", where)}
	}
	var warns []string
	skip := func(why string) (*categoryRule, []string) {
		return nil, append(warns, fmt.Sprintf("%s: %s, skipped", where, why))
	}

	var statuses map[string]bool
	var msgPat, trcPat any // string | jsRegex | dynamicVal
	anchored := true       // v2 full-match; v3 find

	if matchersRaw, has := m["matchers"]; has {
		// Allure 3 rule
		anchored = false
		switch mm := matchersRaw.(type) {
		case dynamicVal:
			return skip("matchers are computed at runtime (a predicate — never executed)")
		case string:
			return skip("matchers are an expression string (a predicate — never executed)")
		case []any:
			return skip("matchers are an array (OR logic) — no single pattern pair to seed")
		case map[string]any:
			for k, v := range mm {
				switch k {
				case "statuses":
					st, warns2 := statusesOf(v)
					warns = append(warns, warns2...)
					if st == nil && len(warns2) > 0 {
						return nil, warns
					}
					statuses = st
				case "message", "trace":
					if _, dyn := v.(dynamicVal); dyn {
						return skip(k + " matcher is computed at runtime (a predicate — never executed)")
					}
					if v != nil {
						if k == "message" {
							msgPat = v
						} else {
							trcPat = v
						}
					}
				case "flaky", "labels", "transitions", "environments":
					return skip("the " + k + " matcher key cannot become a message/trace pattern")
				default:
					return skip("unknown matcher key " + k)
				}
			}
		default:
			return skip("matchers are not a static object")
		}
	} else {
		// Allure 2 category
		if raw, has := m["flaky"]; has && raw != nil {
			return skip("the flaky constraint cannot become a message/trace pattern")
		}
		if raw, has := m["messageRegex"]; has {
			msgPat = raw
		}
		if raw, has := m["traceRegex"]; has {
			trcPat = raw
		}
		if raw, has := m["matchedStatuses"]; has {
			st, warns2 := statusesOf(raw)
			warns = append(warns, warns2...)
			if st == nil && len(warns2) > 0 {
				return nil, warns
			}
			statuses = st
		}
	}

	// statuses: only failed/broken failures exist here — a category
	// gated to other statuses ("Ignored tests": ["skipped"]) never
	// seeds, by design and without noise.
	if len(statuses) > 0 && !statuses["failed"] && !statuses["broken"] {
		return nil, warns // silent: not an error, the statuses say so
	}

	// the pattern pair: normalize each side (wildcards drop), compile
	r := &categoryRule{name: boundText(name, 300), statuses: statuses}
	msgSide := sidePattern(where, "message", msgPat, anchored, warns)
	if msgSide.skip {
		return nil, msgSide.warns
	}
	trcSide := sidePattern(where, "trace", trcPat, anchored, msgSide.warns)
	if trcSide.skip {
		return nil, trcSide.warns
	}
	r.msgRe, r.draftMsg = msgSide.re, msgSide.draft
	r.traceRe, r.draftTrc = trcSide.re, trcSide.draft
	warns = trcSide.warns
	if r.msgRe == nil && r.traceRe == nil {
		// catch-all: no pattern at all (the DEFAULT "Product defects"/
		// "Test defects" status buckets, DEFAULT_ERROR_CATEGORIES) —
		// nothing to seed, by design.
		return nil, warns
	}
	return r, warns
}

// sideResult is sidePattern's outcome: re=nil + draft="" = a wildcard
// side (dropped); skip=true means the category warned and skipped
// (the warning is already appended).
type sideResult struct {
	re    *regexp.Regexp
	draft string
	warns []string
	skip  bool
}

// sidePattern normalizes + compiles one side. nil re + "" draft =
// wildcard side (dropped). skip=true means the whole category skips.
func sidePattern(where, side string, pat any, anchored bool, warns []string) sideResult {
	switch v := pat.(type) {
	case nil:
		return sideResult{warns: warns} // absent: wildcard side
	case dynamicVal:
		return sideResult{skip: true, warns: append(warns, fmt.Sprintf("%s: %s pattern is computed at runtime, skipped", where, side))}
	case bool, float64, map[string]any, []any:
		return sideResult{skip: true, warns: append(warns, fmt.Sprintf("%s: %s pattern is not a string/regex, skipped", where, side))}
	case string:
		// Java parity note: an explicit "" compiles and matches only the
		// empty text — kept (it matches nothing real and dies dormant,
		// exactly like Allure).
		if v == ".*" {
			return sideResult{warns: warns} // full wildcard under either semantics
		}
		draft := "(?i)" + v
		if anchored {
			draft = "(?i)(?s)^(?:" + v + ")$"
		}
		re, err := regexp.Compile(draft)
		if err != nil {
			return sideResult{skip: true, warns: append(warns, fmt.Sprintf("%s: %s regex %q does not compile under RE2 (a Java-only construct?), skipped", where, side, v))}
		}
		return sideResult{re: re, draft: draft, warns: warns}
	case jsRegex:
		flagPre, w := mapJSRegexFlags(v)
		if w != "" {
			return sideResult{skip: true, warns: append(warns, fmt.Sprintf("%s: %s regex literal %s, skipped", where, side, w))}
		}
		if v.source == ".*" {
			return sideResult{warns: warns}
		}
		draft := "(?i)" + flagPre + v.source
		if anchored {
			draft = "(?i)" + flagPre + "^(?:" + v.source + ")$"
		}
		re, err := regexp.Compile(draft)
		if err != nil {
			return sideResult{skip: true, warns: append(warns, fmt.Sprintf("%s: %s regex /%s/ does not compile under RE2, skipped", where, side, v.source))}
		}
		return sideResult{re: re, draft: draft, warns: warns}
	default:
		return sideResult{skip: true, warns: append(warns, fmt.Sprintf("%s: %s pattern has an unsupported shape, skipped", where, side))}
	}
}

// mapJSRegexFlags maps a JS regex literal's flags onto RE2 inline
// flags; the unmatched ones refuse the literal.
func mapJSRegexFlags(v jsRegex) (string, string) {
	var pre strings.Builder
	for _, f := range v.flags {
		switch f {
		case 's':
			pre.WriteString("(?s)")
		case 'm':
			pre.WriteString("(?m)")
		case 'i':
			// covered by the unconditional (?i) adaptation
			_ = f
		case 'g':
			// .test() ignores the global flag; so do we
			_ = f
		default:
			return "", fmt.Sprintf("carries the unsupported flag %q", string(f))
		}
	}
	return pre.String(), ""
}

// statusesOf normalizes matchedStatuses/statuses to a lowercase set
// (nil = any). A non-list or non-string entries warn and skip the
// entry (nil set + warning).
func statusesOf(raw any) (map[string]bool, []string) {
	if raw == nil {
		return nil, nil
	}
	if _, dyn := raw.(dynamicVal); dyn {
		return nil, []string{"matchedStatuses/statuses computed at runtime, skipped"}
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, []string{"matchedStatuses/statuses is not a list, skipped"}
	}
	out := map[string]bool{}
	for _, e := range list {
		s, ok := e.(string)
		if !ok {
			return nil, []string{"matchedStatuses/statuses entries must be strings, skipped"}
		}
		out[strings.ToLower(strings.TrimSpace(s))] = true
	}
	return out, nil
}

func orUnknown(name string, idx int) string {
	if name == "" {
		return fmt.Sprintf("#%d", idx)
	}
	return name
}

// --- the seeder ---------------------------------------------------------------

// SeedCategories implements ingest.CategoriesSeeder: one committed
// batch's raw categories files become kind='category' suggestions,
// matched against the IMPORTING RUN's failed/broken results only.
// Best-effort by contract — the caller (the ingest hook) logs errors
// and the import always stands.
func (s *Service) SeedCategories(ctx context.Context, org, project, testRun string, files []ingest.CategoriesFile) error {
	if len(files) == 0 {
		return nil
	}
	on, err := s.categoriesImportOn(ctx, project)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", ImportCategoriesSetting, err)
	}
	if !on {
		return nil // OFF skips the file entirely
	}
	var rules []categoryRule
	var warns []string
	for _, f := range files {
		rs, ws := parseCategoriesFile(f.Name, f.Content)
		rules, warns = append(rules, rs...), append(warns, ws...)
	}
	for _, w := range warns {
		s.log.Warn("categories import: " + w)
	}
	if len(rules) == 0 {
		return nil
	}

	// BOUNDED: the importing run's failures — one streamed read, the
	// halfway forms rendered once per row and reused across rules (the
	// engine's own discipline from resolveAttachTx).
	type failRow struct {
		id, caseID, status, msgHalf, traceHalf, rawMsg, rawTrace string
		createdAt                                                int64
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, case_id, status, message, trace, created_at FROM test_results
		 WHERE testrun_id = ? AND project_id = ? AND status IN ('failed','broken') AND hidden = 0
		 ORDER BY created_at, rid`), testRun, project)
	if err != nil {
		return fmt.Errorf("categories import: read run failures: %w", err)
	}
	type acc struct {
		rule   *categoryRule
		count  int64
		sample *failRow
	}
	accs := make([]acc, len(rules))
	for i := range rules {
		accs[i].rule = &rules[i]
	}
	for rows.Next() {
		var f failRow
		if err := rows.Scan(&f.id, &f.caseID, &f.status, &f.rawMsg, &f.rawTrace, &f.createdAt); err != nil {
			rows.Close()
			return fmt.Errorf("categories import: scan failure row: %w", err)
		}
		f.msgHalf, f.traceHalf = preNormalize(f.rawMsg), preNormalize(f.rawTrace)
		for i := range accs {
			r := accs[i].rule
			if len(r.statuses) > 0 && !r.statuses[f.status] {
				continue // matchedStatuses gate (Allure: per-result)
			}
			if r.msgRe != nil && !r.msgRe.MatchString(f.msgHalf) {
				continue
			}
			if r.traceRe != nil && !r.traceRe.MatchString(f.traceHalf) {
				continue
			}
			accs[i].count++
			if accs[i].sample == nil {
				s := f
				accs[i].sample = &s
			}
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("categories import: stream failures: %w", err)
	}
	rows.Close()

	// Mint: one transaction, one idempotent upsert per MATCHED rule
	// (dormant rules — zero matches — seed nothing; the queue never
	// carries a suggestion without evidence).
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := nowMillis()
	minted := 0
	for i := range accs {
		a := &accs[i]
		if a.count == 0 || a.sample == nil {
			continue
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, fp_type, defect_id, case_id, result_id,
				 category, state, title, draft_message_re, draft_trace_re, draft_by, draft_at, note,
				 sample_status, sample_message, sample_trace, occurrences, last_result_id,
				 first_seen_at, last_seen_at, updated_at)
			 VALUES (?, ?, 'category', '', 'top', NULL, ?, ?, 'product', 'open', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT (project_id, title, draft_message_re, draft_trace_re) WHERE kind = 'category'
			 DO UPDATE SET occurrences = excluded.occurrences, last_seen_at = excluded.last_seen_at,
				updated_at = excluded.updated_at, last_result_id = excluded.last_result_id,
				sample_status = excluded.sample_status, sample_message = excluded.sample_message,
				sample_trace = excluded.sample_trace, result_id = excluded.result_id, case_id = excluded.case_id
			 WHERE triage_suggestions.state IN ('open','dismissed')`),
			model.NewID(model.PrefixSuggestion), project, a.sample.caseID, a.sample.id,
			a.rule.name, a.rule.draftMsg, a.rule.draftTrc, categoriesImportActor, now,
			"seeded from the imported Allure categories file (re-imports bump, never duplicate)",
			a.sample.status, boundText(a.sample.rawMsg, 2000), boundText(a.sample.rawTrace, s.cfg.SuggestionTraceBound),
			a.count, a.sample.id, now, now, now); err != nil {
			return fmt.Errorf("categories import: seed %q: %w", a.rule.name, err)
		}
		minted++
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if minted > 0 {
		s.log.Info("categories import: seeded defect-pattern suggestions",
			"project", project, "testRun", testRun, "rules", minted)
	}
	return nil
}

// categoriesImportOn resolves import.categories: project row > global
// row > default ON (the settings planes' law; never user-overridable —
// only these two planes are read). Corrupt rows fall back to the
// default, never to failure.
func (s *Service) categoriesImportOn(ctx context.Context, project string) (bool, error) {
	var raw []byte
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM project_settings WHERE project_id = ? AND key = ?`),
		project, ImportCategoriesSetting).Scan(&raw)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		var g string
		gerr := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT value FROM settings WHERE name = ?`), ImportCategoriesSetting).Scan(&g)
		if errors.Is(gerr, sql.ErrNoRows) {
			return true, nil // default ON
		}
		if gerr != nil {
			return true, gerr
		}
		var gb bool
		if jerr := json.Unmarshal([]byte(g), &gb); jerr != nil {
			return true, nil // corrupt global row: the default stands
		}
		return gb, nil
	case err != nil:
		return true, err
	default:
		var pb bool
		if jerr := json.Unmarshal(raw, &pb); jerr != nil {
			return true, nil // corrupt project row: the default stands
		}
		return pb, nil
	}
}
