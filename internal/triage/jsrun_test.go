package triage

// jsrun_test.go — THE EXECUTION oracles (openspec add-js-detector-runtime,
// task 5): the ROW id is the identity everywhere (facts, parks, the
// breaker key) and a same-slug second org hashes, parks and breaks
// independently; the consumer's (project, generation) batch split (one
// org's breach leaves the other org's results healthy); the seed
// marker's activation invalidation and the per-chunk generation pin.
// The CPU pool's seam is the in-process fake (jsdetector_test.go).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/script"
)

// twoOrgWorld is the same-slug second-org fixture: org A (the default)
// with project p1 and org B with project q1, each owning a js:g.shared
// detector of the SAME slug and code, both active, both projects
// selecting it. Answers the two row ids.
type twoOrgWorld struct {
	orgA, orgB string
	rowA, rowB string
}

func (e *typedEnv) twoOrgWorld(t *testing.T, runner *fakeJSRunner) twoOrgWorld {
	t.Helper()
	w := twoOrgWorld{orgA: jsOrgDefault, orgB: "org_00000000000000000000000002"}
	e.addOrg(t, w.orgB)
	e.addProjectIn(t, "p1", w.orgA, "")
	e.addProjectIn(t, "q1", w.orgB, "")
	w.rowA = e.addJSDetector(t, w.orgA, JSTierOrg, w.orgA, "shared")
	w.rowB = e.addJSDetector(t, w.orgB, JSTierOrg, w.orgB, "shared")
	e.activateJS(t, w.orgA, w.rowA, jsCode, "hashA")
	e.activateJS(t, w.orgB, w.rowB, jsCode, "hashB")
	e.jsVantageOn(runner)
	policy := `{"enabled":["js:g.shared","top","bottom"],"primary":"js:g.shared","fallback":"bottom"}`
	e.setPolicy(t, "p1", policy)
	e.setPolicy(t, "q1", policy)
	return w
}

// keyOfMessage is the fake runner's key function: "key:" + the message,
// and a lawful decline ("" — the script had nothing to say) for a
// message carrying "decline".
func keyOfMessage(_ script.Job, _ int, input string) (string, error) {
	var in jsResultInput
	_ = json.Unmarshal([]byte(input), &in)
	if strings.Contains(in.Message, "decline") {
		return "", nil
	}
	return "key:" + in.Message, nil
}

// jsParkOf answers a result's park row's identity and cause.
func (e *typedEnv) jsParkOf(t *testing.T, resultID string) (detectorID, fpGen, cause string, ok bool) {
	t.Helper()
	err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT detector_id, fp_gen, cause FROM result_fp_parks WHERE result_id = ?`, resultID).
		Scan(&detectorID, &fpGen, &cause)
	if err != nil {
		return "", "", "", false
	}
	return detectorID, fpGen, cause, true
}

// breakerStateOf answers one circuit's live state.
func (e *typedEnv) breakerStateOf(org, producer string) (consecutive int, open, exists bool) {
	e.svc.breakerMu.Lock()
	defer e.svc.breakerMu.Unlock()
	st := e.svc.breakers[breakKey{org: org, producer: producer}]
	if st == nil {
		return 0, false, false
	}
	return st.consecutive, st.open, true
}

// openSuggestionOf answers a project's open fingerprint suggestion of
// ONE fp type (nil when none) — a NEW shape mints the queue row; the
// defect is born at confirm, and only then do siblings ATTACH. (A parked
// result's queue row carries the FALLBACK identity — select by type.)
func (e *typedEnv) openSuggestionOf(t *testing.T, project, fpType string) *Suggestion {
	t.Helper()
	items, _, err := e.svc.ListSuggestions(context.Background(), project, "open", "fingerprint", "", 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := range items {
		if items[i].FpType == fpType {
			return &items[i]
		}
	}
	return nil
}

// confirmSuggestionIn confirms a project's open fingerprint suggestion
// of one fp type and answers the born defect's id.
func (e *typedEnv) confirmSuggestionIn(t *testing.T, project, fpType string) string {
	t.Helper()
	sg := e.openSuggestionOf(t, project, fpType)
	if sg == nil {
		t.Fatalf("%s: expected the queue row of type %s the new shape minted", project, fpType)
	}
	out, err := e.svc.ConfirmSuggestion(context.Background(), "human", project, sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return out.DefectID
}

// defectFpType answers a defect's stored fp_type.
func (e *typedEnv) defectFpType(t *testing.T, defectID string) string {
	t.Helper()
	var fp string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT fp_type FROM defects WHERE id = ?`, defectID).Scan(&fp); err != nil {
		t.Fatal(err)
	}
	return fp
}

// TestJSRowIDIsTheIdentityEndToEnd — THE ROW id, never the adapter's,
// is the detector_id of every stored fact and park row and the breaker's
// key: a second org running a same-slug detector of its own hashes
// (the same key bytes, another domain tag), parks and breaks
// independently.
func TestJSRowIDIsTheIdentityEndToEnd(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	runner := &fakeJSRunner{key: keyOfMessage}
	w := e.twoOrgWorld(t, runner)
	trace := "at Shared.Code (s.ts:1)\nat Shared.Code (s.ts:2)"

	e.seedResultInOrg(t, "p1", "l1", "a1", "ac1", "failed", "boom same", trace)
	e.seedResultInOrg(t, "p1", "l1", "a2", "ac2", "failed", "boom same", trace)
	e.seedResultInOrg(t, "p1", "l1", "a3", "ac3", "failed", "decline boom", trace)
	e.seedResultInOrg(t, "q1", "lq1", "b1", "bc1", "failed", "boom same", trace)
	e.seedResultInOrg(t, "q1", "lq1", "b2", "bc2", "failed", "boom same", trace)
	e.seedResultInOrg(t, "q1", "lq1", "b3", "bc3", "failed", "decline boom", trace)
	e.poll(t)

	genA, genB := jsFactGen("hashA", 0), jsFactGen("hashB", 0)
	one := func(rid, row, gen string) jsFactRow {
		t.Helper()
		facts := e.jsFacts(t, rid)
		if len(facts) != 1 || facts[0].fpType != "js:g.shared" || facts[0].detectorID != row || facts[0].fpGen != gen {
			t.Fatalf("%s's fact must store under (js:g.shared, %s, %s), got %+v", rid, row, gen, facts)
		}
		return facts[0]
	}
	a1 := one("a1", w.rowA, genA)
	b1 := one("b1", w.rowB, genB)
	// THE SAME KEY BYTES hash differently under another row's identity
	if want := HostHashKey("js:g.shared", w.rowA, genA, "key:boom same"); a1.hash != want {
		t.Fatalf("org A's hash = the host hash under ITS row: got %s want %s", a1.hash, want)
	}
	if b1.hash != HostHashKey("js:g.shared", w.rowB, genB, "key:boom same") || b1.hash == a1.hash {
		t.Fatalf("org B's hash must be its own (the same key, another domain tag): %s vs %s", b1.hash, a1.hash)
	}
	// THE ADAPTER'S REGISTRY ID APPEARS NOWHERE
	for _, table := range []string{"result_fingerprints", "result_fp_parks"} {
		if n := e.count(t, `SELECT COUNT(*) FROM `+table+` WHERE detector_id = ?`, JSAdapterID); n != 0 {
			t.Fatalf("%s carries the adapter's registry id %d time(s) — the ROW id is the identity", table, n)
		}
	}
	// PARKS: the declining results park under the ROW's identity
	if det, gen, cause, ok := e.jsParkOf(t, "a3"); !ok || det != w.rowA || gen != genA || cause != ParkCauseNoFactYet {
		t.Fatalf("a3's park must carry (row A, tag A, no_fact_yet): %q %q %q %v", det, gen, cause, ok)
	}
	if det, gen, _, ok := e.jsParkOf(t, "b3"); !ok || det != w.rowB || gen != genB {
		t.Fatalf("b3's park must carry (row B, tag B): %q %q %v", det, gen, ok)
	}
	// ATTACH: the facts arrived in the pre-pass — the new shape minted the
	// queue row UNDER THE JS TYPE (not the fallback); confirming it births
	// the defect, and the next sibling ATTACHES to it — each org to its own
	// defect (the same key bytes, another host hash)
	for _, proj := range []string{"p1", "q1"} {
		if sg := e.openSuggestionOf(t, proj, "js:g.shared"); sg == nil {
			t.Fatalf("%s: the new shape's queue row must be minted under the js type", proj)
		}
	}
	// the PARKED (declined) results' queue rows carry the fallback identity
	for _, rid := range []string{"a3", "b3"} {
		if sg := e.openSuggestionOf(t, "p1", FPTypeBottom); rid == "a3" && sg == nil {
			t.Fatal("the parked result's queue row carries the declared fallback (bottom)")
		}
	}
	dA := e.confirmSuggestionIn(t, "p1", "js:g.shared")
	dB := e.confirmSuggestionIn(t, "q1", "js:g.shared")
	e.awaitNoRetriageLane(t)
	if dA == dB || e.defectFpType(t, dA) != "js:g.shared" || e.defectFpType(t, dB) != "js:g.shared" {
		t.Fatalf("each org's defect is its own and speaks the js type: A=%s B=%s", dA, dB)
	}
	if claims := e.claimsOf(t, "p1", dA); claims["js:g.shared"] != a1.hash {
		t.Fatalf("org A's defect claims ITS host hash: %v", claims)
	}
	e.seedResultInOrg(t, "p1", "l1", "a5", "ac5", "failed", "boom same", trace)
	e.seedResultInOrg(t, "q1", "lq1", "b5", "bc5", "failed", "boom same", trace)
	e.poll(t)
	if e.resultDefect(t, "a5") != dA || e.resultDefect(t, "b5") != dB {
		t.Fatalf("the siblings attach under the js type: a5=%s (want %s) b5=%s (want %s)",
			e.resultDefect(t, "a5"), dA, e.resultDefect(t, "b5"), dB)
	}
	if e.resultDefect(t, "a3") != "" || e.resultDefect(t, "b3") != "" {
		t.Fatal("a declined result is not attached (it parks)")
	}

	// BREAKERS ARE INDEPENDENT: trip org A's circuit for ITS row only
	for i := 0; i < e.svc.cfg.DetectorBreakerThreshold; i++ {
		e.svc.breakerRecord(ctx, []string{w.orgA}, w.rowA, fpOutcomeError)
	}
	if !e.svc.breakerBlocks(ctx, e.d.Read, w.orgA, w.rowA) {
		t.Fatal("org A's circuit must be open after the streak")
	}
	if e.svc.breakerBlocks(ctx, e.d.Read, w.orgB, w.rowB) {
		t.Fatal("org B's circuit must stay closed — the key carried org A's row id")
	}
	// the classification follows: A reads breaker_disabled, B stays healthy
	cfgA := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	cfgB := e.svc.fpCfgFor(ctx, e.d.Read, "q1")
	if cl := e.svc.classifyAsyncSelection(ctx, e.d.Read, w.orgA, cfgA, matchInput{project: "p1", resultID: "zz", asyncTypes: true}, "js:g.shared"); cl.cause != ParkCauseBreaker || !cl.deterministic {
		t.Fatalf("org A: got %+v, want breaker_disabled/deterministic", cl)
	}
	if cl := e.svc.classifyAsyncSelection(ctx, e.d.Read, w.orgB, cfgB, matchInput{project: "q1", resultID: "zz", asyncTypes: true}, "js:g.shared"); cl.cause != ParkCauseNoFactYet || cl.deterministic {
		t.Fatalf("org B: got %+v, want no_fact_yet/transient", cl)
	}
	// and the consumer stops CALLING org A's detector while org B's keeps running
	jobsA, jobsB := runner.jobCount(w.orgA), runner.jobCount(w.orgB)
	e.seedResultInOrg(t, "p1", "l1", "a4", "ac4", "failed", "boom more", trace)
	e.seedResultInOrg(t, "q1", "lq1", "b4", "bc4", "failed", "boom more", trace)
	e.poll(t)
	if runner.jobCount(w.orgA) != jobsA {
		t.Fatal("an open circuit is not called (org A)")
	}
	if runner.jobCount(w.orgB) != jobsB+1 {
		t.Fatalf("org B's detector keeps running: %d jobs, want %d", runner.jobCount(w.orgB), jobsB+1)
	}
	if facts := e.jsFacts(t, "a4"); len(facts) != 0 {
		t.Fatalf("org A's open circuit stores no fact, got %+v", facts)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM result_fp_parks WHERE result_id = 'a4'`); got != 0 {
		t.Fatalf("a deterministic cause never parks, got %d rows", got)
	}
	one("b4", w.rowB, genB)
}

// TestJSConsumerSplitOneOrgsBreachLeavesTheOtherHealthy — the (project,
// generation) split: one consumer batch carries both orgs' results; org
// A's detector breaches its budget on one result — that result gets no
// fact and the breach counts against (org A, row A) ONLY — while org A's
// healthy results and every one of org B's results still store and
// attach.
func TestJSConsumerSplitOneOrgsBreachLeavesTheOtherHealthy(t *testing.T) {
	e := newParkEnv(t)
	orgA := jsOrgDefault
	// org A's detector breaches on exactly the one result that spins; every
	// other result of both orgs answers
	runner := &fakeJSRunner{
		key: keyOfMessage,
		breach: func(job script.Job, i int) bool {
			return job.Org == orgA && strings.Contains(job.Inputs[i], "spin")
		},
	}
	w := e.twoOrgWorld(t, runner)
	trace := "at Split.Code (x.ts:1)\nat Split.Code (x.ts:2)"
	e.seedResultInOrg(t, "p1", "l1", "a1", "ac1", "failed", "spin boom", trace)
	e.seedResultInOrg(t, "p1", "l1", "a2", "ac2", "failed", "boom split", trace)
	e.seedResultInOrg(t, "p1", "l1", "a3", "ac3", "failed", "boom split", trace)
	e.seedResultInOrg(t, "q1", "lq1", "b1", "bc1", "failed", "boom split", trace)
	e.seedResultInOrg(t, "q1", "lq1", "b2", "bc2", "failed", "boom split", trace)
	e.seedResultInOrg(t, "q1", "lq1", "b3", "bc3", "failed", "boom split", trace)
	e.poll(t)

	genA, genB := jsFactGen("hashA", 0), jsFactGen("hashB", 0)
	// ORG B: whole — every result's fact stored, one queue row under the js
	// type, and (once confirmed) the next sibling attaches
	for _, rid := range []string{"b1", "b2", "b3"} {
		facts := e.jsFacts(t, rid)
		if len(facts) != 1 || facts[0].detectorID != w.rowB || facts[0].fpGen != genB {
			t.Fatalf("%s must store under (row B, tag B): %+v", rid, facts)
		}
	}
	if c, open, _ := e.breakerStateOf(w.orgB, w.rowB); c != 0 || open {
		t.Fatalf("org B's circuit never counted org A's breach: consecutive=%d open=%v", c, open)
	}
	// ORG A: the breach is ONE result's — the healthy two store and attach,
	// the spinner folds the failure (no fact, the breaker counts)
	if facts := e.jsFacts(t, "a1"); len(facts) != 0 {
		t.Fatalf("the breached result stores no fact, got %+v", facts)
	}
	for _, rid := range []string{"a2", "a3"} {
		facts := e.jsFacts(t, rid)
		if len(facts) != 1 || facts[0].detectorID != w.rowA || facts[0].fpGen != genA {
			t.Fatalf("%s (healthy) must store under (row A, tag A): %+v", rid, facts)
		}
	}
	// the breach counted ONCE against (org A, row A) — not open yet (a
	// healthy follow-up job below resets the streak, so read it now)
	if c, open, exists := e.breakerStateOf(w.orgA, w.rowA); !exists || c != 1 || open {
		t.Fatalf("org A's circuit counts the breach once: consecutive=%d open=%v exists=%v", c, open, exists)
	}
	if sg := e.openSuggestionOf(t, "p1", "js:g.shared"); sg == nil {
		t.Fatal("org A's healthy shape minted its queue row under the js type")
	}
	dA, dB := e.confirmSuggestionIn(t, "p1", "js:g.shared"), e.confirmSuggestionIn(t, "q1", "js:g.shared")
	e.awaitNoRetriageLane(t)
	e.seedResultInOrg(t, "p1", "l1", "a4", "ac4", "failed", "boom split", trace)
	e.seedResultInOrg(t, "q1", "lq1", "b4", "bc4", "failed", "boom split", trace)
	e.poll(t)
	if e.resultDefect(t, "a4") != dA || e.resultDefect(t, "b4") != dB {
		t.Fatalf("the healthy siblings attach under the js type: a4=%s (want %s) b4=%s (want %s)",
			e.resultDefect(t, "a4"), dA, e.resultDefect(t, "b4"), dB)
	}
	// the spinner itself parks under (row A, tag A): the breach folded as a
	// timeout (a transient cause) — never a batch-wide classification
	if det, gen, cause, ok := e.jsParkOf(t, "a1"); !ok || det != w.rowA || gen != genA || cause != ParkCauseTimeout {
		t.Fatalf("the spinner parks under (row A, tag A) with the timeout cause: %q %q %q %v", det, gen, cause, ok)
	}
}

// TestJSSeedMarkerActivationInvalidationAndChunkPin — the seed marker
// records the tag the pass COMPLETED UNDER; an activation (zero knob
// changes — the policy planes do not move) makes it stale and the
// window re-derives under the new tag; a chunk never mixes generations:
// when an activation lands mid-pass the pass stops on its stale marker
// and the next pass runs whole under the new one; facts from before and
// after the activation coexist as distinct identities on the same result.
func TestJSSeedMarkerActivationInvalidationAndChunkPin(t *testing.T) {
	e := newSeedEnv(t)
	orgA := jsOrgDefault
	e.addProjectIn(t, "p1", orgA, "")
	row := e.addJSDetector(t, orgA, JSTierOrg, orgA, "seedy")
	e.activateJS(t, orgA, row, jsCode, "hashA")
	tagA, tagB := jsFactGen("hashA", 0), jsFactGen("hashB", 0)

	// the first job's side effect: an activation lands MID-PASS (after the
	// first chunk pinned hashA and ran)
	var once sync.Once
	runner := &fakeJSRunner{
		key: func(script.Job, int, string) (string, error) { return "seeded", nil },
		after: func(script.Job) {
			once.Do(func() { e.activateJS(t, orgA, row, jsCode+"\n// v2", "hashB") })
		},
	}
	e.jsVantageOn(runner)
	e.setPolicy(t, "p1", `{"enabled":["js:g.seedy"],"primary":"js:g.seedy"}`)
	e.seedMany(t, 1200) // three 500-chunks

	// PASS 1: (the coherence law defaults the windows to [top, bottom], so
	// the builtin units drain first — tick until the js unit's marker
	// lands) the first js chunk runs under tag A, the activation lands, the
	// next chunk's pin differs — the pass STOPS and its marker is stale
	var m seedMarker
	for i := 0; i < 8; i++ {
		e.seedTick(t)
		if m = e.seedMarkerOf(t, "p1", "js:g.seedy"); m.CompletedAt > 0 {
			break
		}
	}
	if m.CompletedAt == 0 || m.FPGen != tagA {
		t.Fatalf("pass 1 completes under the tag it pinned: %+v, want fpGen %s", m, tagA)
	}
	if !isJSFactGen(m.FPGen) {
		t.Fatalf("the marker's fpGen must speak the composite shape, got %q", m.FPGen)
	}
	if n := e.countJSFacts(t, "p1", "js:g.seedy", row, tagA); n != SeedChunk {
		t.Fatalf("exactly the first chunk stored under tag A, got %d", n)
	}
	if n := e.countJSFacts(t, "p1", "js:g.seedy", row, tagB); n != 0 {
		t.Fatalf("no chunk mixes generations: %d facts stored under tag B during pass 1", n)
	}
	// the marker is STALE: its completed-under tag differs from the current one
	if cur := e.svc.seedJSWantGen(context.Background(), "p1", "js:g.seedy"); cur != tagB || m.FPGen == cur {
		t.Fatalf("activation invalidates the marker with zero knob changes: marker %q current %q", m.FPGen, cur)
	}
	// PASS 2: the activation moved the discovery hash — the unit is pending
	// again and the whole window re-derives under tag B
	e.seedTick(t)
	m = e.seedMarkerOf(t, "p1", "js:g.seedy")
	if m.FPGen != tagB {
		t.Fatalf("pass 2 completes under the new tag: %+v, want fpGen %s", m, tagB)
	}
	if n := e.countJSFacts(t, "p1", "js:g.seedy", row, tagB); n != 1200 {
		t.Fatalf("the whole window re-derives under tag B, got %d", n)
	}
	// BEFORE AND AFTER COEXIST on the first chunk's results (distinct identities)
	if n := e.countJSFacts(t, "p1", "js:g.seedy", row, tagA); n != SeedChunk {
		t.Fatalf("the facts from before the activation stay (frozen), got %d", n)
	}
	var both int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT COUNT(*) FROM result_fingerprints a JOIN result_fingerprints b ON b.result_id = a.result_id
		 WHERE a.detector_id = ? AND a.fp_gen = ? AND b.detector_id = ? AND b.fp_gen = ?`), row, tagA, row, tagB).Scan(&both); err != nil || both != SeedChunk {
		t.Fatalf("%d results carry both identities, want %d (err %v)", both, SeedChunk, err)
	}
	// CONVERGED: the marker equals the current tag — nothing is pending
	e.seedDiscoverOnly(t)
	if e.svc.seedHasPending() {
		t.Fatal("a marker equal to the current composite is not pending")
	}
	// the legacy namespace is untouched: a marker of a non-JS type carries no fpGen
	if got := e.seedMarkerOf(t, "p1", FPTypeTop); got.CompletedAt != 0 && got.FPGen != "" {
		t.Fatalf("a builtin's marker never carries the composite: %+v", got)
	}
}

// pendingUnits answers the seed queue's snapshot (the sweep's retry oracle).
func (e *seedEnv) pendingUnits() []seedUnit {
	e.svc.seedState.mu.Lock()
	defer e.svc.seedState.mu.Unlock()
	return append([]seedUnit(nil), e.svc.seedState.pending...)
}

// TestJSSeedPassThatRanNothingLeavesNoMarker — the opus review's MEDIUM:
// a seeding pass whose chunk did NOT run must not mark the window as
// seeded. The circuit open: the pass refuses BEFORE any scan or run, no
// marker lands, the unit stays pending (the sweep re-queues it at the
// tail) and every further tick refuses the same way; the breaker's
// cooldown (or an operator's reset) closes the circuit and the NEXT pass
// stores the facts and lands the marker. The CPU pool down answers the
// same. THE PRECEDENT: the registered-detector path's Detect error never
// writes its marker either.
func TestJSSeedPassThatRanNothingLeavesNoMarker(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	orgA := jsOrgDefault
	e.addProjectIn(t, "p1", orgA, "")
	row := e.addJSDetector(t, orgA, JSTierOrg, orgA, "blocked")
	e.activateJS(t, orgA, row, jsCode, "hashA")
	tagA := jsFactGen("hashA", 0)
	runner := &fakeJSRunner{key: func(_ script.Job, _ int, _ string) (string, error) { return "seeded", nil }}
	runs := func() int { return runner.jobCount(orgA) } // one job per chunk
	e.jsVantageOn(runner)
	e.setPolicy(t, "p1", `{"enabled":["js:g.blocked"],"primary":"js:g.blocked"}`)
	e.seedMany(t, 3)

	// THE CIRCUIT IS OPEN before the pass
	for i := 0; i < e.svc.cfg.DetectorBreakerThreshold; i++ {
		e.svc.breakerRecord(ctx, []string{orgA}, row, fpOutcomeError)
	}
	if !e.svc.breakerBlocks(ctx, e.d.Read, orgA, row) {
		t.Fatal("harness: the circuit must be open")
	}
	// the sweep drains the builtin units (they complete), then meets the js
	// unit — which REFUSES: the error names the did-not-run class
	var err error
	for i := 0; i < 10; i++ {
		if err = e.svc.seedSweepTick(ctx); err != nil {
			break
		}
	}
	if !errors.Is(err, errJSDidNotRun) {
		t.Fatalf("the blocked seed pass must answer errJSDidNotRun, got %v", err)
	}
	if m := e.seedMarkerOf(t, "p1", "js:g.blocked"); m.CompletedAt != 0 || m.FPGen != "" {
		t.Fatalf("a seed pass that ran nothing must NOT write the marker, got %+v", m)
	}
	if runs() != 0 {
		t.Fatalf("an open circuit runs no job, got %d", runs())
	}
	if n := e.countJSFacts(t, "p1", "js:g.blocked", row, tagA); n != 0 {
		t.Fatalf("no fact may land, got %d", n)
	}
	// THE UNIT STAYS PENDING: the failing unit is re-queued (the tail), so
	// the next sweep retries it — and refuses the same way while open
	if pending := e.pendingUnits(); len(pending) != 1 || pending[0].fpType != "js:g.blocked" || pending[0].project != "p1" {
		t.Fatalf("the failing unit must stay pending, got %+v", pending)
	}
	for i := 0; i < 3; i++ {
		if err := e.svc.seedSweepTick(ctx); !errors.Is(err, errJSDidNotRun) {
			t.Fatalf("tick %d while open: %v, want errJSDidNotRun", i, err)
		}
	}
	if m := e.seedMarkerOf(t, "p1", "js:g.blocked"); m.CompletedAt != 0 || runs() != 0 {
		t.Fatalf("still open: no marker, no run — marker %+v runs %d", m, runs())
	}
	// A FRESH DISCOVERY sees the unit too (the marker never landed)
	e.seedDiscoverOnly(t)
	if pending := e.pendingUnits(); len(pending) != 1 || pending[0].fpType != "js:g.blocked" {
		t.Fatalf("a discovery without a marker re-finds the unit, got %+v", pending)
	}

	// THE CIRCUIT CLOSES (the operator's audited reset — the cooldown's
	// twin): the NEXT pass stores the facts and lands the marker
	if err := e.svc.WriteBreakerManualReset(ctx, "operator", orgA, row); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.seedSweepTick(ctx); err != nil {
		t.Fatalf("the pass after the circuit closed: %v", err)
	}
	m := e.seedMarkerOf(t, "p1", "js:g.blocked")
	if m.CompletedAt == 0 || m.FPGen != tagA || m.Seeded != 3 || m.Scanned != 3 {
		t.Fatalf("the pass after the circuit closed must complete under the tag: %+v", m)
	}
	if n := e.countJSFacts(t, "p1", "js:g.blocked", row, tagA); n != 3 {
		t.Fatalf("the whole window stores once the circuit closed, got %d facts", n)
	}
	if runs() != 1 {
		t.Fatalf("one job ran, got %d", runs())
	}
	if pending := e.pendingUnits(); len(pending) != 0 {
		t.Fatalf("the unit drained, got %+v", pending)
	}

	// THE CPU POOL DOWN: the same refusal — the seed unit errors, no marker
	e.addProjectIn(t, "p2", orgA, "")
	for i := 0; i < 3; i++ {
		e.seedResultInOrg(t, "p2", "l2", fmt.Sprintf("pd%d", i), fmt.Sprintf("pdc%d", i), "failed", "boom pool down", "at Pool.Code (p.ts:1)")
	}
	e.setPolicy(t, "p2", `{"enabled":["js:g.blocked"],"primary":"js:g.blocked"}`)
	e.svc.seedState.mu.Lock()
	e.svc.seedState.planesHash = "" // force re-discovery
	e.svc.seedState.mu.Unlock()
	e.svc.jsPool, e.svc.jsPoolErr = nil, errJSClosed // the memoized pool failure: jsRunnerGet answers nil
	if err := e.svc.seedUnit(ctx, "p2", "js:g.blocked"); !errors.Is(err, errJSDidNotRun) {
		t.Fatalf("the pool down: %v, want errJSDidNotRun", err)
	}
	if m := e.seedMarkerOf(t, "p2", "js:g.blocked"); m.CompletedAt != 0 {
		t.Fatalf("no marker while the pool is down, got %+v", m)
	}
	// the pool returns: the next pass completes
	e.svc.jsPoolErr, e.svc.jsPool = nil, runner
	if err := e.svc.seedUnit(ctx, "p2", "js:g.blocked"); err != nil {
		t.Fatalf("the pass after the pool returned: %v", err)
	}
	if m := e.seedMarkerOf(t, "p2", "js:g.blocked"); m.CompletedAt == 0 || m.FPGen != tagA || m.Seeded != 3 {
		t.Fatalf("the pass after the pool returned completes: %+v", m)
	}
	if n := e.countJSFacts(t, "p2", "js:g.blocked", row, tagA); n != 3 {
		t.Fatalf("p2's window stores once the pool returned, got %d facts", n)
	}
}

// TestJSSeedChunkDidNotRunBoundary — the boundary of "did not run": a
// job that answered NOTHING lawfully (every result a script error, every
// result a budget breach, the sandbox unusable) leaves no marker; a job
// with at least one lawful answer completes the pass — a per-result
// breach or script error in an otherwise healthy chunk stores the healthy
// facts and lands the marker, and an all-decline script (the lawful
// no-key) completes with zero facts, as the registered path's quiet
// producer does.
func TestJSSeedChunkDidNotRunBoundary(t *testing.T) {
	cases := []struct {
		name    string
		key     func(_ script.Job, _ int, _ string) (string, error)
		breach  func(_ script.Job, _ int) bool
		wantErr bool // the did-not-run refusal
		seeded  int64
	}{
		{"all script errors", func(_ script.Job, _ int, _ string) (string, error) {
			return "", errors.New("TypeError: r is undefined at key (detector:1:7)")
		}, nil, true, 0},
		{"every result breaches", nil, func(_ script.Job, _ int) bool { return true }, true, 0},
		{"one breach of three", keyOfMessage, func(_ script.Job, i int) bool { return i == 0 }, false, 2},
		{"one script error of three", func(job script.Job, i int, input string) (string, error) {
			if i == 1 {
				return "", errors.New("TypeError: r is undefined at key (detector:1:7)")
			}
			return keyOfMessage(job, i, input)
		}, nil, false, 2},
		{"all declines", func(_ script.Job, _ int, _ string) (string, error) { return "", nil }, nil, false, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newSeedEnv(t)
			ctx := context.Background()
			orgA := jsOrgDefault
			e.addProjectIn(t, "p1", orgA, "")
			row := e.addJSDetector(t, orgA, JSTierOrg, orgA, "edge")
			e.activateJS(t, orgA, row, jsCode, "hashA")
			tagA := jsFactGen("hashA", 0)
			e.jsVantageOn(&fakeJSRunner{key: tc.key, breach: tc.breach})
			e.setPolicy(t, "p1", `{"enabled":["js:g.edge"],"primary":"js:g.edge"}`)
			e.seedMany(t, 3)
			err := e.svc.seedUnit(ctx, "p1", "js:g.edge")
			m := e.seedMarkerOf(t, "p1", "js:g.edge")
			if tc.wantErr {
				if !errors.Is(err, errJSDidNotRun) {
					t.Fatalf("want errJSDidNotRun, got %v", err)
				}
				if m.CompletedAt != 0 {
					t.Fatalf("a chunk that answered nothing lawfully leaves no marker, got %+v", m)
				}
				return
			}
			if err != nil {
				t.Fatalf("the pass must complete, got %v", err)
			}
			if m.CompletedAt == 0 || m.FPGen != tagA || m.Seeded != tc.seeded || m.Scanned != 3 {
				t.Fatalf("the pass completes under the tag: %+v, want seeded %d", m, tc.seeded)
			}
			if n := e.countJSFacts(t, "p1", "js:g.edge", row, tagA); n != tc.seeded {
				t.Fatalf("facts = %d, want %d", n, tc.seeded)
			}
		})
	}
}
