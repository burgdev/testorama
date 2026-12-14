package live_test

// bridge_test.go — the outbox LISTEN/NOTIFY bridge specs (openspec
// add-serverless-deploy task 3): a committed outbox row on a Postgres
// deployment wakes a subscribed manager's tailer NEAR-INSTANTLY (well
// under a 10s poll interval — the poll is the correctness fallback, the
// bridge is the latency path), the bridge arms only where it can
// (auto ⇒ Postgres, never SQLite; off ⇒ never), and the trigger ensure
// is idempotent. SQLite keeps the plain poll loop (honest degradation)
// — pinned by the mode-resolution test.

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/live"
)

// startPG boots one migrated Postgres for the bridge tests (the ops
// parity suite's pattern; skips when docker is unavailable — the sqlite
// mode-resolution specs below still run everywhere). Returns the pool
// AND its DSN (the DDL-denied spec re-opens the same server under a
// restricted role).
func startPG(t *testing.T) (*db.DB, string) {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — bridge PG specs skipped: %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() }) // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d, dsn
}

// insertOutboxRow commits one event_outbox row the way every ingest
// path does (raw INSERT — the trigger fires on the COMMIT, which is
// exactly what the bridge listens for).
func insertOutboxRow(t *testing.T, d *db.DB, id, typ, project string) {
	t.Helper()
	insertOutboxRowPayload(t, d, id, typ, project, `{"probe":"`+id+`"}`)
}

// insertOutboxRowPayload is insertOutboxRow with an explicit raw payload
// (the oversize spec: a frame body larger than Postgres' 8 KB notify
// payload limit — the outbox row IS the frame, NOTIFY only wakes).
func insertOutboxRowPayload(t *testing.T, d *db.DB, id, typ, project, payload string) {
	t.Helper()
	e := events.New(typ, project, "", map[string]any{"probe": id})
	_, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, ?, ?, '', '', ?, ?)`),
		id, e.Type, project, []byte(payload), e.CreatedAt)
	if err != nil {
		t.Fatalf("insert outbox row: %v", err)
	}
}

// waitForBridgeListen blocks until the manager's LISTEN backend is
// registered SERVER-SIDE. Start() spawns the bridge goroutine
// (`go m.bridge`) — the LISTEN lands ~tens of ms AFTER Start returns,
// and a notification fired into that arming window is lost for the
// bridge (PG delivers to registered listeners only). The poll loop is
// the correctness fallback by design, so the product is RIGHT to arm
// asynchronously — the probe just must not outrun the registration.
// Observable via pg_stat_activity: the bridge backend sits idle with
// LISTEN as its last statement. Absorbs the rare terminated-backend
// blip too (the 2s reconnect re-registers within the wait budget).
func waitForBridgeListen(t *testing.T, d *db.DB) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var n int
		if err := d.Read.QueryRowContext(context.Background(),
			`SELECT COUNT(*) FROM pg_stat_activity
			 WHERE datname = current_database() AND state = 'idle'
			 AND query LIKE 'LISTEN %'`).Scan(&n); err != nil {
			t.Fatalf("probe pg_stat_activity: %v", err)
		}
		if n > 0 {
			return // the bridge's LISTEN is live server-side
		}
		if time.Now().After(deadline) {
			t.Fatal("the outbox bridge never registered its LISTEN backend within 10s — the bridge is inert")
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// TestBridgeCrossInstanceFanout: the manager's poll interval is 10s —
// a frame delivered within 5s of the commit can only have arrived via
// LISTEN/NOTIFY (instance B's tailer woken by instance A's write; here
// A is the test itself, playing a second process writing through its
// own pool — the trigger is DB-side, indifferent to who commits).
func TestBridgeCrossInstanceFanout(t *testing.T) {
	d, _ := startPG(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	m := live.New(d, live.Options{
		PollInterval: 10 * time.Second, // poll disabled for the probe's purposes
		Notify:       "on",
	})
	m.Start(ctx)
	defer func() {
		cancel()
		time.Sleep(100 * time.Millisecond) // let the listener unwind its UNLISTEN
	}()

	sub := m.Subscribe([]string{"project.p1"}, "")
	defer m.Unsubscribe(sub)
	waitForBridgeListen(t, d) // the probe row must fire AFTER the LISTEN is registered

	// Commit an outbox row through a SEPARATE pool (a second instance's
	// write path): only the trigger→NOTIFY→wake chain can deliver this
	// inside the poll interval.
	insertOutboxRow(t, d, "bridge00000000000000000000000001", events.TestRunStarted, "p1")

	deadline := time.After(5 * time.Second)
	for {
		select {
		case f := <-sub.Frames():
			if f.ID != "bridge00000000000000000000000001" {
				continue
			}
			if m.Notifications() == 0 {
				t.Fatalf("frame arrived without any notification — the poll path delivered it (bridge inert?)")
			}
			return // the wake chain worked
		case <-deadline:
			t.Fatalf("no frame within 5s of the commit (poll interval 10s) — the bridge did not wake the tailer; notifications=%d", m.Notifications())
		}
	}
}

// TestBridgeNotifyIsWakeNotTransport pins the bridge's core law
// (review round, add-serverless-deploy task 3): a notification is a
// WAKE-UP, never a transport. A raw pg_notify carrying a JSON frame-
// looking payload — with NO outbox row behind it, the shape a buggy or
// hostile trigger would emit — must wake the tailer (Notifications()
// ticks) and deliver NOTHING: the tail reads the outbox past its own
// cursor; whatever rides the notify payload dies with the notification.
// If someone makes the tailer treat the payload as a frame, THIS fails.
func TestBridgeNotifyIsWakeNotTransport(t *testing.T) {
	d, _ := startPG(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	m := live.New(d, live.Options{
		PollInterval: 200 * time.Millisecond, // woken passes AND plain polls both run during the probe
		Notify:       "on",
	})
	m.Start(ctx)
	defer func() {
		cancel()
		time.Sleep(100 * time.Millisecond) // let the listener unwind its UNLISTEN
	}()
	sub := m.Subscribe([]string{"project.p1"}, "")
	defer m.Unsubscribe(sub)
	waitForBridgeListen(t, d) // the raw notification must fire AFTER the LISTEN is registered

	// The bare notification: no outbox row exists, the payload is a fake
	// frame body. Delivered through a second pool session — the channel
	// reaches the bridge's dedicated LISTEN connection regardless.
	if _, err := d.Write.ExecContext(ctx,
		`SELECT pg_notify('testorama_events', '{"fake":"frame"}')`); err != nil {
		t.Fatalf("raw pg_notify: %v", err)
	}

	// The wake must happen — the listener saw the notification.
	deadline := time.After(5 * time.Second)
	for m.Notifications() == 0 {
		select {
		case <-deadline:
			t.Fatalf("the listener never saw the raw notification (notifications=%d) — the bridge is inert", m.Notifications())
		case <-time.After(20 * time.Millisecond):
		}
	}
	// ...and NOTHING may be delivered: wait past several poll intervals
	// so the woken tail pass and the regular poll passes all come back
	// empty, then prove no frame ever landed on the subscriber.
	time.Sleep(1200 * time.Millisecond)
	for {
		select {
		case f := <-sub.Frames():
			t.Fatalf("a frame crossed the bridge from a bare notification (wake-not-transport violated): id=%q event=%q data=%s",
				f.ID, f.Event, f.Data)
		default:
			return // clean: no frame, the payload was never a transport
		}
	}
}

// TestBridgeDeliversOversizedPayload: frames ride the outbox read, so a
// payload far over Postgres' 8 KB notify payload limit arrives INTACT
// through the bridge — the notify itself only carries the event id (the
// trigger notifies NEW.id). Poll interval 10s: delivery inside 5s can
// only be the LISTEN→wake→tail chain (the fanout spec's discipline).
func TestBridgeDeliversOversizedPayload(t *testing.T) {
	d, _ := startPG(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	m := live.New(d, live.Options{
		PollInterval: 10 * time.Second, // poll disabled for the probe's purposes
		Notify:       "on",
	})
	m.Start(ctx)
	defer func() {
		cancel()
		time.Sleep(100 * time.Millisecond) // let the listener unwind its UNLISTEN
	}()
	sub := m.Subscribe([]string{"project.p1"}, "")
	defer m.Unsubscribe(sub)
	waitForBridgeListen(t, d) // the probe row must fire AFTER the LISTEN is registered

	// ~9 KB payload — over the 8 KB notify payload limit by construction.
	const blobLen = 9 * 1024
	insertOutboxRowPayload(t, d, "oversize0000000000000000000001", events.TestRunStarted, "p1",
		`{"probe":"oversize","blob":"`+strings.Repeat("x", blobLen)+`"}`)

	deadline := time.After(5 * time.Second)
	for {
		select {
		case f := <-sub.Frames():
			if f.ID != "oversize0000000000000000000001" {
				continue
			}
			if m.Notifications() == 0 {
				t.Fatalf("oversize frame arrived without a notification — the poll path delivered it (bridge inert?)")
			}
			var data map[string]any
			if err := json.Unmarshal(f.Data, &data); err != nil {
				t.Fatalf("frame data is not JSON: %v (%s)", err, f.Data)
			}
			blob, _ := data["blob"].(string)
			if len(blob) != blobLen {
				t.Fatalf("payload truncated through the bridge: blob %d bytes, want %d", len(blob), blobLen)
			}
			return // intact: the outbox row was the frame, exactly as designed
		case <-deadline:
			t.Fatalf("no frame within 5s of the commit (poll interval 10s) — the bridge did not wake the tailer; notifications=%d", m.Notifications())
		}
	}
}

// warnCounter records Warn-level messages the manager logs through
// slog.Default (startBridge's degrade path) — a tiny counting handler so
// the DDL-denied spec can pin ONE warn, not a retry storm. The forward
// target is a FRESH stderr handler, NEVER the captured default's: after
// slog.SetDefault swaps us in, the old default handler routes through
// the CURRENT default (SetDefault also rewires the log package) —
// forwarding to it recurses handler→log→handler and deadlocks.
type warnCounter struct {
	mu    sync.Mutex
	warns map[string]int
	next  slog.Handler
}

func (w *warnCounter) Enabled(_ context.Context, l slog.Level) bool { return true }

func (w *warnCounter) Handle(ctx context.Context, r slog.Record) error {
	if r.Level == slog.LevelWarn {
		w.mu.Lock()
		w.warns[r.Message]++
		w.mu.Unlock()
	}
	if w.next != nil {
		return w.next.Handle(ctx, r)
	}
	return nil
}

func (w *warnCounter) WithAttrs(_ []slog.Attr) slog.Handler { return w }
func (w *warnCounter) WithGroup(_ string) slog.Handler      { return w }

func (w *warnCounter) count(needle string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for msg, c := range w.warns {
		if strings.Contains(msg, needle) {
			n += c
		}
	}
	return n
}

// TestBridgeDDLDeniedDegradesToPolling pins the DDL-degrade law
// (bridge.go's startBridge): a pool whose role CANNOT create functions/
// triggers (the managed-PG shape — app user holds DML only) gets ONE
// warn line, the bridge stays off (Notifications() stays 0 forever),
// and frames keep flowing by POLLING — the bridge is a latency path,
// never a correctness one. A regression that turns the denied DDL into
// a boot failure or a warn-every-retry loop fails HERE.
func TestBridgeDDLDeniedDegradesToPolling(t *testing.T) {
	d, dsn := startPG(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// A DML-only login: CONNECT + schema USAGE + table/sequence grants,
	// and NOTHING else — CREATE FUNCTION would be denied for it (the
	// migrations already ran through the privileged pool above).
	for _, q := range []string{
		`CREATE ROLE testo_nodd LOGIN PASSWORD 'nodd'`,
		`GRANT CONNECT ON DATABASE testorama TO testo_nodd`,
		`GRANT USAGE ON SCHEMA public TO testo_nodd`,
		`GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO testo_nodd`,
		`GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO testo_nodd`,
	} {
		if _, err := d.Write.ExecContext(ctx, q); err != nil {
			t.Fatalf("grant setup (%s): %v", q, err)
		}
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("testo_nodd", "nodd")
	rd, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatalf("open restricted pool: %v", err)
	}
	t.Cleanup(func() { _ = rd.Close() })

	// Capture the manager's warns: it logs through slog.Default.
	orig := slog.Default()
	counter := &warnCounter{warns: map[string]int{}, next: slog.NewTextHandler(os.Stderr, nil)}
	slog.SetDefault(slog.New(counter))
	defer slog.SetDefault(orig)

	m := live.New(rd, live.Options{
		PollInterval: 200 * time.Millisecond, // polling must carry the feed
		Notify:       "on",
	})
	m.Start(ctx) // startBridge runs synchronously: the denied DDL warns HERE, once
	defer func() {
		cancel()
		time.Sleep(100 * time.Millisecond) // let the loops unwind
	}()
	if got := counter.count("trigger unavailable"); got != 1 {
		t.Fatalf("denied DDL must produce exactly ONE warn, got %d — a retry storm or a silent boot both fail this", got)
	}

	// The bridge stays off: notifications never tick, yet frames keep
	// flowing — the outbox row is committed through the PRIVILEGED pool
	// (a second instance's write path); only polling can deliver it.
	insertOutboxRow(t, d, "ddldeny00000000000000000000001", events.TestRunStarted, "p1")
	sub := m.Subscribe([]string{"project.p1"}, "")
	defer m.Unsubscribe(sub)
	deadline := time.After(5 * time.Second)
	for {
		select {
		case f := <-sub.Frames():
			if f.ID != "ddldeny00000000000000000000001" {
				continue
			}
			if m.Notifications() != 0 {
				t.Fatalf("notifications=%d with denied DDL — the bridge armed where it must have stayed off", m.Notifications())
			}
			// and still exactly one warn: no retry loop ran in the meantime
			if got := counter.count("trigger unavailable"); got != 1 {
				t.Fatalf("warn count grew to %d after delivery — the degrade must be a one-time line", got)
			}
			return // the poll fallback carried the feed, as designed
		case <-deadline:
			t.Fatalf("no frame within 5s — polling did not carry the feed after the DDL denial (notifications=%d)", m.Notifications())
		}
	}
}

// TestBridgeModeResolution: auto arms only on Postgres; SQLite keeps
// polling; off never arms (the kill switch). The waker's presence is
// observable through Notifications() staying zero AND — for sqlite —
// through the poll path still delivering frames.
func TestBridgeModeResolution(t *testing.T) {
	sq, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sq.Close() }()
	if err := sq.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	// The tailer cursor is the LEXICAL max id — the probe ids must sort
	// monotonically across iterations (real ULIDs always do).
	for i, tc := range []struct{ mode, dialect string }{
		{"auto", db.DialectSQLite},    // honest degradation: no bridge on sqlite
		{"off", db.DialectSQLite},     // the kill switch
		{"", db.DialectSQLite},        // hand-built zero Options: historical poll-only
		{"garbage", db.DialectSQLite}, // unknown token: never arms
	} {
		var d *db.DB
		if tc.dialect == db.DialectSQLite {
			d = sq
		}
		m := live.New(d, live.Options{Notify: tc.mode})
		m.Start(context.Background())
		if got := m.Notifications(); got != 0 {
			t.Errorf("mode %q on %s: notifications %d before any event", tc.mode, tc.dialect, got)
		}
		// The poll loop must still deliver: sqlite frames flow without a bridge.
		insertOutboxRow(t, d, fmt.Sprintf("pollcfg%026d", i+1), events.TestRunStarted, "px")
		sub := m.Subscribe(nil, "")
		delivered := false
		deadline := time.After(3 * time.Second)
		for !delivered {
			select {
			case <-sub.Frames():
				delivered = true
			case <-deadline:
				// 3s > default 200ms poll × a few rounds: only a broken loop misses this.
				t.Errorf("mode %q on %s: poll path did not deliver within 3s", tc.mode, tc.dialect)
				delivered = true
			}
		}
		m.Unsubscribe(sub)
	}
}
