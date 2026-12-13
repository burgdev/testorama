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
	"github.com/burgdev/testorama/internal/model"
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
	case kProp:
		return compilePropertyCmp(cmp, def)
	case kPropNum:
		return compileNumericPropCmp(cmp, def)
	case kPropTyped:
		return compileTypedPropCmp(cmp, def)
	case kMilestone:
		return compileMilestoneCmp(cmp, def)
	case kIsNull:
		return compileIsNullCmp(cmp, def)
	case kFTS:
		return compileFtsCmp(cmp, def)
	case kText:
		if len(cmp.values) > 1 {
			return "", nil, filterErr(cmp.pos, cmp.field,
				"field %q takes one search term (value lists are not supported)", cmp.field)
		}
		return compileTextCmp(cmp, def)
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
	case kLabelSet:
		return compileLabelSetCmp(cmp, def)
	}
	if len(cmp.values) > 1 && cmp.op != OpIn && cmp.op != OpOut {
		return "", nil, filterErr(cmp.pos, cmp.field, "value lists are only valid with =in= or =out=")
	}
	return compileColCmp(def.expr, def, cmp)
}

// compileMilestoneCmp builds the `milestone` predicate: each value is
// either a service-resolved TOKEN (@current/@previous → def.tokens,
// comparing l.milestone_id = ? against the concrete id) or a NAME/ALIAS
// (EXISTS over milestones.name / milestone_aliases.name, both bound to
// the same value). == / =in= OR the per-value probes; != / =out= negate
// the whole (an unassigned run honestly matches "not X"). Ordering
// operators refuse: names have no order.
func compileMilestoneCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	// The operator spelling of the NULL-ness field: milestone=isnull=true
	// is milestone.isnull==true verbatim (the field-style stays first-
	// class; =isnull= is the superset spelling some RSQL dialects use).
	if cmp.op == OpIsnull {
		return compileIsNullCmp(cmp, fieldDef{expr: "l.milestone_id", kind: kIsNull})
	}
	switch cmp.op {
	case OpEq, OpNe, OpIn, OpOut:
	default:
		return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q for field %q (want ==, !=, =in= or =out=; order by created instead)", cmp.op, cmp.field)
	}
	var probes []string
	var args []any
	for _, v := range cmp.values {
		if id, ok := def.tokens[v]; ok {
			if id == "" {
				// The token has no referent (no open milestone for @current,
				// only one for @previous): == matches nothing, != matches
				// everything — the honest answer.
				if cmp.op == OpEq || cmp.op == OpIn {
					probes = append(probes, "0 = 1")
				} else {
					probes = append(probes, "1 = 1")
				}
				continue
			}
			probes = append(probes, "l.milestone_id = ?")
			args = append(args, id)
			continue
		}
		probes = append(probes, `(EXISTS (SELECT 1 FROM milestones m WHERE m.id = l.milestone_id AND m.name = ?)
			OR EXISTS (SELECT 1 FROM milestone_aliases ma WHERE ma.milestone_id = l.milestone_id AND ma.name = ?))`)
		args = append(args, v, v)
	}
	probe := "(" + strings.Join(probes, " OR ") + ")"
	if cmp.op == OpNe || cmp.op == OpOut {
		probe = "NOT " + probe
	}
	return probe, args, nil
}

// compileIsNullCmp builds the NULL-ness boolean: ==true → IS NULL,
// ==false → IS NOT NULL (portable on both dialects; a bare boolean = 1
// comparison is not). != flips.
func compileIsNullCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	if len(cmp.values) > 1 {
		return "", nil, filterErr(cmp.pos, cmp.field, "boolean fields do not accept value lists")
	}
	wantNull, err := parseBoolLiteral(cmp.field, cmp.values[0])
	if err != nil {
		return "", nil, err
	}
	if cmp.op == OpNe {
		wantNull = 1 - wantNull // flip
	} else if cmp.op != OpEq && cmp.op != OpIsnull {
		return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q for field %q (want ==, != or =isnull=)", cmp.op, cmp.field)
	}
	if wantNull == 1 {
		return def.expr + " IS NULL", nil, nil
	}
	return def.expr + " IS NOT NULL", nil, nil
}

// compileTypedPropCmp builds the CONFIRMED-type property comparison
// (property_keys driving RSQL semantics — the user's law: the confirmed
// type drives comparison):
//
//	int/float base key  → numeric CAST comparisons (any operator);
//	commit              → equality/in/out only (never numeric order);
//	semver base key     → exact string equality (ordering belongs to the
//	                      derived groups: version.major =gt= 1);
//	date/enum/text      → string comparisons (lexical — date values are
//	                      stored raw text; normalize via a derived key);
//	derived keys        → testrun_derived rows; int/float/date compare on
//	                      num_value (the typed projection), text on value.
func compileTypedPropCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	if cmp.op == OpIsnull {
		return propKeyAbsentCmp(cmp, def) // the key question is type-independent
	}
	if cmp.op == OpContains {
		return "", nil, propContainsRefusal(cmp)
	}
	if cmp.op == OpIn || cmp.op == OpOut {
		return compileTypedPropIn(cmp, def)
	}
	if len(cmp.values) > 1 {
		return "", nil, filterErr(cmp.pos, cmp.field, "value lists are only valid with =in= or =out=")
	}
	v := cmp.values[0]
	if emptyCompare(cmp) {
		// key=='' on every property kind answers the stored empty value (D7).
		return def.typedPropStringCmp(cmp, "")
	}
	orderOp := cmp.op == OpGt || cmp.op == OpGe || cmp.op == OpLt || cmp.op == OpLe
	switch def.propType {
	case "commit":
		if orderOp {
			return "", nil, filterErr(cmp.pos, cmp.op, "field %q is commit-typed: equality only (git.commit == abc1234); commits never sort numerically", cmp.field)
		}
		return def.typedPropStringCmp(cmp, v)
	case "semver":
		if orderOp && !def.derived {
			return "", nil, filterErr(cmp.pos, cmp.op, "field %q is semver-typed: exact equality only; order through the derived groups (version.major =gt= 1)", cmp.field)
		}
		return def.typedPropStringCmp(cmp, v)
	case "int", "float":
		n, err := parseNumberLiteral(cmp.field, v)
		if err != nil {
			return "", nil, filterErr(cmp.pos, v, "field %q is %s-typed; value %q is not a number", cmp.field, def.propType, v)
		}
		// The confirmed numeric lanes read the write-time projection too
		// (fable B3-01): p.num_value for base keys, d.num_value for derived
		// groups — the query-time CAST(p.value AS REAL) is gone on both
		// (float4 collisions above 2^24 on Postgres; junk under the same
		// key could reach the cast and 500).
		if def.derived {
			return fmt.Sprintf("EXISTS (SELECT 1 FROM testrun_derived d WHERE d.testrun_id = l.id AND d.key = ? AND d.num_value IS NOT NULL AND d.num_value %s ?)",
				sqlOp(cmp.op)), []any{def.prop, n}, nil
		}
		return fmt.Sprintf("EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.num_value IS NOT NULL AND p.num_value %s ?)",
			sqlOp(cmp.op)), []any{def.prop, n}, nil
	case "date":
		if def.derived {
			// Derived date groups carry the ms projection in num_value.
			ms, _, _, derr := parseDateLiteral(v)
			if derr != nil {
				return "", nil, filterErr(cmp.pos, v, "field %q is date-typed (derived); value %q is not a date/datetime", cmp.field, v)
			}
			return fmt.Sprintf("EXISTS (SELECT 1 FROM testrun_derived d WHERE d.testrun_id = l.id AND d.key = ? AND d.num_value IS NOT NULL AND d.num_value %s ?)",
				sqlOp(cmp.op)), []any{def.prop, ms}, nil
		}
		if orderOp {
			return "", nil, filterErr(cmp.pos, cmp.op, "field %q is date-typed: raw property text compares only for equality; use a normalized (derived) key for ranges", cmp.field)
		}
		return def.typedPropStringCmp(cmp, v)
	default: // text, enum
		return def.typedPropStringCmp(cmp, v)
	}
}

// emptyCompare reports the empty-literal equality (== or != against the
// empty string) the no value group's link speaks (add-no-value-groups D7).
func emptyCompare(cmp *cmpNode) bool {
	return (cmp.op == OpEq || cmp.op == OpNe) && len(cmp.values) == 1 && cmp.values[0] == ""
}

// typedPropStringCmp is the string-lane comparison for kPropTyped
// fields (equality/inequality and lexical ordering where allowed).
func (f fieldDef) typedPropStringCmp(cmp *cmpNode, v string) (string, []any, error) {
	table := "testrun_properties"
	if f.derived {
		table = "testrun_derived"
	}
	return fmt.Sprintf("EXISTS (SELECT 1 FROM %s tpd WHERE tpd.testrun_id = l.id AND tpd.key = ? AND tpd.value %s ?)",
		table, sqlOp(cmp.op)), []any{f.prop, v}, nil
}

// compileTypedPropIn handles =in=/=out= for typed properties (strings
// for the text lanes, numbers for int/float, dates as ms for derived
// date groups).
func compileTypedPropIn(cmp *cmpNode, def fieldDef) (string, []any, error) {
	table := "testrun_properties"
	if def.derived {
		table = "testrun_derived"
	}
	numeric := def.propType == "int" || def.propType == "float" || (def.derived && def.propType == "date")
	var args []any
	for _, v := range cmp.values {
		if numeric {
			n, err := parseNumberLiteral(cmp.field, v)
			if err != nil {
				return "", nil, filterErr(cmp.pos, v, "field %q is %s-typed; value %q is not a number", cmp.field, def.propType, v)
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
	proj := "tpd.value"
	if numeric {
		proj = "tpd.num_value" // the write-time projection (both lanes)
	}
	return fmt.Sprintf("EXISTS (SELECT 1 FROM %s tpd WHERE tpd.testrun_id = l.id AND tpd.key = ? AND %s %s (%s))",
		table, proj, op, placeholders(len(args))), append([]any{def.prop}, args...), nil
}

// compileSetCmp builds the kSet predicate (case membership, add-case-
// collaboration slice 3.2): == / =in= select cases carrying any of the
// values; != / =out= are the complement — NOT EXISTS — so an EMPTY set
// honestly matches "does not have x" (an owner-less case is not owned
// by anyone). Other operators refuse: membership has no order. A def
// carrying a vocab validates values against it (milestone.status).
func compileSetCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	negate := cmp.op == OpNe || cmp.op == OpOut
	if !negate && cmp.op != OpEq && cmp.op != OpIn {
		return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q for field %q (want ==, !=, =in= or =out=)", cmp.op, cmp.field)
	}
	for _, v := range cmp.values {
		if def.vocab != nil && !contains(def.vocab, v) {
			return "", nil, filterErr(cmp.pos, v, "invalid value %q for field %q (want one of %s)",
				v, cmp.field, strings.Join(def.vocab, "|"))
		}
	}
	valSQL := "= ?"
	if len(cmp.values) > 1 {
		valSQL = "IN (" + placeholders(len(cmp.values)) + ")"
	}
	// Two-slot templates (the case milestone name|alias OR) render the
	// value predicate in EVERY slot, so the args repeat per slot too —
	// N placeholders per slot, N args per slot (placeholder/arg parity
	// is what makes =in= lists execute instead of 500ing).
	slots := strings.Count(def.sub, "%s")
	var probe string
	if slots > 1 {
		probe = fmt.Sprintf(def.sub, loArgs(valSQL, slots)...)
	} else {
		probe = fmt.Sprintf(def.sub, valSQL)
	}
	var args []any
	for i := 0; i < slots; i++ {
		for _, v := range cmp.values {
			args = append(args, v)
		}
	}
	if negate {
		probe = "NOT " + probe
	}
	return probe, args, nil
}

// compileLabelSetCmp builds the kLabelSet predicate (fix-label-leaf-expansion):
// label membership over the grouping CTE's rows (latest, non-hidden results,
// the kind in def.prop). The probe is ROW-INDEPENDENT (the security review's
// S1 and S2): its subqueries (`SELECT tr.testrun_id ...`) name no outer row
// and bind the scope's project ids, so each engine evaluates them ONCE
// (SQLite materializes an uncorrelated IN list; Postgres hashes the SubPlan),
// where a correlated EXISTS re-ran per run (SQLite, no ANALYZE) and per
// result row on the results and history filters (Postgres under OR/NOT).
// The valued part is FENCED, `(NOT (l.id NOT IN (...)))`, never a bare
// `l.id IN (...)` (fix round 2, F1): Postgres pulls a top-level IN subquery
// up into a JOIN (prepjointree.c, pull_up_sublinks_qual_recurse; a semi join,
// reduced to a plain one by the DISTINCT inner), which
// runs per outer row on both surfaces (per result row on the results shape,
// per run on the list) and is never a SubPlan, so the once-proof could not
// see it; a SubLink under NOT, an ALL (NOT IN) and anything under OR it leaves
// alone — a hashed SubPlan, the planner law the `!=` form already rides. The
// fence is NULL-safe (testrun_id is NOT NULL): NOT (x NOT IN S) is x IN S.
// Non-empty values are one fenced IN over the value list (a run answers once:
// IN tests membership, never joins); the EMPTY literal is the no-value union
// (`IN (a stored empty value)` OR `NOT IN (any value of the kind)`: both
// halves under OR, never pulled up, hashed/materialized once), also inside
// lists; != / =out= wrap the whole in NOT. Ordering operators, ~= and
// =isnull= refuse. The probe's test_results alias is `tr`, never `r` (an
// enclosing result query owns `r`).
//
// The probe is SELECT DISTINCT (fix-label-leaf-hash-by-runs): Postgres hashes
// an ANY/ALL SubPlan only while its row estimate fits hash_mem (about 150k
// rows at this width, work_mem 4 MB x hash_mem_multiplier 2). Without
// DISTINCT the estimate is one row per labelled (latest result, label) pair,
// so a project near 150k latest results crossed the line and every probe
// became a plain SubPlan over a Materialize, rescanned per outer testrun.
// DISTINCT sizes the set by testruns; the set's membership is unchanged.
// It moves the gate, it does not remove it: past about 150k testruns in the
// planner's estimate of the probe (the runs its join can touch in scope, not
// only the labelled ones) the probe un-hashes again, and no query deadline
// backs it yet (fix-query-deadline, deferred).
func compileLabelSetCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	negate := cmp.op == OpNe || cmp.op == OpOut
	if !negate && cmp.op != OpEq && cmp.op != OpIn {
		return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q for label field %q (want ==, !=, =in= or =out=; the empty value '' is the no value spelling)", cmp.op, cmp.field)
	}
	if len(cmp.values) > 1 && cmp.op != OpIn && cmp.op != OpOut {
		return "", nil, filterErr(cmp.pos, cmp.field, "value lists are only valid with =in= or =out=")
	}
	scopeSQL := "(NULL)" // no scope: nothing is a member
	if len(def.scope) > 0 {
		scopeSQL = "(" + placeholders(len(def.scope)) + ")"
	}
	sub := func(tail string) string {
		return "SELECT DISTINCT tr.testrun_id FROM label_values lv JOIN result_labels rl ON rl.label_id = lv.id JOIN test_results tr ON tr.rid = rl.result_rid WHERE lv.project_id IN " +
			scopeSQL + " AND lv.kind = ? AND tr.is_latest = 1 AND tr.hidden = 0" + tail
	}
	// scoped appends one subquery's bound args: the scope ids, then the kind.
	scoped := func(args []any) []any {
		for _, id := range def.scope {
			args = append(args, id)
		}
		return append(args, def.prop)
	}
	var vals []any
	wantEmpty := false
	for _, v := range cmp.values {
		if v == "" {
			wantEmpty = true
		} else {
			vals = append(vals, v)
		}
	}
	var parts []string
	var args []any
	if len(vals) > 0 {
		// The fence (NOT (l.id NOT IN (...)), not a bare IN): Postgres converts a
		// top-level IN into a semi join run per outer row; under NOT it stays a
		// hashed SubPlan evaluated once. NULL-safe: testrun_id is NOT NULL.
		parts = append(parts, "(NOT (l.id NOT IN ("+sub(" AND lv.value IN ("+placeholders(len(vals))+")")+")))")
		args = append(scoped(args), vals...)
	}
	if wantEmpty {
		parts = append(parts,
			"l.id IN ("+sub(" AND lv.value = ''")+")",
			"l.id NOT IN ("+sub("")+")")
		args = scoped(args)
		args = scoped(args)
	}
	probe := "(" + strings.Join(parts, " OR ") + ")"
	if negate {
		probe = "NOT " + probe
	}
	return probe, args, nil
}

// loArgs repeats s n times for multi-slot templates.
func loArgs(s string, n int) []any {
	out := make([]any, n)
	for i := range out {
		out[i] = s
	}
	return out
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

// compileTextCmp builds the kText predicate (a plain column's contains
// arm, add-ui-page-anatomy task 2.B): ~= only, one term, and the
// predicate the defects search's ?q= applies today (internal/triage/
// defects.go: `title LIKE ?`, the term between two percent signs), so
// the filter's read of the feed and the search's agree on every plain
// word on each dialect (LIKE is case-insensitive on SQLite and
// case-sensitive on Postgres: per dialect, exactly as ?q= is; never
// ILIKE, which would diverge from ?q= on Postgres). The one honest
// difference: the TERM's LIKE wildcards are escaped here (the user's %
// is literal), where ?q= would read them as wildcards. An empty term
// matches nothing (0 = 1), never an error and never a scan.
func compileTextCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	if cmp.op != OpContains {
		return "", nil, filterErr(cmp.pos, cmp.op,
			"unsupported operator %q for field %q (want ~=, a contains search)", cmp.op, cmp.field)
	}
	term := cmp.values[0]
	if strings.TrimSpace(term) == "" {
		return "0 = 1", nil, nil
	}
	return def.expr + " LIKE ? ESCAPE '" + likeEsc + "'", []any{"%" + escapeLike(term) + "%"}, nil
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

// compileFtsCmp builds the full-text contains predicate (add-message-
// search): the term's whitespace tokens resolve against the DICTIONARY
// (never the results table), then the hashes join results through the
// id column. ~= only — a full-text term is one phrase; == would read as
// exact-match and value lists have no meaning over free text.
//
// Engine lanes (def.dialect, stamped by the service resolver):
//
//	SQLite   FTS5 MATCH over the dictionary's external-content index —
//	         each token a quoted prefix query ("conn"*), ANDed. The
//	         id IN (hash…hash) probe rides the partial ix_results_<id>
//	         index; FTS carries the term side.
//	Postgres no FTS5: the same dictionary JOIN with ILIKE contains —
//	         literal substring (case-insensitive), LIKE wildcards in the
//	         TERM escaped so the user's % is literal.
//
// An empty/whitespace term honestly matches nothing (0 = 1) — it is
// never an error and never a fallback scan.
func compileFtsCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	if cmp.op != OpContains {
		return "", nil, filterErr(cmp.pos, cmp.op,
			"unsupported operator %q for field %q (want ~= — full-text contains)", cmp.op, cmp.field)
	}
	if len(cmp.values) > 1 {
		return "", nil, filterErr(cmp.pos, cmp.field, "field %q takes one search term", cmp.field)
	}
	term := cmp.values[0]
	if strings.TrimSpace(term) == "" {
		return "0 = 1", nil, nil // an empty term matches nothing, honestly
	}
	if def.dialect == "postgres" {
		// The 2-arg ESCAPE form is portable: pgx honors the backslash
		// escape the SQLite lane uses everywhere else in this package.
		return fmt.Sprintf(
			"EXISTS (SELECT 1 FROM %s d WHERE d.hash = r.%s AND d.text ILIKE ? ESCAPE '%s')",
			def.dict, def.idCol, likeEsc), []any{"%" + escapeLike(term) + "%"}, nil
	}
	// SQLite: FTS5 word-prefix MATCH over the dictionary, hashes down
	// to the id column. ftsMatchQuery builds the parameter — the SQL
	// stays a fixed literal.
	match := ftsMatchQuery(term)
	if match == "" {
		return "0 = 1", nil, nil // quote-only term: MATCH '' is an FTS5 syntax error (500)
	}
	return fmt.Sprintf(
		"r.%s IN (SELECT d.hash FROM %s d JOIN %s_fts f ON f.rowid = d.rowid WHERE %s_fts MATCH ?)",
		def.idCol, def.dict, def.dict, def.dict), []any{match}, nil
}

// ftsMatchQuery builds the FTS5 MATCH parameter from a user term:
// whitespace tokens → quoted prefix queries (unicode61 tokenization is
// case/diacritics-folding, so the raw case is irrelevant), ANDed (FTS5
// implicit AND). Quotes inside a token are dropped — a token that
// becomes empty is skipped; a term with no usable token yields "" and
// the caller's IN-probe matches nothing (the empty-dictionary guard is
// the MATCH itself: ” never parses as a query, so the caller checks
// first).
func ftsMatchQuery(term string) string {
	var b strings.Builder
	for _, tok := range strings.Fields(term) {
		tok = strings.Map(func(r rune) rune {
			if r == '"' {
				return -1
			}
			return r
		}, tok)
		if tok == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteByte('"')
		b.WriteString(tok)
		b.WriteString("\"*")
	}
	return b.String()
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
	// The comparison is a LITERAL 1/0 against a parenthesized expr,
	// never a bound parameter and never a chained comparison operator:
	//   - PG rejects chained comparisons ("COALESCE(…) > 0 = $1" is a
	//     syntax error there; SQLite accepts and left-associates);
	//   - boolean-typed-on-PG exprs cannot take an int parameter (pgx
	//     refuses) and int columns cannot take TRUE/FALSE on PG — the
	//     defs normalize computed booleans to the same 0/1 CASE shape as
	//     the stored columns, so a 0/1 literal serves every def on both
	//     dialects.
	switch cmp.op {
	case OpEq:
		return "(" + expr + ") = " + boolLiteral(b), nil, nil
	case OpNe:
		return "(" + expr + ") <> " + boolLiteral(b), nil, nil
	}
	return "", nil, filterErr(cmp.pos, cmp.op, "boolean fields support == and != only")
}

// boolLiteral renders a stored-boolean comparison value: every boolean
// projection in the registries is 0/1 on both dialects (stored integer
// columns and CASE-normalized computed exprs alike).
func boolLiteral(b int) string {
	if b == 1 {
		return "1"
	}
	return "0"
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

// compilePropertyCmp builds the EXISTS predicate against testrun_properties
// (UNCONFIRMED-type properties). The fable B3-01/B3-02 laws:
//
//   - equality and membership (==, !=, =in=, =out=) are EXACT STRING
//     comparison — the confirmed registry drives numeric comparison, and
//     an unconfirmed key has none (build==42 no longer matches 42.0);
//   - ordering operators (=gt= =ge= =lt= =le=) with a strict-numeric
//     literal read the WRITE-TIME projection p.num_value (maintained by
//     the ingest seam under model.PropNumValue) — never a query-time
//     CAST: SQLite coerced junk text to 0 (silently wrong rows) and
//     Postgres raised 22P02 at REAL/float4 precision (an opaque 500);
//     a run whose stored value is junk has a NULL projection and is
//     honestly excluded;
//   - a date-only literal keeps the lexical ISO-date semantics on the
//     stored text (property values are TEXT);
//   - =isnull= asks about the KEY (absent/present), not a value;
//   - ~= refuses with guidance — properties are exact values, not free
//     text (the full-text lanes are message~= / trace~=).
func compilePropertyCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	if cmp.op == OpIsnull {
		return propKeyAbsentCmp(cmp, def)
	}
	if cmp.op == OpContains {
		return "", nil, propContainsRefusal(cmp)
	}
	if len(cmp.values) > 1 && cmp.op != OpIn && cmp.op != OpOut {
		return "", nil, filterErr(cmp.pos, cmp.field, "value lists are only valid with =in= or =out=")
	}
	switch cmp.op {
	case OpEq, OpNe, OpIn, OpOut, OpGt, OpGe, OpLt, OpLe:
	default:
		return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q for field %q", cmp.op, cmp.field)
	}
	if cmp.op == OpIn || cmp.op == OpOut {
		// Exact string membership (the equality ruling).
		op := "IN"
		if cmp.op == OpOut {
			op = "NOT IN"
		}
		args := make([]any, 0, len(cmp.values)+1)
		args = append(args, def.prop)
		for _, v := range cmp.values {
			args = append(args, v)
		}
		return fmt.Sprintf(
			"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value %s (%s))",
			op, placeholders(len(cmp.values))), args, nil
	}

	v := cmp.values[0]
	// ONLY the ordering operators read the numeric projection (the
	// ruling: no confirmed type → no numeric equality; ==/!= compare
	// the stored text exactly).
	if cmp.op == OpGt || cmp.op == OpGe || cmp.op == OpLt || cmp.op == OpLe {
		if n, ok := model.PropNumValue(v); ok {
			// Ordering over the write-time numeric projection: junk values
			// never coerce, never 500 — they simply have no projection.
			return fmt.Sprintf(
				"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.num_value IS NOT NULL AND p.num_value %s ?)",
				sqlOp(cmp.op)), []any{def.prop, n}, nil
		}
	}
	if dateOnlyRe.MatchString(v) {
		// Lexical ISO-date semantics on the stored text.
		next := nextDayString(v)
		switch cmp.op {
		case OpEq:
			return "EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value LIKE ?)",
				[]any{def.prop, v + "%"}, nil
		case OpNe:
			return "EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value NOT LIKE ?)",
				[]any{def.prop, v + "%"}, nil
		case OpGe:
			return "EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value >= ?)",
				[]any{def.prop, v}, nil
		case OpGt:
			return "EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value >= ?)",
				[]any{def.prop, next}, nil
		case OpLe:
			return "EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value < ?)",
				[]any{def.prop, next}, nil
		case OpLt:
			return "EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value < ?)",
				[]any{def.prop, v}, nil
		}
	}
	// Plain string comparison.
	return fmt.Sprintf(
		"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value %s ?)",
		sqlOp(cmp.op)), append([]any{def.prop}, v), nil
}

// compileNumericPropCmp builds the EXISTS predicate for a
// REGISTRY-DECLARED numeric field (kPropNum — the field registry's
// numeric kind; build_order → prop build.order). FABLE-DECIDED
// (B3R2-02): kPropNum keeps numeric comparison — "confirmed" in the
// B3-01 ruling covers registry-declared numerics as well as
// property_keys rows with status='confirmed', and a field the registry
// itself declares numeric is the strongest confirmation there is. The
// untyped ruling (exact string equality) stands for UNCONFIRMED keys
// only. Every operator reads the write-time projection p.num_value
// (build_order==42 matches "42.0" and "05"), and literals ride the
// strict PropNumValue grammar (B3R2-03: 400 on junk and non-finite/
// non-decimal spellings — never a bound NaN that splits the
// dialects).
func compileNumericPropCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	if cmp.op == OpIsnull {
		return propKeyAbsentCmp(cmp, def) // the key question is type-independent
	}
	if cmp.op == OpContains {
		return "", nil, propContainsRefusal(cmp)
	}
	if len(cmp.values) > 1 && cmp.op != OpIn && cmp.op != OpOut {
		return "", nil, filterErr(cmp.pos, cmp.field, "value lists are only valid with =in= or =out=")
	}
	switch cmp.op {
	case OpEq, OpNe, OpIn, OpOut, OpGt, OpGe, OpLt, OpLe:
	default:
		return "", nil, filterErr(cmp.pos, cmp.op, "unsupported operator %q for field %q", cmp.op, cmp.field)
	}
	if emptyCompare(cmp) {
		// The empty literal is the "no value" spelling, not a number (D7): a
		// stored empty value has no numeric projection, only the text lane
		// answers it.
		return def.typedPropStringCmp(cmp, "")
	}
	nums := make([]float64, 0, len(cmp.values))
	for _, v := range cmp.values {
		n, err := parseNumberLiteral(cmp.field, v)
		if err != nil {
			return "", nil, err
		}
		nums = append(nums, n)
	}
	args := make([]any, 0, len(nums)+1)
	args = append(args, def.prop)
	for _, n := range nums {
		args = append(args, n)
	}
	if cmp.op == OpIn || cmp.op == OpOut {
		op := "IN"
		if cmp.op == OpOut {
			op = "NOT IN"
		}
		return fmt.Sprintf(
			"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.num_value IS NOT NULL AND p.num_value %s (%s))",
			op, placeholders(len(nums))), args, nil
	}
	return fmt.Sprintf(
		"EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.num_value IS NOT NULL AND p.num_value %s ?)",
		sqlOp(cmp.op)), args, nil
}

// propContainsRefusal is the B3-02 ruling for ~= on a property: a 400
// whose guidance names the exact-match operator and the full-text
// lanes (branch~=feat is the first thing a user tries after learning
// message~=timeout — it must never compile to broken SQL).
func propContainsRefusal(cmp *cmpNode) error {
	return filterErr(cmp.pos, cmp.op,
		"unsupported operator ~= for property %q (properties are exact values, not free text; use == for exact match or the full-text fields message~= and trace~=)", cmp.field)
}

// propKeyAbsentCmp is the B3-02 ruling for =isnull= on a property: the
// question is about the KEY, not a value — true asks for runs WITHOUT
// the key (NOT EXISTS), false for runs carrying it (EXISTS). The
// inner-join law leaves no other way to ask "testruns that lack this
// property", and the key exists independently of any value shape.
func propKeyAbsentCmp(cmp *cmpNode, def fieldDef) (string, []any, error) {
	if len(cmp.values) > 1 {
		return "", nil, filterErr(cmp.pos, cmp.field, "boolean fields do not accept value lists")
	}
	wantAbsent, err := parseBoolLiteral(cmp.field, cmp.values[0])
	if err != nil {
		return "", nil, err
	}
	if cmp.op == OpNe {
		wantAbsent = 1 - wantAbsent // flip (same spelling as compileIsNullCmp)
	}
	table := "testrun_properties"
	if def.derived {
		table = "testrun_derived"
	}
	probe := fmt.Sprintf("EXISTS (SELECT 1 FROM %s p WHERE p.testrun_id = l.id AND p.key = ?)", table)
	if wantAbsent == 1 {
		return "NOT " + probe, []any{def.prop}, nil
	}
	return probe, []any{def.prop}, nil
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
		case "ASC", "":
			dir = "ASC"
		case "DESC":
			dir = "DESC"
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
		if def.kind == kProp || def.kind == kPropNum || def.kind == kPropTyped {
			return nil, "", &ingest.APIError{Status: 400, Code: "bad-order",
				Message: fmt.Sprintf("ordering by property %q is not supported yet; order by a built-in field", field)}
		}
		// kLabelSet is a forward-safe guard only: no HTTP path hands parseOrder
		// the per-request resolver (every caller passes a static one, and
		// ListTestRuns the property refusal above), so it cannot be reached
		// over HTTP; P5b pins it directly with a stub resolver.
		if def.kind == kSet || def.kind == kSub || def.kind == kFTS || def.kind == kText || def.kind == kLabelSet {
			return nil, "", &ingest.APIError{Status: 400, Code: "bad-order",
				Message: fmt.Sprintf("ordering by %q is not supported (it is a set/substring/full-text filter, not a column)", field)}
		}
		if def.kind == kMilestone || def.kind == kIsNull {
			return nil, "", &ingest.APIError{Status: 400, Code: "bad-order",
				Message: fmt.Sprintf("ordering by %q is not supported (identity/NULL-ness filter); order by created or finished", field)}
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
