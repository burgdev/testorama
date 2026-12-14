package triage

// breaker_tx_audit_test.go — the pins of fix-breaker-reset-deadlock: a
// manual breaker reset observed inside a write transaction is closed
// and audited only after that transaction has ended (the apply), never
// while the transaction holds the write pool's one connection.
//
//	W   the witness: the consumer and the park sweep on the REAL audit
//	    writer and the one-connection pool (a hang is the failure; run
//	    focused under a short -timeout alarm)
//	P2  the row is attempted only after the transaction ended
//	P3  a source scan: no call path from classifyAsyncSelection reaches
//	    the audit; both transaction holders run the apply
//	P4  one reset, one row (three legs)
//	P5  the failure law: a failed row never undoes the event

import (
	"bytes"
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

const brdProducer = "test:counter"

// brdEnv is the typed world with an async primary (plugin:counted over
// tripHook), a threshold of one and a frozen, steerable clock.
type brdEnv struct {
	*parkEnv
	base time.Time
	now  atomic.Int64 // ms; the injected clock
}

func newBrdEnv(t *testing.T) *brdEnv {
	t.Helper()
	e := &brdEnv{parkEnv: newParkEnv(t), base: time.UnixMilli(1700000000000)}
	e.now.Store(e.base.UnixMilli())
	old := nowFunc
	nowFunc = func() time.Time { return time.UnixMilli(e.now.Load()) }
	t.Cleanup(func() { nowFunc = old })
	e.ensureProject(t)
	e.setPolicy(t, "p1", `{"enabled":["plugin:counted","top","bottom"],"primary":"plugin:counted","fallback":"bottom"}`)
	calls := atomic.Int64{}
	e.svc.AttachFingerprintHooks([]FingerprintHook{&tripHook{calls: &calls, fail: true}})
	e.svc.cfg.DetectorBreakerThreshold = 1
	e.svc.cfg.DetectorBreakerCooldownMs = 60 * 60 * 1000
	// the producer reads down (a transient park), whatever the breaker says
	e.svc.setHookHealth(brdProducer, fpOutcomeError)
	return e
}

// advance moves the injected clock forward.
func (e *brdEnv) advance(d time.Duration) { e.now.Add(d.Milliseconds()) }

// trip opens the circuit (one failed batch, threshold one).
func (e *brdEnv) trip() {
	e.svc.breakerRecord(context.Background(), []string{defaultOrgID}, brdProducer, fpOutcomeError)
}

// reset writes the operator's manual reset row one minute after the trip.
func (e *brdEnv) reset(t *testing.T) {
	t.Helper()
	e.advance(time.Minute)
	if err := e.svc.WriteBreakerManualReset(context.Background(), "admin", defaultOrgID, brdProducer); err != nil {
		t.Fatal(err)
	}
}

func (e *brdEnv) isOpen() bool {
	e.svc.breakerMu.Lock()
	defer e.svc.breakerMu.Unlock()
	st := e.svc.breakers[breakKey{defaultOrgID, brdProducer}]
	return st != nil && st.open
}

// realAudit binds the REAL AuditWriter to the one-connection write pool.
func (e *brdEnv) realAudit(t *testing.T) {
	t.Helper()
	if n := e.d.Write.Stats().MaxOpenConnections; n != 1 {
		t.Fatalf("precondition: the write pool must hold ONE connection, has %d", n)
	}
	e.svc.Audit = auditThrough(auth.NewAuditWriter(dbqueries.NewRebind(e.d.Write, e.d.Rebind)))
}

func auditThrough(w *auth.AuditWriter) func(context.Context, string, string, string, any, any) {
	return func(ctx context.Context, actor, action, target string, before, after any) {
		w.Record(ctx, auth.AuditEntry{Actor: actor, Action: action, Target: target, Before: before, After: after})
	}
}

// event is the failed result's outbox event.
func (e *brdEnv) event(resultID, caseID string) outboxEvt {
	return outboxEvt{
		id: "e" + resultID, typ: "result.ingested", project: "p1", testRun: "l1", actor: "system",
		payload: `{"resultId":"` + resultID + `","caseId":"` + caseID + `","status":"failed"}`,
	}
}

// manualRows counts the persisted manual reset rows (read pool).
func (e *brdEnv) manualRows(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM audit_log WHERE action = 'detector.breaker.reset' AND new_value LIKE '%"manual"%'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// legConsumer arms leg 1: a tripped circuit, the operator's reset after
// the trip, one failed result waiting. The caller drives processResult.
func (e *brdEnv) legConsumer(t *testing.T) outboxEvt {
	t.Helper()
	e.seedResultFull(t, "bw1", "bwc1", "failed", "boom witness", "at W.Code (w.ts:1)")
	e.trip()
	e.reset(t)
	return e.event("bw1", "bwc1")
}

// legSweep arms leg 2: one result parked while the circuit is closed,
// then the trip and the reset; it answers the park row for the sweep.
func (e *brdEnv) legSweep(t *testing.T) fpParkRow {
	t.Helper()
	ctx := context.Background()
	e.seedResultFull(t, "bw2", "bwc2", "failed", "boom witness", "at W.Code (w.ts:2)")
	if err := e.consumer.processResult(ctx, e.event("bw2", "bwc2"), &overrideBatchCache{}); err != nil {
		t.Fatal(err)
	}
	p, ok := e.parkRow(t, "bw2", "plugin:counted")
	if !ok {
		t.Fatal("setup: the result must be parked (the producer reads down)")
	}
	e.trip()
	e.reset(t)
	return p
}

// TestBreakerResetOutsideTheTx — W, the witness. Each leg drives the
// Tx holder DIRECTLY (never pollOnce or parkSweepTick: their Tx-free
// probes can close the circuit first and mask the defect).
func TestBreakerResetOutsideTheTx(t *testing.T) {
	ctx := context.Background()

	t.Run("consumer", func(t *testing.T) {
		e := newBrdEnv(t)
		e.realAudit(t)
		ev := e.legConsumer(t)
		if err := e.consumer.processResult(ctx, ev, &overrideBatchCache{}); err != nil {
			t.Fatalf("processResult: %v", err)
		}
		if e.isOpen() {
			t.Fatal("the manual reset must have closed the circuit")
		}
		if n := e.manualRows(t); n != 1 {
			t.Fatalf("exactly one manual reset row, got %d", n)
		}
		if e.parkCount(t, "bw1", "plugin:counted") != 1 {
			t.Fatal("the event's own writes (the park row) must have committed")
		}
	})

	t.Run("sweep", func(t *testing.T) {
		e := newBrdEnv(t)
		e.realAudit(t)
		p := e.legSweep(t)
		if err := e.svc.resolveParkUnit(ctx, p); err != nil {
			t.Fatalf("resolveParkUnit: %v", err)
		}
		if e.isOpen() {
			t.Fatal("the manual reset must have closed the circuit")
		}
		if n := e.manualRows(t); n != 1 {
			t.Fatalf("exactly one manual reset row, got %d", n)
		}
		if a := e.parkAttempts(t, "bw2"); a != 1 {
			t.Fatalf("the sweep's own write (attempts) must have committed, got %d", a)
		}
	})
}

// TestBreakerResetRowAfterTheTx — P2: the row is attempted with the
// write pool idle and the Tx's own write already visible.
func TestBreakerResetRowAfterTheTx(t *testing.T) {
	ctx := context.Background()
	type seen struct {
		fired          int
		inUse          int
		writeVisibleOK bool
	}
	arm := func(e *brdEnv, visible func() bool) *seen {
		s := &seen{writeVisibleOK: true}
		e.svc.Audit = func(_ context.Context, _, action, _ string, _, _ any) {
			if action != "detector.breaker.reset" {
				return
			}
			s.fired++
			s.inUse += e.d.Write.Stats().InUse
			if !visible() {
				s.writeVisibleOK = false
			}
		}
		return s
	}
	check := func(t *testing.T, s *seen) {
		t.Helper()
		if s.fired != 1 {
			t.Fatalf("the reset row must be attempted once, fired %d", s.fired)
		}
		if s.inUse != 0 {
			t.Fatal("the row was attempted while the write pool held a connection (inside the Tx)")
		}
		if !s.writeVisibleOK {
			t.Fatal("the row was attempted before the Tx's own write was visible (the Tx had not committed)")
		}
	}

	t.Run("consumer", func(t *testing.T) {
		e := newBrdEnv(t)
		ev := e.legConsumer(t)
		s := arm(e, func() bool { return e.parkCount(t, "bw1", "plugin:counted") == 1 })
		if err := e.consumer.processResult(ctx, ev, &overrideBatchCache{}); err != nil {
			t.Fatal(err)
		}
		check(t, s)
	})
	t.Run("sweep", func(t *testing.T) {
		e := newBrdEnv(t)
		p := e.legSweep(t)
		s := arm(e, func() bool { return e.parkAttempts(t, "bw2") == 1 })
		if err := e.svc.resolveParkUnit(ctx, p); err != nil {
			t.Fatal(err)
		}
		check(t, s)
	})
}

// TestBreakerPathScan — P3: the call graph (direct calls by name, BFS,
// the package's non-test sources) from classifyAsyncSelection reaches
// no audit, and both Tx holders run the apply.
func TestBreakerPathScan(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	calls := map[string]map[string]bool{} // function name -> callee names
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range af.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			set := calls[fd.Name.Name]
			if set == nil {
				set = map[string]bool{}
				calls[fd.Name.Name] = set
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				ce, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch fn := ce.Fun.(type) {
				case *ast.Ident:
					set[fn.Name] = true
				case *ast.SelectorExpr:
					set[fn.Sel.Name] = true
				}
				return true
			})
		}
	}
	forbidden := map[string]bool{"auditf": true, "breakerAudit": true, "breakerClose": true, "breakerApplyResets": true}
	seen := map[string]string{"classifyAsyncSelection": ""}
	queue := []string{"classifyAsyncSelection"}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		var next []string
		for c := range calls[cur] {
			next = append(next, c)
		}
		sort.Strings(next)
		for _, c := range next {
			if forbidden[c] {
				t.Errorf("classifyAsyncSelection reaches %s (via %s): a row written inside a Tx waits for the connection the Tx holds",
					c, chainOf(seen, cur))
			}
			if _, ok := seen[c]; !ok {
				seen[c] = cur
				queue = append(queue, c)
			}
		}
	}
	for _, holder := range []string{"processResult", "resolveParkUnitTx"} {
		if !calls[holder]["breakerApplyResets"] {
			t.Errorf("%s must run breakerApplyResets once its Tx has ended", holder)
		}
	}
}

func chainOf(seen map[string]string, at string) string {
	var chain []string
	for at != "" {
		chain = append([]string{at}, chain...)
		at = seen[at]
	}
	return strings.Join(chain, " -> ")
}

// TestBreakerOneResetOneRow — P4, the compare-and-set: three legs, each
// observing the reset inside a Tx (the Tx stays open across the
// interleaved step, as in production), a fake hook recording the rows.
func TestBreakerOneResetOneRow(t *testing.T) {
	ctx := context.Background()
	type rec struct{ paths []string }
	setup := func(t *testing.T) (*brdEnv, *rec) {
		e := newBrdEnv(t)
		r := &rec{}
		e.svc.Audit = func(_ context.Context, _, action, _ string, _, after any) {
			if action != "detector.breaker.reset" {
				return
			}
			p := "?"
			if m, ok := after.(map[string]any); ok {
				p, _ = m["path"].(string)
			}
			r.paths = append(r.paths, p)
		}
		e.trip()
		e.reset(t)
		return e, r
	}
	observeInTx := func(t *testing.T, e *brdEnv, between func()) {
		t.Helper()
		tx, err := e.d.Write.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if e.svc.breakerObserve(ctx, tx, defaultOrgID, brdProducer) {
			t.Fatal("a reset newer than the trip reads not-blocked")
		}
		if between != nil {
			between()
		}
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}
		e.svc.breakerApplyResets(ctx)
	}
	count := func(r *rec, path string) int {
		n := 0
		for _, p := range r.paths {
			if p == path {
				n++
			}
		}
		return n
	}

	t.Run("a-two-observers-one-row", func(t *testing.T) {
		e, r := setup(t)
		observeInTx(t, e, func() {
			if e.svc.breakerBlocks(ctx, e.d.Read, defaultOrgID, brdProducer) {
				t.Fatal("the Tx-free probe reads closed")
			}
		})
		if n := count(r, "manual"); n != 1 || len(r.paths) != 1 {
			t.Fatalf("one reset, one row: got %v", r.paths)
		}
		if e.isOpen() {
			t.Fatal("the circuit must be closed")
		}
	})
	t.Run("b-auto-reset-between", func(t *testing.T) {
		e, r := setup(t)
		observeInTx(t, e, func() {
			e.svc.breakerRecord(ctx, []string{defaultOrgID}, brdProducer, fpOutcomeOK)
		})
		if count(r, "manual") != 0 || count(r, "auto") != 1 {
			t.Fatalf("the auto row only, got %v", r.paths)
		}
		if e.isOpen() {
			t.Fatal("the circuit must be closed")
		}
	})
	t.Run("c-retrip-between", func(t *testing.T) {
		e, r := setup(t)
		observeInTx(t, e, func() {
			e.advance(time.Minute)
			e.svc.breakerRecord(ctx, []string{defaultOrgID}, brdProducer, fpOutcomeError)
		})
		if len(r.paths) != 0 {
			t.Fatalf("a re-tripped circuit gets no reset row, got %v", r.paths)
		}
		if !e.isOpen() {
			t.Fatal("the re-tripped circuit must stay open")
		}
	})
}

// TestBreakerResetRowFailureLaw — P5: the real writer over a CLOSED
// pool. The event still succeeds, its rows stand, the circuit is
// closed, and the failure is logged naming the action. Not parallel:
// it swaps the process's default logger, which NewAuditWriter captures.
func TestBreakerResetRowFailureLaw(t *testing.T) {
	ctx := context.Background()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	dead, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "dead.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := dead.Close(); err != nil {
		t.Fatal(err)
	}
	writer := auth.NewAuditWriter(dbqueries.NewRebind(dead.Write, dead.Rebind))

	e := newBrdEnv(t)
	ev := e.legConsumer(t)
	e.svc.Audit = auditThrough(writer)
	if err := e.consumer.processResult(ctx, ev, &overrideBatchCache{}); err != nil {
		t.Fatalf("a failed reset row must not fail the event: %v", err)
	}
	if e.parkCount(t, "bw1", "plugin:counted") != 1 {
		t.Fatal("the event's rows must stand")
	}
	if e.isOpen() {
		t.Fatal("the close stands though its row failed")
	}
	if got := buf.String(); !strings.Contains(got, "audit: write failed") || !strings.Contains(got, "detector.breaker.reset") {
		t.Fatalf("the failure must be logged naming the action, log: %q", got)
	}
}
