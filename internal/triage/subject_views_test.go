package triage

// subject_views_test.go — the detail v2 subject surfaces (openspec
// add-defect-view-refactoring V2-B1..B3): the suggestion's occurrence
// feed (exact-fingerprint rows through the message_key prefilter), the
// subject activity feeds (keyed rows + synthesized events), the
// confirm-into-target merge, the root-cause twin, and the anchor view.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// svEnv is a knobsEnv whose seeding writes the frozen message_key the
// real ingest writes (the knobs fixture predates the column).
type svEnv struct {
	knobsEnv
}

func newSVEnv(t *testing.T) *svEnv {
	t.Helper()
	return &svEnv{knobsEnv: *newKnobsEnv(t)}
}

func (e *svEnv) seed(t *testing.T, project, run, resultID, caseID, status, message, trace string) {
	t.Helper()
	e.seedResultProj(t, project, run, resultID, caseID, status, message, trace)
	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE test_results SET message_key = ? WHERE id = ?`,
		model.ResultMessageKey(status, message), resultID); err != nil {
		t.Fatalf("stamp message_key: %v", err)
	}
}

// openSuggestion finds the open fingerprint suggestion of one project,
// disambiguated by a trace fragment (same-message near-misses mint
// their own suggestions — the sample message alone is not an identity).
func (e *svEnv) openSuggestion(t *testing.T, project, messagePart, tracePart string) *Suggestion {
	t.Helper()
	rows, _, err := e.svc.ListSuggestions(context.Background(), project, "open", "fingerprint", "", 50, 0)
	if err != nil {
		t.Fatalf("list suggestions: %v", err)
	}
	for i := range rows {
		if strings.Contains(rows[i].SampleMessage, messagePart) && strings.Contains(rows[i].SampleTrace, tracePart) {
			return &rows[i]
		}
	}
	t.Fatalf("no open suggestion with message %q / trace %q", messagePart, tracePart)
	return nil
}

// messageKeyOfFirstLine must reproduce the frozen key the ingest plane
// writes on test_results — the prefilter's soundness rides on it.
func TestSubjectMessageKeyPrefilterMatchesIngest(t *testing.T) {
	for _, tc := range []struct{ status, message string }{
		{"failed", "CARD_DECLINED: order 4711"},
		{"broken", "ConnectionError: host deadbeef refused after 3 retries"},
		{"failed", "assert 1 == 2\nsecond line\nthird line"},
		{"broken", ""},
		{"failed", "uuid 12345678-1234-5678-1234-567812345678 at 1700000000000"},
	} {
		sig := SignatureParts(FingerprintConfig{}, tc.status, tc.message, "at a.Foo (a.py:1)\nat b.Bar (b.py:2)")
		if got, want := messageKeyOfFirstLine(sig), model.ResultMessageKey(tc.status, tc.message); got != want {
			t.Errorf("messageKeyOfFirstLine(%q) = %s, ingest froze %s", tc.message, got, want)
		}
	}
}

// The fingerprint-kind feed: exact-fingerprint matches across test
// cases (case_scoped off), the near-miss (same message, different
// trace) excluded despite a matching message_key, keyset paging, and
// the aggregator's count as total.
func TestSubjectSuggestionOccurrencesFingerprintFeed(t *testing.T) {
	e := newSVEnv(t)
	msg := "SYNC_ERROR: replication lag"
	trace := "at tests.Sync.testEleven (test_sync.py:41)\nat fixtures.Client (fixtures.py:88)\nat lib.Client.open (client.py:12)\nat lib.Pool.acquire (pool.py:3)\nat lib.Conn.raise (conn.py:9)"
	nearTrace := "at tests.Sync.testOther (test_other.py:1)\nat fixtures.Client (fixtures.py:88)\nat lib.Client.open (client.py:12)\nat lib.Pool.acquire (pool.py:3)\nat lib.Conn.raise (conn.py:9)"

	// Same shape in TWO cases (case_scoped off by default) + a same-message
	// near-miss whose trace differs (different fingerprint: never in the feed).
	e.seed(t, "p1", "l1", "r1", "c1", "failed", msg, trace)
	e.seed(t, "p1", "l2", "r2", "c2", "failed", msg, trace)
	e.seed(t, "p1", "l3", "r3", "c1", "failed", msg, nearTrace)
	e.poll(t)

	sg := e.openSuggestion(t, "p1", msg, "testEleven")
	if sg.Occurrences != 2 {
		t.Fatalf("aggregator count = %d, want 2 (the near-miss is another suggestion)", sg.Occurrences)
	}

	page, err := e.svc.ListSuggestionOccurrences(context.Background(), "p1", sg.ID, "", "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("page = %d rows (total %d), want 2/2", len(page.Items), page.Total)
	}
	cases := map[string]bool{}
	for _, v := range page.Items {
		cases[v.CaseID] = true
		if v.BodyDiffers {
			t.Error("bodyDiffers must stay false on the suggestion feed")
		}
		if v.MessageFirstLine != msg {
			t.Errorf("row %s message first line = %q", v.ResultID, v.MessageFirstLine)
		}
	}
	if !cases["c1"] || !cases["c2"] {
		t.Fatalf("feed must span test cases (case_scoped off), saw %v", cases)
	}
	for _, v := range page.Items {
		if v.ResultID == "r3" {
			t.Fatal("the near-miss (same message_key, different fingerprint) leaked into the feed")
		}
	}

	// Keyset paging: one row per page, cursor walks the second, the
	// final page advertises no next (limit+1 probe semantics).
	p1, err := e.svc.ListSuggestionOccurrences(context.Background(), "p1", sg.ID, "", "", "", 1)
	if err != nil || len(p1.Items) != 1 {
		t.Fatalf("page 1: %v %d", err, len(p1.Items))
	}
	if p1.Cursor == "" {
		t.Fatal("page 1 must advertise a next cursor")
	}
	p2, err := e.svc.ListSuggestionOccurrences(context.Background(), "p1", sg.ID, "", "", p1.Cursor, 1)
	if err != nil || len(p2.Items) != 1 || p2.Cursor != "" {
		t.Fatalf("page 2: %v rows=%d cursor=%q (want the last row, no next)", err, len(p2.Items), p2.Cursor)
	}
	if p1.Items[0].ResultID == p2.Items[0].ResultID {
		t.Fatal("cursor resumed on the same row")
	}

	// Foreign project / unknown id: the honest 404, never an oracle.
	if _, err := e.svc.ListSuggestionOccurrences(context.Background(), "other", sg.ID, "", "", "", 50); err == nil ||
		!strings.Contains(err.Error(), "no such suggestion") {
		t.Fatalf("foreign project: want 404, got %v", err)
	}
}

// The scope-kind feed (the case's failed/broken results) and the
// verify-kind honest empty.
func TestSubjectSuggestionOccurrencesScopeAndVerify(t *testing.T) {
	e := newSVEnv(t)
	e.seed(t, "p1", "l1", "r1", "c1", "failed", "FLAKY one", "at a.A (a.py:1)\nat b.B (b.py:2)")
	e.poll(t)
	sg := e.openSuggestion(t, "p1", "FLAKY one", "a.A")

	// A passed result of the same case never enters the feed.
	now := time.Now().UnixMilli()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, stable_key, message, trace, created_at)
		 VALUES (abs(random()), 'rp', 'l1', 'p1', 'c1', 'r.json', 2, 'passed', 'sk-c1', '', '', ?)`, now); err != nil {
		t.Fatal(err)
	}
	// Force the row's kind to scope (the guard + feed shape under test).
	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE triage_suggestions SET kind = 'scope' WHERE id = ?`, sg.ID); err != nil {
		t.Fatal(err)
	}
	page, err := e.svc.ListSuggestionOccurrences(context.Background(), "p1", sg.ID, "", "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ResultID != "r1" || page.Total != 1 {
		t.Fatalf("scope feed = %v (total %d), want only r1", page.Items, page.Total)
	}

	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE triage_suggestions SET kind = 'verify' WHERE id = ?`, sg.ID); err != nil {
		t.Fatal(err)
	}
	page, err = e.svc.ListSuggestionOccurrences(context.Background(), "p1", sg.ID, "", "", "", 50)
	if err != nil || len(page.Items) != 0 || page.Total != 0 {
		t.Fatalf("verify feed must be honestly empty, got %v (total %d, err %v)", page.Items, page.Total, err)
	}
}

// V2-B1: confirm INTO an arbitrary defect (the Signature tab's Merge
// into this defect) — same-root-cause siblings, attach + link + policy
// mute, never a fingerprint rewrite.
func TestSubjectConfirmIntoTarget(t *testing.T) {
	e := newSVEnv(t)
	// A: entry window [a1, shared2, shared3], root [shared3, shared4, shared5].
	// B: entry window [b1, shared2, shared3] (differs), SAME root — the twin.
	traceA := "at a1.A (a.py:1)\nat shared2.B (b.py:2)\nat shared3.C (c.py:3)\nat shared4.D (d.py:4)\nat shared5.E (e.py:5)"
	traceB := "at b1.Z (z.py:9)\nat shared2.B (b.py:2)\nat shared3.C (c.py:3)\nat shared4.D (d.py:4)\nat shared5.E (e.py:5)"
	e.seed(t, "p1", "l1", "ra", "ca", "failed", "ENTRY_A differs", traceA)
	e.seed(t, "p1", "l2", "rb", "cb", "failed", "ENTRY_B differs", traceB)
	e.poll(t)

	sgA := e.openSuggestion(t, "p1", "ENTRY_A", "a1.A")
	sgB := e.openSuggestion(t, "p1", "ENTRY_B", "b1.Z")

	// The twin: B's root-cause group lists no defects yet; A's confirm
	// creates the defect B can merge into.
	out, err := e.svc.ConfirmSuggestion(context.Background(), "user:u1", "p1", sgA.ID, "", "", "")
	if err != nil || out.DefectID == "" {
		t.Fatalf("confirm A: %v", err)
	}
	twin, err := e.svc.RootCauseGroupForSuggestion(context.Background(), "p1", sgB.ID)
	if err != nil {
		t.Fatal(err)
	}
	if twin.Key == "" || twin.DefectTotal != 1 || len(twin.Defects) != 1 || twin.Defects[0].ID != out.DefectID {
		t.Fatalf("B's twin must list A's defect: %+v", twin)
	}

	// The explicit target confirm: attached into A's defect.
	into, err := e.svc.ConfirmSuggestionInto(context.Background(), "user:u2", "p1", sgB.ID, out.DefectID, "")
	if err != nil {
		t.Fatalf("confirm into: %v", err)
	}
	if !into.Attached || into.DefectID != out.DefectID {
		t.Fatalf("outcome = attached:%v defect:%s", into.Attached, into.DefectID)
	}
	d, _, _, occs, _, err := e.svc.GetDefect(context.Background(), "p1", out.DefectID)
	if err != nil {
		t.Fatal(err)
	}
	if len(occs) != 2 {
		t.Fatalf("defect occurrences = %d, want 2 (A's own + the merged B result)", len(occs))
	}
	linked := false
	for _, o := range occs {
		if o.ResultID == "rb" {
			linked = true
		}
	}
	if !linked {
		t.Fatal("the merged suggestion's result never attached to the target")
	}
	if d.Fingerprint == "" || d.Signature == nil || len(d.Signature.Trace) == 0 ||
		d.Signature.Trace[0] != "at a1.a (a.py:<n>)" {
		t.Fatalf("the target's fingerprint must stay UNREWRITTEN: %+v", d.Signature)
	}

	// Both suggestions resolved; B's feed carries the keyed merge row.
	if sg, _ := e.svc.GetSuggestion(context.Background(), "p1", sgB.ID); sg.State != SuggConfirmed {
		t.Fatalf("suggestion B state = %s", sg.State)
	}
	feed, total, err := e.svc.SuggestionActivity(context.Background(), "p1", sgB.ID, 50, 0)
	if err != nil || total != 2 {
		t.Fatalf("B activity total = %d err %v, want 2 (created + keyed merge)", total, err)
	}
	if !strings.Contains(feed[0].Note, "merged into defect") || feed[0].Actor != "user:u2" {
		t.Fatalf("newest row = %+v, want the keyed merge row", feed[0])
	}
	if feed[1].Actor != ActorSystem || feed[1].CreatedAt != sgB.FirstSeenAt {
		t.Fatalf("oldest row = %+v, want the synthesized mint", feed[1])
	}

	// Guards: empty target 400; a non-fingerprint suggestion refuses a
	// target; an invalid target refuses 409 (nothing can attach to a
	// voided defect).
	if _, err := e.svc.ConfirmSuggestionInto(context.Background(), "u", "p1", sgB.ID, "  ", ""); err == nil {
		t.Fatal("empty target must 400")
	}
	e.seed(t, "p1", "l3", "rc", "cc", "failed", "SCOPE subject", "at s1.S (s.py:1)\nat s2.S (s.py:2)")
	e.poll(t)
	sgC := e.openSuggestion(t, "p1", "SCOPE subject", "s1.S")
	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE triage_suggestions SET kind = 'scope' WHERE id = ?`, sgC.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ConfirmSuggestionInto(context.Background(), "u", "p1", sgC.ID, out.DefectID, ""); err == nil ||
		!strings.Contains(err.Error(), "kind scope") {
		t.Fatalf("scope + target must 400 naming the kind, got %v", err)
	}
	if _, terr := e.svc.Transition(context.Background(), "u", "p1", out.DefectID, StateInvalid, "void"); terr != nil {
		t.Fatalf("void target: %v", terr)
	}
	e.seed(t, "p1", "l4", "rd", "cd", "failed", "ENTRY_A differs", traceA)
	e.poll(t)
	sgD := e.openSuggestion(t, "p1", "ENTRY_A differs", "a1.A")
	if _, err := e.svc.ConfirmSuggestionInto(context.Background(), "u", "p1", sgD.ID, out.DefectID, ""); err == nil ||
		!strings.Contains(err.Error(), "invalid") {
		t.Fatalf("invalid target must 409 naming invalid, got %v", err)
	}
	if _, err := e.svc.ConfirmSuggestionInto(context.Background(), "u", "p1", sgD.ID, "no-such-defect", ""); err == nil ||
		!strings.Contains(err.Error(), "no such defect") {
		t.Fatalf("unknown target must 404, got %v", err)
	}
}

// V2-B3: the subject activity feeds — keyed rows for live resolutions,
// the synthesized resolution for legacy rows (resolved before 00037),
// and the mute's created event.
func TestSubjectActivityFeeds(t *testing.T) {
	e := newSVEnv(t)
	e.seed(t, "p1", "l1", "r1", "c1", "failed", "LEGACY already dismissed", "at l1.L (l.py:1)\nat l2.L (l.py:2)")
	e.poll(t)
	sg := e.openSuggestion(t, "p1", "LEGACY already dismissed", "l1.L")
	if err := e.svc.DismissSuggestion(context.Background(), "user:old", "p1", sg.ID, "dup", DismissOptions{}); err != nil {
		t.Fatal(err)
	}
	// Legacy shape: strip the keyed row (as if resolved pre-00037).
	if _, err := e.d.Write.ExecContext(context.Background(),
		`DELETE FROM triage WHERE suggestion_id = ?`, sg.ID); err != nil {
		t.Fatal(err)
	}
	feed, total, err := e.svc.SuggestionActivity(context.Background(), "p1", sg.ID, 50, 0)
	if err != nil || total != 2 {
		t.Fatalf("legacy feed total = %d err %v, want 2", total, err)
	}
	if !strings.Contains(feed[0].Note, "dismissed") || feed[0].Actor != "user:old" {
		t.Fatalf("legacy resolution must synthesize: %+v", feed[0])
	}
	if feed[1].CreatedAt != sg.FirstSeenAt {
		t.Fatalf("feed = %+v", feed)
	}

	// A live confirm writes the keyed row (no synthesized duplicate).
	e.seed(t, "p1", "l2", "r2", "c2", "failed", "LIVE confirm me", "at v1.V (v.py:1)\nat v2.V (v.py:2)")
	e.poll(t)
	sg2 := e.openSuggestion(t, "p1", "LIVE confirm me", "v1.V")
	if _, err := e.svc.ConfirmSuggestion(context.Background(), "user:new", "p1", sg2.ID, "", "", "note here"); err != nil {
		t.Fatal(err)
	}
	feed2, total2, err := e.svc.SuggestionActivity(context.Background(), "p1", sg2.ID, 50, 0)
	if err != nil || total2 != 2 {
		t.Fatalf("live feed total = %d err %v, want 2", total2, err)
	}
	if feed2[0].Note != "note here" || feed2[0].Actor != "user:new" {
		t.Fatalf("live confirm row = %+v", feed2[0])
	}
	for _, a := range feed2 {
		if strings.Contains(a.Note, "predates the keyed activity log") {
			t.Fatal("a live keyed resolution must not also synthesize")
		}
	}

	// The mute feed: created while it lives, 404 once lifted.
	created, err := e.svc.CreateMute(context.Background(), "user:m", "p1", "flaky in CI", "", nil, []string{"c2"}, "")
	if err != nil || len(created) != 1 {
		t.Fatalf("create mute: %v", err)
	}
	mfeed, mtotal, err := e.svc.MuteActivity(context.Background(), "p1", created[0].ID, 50, 0)
	if err != nil || mtotal != 1 || len(mfeed) != 1 {
		t.Fatalf("mute feed = %v (total %d, err %v)", mfeed, mtotal, err)
	}
	if mfeed[0].Actor != "user:m" || !strings.Contains(mfeed[0].Note, "flaky in CI") {
		t.Fatalf("mute created event = %+v", mfeed[0])
	}
	if err := e.svc.LiftMute(context.Background(), "user:m", "p1", created[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.svc.MuteActivity(context.Background(), "p1", created[0].ID, 50, 0); err == nil ||
		!strings.Contains(err.Error(), "no such mute") {
		t.Fatalf("lifted mute must 404, got %v", err)
	}
}

// The defect group's suggestion rows (the Attach-here verb needs rows,
// not just counts) and the anchor view's plane resolution.
func TestSubjectRootCauseRowsAndAnchor(t *testing.T) {
	e := newSVEnv(t)
	traceA := "at a1.A (a.py:1)\nat shared2.B (b.py:2)\nat shared3.C (c.py:3)\nat shared4.D (d.py:4)\nat shared5.E (e.py:5)"
	traceB := "at b1.Z (z.py:9)\nat shared2.B (b.py:2)\nat shared3.C (c.py:3)\nat shared4.D (d.py:4)\nat shared5.E (e.py:5)"
	e.seed(t, "p1", "l1", "ra", "ca", "failed", "SIB_A", traceA)
	e.seed(t, "p1", "l2", "rb", "cb", "failed", "SIB_B", traceB)
	e.poll(t)
	sgA := e.openSuggestion(t, "p1", "SIB_A", "a1.A")
	out, err := e.svc.ConfirmSuggestion(context.Background(), "u", "p1", sgA.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}

	group, err := e.svc.RootCauseGroup(context.Background(), "p1", out.DefectID)
	if err != nil {
		t.Fatal(err)
	}
	if group.OpenSuggestions != 1 || len(group.Suggestions) != 1 || group.Suggestions[0].ID != e.openSuggestion(t, "p1", "SIB_B", "b1.Z").ID {
		t.Fatalf("defect group suggestion rows = %+v (count %d)", group.Suggestions, group.OpenSuggestions)
	}
	if group.Suggestions[0].Title != "SIB_B" {
		t.Fatalf("suggestion row title = %q, want the sample first line", group.Suggestions[0].Title)
	}

	// The anchor view: default, global, project planes + auto resolution.
	if v := e.svc.SignatureAnchorFor(context.Background(), "p1", "failed"); v.Anchor != AnchorTop || v.EffectiveAnchor != AnchorTop || v.Plane != "default" {
		t.Fatalf("default anchor = %+v", v)
	}
	e.setGlobalPolicy(t, `{"signature_anchor":"auto"}`)
	if v := e.svc.SignatureAnchorFor(context.Background(), "p1", "broken"); v.Anchor != AnchorAuto || v.EffectiveAnchor != AnchorBottom || v.Plane != "global" {
		t.Fatalf("global auto/broken = %+v", v)
	}
	if v := e.svc.SignatureAnchorFor(context.Background(), "p1", "failed"); v.EffectiveAnchor != AnchorTop {
		t.Fatalf("global auto/failed = %+v", v)
	}
	e.setProjectPolicy(t, "p1", `{"signature_anchor":"bottom"}`)
	if v := e.svc.SignatureAnchorFor(context.Background(), "p1", "failed"); v.Anchor != AnchorBottom || v.Plane != "project" {
		t.Fatalf("project override = %+v", v)
	}
}

// The defect detail's anchor rides a broken-status signature through
// auto → bottom (the window the Signature tab tags [matching key]).
func TestSubjectAnchorAutoBroken(t *testing.T) {
	e := newSVEnv(t)
	e.setGlobalPolicy(t, `{"signature_anchor":"auto"}`)
	e.seed(t, "p1", "l1", "r1", "c1", "broken", "BROKEN auto anchor", "at q1.Q (q.py:1)\nat q2.Q (q.py:2)")
	e.poll(t)
	sg := e.openSuggestion(t, "p1", "BROKEN auto anchor", "q1.Q")
	// The stored signature's status decides the window; the mint's sample
	// status is the same word the suggestion carries.
	if v := e.svc.SignatureAnchorFor(context.Background(), "p1", sg.SampleStatus); v.EffectiveAnchor != AnchorBottom {
		t.Fatalf("auto + broken = %+v, want bottom", v)
	}
	// SignatureParts agrees: the matching window IS the root-cause window.
	sig := SignatureParts(FingerprintConfig{SignatureAnchor: AnchorAuto}, "broken", sg.SampleMessage, "at q1.Q (q.py:1)\nat q2.Q (q.py:2)")
	if len(sig.Trace) != len(sig.RootCause) || (len(sig.Trace) > 0 && sig.Trace[0] != sig.RootCause[0]) {
		t.Fatalf("anchor/window disagreement: %+v", sig)
	}
}
