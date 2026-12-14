package triage

// jsdetector_test.go — THE REGISTRY ADAPTER + RESOLVER + GENERATION TAG
// oracles (openspec add-js-detector-runtime, task 5): the four registry
// readers answer primary/high for a js: name with NO exact owner and no
// project in hand; resolution follows the RESULT's chain only (the org,
// the project's CURRENT space, the project — never another org's row,
// never a global namespace); the composite fp_gen's exact shape and its
// legacy namespace; and the ROW id as the identity end to end — a
// same-slug second org hashes, parks and breaks independently.
//
// The sandbox is exercised for real once (TestJSRealEngineEndToEnd):
// every other oracle drives the CPU pool's SEAM with an in-process fake
// (fakeJSRunner), so a breaker or a mid-pass activation is placed
// deterministically, never raced.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/script"
)

// jsOrgDefault is the migration-seeded default org.
const jsOrgDefault = "org_00000000000000000000000001"

// jsCode is a lawful detector for the fakes (the real-engine test brings
// its own).
const jsCode = `function key(r) { return 'k:' + r.length; }`

var jsTestSeq atomic.Int64

// jsTestID renders a row id of the exact stored grammar: prefix + 26
// Crockford-legal characters (digits are), 30 chars whole.
func jsTestID(prefix string) string {
	return prefix + fmt.Sprintf("%026d", jsTestSeq.Add(1))
}

// addOrg inserts an orgs row (the default org is migration-seeded).
func (e *typedEnv) addOrg(t *testing.T, id string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, ?, ?)`, id, "slug-"+id, id, nowMillis()); err != nil {
		t.Fatalf("add org %s: %v", id, err)
	}
}

// addSpace inserts a spaces row of one org.
func (e *typedEnv) addSpace(t *testing.T, id, org string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO spaces (id, org_id, slug, name, created_at) VALUES (?, ?, ?, ?, ?)`, id, org, "slug-"+id, id, nowMillis()); err != nil {
		t.Fatalf("add space %s: %v", id, err)
	}
}

// addProjectIn inserts a project of one org, grouped in space ("" =
// ungrouped).
func (e *typedEnv) addProjectIn(t *testing.T, project, org, space string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		project, project, org, nilIfEmpty(space), nowMillis()); err != nil {
		t.Fatalf("add project %s: %v", project, err)
	}
}

// addJSDetector inserts a LIVE detectors row (no generations) and
// answers its id.
func (e *typedEnv) addJSDetector(t *testing.T, org, tier, owner, slug string) string {
	t.Helper()
	id := jsTestID("det_")
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, name, created_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, 'test', ?, ?)`, id, org, tier, owner, slug, slug, nowMillis(), nowMillis()); err != nil {
		t.Fatalf("add js detector %s/%s/%s: %v", org, tier, slug, err)
	}
	return id
}

// activateJS mints a generation for the detector and makes it the ACTIVE
// one (whatever was active retires — the lifecycle the activation flow
// walks; the storage trigger permits exactly these columns). Answers the
// generation id.
func (e *typedEnv) activateJS(t *testing.T, org, detectorID, code, codeHash string) string {
	t.Helper()
	ctx := context.Background()
	gid := jsTestID("dgn_")
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, created_by, created_at)
		 VALUES (?, ?, ?, ?, ?, 'test', ?)`, gid, org, detectorID, code, codeHash, nowMillis()); err != nil {
		t.Fatalf("insert js generation: %v", err)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE js_detector_generations SET state = 'retired', retired_at = ?, retired_by = 'test'
		 WHERE detector_id = ? AND state = 'active'`, nowMillis(), detectorID); err != nil {
		t.Fatalf("retire the active js generation: %v", err)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE js_detector_generations SET state = 'active', activated_at = ?, activated_by = 'test' WHERE id = ?`,
		nowMillis(), gid); err != nil {
		t.Fatalf("activate js generation: %v", err)
	}
	return gid
}

// seedResultInOrg seeds one failing result of an arbitrary project with
// its run/case rows and outbox event (seedResultFull is p1-bound — and
// names its events "e"+resultID, which does not sort monotonically across
// two projects' follow-ups: the consumer tails `id > cursor`, so a
// second poll would skip an id that sorts before the cursor. This
// helper's event ids carry a monotonic sequence first).
func (e *typedEnv) seedResultInOrg(t *testing.T, project, run, resultID, caseID, status, message, trace string) {
	t.Helper()
	ctx := context.Background()
	now := nowMillis()
	for _, s := range []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES (?, ?, ?)`, []any{run, project, now}},
		{`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES (?, ?, ?, 'history-id', ?, ?, ?)`, []any{caseID, project, "sk-" + caseID, "Case." + caseID, caseID, now}},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  stable_key, message, trace, created_at) VALUES (abs(random()), ?, ?, ?, ?, 'r.json', 1, ?, ?, ?, ?, ?)`,
			[]any{resultID, run, project, caseID, status, "sk-" + caseID, message, trace, now}},
		{`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		  VALUES (?, 'result.ingested', ?, ?, 'system', ?, ?)`,
			[]any{fmt.Sprintf("e%08d-%s", jsTestSeq.Add(1), resultID), project, run,
				`{"resultId":"` + resultID + `","caseId":"` + caseID + `","status":"` + status + `"}`, now}},
	} {
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(s.q), s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}
}

// jsFactRow is one stored async fact's full identity.
type jsFactRow struct {
	fpType, detectorID, fpGen, hash string
}

// jsFacts answers a result's async fact rows (the sync builtins carry
// no detector id and never match).
func (e *typedEnv) jsFacts(t *testing.T, resultID string) []jsFactRow {
	t.Helper()
	rows, err := e.d.Read.QueryContext(context.Background(),
		`SELECT fp_type, detector_id, fp_gen, hash FROM result_fingerprints
		 WHERE result_id = ? AND detector_id <> '' ORDER BY fp_type`, resultID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []jsFactRow
	for rows.Next() {
		var f jsFactRow
		if err := rows.Scan(&f.fpType, &f.detectorID, &f.fpGen, &f.hash); err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("js facts of %s: %v", resultID, err)
	}
	return out
}

// countJSFacts answers how many facts of one project carry one exact
// identity.
func (e *typedEnv) countJSFacts(t *testing.T, project, fpType, detectorID, fpGen string) int64 {
	t.Helper()
	var n int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT COUNT(*) FROM result_fingerprints f JOIN test_results r ON r.id = f.result_id
		 WHERE r.project_id = ? AND f.fp_type = ? AND f.detector_id = ? AND f.fp_gen = ?`),
		project, fpType, detectorID, fpGen).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// --- the CPU pool seam's fake --------------------------------------------------

// fakeJSRunner answers jobs in process: key renders one result's answer
// ("" = a lawful decline), breach marks a result as a budget breach, and
// after runs once a job finished (a mid-pass activation, a breaker trip).
// Every job is recorded.
type fakeJSRunner struct {
	mu     sync.Mutex
	key    func(job script.Job, i int, input string) (string, error)
	breach func(job script.Job, i int) bool
	after  func(job script.Job)
	jobs   []script.Job
}

func (f *fakeJSRunner) Run(_ context.Context, job script.Job) (*script.Batch, error) {
	f.mu.Lock()
	f.jobs = append(f.jobs, job)
	f.mu.Unlock()
	batch := &script.Batch{Results: make([]script.Result, len(job.Inputs))}
	for i, in := range job.Inputs {
		switch {
		case f.breach != nil && f.breach(job, i):
			batch.Results[i] = script.Result{Err: &script.Breach{Kind: script.KindStep, Msg: "the fake detector spun (step budget)"}}
		default:
			k, err := f.key(job, i, in)
			if err != nil {
				batch.Results[i] = script.Result{Err: &script.ScriptError{Kind: script.KindScript, Msg: err.Error()}}
				continue
			}
			batch.Results[i] = script.Result{Key: k}
		}
	}
	for _, r := range batch.Results {
		switch {
		case r.Err != nil:
			if script.IsBreach(r.Err) {
				batch.Stats.Breaches++
			} else {
				batch.Stats.ScriptErrors++
			}
		case r.Key != "":
			batch.Stats.OK++
		default:
			batch.Stats.NoKey++
		}
	}
	if f.after != nil {
		f.after(job)
	}
	if batch.Stats.Breaches > 0 {
		return batch, fmt.Errorf("%w: %d of %d results", script.ErrDetectorBudget, batch.Stats.Breaches, len(job.Inputs))
	}
	return batch, nil
}

// jobCount answers how many jobs ran for one org.
func (f *fakeJSRunner) jobCount(org string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, j := range f.jobs {
		if j.Org == org {
			n++
		}
	}
	return n
}

// jsVantageOn turns the runtime on with the fake runner in place of the
// pool (tests own their service outright).
func (e *typedEnv) jsVantageOn(runner jsRunner) {
	e.svc.jsPool = runner
	e.svc.jsDetectorsOn = func() bool { return true }
}

// --- task 5: the prefix-owner slot ---------------------------------------------

// TestJSRegistryPrefixOwnerSlot — the four registry readers answer
// primary/high for a js: name with NO exact owner, without a project in
// hand; a malformed name has no owner; an exact owner always wins; a
// second family on one prefix is refused; a registry without the family
// (and the nil registry) keep their answers.
func TestJSRegistryPrefixOwnerSlot(t *testing.T) {
	s := NewService(nil, DefaultSettings())
	reg := s.detectors
	for _, name := range []string{"js:g.alpha", "js:s.beta-2", "js:p.gamma"} {
		d, ok := reg.DetectorOfType(name)
		if !ok || d.ID() != JSAdapterID {
			t.Fatalf("DetectorOfType(%q) = %v, %v — want the ONE family adapter", name, d, ok)
		}
		if d.Placement() != PlacementAsync || reg.IsSyncType(name) || !reg.IsAsyncType(name) {
			t.Fatalf("%q must read async through the family adapter", name)
		}
		if got := reg.TypeRole(name); got != RolePrimary {
			t.Fatalf("TypeRole(%q) = %q, want primary (no project in hand)", name, got)
		}
		if got := reg.DeclaredConfidence(name); got != ConfidenceHigh {
			t.Fatalf("DeclaredConfidence(%q) = %q, want high", name, got)
		}
	}
	for _, bad := range []string{"js:x.rule", "js:g.a.b", "js:g.Upper", "js:rule", "js:", "plugin:a"} {
		if d, ok := reg.DetectorOfType(bad); ok {
			t.Fatalf("DetectorOfType(%q) answered %v — a malformed or non-family name has no family owner", bad, d)
		}
		if reg.TypeRole(bad) != "" || reg.DeclaredConfidence(bad) != "" {
			t.Fatalf("%q: a name without an owner declares no role or confidence", bad)
		}
	}
	// the adapter is metadata-only: its Detect never runs
	if _, err := (jsRuntimeAdapter{}).Detect(context.Background(), nil, nil); !errors.Is(err, errJSFamilyMetadataOnly) {
		t.Fatalf("the family adapter's Detect must refuse, got %v", err)
	}
	// an exact owner wins over the family
	cfg := DefaultSettings().Fingerprint
	withFake := NewDetectorRegistry(NewFingerprintDetector(cfg), jsRuntimeAdapter{},
		&fakeAsyncDetector{id: "beta", typeName: "js:g.beta", role: RoleSuggest})
	if d, ok := withFake.DetectorOfType("js:g.beta"); !ok || d.ID() != "beta" || withFake.TypeRole("js:g.beta") != RoleSuggest {
		t.Fatalf("an exact owner must win over the family: %v %v %q", d, ok, withFake.TypeRole("js:g.beta"))
	}
	if d, ok := withFake.DetectorOfType("js:g.other"); !ok || d.ID() != JSAdapterID {
		t.Fatal("a sibling name still falls through to the family")
	}
	// a second family on a taken prefix is refused
	if err := withFake.Register(stubFamily{prefix: "js:"}); err == nil {
		t.Fatal("a second family on the js: prefix must be refused")
	}
	if fam := withFake.Family("js:"); fam == nil || fam.ID() != JSAdapterID {
		t.Fatalf("Family(js:) = %v, want the registered adapter", fam)
	}
	// a registry without the family (and the nil registry) keep the old answers
	plain := NewDetectorRegistry(NewFingerprintDetector(cfg), NewMessageDetector(cfg))
	if _, ok := plain.DetectorOfType("js:g.a"); ok || !plain.IsAsyncType("js:g.a") || plain.TypeRole("js:g.a") != "" {
		t.Fatal("a registry without the family answers as before: no owner, async, no role")
	}
	var nilReg *DetectorRegistry
	if nilReg.TypeRole("js:g.a") != "" || !nilReg.IsAsyncType("js:g.a") {
		t.Fatal("the nil registry keeps its compiled-in answers")
	}
}

// stubFamily is a second family adapter (the collision probe).
type stubFamily struct{ prefix string }

func (stubFamily) ID() string                    { return "stub-family" }
func (stubFamily) Placement() DetectorPlacement  { return PlacementAsync }
func (stubFamily) Types() []DetectorType         { return nil }
func (stubFamily) Needs() []DetectorNeed         { return nil }
func (stubFamily) ConfigSchema() json.RawMessage { return nil }
func (stubFamily) Detect(context.Context, []FingerprintRequest, json.RawMessage) ([]ResultTypedFingerprints, error) {
	return nil, nil
}
func (f stubFamily) FamilyPrefix() string                 { return f.prefix }
func (stubFamily) FamilyType(string) (DetectorType, bool) { return DetectorType{}, false }

// --- task 5: the project-aware resolver -----------------------------------------

// TestJSResolverFollowsTheResultChain — the name's tier picks the lookup
// plane on the RESULT's chain (js:g. the org, js:s. the project's
// CURRENT space, js:p. the project) and nothing else resolves: another
// org's same-slug row never does, a moved project loses its space row, a
// draft-only detector has no runnable producer, a soft-deleted row frees
// the name.
func TestJSResolverFollowsTheResultChain(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	orgA := jsOrgDefault
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addProjectIn(t, "p1", orgA, "") // the default org, ungrouped
	e.addProjectIn(t, "q1", orgB, "")

	name, _ := parseJSType("js:g.shared")
	scopeP1 := scopeOf(ctx, e.d.Read, e.d.Rebind, "p1")
	if _, st, err := e.svc.resolveJSTx(ctx, e.d.Read, e.d.Rebind, scopeP1, "p1", name); err != nil || st != jsStatusUnregistered {
		t.Fatalf("no row: %v %v, want unregistered", st, err)
	}
	rowA := e.addJSDetector(t, orgA, JSTierOrg, orgA, "shared")
	rowB := e.addJSDetector(t, orgB, JSTierOrg, orgB, "shared")
	e.activateJS(t, orgA, rowA, jsCode, "hashA")
	e.activateJS(t, orgB, rowB, jsCode, "hashB")

	r, st, err := e.svc.resolveJSTx(ctx, e.d.Read, e.d.Rebind, scopeP1, "p1", name)
	if err != nil || st != jsStatusResolved || r.row.id != rowA || r.codeHash != "hashA" || r.code != jsCode {
		t.Fatalf("p1 must resolve ITS org's row: %+v %v %v", r.row, st, err)
	}
	// org B's project resolves org B's row for the same slug — never org A's
	scopeQ1 := scopeOf(ctx, e.d.Read, e.d.Rebind, "q1")
	if r, st, err := e.svc.resolveJSTx(ctx, e.d.Read, e.d.Rebind, scopeQ1, "q1", name); err != nil || st != jsStatusResolved || r.row.id != rowB {
		t.Fatalf("q1 must resolve its own org's row: %+v %v %v", r.row, st, err)
	}

	// a live row with NO active generation has no runnable producer
	draftOnly, _ := parseJSType("js:g.draftonly")
	e.addJSDetector(t, orgA, JSTierOrg, orgA, "draftonly")
	if _, st, err := e.svc.resolveJSTx(ctx, e.d.Read, e.d.Rebind, scopeP1, "p1", draftOnly); err != nil || st != jsStatusNoActive {
		t.Fatalf("a draft-only row: %v %v, want no-active", st, err)
	}

	// js:s. — the project's CURRENT space
	e.addSpace(t, "spc1", orgA)
	e.addSpace(t, "spc2", orgA)
	rowS := e.addJSDetector(t, orgA, JSTierSpace, "spc1", "spacewise")
	e.activateJS(t, orgA, rowS, jsCode, "hashS")
	spacewise, _ := parseJSType("js:s.spacewise")
	inSpace := func(space string) jsResolveStatus {
		if _, err := e.d.Write.ExecContext(ctx, `UPDATE projects SET space_id = ? WHERE id = 'p1'`, nilIfEmpty(space)); err != nil {
			t.Fatal(err)
		}
		_, st, err := e.svc.resolveJSTx(ctx, e.d.Read, e.d.Rebind, scopeOf(ctx, e.d.Read, e.d.Rebind, "p1"), "p1", spacewise)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	if got := inSpace("spc1"); got != jsStatusResolved {
		t.Fatalf("a project in spc1 resolves the space's row, got %v", got)
	}
	if got := inSpace("spc2"); got != jsStatusUnregistered {
		t.Fatalf("a moved project resolves its NEW space only — the old space's row is unregistered, got %v", got)
	}
	if got := inSpace(""); got != jsStatusUnregistered {
		t.Fatalf("an ungrouped project has no space plane, got %v", got)
	}

	// js:p. — the project itself, never another project's row
	rowP := e.addJSDetector(t, orgA, JSTierProject, "p1", "mine")
	e.activateJS(t, orgA, rowP, jsCode, "hashP")
	mine, _ := parseJSType("js:p.mine")
	if r, st, err := e.svc.resolveJSTx(ctx, e.d.Read, e.d.Rebind, scopeP1, "p1", mine); err != nil || st != jsStatusResolved || r.row.id != rowP {
		t.Fatalf("p1 resolves its own project row: %v %v", st, err)
	}
	if _, st, err := e.svc.resolveJSTx(ctx, e.d.Read, e.d.Rebind, scopeOf(ctx, e.d.Read, e.d.Rebind, "q1"), "q1", mine); err != nil || st != jsStatusUnregistered {
		t.Fatalf("another project never resolves p1's js:p row: %v %v", st, err)
	}
	e.addProjectIn(t, "p2", orgA, "")
	if _, st, err := e.svc.resolveJSTx(ctx, e.d.Read, e.d.Rebind, scopeOf(ctx, e.d.Read, e.d.Rebind, "p2"), "p2", mine); err != nil || st != jsStatusUnregistered {
		t.Fatalf("a sibling project in the same org never resolves p1's js:p row: %v %v", st, err)
	}

	// a soft-deleted row frees the name
	inSpace("spc1")
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE js_detectors SET deleted_at = ? WHERE id = ?`, nowMillis(), rowS); err != nil {
		t.Fatal(err)
	}
	if got := inSpace("spc1"); got != jsStatusUnregistered {
		t.Fatalf("a soft-deleted row is unregistered, got %v", got)
	}
}

// --- task 5: the generation tag ------------------------------------------------

// TestJSGenerationTag — the exact composite shape
// c<codeGen>.e<engineVer>.g<marker>; engineVer is the engine's version
// (the goja pin, never the .wasm checksum); the legacy plain-integer
// marker is distinguishable; a marker bump or a code change re-keys the
// host hash from the same key bytes.
func TestJSGenerationTag(t *testing.T) {
	gen := jsFactGen("abc123", 0)
	want := "cabc123.e" + JSEngineVersion + ".g0"
	if gen != want {
		t.Fatalf("jsFactGen = %q, want %q", gen, want)
	}
	if JSEngineVersion != script.EngineVersion {
		t.Fatalf("engineVer must be the engine's version, got %q", JSEngineVersion)
	}
	parts, ok := parseJSFactGen(gen)
	if !ok || parts.CodeHash != "abc123" || parts.EngineVersion != JSEngineVersion || parts.Marker != 0 {
		t.Fatalf("parse %q = %+v %v", gen, parts, ok)
	}
	for _, legacy := range []string{"", "0", "7", "12", "c", "cabc.e", "cabc.e.goja.g", "cabc.e.goja.gx", "cabc.e.goja.g-1"} {
		if isJSFactGen(legacy) {
			t.Fatalf("%q must read as the legacy namespace, not the composite", legacy)
		}
	}
	// engine versions may carry dots of their own
	if p, ok := parseJSFactGen("ch.ea.b1.g5"); !ok || p.EngineVersion != "a.b1" || p.Marker != 5 || p.CodeHash != "h" {
		t.Fatalf("a dotted engine version parses: %+v %v", p, ok)
	}
	// a marker bump and a code change each move the tag and the hash
	if jsFactGen("abc123", 1) == gen || jsFactGen("zzz", 0) == gen {
		t.Fatal("a marker bump or a code change must move the tag")
	}
	h0 := HostHashKey("js:g.a", "det_x", gen, "key")
	if HostHashKey("js:g.a", "det_x", jsFactGen("abc123", 1), "key") == h0 ||
		HostHashKey("js:g.a", "det_x", jsFactGen("zzz", 0), "key") == h0 ||
		HostHashKey("js:g.a", "det_y", gen, "key") == h0 {
		t.Fatal("the domain tag embeds type, row id and composite: any of them moving re-keys the hash")
	}
	if HostHashKey("js:g.a", "det_x", gen, "key") != h0 {
		t.Fatal("the hash is deterministic")
	}
}

// --- the real engine, once ------------------------------------------------------

// jsFixtureWorker builds, once per test binary, the script package's
// sandbox-worker fixture (WITHOUT -race — a race-instrumented runtime
// cannot live under RLIMIT_AS) and answers its argv.
var (
	jsFixtureOnce sync.Once
	jsFixtureArgv []string
	jsFixtureErr  error
	jsFixtureDir  string
)

func jsFixtureWorker(t *testing.T) []string {
	t.Helper()
	jsFixtureOnce.Do(func() {
		jsFixtureDir, jsFixtureErr = os.MkdirTemp("", "testorama-triage-worker-")
		if jsFixtureErr != nil {
			return
		}
		bin := filepath.Join(jsFixtureDir, "workerd")
		// The audit question for any exec: the toolchain builds the repo's
		// own checked-in fixture; no test input reaches it.
		cmd := exec.CommandContext(t.Context(), "go", "build", "-trimpath", "-ldflags=-s -w", "-o", bin, //nolint:gosec // audited — the comment above: the toolchain builds this repo's own fixture
			"github.com/burgdev/testorama/internal/script/testdata/workerd")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			jsFixtureErr = fmt.Errorf("building the sandbox-worker fixture: %w: %s", err, out)
		}
		jsFixtureArgv = []string{bin, script.WorkerSubcommand}
	})
	if jsFixtureErr != nil {
		t.Fatal(jsFixtureErr)
	}
	return jsFixtureArgv
}

// TestJSRealEngineEndToEnd — the seam is the real CPU pool once: the
// fixture worker under its kernel limits runs a real script through the
// consumer's pre-pass, and the fact stores under (row id, composite
// tag) with the host hash of the script's key. THE INPUT WINDOW rides
// along: a result whose trace dwarfs the engine's input cap still gets a
// key (the trace's leading frames, truncated:true told to the script).
func TestJSRealEngineEndToEnd(t *testing.T) {
	e := newTypedEnv(t)
	pool, err := script.NewPool(script.Options{Workers: 1, WorkerCommand: jsFixtureWorker(t), WorkerEnv: script.WorkerEnv()})
	if err != nil {
		t.Skipf("the sandbox cannot run on this host: %v", err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	e.addProjectIn(t, "p1", jsOrgDefault, "")
	row := e.addJSDetector(t, jsOrgDefault, JSTierOrg, jsOrgDefault, "real")
	e.activateJS(t, jsOrgDefault, row,
		"function key(r) { var o = JSON.parse(r); return o.status + '|' + o.message + '|' + (o.truncated ? 'T' : 'F'); }", "hashReal")
	e.svc.jsPool = pool
	e.svc.jsDetectorsOn = func() bool { return true }
	e.setPolicy(t, "p1", `{"enabled":["js:g.real","top","bottom"],"primary":"js:g.real","fallback":"bottom"}`)

	e.seedResultInOrg(t, "p1", "l1", "rr1", "rrc1", "failed", "boom real", "at Real.Code (r.ts:1)")
	big := strings.Repeat("at Deep.Frame (d.ts:12)\n", 12000) // ~264KB — far past the 16KB input cap
	e.seedResultInOrg(t, "p1", "l1", "rr2", "rrc2", "failed", "boom big", big)
	e.poll(t)

	tag := jsFactGen("hashReal", 0)
	f1 := e.jsFacts(t, "rr1")
	if len(f1) != 1 || f1[0].fpType != "js:g.real" || f1[0].detectorID != row || f1[0].fpGen != tag {
		t.Fatalf("the real engine's fact must store under (row id, composite tag), got %+v", f1)
	}
	if want := HostHashKey("js:g.real", row, tag, "failed|boom real|F"); f1[0].hash != want {
		t.Fatalf("the stored hash = the host hash of the script's key: got %s want %s", f1[0].hash, want)
	}
	f2 := e.jsFacts(t, "rr2")
	if len(f2) != 1 {
		t.Fatalf("an oversize result still gets its key (the input window), got %+v", f2)
	}
	if want := HostHashKey("js:g.real", row, tag, "failed|boom big|T"); f2[0].hash != want {
		t.Fatalf("the trimmed input is TOLD to the script: got %s want %s", f2[0].hash, want)
	}
	// the window itself: pure, bounded, the trace's head kept
	in := JSResultInput(FingerprintRequest{Status: "failed", Trace: big, Message: "boom big"})
	inputCap := script.Limits{}.WithDefaults().MaxInputBytes
	bare := JSResultInput(FingerprintRequest{Status: "failed"})
	if len(in) > inputCap || !strings.Contains(in, `"truncated":true`) ||
		!strings.Contains(in, "at Deep.Frame (d.ts:12)") || bare != `{"status":"failed"}` {
		t.Fatalf("the input window must fit the cap, keep the trace's head and flag the trim: %d bytes (bare %q)", len(in), bare)
	}
}
