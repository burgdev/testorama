// Package query implements the read API (spec 04): RSQL filtering compiled
// to parameterized SQL, list/detail endpoints with paging + keyset cursor,
// facets/suggest, saved filters, CSV export. Read-only use of the core data
// plane tables (spec 01 schema) — this package never writes them.
package query

import (
	"fmt"
	"strings"
)

// FIQL operators (standard RSQL set, spec 04 grammar).
const (
	OpEq     = "=="
	OpNe     = "!="
	OpGt     = "=gt="
	OpGe     = "=ge="
	OpLt     = "=lt="
	OpLe     = "=le="
	OpIn     = "=in="
	OpOut    = "=out="
	OpIsnull = "=isnull="
	// OpContains (add-message-search): full-text contains over the
	// failure-text dictionaries — `message~=<term>` resolves FTS matches
	// to dictionary hashes and joins results through message_id. One
	// search term, no lists: a full-text term is a phrase, not a set.
	OpContains = "~="
	opAnd      = ";"
	opOrCh     = ','
)

// FilterError is a malformed-filter error with token/position detail
// (spec 04 failure table: 400 with parser detail).
type FilterError struct {
	Message  string
	Position int
	Token    string
}

func (e *FilterError) Error() string {
	if e.Token != "" {
		return fmt.Sprintf("%s near %q at position %d", e.Message, e.Token, e.Position)
	}
	return fmt.Sprintf("%s at position %d", e.Message, e.Position)
}

func filterErr(pos int, tok, format string, a ...any) *FilterError {
	return &FilterError{Message: fmt.Sprintf(format, a...), Position: pos, Token: tok}
}

// AST -------------------------------------------------------------------------

type node interface{ isNode() }

type andNode struct{ children []node }
type orNode struct{ children []node }
type cmpNode struct {
	field  string
	op     string
	values []string
	pos    int // 1-based position of the field token
}

func (*andNode) isNode() {}
func (*orNode) isNode()  {}
func (*cmpNode) isNode() {}

// Tokenizer -------------------------------------------------------------------

type tokKind int

const (
	tkWord tokKind = iota
	tkOp
	tkAnd
	tkOr
	tkLParen
	tkRParen
)

type token struct {
	kind   tokKind
	text   string
	pos    int    // 1-based offset of the token start
	quoted bool   // word came from a quoted string
	raw    string // original text (for error messages)
}

var wordStops = func() [256]bool {
	var s [256]bool
	for _, c := range []byte{' ', '\t', '\n', '\r', ';', ',', '(', ')', '=', '!', '~'} {
		s[c] = true
	}
	return s
}()

var validOps = map[string]bool{OpEq: true, OpNe: true, OpGt: true, OpGe: true,
	OpLt: true, OpLe: true, OpIn: true, OpOut: true, OpIsnull: true, OpContains: true}

func tokenize(s string) ([]token, error) {
	var toks []token
	i := 0
	for i < len(s) {
		c := s[i]
		switch c {
		case ' ', '\t', '\n', '\r':
			i++
		case '(':
			toks = append(toks, token{kind: tkLParen, text: "(", pos: i + 1, raw: "("})
			i++
		case ')':
			toks = append(toks, token{kind: tkRParen, text: ")", pos: i + 1, raw: ")"})
			i++
		case ';':
			toks = append(toks, token{kind: tkAnd, text: ";", pos: i + 1, raw: ";"})
			i++
		case ',':
			toks = append(toks, token{kind: tkOr, text: ",", pos: i + 1, raw: ","})
			i++
		case '=', '!':
			start := i
			if c == '!' {
				if i+1 >= len(s) || s[i+1] != '=' {
					return nil, filterErr(i+1, s[i:min(i+2, len(s))], "expected != after !")
				}
				toks = append(toks, token{kind: tkOp, text: "!=", pos: i + 1, raw: "!="})
				i += 2
				break
			}
			// '=': '==' or '=' word '='
			if i+1 < len(s) && s[i+1] == '=' {
				toks = append(toks, token{kind: tkOp, text: "==", pos: i + 1, raw: "=="})
				i += 2
				break
			}
			j := i + 1
			for j < len(s) && s[j] >= 'a' && s[j] <= 'z' {
				j++
			}
			if j == i+1 || j >= len(s) || s[j] != '=' {
				return nil, filterErr(i+1, "=", "expected an operator (==, !=, =gt=, =ge=, =lt=, =le=, =in=, =out=)")
			}
			op := "=" + s[i+1:j] + "="
			if !validOps[op] {
				return nil, filterErr(i+1, op, "unknown operator %q", op)
			}
			toks = append(toks, token{kind: tkOp, text: op, pos: start + 1, raw: op})
			i = j + 1
		case '~':
			// '~=' — the full-text contains operator (add-message-search);
			// '~' alone is never a word character (wordStops) nor an operator.
			if i+1 >= len(s) || s[i+1] != '=' {
				return nil, filterErr(i+1, s[i:min(i+2, len(s))], "expected ~= after ~")
			}
			toks = append(toks, token{kind: tkOp, text: OpContains, pos: i + 1, raw: "~="})
			i += 2
		case '\'', '"':
			start := i
			var b strings.Builder
			i++
			closed := false
			for i < len(s) {
				if s[i] == '\\' && i+1 < len(s) {
					b.WriteByte(s[i+1])
					i += 2
					continue
				}
				if s[i] == c {
					closed = true
					i++
					break
				}
				b.WriteByte(s[i])
				i++
			}
			if !closed {
				return nil, filterErr(start+1, string(c), "unterminated quoted string")
			}
			toks = append(toks, token{kind: tkWord, text: b.String(), pos: start + 1, quoted: true, raw: s[start:i]})
		default:
			start := i
			for i < len(s) && !wordStops[s[i]] {
				i++
			}
			toks = append(toks, token{kind: tkWord, text: s[start:i], pos: start + 1, raw: s[start:i]})
		}
	}
	return toks, nil
}

// Parser: expr := andExpr (',' andExpr)*  — OR
// andExpr := term (';' term)*             — AND (binds tighter)
// term := '(' expr ')' | word OP valueList
// valueList := word | '(' word (',' word)* ')'
// Commas inside =in=/=out= parens are list separators, not OR.

type parser struct {
	toks []token
	pos  int
}

// ParseFilter parses an RSQL filter expression. Empty input → (nil, nil).
func ParseFilter(s string) (node, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	toks, err := tokenize(s)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	n, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.toks) {
		t := p.toks[p.pos]
		return nil, filterErr(t.pos, t.raw, "unexpected token")
	}
	return n, nil
}

func (p *parser) peek() *token {
	if p.pos < len(p.toks) {
		return &p.toks[p.pos]
	}
	return nil
}

func (p *parser) parseOr() (node, error) {
	first, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	parts := []node{first}
	for {
		t := p.peek()
		if t == nil || t.kind != tkOr {
			break
		}
		p.pos++
		next, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		parts = append(parts, next)
	}
	if len(parts) == 1 {
		return first, nil
	}
	return &orNode{children: parts}, nil
}

func (p *parser) parseAnd() (node, error) {
	first, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	parts := []node{first}
	for {
		t := p.peek()
		if t == nil || t.kind != tkAnd {
			break
		}
		p.pos++
		next, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		parts = append(parts, next)
	}
	if len(parts) == 1 {
		return first, nil
	}
	return &andNode{children: parts}, nil
}

func (p *parser) parseTerm() (node, error) {
	t := p.peek()
	if t == nil {
		return nil, filterErr(len(""), "", "unexpected end of filter")
	}
	switch t.kind {
	case tkLParen:
		p.pos++
		inner, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		closing := p.peek()
		if closing == nil || closing.kind != tkRParen {
			return nil, filterErr(t.pos, "(", "missing closing parenthesis")
		}
		p.pos++
		return inner, nil
	case tkWord:
		return p.parseCmp()
	default:
		return nil, filterErr(t.pos, t.raw, "unexpected token")
	}
}

func (p *parser) parseCmp() (node, error) {
	field := p.peek()
	p.pos++
	op := p.peek()
	if op == nil {
		return nil, filterErr(field.pos, field.raw, "expected an operator after field %q", field.text)
	}
	if op.kind != tkOp {
		return nil, filterErr(op.pos, op.raw, "expected an operator after field %q", field.text)
	}
	if !field.quoted && !validFieldName(field.text) {
		return nil, filterErr(field.pos, field.raw,
			"invalid field name %q (allowed: letters, digits, '_', '.', '*')", field.text)
	}
	p.pos++

	var values []string
	listOpen := false
	if nt := p.peek(); nt != nil && nt.kind == tkLParen {
		listOpen = true
		p.pos++
	}
	for {
		v := p.peek()
		if v == nil || v.kind != tkWord {
			got := "end of filter"
			if v != nil {
				got = v.raw
			}
			return nil, filterErr(func() int {
				if v != nil {
					return v.pos
				}
				return field.pos
			}(), got, "expected a value")
		}
		values = append(values, v.text)
		p.pos++
		if !listOpen {
			break
		}
		sep := p.peek()
		if sep == nil || sep.kind != tkOr {
			break
		}
		p.pos++ // ',' inside the list
	}
	if listOpen {
		closing := p.peek()
		if closing == nil || closing.kind != tkRParen {
			return nil, filterErr(field.pos, field.raw, "missing ')' closing the value list")
		}
		p.pos++
	}
	if listOpen && op.text != OpIn && op.text != OpOut {
		return nil, filterErr(op.pos, op.raw, "value lists are only valid with =in= or =out=")
	}
	if op.text == OpContains && listOpen {
		// ~= with a paren list reads clearer than the generic message
		// (the term is a phrase, not a set).
		return nil, filterErr(op.pos, op.raw, "~= takes one search term, not a value list")
	}
	return &cmpNode{field: field.text, op: op.text, values: values, pos: field.pos}, nil
}

func validFieldName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '_':
		case c >= '0' && c <= '9':
			if i == 0 {
				return false
			}
		case c == '.', c == '*':
		default:
			return false
		}
	}
	return true
}
