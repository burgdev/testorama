package notify

// router_serialize_test.go — concurrency, barrier, and deadlock-freedom
// pins for fix-notify-router-pass-serialize (P1–P5). Every test is
// parallel-safe with its own SQLite database and Router instance.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

func TestMain(m *testing.M) {
	code := m.Run()
	if err := dbtemplate.Remove(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

// newSerializeFixture builds an isolated fixture backed by a byte-copy of
// the binary's once-migrated SQLite template so parallel subtests do not
// pay per-test migration overhead under -race.
func newSerializeFixture(t *testing.T) *fixture {
	t.Helper()
	path := dbtemplate.Copy(t, t.TempDir(), "notify-serialize.db")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	f := &fixture{
		t:         t,
		store:     NewStore(d),
		db:        d,
		deliverer: &stubDeliverer{mode: map[string]string{}},
		audit:     &auditRec{},
		now:       time.Date(2025, 6, 5, 14, 0, 0, 0, time.Local),
	}
	f.store.now = func() int64 { return f.now.UnixMilli() }
	f.router = NewRouter(f.store, f.deliverer, f.audit.record, RouterOptions{Now: func() time.Time { return f.now }})
	return f
}

const serializeSafetyBound = 5 * time.Second

// holderGateDeliverer coordinates the non-deadlocking holder-gate
// handshake across P1, P3, and P4:
//   - Call 1 enters Deliver, increments inFlight, touches raceHits
//     (unsynchronized so any unlocked overlap trips -race), closes
//     firstEntered, and waits on release.
//   - Any concurrent overlapping call (mutant with dropped passMu)
//     drives maxInFlight to 2, touches raceHits (-race), closes
//     secondEntered, and returns immediately without blocking.
//   - Subsequent serialized calls after release touch raceHits under
//     Router.passMu's happens-before edge and return cleanly.
type holderGateDeliverer struct {
	firstEntered  chan struct{}
	secondEntered chan struct{}
	release       chan struct{}
	secondOnce    sync.Once

	inFlight    atomic.Int32
	maxInFlight atomic.Int32
	deliverCnt  atomic.Int32

	// raceHits is intentionally unsynchronized: Router.passMu provides
	// the sole happens-before edge between concurrent entrypoints.
	raceHits int
}

func newHolderGateDeliverer() *holderGateDeliverer {
	return &holderGateDeliverer{
		firstEntered:  make(chan struct{}),
		secondEntered: make(chan struct{}),
		release:       make(chan struct{}),
	}
}

func (d *holderGateDeliverer) Deliver(_ context.Context, _ string, _ Delivery) (Ack, error) {
	cur := d.inFlight.Add(1)
	for {
		prev := d.maxInFlight.Load()
		if cur <= prev || d.maxInFlight.CompareAndSwap(prev, cur) {
			break
		}
	}
	n := d.deliverCnt.Add(1)
	if n == 1 {
		close(d.firstEntered)
		<-d.release
		// Touch raceHits AFTER release (no happens-before from an
		// overlapping waiter's write below unless Router.passMu
		// serialized the two calls).
		d.raceHits++
	} else {
		if cur > 1 {
			d.secondOnce.Do(func() { close(d.secondEntered) })
		}
		d.raceHits++
	}
	d.inFlight.Add(-1)
	return Ack{Accepted: true, Detail: "ok"}, nil
}

// goroutineParkedOnMutex reports whether any goroutine is currently
// blocked inside sync.Mutex.Lock on mu's exact pointer address.
func goroutineParkedOnMutex(mu *sync.Mutex) bool {
	addr := fmt.Sprintf("%p", mu)
	buf := make([]byte, 64<<10)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, len(buf)*2)
	}
	for _, block := range strings.Split(string(buf), "\n\n") {
		if !strings.Contains(block, "[sync.Mutex.Lock") {
			continue
		}
		if strings.Contains(block, addr) {
			return true
		}
	}
	return false
}

// runSerializedPair starts entry1, waits until it pauses inside Deliver
// holding r.passMu, then starts entry2 and releases entry1 once entry2
// is either observed parked on r.passMu (serialized) or enters Deliver
// / returns early (unlocked overlap). Returns overlapped=true if entry2
// did not serialize behind entry1.
func runSerializedPair(
	t *testing.T,
	r *Router,
	gate *holderGateDeliverer,
	entry1 func(context.Context) error,
	entry2 func(context.Context) error,
) (overlapped bool) {
	t.Helper()
	g1Done := make(chan error, 1)
	go func() { g1Done <- entry1(context.Background()) }()

	select {
	case <-gate.firstEntered:
	case err := <-g1Done:
		t.Fatalf("first entrypoint returned before reaching Deliver: %v", err)
	case <-time.After(serializeSafetyBound):
		t.Fatal("timed out waiting for first entrypoint to enter Deliver")
	}

	g2Done := make(chan error, 1)
	go func() { g2Done <- entry2(context.Background()) }()

	deadline := time.NewTimer(serializeSafetyBound)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()

	g2Finished := false
	for !overlapped {
		runtime.Gosched()
		select {
		case <-gate.secondEntered:
			overlapped = true
			continue
		case err := <-g2Done:
			g2Finished = true
			if err != nil {
				t.Errorf("second entrypoint returned early with error while first held Deliver: %v", err)
			}
			overlapped = true
			continue
		default:
		}
		if goroutineParkedOnMutex(&r.passMu) {
			break
		}
		select {
		case <-gate.secondEntered:
			overlapped = true
		case err := <-g2Done:
			g2Finished = true
			if err != nil {
				t.Errorf("second entrypoint returned early with error while first held Deliver: %v", err)
			}
			overlapped = true
		case <-tick.C:
		case <-deadline.C:
			close(gate.release)
			t.Fatal("timed out waiting for second entrypoint to park on passMu or overlap")
		}
	}

	close(gate.release)

	select {
	case err := <-g1Done:
		if err != nil {
			t.Errorf("first entrypoint error: %v", err)
		}
	case <-time.After(serializeSafetyBound):
		t.Fatal("timed out waiting for first entrypoint to finish after release")
	}

	if !g2Finished {
		select {
		case err := <-g2Done:
			if err != nil {
				t.Errorf("second entrypoint error: %v", err)
			}
		case <-time.After(serializeSafetyBound):
			t.Fatal("timed out waiting for second entrypoint to finish after release")
		}
	}
	return overlapped
}

func countAuditAction(a *auditRec, action string) int {
	n := 0
	for _, row := range a.actions() {
		if strings.HasPrefix(row, action+" ") {
			n++
		}
	}
	return n
}

// P1: concurrent Pass vs Pass on one detector.generation.activated event
// (1 visible owner sub + 1 invisible dev sub, the precut9 shape) must
// serialize so delivery and audit happen exactly once and cursor advances.
// Mutant M1 (drop passMu from Pass) reds 100% via barrier overlap + -race.
func TestRouterSerializeConcurrentPass(t *testing.T) {
	t.Parallel()
	f := newSerializeFixture(t)
	gate := newHolderGateDeliverer()
	f.router = NewRouter(f.store, gate, f.audit.record, RouterOptions{
		Now: func() time.Time { return f.now },
		Visible: func(_ context.Context, audience, _, _, _ string) (bool, error) {
			return audience == "user:owner", nil
		},
	})
	f.sub("user:owner", EventGenerationActivated, "chan.ok", DigestImmediate, "")
	f.sub("user:dev", EventGenerationActivated, "chan.ok", DigestImmediate, "")
	insertEvent(t, f.db, "e1", EventGenerationActivated, "", "", `{"tier":"project"}`)

	overlapped := runSerializedPair(t, f.router, gate, f.router.Pass, f.router.Pass)
	if overlapped {
		t.Errorf("concurrent Pass overlapped inside Deliver (maxInFlight=%d)", gate.maxInFlight.Load())
	}
	if got := gate.maxInFlight.Load(); got != 1 {
		t.Errorf("maxInFlight = %d, want 1", got)
	}
	if got := gate.deliverCnt.Load(); got != 1 {
		t.Errorf("deliverCalls = %d, want 1", got)
	}
	if got := gate.raceHits; got != 1 {
		t.Errorf("raceHits = %d, want 1", got)
	}
	if got := countAuditAction(f.audit, AuditSent); got != 1 {
		t.Errorf("AuditSent = %d, want 1", got)
	}
	if got := countAuditAction(f.audit, AuditSkipped); got != 1 {
		t.Errorf("AuditSkipped = %d, want 1", got)
	}
	cur, err := f.store.Cursor(context.Background())
	if err != nil {
		t.Fatalf("cursor: %v", err)
	}
	if cur != "e1" {
		t.Errorf("cursor = %q, want e1", cur)
	}
	// Follow-up Pass delivers nothing.
	if err := f.router.Pass(context.Background()); err != nil {
		t.Fatalf("follow-up Pass: %v", err)
	}
	if got := gate.deliverCnt.Load(); got != 1 {
		t.Errorf("follow-up Pass redelivered: deliverCalls = %d, want 1", got)
	}
}

// P2: Pass with both a due DigestPerRun batch and a due bucketHeld batch
// finishes promptly without self-deadlock, delivers both once, and clears
// notify_digest rows. Mutant M2 (Pass calling locking FlushPerRun or
// FlushHeld) self-deadlocks immediately and fails the bounded deadline.
func TestRouterPassFlushesInternalWithoutDeadlock(t *testing.T) {
	t.Parallel()
	f := newSerializeFixture(t)
	perRunSub := f.sub("group:qa", "testrun.finished", "chan.perrun", DigestPerRun, "")
	heldSub := f.sub("user:ops", "defect.created", "chan.held", DigestImmediate, "")

	insertRun(t, f.db, "p1", "r1", "finished")
	if err := f.store.BufferDigest(context.Background(), perRunSub.ID, DigestPerRun,
		Event{ID: "e1", Type: "testrun.finished", ProjectID: "p1", TestRunID: "r1"}); err != nil {
		t.Fatalf("buffer per-run: %v", err)
	}
	if err := f.store.BufferDigest(context.Background(), heldSub.ID, bucketHeld,
		Event{ID: "e2", Type: "defect.created", ProjectID: "p1"}); err != nil {
		t.Fatalf("buffer held: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- f.router.Pass(context.Background()) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Pass: %v", err)
		}
	case <-time.After(serializeSafetyBound):
		t.Fatal("Pass self-deadlocked invoking internal per-run/held flush")
	}

	if got := f.deliverer.count("chan.perrun"); got != 1 {
		t.Errorf("per-run deliveries = %d, want 1", got)
	}
	if got := f.deliverer.count("chan.held"); got != 1 {
		t.Errorf("held deliveries = %d, want 1", got)
	}
	if got := countAuditAction(f.audit, AuditSent); got != 2 {
		t.Errorf("AuditSent = %d, want 2", got)
	}
	perRunDue, err := f.store.PerRunDueBatches(context.Background())
	if err != nil {
		t.Fatalf("PerRunDueBatches: %v", err)
	}
	if len(perRunDue) != 0 {
		t.Errorf("per-run rows remain after Pass: %d", len(perRunDue))
	}
	heldDue, err := f.store.HeldBatches(context.Background())
	if err != nil {
		t.Fatalf("HeldBatches: %v", err)
	}
	if len(heldDue) != 0 {
		t.Errorf("held rows remain after Pass: %d", len(heldDue))
	}
}

// P3: (a) concurrent Pass and FlushDaily serialize in both entry orders
// without overlap; (b) concurrent FlushDaily vs FlushDaily delivers and
// audits once and deletes rows. Mutant M3 (drop passMu from FlushDaily)
// reds both subtests 100%.
func TestRouterSerializeFlushDaily(t *testing.T) {
	t.Parallel()

	t.Run("Pass_then_FlushDaily", func(t *testing.T) {
		t.Parallel()
		testPassVsFlushDaily(t, true)
	})
	t.Run("FlushDaily_then_Pass", func(t *testing.T) {
		t.Parallel()
		testPassVsFlushDaily(t, false)
	})
	t.Run("FlushDaily_vs_FlushDaily", func(t *testing.T) {
		t.Parallel()
		f := newSerializeFixture(t)
		gate := newHolderGateDeliverer()
		f.router = NewRouter(f.store, gate, f.audit.record, RouterOptions{Now: func() time.Time { return f.now }})
		sub := f.sub("group:qa", WildcardEvent, "chan.ok", DigestDaily, "")
		f.now = time.Date(2025, 6, 4, 14, 0, 0, 0, time.Local)
		if err := f.store.BufferDigest(context.Background(), sub.ID, DigestDaily,
			Event{ID: "e1", Type: "testrun.finished", ProjectID: "p1", TestRunID: "r1"}); err != nil {
			t.Fatalf("buffer daily: %v", err)
		}
		f.now = time.Date(2025, 6, 5, 14, 0, 0, 0, time.Local)

		overlapped := runSerializedPair(t, f.router, gate, f.router.FlushDaily, f.router.FlushDaily)
		if overlapped {
			t.Errorf("concurrent FlushDaily overlapped inside Deliver (maxInFlight=%d)", gate.maxInFlight.Load())
		}
		if got := gate.maxInFlight.Load(); got != 1 {
			t.Errorf("maxInFlight = %d, want 1", got)
		}
		if got := gate.deliverCnt.Load(); got != 1 {
			t.Errorf("deliverCalls = %d, want 1", got)
		}
		if got := gate.raceHits; got != 1 {
			t.Errorf("raceHits = %d, want 1", got)
		}
		if got := countAuditAction(f.audit, AuditSent); got != 1 {
			t.Errorf("AuditSent = %d, want 1", got)
		}
		due, err := f.store.DailyDueBatches(context.Background(), f.router.dayStart())
		if err != nil {
			t.Fatalf("DailyDueBatches: %v", err)
		}
		if len(due) != 0 {
			t.Errorf("daily rows remain after FlushDaily: %d", len(due))
		}
	})
}

func testPassVsFlushDaily(t *testing.T, passFirst bool) {
	t.Helper()
	f := newSerializeFixture(t)
	gate := newHolderGateDeliverer()
	f.router = NewRouter(f.store, gate, f.audit.record, RouterOptions{Now: func() time.Time { return f.now }})
	f.sub("user:imm", "testrun.finished", "chan.ok", DigestImmediate, "")
	dailySub := f.sub("group:qa", "defect.created", "chan.ok", DigestDaily, "")

	f.now = time.Date(2025, 6, 4, 14, 0, 0, 0, time.Local)
	if err := f.store.BufferDigest(context.Background(), dailySub.ID, DigestDaily,
		Event{ID: "e0", Type: "defect.created", ProjectID: "p1"}); err != nil {
		t.Fatalf("buffer daily: %v", err)
	}
	f.now = time.Date(2025, 6, 5, 14, 0, 0, 0, time.Local)
	insertRun(t, f.db, "p1", "r1", "finished")
	insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"failed"}`)

	entry1, entry2 := f.router.FlushDaily, f.router.Pass
	if passFirst {
		entry1, entry2 = f.router.Pass, f.router.FlushDaily
	}
	overlapped := runSerializedPair(t, f.router, gate, entry1, entry2)
	if overlapped {
		t.Errorf("Pass vs FlushDaily overlapped inside Deliver (passFirst=%v, maxInFlight=%d)",
			passFirst, gate.maxInFlight.Load())
	}
	if got := gate.maxInFlight.Load(); got != 1 {
		t.Errorf("maxInFlight = %d, want 1", got)
	}
	if got := gate.deliverCnt.Load(); got != 2 {
		t.Errorf("deliverCalls = %d, want 2 (1 immediate + 1 daily)", got)
	}
	if got := gate.raceHits; got != 2 {
		t.Errorf("raceHits = %d, want 2", got)
	}
	if got := countAuditAction(f.audit, AuditSent); got != 2 {
		t.Errorf("AuditSent = %d, want 2", got)
	}
	due, err := f.store.DailyDueBatches(context.Background(), f.router.dayStart())
	if err != nil {
		t.Fatalf("DailyDueBatches: %v", err)
	}
	if len(due) != 0 {
		t.Errorf("daily rows remain: %d", len(due))
	}
}

// P4: concurrent FlushPerRun / Pass and FlushHeld / Pass (both entry
// orders plus self-pairs) serialize with holder-gate Deliver barrier +
// unsynchronized -race counter. Mutants M4a (drop passMu from FlushPerRun)
// and M4b (drop passMu from FlushHeld) each red 100%.
func TestRouterSerializeFlushPerRunAndHeld(t *testing.T) {
	t.Parallel()

	type pairCase struct {
		name   string
		bucket string
		digest string
		pick   func(*Router) (func(context.Context) error, func(context.Context) error)
	}
	cases := []pairCase{
		{
			name: "FlushPerRun_vs_FlushPerRun", bucket: DigestPerRun, digest: DigestPerRun,
			pick: func(r *Router) (func(context.Context) error, func(context.Context) error) {
				return r.FlushPerRun, r.FlushPerRun
			},
		},
		{
			name: "Pass_then_FlushPerRun", bucket: DigestPerRun, digest: DigestPerRun,
			pick: func(r *Router) (func(context.Context) error, func(context.Context) error) {
				return r.Pass, r.FlushPerRun
			},
		},
		{
			name: "FlushPerRun_then_Pass", bucket: DigestPerRun, digest: DigestPerRun,
			pick: func(r *Router) (func(context.Context) error, func(context.Context) error) {
				return r.FlushPerRun, r.Pass
			},
		},
		{
			name: "FlushHeld_vs_FlushHeld", bucket: bucketHeld, digest: DigestImmediate,
			pick: func(r *Router) (func(context.Context) error, func(context.Context) error) {
				return r.FlushHeld, r.FlushHeld
			},
		},
		{
			name: "Pass_then_FlushHeld", bucket: bucketHeld, digest: DigestImmediate,
			pick: func(r *Router) (func(context.Context) error, func(context.Context) error) {
				return r.Pass, r.FlushHeld
			},
		},
		{
			name: "FlushHeld_then_Pass", bucket: bucketHeld, digest: DigestImmediate,
			pick: func(r *Router) (func(context.Context) error, func(context.Context) error) {
				return r.FlushHeld, r.Pass
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newSerializeFixture(t)
			gate := newHolderGateDeliverer()
			f.router = NewRouter(f.store, gate, f.audit.record, RouterOptions{Now: func() time.Time { return f.now }})
			sub := f.sub("group:qa", WildcardEvent, "chan.ok", tc.digest, "")
			insertRun(t, f.db, "p1", "r1", "finished")
			if err := f.store.BufferDigest(context.Background(), sub.ID, tc.bucket,
				Event{ID: "e1", Type: "testrun.finished", ProjectID: "p1", TestRunID: "r1"}); err != nil {
				t.Fatalf("buffer %s: %v", tc.bucket, err)
			}

			e1, e2 := tc.pick(f.router)
			overlapped := runSerializedPair(t, f.router, gate, e1, e2)
			if overlapped {
				t.Errorf("%s overlapped inside Deliver (maxInFlight=%d)", tc.name, gate.maxInFlight.Load())
			}
			if got := gate.maxInFlight.Load(); got != 1 {
				t.Errorf("maxInFlight = %d, want 1", got)
			}
			if got := gate.deliverCnt.Load(); got != 1 {
				t.Errorf("deliverCalls = %d, want 1", got)
			}
			if got := gate.raceHits; got != 1 {
				t.Errorf("raceHits = %d, want 1", got)
			}
			if got := countAuditAction(f.audit, AuditSent); got != 1 {
				t.Errorf("AuditSent = %d, want 1", got)
			}
			if tc.bucket == DigestPerRun {
				due, err := f.store.PerRunDueBatches(context.Background())
				if err != nil {
					t.Fatalf("PerRunDueBatches: %v", err)
				}
				if len(due) != 0 {
					t.Errorf("per-run rows remain: %d", len(due))
				}
			} else {
				due, err := f.store.HeldBatches(context.Background())
				if err != nil {
					t.Fatalf("HeldBatches: %v", err)
				}
				if len(due) != 0 {
					t.Errorf("held rows remain: %d", len(due))
				}
			}
		})
	}
}

// toggleFailDeliverer returns a transport error while fail is true, then
// accepts deliveries once fail is cleared (used by P5).
type toggleFailDeliverer struct {
	fail  atomic.Bool
	calls atomic.Int32
}

func (d *toggleFailDeliverer) Deliver(_ context.Context, _ string, _ Delivery) (Ack, error) {
	d.calls.Add(1)
	if d.fail.Load() {
		return Ack{}, errors.New("smtp: temporary dial failure")
	}
	return Ack{Accepted: true, Detail: "ok"}, nil
}

// P5 (unit): transport errors in Pass and FlushDaily must release passMu
// via defer so subsequent retries succeed promptly without deadlocking.
// Mutant M5 (unlocking only before nil-error return) reds 100%.
func TestRouterTransportErrorReleasesPassMu(t *testing.T) {
	t.Parallel()

	t.Run("Pass_retry_after_transport_error", func(t *testing.T) {
		t.Parallel()
		f := newSerializeFixture(t)
		td := &toggleFailDeliverer{}
		td.fail.Store(true)
		f.router = NewRouter(f.store, td, f.audit.record, RouterOptions{Now: func() time.Time { return f.now }})
		f.sub("user:ops", "testrun.finished", "chan.ok", DigestImmediate, "")
		insertRun(t, f.db, "p1", "r1", "finished")
		insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"failed"}`)

		if err := f.router.Pass(context.Background()); err == nil {
			t.Fatal("first Pass succeeded despite transport error, want error")
		}
		if got := countAuditAction(f.audit, AuditFailed); got != 1 {
			t.Errorf("AuditFailed = %d, want 1", got)
		}

		td.fail.Store(false)
		done := make(chan error, 1)
		go func() { done <- f.router.Pass(context.Background()) }()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("retry Pass after transport error: %v", err)
			}
		case <-time.After(serializeSafetyBound):
			t.Fatal("retry Pass deadlocked — passMu not released on transport error")
		}

		if got := countAuditAction(f.audit, AuditSent); got != 1 {
			t.Errorf("AuditSent = %d, want 1", got)
		}
		cur, err := f.store.Cursor(context.Background())
		if err != nil {
			t.Fatalf("cursor: %v", err)
		}
		if cur != "e1" {
			t.Errorf("cursor = %q, want e1", cur)
		}
	})

	t.Run("FlushDaily_retry_after_transport_error", func(t *testing.T) {
		t.Parallel()
		f := newSerializeFixture(t)
		td := &toggleFailDeliverer{}
		td.fail.Store(true)
		f.router = NewRouter(f.store, td, f.audit.record, RouterOptions{Now: func() time.Time { return f.now }})
		sub := f.sub("group:qa", WildcardEvent, "chan.ok", DigestDaily, "")
		f.now = time.Date(2025, 6, 4, 14, 0, 0, 0, time.Local)
		if err := f.store.BufferDigest(context.Background(), sub.ID, DigestDaily,
			Event{ID: "e1", Type: "testrun.finished", ProjectID: "p1", TestRunID: "r1"}); err != nil {
			t.Fatalf("buffer daily: %v", err)
		}
		f.now = time.Date(2025, 6, 5, 14, 0, 0, 0, time.Local)

		if err := f.router.FlushDaily(context.Background()); err == nil {
			t.Fatal("first FlushDaily succeeded despite transport error, want error")
		}
		if got := countAuditAction(f.audit, AuditFailed); got != 1 {
			t.Errorf("AuditFailed = %d, want 1", got)
		}

		td.fail.Store(false)
		done := make(chan error, 1)
		go func() { done <- f.router.FlushDaily(context.Background()) }()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("retry FlushDaily after transport error: %v", err)
			}
		case <-time.After(serializeSafetyBound):
			t.Fatal("retry FlushDaily deadlocked — passMu not released on transport error")
		}

		if got := countAuditAction(f.audit, AuditSent); got != 1 {
			t.Errorf("AuditSent = %d, want 1", got)
		}
		due, err := f.store.DailyDueBatches(context.Background(), f.router.dayStart())
		if err != nil {
			t.Fatalf("DailyDueBatches: %v", err)
		}
		if len(due) != 0 {
			t.Errorf("daily rows remain after retry FlushDaily: %d", len(due))
		}
	})
}
