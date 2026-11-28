package server

// routes_plugin_gen_test.go — THE GENERATION BOOKING'S RETRY AND ITS
// IDEMPOTENCE (openspec add-detector-plugin-protocol, design section 9,
// round-2 SPOT 2; zone S). The booking runs off the plugin's supervise
// goroutine, so a failed write (a busy database behind a long
// transaction, seen once under load as SQLITE_BUSY) must never be
// dropped: after an upgrade and a restart the describe comes ONCE, and a
// dropped booking would lose the audit row and the event, the silent
// regroup the design closes. The retry is safe because the booking is
// idempotent: the same generation re-booked writes nothing more.

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/plugin"
	"github.com/burgdev/testorama/internal/triage"
)

// newGenTestPlane builds a generation plane around a substitutable
// booking, with millisecond backoffs.
func newGenTestPlane(book func(context.Context, plugin.DetectorDescribeEvent) error) *pluginPlane {
	return &pluginPlane{
		auditStop: make(chan struct{}),
		genCh:     make(chan plugin.DetectorDescribeEvent, 256),
		genDone:   make(chan struct{}),
		planeDone: make(chan struct{}),
		genFirst:  time.Millisecond,
		genMax:    4 * time.Millisecond,
		genSlice:  2 * time.Millisecond,
		book:      book,
		log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

// TestPluginGenerationBookingRetriesUntilItLands: a booking that fails
// twice (the busy database) and succeeds on the third attempt returns
// after exactly three attempts.
func TestPluginGenerationBookingRetriesUntilItLands(t *testing.T) {
	var attempts atomic.Int32
	p := newGenTestPlane(func(context.Context, plugin.DetectorDescribeEvent) error {
		if attempts.Add(1) < 3 {
			return errors.New("read triage.detection.plugingen:p/d: database is locked (5) (SQLITE_BUSY)")
		}
		return nil
	})
	stop := make(chan struct{})
	defer close(stop)
	p.bookWithRetry(stop, plugin.DetectorDescribeEvent{PluginID: "testorama.p"})
	if got := attempts.Load(); got != 3 {
		t.Fatalf("a failed booking is retried until it lands: want 3 attempts, got %d", got)
	}
}

// TestPluginGenerationBookingStopsAtTeardownWithALastAttempt: when the
// plane's teardown begins mid-retry, the booking makes one last bounded
// attempt and then stops: never a retry outliving the plane, never a
// dropped attempt.
func TestPluginGenerationBookingStopsAtTeardownWithALastAttempt(t *testing.T) {
	var attempts atomic.Int32
	first := make(chan struct{}, 1)
	p := newGenTestPlane(func(context.Context, plugin.DetectorDescribeEvent) error {
		if attempts.Add(1) == 1 {
			first <- struct{}{}
		}
		return errors.New("still locked")
	})
	p.genFirst = time.Hour // only the teardown can end the wait
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.bookWithRetry(stop, plugin.DetectorDescribeEvent{PluginID: "testorama.p"})
	}()
	select {
	case <-first:
	case <-time.After(5 * time.Second):
		t.Fatal("the first attempt never ran")
	}
	time.Sleep(20 * time.Millisecond) // let the retry enter its wait
	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the retry outlived the plane's teardown")
	}
	if got := attempts.Load(); got != 2 {
		t.Fatalf("teardown ends the retry with ONE last attempt: want 2 attempts, got %d", got)
	}
}

// newGenTestServer builds the least Server the booking needs: a migrated
// database, a logger and the triage service (no project enables
// anything here, so a change writes the audit row and no event).
func newGenTestServer(t *testing.T) *Server {
	t.Helper()
	ctx := t.Context()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "gen.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	s := &Server{db: d, log: slog.New(slog.NewTextHandler(io.Discard, nil)), tri: triage.NewService(d, triage.DefaultSettings())}
	t.Cleanup(s.tri.Close)
	return s
}

func genRowCount(ctx context.Context, t *testing.T, s *Server) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM audit_log WHERE action = ?`), auditPluginGenerationChanged).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func genRowValue(ctx context.Context, t *testing.T, s *Server, row string) string {
	t.Helper()
	var v string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT value FROM settings WHERE name = ?`), row).Scan(&v); err != nil {
		t.Fatalf("read %s: %v", row, err)
	}
	return v
}

// TestPluginGenerationBookingIsIdempotent: the first sight records and
// writes no audit row; a change writes exactly one; the SAME describe
// booked again (what a retry after a failed answer re-sends) writes
// nothing more; the row reads the new generation throughout.
func TestPluginGenerationBookingIsIdempotent(t *testing.T) {
	s := newGenTestServer(t)
	const producer = "testorama.p/failing-file"
	row := pluginGenRowPrefix + producer
	desc := plugin.DetectorDescriptor{ID: "failing-file", Generation: "1", Name: "Failing file",
		Types: []plugin.DetectorTypeDescriptor{{Name: "plugin:failing-file", Role: "primary"}}}
	ctx := t.Context()
	if err := s.bookPluginGeneration(ctx, "testorama.p", desc); err != nil {
		t.Fatalf("the first sight: %v", err)
	}
	if got := genRowValue(ctx, t, s, row); got != "1" {
		t.Fatalf("the first sight records generation 1, got %q", got)
	}
	if n := genRowCount(ctx, t, s); n != 0 {
		t.Fatalf("a first sight writes no audit row, got %d", n)
	}
	desc.Generation = "2"
	if err := s.bookPluginGeneration(ctx, "testorama.p", desc); err != nil {
		t.Fatalf("the change: %v", err)
	}
	if got := genRowValue(ctx, t, s, row); got != "2" {
		t.Fatalf("the change moves the row to generation 2, got %q", got)
	}
	if n := genRowCount(ctx, t, s); n != 1 {
		t.Fatalf("a change writes exactly one audit row, got %d", n)
	}
	// the retry of the very same describe: nothing more
	for i := 0; i < 3; i++ {
		if err := s.bookPluginGeneration(ctx, "testorama.p", desc); err != nil {
			t.Fatalf("the re-booking: %v", err)
		}
	}
	if n := genRowCount(ctx, t, s); n != 1 {
		t.Fatalf("re-booking the same generation is a no-op (exactly once), audit rows = %d", n)
	}
	// and a later change is seen against the booked value
	desc.Generation = "3"
	if err := s.bookPluginGeneration(ctx, "testorama.p", desc); err != nil {
		t.Fatalf("the second change: %v", err)
	}
	if n := genRowCount(ctx, t, s); n != 2 {
		t.Fatalf("the next change writes its own row (2 in all), got %d", n)
	}
}

// TestPluginGenerationBookingJoinsDetectorFailures: a spawn's describe
// with two detectors that both fail to book answers one error naming
// each, so the retry re-sends the whole event (the booked ones no-op).
func TestPluginGenerationBookingJoinsDetectorFailures(t *testing.T) {
	s := newGenTestServer(t)
	_ = s.db.Close() // every booking fails: the database is gone
	err := s.bookDetectorDescribe(t.Context(), plugin.DetectorDescribeEvent{PluginID: "testorama.p",
		Detectors: []plugin.DetectorDescriptor{{ID: "one", Generation: "1"}, {ID: "two", Generation: "1"}}})
	if err == nil {
		t.Fatal("two failed bookings must answer an error")
	}
	for _, id := range []string{"detector one", "detector two"} {
		if !strings.Contains(err.Error(), id) {
			t.Fatalf("the error names each failed detector, %q missing from %q", id, err.Error())
		}
	}
}

// execGen runs one statement on the test server's write pool. A subtest's
// cleanup passes a background context (its own is gone by then).
func execGen(ctx context.Context, t *testing.T, s *Server, q string, args ...any) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

// genEvents counts the activation events the booking wrote.
func genEvents(ctx context.Context, t *testing.T, s *Server) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM event_outbox WHERE event_type = ?`, "detector.generation.activated").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestPluginGenerationBookingIsOneTransaction: the settings flip, the
// audit row and the outbox row commit TOGETHER or not at all. Each of
// the three writes is made to FAIL inside the open transaction (a
// trigger that aborts it at the statement): with an insert failing, the
// flip is rolled back with it (the row still holds the old generation);
// with the FLIP failing, the audit row and the event written before it
// do not escape either. In every case nothing was written, the booking
// reports the failure, and the retry (the next describe) then fires
// everything exactly once. A booking that committed the flip on its own
// would leave the new generation recorded with no audit row and no
// event, and a restart would fire nothing; one that committed the
// audit row and the event before flipping would double-fire on the
// next describe.
// The one detector these oracles book: plugin testorama.p, detector
// failing-file, the type plugin:failing-file, and the row its generation
// lives in.
const (
	genTestPlugin     = "testorama.p"
	genTestProducer   = genTestPlugin + "/failing-file"
	genTestRow        = pluginGenRowPrefix + genTestProducer
	genTestDefaultOrg = "org_00000000000000000000000001"
)

// genTestDescriptor is that detector's describe at a generation.
func genTestDescriptor(generation string) plugin.DetectorDescriptor {
	return plugin.DetectorDescriptor{ID: "failing-file", Generation: generation, Name: "Failing file",
		Types: []plugin.DetectorTypeDescriptor{{Name: "plugin:failing-file", Role: "primary"}}}
}

// newGenTestServerWithEnablingProject is newGenTestServer plus one
// project of the default org whose policy enables the type, so a change
// writes the activation event as well as the audit row.
func newGenTestServerWithEnablingProject(t *testing.T) *Server {
	t.Helper()
	s := newGenTestServer(t)
	now := time.Now().UnixMilli()
	execGen(context.Background(), t, s, `INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES ('p1', 'p1', ?, NULL, ?)`, genTestDefaultOrg, now)
	execGen(context.Background(), t, s, `INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES ('p1', 'fingerprint_policy', ?, ?, 'test')`,
		`{"enabled":["top","plugin:failing-file"],"primary":"plugin:failing-file","fallback":"top"}`, now)
	return s
}

// genTestFirstSight books the detector's first sight (generation 1), so a
// later describe is a change.
func genTestFirstSight(t *testing.T, s *Server) {
	t.Helper()
	if err := s.bookPluginGeneration(t.Context(), genTestPlugin, genTestDescriptor("1")); err != nil {
		t.Fatalf("the first sight: %v", err)
	}
}

func TestPluginGenerationBookingIsOneTransaction(t *testing.T) {
	s := newGenTestServerWithEnablingProject(t)
	const (
		producer = genTestProducer
		row      = genTestRow
	)
	ctx := t.Context()
	desc := genTestDescriptor("1")
	if err := s.bookPluginGeneration(ctx, genTestPlugin, desc); err != nil {
		t.Fatalf("the first sight: %v", err)
	}
	for i, tc := range []struct{ what, trigger string }{
		{"the audit insert", `BEFORE INSERT ON audit_log
			BEGIN SELECT RAISE(ABORT, 'injected: the booking must roll back'); END`},
		{"the outbox insert", `BEFORE INSERT ON event_outbox
			BEGIN SELECT RAISE(ABORT, 'injected: the booking must roll back'); END`},
		// the flip ITSELF refused (for this producer's row alone): the
		// writes that come before it in the transaction must not escape
		// either, or a booking that wrote them first and flipped last
		// would double-fire on the next describe
		{"the settings flip", `BEFORE UPDATE OF value ON settings WHEN NEW.name = '` + row + `'
			BEGIN SELECT RAISE(ABORT, 'injected: the booking must roll back'); END`},
	} {
		old, next := strconv.Itoa(i+1), strconv.Itoa(i+2)
		desc.Generation = next
		auditBefore, eventsBefore := genRowCount(t.Context(), t, s), genEvents(t.Context(), t, s)
		t.Run(tc.what+" fails inside the transaction", func(t *testing.T) {
			ctx := t.Context() // the subtest's own: gone by its cleanup, which passes a background one
			// the failure, at the statement: this write is refused from here on
			execGen(ctx, t, s, `CREATE TRIGGER refuse_booking `+tc.trigger)
			t.Cleanup(func() { execGen(context.Background(), t, s, `DROP TRIGGER IF EXISTS refuse_booking`) })
			err := s.bookPluginGeneration(ctx, "testorama.p", desc)
			if err == nil || !strings.Contains(err.Error(), "injected") {
				t.Fatalf("the booking reports the injected failure, got %v", err)
			}
			// ROLLED BACK: the row still holds the OLD generation and nothing was written
			if got := genRowValue(ctx, t, s, row); got != old {
				t.Fatalf("a failed insert rolls the whole booking back: the settings row still holds generation %s, got %q", old, got)
			}
			if n := genRowCount(ctx, t, s); n != auditBefore {
				t.Fatalf("the rolled-back booking wrote no audit row: %d before, %d after", auditBefore, n)
			}
			if n := genEvents(ctx, t, s); n != eventsBefore {
				t.Fatalf("the rolled-back booking wrote no event: %d before, %d after", eventsBefore, n)
			}
			// the database is whole again: the retry (the next describe) fires everything EXACTLY ONCE
			execGen(ctx, t, s, `DROP TRIGGER refuse_booking`)
			if err := s.bookPluginGeneration(ctx, "testorama.p", desc); err != nil {
				t.Fatalf("the retry: %v", err)
			}
			if got := genRowValue(ctx, t, s, row); got != next {
				t.Fatalf("the retry moves the row to generation %s, got %q", next, got)
			}
			if n := genRowCount(ctx, t, s); n != auditBefore+1 {
				t.Fatalf("the retry writes exactly one audit row: %d before, %d after", auditBefore, n)
			}
			if n := genEvents(ctx, t, s); n != eventsBefore+1 {
				t.Fatalf("the retry writes exactly one event: %d before, %d after", eventsBefore, n)
			}
			var org, payload string
			if err := s.db.Read.QueryRowContext(ctx, `SELECT org_id, payload FROM event_outbox WHERE event_type = ? ORDER BY created_at DESC, id DESC LIMIT 1`, "detector.generation.activated").Scan(&org, &payload); err != nil {
				t.Fatal(err)
			}
			if org != genTestDefaultOrg || !strings.Contains(payload, `"displayId":"`+producer+`"`) || !strings.Contains(payload, `"generationId":"`+next+`"`) {
				t.Fatalf("the event goes to the enabling org with the producer as displayId and the new generation, got org %s payload %s", org, payload)
			}
			// and a further describe of the same generation adds nothing
			if err := s.bookPluginGeneration(ctx, "testorama.p", desc); err != nil {
				t.Fatalf("the re-booking: %v", err)
			}
			if n := genRowCount(ctx, t, s); n != auditBefore+1 || genEvents(ctx, t, s) != eventsBefore+1 {
				t.Fatalf("exactly once: audit rows %d, events %d", n, genEvents(ctx, t, s))
			}
		})
	}
}

// TestPluginGenerationBookingTeardownCancelsTheAttempt: a teardown that
// begins while a booking attempt is waiting on the database cancels that
// attempt at once (not after its 15 s budget), and the drainer then makes
// its one last bounded attempt: the whole stop is seen within about a
// second.
func TestPluginGenerationBookingTeardownCancelsTheAttempt(t *testing.T) {
	entered := make(chan struct{}, 1)
	var attempts atomic.Int32
	p := newGenTestPlane(func(ctx context.Context, _ plugin.DetectorDescribeEvent) error {
		if attempts.Add(1) == 1 {
			entered <- struct{}{}
			<-ctx.Done() // a booking held by the database until its context dies
			return ctx.Err()
		}
		return errors.New("still locked")
	})
	p.genSlice = 2 * time.Millisecond
	stop := make(chan struct{})
	done := make(chan struct{})
	began := time.Now()
	go func() {
		defer close(done)
		p.bookWithRetry(stop, plugin.DetectorDescribeEvent{PluginID: "testorama.p"})
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the first attempt never ran")
	}
	time.Sleep(20 * time.Millisecond)
	close(stop)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("a teardown must cancel the attempt at once, not after its budget")
	}
	if took := time.Since(began); took > 2*time.Second {
		t.Fatalf("the stop is seen within about a second, took %s", took)
	}
	if got := attempts.Load(); got != 2 {
		t.Fatalf("the cancelled attempt, then ONE last bounded attempt: want 2 attempts, got %d", got)
	}
}

// TestPluginGenerationDrainBooksABufferedBump: a bump that sits in the
// drainer's buffer when the plane's teardown begins (the stop already
// closed) is booked by the drain's last attempt, and the drainer settles
// (genDone closes) only after it has: read AFTER genDone, the settings
// row holds the new generation, the audit row and the event are written.
// The real booking over a real database, through the real drainer.
func TestPluginGenerationDrainBooksABufferedBump(t *testing.T) {
	s := newGenTestServerWithEnablingProject(t)
	genTestFirstSight(t, s)
	p := newGenTestPlane(s.bookDetectorDescribe)
	p.genCh <- plugin.DetectorDescribeEvent{PluginID: genTestPlugin, Detectors: []plugin.DetectorDescriptor{genTestDescriptor("2")}}
	close(p.auditStop) // the teardown begins with the bump still buffered

	go p.runGenerationDrainer()
	select {
	case <-p.genDone:
	case <-time.After(15 * time.Second):
		t.Fatal("the drainer settles after the buffered bump")
	}
	if got := genRowValue(t.Context(), t, s, genTestRow); got != "2" {
		t.Fatalf("the buffered bump fires before the drainer settles: the settings row holds generation 2, got %q", got)
	}
	if n := genRowCount(t.Context(), t, s); n != 1 {
		t.Fatalf("the buffered bump writes its audit row before the drainer settles, got %d", n)
	}
	if n := genEvents(t.Context(), t, s); n != 1 {
		t.Fatalf("the buffered bump writes its event before the drainer settles, got %d", n)
	}
}

// TestPluginGenerationDrainHoldsGenDoneUntilBooked: while the drain's
// last attempt is still running, the drainer has not settled; genDone
// closes only once the booking returned.
func TestPluginGenerationDrainHoldsGenDoneUntilBooked(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	p := newGenTestPlane(func(ctx context.Context, _ plugin.DetectorDescribeEvent) error {
		close(entered)
		<-release // the last attempt, still running
		return nil
	})
	p.genCh <- plugin.DetectorDescribeEvent{PluginID: genTestPlugin}
	close(p.auditStop)
	go p.runGenerationDrainer()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the drain's last attempt never ran")
	}
	select {
	case <-p.genDone:
		t.Fatal("the drainer settled while its last attempt was still running")
	case <-time.After(150 * time.Millisecond):
	}
	close(release)
	select {
	case <-p.genDone:
	case <-time.After(5 * time.Second):
		t.Fatal("the drainer never settled after its last attempt returned")
	}
}
