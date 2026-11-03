// Requirement reconciliation tests (openspec add-requirements-traceability):
// both-sources extraction, pattern semantics (g1 / whole match), non-matching
// values recorded never fatal, code-removal link deletion, manual links
// untouched, idempotent re-ingest, coverage snapshot at finish, and the
// extraction config toggles.
package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// reqResultFile builds one allure2 result file with the given stable key,
// status, labels and links.
func reqResultFile(name, historyID, status string, labels []model.Label, links []model.Link) FileInput {
	type lb struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	ls := make([]lb, len(labels))
	for i, l := range labels {
		ls[i] = lb{Name: l.Name, Value: l.Value}
	}
	raw, _ := json.Marshal(map[string]any{
		"uuid":      "u-" + name,
		"historyId": historyID,
		"name":      name,
		"fullName":  "suite." + name,
		"status":    status,
		"stage":     "finished",
		"start":     1700000000000,
		"stop":      1700000001000,
		"labels":    ls,
		"links":     links,
	})
	return FileInput{Name: name + "-result.json", Content: raw}
}

type reqRow struct {
	id, key, status, source, externalURL string
}

func reqRequirements(t *testing.T, s *Service, project string) []reqRow {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT id, key, status, source, external_url FROM requirements WHERE project_id = ? ORDER BY key`), project)
	if err != nil {
		t.Fatalf("select requirements: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []reqRow
	for rows.Next() {
		var r reqRow
		if err := rows.Scan(&r.id, &r.key, &r.status, &r.source, &r.externalURL); err != nil {
			t.Fatalf("scan requirement: %v", err)
		}
		out = append(out, r)
	}
	return out
}

// reqLinks returns "reqKey|caseStableKey|source" triples for the project.
func reqLinks(t *testing.T, s *Service, project string) []string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(`
		SELECT r.key, c.stable_key, rl.source, rl.created_at
		FROM requirement_links rl
		JOIN requirements r ON r.id = rl.requirement_id
		JOIN test_cases c ON c.id = rl.case_id
		WHERE rl.project_id = ? ORDER BY r.key, c.stable_key, rl.source`), project)
	if err != nil {
		t.Fatalf("select links: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var key, stable, source string
		var created int64
		if err := rows.Scan(&key, &stable, &source, &created); err != nil {
			t.Fatalf("scan link: %v", err)
		}
		out = append(out, fmt.Sprintf("%s|%s|%s|%d", key, stable, source, created))
	}
	return out
}

func reqEvents(t *testing.T, s *Service, project string) []string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT event_type FROM event_outbox WHERE project_id = ? AND event_type LIKE 'requirement.%' ORDER BY id`), project)
	if err != nil {
		t.Fatalf("select events: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var typ string
		if err := rows.Scan(&typ); err != nil {
			t.Fatalf("scan event: %v", err)
		}
		out = append(out, typ)
	}
	return out
}

func setReqConfig(t *testing.T, s *Service, project, label, linkType, pattern, urlTpl string) {
	t.Helper()
	_, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(`
		INSERT INTO requirement_config (project_id, label_name, link_type, key_pattern, url_template, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, 1, 'test')
		ON CONFLICT (project_id) DO UPDATE SET label_name = excluded.label_name,
			link_type = excluded.link_type, key_pattern = excluded.key_pattern,
			url_template = excluded.url_template`),
		project, label, linkType, pattern, urlTpl)
	if err != nil {
		t.Fatalf("set requirement_config: %v", err)
	}
}

func ingestReqBatch(t *testing.T, s *Service, project, ref string, files ...FileInput) *BatchResult {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), BatchRequest{Project: project, ExternalRef: ref, Files: files})
	if aerr != nil {
		t.Fatalf("IngestBatch %s: %d %s (%s)", ref, aerr.Status, aerr.Message, aerr.Code)
	}
	return res
}

// TestRequirementLabelExtraction: default config (label kind "requirement",
// whole value = key) provisions the stub, links the case, emits created +
// linked events, and a second run WITHOUT the label removes the code link
// (the code no longer claims coverage) while the stub itself survives.
func TestRequirementLabelExtraction(t *testing.T) {
	s := newBareService(t)

	ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("login", "case-login", "passed", []model.Label{{Name: "requirement", Value: "S001"}}, nil))

	reqs := reqRequirements(t, s, "proj")
	if len(reqs) != 1 || reqs[0].key != "S001" {
		t.Fatalf("want one S001 stub, got %+v", reqs)
	}
	if reqs[0].source != model.RequirementSourceCode || reqs[0].status != model.RequirementDraft {
		t.Fatalf("stub provenance: %+v", reqs[0])
	}
	links := reqLinks(t, s, "proj")
	if len(links) != 1 {
		t.Fatalf("want one code link, got %v", links)
	}
	if !strings.HasPrefix(links[0], "S001|hi:case-login|code|") {
		t.Fatalf("link row shape: %v", links[0])
	}
	evs := reqEvents(t, s, "proj")
	if len(evs) != 2 || evs[0] != model.EventRequirementCreated || evs[1] != model.EventRequirementLinked {
		t.Fatalf("events: %v", evs)
	}

	// Second run: same case (same historyId), label removed → code link
	// deleted, stub kept, unlinked event emitted.
	ingestReqBatch(t, s, "proj", "ci#2",
		reqResultFile("login", "case-login", "passed", nil, nil))

	if links = reqLinks(t, s, "proj"); len(links) != 0 {
		t.Fatalf("code link must be removed after code drops the label, got %v", links)
	}
	if reqs = reqRequirements(t, s, "proj"); len(reqs) != 1 {
		t.Fatalf("stub must survive removal, got %+v", reqs)
	}
	evs = reqEvents(t, s, "proj")
	if len(evs) != 3 || evs[2] != model.EventRequirementUnlinked {
		t.Fatalf("events after removal: %v", evs)
	}
}

// TestRequirementLinkSource: the @allure.link model — type == link_type,
// key from the link NAME with the URL as fallback. Both name-carrying and
// name-less links extract.
func TestRequirementLinkSource(t *testing.T) {
	s := newBareService(t)
	ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("checkout", "case-checkout", "failed", nil, []model.Link{
			{Name: "REQ-42", URL: "https://tms/REQ-42", Type: "requirement"},
			{URL: "https://tms/REQ-43", Type: "requirement"},        // name-less: URL carries the key
			{Name: "issue-1", URL: "https://jira/1", Type: "issue"}, // wrong type: ignored silently
		}))

	reqs := reqRequirements(t, s, "proj")
	if len(reqs) != 2 || reqs[0].key != "REQ-42" || reqs[1].key != "https://tms/REQ-43" {
		// Name-less link: the URL is the carrier — with no pattern the
		// whole URL is the key (a key_pattern normalizes it; see the
		// pattern test).
		t.Fatalf("want REQ-42 (name) + url-carried key, got %+v", reqs)
	}
	if links := reqLinks(t, s, "proj"); len(links) != 2 {
		t.Fatalf("want two code links, got %v", links)
	}
}

// TestRequirementPatternAndURLTemplate: g1 semantics + url template with
// group vars; a stub provisioned before the template existed is enriched
// on re-provision (empty url fills in, manual edits never clobbered).
func TestRequirementPatternAndURLTemplate(t *testing.T) {
	s := newBareService(t)
	// No template yet: stub lands with empty external_url.
	ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("pay", "case-pay", "passed", []model.Label{{Name: "story", Value: "REQ-42 login"}}, nil))

	// Re-provision with a template configured: empty url enriches.
	setReqConfig(t, s, "proj", "story", "", `REQ-(\d+)`, "https://req.example.test/browse/REQ-{g1}")
	ingestReqBatch(t, s, "proj", "ci#2",
		reqResultFile("pay2", "case-pay2", "passed", []model.Label{{Name: "story", Value: "REQ-42 logout"}}, nil))

	reqs := reqRequirements(t, s, "proj")
	if len(reqs) != 1 || reqs[0].key != "42" {
		t.Fatalf("g1 must be the key, got %+v", reqs)
	}
	if reqs[0].externalURL != "https://req.example.test/browse/REQ/42" &&
		reqs[0].externalURL != "https://req.example.test/browse/REQ-42" {
		// pct-encoding renders '-' literally (unreserved); both spellings
		// document the expectation, the canonical one is asserted below.
		t.Fatalf("url template must render with {g1}, got %q", reqs[0].externalURL)
	}
	if reqs[0].externalURL != "https://req.example.test/browse/REQ-42" {
		t.Fatalf("canonical url: %q", reqs[0].externalURL)
	}
}

// TestRequirementNonMatchingRecorded: values that miss the pattern are
// ignored + recorded, never fatal — the batch indexes normally.
func TestRequirementNonMatchingRecorded(t *testing.T) {
	s := newBareService(t)
	// Project row first (auto-create happens at ingest; the config FK
	// needs the project to exist).
	ingestReqBatch(t, s, "proj", "ci#0", reqResultFile("warm", "case-warm", "passed", nil, nil))
	setReqConfig(t, s, "proj", "requirement", "", `S\d+`, "")
	res := ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("a", "case-a", "passed", []model.Label{{Name: "requirement", Value: "garbage"}}, nil),
		reqResultFile("b", "case-b", "passed", []model.Label{{Name: "requirement", Value: "S007"}}, nil))
	if res.Lifecycle != string(model.LifecycleFinished) {
		t.Fatalf("batch must finish normally, got %s", res.Lifecycle)
	}
	if reqs := reqRequirements(t, s, "proj"); len(reqs) != 1 || reqs[0].key != "S007" {
		t.Fatalf("only the matching value extracts, got %+v", reqs)
	}
	var occ int64
	var lastResult string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT occurrences, last_result_id FROM requirement_scan_notes WHERE project_id = 'proj' AND source = 'label' AND value = 'garbage'`),
	).Scan(&occ, &lastResult); err != nil {
		t.Fatalf("scan note must exist: %v", err)
	}
	if occ != 1 || lastResult == "" {
		t.Fatalf("note: occ=%d lastResult=%q", occ, lastResult)
	}
}

// TestRequirementManualLinkUntouched: reconciliation deletes only
// source='code' rows; manual and import links on the same pair survive.
func TestRequirementManualLinkUntouched(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("x", "case-x", "passed", []model.Label{{Name: "requirement", Value: "S001"}}, nil))

	var caseID, reqID string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT c.id, r.id FROM test_cases c, requirements r WHERE r.project_id = 'proj' AND r.key = 'S001' AND c.project_id = 'proj'`),
	).Scan(&caseID, &reqID); err != nil {
		t.Fatalf("ids: %v", err)
	}
	for _, src := range []string{model.ReqLinkManual, model.ReqLinkImport} {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO requirement_links (requirement_id, case_id, project_id, source, created_at, created_by)
			VALUES (?, ?, 'proj', ?, 1, 'tester')`), reqID, caseID, src); err != nil {
			t.Fatalf("seed %s link: %v", src, err)
		}
	}

	// Code drops the claim: only the code row dies.
	ingestReqBatch(t, s, "proj", "ci#2", reqResultFile("x", "case-x", "passed", nil, nil))
	links := reqLinks(t, s, "proj")
	if len(links) != 2 {
		t.Fatalf("manual+import must survive, got %v", links)
	}
	for _, l := range links {
		if l[:len("S001|hi:case-x|")] == "S001|hi:case-x|code" {
			t.Fatalf("code link must be gone: %v", links)
		}
	}
}

// TestRequirementIdempotentReingest: re-uploading identical content is a
// registry no-op — no new results, no link churn (created_at unchanged),
// no new requirement events.
func TestRequirementIdempotentReingest(t *testing.T) {
	s := newBareService(t)
	file := reqResultFile("y", "case-y", "passed", []model.Label{{Name: "requirement", Value: "S009"}}, nil)
	ingestReqBatch(t, s, "proj", "ci#1", file)
	before := reqLinks(t, s, "proj")
	eventsBefore := reqEvents(t, s, "proj")

	ingestReqBatch(t, s, "proj", "ci#1", file) // same ref, same hash → noop
	if after := reqLinks(t, s, "proj"); len(after) != 1 || after[0] != before[0] {
		t.Fatalf("link row must be untouched: before %v after %v", before, after)
	}
	if evs := reqEvents(t, s, "proj"); len(evs) != len(eventsBefore) {
		t.Fatalf("no new events on noop re-ingest: %v vs %v", evs, eventsBefore)
	}
}

// TestRequirementConfigToggleOff: both sources disabled = extraction off —
// the next ingest touching the case reconciles the stale code link away.
func TestRequirementConfigToggleOff(t *testing.T) {
	s := newBareService(t)
	ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("z", "case-z", "passed", []model.Label{{Name: "requirement", Value: "S001"}}, nil))
	setReqConfig(t, s, "proj", "", "", "", "")
	ingestReqBatch(t, s, "proj", "ci#2", reqResultFile("z", "case-z", "passed", nil, nil))
	if links := reqLinks(t, s, "proj"); len(links) != 0 {
		t.Fatalf("extraction off must clear code links, got %v", links)
	}
}

// TestRequirementCoverageSnapshot: an implicit finish writes per-requirement
// + project coverage points into metric_rows; a straggler re-finish upserts
// (deterministic ids) instead of duplicating.
func TestRequirementCoverageSnapshot(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("ok", "case-ok", "passed", []model.Label{{Name: "requirement", Value: "S001"}}, nil),
		reqResultFile("bad", "case-bad", "failed", []model.Label{{Name: "requirement", Value: "S001"}}, nil),
		reqResultFile("other", "case-other", "passed", []model.Label{{Name: "requirement", Value: "S002"}}, nil))

	count := func() (req, proj int) {
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT dims_json FROM metric_rows WHERE project_id = 'proj' AND name = 'requirement_coverage_pct'`))
		if err != nil {
			t.Fatalf("coverage points: %v", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var dims string
			if err := rows.Scan(&dims); err != nil {
				t.Fatal(err)
			}
			if dims == `{"scope":"project"}` {
				proj++
			} else {
				req++
			}
		}
		return
	}
	req, proj := count()
	if req != 2 || proj != 1 {
		t.Fatalf("want 2 requirement points + 1 project point, got %d/%d", req, proj)
	}

	// Straggler batch on the finished run: same deterministic ids — the
	// snapshot upserts (refreshes) instead of duplicating.
	ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("late", "case-ok", "passed", []model.Label{{Name: "requirement", Value: "S001"}}, nil))
	if req, proj = count(); req != 2 || proj != 1 {
		t.Fatalf("straggler must upsert, not duplicate: %d/%d", req, proj)
	}
}

// TestRequirementCoverageAggregateDistinct: the project aggregate counts
// each linked case ONCE across all requirements (distinct-case ratio —
// consistent with DISTINCT-pair counting everywhere else). A case linked
// to two requirements feeds both per-requirement rows but the project
// ratio once; claim-weighted summing would overcount it.
func TestRequirementCoverageAggregateDistinct(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	// case-ok (passed) claims BOTH S001 and S002; case-bad (failed)
	// claims S002 only.
	ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("ok", "case-ok", "passed", []model.Label{
			{Name: "requirement", Value: "S001"}, {Name: "requirement", Value: "S002"}}, nil),
		reqResultFile("bad", "case-bad", "failed", []model.Label{{Name: "requirement", Value: "S002"}}, nil))

	pt := func(dims string) float64 {
		var v float64
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT value_num FROM metric_rows WHERE name = 'requirement_coverage_pct' AND dims_json = ?`), dims).Scan(&v); err != nil {
			t.Fatalf("coverage point %s: %v", dims, err)
		}
		return v
	}
	// Per-requirement rows stay per-requirement: S001 = 1/1, S002 = 1/2.
	if v := pt(`{"requirement":"S001"}`); v != 100 {
		t.Fatalf("S001 row: %v", v)
	}
	if v := pt(`{"requirement":"S002"}`); v != 50 {
		t.Fatalf("S002 row: %v", v)
	}
	// Project aggregate: distinct cases {case-ok, case-bad} → 1/2 = 50
	// (claim-weighted summing would say 2/3 ≈ 66.7).
	if v := pt(`{"scope":"project"}`); v != 50 {
		t.Fatalf("project aggregate must count shared cases once, got %v", v)
	}
}

// TestReqExtractorKeyOf: pattern semantics table (whole match, g1, empty
// group, non-match, whitespace trim).
func TestReqExtractorKeyOf(t *testing.T) {
	pattern := func(p string) *reqExtractor {
		x := &reqExtractor{}
		if p != "" {
			x.pattern = regexp.MustCompile(p)
		}
		return x
	}
	cases := []struct {
		pattern, value, wantKey string
		wantOK                  bool
	}{
		{"", "S001", "S001", true},
		{"", "  S001  ", "S001", true},
		{"", "", "", false},
		{`S\d+`, "S001", "S001", true},
		{`S\d+`, "REQ-1", "", false},
		{`S(\d+)`, "S007", "007", true},
		{`S(\d+)`, "S", "", false}, // group matches empty → ignored
	}
	for _, c := range cases {
		claim, ok := pattern(c.pattern).keyOf(c.value)
		if ok != c.wantOK {
			t.Errorf("keyOf(%q, %q): ok=%v want %v", c.pattern, c.value, ok, c.wantOK)
			continue
		}
		if ok && claim.key != c.wantKey {
			t.Errorf("keyOf(%q, %q): key=%q want %q", c.pattern, c.value, claim.key, c.wantKey)
		}
	}
	// Alternation g1-empty: Go gives ["b", "", "b"] — the trimmed-empty g1
	// is ignored like a non-match (documented edge).
	if _, ok := pattern(`(a)|(b)`).keyOf("b"); ok {
		t.Errorf("empty g1 from alternation must be ignored")
	}
}

// TestReqExtractorExternalURL: template rendering rules — group vars,
// incomplete renders, scheme gate.
func TestReqExtractorExternalURL(t *testing.T) {
	x := &reqExtractor{urlTpl: "https://req.example.test/browse/REQ-{g1}", pattern: regexp.MustCompile(`REQ-(\d+)`)}
	claim, _ := x.keyOf("REQ-42")
	if u := x.externalURL(claim); u != "https://req.example.test/browse/REQ-42" {
		t.Fatalf("group var render: %q", u)
	}
	// Template wants a group the pattern does not carry → incomplete → "".
	x2 := &reqExtractor{urlTpl: "https://x/{g2}", pattern: regexp.MustCompile(`(\d+)`)}
	c2, _ := x2.keyOf("7")
	if u := x2.externalURL(c2); u != "" {
		t.Fatalf("incomplete render must yield empty, got %q", u)
	}
	// Non-http(s) template is gated like rendered run links.
	x3 := &reqExtractor{urlTpl: "javascript:{g1}"}
	if u := x3.externalURL(reqClaim{key: "k", groups: []string{"v", "v"}}); u != "" {
		t.Fatalf("scheme gate: %q", u)
	}
}
