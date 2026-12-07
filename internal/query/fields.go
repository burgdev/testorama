// Field vocabularies and type coercion rules (spec 04 "RSQL/FIQL grammar"
// built-in field lists). Any testRun field not in the built-in map is
// addressed as a testRun property key verbatim (dotted keys included).
package query

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// fieldKind drives literal coercion and SQL shape.
type fieldKind int

const (
	kString fieldKind = iota
	kNumber           // numeric column; literals must parse as numbers
	kDateMs           // unix-ms column; date literals expand to day bounds
	kBool             // 0/1 column; true/false/1/0 literals
	kVocab            // string column with a closed vocabulary
	kProp             // testRun property (string storage; numeric/date discovery per literal)
	kPropNum
	// kSet (add-case-collaboration slice 3.2): set-membership over a
	// related row set (case members) — == / != / =in= / =out= compile to
	// EXISTS / NOT EXISTS subqueries. `sub` carries the EXISTS template
	// whose %s slot takes the value predicate (= ? / IN (…)).
	kSet
	// kSub: substring search over a related text set (comment bodies) —
	// == is CONTAINS (escaped LIKE, case-insensitive), != is
	// does-not-contain. `sub` carries the EXISTS template with a %s slot
	// for the LIKE predicate; single value only.
	kSub
	// kMilestone (add-analytics-foundations): milestone identity match —
	// == compares against the assigned milestone's NAME or any ALIAS,
	// with the @current/@previous relative tokens resolved by the service
	// resolver into concrete ids (def.tokens). != is the honest complement
	// (an unassigned run matches "not X").
	kMilestone
	// kPropTyped: a run property whose CONFIRMED type (property_keys)
	// drives comparison semantics — numeric CASTs for int/float, equality
	// only for commit, exact-string for semver base keys (ordering belongs
	// to the derived groups), date/enum/text string ops. Derived keys
	// (parent.group) compare over testrun_derived rows (num_value for the
	// numeric projection). Without a registry row the property falls back
	// to kProp (literal-driven) — today's behavior, byte-for-byte.
	kPropTyped
	// kIsNull: a NULL-ness boolean (`milestone.isnull`) — ==true compiles
	// to `expr IS NULL`, ==false to `expr IS NOT NULL`; portable across
	// dialects (a bare boolean = 1 comparison is not).
	kIsNull
	// kFTS (add-message-search): full-text contains over a content-
	// addressed text dictionary — `message~=<term>` resolves FTS matches
	// to dictionary hashes and joins results through the id column.
	// dict names the dictionary table (messages | traces; the FTS twin is
	// <dict>_fts on SQLite), idCol the results-side hash column;
	// dialect picks the engine lane (FTS5 MATCH on SQLite, dictionary
	// JOIN + ILIKE on Postgres). ~= only, one term, never orderable.
	kFTS
	// kText (add-ui-page-anatomy, task 2.B): a plain column's contains
	// arm: `title~=card` compiles to `defects.title LIKE ? ESCAPE
	// '\'`, the SAME predicate the defects search's ?q= applies per
	// dialect (case-insensitive on SQLite, case-sensitive on Postgres;
	// never ILIKE, which would diverge from ?q=). The term's own % and _
	// are literal under the filter (escaped), where ?q= reads them as
	// wildcards. ~= only, one term, never orderable.
	kText
	// kLabelSet (fix-label-leaf-expansion): membership of a CHARTABLE label
	// kind (def.prop carries the kind) over the run's latest, non-hidden
	// results' labels — the grouping CTE's membership. ==/=in= are `l.id IN (a
	// row-independent, scope-bound subquery)`, the valued part fenced as
	// NOT (l.id NOT IN (...)) (compileLabelSetCmp); !=/=out= the complement,
	// the empty literal the no-value union; ordering, ~= and =isnull= refuse.
	// Never orderable.
	kLabelSet
)

var statusVocab = []string{"passed", "failed", "broken", "skipped", "unknown"}
var lifecycleVocab = []string{"live", "finished", "closed"}
var keyKindVocab = []string{"testcase-id", "history-id", "full-name-hash"}

// defectStateVocab + defectCategoryVocab (fix-defects-surfaces): the
// defects table's own CHECK vocabularies — the defects list filter's
// closed sets (mirrors the schema law in 00002_ops_auth_plugins.sql).
var defectStateVocab = []string{"new", "known", "fixed", "verified", "invalid"}
var defectCategoryVocab = []string{"product", "test", "env", "known"}

// milestoneStatusVocab (add-analytics-foundations).
var milestoneStatusVocab = []string{"open", "released", "archived"}

// Milestone filter tokens: @current = the project's newest OPEN
// milestone, @previous = the one before it (resolved per-request by the
// service resolver; a project without enough open milestones resolves
// the token to "" — a filter on it then matches nothing, the honest
// answer for "previous" when only one exists).
const (
	MilestoneTokenCurrent  = "@current"
	MilestoneTokenPrevious = "@previous"
)

// verdictVocab is the PRESENTED testRun verdict vocabulary
// (add-run-verdict-known-fails; no-results added by fix-honest-verdicts).
// Result statuses keep statusVocab — a single result is never
// "unstable"; only a testRun's derived outcome is.
var verdictVocab = []string{"passed", "failed", "unstable", "no-results"}

// presentedVerdictSQL mirrors model.PresentedVerdict over the stored
// coarse verdict + fail counters (the testruns.verdict CHECK keeps the
// coarse five-value set; unstable and no-results are derived, never
// stored). Pure function of the finish-time snapshot — history never
// rewrites. The cnt_total=0 branch sits AFTER the coarse failed/broken
// branches so gate-downgraded and drift-guard rows (coarse failed, zero
// counters) keep presenting failed; an empty finished run (coarse
// skipped, total 0 — audit C1, fix-honest-verdicts) presents
// no-results, never passed.
const presentedVerdictSQL = `CASE
	WHEN l.verdict IS NULL OR l.verdict = '' THEN ''
	WHEN l.verdict IN ('failed','broken') AND l.cnt_new_fails > 0 THEN 'failed'
	WHEN l.verdict IN ('failed','broken') AND l.cnt_known_fails > 0 THEN 'unstable'
	WHEN l.verdict IN ('failed','broken') THEN 'failed'
	WHEN l.cnt_total = 0 THEN 'no-results'
	ELSE 'passed'
END`

// verdictOrderSQL is order=verdict's sort key: verdict SEVERITY, not the
// presented string — the vocabulary does not sort alphabetically by
// meaning (accidental string order is failed < passed < unstable). It
// maps the same branches as presentedVerdictSQL to a rank: passed = 0 <
// no-results = 1 < unstable = 2 < failed = 3 (asc = healthiest first,
// desc = worst first). no-results sits between passed and unstable: a
// run that uploaded nothing carries no failure signal, but it is not a
// healthy pass either (fix-honest-verdicts). NULL = live run without a
// verdict yet, placed by the NULLS FIRST/LAST rule of the direction
// like every nullable order column. Integer-valued: the keyset cursor
// reads and compares it numerically.
const verdictOrderSQL = `CASE
	WHEN l.verdict IS NULL OR l.verdict = '' THEN NULL
	WHEN l.verdict IN ('failed','broken') AND l.cnt_new_fails > 0 THEN 3
	WHEN l.verdict IN ('failed','broken') AND l.cnt_known_fails > 0 THEN 2
	WHEN l.verdict IN ('failed','broken') THEN 3
	WHEN l.cnt_total = 0 THEN 1
	ELSE 0
END`

// fieldDef resolves one filterable/orderable field to a SQL expression.
type fieldDef struct {
	expr  string    // SQL expression (no parameters except kProp)
	kind  fieldKind // coercion kind
	prop  string    // property key for kProp/kPropNum
	vocab []string  // sub is the kSet/kSub EXISTS template (fields.go/compile.go seam):
	// one %s placeholder for the value predicate. Empty for column kinds.
	sub string
	// orderExpr overrides expr for ORDER BY and the keyset cursor when
	// the filter projection and the sort key differ (verdict filters on
	// the presented string but sorts by severity rank). Empty = use expr.
	orderExpr string
	// orderNumeric marks an orderExpr that yields integers/floats so
	// cursor values coerce as numbers (see coerceCursorVal).
	orderNumeric bool
	nullable     bool
	label        string // display label for /query/suggest
	// tokens carries the service-resolved @current/@previous milestone
	// ids for kMilestone (per-request; nil = no tokens seen yet).
	tokens map[string]string
	// propType is the CONFIRMED type driving a kPropTyped comparison
	// (model.PropType values; only confirmed registry rows register).
	propType string
	// derived marks a kPropTyped field whose values live in
	// testrun_derived rows (parent.group) instead of testrun_properties.
	derived bool
	// scope carries the request's project ids for kLabelSet (the
	// row-independent probe's bound: fix-label-leaf-expansion S1/S2).
	scope []string
	// kFTS (add-message-search): the dictionary table (messages |
	// traces), the results-side hash column, and the engine lane — the
	// service resolver stamps dialect on the def copy it returns.
	dict    string
	idCol   string
	dialect string
}

// TestRun built-in fields (spec 04). Unknown keys fall back to properties.
var testRunFields = map[string]fieldDef{
	"group":         {expr: "l.project_id", kind: kString, label: "project (group)"},
	"external_ref":  {expr: "l.external_ref", kind: kString, nullable: true},
	"build_name":    {prop: "build.name", kind: kProp, label: "build.name property"},
	"build_order":   {prop: "build.order", kind: kPropNum, label: "build.order property"},
	"lifecycle":     {expr: "l.lifecycle", kind: kVocab, vocab: lifecycleVocab},
	"verdict":       {expr: presentedVerdictSQL, kind: kVocab, vocab: verdictVocab, nullable: true, orderExpr: verdictOrderSQL, orderNumeric: true, label: "failed | unstable | passed | no-results (defect-aware; order sorts by severity)"},
	"start":         {expr: "l.started_at", kind: kDateMs, nullable: true, label: "first result start"},
	"finished":      {expr: "l.finished_at", kind: kDateMs, nullable: true},
	"created":       {expr: "l.created_at", kind: kDateMs, label: "testRun creation time"},
	"passed":        {expr: "l.cnt_passed", kind: kNumber},
	"failed":        {expr: "l.cnt_failed", kind: kNumber},
	"broken":        {expr: "l.cnt_broken", kind: kNumber},
	"skipped":       {expr: "l.cnt_skipped", kind: kNumber},
	"unknown":       {expr: "l.cnt_unknown", kind: kNumber},
	"total":         {expr: "l.cnt_total", kind: kNumber},
	"flaky":         {expr: "l.cnt_flaky", kind: kNumber, label: "flaky case count"},
	"known_fails":   {expr: "l.cnt_known_fails", kind: kNumber, label: "fails linked to open defects at finish (snapshot)"},
	"new_fails":     {expr: "l.cnt_new_fails", kind: kNumber, label: "fails with no open-defect link at finish (snapshot)"},
	"success_ratio": {expr: "(CASE WHEN l.cnt_total > 0 THEN CAST(l.cnt_passed AS DOUBLE PRECISION) / l.cnt_total ELSE NULL END)", kind: kNumber, nullable: true},
	"id":            {expr: "l.id", kind: kString},
	// Milestone fields (add-analytics-foundations). `milestone` matches
	// name | alias | @current | @previous; `milestone.status` filters
	// through the assignment; `milestone.isnull` is the first-class
	// unassigned filter (unassigned runs are never an error).
	"milestone":        {kind: kMilestone, label: "milestone name | alias | @current | @previous (=isnull=true = unassigned)"},
	"milestone.status": {kind: kSet, vocab: milestoneStatusVocab, label: "assigned milestone's status (open|released|archived)", sub: `EXISTS (SELECT 1 FROM milestones m WHERE m.id = l.milestone_id AND m.status %s)`},
	"milestone.isnull": {expr: "l.milestone_id", kind: kIsNull, label: "true = unassigned (first-class)"},
}

// Result fields; `testRun.<field>` resolves against the testRun registry.
var resultFields = map[string]fieldDef{
	"status":     {expr: "r.status", kind: kVocab, vocab: statusVocab},
	"name":       {expr: "r.name", kind: kString},
	"full_name":  {expr: "r.full_name", kind: kString},
	"duration":   {expr: "r.duration_ms", kind: kNumber},
	"start":      {expr: "r.start_ms", kind: kDateMs},
	"stop":       {expr: "r.stop_ms", kind: kDateMs},
	"created":    {expr: "r.created_at", kind: kDateMs},
	"seq":        {expr: "r.seq", kind: kNumber},
	"filename":   {expr: "r.filename", kind: kString},
	"stable_key": {expr: "r.stable_key", kind: kString},
	"case_id":    {expr: "r.case_id", kind: kString},
	"latest":     {expr: "r.is_latest", kind: kBool},
	"flaky":      {expr: "r.flaky", kind: kBool},
	"flaky_hint": {expr: "r.flaky_hint", kind: kBool},
	"retry":      {expr: "(CASE WHEN r.retry_of != '' THEN 1 ELSE 0 END)", kind: kBool},
	"id":         {expr: "r.id", kind: kString},
	// Full-text contains over the failure-text dictionaries
	// (add-message-search): `message~=<term>` / `trace~=<term>` resolve
	// matches to dictionary hashes (FTS5 word-prefix on SQLite, ILIKE
	// substring on Postgres — the dialect is stamped by the service
	// resolver) and join results through the id columns. ADDITIVE: the
	// structured fields above are unchanged. The proposal's surface
	// law: message is the report/search-box dimension; trace belongs to
	// the defect detail's filter (too long for suggestion lists) — the
	// grammar carries both, the UI surfaces decide.
	"message": {kind: kFTS, dict: "messages", idCol: "message_id",
		label: "message contains (full-text: word-prefix terms, all must match)"},
	"trace": {kind: kFTS, dict: "traces", idCol: "trace_id",
		label: "traceback contains (full-text: word-prefix terms, all must match)"},
}

// Case fields. Computed columns use correlated subqueries; p50/p95 are
// Go-side only (filtering on them is rejected with guidance — they need
// full duration sets that SQL paging cannot bound).
var caseFields = map[string]fieldDef{
	"name":       {expr: "c.name", kind: kString},
	"full_name":  {expr: "c.full_name", kind: kString},
	"stable_key": {expr: "c.stable_key", kind: kString},
	"key_kind":   {expr: "c.key_kind", kind: kVocab, vocab: keyKindVocab},
	"first_seen": {expr: "c.first_seen_at", kind: kDateMs},
	// add-case-layer: case stats read the maintained case_aggregates columns.
	// The COALESCE fallbacks are CONSTANTS ('' / 0), not live computation:
	// cases that predate the aggregate layer (or lost their row) read as
	// empty/zero until `testorama reconcile --repair` backfills real values
	// — the one-shot upgrade step (see internal/case doc). For maintained
	// rows the semantics are byte-identical to the former per-request
	// expressions.
	"current_status": {expr: "COALESCE((SELECT a.current_status FROM case_aggregates a WHERE a.case_id = c.id), '')", kind: kVocab, vocab: statusVocab, nullable: true},
	"last_seen":      {expr: "COALESCE((SELECT a.last_seen FROM case_aggregates a WHERE a.case_id = c.id), 0)", kind: kDateMs, nullable: true},
	"runs":           {expr: "COALESCE((SELECT a.runs FROM case_aggregates a WHERE a.case_id = c.id), 0)", kind: kNumber},
	"flaky":          {expr: "(CASE WHEN COALESCE((SELECT a.flaky_ever FROM case_aggregates a WHERE a.case_id = c.id), 0) > 0 THEN 1 ELSE 0 END)", kind: kBool},
	"muted":          {expr: "(CASE WHEN EXISTS(SELECT 1 FROM mutes mu WHERE mu.case_id = c.id AND (mu.until IS NULL OR mu.until > (SELECT now FROM n))) THEN 1 ELSE 0 END)", kind: kBool},
	"id":             {expr: "c.id", kind: kString},
	// Collaboration filters (add-case-collaboration slice 3.2): member
	// set membership + comment-body substring. The owner/member/reviewer/
	// watcher predicates are EXISTS shapes: `owner==<userId>` (and
	// =in=/=out=) select cases carrying that member; `!=` / `=out=` are
	// the honest complement (an owner-less case IS "not owned by x").
	// `comment==<term>` is CONTAINS over live (non-deleted) comment
	// bodies, case-insensitive, LIKE wildcards escaped — a search term,
	// never an exact-body match.
	"owner":    {kind: kSet, label: "owner member (user id)", sub: `EXISTS (SELECT 1 FROM case_members cm WHERE cm.case_id = c.id AND cm.role = 'owner' AND cm.user_id %s)`},
	"reviewer": {kind: kSet, label: "reviewer member (user id)", sub: `EXISTS (SELECT 1 FROM case_members cm WHERE cm.case_id = c.id AND cm.role = 'reviewer' AND cm.user_id %s)`},
	"watcher":  {kind: kSet, label: "watcher member (user id)", sub: `EXISTS (SELECT 1 FROM case_members cm WHERE cm.case_id = c.id AND cm.role = 'watcher' AND cm.user_id %s)`},
	"member":   {kind: kSet, label: "any member, any role (user id)", sub: `EXISTS (SELECT 1 FROM case_members cm WHERE cm.case_id = c.id AND cm.user_id %s)`},
	"comment":  {kind: kSub, label: "comment body contains (case-insensitive)", sub: `EXISTS (SELECT 1 FROM case_comments cc WHERE cc.case_id = c.id AND cc.deleted_at IS NULL AND lower(cc.body) %s ESCAPE '\')`},
	// Milestone inheritance through the testrun join (add-analytics-
	// foundations): a case matches milestone==X when ANY of its results'
	// runs are assigned to X (name or alias — two %s slots, both take the
	// same value predicate).
	"milestone": {kind: kSet, label: "milestone (name | alias) of any run carrying this case", sub: `EXISTS (SELECT 1 FROM test_results r JOIN testruns l ON l.id = r.testrun_id JOIN milestones m ON m.id = l.milestone_id WHERE r.case_id = c.id AND (m.name %s OR EXISTS (SELECT 1 FROM milestone_aliases ma WHERE ma.milestone_id = m.id AND ma.name %s)))`},
}

// resolveTestRun returns the def for a testRun-context field: built-in first,
// then property fallback (any key addressable, spec 04). Internal
// `_`-prefixed keys (e.g. _heartbeat_at) are hidden — same posture as
// properties/suggest, and unknown-field 400s follow.
func resolveTestRun(name string) (fieldDef, bool) {
	if d, ok := testRunFields[name]; ok {
		return d, true
	}
	if strings.HasPrefix(name, "_") {
		return fieldDef{}, false
	}
	return fieldDef{prop: name, kind: kProp}, true
}

// resolveResult resolves bare result fields plus `testRun.<field>`.
func resolveResult(name string) (fieldDef, bool) {
	if len(name) > 8 && name[:8] == "testrun." {
		return resolveTestRun(name[8:])
	}
	d, ok := resultFields[name]
	return d, ok
}

func resolveCase(name string) (fieldDef, bool) {
	d, ok := caseFields[name]
	return d, ok
}

// Defect fields (fix-defects-surfaces task 1): the defects LIST's RSQL
// registry — GET /projects/{p}/defects?filter= resolves against THIS
// table (closed: unknown keys 400, never a silent empty list). The
// owner's dimension is testrun: only defects with occurrences in one
// run. Columns address the defects table by its own alias (defects.),
// because the triage list composes the fragment into its own WHERE —
// the query package owns the GRAMMAR, triage owns the query shape.
var defectFields = map[string]fieldDef{
	"status": {expr: "defects.state", kind: kVocab, vocab: defectStateVocab,
		label: "new | known | fixed | verified | invalid"},
	"category": {expr: "defects.category", kind: kVocab, vocab: defectCategoryVocab,
		label: "product | test | env | known"},
	// title: the search's words as a structured term (add-ui-page-anatomy,
	// task 2.B): the registry's one bar maps each bare word to its own
	// title~= term through rawGrammar, so `card form` narrows to the
	// titles holding both words, in any position (never the phrase).
	// The predicate is ?q='s own, so the server reads of the feed agree.
	"title": {expr: "defects.title", kind: kText, label: "title contains"},
	// testcase: the defect's case universe — linked (defect_links) or
	// occurring (defect_occurrences, MATCH links only — review fix 12:
	// evidence rows are not occurrences) — matched by case ID or STABLE
	// KEY (the two spellings the case surfaces answer to). Four %s slots,
	// all take the same value predicate (compileSetCmp's multi-slot
	// law: N placeholders per slot, N args per slot).
	"testcase": {kind: kSet, label: "case (id or stable key) the defect is linked to or occurred in",
		sub: `(EXISTS (SELECT 1 FROM defect_links dl JOIN test_cases tc ON tc.id = dl.case_id
				WHERE dl.defect_id = defects.id AND (tc.id %s OR tc.stable_key %s))
			OR EXISTS (SELECT 1 FROM defect_occurrences o JOIN test_cases tc2 ON tc2.id = o.case_id
				WHERE o.defect_id = defects.id AND o.link_kind = 'match' AND (tc2.id %s OR tc2.stable_key %s)))`},
	// testrun: the owner's shape — defects with occurrences in THIS run
	// (the occurrences → testrun join; match links only, the same
	// occurrence ruling). A run with no occurrences answers the honest
	// empty list: a filter, never an oracle.
	"testrun": {kind: kSet, label: "run (id) the defect occurred in",
		sub: `EXISTS (SELECT 1 FROM defect_occurrences o WHERE o.defect_id = defects.id AND o.link_kind = 'match' AND o.testrun_id %s)`},
}

// resolveDefect answers the defects list registry (closed — no
// property fallback: the defects table has no free-form keys).
func resolveDefect(name string) (fieldDef, bool) {
	d, ok := defectFields[name]
	return d, ok
}

// Date/number literal coercion -------------------------------------------------

var dateOnlyRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// parseDateLiteral expands a date/datetime literal to unix-ms bounds.
// Accepted: YYYY-MM-DD (→ day bounds), RFC3339, or a plain integer (ms).
func parseDateLiteral(v string) (lo, hi int64, exact bool, err error) {
	if dateOnlyRe.MatchString(v) {
		t, perr := time.Parse("2006-01-02", v)
		if perr != nil {
			return 0, 0, false, filterErr(0, v, "invalid date %q", v)
		}
		return t.UnixMilli(), t.Add(24*time.Hour - time.Millisecond).UnixMilli(), false, nil
	}
	if t, perr := time.Parse(time.RFC3339, v); perr == nil {
		return t.UnixMilli(), t.UnixMilli(), true, nil
	}
	if n, perr := strconv.ParseInt(v, 10, 64); perr == nil {
		return n, n, true, nil
	}
	return 0, 0, false, filterErr(0, v, "invalid date/datetime %q (want YYYY-MM-DD, RFC3339, or unix ms)", v)
}

func parseNumberLiteral(field, v string) (float64, error) {
	// ONE grammar for writes and literals (fable B3R2-03): the strict
	// decimal/scientific model.PropNumValue grammar, finite only.
	// strconv.ParseFloat also accepts inf/nan and hex-float spellings,
	// and a NaN bound splits the dialects — SQLite binds NaN as NULL
	// (the filter returns no rows) while Postgres float8 orders NaN
	// above everything (every row).
	if n, ok := model.PropNumValue(v); ok {
		return n, nil
	}
	return 0, filterErr(0, v, "field %q needs a finite decimal number, got %q", field, v)
}

func parseBoolLiteral(field, v string) (int, error) {
	switch v {
	case "true", "1":
		return 1, nil
	case "false", "0":
		return 0, nil
	}
	return 0, filterErr(0, v, "field %q needs a boolean value (true/false), got %q", field, v)
}
