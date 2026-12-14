// The autolink resolver's query plane (openspec fix-case-view task 3b):
// batch suffix-resolution of RUN|DFC|SUG|CASE tokens against the
// project's runs, defects, triage suggestions and test cases. The probe
// rides the portable suffix-expression index (migration 00053:
// UPPER(SUBSTR(id, LENGTH(id) - 6, 7))) — the badge's last-7 law, never
// a front cut. The answer carries ONLY ids and counts (no titles, no
// names): a resolved chip routes to the entity view, which applies its
// own gates; the resolver leaks nothing beyond project-scoped
// existence. Hidden entities never resolve (the no-leak law).
package query

import (
	"context"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
)

// RefTokenRe validates one wire token: PREFIX-XXXXXXX (7 tail chars,
// case-insensitive prefix per the display law's badge form).
var refTokenRe = regexp.MustCompile(`^(?i:(RUN|DFC|SUG|CASE))-([0-9A-Za-z]{7})$`)

// MaxResolveRefs caps one batch (the wire contract; UI sends ≤50).
const MaxResolveRefs = 50

// RefResolution is one token's answer: the unique entity id ("" when
// ambiguous), and how many entities share the suffix (0 = unresolved).
type RefResolution struct {
	ID    string `json:"id"`
	Count int64  `json:"count"`
}

// refKind is one probe target: table, the hidden predicate ("" when
// the entity has no hidden column), and the kind the token prefix maps
// onto (one table can serve two prefixes — defects and suggestions
// both live in their own tables here).
type refKind struct {
	prefix string
	kind   string
	table  string
	hidden string // " AND hidden = 0" when the table carries the seam
}

var refKinds = []refKind{
	{prefix: "RUN", kind: "run", table: "testruns", hidden: " AND hidden = 0"},
	{prefix: "DFC", kind: "defect", table: "defects", hidden: ""},
	{prefix: "SUG", kind: "suggestion", table: "triage_suggestions", hidden: ""},
	{prefix: "CASE", kind: "case", table: "test_cases", hidden: " AND hidden = 0"},
}

// ResolveRefs answers each well-formed token with its resolution for
// the project. Malformed tokens refuse the whole batch (400 — the
// caller built the wire wrong); well-formed unknown tokens simply
// answer nothing.
func (s *Service) ResolveRefs(ctx context.Context, org, project string, tokens []string) (map[string]RefResolution, *ingest.APIError) {
	if len(tokens) == 0 {
		return map[string]RefResolution{}, nil
	}
	if len(tokens) > MaxResolveRefs {
		return nil, badReq("bad-refs",
			"at most %d tokens per batch", MaxResolveRefs)
	}
	// canonical token set, grouped by prefix for the per-kind probes
	tokensByPrefix := map[string][]string{}
	for _, raw := range tokens {
		m := refTokenRe.FindStringSubmatch(strings.TrimSpace(raw))
		if m == nil {
			return nil, badReq("bad-ref", "ref tokens read PREFIX-XXXXXXX, got %q", raw)
		}
		tok := strings.ToUpper(m[1] + "-" + m[2])
		tokensByPrefix[strings.ToUpper(m[1])] = append(tokensByPrefix[strings.ToUpper(m[1])], tok)
	}
	out := map[string]RefResolution{}
	for _, k := range refKinds {
		toks := dedupe(tokensByPrefix[k.prefix])
		if len(toks) == 0 {
			continue
		}
		tails := make([]string, len(toks))
		ph := make([]string, len(toks))
		args := make([]any, 0, len(toks)+3)
		args = append(args, project, org)
		for i, t := range toks {
			tails[i] = strings.ToUpper(t[len(t)-7:])
			ph[i] = "?"
			args = append(args, tails[i])
		}
		q := `SELECT UPPER(SUBSTR(id, LENGTH(id) - 6, 7)), COUNT(*), MIN(id)
			FROM ` + k.table + ` WHERE project_id = ? AND org_id = ?` + k.hidden + `
			AND UPPER(SUBSTR(id, LENGTH(id) - 6, 7)) IN (` + strings.Join(ph, ", ") + `)
			GROUP BY UPPER(SUBSTR(id, LENGTH(id) - 6, 7))`
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
		if err != nil {
			return nil, s.internalQ(err)
		}
		countByTail := map[string]int64{}
		idByTail := map[string]string{}
		for rows.Next() {
			var tail string
			var n int64
			var id string
			if err := rows.Scan(&tail, &n, &id); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the per-kind loop: a defer would stack one close per kind until the function returns
				return nil, s.internalQ(err)
			}
			countByTail[tail] = n
			idByTail[tail] = id
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, s.internalQ(err)
		}
		_ = rows.Close()
		for _, t := range toks {
			tail := strings.ToUpper(t[len(t)-7:])
			if n, ok := countByTail[tail]; ok {
				r := RefResolution{Count: n}
				if n == 1 {
					r.ID = idByTail[tail]
				}
				out[t] = r
			}
		}
	}
	return out, nil
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
