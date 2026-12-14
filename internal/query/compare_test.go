// Compare query-plane tests (openspec add-report-v3, specs/compare):
// the transition table, the 1:1 final-attempt pairing (retries and
// matrix siblings never duplicate rows), the default-base resolver
// (branch|baseline|all — the same policy family as the report trend),
// and the keyset cursor. DB-backed like visibility_test.go.
package query

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// cmpSeed boots the service + project "cp".
func cmpSeed(t *testing.T) *Service {
	t.Helper()
	s := newReqTestService(t)
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('cp', 'cp', 1)`); err != nil {
		t.Fatal(err)
	}
	return s
}

// cmpRun inserts one run with full control (lifecycle, created_at,
// branch prop, history policy props, counters).
func cmpRun(t *testing.T, s *Service, id string, createdAt int64, lifecycle, branch string, props map[string]string) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed run %s: %v", id, err)
		}
	}
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, cnt_total)
		VALUES (?, 'cp', ?, ?, ?, 1)`, id, "ref-"+id, lifecycle, createdAt)
	for k, v := range props {
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, 'file')`, id, k, v)
	}
	if branch != "" {
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'branch', ?, 'file')`, id, branch)
	}
}

// cmpCase inserts a case; cmpRes inserts one result attempt (seq picks
// the attempt order; latest marks is_latest — the ingest invariant).
func cmpCase(t *testing.T, s *Service, caseID, stableKey, fullName string) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		 VALUES (?, 'cp', ?, 'history-id', ?, ?, '', 1)`, caseID, stableKey, fullName, fullName); err != nil {
		t.Fatal(err)
	}
}

func cmpRes(t *testing.T, s *Service, rid, run, caseID string, seq int64, status string, latest bool, body string) {
	t.Helper()
	li := 0
	if latest {
		li = 1
	}
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name,
		 message, parameters_json, steps_json, is_latest, duration_ms, created_at)
		 VALUES (abs(random()), ?, ?, 'cp', ?, 'f.json', ?, ?, ?, ?, ?, '[]', '[]', ?, 7, 1)`),
		rid, run, caseID, seq, status, body, body, body, li); err != nil {
		t.Fatal(err)
	}
}

func cmpGet(t *testing.T, s *Service, project, current string, o CompareOpts) (*CompareResult, *ingest.APIError) {
	t.Helper()
	return s.CompareRuns(context.Background(), model.DefaultOrgID, project, current, o)
}

func cmpByCase(res *CompareResult) map[string]ComparePair {
	out := map[string]ComparePair{}
	for _, p := range res.Items {
		out[p.CaseID] = p
	}
	return out
}

// TestPairTransitionTable pins the classification order: still-failing
// by the failing pair alone, the flips next, then status, then body.
func TestPairTransitionTable(t *testing.T) {
	t.Parallel()
	mk := func(status, body string) *compareRow {
		return &compareRow{status: status, bodySum: bodyDigest(body, body, body, body, body, body)}
	}
	cases := []struct {
		base, cur *compareRow
		trans     string
		changed   bool
	}{
		{nil, mk("passed", ""), TransAdded, true},
		{mk("failed", ""), nil, TransRemoved, true},
		{mk("passed", ""), mk("failed", ""), TransNewlyFailing, true},
		{mk("skipped", ""), mk("broken", ""), TransNewlyFailing, true},
		{mk("failed", ""), mk("passed", ""), TransFixed, true},
		{mk("broken", ""), mk("skipped", ""), TransFixed, true},
		{mk("failed", "a"), mk("failed", "a"), TransStillFailing, true},
		{mk("failed", "a"), mk("broken", "b"), TransStillFailing, true},
		{mk("passed", ""), mk("skipped", ""), TransContentChanged, true},
		{mk("unknown", ""), mk("passed", ""), TransContentChanged, true},
		{mk("passed", "a"), mk("passed", "b"), TransContentChanged, true},
		{mk("passed", "a"), mk("passed", "a"), TransUnchanged, false},
		{mk("skipped", "a"), mk("skipped", "a"), TransUnchanged, false},
	}
	for i, c := range cases {
		trans, changed := pairTransition(c.base, c.cur)
		if trans != c.trans || changed != c.changed {
			t.Errorf("case %d: got (%s,%v) want (%s,%v)", i, trans, changed, c.trans, c.changed)
		}
	}
	// Content equality is the body digest: identity + error + structured
	// body, never duration. Every single field moves the digest.
	a := &compareRow{status: "passed", bodySum: bodyDigest("n", "f", "m", "t", "[]", "[]"), duration: 1}
	b := &compareRow{status: "passed", bodySum: bodyDigest("n", "f", "m", "t", "[]", "[]"), duration: 99}
	if _, changed := pairTransition(a, b); changed {
		t.Error("duration alone must not mark a pair changed")
	}
	for i, tweak := range []func(dig [32]byte) [32]byte{
		func(d [32]byte) [32]byte { return bodyDigest("N", "f", "m", "t", "[]", "[]") },  // name
		func(d [32]byte) [32]byte { return bodyDigest("n", "F", "m", "t", "[]", "[]") },  // fullName (rename)
		func(d [32]byte) [32]byte { return bodyDigest("n", "f", "M", "t", "[]", "[]") },  // message
		func(d [32]byte) [32]byte { return bodyDigest("n", "f", "m", "T", "[]", "[]") },  // trace
		func(d [32]byte) [32]byte { return bodyDigest("n", "f", "m", "t", "[1]", "[]") }, // parameters
		func(d [32]byte) [32]byte { return bodyDigest("n", "f", "m", "t", "[]", "[1]") }, // steps
	} {
		if tweak(a.bodySum) == a.bodySum {
			t.Errorf("field %d must move the digest", i)
		}
	}
	b.bodySum = bodyDigest("n", "renamed", "m", "t", "[]", "[]")
	if trans, _ := pairTransition(a, b); trans != TransContentChanged {
		t.Error("a rename within the case is a content change")
	}
	// Length-prefixed encoding: no field split can collide with another.
	if bodyDigest("ab", "c", "", "", "", "") == bodyDigest("a", "bc", "", "", "", "") {
		t.Error("field boundaries must be unambiguous in the digest input")
	}
}

// TestComparePairsFinalAttempt pins the pairing contract: 1:1 on the
// final attempt — a retried case in the current run pairs ONCE against
// its last attempt's rid, and matrix siblings (same case, different
// parameters) collapse to the final attempt too.
func TestComparePairsFinalAttempt(t *testing.T) {
	t.Parallel()
	s := cmpSeed(t)
	cmpRun(t, s, "base", 100, "finished", "main", nil)
	cmpRun(t, s, "cur", 200, "finished", "main", nil)

	cmpCase(t, s, "c-retry", "sk-retry", "S.retry")
	cmpRes(t, s, "b-retry", "base", "c-retry", 1, "failed", true, "boom")
	cmpRes(t, s, "r1", "cur", "c-retry", 1, "failed", false, "boom")  // attempt 1
	cmpRes(t, s, "r2", "cur", "c-retry", 2, "passed", true, "boom")   // final attempt: fixed
	cmpRes(t, s, "r2b", "cur", "c-retry", 3, "passed", false, "boom") // stale latest flag (hand row) — MAX(seq) still wins

	cmpCase(t, s, "c-matrix", "sk-matrix", "S.matrix")
	cmpRes(t, s, "b-matrix", "base", "c-matrix", 1, "passed", true, "m")
	cmpRes(t, s, "m1", "cur", "c-matrix", 1, "passed", false, "m[1]") // param set 1
	cmpRes(t, s, "m2", "cur", "c-matrix", 2, "failed", true, "m[2]")  // param set 2 = final

	res, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "base", Limit: 100})
	if aerr != nil {
		t.Fatalf("compare: %v", aerr)
	}
	if res.Total != 2 {
		t.Fatalf("want 2 pairs (no duplicate rows), got %d: %+v", res.Total, res.Items)
	}
	byCase := cmpByCase(res)
	retry := byCase["c-retry"]
	if retry.Transition != TransFixed || !retry.Changed {
		t.Errorf("retry case: got (%s,%v)", retry.Transition, retry.Changed)
	}
	if retry.Current == nil || retry.Current.RID != "r2" {
		t.Errorf("retry case must pair the FINAL attempt, got %+v", retry.Current)
	}
	matrix := byCase["c-matrix"]
	if matrix.Transition != TransNewlyFailing {
		t.Errorf("matrix case: got %s", matrix.Transition)
	}
	if matrix.Current == nil || matrix.Current.RID != "m2" {
		t.Errorf("matrix siblings must dedupe to the final attempt, got %+v", matrix.Current)
	}
	// Delta counts cover the whole pairing.
	if res.Delta.Fixed != 1 || res.Delta.NewlyFailing != 1 || res.Delta.Unchanged != 0 {
		t.Errorf("delta: %+v", res.Delta)
	}
}

// TestCompareDefaultBaseResolver pins the resolver against the
// branch|baseline|all policy family (synthesize.go:23 parity), the
// finished/previous/hidden candidate rules, and the branch-label
// majority fallback.
func TestCompareDefaultBaseResolver(t *testing.T) {
	t.Parallel()
	s := cmpSeed(t)
	cmpRun(t, s, "r-main-1", 100, "finished", "main", nil)
	cmpRun(t, s, "r-dev", 250, "finished", "develop", nil)
	cmpRun(t, s, "r-live", 175, "live", "main", nil)       // live: never a base
	cmpRun(t, s, "r-empty", 180, "finished", "main", nil)  // empty (cnt_total forced 0 below)
	cmpRun(t, s, "r-after", 400, "finished", "main", nil)  // future run: never a base
	cmpRun(t, s, "r-main-2", 200, "finished", "main", nil) // ← the expected default
	cmpRun(t, s, "cur", 300, "finished", "main", nil)
	if _, err := s.db.Write.ExecContext(context.Background(),
		`UPDATE testruns SET cnt_total = 0 WHERE id = 'r-empty'`); err != nil {
		t.Fatal(err)
	}
	// Give every run one result so the pairing has rows.
	cmpCase(t, s, "c1", "sk-1", "S.one")
	for _, rid := range []string{"r-main-1", "r-dev", "r-live", "r-empty", "r-after", "r-main-2", "cur"} {
		cmpRes(t, s, "res-"+rid, rid, "c1", 1, "passed", true, "one")
	}

	// branch (default): previous finished run on main.
	res, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10})
	if aerr != nil {
		t.Fatalf("default base: %v", aerr)
	}
	if res.BaseID != "r-main-2" || res.BaseResolved != "default" || res.BasePolicy != "branch" {
		t.Fatalf("branch default: base=%s resolved=%s policy=%s", res.BaseID, res.BaseResolved, res.BasePolicy)
	}

	// all: newest prior of ANY branch (r-after still excluded — future).
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('cur', 'report.history', 'all', 'file')`); err != nil {
		t.Fatal(err)
	}
	res, aerr = cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.BaseID != "r-dev" || res.BasePolicy != "all" {
		t.Fatalf("all default: base=%s policy=%s (develop is the newest eligible prior)", res.BaseID, res.BasePolicy)
	}

	// baseline: branch + configured baselines merged in — develop joins.
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`UPDATE testrun_properties SET value = 'baseline' WHERE testrun_id = 'cur' AND key = 'report.history'`)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('cur', 'report.history.baselines', '["develop"]', 'file')`); err != nil {
		t.Fatal(err)
	}
	res, aerr = cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.BaseID != "r-dev" || res.BasePolicy != "baseline" {
		t.Fatalf("baseline default: base=%s policy=%s", res.BaseID, res.BasePolicy)
	}
	// baseline without the branch listed: back to the branch prior.
	if _, err := s.db.Write.ExecContext(context.Background(),
		`UPDATE testrun_properties SET value = '["release"]' WHERE testrun_id = 'cur' AND key = 'report.history.baselines'`); err != nil {
		t.Fatal(err)
	}
	res, aerr = cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.BaseID != "r-main-2" {
		t.Fatalf("baseline (unlisted) default: base=%s", res.BaseID)
	}

	// Hidden prior excluded; the maintainer view sees it again.
	if _, err := s.db.Write.ExecContext(context.Background(),
		`UPDATE testruns SET hidden = 1 WHERE id = 'r-main-2'`); err != nil {
		t.Fatal(err)
	}
	res, aerr = cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.BaseID != "r-main-1" {
		t.Fatalf("hidden prior must be skipped, got %s", res.BaseID)
	}
	res, aerr = cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10, ShowHidden: true})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.BaseID != "r-main-2" {
		t.Fatalf("show=hidden must restore the hidden prior, got %s", res.BaseID)
	}

	// Branch via the majority-label fallback (no branch property).
	if _, err := s.db.Write.ExecContext(context.Background(),
		`DELETE FROM testrun_properties WHERE key = 'branch' AND testrun_id IN ('cur', 'r-main-1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (abs(random()), 'res-cur', 'branch', 'main', 0)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (abs(random()), 'res-r-main-1', 'branch', 'main', 0)`)); err != nil {
		t.Fatal(err)
	}
	res, aerr = cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.BaseID != "r-main-1" {
		t.Fatalf("majority-label branch fallback: base=%s want r-main-1", res.BaseID)
		// (r-main-2 stays hidden here; the visible main prior is r-main-1)
	}

	// No eligible prior at all: the honest 404 naming the policy.
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('cur', 'branch', 'release-x', 'file')`); err != nil {
		t.Fatal(err)
	}
	if _, aerr = cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10}); aerr == nil || aerr.Code != "no-eligible-base" {
		t.Fatalf("want no-eligible-base, got %v", aerr)
	}
}

// TestCompareCursorPagesAndOrder pins the deterministic (rank, key)
// order, the full walk via cursors, and cursor refusal on tamper or
// cross-pair reuse.
func TestCompareCursorPagesAndOrder(t *testing.T) {
	t.Parallel()
	s := cmpSeed(t)
	cmpRun(t, s, "base", 100, "finished", "main", nil)
	cmpRun(t, s, "cur", 200, "finished", "main", nil)
	for i := 0; i < 7; i++ {
		id := fmt.Sprintf("c%d", i)
		cmpCase(t, s, id, "sk-"+id, "S.t"+id)
		if i != 3 { // c3 exists ONLY in current → added
			cmpRes(t, s, "b-"+id, "base", id, 1, "passed", true, "body"+id)
		}
		switch i {
		case 0:
			cmpRes(t, s, "n-"+id, "cur", id, 1, "failed", true, "body"+id) // newly-failing
		case 1:
			cmpRes(t, s, "n-"+id, "cur", id, 1, "passed", true, "moved"+id) // content-changed
		default: // unchanged (cases 2,4,5,6)
			cmpRes(t, s, "n-"+id, "cur", id, 1, "passed", true, "body"+id)
		}
	}
	// one removed: base-only case
	cmpCase(t, s, "c-removed", "sk-removed", "S.removed")
	cmpRes(t, s, "b-removed", "base", "c-removed", 1, "passed", true, "gone")

	// Page through with limit 2; collect transitions and keys.
	var got []string
	cursor := ""
	pages := 0
	for {
		res, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "base", Limit: 2, Cursor: cursor})
		if aerr != nil {
			t.Fatalf("page: %v", aerr)
		}
		for _, p := range res.Items {
			got = append(got, p.Transition+"/"+p.CaseID)
		}
		pages++
		if res.NextCursor == "" {
			break
		}
		cursor = res.NextCursor
		if pages > 20 {
			t.Fatal("cursor walk does not terminate")
		}
	}
	want := []string{
		"newly-failing/c0",   // rank 0
		"content-changed/c1", // rank 3
		"added/c3",           // rank 4
		"removed/c-removed",  // rank 5
		"unchanged/c2",       // rank 6, keys ascending within the rank
		"unchanged/c4",
		"unchanged/c5",
		"unchanged/c6",
	}
	if len(got) != len(want) {
		t.Fatalf("walk collected %d pairs, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("order[%d]: got %s want %s", i, got[i], want[i])
		}
	}

	// Tampered cursor: 400 bad-cursor.
	if _, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "base", Limit: 2, Cursor: "!!!not-base64!!!"}); aerr == nil || aerr.Code != "bad-cursor" {
		t.Fatalf("tampered cursor: %v", aerr)
	}
	// A cursor from another pair (different base) refuses by fingerprint.
	res, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "base", Limit: 1})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.NextCursor == "" {
		t.Fatal("expected a next cursor")
	}
	// A cursor from THIS pair must not page a DIFFERENT pair: the
	// fingerprint (base+current ids) refuses it loudly.
	cmpRun(t, s, "cur2", 300, "finished", "main", nil)
	if _, aerr := cmpGet(t, s, "cp", "cur2", CompareOpts{Base: "base", Limit: 1, Cursor: res.NextCursor}); aerr == nil || aerr.Code != "bad-cursor" {
		t.Fatalf("cross-pair cursor: %v", aerr)
	}
}

// TestCompareRefusesAndMisses pins the adversarial service-level
// guards: base==current refuses honestly, cross-project/unknown ids are
// the plain 404.
func TestCompareRefusesAndMisses(t *testing.T) {
	t.Parallel()
	s := cmpSeed(t)
	cmpRun(t, s, "cur", 100, "finished", "main", nil)
	cmpCase(t, s, "c1", "sk-1", "S.one")
	cmpRes(t, s, "r1", "cur", "c1", 1, "passed", true, "one")

	if _, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "cur"}); aerr == nil || aerr.Code != "base-equals-current" {
		t.Fatalf("base==current: %v", aerr)
	}
	if _, aerr := cmpGet(t, s, "cp", "nope", CompareOpts{Base: "cur"}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown current: %v", aerr)
	}
	if _, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "nope"}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown base: %v", aerr)
	}
	// Cross-project base: a foreign run in another project.
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('other', 'other', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, cnt_total) VALUES ('foreign', 'other', 'f', 'finished', 50, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "foreign"}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("cross-project base: %v", aerr)
	}
}

// TestCompareDefaultBaseBeyondScanWindow pins the review fix for the
// false no-eligible-base 404: the candidate scan is branch-filtered IN
// SQL (the branch property) and keyset-PAGED until the candidates are
// exhausted — a wall of ≥64 newer foreign-branch priors (PR branches)
// can no longer starve the 64-row window and hide an older same-branch
// prior, whether the wall carries branch properties (SQL filter) or
// only result labels (the paged Go-side majority fallback).
func TestCompareDefaultBaseBeyondScanWindow(t *testing.T) {
	t.Parallel()
	s := cmpSeed(t)
	ctx := context.Background()
	label := func(resultID, value string) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (abs(random()), ?, 'branch', ?, 0)`), resultID, value); err != nil {
			t.Fatal(err)
		}
	}

	// One eligible prior on main, OLDER than a 70-run wall of
	// foreign-branch priors, all newer than it; cur on main.
	cmpRun(t, s, "old-main", 100, "finished", "main", nil)
	for i := 0; i < 70; i++ {
		cmpRun(t, s, fmt.Sprintf("pr-%02d", i), int64(1000+i), "finished", "feature-x", nil)
	}
	cmpRun(t, s, "cur", 5000, "finished", "main", nil)
	cmpCase(t, s, "c1", "sk-1", "S.one")
	cmpRes(t, s, "res-old-main", "old-main", "c1", 1, "passed", true, "one")
	cmpRes(t, s, "res-cur", "cur", "c1", 1, "passed", true, "one")
	// Every wall run carries one result with a feature-x branch label
	// (phases B/C classify it via the majority fallback).
	for i := 0; i < 70; i++ {
		id := fmt.Sprintf("pr-%02d", i)
		cmpRes(t, s, "res-"+id, id, "c1", 1, "passed", true, "one")
		label("res-"+id, "feature-x")
	}

	// Phase A — prop-carrying wall: the SQL branch filter drops all 70
	// foreign priors before any Go-side check. The pre-fix scan (LIMIT
	// 64, branch filter AFTER) saw only the wall and 404'd falsely.
	res, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10})
	if aerr != nil {
		t.Fatalf("phase A (prop wall): %v", aerr)
	}
	if res.BaseID != "old-main" || res.BasePolicy != "branch" || res.BaseResolved != "default" {
		t.Fatalf("phase A base: %s (%s/%s)", res.BaseID, res.BaseResolved, res.BasePolicy)
	}

	// Phase B — property-less wall (the SQL filter cannot classify
	// these): the paged scan walks past 64 label-resolved foreign
	// candidates and still reaches the same-branch prior.
	if _, err := s.db.Write.ExecContext(ctx,
		`DELETE FROM testrun_properties WHERE key = 'branch' AND testrun_id != 'cur'`); err != nil {
		t.Fatal(err)
	}
	label("res-old-main", "main")
	res, aerr = cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10})
	if aerr != nil {
		t.Fatalf("phase B (label wall): %v", aerr)
	}
	if res.BaseID != "old-main" {
		t.Fatalf("phase B base: %s (the scan must page past the 70-run wall)", res.BaseID)
	}

	// Phase C — true exhaustion still 404s honestly: cur's branch has
	// NO eligible prior anywhere (the wall is foreign, old-main is
	// main), so the paged scan drains every candidate and refuses.
	if _, err := s.db.Write.ExecContext(ctx,
		`UPDATE testrun_properties SET value = 'release-zz' WHERE testrun_id = 'cur' AND key = 'branch'`); err != nil {
		t.Fatal(err)
	}
	if _, aerr = cmpGet(t, s, "cp", "cur", CompareOpts{Limit: 10}); aerr == nil || aerr.Code != "no-eligible-base" {
		t.Fatalf("phase C: want no-eligible-base after full exhaustion, got %v", aerr)
	}
}

// TestCompareScanMemoryBounded pins the review fix for the 16k×16k
// memory blow-up: body text (name/fullName/message/trace/parameters/
// steps) is folded into a fixed 32-byte digest at scan time, so request
// memory does not grow with body SIZE. Row-count reasoning: cmpRes
// writes the body into name+full_name+message (3×bodySize per row), so
// this fixture (2×1500 rows × 6KB bodies ≈ 54MB of body text) would
// retain ~54MB in the pairing maps in the un-hashed WIP; the digest
// boundary keeps the retained delta to row identity (~1-2MB) plus the
// 10-pair page. The 12MB bound sits an order of magnitude under the
// un-hashed footprint — generous for allocator/driver noise, still
// impossible for body-text retention.
//
// SERIAL, BY CONSTRUCTION (openspec add-test-strategy, design 5.3 and
// task 3.5; the ci-release precedent, "Parallel where isolated"): the
// bound is a delta of this test BINARY's heap (runtime.MemStats.HeapAlloc
// is process-wide), so a parallel sibling's allocations in the same
// window count against it. THE SHARED STATE IS THE TEST BINARY'S HEAP;
// no t.Parallel() here, and the package's other tests keep theirs. The
// ledger's red read it as a memory bound "read on a host whose available
// memory other processes were consuming"; a sibling tearing down in the
// same window ("sql: database is closed" beside it in that log) is the
// likelier source. The bisect ($TMPDIR/ats-compare-bisect.log,
// 2026-11-28, under scripts/stress-run.sh) did not reproduce either
// way: alone 20 of 20 green at -count=20, and green once in parallel with
// the whole package; it confirms no failure to route, and the reading
// stands on the construction.
func TestCompareScanMemoryBounded(t *testing.T) {
	s := cmpSeed(t)
	cmpRun(t, s, "base", 100, "finished", "main", nil)
	cmpRun(t, s, "cur", 200, "finished", "main", nil)
	big := strings.Repeat("x", 6<<10)
	const n = 1500
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("c%04d", i)
		cmpCase(t, s, id, "sk-"+id, "S."+id)
		cmpRes(t, s, "b-"+id, "base", id, 1, "passed", true, big)
		status := "passed"
		if i == 0 {
			status = "failed" // one signal pair: the digest must discriminate
		}
		cmpRes(t, s, "n-"+id, "cur", id, 1, status, true, big)
	}
	// Warm every cache (driver, page cache, planner) with one full call.
	if _, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "base", Limit: 10}); aerr != nil {
		t.Fatal(aerr)
	}
	measure := func() uint64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	before := measure()
	res, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "base", Limit: 10})
	if aerr != nil {
		t.Fatal(aerr)
	}
	after := measure()
	// Functional sanity first: the digest still discriminates bodies.
	if res.Total != n || res.Delta.NewlyFailing != 1 || res.Delta.Unchanged != n-1 || len(res.Items) != 10 {
		t.Fatalf("pairing: total=%d items=%d delta=%+v", res.Total, len(res.Items), res.Delta)
	}
	if grew := int64(after) - int64(before); grew > 12<<20 { //nolint:gosec // G115: before and after are runtime.MemStats.HeapAlloc, this process's live heap in bytes, far below MaxInt64 on any host; the subtraction wants a signed difference (fix-lint-gosec, R-LG-1)
		t.Fatalf("request retained %+d bytes for 2×%d rows of 6KB bodies — the digest boundary is leaking body text (un-hashed WIP retained ~%dMB)",
			grew, n, (3*n*2*6<<10)>>20)
	}
}

// TestCompareBasePurgedState (add-storage-analytics-retention A4): an
// explicit base whose run was purged by retention answers the pinned
// "purged" state — never the generic missing-run 404 that reads as
// "never existed", never an empty pairing. The tombstone trail is what
// the sweep writes when it hard-deletes the row (purgeTestRunRows).
// A never-existed id keeps the generic miss; the CURRENT run being
// purged stays generic too (it is not a baseline).
func TestCompareBasePurgedState(t *testing.T) {
	t.Parallel()
	s := cmpSeed(t)
	cmpRun(t, s, "cur", 100, "finished", "main", nil)
	cmpRun(t, s, "old", 50, "finished", "main", nil)
	cmpCase(t, s, "c1", "sk-1", "S.one")
	cmpRes(t, s, "r1", "cur", "c1", 1, "passed", true, "one")
	cmpRes(t, s, "r0", "old", "c1", 1, "failed", true, "one")

	// The retention sweep's effect on "old": row gone, tombstone trail
	// left (the same pair of statements purgeTestRunRows runs in one tx).
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO run_purge_tombstones (run_id, project_id, purged_at) VALUES ('old', 'cp', 999)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`DELETE FROM testruns WHERE id = 'old'`); err != nil {
		t.Fatal(err)
	}

	// The explicit purged base: 404 with the pinned purged state.
	_, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "old"})
	if aerr == nil || aerr.Status != 404 || aerr.Code != "run-purged" {
		t.Fatalf("purged base: %v, want 404 run-purged", aerr)
	}
	if !strings.Contains(aerr.Message, "purged") {
		t.Fatalf("purged base message = %q", aerr.Message)
	}

	// A never-existed id keeps the generic miss (tombstones are only for
	// runs that existed).
	if _, aerr := cmpGet(t, s, "cp", "cur", CompareOpts{Base: "nope"}); aerr == nil || aerr.Code != "test run-not-found" {
		t.Fatalf("unknown base: %v, want the generic miss", aerr)
	}

	// The current run purged: the generic miss, not run-purged (only the
	// BASE is a baseline).
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO run_purge_tombstones (run_id, project_id, purged_at) VALUES ('gone', 'cp', 999)`); err != nil {
		t.Fatal(err)
	}
	if _, aerr := cmpGet(t, s, "cp", "gone", CompareOpts{Base: "cur"}); aerr == nil || aerr.Code != "test run-not-found" {
		t.Fatalf("purged current: %v, want the generic miss", aerr)
	}
}
