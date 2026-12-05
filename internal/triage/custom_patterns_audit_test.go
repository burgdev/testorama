package triage

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// openspec fix-pattern-save-deadlock, pins P2 to P5 (P1 is the server's
// witness TestDefectD0AbsorbAttach, its file unchanged).
//
// THE LAW. A pattern save that narrows holds the SQLite write pool's one
// connection in its Tx; every `defect.fingerprint_claim.release` audit
// row of that save is collected inside the Tx and written AFTER the
// commit, before the save's summary row, with its shape unchanged. A row
// whose write fails is logged and lost, never the save.

const (
	psdMsg    = "boom narrowing fixed"
	psdNarrow = `narrow\.code\.second`
	psdReason = "custom pattern narrowing split the shape off"
)

// psdRow is one audit hook call as the pins read it.
type psdRow struct {
	actor, action, target string
	before, after         map[string]any
}

// psdRec records every hook call in order; onRelease runs at the first
// release row, from inside the hook (P2's reader).
type psdRec struct {
	mu        sync.Mutex
	rows      []psdRow
	onRelease func(psdRow)
	fired     bool
}

func psdMap(v any) map[string]any {
	b, _ := json.Marshal(v)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return m
}

func (r *psdRec) hook(_ context.Context, actor, action, target string, before, after any) {
	row := psdRow{actor: actor, action: action, target: target, before: psdMap(before), after: psdMap(after)}
	r.mu.Lock()
	r.rows = append(r.rows, row)
	first := action == "defect.fingerprint_claim.release" && !r.fired
	if first {
		r.fired = true
	}
	cb := r.onRelease
	r.mu.Unlock()
	if first && cb != nil {
		cb(row)
	}
}

func (r *psdRec) reset() {
	r.mu.Lock()
	r.rows, r.fired = nil, false
	r.mu.Unlock()
}

func (r *psdRec) of(action string) []psdRow {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []psdRow
	for _, row := range r.rows {
		if row.action == action {
			out = append(out, row)
		}
	}
	return out
}

func (r *psdRec) index(action string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, row := range r.rows {
		if row.action == action {
			return i
		}
	}
	return -1
}

// psdWorld is the narrowing fixture: the defect D (confirmed from shape
// A), a wildcard-trace replace custom targeting it (the override verb's),
// shape B riding the wildcard. A narrowing of D's trace then splits B off
// and releases B's claims on D. withSource adds a second defect S with
// its own override (the merge leg's source).
type psdWorld struct {
	e      *matchEnv
	rec    *psdRec
	d      *Defect
	s      *Defect
	custom string // the wildcard custom's id (targets D)
}

func newPSDWorld(t *testing.T, withSource bool) *psdWorld {
	t.Helper()
	e := newMatchEnv(t)
	ctx := context.Background()
	rec := &psdRec{}
	traceA := "at Narrow.Code.first (n.ts:1)\nat Narrow.Code.second (n.ts:2)"
	traceB := "at Narrow.Code.first (n.ts:1)\nat Totally.Else (t.ts:9)"

	e.seedResultFull(t, "r1", "c1", "failed", psdMsg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, psdMsg)
	awaitRetriage(t, e.svc, d.ID)
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, psdMsg, "", ""); err != nil {
		t.Fatal(err)
	}
	awaitRetriage(t, e.svc, d.ID)
	e.seedResultFull(t, "r2", "c2", "failed", psdMsg, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("the wildcard must cover both shapes: occurrences=%d, want 2", got)
	}
	w := &psdWorld{e: e, rec: rec, d: d}
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT id FROM custom_patterns WHERE project_id = 'p1' AND target_defect_id = ? AND active = 1`), d.ID).Scan(&w.custom); err != nil {
		t.Fatal(err)
	}
	if withSource {
		e.seedResultFull(t, "r3", "c3", "failed", "boom source other", "at Other.Code.c (o.ts:3)")
		e.poll(t)
		sgS := e.openFingerprintSuggestion(t)
		if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgS.ID, "", "", ""); err != nil {
			t.Fatal(err)
		}
		w.s = e.defectByTitle(t, "boom source other")
		awaitRetriage(t, e.svc, w.s.ID)
		if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", w.s.ID, "boom source other", `other\.code\.c`, ""); err != nil {
			t.Fatal(err)
		}
		awaitRetriage(t, e.svc, w.s.ID)
		// THE DRIFT: D's custom pair is narrowed out of band (the pair the
		// merge's broaden reads), so shape B, still attached to D by the
		// old wildcard, is no longer claimed by the merged union: the
		// broaden's narrowing splits it off and releases its claims.
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`UPDATE custom_patterns SET trace_re = ? WHERE id = ?`), psdNarrow, w.custom); err != nil {
			t.Fatal(err)
		}
	}
	e.svc.Audit = rec.hook
	return w
}

// claimsOf answers D's registry claims as "fpType|fingerprint".
func (w *psdWorld) claimsOf(t *testing.T, defectID string) map[string]bool {
	t.Helper()
	rows, err := w.e.d.Read.QueryContext(context.Background(), w.e.d.Rebind(
		`SELECT fp_type, fingerprint FROM defect_fingerprint_aliases WHERE project_id = 'p1' AND defect_id = ?`), defectID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var ty, fp string
		if err := rows.Scan(&ty, &fp); err != nil {
			t.Fatal(err)
		}
		out[ty+"|"+fp] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// psdLeg is one entry point's save: it runs the narrowing save and names
// the summary row's action, the defect the rows target, and where the
// summary carries its released count ("" = it carries none).
type psdLeg struct {
	name        string
	withSource  bool
	summary     string
	releasedKey string
	run         func(t *testing.T, w *psdWorld)
}

func psdLegs() []psdLeg {
	ctx := context.Background()
	return []psdLeg{
		{name: "SavePatternOverride", summary: "defect.pattern_override", releasedKey: "claimsReleased",
			run: func(t *testing.T, w *psdWorld) {
				if _, err := w.e.svc.SavePatternOverride(ctx, "human", "p1", w.d.ID, psdMsg, psdNarrow, ""); err != nil {
					t.Fatal(err)
				}
			}},
		{name: "CreateCustomPattern", summary: "pattern.create", releasedKey: "released",
			run: func(t *testing.T, w *psdWorld) {
				if _, err := w.e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
					MessageRe: strPtr(psdMsg), TraceRe: strPtr(psdNarrow), TargetDefectID: strPtr(w.d.ID),
					Mode: strPtr(ModeReplace), ConfirmBreadth: true}); err != nil {
					t.Fatal(err)
				}
			}},
		{name: "UpdateCustomPattern", summary: "pattern.update", releasedKey: "released",
			run: func(t *testing.T, w *psdWorld) {
				if _, err := w.e.svc.UpdateCustomPattern(ctx, "human", "p1", w.custom, CustomPatternInput{
					TraceRe: strPtr(psdNarrow), ConfirmBreadth: true}); err != nil {
					t.Fatal(err)
				}
			}},
		{name: "AcceptPluginRule", summary: "pattern.accept", releasedKey: "released",
			run: func(t *testing.T, w *psdWorld) {
				w.e.book(t, "acme", prop("k1", psdMsg, psdNarrow))
				id := w.e.ruleID(t, "acme", "k1")
				w.rec.reset() // the booking's rows are not the accept's
				if _, err := w.e.svc.AcceptPluginRule(ctx, "developer", "p1", id, CustomPatternInput{
					TargetDefectID: strPtr(w.d.ID), Mode: strPtr(ModeReplace), ConfirmBreadth: true}); err != nil {
					t.Fatal(err)
				}
			}},
		// The merge's broaden: the union of D's (drifted) pair and S's
		// pair no longer claims shape B, so the broaden's narrowing splits
		// it off. The drift is set by a direct UPDATE (the fixture's one
		// out-of-band write: a save made before fix-pattern-update-order
		// could leave it behind; UpdateCustomPattern now narrows honestly),
		// and the merge's own union never narrows a pair it was read from.
		{name: "MergeDefects", withSource: true, summary: "defect.merge", releasedKey: "",
			run: func(t *testing.T, w *psdWorld) {
				if _, err := w.e.svc.MergeDefects(ctx, "human", "p1", w.s.ID, w.d.ID, "", false); err != nil {
					t.Fatal(err)
				}
			}},
	}
}

// TestPatternSaveReleaseRowsAfterCommit is P3: one leg per entry point,
// every leg releasing at least one claim. One row per claim the
// narrowing deleted, with the shape of the old in-Tx row, before exactly
// one summary row.
func TestPatternSaveReleaseRowsAfterCommit(t *testing.T) {
	for _, leg := range psdLegs() {
		t.Run(leg.name, func(t *testing.T) {
			w := newPSDWorld(t, leg.withSource)
			before := w.claimsOf(t, w.d.ID)
			w.rec.reset()
			leg.run(t, w)

			rows := w.rec.of("defect.fingerprint_claim.release")
			if len(rows) == 0 {
				t.Fatalf("the leg released no claim row (a leg with zero rows proves nothing): %+v", w.rec.rows)
			}
			seen := map[string]bool{}
			for _, r := range rows {
				fp, _ := r.before["fingerprint"].(string)
				ty, _ := r.before["fpType"].(string)
				key := ty + "|" + fp
				if fp == "" || ty == "" || len(r.before) != 2 {
					t.Fatalf("the before state is {fingerprint, fpType}: %+v", r.before)
				}
				if seen[key] {
					t.Fatalf("one row per claim: %s twice", key)
				}
				seen[key] = true
				if !before[key] {
					t.Fatalf("a row for a claim D never held: %s", key)
				}
				if r.target != "defect:"+w.d.ID {
					t.Fatalf("the target is defect:<id>: %q", r.target)
				}
				if r.actor != psdActor(leg) {
					t.Fatalf("the actor is the save's: %q", r.actor)
				}
				if len(r.after) != 1 || r.after["reason"] != psdReason {
					t.Fatalf("the after state is the reason: %+v", r.after)
				}
			}
			// the summary: exactly one, after every release row
			if got := len(w.rec.of(leg.summary)); got != 1 {
				t.Fatalf("exactly one %s row, got %d", leg.summary, got)
			}
			sum := w.rec.index(leg.summary)
			w.rec.mu.Lock()
			for i, r := range w.rec.rows {
				if r.action == "defect.fingerprint_claim.release" && i > sum {
					t.Fatalf("the release rows precede the summary row: release at %d, summary at %d", i, sum)
				}
			}
			w.rec.mu.Unlock()
			if leg.releasedKey != "" {
				s := w.rec.of(leg.summary)[0]
				n, _ := s.after[leg.releasedKey].(float64)
				if int(n) < len(rows) {
					t.Fatalf("the summary's %s=%v is below the %d release rows", leg.releasedKey, s.after[leg.releasedKey], len(rows))
				}
			}
		})
	}
}

func psdActor(l psdLeg) string {
	if l.name == "AcceptPluginRule" {
		return "developer"
	}
	return "human"
}

// TestPatternSaveReleaseAuditSeesTheCommit is P2: when the hook fires
// for the release action, a reader on the READ pool already sees the
// committed save (the claim gone, the pattern carrying the new pair). The
// hook is a fake, so the audit placed inside the Tx fails this in
// milliseconds instead of hanging.
func TestPatternSaveReleaseAuditSeesTheCommit(t *testing.T) {
	w := newPSDWorld(t, false)
	ctx := context.Background()
	var seen bool
	var claimGone, patternNew bool
	w.rec.onRelease = func(r psdRow) {
		seen = true
		var n int
		if err := w.e.d.Read.QueryRowContext(ctx, w.e.d.Rebind(
			`SELECT COUNT(*) FROM defect_fingerprint_aliases WHERE project_id = 'p1' AND defect_id = ? AND fp_type = ? AND fingerprint = ?`),
			w.d.ID, r.before["fpType"], r.before["fingerprint"]).Scan(&n); err != nil {
			t.Error(err)
			return
		}
		claimGone = n == 0
		var trace string
		if err := w.e.d.Read.QueryRowContext(ctx, w.e.d.Rebind(
			`SELECT trace_re FROM custom_patterns WHERE id = ?`), w.custom).Scan(&trace); err != nil {
			t.Error(err)
			return
		}
		patternNew = trace == psdNarrow
	}
	w.rec.reset()
	if _, err := w.e.svc.SavePatternOverride(ctx, "human", "p1", w.d.ID, psdMsg, psdNarrow, ""); err != nil {
		t.Fatal(err)
	}
	if !seen {
		t.Fatal("the release hook never fired")
	}
	if !claimGone || !patternNew {
		t.Fatalf("the release audit fired before the save was visible to a reader: claimGone=%v patternNew=%v", claimGone, patternNew)
	}
}

// TestPatternSaveSurvivesAFailedAudit is P4: the REAL AuditWriter on a
// closed pool is the hook. The save still answers success with its rows
// committed; the loss is loud: `audit: write failed` with the action
// named. NewAuditWriter captures slog.Default() when built, so the
// default is set BEFORE the writer is built; the test is not parallel.
func TestPatternSaveSurvivesAFailedAudit(t *testing.T) {
	w := newPSDWorld(t, false)
	ctx := context.Background()

	var buf strings.Builder
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	dead, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "dead-audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	writer := auth.NewAuditWriter(dbqueries.NewRebind(dead.Write, dead.Rebind))
	if err := dead.Close(); err != nil {
		t.Fatal(err)
	}
	w.e.svc.Audit = func(ctx context.Context, actor, action, target string, before, after any) {
		writer.Record(ctx, auth.AuditEntry{Actor: actor, Action: action, Target: target, Before: before, After: after})
	}

	out, err := w.e.svc.SavePatternOverride(ctx, "human", "p1", w.d.ID, psdMsg, psdNarrow, "")
	if err != nil {
		t.Fatalf("a failed audit must never fail the save: %v", err)
	}
	if out.Detached != 1 || out.ClaimsReleased < 1 {
		t.Fatalf("the save stands with its split: %+v", out)
	}
	var trace string
	if err := w.e.d.Read.QueryRowContext(ctx, w.e.d.Rebind(
		`SELECT trace_re FROM custom_patterns WHERE id = ?`), w.custom).Scan(&trace); err != nil || trace != psdNarrow {
		t.Fatalf("the pattern row is committed: trace=%q err=%v", trace, err)
	}
	if got := w.e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'`, w.d.ID); got != 1 {
		t.Fatalf("the split is committed: %d match occurrences left on D, want 1", got)
	}
	log := buf.String()
	for _, action := range []string{"defect.fingerprint_claim.release", "defect.pattern_override"} {
		if !strings.Contains(log, "audit: write failed") || !strings.Contains(log, "action="+action) {
			t.Fatalf("the lost %s row must be logged loudly with its action:\n%s", action, log)
		}
	}
}

// TestNoAuditInsideAnOpenTx is P5: a source scan of the package's
// non-test files. An `s.auditf` (or `s.auditReleasedClaims`) call is legal only when the function
// holds no Tx at that point (none received, none begun yet) or after the Commit of the Tx
// in scope. Lexical, one function at a time: a callee's audit is out of
// reach (the breaker path is the sibling change's).
func TestNoAuditInsideAnOpenTx(t *testing.T) {
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	var bad []string
	calls := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			// openFrom is where the function's Tx opens: its start for a Tx
			// received, the BeginTx call's position for one begun here.
			openFrom := token.NoPos
			if fn.Type.Params != nil {
				for _, p := range fn.Type.Params.List {
					if star, ok := p.Type.(*ast.StarExpr); ok {
						if sel, ok := star.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Tx" {
							openFrom = fn.Pos()
						}
					}
				}
			}
			var commits, audits []token.Pos
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				switch sel.Sel.Name {
				case "BeginTx", "Begin":
					if openFrom == token.NoPos || call.Pos() < openFrom {
						openFrom = call.Pos()
					}
				case "Commit":
					commits = append(commits, call.Pos())
				case "auditf", "auditReleasedClaims":
					audits = append(audits, call.Pos())
				}
				return true
			})
			for _, a := range audits {
				calls++
				if openFrom == token.NoPos || a < openFrom {
					continue // no Tx held at that point
				}
				after := false
				for _, c := range commits {
					if c > openFrom && c < a {
						after = true
					}
				}
				if !after {
					bad = append(bad, fset.Position(a).String()+" in "+fn.Name.Name)
				}
			}
		}
	}
	if calls == 0 {
		t.Fatal("the scan found no s.auditf call at all: the scan itself is broken")
	}
	if len(bad) > 0 {
		t.Fatalf("s.auditf while a Tx is open in its function (the write pool's one connection is awaited twice):\n  %s",
			strings.Join(bad, "\n  "))
	}
}
