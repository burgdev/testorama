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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"sort"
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
			return errors.New("read " + triage.PluginGenRowPrefix + "p/d: database is locked (5) (SQLITE_BUSY)")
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
	return newGenTestServerTuned(t, triage.DefaultSettings())
}

// newGenTestServerTuned is newGenTestServer over the caller's triage
// settings (the deployment's boot active set among them). The server is
// hand-built: no plugin plane, so the booking reads no live host.
func newGenTestServerTuned(t *testing.T, settings triage.Settings) *Server {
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
	s := &Server{db: d, log: slog.New(slog.NewTextHandler(io.Discard, nil)), tri: triage.NewService(d, settings)}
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
	row := triage.PluginGenRowPrefix + producer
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
	genTestRow        = triage.PluginGenRowPrefix + genTestProducer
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

// --- the final seam review: the deploy plane in the event, the owned types ---------
//
// (design section 14's preamble, the commit that recorded the seam
// review's corrections.) Finding 1: the enabling-orgs query honoured
// only the four STORED planes and missed every org enabling the type
// through the DEPLOY plane. Finding 4: a conflict loser's describe told
// admins "N projects re-seed" for a type another plugin owns. One
// oracle per finding, plus the converse of the first.

// loadGenTestSettings spells the deployment's triage.yaml — the
// DOCUMENTED deploy plane of the active set — and answers the settings
// the real loader builds from it.
func loadGenTestSettings(t *testing.T, yaml string) triage.Settings {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "triage.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := triage.LoadSettings(dir)
	if err != nil {
		t.Fatalf("triage.yaml: %v", err)
	}
	return st
}

// genTestSeedOrg adds an org (the default org exists after the migrate).
func genTestSeedOrg(t *testing.T, s *Server, org, slug string) {
	t.Helper()
	execGen(context.Background(), t, s, `INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, ?, ?)`, org, slug, slug, time.Now().UnixMilli())
}

// genTestSeedProject adds a project of the org; policy "" leaves no
// stored row (the deploy plane alone decides for it).
func genTestSeedProject(t *testing.T, s *Server, org, project, policy string) {
	t.Helper()
	now := time.Now().UnixMilli()
	execGen(context.Background(), t, s, `INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES (?, ?, ?, NULL, ?)`, project, project, org, now)
	if policy != "" {
		execGen(context.Background(), t, s, `INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES (?, 'fingerprint_policy', ?, ?, 'test')`, project, policy, now)
	}
}

// genTestEnabledTypes answers the resolver's effective active set for a
// project as a sorted list.
func genTestEnabledTypes(t *testing.T, s *Server, project string) []string {
	t.Helper()
	eff, err := s.tri.EffectiveFingerprintPolicy(t.Context(), project)
	if err != nil {
		t.Fatalf("the effective policy of %s: %v", project, err)
	}
	names, _ := eff.Fields.Enabled.Effective.([]string)
	out := append([]string(nil), names...)
	sort.Strings(out)
	return out
}

// genTestEnabling answers the query's orgs as "org:count" strings, in
// the query's own order.
func genTestEnabling(t *testing.T, s *Server, types ...string) []string {
	t.Helper()
	orgs, err := s.pluginEnablingOrgs(t.Context(), types)
	if err != nil {
		t.Fatalf("the enabling orgs: %v", err)
	}
	out := make([]string, 0, len(orgs))
	for _, o := range orgs {
		out = append(out, fmt.Sprintf("%s:%d", o.Org, o.Projects))
	}
	return out
}

// genTestEvent is one activation event the booking wrote.
type genTestEvent struct {
	org     string
	payload map[string]any
}

// genTestEvents lists the activation events, oldest first.
func genTestEvents(t *testing.T, s *Server) []genTestEvent {
	t.Helper()
	rows, err := s.db.Read.QueryContext(t.Context(),
		`SELECT org_id, payload FROM event_outbox WHERE event_type = ? ORDER BY created_at, id`, "detector.generation.activated")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []genTestEvent
	for rows.Next() {
		var org, raw string
		if err := rows.Scan(&org, &raw); err != nil {
			t.Fatal(err)
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatalf("the event payload is not JSON: %v", err)
		}
		out = append(out, genTestEvent{org: org, payload: payload})
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// genTestAuditAfter answers the generation_changed audit rows' targets
// and their `after` maps, oldest first.
func genTestAuditAfter(t *testing.T, s *Server) []struct {
	target string
	after  map[string]any
} {
	t.Helper()
	rows, err := s.db.Read.QueryContext(t.Context(),
		`SELECT target, new_value FROM audit_log WHERE action = ? ORDER BY created_at, id`, auditPluginGenerationChanged)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []struct {
		target string
		after  map[string]any
	}
	for rows.Next() {
		var target, raw string
		if err := rows.Scan(&target, &raw); err != nil {
			t.Fatal(err)
		}
		var after map[string]any
		if err := json.Unmarshal([]byte(raw), &after); err != nil {
			t.Fatalf("the audit row's after is not JSON: %v", err)
		}
		out = append(out, struct {
			target string
			after  map[string]any
		}{target, after})
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

const genTestType = "plugin:failing-file"

// genTestEnablingPolicy is a project row enabling the type.
const genTestEnablingPolicy = `{"enabled":["top","bottom","plugin:failing-file"],"primary":"plugin:failing-file","fallback":"top"}`

// TestPluginGenerationEnablingOrgsHonourTheBootActiveSet — the final
// seam review's finding 1 (TENANCY): the deploy plane enables the type
// where nothing stored names it. triage.yaml's fingerprint.active is a
// documented deploy plane of the active set: the loader splits it into
// the windows and the async names (settings.go applyActiveTypes), the
// resolver starts EVERY project's config from it (fpCfgFor), and the
// boot mapping copies only case_scoped and signature_anchor onto the
// instance row (SeedGlobalFingerprintFromConfig) — so no stored row
// names the type. The query pre-filtered its candidates by the four
// stored planes and found none; a bump wrote its audit row and told no
// one while the seed job re-derived under the new generation: the
// silent regroup design section 9 exists to prevent.
//
// THE REPRO: the deploy plane names the type, one project of the
// default org, NO stored row — the bump writes the audit row and ONE
// event for the default org with reseedProjects 1. And the resolver
// still decides per project: an org whose stored list REPLACES the
// deploy plane's without the type is told nothing, and a stored row
// naming the type counts as before.
func TestPluginGenerationEnablingOrgsHonourTheBootActiveSet(t *testing.T) {
	settings := loadGenTestSettings(t, "fingerprint:\n  active: [top, bottom, "+genTestType+"]\n")
	s := newGenTestServerTuned(t, settings)
	const orgB, orgC = "org_00000000000000000000000002", "org_00000000000000000000000003"
	genTestSeedOrg(t, s, orgB, "orgb")
	genTestSeedOrg(t, s, orgC, "orgc")
	genTestSeedProject(t, s, genTestDefaultOrg, "p1", "") // the repro's project: the deploy plane alone enables the type
	genTestSeedProject(t, s, orgB, "pb_boot", "")
	genTestSeedProject(t, s, orgB, "pb_row", genTestEnablingPolicy)
	genTestSeedProject(t, s, orgC, "pc_off", `{"enabled":["top","bottom"]}`) // a stored list REPLACES the deploy plane's: the opt-out

	// THE PRECONDITION, through the resolver itself: the deploy plane enables
	// the type for every project with no stored list, and the opt-out holds.
	on := []string{"bottom", genTestType, "top"}
	for project, want := range map[string][]string{
		"p1": on, "pb_boot": on, "pb_row": on, "pc_off": {"bottom", "top"},
	} {
		if got := genTestEnabledTypes(t, s, project); !reflect.DeepEqual(got, want) {
			t.Fatalf("the effective active set of %s = %v, want %v", project, got, want)
		}
	}
	// THE QUERY: every project is a candidate and the resolver alone decides
	// — and the wide branch is OBSERVABLE: the pre-filter is lifted, so all
	// FOUR projects reach the resolver (under it, pb_row alone would)
	pluginEnablingCandidates.Store(0)
	if got, want := genTestEnabling(t, s, genTestType), []string{genTestDefaultOrg + ":1", orgB + ":2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("with the deploy plane naming the type the query counts the default org's project (1) and org B's two, got %v (want %v)", got, want)
	}
	if n := pluginEnablingCandidates.Load(); n != 4 {
		t.Fatalf("with the boot active set naming the type no project is pre-filtered out (4 candidate rows), got %d", n)
	}
	// THE BOOKING: a first sight records; the bump writes the audit row and
	// one event per enabling org, each with its own enabling count
	if err := s.bookPluginGeneration(t.Context(), genTestPlugin, genTestDescriptor("1")); err != nil {
		t.Fatalf("the first sight: %v", err)
	}
	pluginEnablingCandidates.Store(0)
	if err := s.bookPluginGeneration(t.Context(), genTestPlugin, genTestDescriptor("2")); err != nil {
		t.Fatalf("the change: %v", err)
	}
	if n := pluginEnablingCandidates.Load(); n != 4 {
		t.Fatalf("the booking's query takes the wide branch too (4 candidate rows), got %d", n)
	}
	rows := genTestAuditAfter(t, s)
	if len(rows) != 1 || rows[0].target != "plugin:"+genTestPlugin {
		t.Fatalf("the bump writes its audit row once, got %+v", rows)
	}
	if got, _ := rows[0].after["orgs"].([]any); !reflect.DeepEqual(got, []any{genTestDefaultOrg, orgB}) {
		t.Fatalf("the audit row names both enabling orgs, got %v", rows[0].after["orgs"])
	}
	events := genTestEvents(t, s)
	if len(events) != 2 {
		t.Fatalf("one event per enabling org (the default org and org B; org C opted out), got %d: %+v", len(events), events)
	}
	for i, want := range []struct {
		org    string
		reseed float64
	}{{genTestDefaultOrg, 1}, {orgB, 2}} {
		if events[i].org != want.org || events[i].payload["reseedProjects"] != want.reseed {
			t.Fatalf("event %d goes to %s with its enabling-project count %.0f, got %+v", i, want.org, want.reseed, events[i])
		}
	}
	for _, ev := range events {
		if ev.payload["type"] != genTestType || ev.payload["generationId"] != "2" || ev.payload["displayId"] != genTestProducer {
			t.Fatalf("the event carries the type, the new generation and the producer id, got %+v", ev)
		}
	}
}

// TestPluginGenerationEnablingOrgsStayBoundedWithoutTheBootSet — the
// converse of finding 1's fix: when the deploy plane names NONE of the
// detector's types, the stored-plane pre-filter stays (it bounds the
// work) and a project whose org stores no row enabling the type is no
// candidate: its org is told nothing. The world of
// TestPluginDetectorPersistedGenerationAcrossRestarts (org C), pinned
// at the query and at the booking.
//
// THE BOUND IS OBSERVABLE (the final re-check's note): the resolver
// gives the same answer with or without the pre-filter, so an oracle
// reading the answer alone cannot see the bound this test is named
// for — the reviewer's inverted mutant (never pre-filter) survived it.
// The oracle reads the candidate rows the query let through
// (pluginEnablingCandidates, routes_plugin.go): ONE of the three
// projects, org C's (the one a stored row names), at the direct query
// AND at the booking's own — under the mutant both read THREE.
func TestPluginGenerationEnablingOrgsStayBoundedWithoutTheBootSet(t *testing.T) {
	s := newGenTestServer(t) // the default settings: the deploy plane names nothing
	const orgB, orgC = "org_00000000000000000000000002", "org_00000000000000000000000003"
	genTestSeedOrg(t, s, orgB, "orgb")
	genTestSeedOrg(t, s, orgC, "orgc")
	genTestSeedProject(t, s, genTestDefaultOrg, "p1", "")
	genTestSeedProject(t, s, orgB, "pb", "")
	genTestSeedProject(t, s, orgC, "pc", genTestEnablingPolicy)
	if got := genTestEnabledTypes(t, s, "p1"); !reflect.DeepEqual(got, []string{"bottom", "top"}) {
		t.Fatalf("with nothing spelled the default active set holds, got %v", got)
	}
	// THE ANSWER, and THE BOUND beside it: the stored-plane pre-filter lets
	// ONE candidate row through — org C's project, the only one a stored
	// row names — and p1 and pb never reach the resolver
	pluginEnablingCandidates.Store(0)
	if got, want := genTestEnabling(t, s, genTestType), []string{orgC + ":1"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("only org C's project enables the type through its stored row, got %v (want %v)", got, want)
	}
	if n := pluginEnablingCandidates.Load(); n != 1 {
		t.Fatalf("without the boot set the stored-plane pre-filter bounds the query to the ONE project a stored row names (3 projects exist), got %d candidate rows", n)
	}
	genTestFirstSight(t, s)
	// the booking's OWN query (the production caller) is bounded the same way
	pluginEnablingCandidates.Store(0)
	if err := s.bookPluginGeneration(t.Context(), genTestPlugin, genTestDescriptor("2")); err != nil {
		t.Fatalf("the change: %v", err)
	}
	if n := pluginEnablingCandidates.Load(); n != 1 {
		t.Fatalf("the booking's query is bounded by the pre-filter too (ONE candidate row), got %d", n)
	}
	events := genTestEvents(t, s)
	if len(events) != 1 || events[0].org != orgC || events[0].payload["reseedProjects"] != float64(1) {
		t.Fatalf("the bump tells org C alone (the default org and org B store no enabling row and the deploy plane names nothing), got %+v", events)
	}
}

// genTestManifest is one detector plugin's manifest: one detector (id
// slug) serving the type plugin:<slug> as a primary.
func genTestManifest(id, slug string) string {
	return "id: " + id + "\nname: " + id + "\nversion: 1.0.0\napi: \">=1.2.0 <2.0.0\"\n" +
		"entrypoint: ./testplugin\ncapabilities: [provider:triage.detector]\n" +
		"detectors:\n  - id: " + slug + "\n    types:\n      - {name: plugin:" + slug + ", role: primary}\n"
}

// genTestAttachHost LOADS a host over the given plugin ids (no process
// ever spawns: ownership is a function of the loaded manifest set, design
// 2.2) and publishes it as the server's live runtime. Every plugin
// declares the one type; the id-sorted first owns it, the others read
// conflict.
func genTestAttachHost(t *testing.T, s *Server, ids ...string) {
	t.Helper()
	root := t.TempDir()
	for _, id := range ids {
		d := filepath.Join(root, id)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "plugin.yaml"), []byte(genTestManifest(id, "failing-file")), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	host := plugin.NewHost(plugin.Options{Enabled: true, Dir: root}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	if err := host.Load(t.Context()); err != nil {
		t.Fatalf("the host load: %v", err)
	}
	s.plugins = &pluginPlane{runtime: &pluginRuntime{host: host}}
}

// TestPluginGenerationEventCountsOnlyOwnedTypes — the final seam
// review's finding 4: the host reports every spawn's describe, a
// conflict loser's included, and the booking counted enabling orgs over
// ALL the detector's types — the ones another plugin owns too — so
// those orgs' admins read "N projects re-seed" while nothing re-seeds
// under the loser. The booking keeps booking the row (the loser's
// generation is persisted and audited) but counts orgs and projects
// only over the types the producer OWNS at booking time, read from the
// live host's owner table. THE ORACLE: two loaded plugins declare one
// type and a project enables it; the loser's bump writes its audit row
// with NO event; the owner's bump over the same project writes one
// event with the count. And the fallback, pinned: with no live host at
// booking time (the plane between generations, or a hand-built server)
// the ownership cannot be read and the describe's own types are counted,
// so a change is never lost.
func TestPluginGenerationEventCountsOnlyOwnedTypes(t *testing.T) {
	s := newGenTestServerWithEnablingProject(t)
	const owner, loser = "testorama.aaa", "testorama.bbb"
	genTestAttachHost(t, s, owner, loser)
	ctx := t.Context()
	for _, id := range []string{owner, loser} {
		if err := s.bookPluginGeneration(ctx, id, genTestDescriptor("1")); err != nil {
			t.Fatalf("%s's first sight: %v", id, err)
		}
	}
	// THE LOSER bumps: its row flips and its audit row books; the type it
	// does not own counts ZERO projects, so nobody is told
	if err := s.bookPluginGeneration(ctx, loser, genTestDescriptor("2")); err != nil {
		t.Fatalf("the loser's change: %v", err)
	}
	if got := genRowValue(ctx, t, s, triage.PluginGenRowPrefix+loser+"/failing-file"); got != "2" {
		t.Fatalf("the loser's row is booked (the generation is persisted), got %q", got)
	}
	rows := genTestAuditAfter(t, s)
	if len(rows) != 1 || rows[0].target != "plugin:"+loser {
		t.Fatalf("the loser's bump writes its audit row, got %+v", rows)
	}
	if orgs, _ := rows[0].after["orgs"].([]any); len(orgs) != 0 {
		t.Fatalf("the loser's audit row counts no org (it owns no type), got %v", rows[0].after["orgs"])
	}
	if events := genTestEvents(t, s); len(events) != 0 {
		t.Fatalf("a conflict loser's describe tells no admin: the enabling project's type is the owner's, got %+v", events)
	}
	// THE OWNER bumps over the same project: one event, with the count
	if err := s.bookPluginGeneration(ctx, owner, genTestDescriptor("2")); err != nil {
		t.Fatalf("the owner's change: %v", err)
	}
	events := genTestEvents(t, s)
	if len(events) != 1 || events[0].org != genTestDefaultOrg || events[0].payload["reseedProjects"] != float64(1) ||
		events[0].payload["displayId"] != owner+"/failing-file" {
		t.Fatalf("the owner's bump tells the enabling org once with its count, got %+v", events)
	}
	// THE FALLBACK: no live host at booking time (the plane between
	// generations) — the describe's own types are counted, never lost
	s.plugins.mu.Lock()
	s.plugins.runtime = nil
	s.plugins.mu.Unlock()
	if err := s.bookPluginGeneration(ctx, owner, genTestDescriptor("3")); err != nil {
		t.Fatalf("the change with no live host: %v", err)
	}
	events = genTestEvents(t, s)
	if len(events) != 2 || events[1].payload["generationId"] != "3" || events[1].payload["reseedProjects"] != float64(1) {
		t.Fatalf("without a live host the ownership is unreadable and the describe's own types are counted, got %+v", events)
	}
}
