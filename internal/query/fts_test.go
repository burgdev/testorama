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
	"os"
	"runtime"
	"strconv"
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

// ftsLatencyBar is the dispatch's bar for the exact-match search over the
// owner-shape specimen: under 100 ms, best of five.
const ftsLatencyBar = 100 * time.Millisecond

// ftsQuietBusy is the QUIET LINE of the latency leg: the box's CPU busy
// percent over one window (cpuBusy) at or under which the box is quiet and
// a reading is the search's own. MEASURED on this box (20 cores): the
// search 1.1 to 1.5 ms quiet without the race detector, 57 to 73 ms quiet
// under -race in the lane's runs and 70 to 81 ms in the fix round's three
// (the detector's fiftyfold), 3.9 to 6.6 ms under ten hogs without -race,
// 9 to 28 ms alone under the saturated rig without -race, 5.8 to 35.3 ms
// over the forty iterations of task 3.8's after run under it; and the
// before run of the saturated gate (2026-11-28, one hog per core) red at
// 229 ms under -race in the parallel sweep, 143.8 ms under -race alone on
// HEAD: the figure was the box's and the detector's. The line is the
// startup budget's (cmd/testorama-srv/startup_test.go): half the CPUs
// busy. Above it the leg skips naming its readings (law L4); the bar
// asserts wherever the box is quiet.
//
// THE MARGIN AT THE LINE, UNDER -RACE (the fix round's ask, measured on a
// quiet box at a load under 1.3): the bar passes at 70 to 81 ms over three
// runs (the review read 52 to 67 ms): 1.2 to 1.4x inside it, the detector's
// reading and not the product's latency (1.1 to 1.5 ms plain). THE READING
// UNDER -RACE WITH THREE HOGS (scripts/stress-run.sh 3: 15 percent of the
// 20 cores, its report line cpu-busy=30% over the whole run, the build
// included): 21 to 28 percent before the reads and 22 to 25 after, UNDER
// the line, so the leg asserts there; and the search read 142 to 177 ms,
// red 5 of 5 (the rig's own 143.8 ms is the same search under the same
// detector). The reading's behaviour under -race: 1 to 6 percent on the
// quiet box (the detector's own work is not in the window: the test
// goroutine sleeps through it; one reading of 15 percent right after the
// reads, the collector's), six to thirteen points above the hogs' own 15
// with three hogs (the seeding's collector under the detector, this
// binary's work), 95 to 99 under the rig (the lane's rig logs: 40 of 40
// skips; the fix round's hogs started mid-test read 95). THE LINE STAYS
// AT 50: it separates a three-hog box (asserts) from the rig (skips), as
// the ask requires. WHAT THE MEASUREMENT NAMES: under -race a box with
// about two to nine busy cores is under the line, asserts, and cannot
// meet the bar, so the leg's protection under the detector is the BAR's
// margin, not the line: a line under 21 would make the three-hog box skip
// (against the ask) and would sit near a small runner's own reading (one
// core of four is 25 percent). RULED (openspec fix-load-class-reds, design
// 5; the advice's Q15, 2026-11-29): the 100 ms bar is a PRODUCT claim,
// asserted in the build that measures the product, the non-race build
// (Tier 1), behind this quiet line as before. Under the detector the leg
// reads the build's identity from the `//go:build race` pair
// (fts_race_test.go and fts_norace_test.go, one constant,
// ftsLatencyBarAsserted), logs its five reads with the build's name and
// skips naming the reading and the reason; it never asserts the bar
// there, because a bar widened for the detector would be an arbitrary
// number, and the detector's reading under the line (70 to 93 ms above)
// is the detector's, not the product's latency. THE KNOWN COST, recorded:
// under the detector the leg is blind to a breach (a planted slow search
// skips there instead of reddening); the build that gates the latency is
// Tier 1, where every lane runs daily and where the mutant is proven. WHAT
// WOULD CHANGE THE RULING: a non-race QUIET reading above about 50 ms,
// half the bar, makes the margin the product's problem: the reading is
// routed to the search's owner with its evidence and a product fix is
// owed, and no bar is widened for it. The race-build bars already in the
// tree (importfmt's perf smoke, the srv startup budget, the soaks) are
// ledgered, not swept: the law binds bars added or widened from that
// change on.
const ftsQuietBusy = 50.0

// boxLoad is the kernel's own account of the box, information only.
type boxLoad struct {
	perCore  float64
	runnable int
	cores    int
	ok       bool
}

// readBoxLoad reads /proc/loadavg (audited: a kernel pseudo-file; no test
// input reaches the path): the one-minute load average over the core count
// (the figure the rig's report line prints at both ends of a run) and the
// runnable count at the instant, INFORMATION beside the busy reading in the
// log and skip lines (never the decision: a load average per core counts
// the test's own build against a small runner, and lags a rig by a
// minute). ok is false where there is no /proc.
func readBoxLoad() boxLoad {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return boxLoad{}
	}
	fields := strings.Fields(string(raw))
	if len(fields) < 4 {
		return boxLoad{}
	}
	load, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return boxLoad{}
	}
	running, _, _ := strings.Cut(fields[3], "/")
	runnable, err := strconv.Atoi(running)
	if err != nil {
		return boxLoad{}
	}
	return boxLoad{perCore: load / float64(runtime.NumCPU()), runnable: runnable, cores: runtime.NumCPU(), ok: true}
}

// String renders the kernel's figures for the log and the skip line.
func (b boxLoad) String() string {
	if !b.ok {
		return "no /proc"
	}
	return fmt.Sprintf("load %.2f per core, %d of %d runnable", b.perCore, b.runnable, b.cores)
}

// quietWindow is the window cpuBusy measures: long enough to average a
// scheduling period many times over, short enough to cost a fifth of a
// second per test run.
const quietWindow = 200 * time.Millisecond

// cpuBusy reads the box's CPU busy percent over quietWindow from
// /proc/stat's first line (user nice system idle iowait irq softirq steal:
// everything but idle and iowait is busy), the figure the rig's report line
// prints for a whole run (stress-run.sh's cpu-busy) taken here for the
// instant before the leg. It reads the BOX and nothing else: every CPU's
// time, so a two-core runner's own finished build and idle container do
// not count against it, and a rig's twenty hogs read 99. ok is false where
// there is no /proc/stat.
func cpuBusy() (percent float64, ok bool) {
	read := func() (busy, total float64, ok bool) {
		raw, err := os.ReadFile("/proc/stat")
		if err != nil {
			return 0, 0, false
		}
		line, _, _ := strings.Cut(string(raw), "\n")
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[0] != "cpu" {
			return 0, 0, false
		}
		var vals []float64
		for _, f := range fields[1:] {
			v, verr := strconv.ParseFloat(f, 64)
			if verr != nil {
				return 0, 0, false
			}
			vals = append(vals, v)
		}
		sum := 0.0
		for _, v := range vals {
			sum += v
		}
		return sum - vals[3] - vals[4], sum, true
	}
	b0, t0, ok0 := read()
	if !ok0 {
		return 0, false
	}
	time.Sleep(quietWindow)
	b1, t1, ok1 := read()
	if !ok1 || t1 <= t0 {
		return 0, false
	}
	return 100 * (b1 - b0) / (t1 - t0), true
}

// busyText renders the busy reading for the log line.
func busyText(percent float64, ok bool) string {
	if !ok {
		return "CPUs: no /proc/stat"
	}
	return fmt.Sprintf("CPUs %.0f%% busy over %s", percent, quietWindow)
}

// TestMessageSearchOwnerShapeEvidence: 802 failed results over 145
// distinct messages (the specimen's measured ratio) — the dispatch's
// bar: exact matches in <100ms, dictionary measured in KBs. The exactness
// and the size are facts of the engine and assert everywhere; the latency
// is a time oracle and takes the scale family's shape (openspec
// add-test-strategy, task 3.8; design 7.5 and 17.3 (c), ruling R6): its
// quiet precondition read before the leg, a skip under load that names
// its reading, the bar asserted on a quiet box. The bar is a PRODUCT
// claim, so it asserts in the build that measures the product only, the
// non-race build (ftsLatencyBarAsserted, the race pair; ftsQuietBusy's
// comment carries the ruling): under the detector the leg records its
// reading and skips, never asserting and never passing on it silently.
// SERIAL, by construction:
// a latency read beside the package's parallel siblings is a read of
// their load as much as of the search (the compare memory bound's
// precedent, 5.3); its half second is not worth a race with the clock.
func TestMessageSearchOwnerShapeEvidence(t *testing.T) {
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

	// LATENCY: best-of-5 under 100ms (the dispatch's bar), measured
	// wherever the box is, asserted only where it is quiet. THE BOX IS READ
	// JUST BEFORE THE FIVE READS AND AGAIN AFTER THEM (the fix round's
	// finding: the reading at the top of the test was 12 to 19 s stale
	// under -race by the time the reads ran, so a rig starting mid-test
	// gave a false red on a "quiet" reading). A reading on EITHER side of
	// the leg over the line skips naming both (law L4).
	busyBefore, okBefore := cpuBusy()
	hostBefore := readBoxLoad()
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
	busyAfter, okAfter := cpuBusy()
	hostAfter := readBoxLoad()
	build := "non-race build, the one that measures the product"
	if !ftsLatencyBarAsserted {
		build = "race build, the detector's reading"
	}
	t.Logf("owner-shape evidence (%s): %d results / %d distinct messages, %d exact matches in %s (best of 5; bar <%s); host before the reads: %s, %s; after them: %s, %s",
		build, results, distinct, len(wantIDs), best.Round(time.Microsecond), ftsLatencyBar,
		busyText(busyBefore, okBefore), hostBefore, busyText(busyAfter, okAfter), hostAfter)
	t.Run("the latency bar on a quiet box", func(t *testing.T) {
		if !ftsLatencyBarAsserted {
			t.Skipf("race build: the search read %s (best of 5) against the bar of <%s, recorded and NOT asserted; the bar is a product claim and this build measures the race detector's overhead, not the product (the detector's fiftyfold on this search, ftsQuietBusy's comment); the box %s before the reads and %s after; the bar asserts in the non-race build, Tier 1",
				best.Round(time.Microsecond), ftsLatencyBar, busyText(busyBefore, okBefore), busyText(busyAfter, okAfter))
		}
		if (okBefore && busyBefore > ftsQuietBusy) || (okAfter && busyAfter > ftsQuietBusy) {
			t.Skipf("under load, not measurable here: the box's CPUs read %.0f%% busy over %s before the five reads and %.0f%% after them (the quiet line is %.0f%%), the kernel %s before and %s after; the search read %s (best of 5) against the bar of <%s; the bar was not asserted",
				busyBefore, quietWindow, busyAfter, ftsQuietBusy, hostBefore, hostAfter, best.Round(time.Microsecond), ftsLatencyBar)
		}
		if best >= ftsLatencyBar {
			t.Fatalf("message search took %s (best of 5); the bar is <%s", best, ftsLatencyBar)
		}
	})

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
