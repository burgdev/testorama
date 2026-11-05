// RSQL AST → parameterized SQL. Property predicates compile to EXISTS
// subqueries (inner-join semantics for EVERY operator, spec 04: a testRun
// missing the key is excluded whether the operator is ==, != or =out=).
package query

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
)

// inListLimit is the =in= guard (spec 04 failure table: >1000 → 413).
const inListLimit = 1000

type resolver func(string) (fieldDef, bool)

// compiled is a WHERE fragment with positional args (dialect '?' placeholders;
// callers pass the final SQL through db.Rebind for Postgres).
type compiled struct {
	sql  string // without surrounding parens when empty
	args []any
}

func apiErrFilter(fe *FilterError) *ingest.APIError {
	return &ingest.APIError{Status: 400, Code: "bad-filter", Message: "malformed filter: " + fe.Error()}
}

// compileFilter walks the AST. Guards (=in= > 1000 → 413) run first.
func compileFilter(n node, resolve resolver) (string, []any, error) {
	if n == nil {
		return "", nil, nil
	}
	if err := guardInLists(n); err != nil {
		return "", nil, err
	}
	c := &compiled{}
	if err := compileNode(c, n, resolve); err != nil {
		return "", nil, err
	}
	return c.sql, c.args, nil
}

func guardInLists(n node) error {
	switch t := n.(type) {
	case *andNode:
		for _, ch := range t.children {
			if err := guardInLists(ch); err != nil {
				return err
			}
		}
	case *orNode:
		for _, ch := range t.children {
			if err := guardInLists(ch); err != nil {
				return err
			}
		}
	case *cmpNode:
		if (t.op == OpIn || t.op == OpOut) && len(t.values) > inListLimit {
			return &ingest.APIError{Status: 413, Code: "in-list-too-large",
				Message:  fmt.Sprintf("=in=/=out= list for %q has %d values (limit %d)", t.field, len(t.values), inListLimit),
				Guidance: "split into =out= chunks or use the facets endpoint"}
		}
	}
	return nil
}

func compileNode(c *compiled, n node, resolve resolver) error {
	switch t := n.(type) {
	case *andNode:
		parts := make([]string, 0, len(t.children))
		for _, ch := range t.children {
			if err := compileNode(c, ch, resolve); err != nil {
				return err
			}
			parts = append(parts, "("+c.sql+")")
			c.sql = ""
		}
		c.sql = strings.Join(parts, " AND ")
		return nil
	case *orNode:
		parts := make([]string, 0, len(t.children))
		for _, ch := range t.children {
			if err := compileNode(c, ch, resolve); err != nil {
				return err
			}
			parts = append(parts, "("+c.sql+")")
			c.sql = ""
		}
		c.sql = strings.Join(parts, " OR ")
		return nil
	case *cmpNode:
		sql, args, err := compileCmp(t, resolve)
		if err != nil {
			return err
		}
		c.sql = sql
		c.args = append(c.args, args...)
		return nil
	}
	return fmt.Errorf("unknown node type %T", n)
}

func compileCmp(cmp *cmpNode, resolve resolver) (string, []any, error) {
	def, ok := resolve(cmp.field)
	if !ok {
		return "", nil, &ingest.APIError{Status: 400, Code: "unknown-field",
			Message: fmt.Sprintf("unknown filter field %q", cmp.field)}
	}
	switch def.kind {
	case kProp, kPropNum:
		return compilePropertyCmp(cmp, def)
	case kSet:
		if len(cmp.values) > 1 && cmp.op != OpIn && cmp.op != OpOut {
			return "", nil, filterErr(cmp.pos, cmp.field, "value lists are only valid with =in= or =out=")
		}
		return compileSetCmp(cmp, def)
	case kSub:
		if len(cmp.values) > 1 {
			return "", nil, filterErr(cmp.pos, cmp.field,
				"field %q takes one search term (value lists are not supported)", cmp.field)
		}
		return compileSubCmp(cmp, def)
	}
	if len(cmp.values) > 1 && cmp.op != OpIn && cmp.op != OpOut {
		return "", nil, filterErr(cmp.pos, cmp.field, "value lists are only valid with =in= or =out=")
	}
	return compileColCmp(def.expr, def, cmp)
}

// compileSetCmp builds the kSet predicate (case membership, add-case-
// collaboration slice 3.2): == / =in= select cases carrying any of the
// values; != / =out= are the complement — NOT EXISTS — so an EMPTY set
// honestly matches "does not have x" (an owner-less case is not owned
// by anyone). Other operators refuse: membership has no order.
func compileSetCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	negate := cmp.op == OpNe || cmp.op == OpOut
	if !negate && cmp.op != OpEq && cmp.op != OpIn {
		return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q for field %q (want ==, !=, =in= or =out=)", cmp.op, cmp.field)
	}
	valSQL := "= ?"
	if len(cmp.values) > 1 {
		valSQL = "IN (" + placeholders(len(cmp.values)) + ")"
	}
	var args []any
	for _, v := range cmp.values {
		args = append(args, v)
	}
	probe := fmt.Sprintf(def.sub, valSQL)
	if negate {
		probe = "NOT " + probe
	}
	return probe, args, nil
}

// compileSubCmp builds the kSub predicate (comment-body contains): ==
// compiles to an ESCAPE'd, case-insensitive LIKE over the related text
// set; != compiles to NOT EXISTS of the same probe (a case with no
// comments at all honestly matches "does not mention x"). LIKE
// wildcards in the TERM are escaped — the user's % is literal.
func compileSubCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	switch cmp.op {
	case OpEq, OpNe:
	default:
		return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q for field %q (want == or !=)", cmp.op, cmp.field)
	}
	term := strings.ToLower(escapeLike(cmp.values[0]))
	probe := fmt.Sprintf(def.sub, "LIKE ?")
	if cmp.op == OpNe {
		probe = "NOT " + probe
	}
	return probe, []any{"%" + term + "%"}, nil
}

// escapeLike neutralizes LIKE wildcards and the escape char itself so a
// search term matches literally (the %s in the caller's pattern stay the
// only wildcards).
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// compileColCmp builds the predicate for a regular column expression.
func compileColCmp(expr string, def fieldDef, cmp *cmpNode) (string, []any, error) {
	var args []any
	switch def.kind {
	case kString:
		return stringPred(expr, cmp, &args)
	case kVocab:
		for _, v := range cmp.values {
			if !contains(def.vocab, v) {
				return "", nil, filterErr(cmp.pos, v, "invalid value %q for field %q (want one of %s)",
					v, cmp.field, strings.Join(def.vocab, "|"))
			}
		}
		return stringPred(expr, cmp, &args)
	case kNumber:
		return numberPred(expr, cmp, &args)
	case kBool:
		return boolPred(expr, cmp, &args)
	case kDateMs:
		return datePred(expr, cmp, &args)
	}
	return "", nil, fmt.Errorf("unhandled kind %d", def.kind)
}

func stringPred(expr string, cmp *cmpNode, args *[]any) (string, []any, error) {
	switch cmp.op {
	case OpEq:
		*args = append(*args, cmp.values[0])
		return expr + " = ?", *args, nil
	case OpNe:
		*args = append(*args, cmp.values[0])
		return expr + " <> ?", *args, nil
	case OpGt, OpGe, OpLt, OpLe:
		*args = append(*args, cmp.values[0])
		return expr + " " + sqlOp(cmp.op) + " ?", *args, nil
	case OpIn, OpOut:
		for _, v := range cmp.values {
			*args = append(*args, v)
		}
		return expr + " " + (map[bool]string{true: "IN", false: "NOT IN"}[cmp.op == OpIn]) +
			" (" + placeholders(len(cmp.values)) + ")", *args, nil
	}
	return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q", cmp.op)
}

func numberPred(expr string, cmp *cmpNode, args *[]any) (string, []any, error) {
	vals := make([]float64, 0, len(cmp.values))
	for _, v := range cmp.values {
		n, err := parseNumberLiteral(cmp.field, v)
		if err != nil {
			return "", nil, err
		}
		vals = append(vals, n)
	}
	switch cmp.op {
	case OpEq:
		*args = append(*args, vals[0])
		return expr + " = ?", *args, nil
	case OpNe:
		*args = append(*args, vals[0])
		return expr + " <> ?", *args, nil
	case OpGt, OpGe, OpLt, OpLe:
		*args = append(*args, vals[0])
		return expr + " " + sqlOp(cmp.op) + " ?", *args, nil
	case OpIn, OpOut:
		for _, v := range vals {
			*args = append(*args, v)
		}
		return expr + " " + (map[bool]string{true: "IN", false: "NOT IN"}[cmp.op == OpIn]) +
			" (" + placeholders(len(vals)) + ")", *args, nil
	}
	return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q", cmp.op)
}

func boolPred(expr string, cmp *cmpNode, args *[]any) (string, []any, error) {
	if len(cmp.values) > 1 {
		return "", nil, filterErr(cmp.pos, cmp.field, "boolean fields do not accept value lists")
	}
	b, err := parseBoolLiteral(cmp.field, cmp.values[0])
	if err != nil {
		return "", nil, err
	}
	*args = append(*args, b)
	switch cmp.op {
	case OpEq:
		return expr + " = ?", *args, nil
	case OpNe:
		return expr + " <> ?", *args, nil
	}
	return "", nil, filterErr(cmp.pos, cmp.op, "boolean fields support == and != only")
}

// datePred expands date literals to day bounds (spec 04): == on YYYY-MM-DD
// matches the whole day; =ge= starts at day start, =le= ends at day end,
// =gt= strictly after the day, =lt= strictly before it.
func datePred(expr string, cmp *cmpNode, args *[]any) (string, []any, error) {
	if cmp.op == OpIn || cmp.op == OpOut {
		return "", nil, filterErr(cmp.pos, cmp.op, "date fields do not support =in=/=out=; use ranges")
	}
	lo, hi, exact, err := parseDateLiteral(cmp.values[0])
	if err != nil {
		return "", nil, err
	}
	switch cmp.op {
	case OpEq:
		if exact {
			*args = append(*args, lo)
			return expr + " = ?", *args, nil
		}
		*args = append(*args, lo, hi)
		return "(" + expr + " >= ? AND " + expr + " <= ?)", *args, nil
	case OpGe:
		*args = append(*args, lo)
		return expr + " >= ?", *args, nil
	case OpGt:
		*args = append(*args, hi)
		return expr + " > ?", *args, nil
	case OpLe:
		*args = append(*args, hi)
		return expr + " <= ?", *args, nil
	case OpLt:
		*args = append(*args, lo)
		return expr + " < ?", *args, nil
	}
	return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q", cmp.op)
}

// compilePropertyCmp builds the EXISTS predicate against testrun_properties.
// Numeric literals coerce with CAST(value AS REAL); date literals compare
// lexically on the ISO date prefix (property values are TEXT).
func compilePropertyCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	if cmp.op == OpIn || cmp.op == OpOut {
		for _, v := range cmp.values {
			if def.kind == kPropNum && !isNumericLiteral(v) {
				return "", nil, filterErr(cmp.pos, v, "field %q is numeric; value %q is not a number", cmp.field, v)
			}
		}
		var args []any
		for _, v := range cmp.values {
			if def.kind == kPropNum {
				n, err := parseNumberLiteral(cmp.field, v)
				if err != nil {
					return "", nil, err
				}
				args = append(args, n)
			} else {
				args = append(args, v)
			}
		}
		op := "IN"
		if cmp.op == OpOut {
			op = "NOT IN"
		}
		return fmt.Sprintf(
				"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value %s (%s))",
				op, placeholders(len(args))),
			append([]any{def.prop}, args...), nil
	}

	v := cmp.values[0]
	keyArg := []any{def.prop}
	numeric := def.kind == kPropNum || isNumericLiteral(v)
	if numeric {
		n, err := parseNumberLiteral(cmp.field, v)
		if err != nil {
			return "", nil, err
		}
		expr := fmt.Sprintf(
			"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND CAST(p.value AS REAL) %s ?)",
			sqlOp(cmp.op))
		if cmp.op == OpNe {
			expr = fmt.Sprintf(
				"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND CAST(p.value AS REAL) <> ?)")
		}
		return expr, append(keyArg, n), nil
	}
	if dateOnlyRe.MatchString(v) {
		// Lexical ISO-date semantics on the stored text.
		next := nextDayString(v)
		switch cmp.op {
		case OpEq:
			return fmt.Sprintf(
					"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value LIKE ?)"),
				[]any{def.prop, v + "%"}, nil
		case OpNe:
			return fmt.Sprintf(
					"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value NOT LIKE ?)"),
				[]any{def.prop, v + "%"}, nil
		case OpGe:
			return fmt.Sprintf(
					"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value >= ?)"),
				[]any{def.prop, v}, nil
		case OpGt:
			return fmt.Sprintf(
					"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value >= ?)"),
				[]any{def.prop, next}, nil
		case OpLe:
			return fmt.Sprintf(
					"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value < ?)"),
				[]any{def.prop, next}, nil
		case OpLt:
			return fmt.Sprintf(
					"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value < ?)"),
				[]any{def.prop, v}, nil
		}
	}
	// Plain string comparison.
	return fmt.Sprintf(
		"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value %s ?)",
		sqlOp(cmp.op)), append(keyArg, v), nil
}

// nextDayString returns the lexical successor of an ISO date (day + 1);
// property date comparisons are lexical on stored text.
func nextDayString(day string) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return day
	}
	return t.AddDate(0, 0, 1).Format("2006-01-02")
}

func sqlOp(op string) string {
	switch op {
	case OpEq:
		return "="
	case OpNe:
		return "<>"
	case OpGt:
		return ">"
	case OpGe:
		return ">="
	case OpLt:
		return "<"
	case OpLe:
		return "<="
	}
	return "?"
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// Order parsing ---------------------------------------------------------------

type orderCol struct {
	field    string
	expr     string
	dir      string // "ASC" | "DESC"
	numeric  bool
	dateMs   bool
	nullable bool // emit an explicit NULLS clause (dialect parity)
}

// parseOrder validates `?order=field:dir` values (repeatable, multi-sort)
// against the resolver and appends the mandatory id tiebreaker.
func parseOrder(raw []string, resolve resolver, defField, defDir string) ([]orderCol, string, *ingest.APIError) {
	if len(raw) == 0 {
		raw = []string{defField + ":" + defDir}
	}
	specs := make([]string, 0, len(raw))
	cols := make([]orderCol, 0, len(raw)+1)
	for _, item := range raw {
		parts := strings.SplitN(item, ":", 2)
		field := strings.TrimSpace(parts[0])
		dir := "ASC"
		if len(parts) == 2 {
			dir = strings.ToUpper(strings.TrimSpace(parts[1]))
		}
		switch dir {
		case "ASC", "DESC":
		case "":
			dir = "ASC"
		default:
			return nil, "", &ingest.APIError{Status: 400, Code: "bad-order",
				Message: fmt.Sprintf("invalid order direction %q for field %q (want asc|desc)", parts[1], field)}
		}
		// Bare `order=id` (no direction) means id ASC explicitly.
		def, ok := resolve(field)
		if !ok {
			return nil, "", &ingest.APIError{Status: 400, Code: "bad-order",
				Message: fmt.Sprintf("cannot order by unknown field %q", field)}
		}
		if def.kind == kProp || def.kind == kPropNum {
			return nil, "", &ingest.APIError{Status: 400, Code: "bad-order",
				Message: fmt.Sprintf("ordering by property %q is not supported yet; order by a built-in field", field)}
		}
		if def.kind == kSet || def.kind == kSub {
			return nil, "", &ingest.APIError{Status: 400, Code: "bad-order",
				Message: fmt.Sprintf("ordering by %q is not supported (it is a set/substring filter, not a column)", field)}
		}
		if field == "success_ratio" {
			def.nullable = true
		}
		specs = append(specs, field+":"+strings.ToLower(dir))
		// orderExpr fields (verdict) sort and walk the keyset cursor on
		// their ORDER projection (severity rank), not the filter
		// projection (presented string); orderNumeric drives cursor value
		// coercion for those integer-valued expressions.
		orderExpr := def.expr
		numeric := def.kind == kNumber || def.kind == kBool
		if def.orderExpr != "" {
			orderExpr = def.orderExpr
			numeric = def.orderNumeric
		}
		cols = append(cols, orderCol{field: field, expr: orderExpr, dir: dir,
			numeric: numeric, dateMs: def.kind == kDateMs, nullable: def.nullable})
	}
	// Deterministic total order: id tiebreaker inherits the last direction.
	lastDir := cols[len(cols)-1].dir
	cols = append(cols, orderCol{field: "id", expr: "", dir: lastDir, numeric: false})
	return cols, strings.Join(specs, "|"), nil
}

// orderClause renders the ORDER BY. Nullable columns carry an explicit
// NULLS FIRST (ASC) / NULLS LAST (DESC) so both dialects place NULLs like
// SQLite's default — Postgres defaults differ and would silently break the
// keyset walk (tupleWhere matches SQLite's placement).
func orderClause(cols []orderCol, idExpr string) string {
	parts := make([]string, 0, len(cols))
	for _, c := range cols {
		expr := c.expr
		if c.field == "id" {
			expr = idExpr
		}
		part := expr + " " + c.dir
		if c.nullable {
			if c.dir == "ASC" {
				part += " NULLS FIRST"
			} else {
				part += " NULLS LAST"
			}
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ", ")
}

// Cursor (keyset `(order_key, id)`, spec 04) -----------------------------------

type cursorPayload struct {
	F string    `json:"f"` // order fingerprint
	V []*string `json:"v"` // order values in order; last = id (nil = SQL NULL)
}

func encodeCursor(fingerprint string, vals []*string) string {
	b, _ := json.Marshal(cursorPayload{F: fingerprint, V: vals})
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodeCursor validates the fingerprint and shape; value coercion happens
// per column during tuple construction.
func decodeCursor(after, fingerprint string, n int) ([]*string, *ingest.APIError) {
	if after == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(after)
	if err != nil {
		return nil, &ingest.APIError{Status: 400, Code: "bad-cursor", Message: "cursor is not valid base64"}
	}
	var p cursorPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, &ingest.APIError{Status: 400, Code: "bad-cursor", Message: "cursor payload is malformed"}
	}
	if p.F != fingerprint {
		return nil, &ingest.APIError{Status: 400, Code: "bad-cursor",
			Message: "cursor was built for a different order; drop ?after= and restart paging"}
	}
	if len(p.V) != n {
		return nil, &ingest.APIError{Status: 400, Code: "bad-cursor",
			Message: fmt.Sprintf("cursor has %d values, order needs %d", len(p.V), n)}
	}
	return p.V, nil
}

// tupleWhere builds the keyset comparison for the ordered columns. NULL
// handling matches the explicit NULLS FIRST (ASC) / NULLS LAST (DESC)
// placement orderClause emits on every dialect. Args are appended in
// placeholder order (head comparisons before the tail).
func tupleWhere(cols []orderCol, vals []*string, idExpr string, args *[]any) string {
	var rec func(i int) string
	rec = func(i int) string {
		col := cols[i]
		expr := col.expr
		if col.field == "id" {
			expr = idExpr
		}
		if i == len(cols)-1 {
			// id is never NULL.
			*args = append(*args, *vals[i])
			cmp := ">"
			if col.dir == "DESC" {
				cmp = "<"
			}
			return fmt.Sprintf("(%s %s ?)", expr, cmp)
		}
		if vals[i] == nil {
			tail := rec(i + 1)
			if col.dir == "ASC" { // NULLs first: non-NULLs sort after
				return fmt.Sprintf("((%s IS NULL AND %s) OR %s IS NOT NULL)", expr, tail, expr)
			}
			return fmt.Sprintf("(%s IS NULL AND %s)", expr, tail) // NULLs last
		}
		v, err := coerceCursorVal(col, *vals[i])
		if err != nil {
			return "0 = 1" // invalid cursor value: match nothing; handler 400s earlier
		}
		cmp := ">"
		if col.dir == "DESC" {
			cmp = "<"
		}
		*args = append(*args, v, v)
		tail := rec(i + 1)
		if col.dir == "DESC" && col.nullable {
			// NULLS LAST: comparisons never match NULL, so the NULL rows —
			// which sort after every non-NULL — must be unioned in explicitly.
			return fmt.Sprintf("(%s %s ? OR (%s = ? AND %s) OR %s IS NULL)", expr, cmp, expr, tail, expr)
		}
		return fmt.Sprintf("(%s %s ? OR (%s = ? AND %s))", expr, cmp, expr, tail)
	}
	return rec(0)
}

func coerceCursorVal(col orderCol, s string) (any, error) {
	switch {
	case col.numeric:
		return strconv.ParseFloat(s, 64)
	case col.dateMs:
		return strconv.ParseInt(s, 10, 64)
	default:
		return s, nil
	}
}

// cursorValsFromRow stringifies the last row's order values for encoding.
func cursorValsFromRow(cols []orderCol, scanVals []any, id string) []*string {
	out := make([]*string, 0, len(cols))
	for i := 0; i < len(cols)-1; i++ {
		v := scanVals[i]
		switch t := v.(type) {
		case nil:
			out = append(out, nil)
		case int64:
			s := strconv.FormatInt(t, 10)
			out = append(out, &s)
		case float64:
			s := strconv.FormatFloat(t, 'g', -1, 64)
			out = append(out, &s)
		case string:
			s := t
			out = append(out, &s)
		case []byte:
			s := string(t)
			out = append(out, &s)
		default:
			out = append(out, nil)
		}
	}
	out = append(out, &id)
	return out
}
