package query

// fts_test.go — the message/trace full-text filter dimension
// (openspec add-message-search): the ~= grammar (parse, single-term
// guard, quoted phrases), the FTS term builder, the dialect compile
// lanes (SQLite MATCH vs Postgres ILIKE), the operator/order refusals,
// and the end-to-end surface over a seeded dictionary — including the
// owner-shape evidence bar (802 results / 145 distinct messages: exact
// matches, <100ms, KB-sized dictionary).
import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// --- grammar -------------------------------------------------------------------

func TestParseContainsOperator(t *testing.T) {
	t.Parallel()
	n := parse(t, "message~=timeout")
	c := n.(*cmpNode)
	if c.field != "message" || c.op != OpContains || len(c.values) != 1 || c.values[0] != "timeout" {
		t.Fatalf("parsed %+v; want message ~= timeout", c)
	}
	// Quoted phrase (values may carry spaces).
	n = parse(t, "message~='connection timeout after 30s'")
	c = n.(*cmpNode)
	if c.values[0] != "connection timeout after 30s" {
		t.Fatalf("quoted phrase = %q", c.values[0])
	}
	// Composes with the standard grammar.
	n = parse(t, "status==failed;message~=timeout")
	if _, ok := n.(*andNode); !ok {
		t.Fatalf("composition parsed as %T; want andNode", n)
	}
}

func TestParseContainsErrors(t *testing.T) {
	t.Parallel()
	for _, bad := range []string{
		"message~=",       // no term
		"message~=a,b",    // OR-list of full-text terms (comma reads as OR)
		"message~=a;b~=c", // fine actually — replaced below
		"~foo",            // ~ without =
		"a~b",             // ~ not followed by =
		"message~=(a,b)",  // value list
	} {
		if bad == "message~=a;b~=c" {
			continue // two contains predicates AND-ed: valid (covered above)
		}
		if _, err := ParseFilter(bad); err == nil {
			t.Errorf("ParseFilter(%q) accepted a malformed filter", bad)
		}
	}
}

// --- the FTS term builder --------------------------------------------------------

func TestFtsMatchQuery(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"Connection timeout":  `"Connection"* "timeout"*`,
		"  extra   spaces  ":  `"extra"* "spaces"*`,
		`has "quotes" inside`: `"has"* "quotes"* "inside"*`,
		"":                    "",
		"   ":                 "",
		`"""`:                 "",
		"single":              `"single"*`,
	}
	for in, want := range cases {
		if got := ftsMatchQuery(in); got != want {
			t.Errorf("ftsMatchQuery(%q) = %q; want %q", in, got, want)
		}
	}
}

// --- the compile lanes -----------------------------------------------------------

func ftsResolver(dialect string) resolver {
	return func(name string) (fieldDef, bool) {
		d, ok := resultFields[name]
		if ok && d.kind == kFTS {
			d.dialect = dialect
		}
		return d, ok
	}
}

func TestCompileFtsDialectLanes(t *testing.T) {
	t.Parallel()
	ast := parse(t, "message~='conn timeout'")
	sqliteSQL, args, err := compileFilter(ast, ftsResolver("sqlite"))
	if err != nil {
		t.Fatalf("sqlite compile: %v", err)
	}
	if !strings.Contains(sqliteSQL, "messages_fts MATCH ?") ||
		!strings.Contains(sqliteSQL, "r.message_id IN (SELECT d.hash FROM messages d") {
		t.Fatalf("sqlite SQL = %s; want the FTS→hash→id join", sqliteSQL)
	}
	if len(args) != 1 || args[0].(string) != `"conn"* "timeout"*` {
		t.Fatalf("sqlite args = %v; want the prefix term", args)
	}
	pgSQL, pargs, err := compileFilter(ast, ftsResolver("postgres"))
	if err != nil {
		t.Fatalf("pg compile: %v", err)
	}
	if !strings.Contains(pgSQL, "ILIKE ? ESCAPE") || !strings.Contains(pgSQL, "d.hash = r.message_id") {
		t.Fatalf("pg SQL = %s; want the dictionary JOIN + ILIKE lane", pgSQL)
	}
	if len(pargs) != 1 || pargs[0].(string) != "%conn timeout%" {
		t.Fatalf("pg args = %v; want the substring term", pargs)
	}
	// The user's LIKE wildcards are literal on the PG lane.
	ast2 := parse(t, `trace~='50%'`)
	_, pargs2, err := compileFilter(ast2, ftsResolver("postgres"))
	if err != nil {
		t.Fatalf("pg compile 2: %v", err)
	}
	if got := pargs2[0].(string); got != `%50\%%` {
		t.Fatalf("pg wildcard escape = %q; want %%50\\%% (the term's %% escaped, the containment %% unescaped)", got)
	}
}

func TestCompileFtsRefusals(t *testing.T) {
	t.Parallel()
	for _, f := range []string{"message==x", "message!=x", "message=gt=x", "message=in=(a,b)"} {
		ast, err := ParseFilter(f)
		if err != nil {
			t.Fatalf("ParseFilter(%q): %v", f, err)
		}
		if _, _, cerr := compileFilter(ast, ftsResolver("sqlite")); cerr == nil {
			t.Errorf("compileFilter(%q) accepted a non-contains operator", f)
		}
	}
	// Ordering refuses with guidance.
	if _, _, aerr := parseOrder([]string{"message:asc"}, ftsResolver("sqlite"), "seq", "asc"); aerr == nil {
		t.Error("order=message accepted; want the full-text refusal")
	}
}

// --- end-to-end over a seeded dictionary -------------------------------------------

// ftsSeedService builds a migrated service with project p and run r.
func ftsSeedService(t *testing.T, project, run string) *Service {
	t.Helper()
	s := newReqTestService(t)
	ctx := context.Background()
	ex := func(q string, args ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed %s: %v", q, err)
		}
	}
	ex(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, project, project)
	ex(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, finished_at, verdict, cnt_failed, cnt_total)
		VALUES (?, ?, 'ref', 'finished', 100, 200, 'failed', 1, 1)`, run, project)
	return s
}

// ftsSeedResult seeds one failed result whose message/trace resolve
// through the dictionaries exactly like the writer does (hash-keyed,
// dual-write raw columns).
func ftsSeedResult(t *testing.T, s *Service, project, run, res, message, trace string, seq int) {
	t.Helper()
	ctx := context.Background()
	ex := func(q string, args ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed %s: %v", q, err)
		}
	}
	caseID := "c" + res
	ex(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1)`, caseID, project, "sk-"+caseID, caseID, caseID, run)
	var msgID, trID string
	if message != "" {
		msgID = db.MessageHash(message)
		ex(`INSERT INTO messages (hash, text) VALUES (?, ?) ON CONFLICT (hash) DO NOTHING`, msgID, message)
	}
	if trace != "" {
		trID = db.MessageHash(trace)
		ex(`INSERT INTO traces (hash, text) VALUES (?, ?) ON CONFLICT (hash) DO NOTHING`, trID, trace)
	}
	rid := int64(1000 + seq)
	ex(`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
		name, full_name, message, trace, message_id, trace_id, created_at)
		VALUES (?, ?, 'org_00000000000000000000000001', ?, ?, ?, 'f.json', ?, 'failed', ?, ?, ?, ?, ?, ?, ?)`,
		rid, res, run, project, caseID, seq, res, res, message, trace, msgID, trID, 100+seq)
}

func TestListResultsMessageTraceContains(t *testing.T) {
	t.Parallel()
	s := ftsSeedService(t, "fts", "run_1")
	ftsSeedResult(t, s, "fts", "run_1", "res_1", "Connection timeout after 30s", "TimeoutError at net.connect", 1)
	ftsSeedResult(t, s, "fts", "run_1", "res_2", "Connection timeout after 60s", "TimeoutError at net.read", 2)
	ftsSeedResult(t, s, "fts", "run_1", "res_3", "assertion failed: expected 4", "AssertionError at shop.ts", 3)
	ftsSeedResult(t, s, "fts", "run_1", "res_4", "", "", 4)

	list := func(filter string) []string {
		t.Helper()
		page, aerr := s.ListResults(context.Background(), "org_00000000000000000000000001", "fts", "run_1",
			ListOpts{Filter: filter, Limit: 100})
		if aerr != nil {
			t.Fatalf("ListResults(%q): %d %s", filter, aerr.Status, aerr.Message)
		}
		ids := make([]string, 0, len(page.Items))
		for _, it := range page.Items {
			ids = append(ids, it.ID)
		}
		return ids
	}
	// Word-prefix contains: both timeout texts, none of the others.
	if got := list("message~='conn timeout'"); len(got) != 2 || got[0] != "res_1" || got[1] != "res_2" {
		t.Fatalf("message~='conn timeout' = %v; want [res_1 res_2]", got)
	}
	if got := list("message~=assertion"); len(got) != 1 || got[0] != "res_3" {
		t.Fatalf("message~=assertion = %v; want [res_3]", got)
	}
	if got := list("trace~=net.read"); len(got) != 1 || got[0] != "res_2" {
		t.Fatalf("trace~=net.read = %v; want [res_2]", got)
	}
	// ANDed terms narrow; an empty term matches nothing honestly.
	if got := list("message~=timeout;message~=60s"); len(got) != 1 || got[0] != "res_2" {
		t.Fatalf("ANDed terms = %v; want [res_2]", got)
	}
	if got := list(`message~='"'`); len(got) != 0 { // quote-only term: honest empty, never a 500
		t.Fatalf("quote-only term = %v; want empty", got)
	}
	if got := list("message~=''"); len(got) != 0 {
		t.Fatalf("empty term = %v; want the honest empty", got)
	}
	// Total reflects the match; the count endpoint agrees.
	page, aerr := s.ListResults(context.Background(), "org_00000000000000000000000001", "fts", "run_1",
		ListOpts{Filter: "message~=timeout", Limit: 1})
	if aerr != nil {
		t.Fatalf("page: %d %s", aerr.Status, aerr.Message)
	}
	if page.Total != 2 || len(page.Items) != 1 {
		t.Fatalf("total = %d over %d items; want 2 over 1 (paged)", page.Total, len(page.Items))
	}
	n, cerr := s.ResultCount(context.Background(), "org_00000000000000000000000001", "fts", "run_1",
		ListOpts{Filter: "message~=timeout"})
	if cerr != nil || n != 2 {
		t.Fatalf("ResultCount = %d (err %v); want 2", n, cerr)
	}
	// Unsupported operator → 400 with guidance (spec: refuse loudly).
	if _, aerr := s.ListResults(context.Background(), "org_00000000000000000000000001", "fts", "run_1",
		ListOpts{Filter: "message==timeout"}); aerr == nil || aerr.Status != 400 || !strings.Contains(aerr.Message, "~=") {
		t.Fatalf("message== got %v; want 400 naming ~=", aerr)
	}
}

// The tree surface composes the same predicate (resultsWhere is the
// shared WHERE seam) — one probe proves the dimension reaches it.
func TestTreeFilterMessageContains(t *testing.T) {
	t.Parallel()
	s := ftsSeedService(t, "ftt", "run_t")
	ftsSeedResult(t, s, "ftt", "run_t", "res_1", "Connection timeout", "trace", 1)
	ftsSeedResult(t, s, "ftt", "run_t", "res_2", "assertion failed", "trace", 2)
	tree, aerr := s.ResultsTree(context.Background(), "org_00000000000000000000000001", "ftt", "run_t",
		TreeOpts{GroupBy: "file", Filter: "message~=timeout"})
	if aerr != nil {
		t.Fatalf("tree: %d %s", aerr.Status, aerr.Message)
	}
	var total int64
	for _, n := range tree.Children {
		total += n.Counters.Total
	}
	if total != 1 || tree.Results != 1 {
		t.Fatalf("tree over the message filter: children total %d, results %d; want 1/1", total, tree.Results)
	}
}

// --- the owner-shape evidence bar ----------------------------------------------------

// TestMessageSearchOwnerShapeEvidence: 802 failed results over 145
// distinct messages (the specimen's measured ratio) — the dispatch's
// bar: exact matches in <100ms, dictionary measured in KBs.
func TestMessageSearchOwnerShapeEvidence(t *testing.T) {
	t.Parallel()
	const (
		results  = 802
		distinct = 145
	)
	s := ftsSeedService(t, "shape", "run_big")
	msgs := make([]string, distinct)
	for i := range msgs {
		// Real-shaped failure texts: an exception class + a per-text
		// detail; every 7th carries the probe term as a standalone word.
		term := ""
		if i%7 == 0 {
			term = "TimeoutError"
		}
		msgs[i] = fmt.Sprintf("%sassertion failed: expected %d got %d at step %d", term, i, i+2, i%13)
	}
	var wantIDs []string
	for i := 0; i < results; i++ {
		m := msgs[i%distinct]
		id := fmt.Sprintf("res_%03d", i)
		ftsSeedResult(t, s, "shape", "run_big", id, m, m+" trace tail", i)
		if i%distinct%7 == 0 {
			wantIDs = append(wantIDs, id)
		}
	}
	org := "org_00000000000000000000000001"
	if got := len(wantIDs); got == 0 || got >= results {
		t.Fatalf("test shape broken: %d expected matches", got)
	}

	// EXACTNESS first: the FTS listing must equal the independently
	// computed expectation, byte for byte, id for id.
	page, aerr := s.ListResults(context.Background(), org, "shape", "run_big",
		ListOpts{Filter: "message~=TimeoutError", Limit: 1000, Order: []string{"seq:asc"}})
	if aerr != nil {
		t.Fatalf("listing: %d %s", aerr.Status, aerr.Message)
	}
	if page.Total != int64(len(wantIDs)) {
		t.Fatalf("total = %d; want the exactly matching %d", page.Total, len(wantIDs))
	}
	gotIDs := make([]string, 0, len(page.Items))
	for _, it := range page.Items {
		gotIDs = append(gotIDs, it.ID)
	}
	if strings.Join(gotIDs, ",") != strings.Join(wantIDs, ",") {
		t.Fatalf("mismatch: got %d ids, want %d (first diff at %q)",
			len(gotIDs), len(wantIDs), firstDiff(gotIDs, wantIDs))
	}

	// LATENCY: best-of-5 under 100ms (the dispatch's bar).
	best := time.Duration(1 << 62)
	for i := 0; i < 5; i++ {
		start := time.Now()
		if _, aerr := s.ListResults(context.Background(), org, "shape", "run_big",
			ListOpts{Filter: "message~=TimeoutError", Limit: 1000}); aerr != nil {
			t.Fatalf("timed listing: %d %s", aerr.Status, aerr.Message)
		}
		if el := time.Since(start); el < best {
			best = el
		}
	}
	t.Logf("owner-shape evidence: %d results / %d distinct messages, %d exact matches in %s (best of 5; bar <100ms)",
		results, distinct, len(wantIDs), best.Round(time.Microsecond))
	if best >= 100*time.Millisecond {
		t.Fatalf("message search took %s (best of 5); the bar is <100ms", best)
	}

	// SIZE: the dictionary + FTS index measure in KBs (dbstat), against
	// the raw duplication they replace.
	kib := func(table string) float64 {
		var kb float64
		if err := s.db.Read.QueryRowContext(context.Background(),
			`SELECT COALESCE(sum(pgsize),0)/1024.0 FROM dbstat WHERE name = ?`, table).Scan(&kb); err != nil {
			t.Fatalf("dbstat %s: %v", table, err)
		}
		return kb
	}
	dictKiB, ftsKiB := kib("messages"), kib("messages_fts_data")
	var rawBytes int64
	if err := s.db.Read.QueryRowContext(context.Background(),
		`SELECT COALESCE(sum(length(message)),0) FROM test_results`).Scan(&rawBytes); err != nil {
		t.Fatal(err)
	}
	var dictRows int64
	if err := s.db.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM messages`).Scan(&dictRows); err != nil || dictRows != distinct {
		t.Fatalf("dictionary rows = %d (err %v); want %d", dictRows, err, distinct)
	}
	t.Logf("dictionary %.1f KiB + FTS %.1f KiB at %d rows vs %.1f KiB of raw per-result text",
		dictKiB, ftsKiB, dictRows, float64(rawBytes)/1024)
	if dictKiB > 256 || ftsKiB > 512 {
		t.Fatalf("the dictionary plane grew past KBs: dict %.1f KiB, fts %.1f KiB", dictKiB, ftsKiB)
	}
}

func firstDiff(a, b []string) string {
	for i := range a {
		if i >= len(b) || a[i] != b[i] {
			return a[i]
		}
	}
	return ""
}
