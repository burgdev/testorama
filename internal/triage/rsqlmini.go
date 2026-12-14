package triage

import (
	"fmt"
	"strconv"
	"strings"
)

// Minimal RSQL-over-props evaluator for defect scopes (spec 12 matching
// order step 2: "RSQL query over testRun props"). The query surface mirrors
// the read API's RSQL subset (spec 04 operators) but evaluates in Go
// against one testRun's property map — internal/query compiles filters to
// SQL for testRun lists and is a different, unexported engine; scopes need
// point evaluation, not list filtering.
//
// Grammar: comparisons joined by ";" (AND) or "," (OR), parentheses for
// grouping. Comparison: <key> <op> <value>, values may be quoted with
// single or double quotes; =in= / =out= take "(a,b,c)".
type propNode interface {
	eval(props map[string]string) bool
}

type propAnd struct{ ch []propNode }
type propOr struct{ ch []propNode }
type propCmp struct {
	key, op string
	vals    []string
}

func (n propAnd) eval(p map[string]string) bool {
	for _, c := range n.ch {
		if !c.eval(p) {
			return false
		}
	}
	return true
}

func (n propOr) eval(p map[string]string) bool {
	for _, c := range n.ch {
		if c.eval(p) {
			return true
		}
	}
	return false
}

func (n propCmp) eval(props map[string]string) bool {
	have, ok := props[n.key]
	switch n.op {
	case "==":
		if !ok {
			return false
		}
		for _, v := range n.vals {
			if have == v {
				return true
			}
		}
		return false
	case "!=":
		if !ok {
			return false
		}
		return have != n.vals[0]
	case "=in=":
		if !ok {
			return false
		}
		for _, v := range n.vals {
			if have == v {
				return true
			}
		}
		return false
	case "=out=":
		if !ok {
			return true // absent key is "outside" the set
		}
		for _, v := range n.vals {
			if have == v {
				return false
			}
		}
		return true
	case "=gt=", "=ge=", "=lt=", "=le=":
		if !ok {
			return false
		}
		return compareVals(have, n.vals[0], n.op)
	}
	return false
}

func compareVals(a, b, op string) bool {
	af, aerr := strconv.ParseFloat(a, 64)
	bf, berr := strconv.ParseFloat(b, 64)
	if aerr == nil && berr == nil {
		switch op {
		case "=gt=":
			return af > bf
		case "=ge=":
			return af >= bf
		case "=lt=":
			return af < bf
		case "=le=":
			return af <= bf
		}
		return false
	}
	// lexicographic fallback (versions, dates as strings)
	switch op {
	case "=gt=":
		return a > b
	case "=ge=":
		return a >= b
	case "=lt=":
		return a < b
	case "=le=":
		return a <= b
	}
	return false
}

// MatchProps parses an RSQL expression over testRun properties and
// evaluates it against one testRun's props (nil/empty props only match
// =out= comparisons and disjunctions resolving to them).
func MatchProps(expr string, props map[string]string) (bool, error) {
	node, err := parsePropExpr(expr)
	if err != nil {
		return false, err
	}
	if node == nil {
		return false, fmt.Errorf("empty scope expression")
	}
	return node.eval(props), nil
}

// --- tiny recursive-descent parser ------------------------------------------

type propLexer struct {
	toks []propTok
	pos  int
}

type propTok struct {
	kind string // "word" "op" "(" ")" ";" ","
	text string
}

func lexProps(expr string) ([]propTok, error) {
	var toks []propTok
	rs := []rune(strings.TrimSpace(expr))
	for i := 0; i < len(rs); {
		c := rs[i]
		switch c {
		case ' ', '\t':
			i++
		case '(', ')', ';', ',':
			kind := map[rune]string{'(': "(", ')': ")", ';': ";", ',': ","}[c]
			toks = append(toks, propTok{kind: kind, text: string(c)})
			i++
		case '=', '!':
			if i+1 < len(rs) && rs[i+1] == '=' {
				toks = append(toks, propTok{kind: "op", text: string(c) + "="})
				i += 2
				continue
			}
			if strings.HasPrefix(string(rs[i:]), "=gt=") || strings.HasPrefix(string(rs[i:]), "=ge=") ||
				strings.HasPrefix(string(rs[i:]), "=lt=") || strings.HasPrefix(string(rs[i:]), "=le=") ||
				strings.HasPrefix(string(rs[i:]), "=in=") || strings.HasPrefix(string(rs[i:]), "=out=") {
				op := "=gt="
				for _, cand := range []string{"=gt=", "=ge=", "=lt=", "=le=", "=in=", "=out="} {
					if strings.HasPrefix(string(rs[i:]), cand) {
						op = cand
						break
					}
				}
				toks = append(toks, propTok{kind: "op", text: op})
				i += len(op)
				continue
			}
			return nil, fmt.Errorf("scope: unexpected character %q at %d", string(c), i)
		case '"', '\'':
			j := i + 1
			for j < len(rs) && rs[j] != c {
				j++
			}
			if j >= len(rs) {
				return nil, fmt.Errorf("scope: unterminated quote at %d", i)
			}
			toks = append(toks, propTok{kind: "word", text: string(rs[i+1 : j])})
			i = j + 1
		default:
			j := i
			for j < len(rs) && !strings.ContainsRune(" \t()=;,!", rs[j]) {
				j++
			}
			toks = append(toks, propTok{kind: "word", text: string(rs[i:j])})
			i = j
		}
	}
	return toks, nil
}

func parsePropExpr(expr string) (propNode, error) {
	toks, err := lexProps(expr)
	if err != nil {
		return nil, err
	}
	if len(toks) == 0 {
		return nil, nil
	}
	p := &propLexer{toks: toks}
	node, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.toks) {
		return nil, fmt.Errorf("scope: trailing tokens at %d", p.pos)
	}
	return node, nil
}

func (p *propLexer) peek() (propTok, bool) {
	if p.pos >= len(p.toks) {
		return propTok{}, false
	}
	return p.toks[p.pos], true
}

func (p *propLexer) parseOr() (propNode, error) {
	var ch []propNode
	for {
		n, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		ch = append(ch, n)
		if t, ok := p.peek(); ok && t.kind == "," {
			p.pos++
			continue
		}
		break
	}
	if len(ch) == 1 {
		return ch[0], nil
	}
	return propOr{ch: ch}, nil
}

func (p *propLexer) parseAnd() (propNode, error) {
	var ch []propNode
	for {
		n, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		ch = append(ch, n)
		if t, ok := p.peek(); ok && t.kind == ";" {
			p.pos++
			continue
		}
		break
	}
	if len(ch) == 1 {
		return ch[0], nil
	}
	return propAnd{ch: ch}, nil
}

func (p *propLexer) parseAtom() (propNode, error) {
	t, ok := p.peek()
	if !ok {
		return nil, fmt.Errorf("scope: unexpected end of expression")
	}
	if t.kind == "(" {
		p.pos++
		n, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if t2, ok := p.peek(); !ok || t2.kind != ")" {
			return nil, fmt.Errorf("scope: missing closing parenthesis")
		}
		p.pos++
		return n, nil
	}
	if t.kind != "word" {
		return nil, fmt.Errorf("scope: expected field name, got %q", t.text)
	}
	key := t.text
	p.pos++
	op, ok := p.peek()
	if !ok || op.kind != "op" {
		return nil, fmt.Errorf("scope: expected operator after %q", key)
	}
	p.pos++
	vals, err := p.parseValues(op.text)
	if err != nil {
		return nil, err
	}
	return propCmp{key: key, op: op.text, vals: vals}, nil
}

func (p *propLexer) parseValues(op string) ([]string, error) {
	t, ok := p.peek()
	if !ok {
		return nil, fmt.Errorf("scope: expected value after operator")
	}
	// =in= / =out= take a parenthesized list
	if (op == "=in=" || op == "=out=") && t.kind == "(" {
		p.pos++ // consume the "("
		var vals []string
		for {
			v, ok := p.peek()
			if !ok {
				return nil, fmt.Errorf("scope: unterminated value list")
			}
			if v.kind == ")" {
				p.pos++
				break
			}
			if v.kind == "," {
				p.pos++
				continue
			}
			if v.kind != "word" {
				return nil, fmt.Errorf("scope: bad value %q in list", v.text)
			}
			vals = append(vals, v.text)
			p.pos++
		}
		if len(vals) == 0 {
			return nil, fmt.Errorf("scope: empty value list")
		}
		return vals, nil
	}
	if t.kind != "word" {
		return nil, fmt.Errorf("scope: expected value, got %q", t.text)
	}
	p.pos++
	return []string{t.text}, nil
}
