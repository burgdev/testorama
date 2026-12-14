// bridge.go — the SSE outbox LISTEN/NOTIFY bridge (openspec
// add-serverless-deploy task 3): Postgres deployments fan outbox commits
// out to every instance near-instantly, so ingest on instance A reaches
// SSE clients connected to instance B without waiting for B's poll tick.
//
// DESIGN (the "fast-path single listener" ruling): the outbox stays the
// single source of truth — NOTIFY is only a WAKE-UP, never a transport.
// A Postgres trigger turns every event_outbox INSERT into
// pg_notify('testorama_events', <id>); each instance holds ONE dedicated
// pooled connection in LISTEN and converts a notification into a wake on
// the manager's tailer (the buffered wake channel, coalesced). The woken
// tail reads the outbox PAST ITS OWN CURSOR — the exact query the poll
// loop runs — and broadcasts in-process exactly as before. Consequences:
//   - frames never ride NOTIFY payloads (they can exceed PG's 8KB notify
//     payload limit; the outbox row is the frame),
//   - a missed notification degrades to the configured poll interval
//     (the ticker stays the fallback — correctness never depends on the
//     bridge, only latency does),
//   - hidden-run filtering, Last-Event-ID resume and visibility gating
//     are untouched (same tail path).
//
// SQLite has no server-side notify: mode auto keeps the pure poll loop
// (honest degradation); mode on against sqlite refuses at config
// validation (TESTORAMA_SSE_NOTIFY, internal/config).
//
// The trigger is ensured at bridge start — idempotent, best-effort
// runtime DDL. The migration set is deliberately portable SQL (one set,
// both dialects — a pg_notify trigger cannot live there), and a managed
// PG may deny its app user DDL rights: both cases degrade to polling
// with ONE loud warn line, never a boot failure.
package live

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	pgxstdlib "github.com/jackc/pgx/v5/stdlib"
)

// NotifyChannel is the Postgres channel the outbox trigger notifies and
// every instance's bridge listens on.
const NotifyChannel = "testorama_events"

// notifyTriggerName / notifyFnName identify the outbox bridge trigger
// (pg_trigger lookup + idempotent creation).
const (
	notifyTriggerName = "event_outbox_notify"
	notifyFnName      = "testorama_outbox_notify"
)

// bridgeRetry is the LISTEN reconnect backoff (a dropped dedicated
// connection retries forever; the poll loop keeps frames flowing in the
// meantime — the bridge is a latency path, never a correctness one).
const bridgeRetry = 2 * time.Second

// errNotPgx marks a pool whose driver is not pgx (a hand-built DB in
// tests): permanent, stops the bridge instead of retrying forever.
var errNotPgx = errors.New("pool driver is not pgx (stdlib.Conn)")

// wake signals the tailer that new outbox rows may exist (coalesced:
// buffered 1, non-blocking send — many notifications collapse into one
// tail pass, and a tail already in flight picks up whatever landed).
type wake chan struct{}

func newWake() wake { return make(chan struct{}, 1) }

func (w wake) signal() {
	select {
	case w <- struct{}{}:
	default:
	}
}

// bridgeEnabled resolves the notify mode against the dialect:
// auto → Postgres only (SQLite honestly degrades to polling); on → the
// config layer already refused sqlite, this is the defensive re-check;
// off → never.
func (m *Manager) bridgeEnabled() bool {
	switch m.opt.Notify {
	case "":
		return false
	case "on":
		if m.db.Dialect != "postgres" {
			m.log.Error("live: SSE notify forced on but the dialect is not Postgres; polling continues (TESTORAMA_SSE_NOTIFY validation was bypassed — hand-built config?)")
			return false
		}
		return true
	case "auto":
		return m.db.Dialect == "postgres"
	default:
		return false
	}
}

// startBridge arms the LISTEN/NOTIFY bridge when enabled: ensures the
// outbox trigger, then holds one dedicated pooled connection in LISTEN
// for the manager's lifetime, waking the tailer on every notification.
func (m *Manager) startBridge(ctx context.Context) {
	if !m.bridgeEnabled() {
		return
	}
	if err := m.ensureNotifyTrigger(ctx); err != nil {
		m.log.Warn("live: outbox NOTIFY trigger unavailable — the SSE bridge stays off, polling at the configured interval (a managed database may deny the app user DDL rights; the trigger is created by any instance allowed to)",
			"err", err.Error())
		return
	}
	go m.bridge(ctx)
}

// bridge holds the dedicated LISTEN connection open, reconnecting with a
// fixed backoff on transient failures. Stopped by ctx (process/server
// shutdown — the pooled connection returns to the pool UNLISTENed).
func (m *Manager) bridge(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		err := m.listenOnce(ctx)
		if ctx.Err() != nil || errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, errNotPgx) {
			m.log.Warn("live: SSE bridge unavailable (non-pgx pool); polling continues", "err", err.Error())
			return
		}
		m.log.Warn("live: LISTEN connection dropped; reconnecting (polling continues meanwhile)",
			"err", err.Error(), "retry", bridgeRetry.String())
		select {
		case <-ctx.Done():
			return
		case <-time.After(bridgeRetry):
		}
	}
}

// listenOnce checks out ONE pooled connection, registers LISTEN and
// blocks in WaitForNotification until the context dies or the connection
// errors. Every notification wakes the tailer (the wake is coalesced);
// the payload (the event id) is advisory — the tail reads past its own
// cursor, so it needs nothing from it.
func (m *Manager) listenOnce(ctx context.Context) error {
	conn, err := m.db.Write.Conn(ctx)
	if err != nil {
		return err
	}
	// Return the session to the pool un-LISTENing: a pooled backend that
	// still holds the registration would silently swallow notifications
	// for whoever borrows it next (best-effort with a short ctx detached
	// from the dying one, fix-lint-context R-LC-2: the values are kept, the
	// cancellation is dropped: the dying ctx must not cancel the cleanup
	// itself).
	defer func() {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		_, _ = conn.ExecContext(cctx, "UNLISTEN *")
		cancel()
		_ = conn.Close()
	}()
	// pre-built from the package constant (the rule's out-of-scope shape;
	// LISTEN takes no parameters and the channel never varies per request)
	listenStmt := "LISTEN " + NotifyChannel
	if _, err := conn.ExecContext(ctx, listenStmt); err != nil {
		return err
	}
	m.log.Info("live: outbox LISTEN/NOTIFY bridge active",
		"channel", NotifyChannel, "db", m.db.Dialect)
	for {
		if err := waitForNotification(ctx, conn); err != nil {
			return err
		}
		m.notified.Add(1)
		m.waker.signal()
	}
}

// waitForNotification blocks on the checked-out connection's underlying
// pgx session until one notification arrives (or ctx dies). database/sql
// hands Raw the registered driver.Conn; pgx's stdlib exposes the native
// *pgx.Conn from it — anything else is a hand-built pool the bridge
// cannot serve (errNotPgx, permanent).
func waitForNotification(ctx context.Context, conn *sql.Conn) error {
	return conn.Raw(func(driverConn any) error {
		pconn, ok := driverConn.(*pgxstdlib.Conn)
		if !ok || pconn == nil {
			return errNotPgx
		}
		_, err := pconn.Conn().WaitForNotification(ctx)
		return err
	})
}

// ensureNotifyTrigger installs the outbox → pg_notify trigger when it is
// missing (idempotent; a concurrent instance may win the race — the
// duplicate-trigger error is tolerated and re-verified). Runs once per
// process at bridge start, on the write pool.
func (m *Manager) ensureNotifyTrigger(ctx context.Context) error {
	present, err := m.notifyTriggerPresent(ctx)
	if err != nil {
		return fmt.Errorf("probe pg_trigger: %w", err)
	}
	if present {
		return nil
	}
	// One statement per Exec: pgx's default extended protocol rejects
	// multi-statement strings. CREATE OR REPLACE + DROP IF EXISTS keep a
	// re-run converging; the losing racer's CREATE TRIGGER errors and the
	// presence re-check below decides the verdict.
	// The DDL statements are pre-built from package-level CONSTANT
	// identifiers (notifyFnName/notifyTriggerName/NotifyChannel) - DDL
	// identifiers cannot be query parameters, and the names never vary
	// per request.
	createFn := `CREATE OR REPLACE FUNCTION ` + notifyFnName + `() RETURNS trigger AS $fn$
		BEGIN
			PERFORM pg_notify('` + NotifyChannel + `', NEW.id);
			RETURN NEW;
		END
		$fn$ LANGUAGE plpgsql`
	dropTrigger := `DROP TRIGGER IF EXISTS ` + notifyTriggerName + ` ON event_outbox`
	createTrigger := `CREATE TRIGGER ` + notifyTriggerName + ` AFTER INSERT ON event_outbox
		FOR EACH ROW EXECUTE FUNCTION ` + notifyFnName + `()`
	if _, err := m.db.Write.ExecContext(ctx, createFn); err != nil {
		return fmt.Errorf("create notify function: %w", err)
	}
	_, _ = m.db.Write.ExecContext(ctx, dropTrigger)
	if _, err := m.db.Write.ExecContext(ctx, createTrigger); err != nil {
		// Lost a create race or rights landed mid-flight: good iff the
		// trigger exists now.
		present, perr := m.notifyTriggerPresent(ctx)
		if perr == nil && present {
			return nil
		}
		return fmt.Errorf("create notify trigger: %w", err)
	}
	m.log.Info("live: installed the event_outbox → pg_notify trigger", "channel", NotifyChannel)
	return nil
}

// notifyTriggerPresent reports whether the bridge trigger exists on
// event_outbox (the fast path for every boot after the first).
func (m *Manager) notifyTriggerPresent(ctx context.Context) (bool, error) {
	var n int
	if err := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
		`SELECT COUNT(*) FROM pg_trigger WHERE tgname = ? AND tgrelid = 'event_outbox'::regclass`),
		notifyTriggerName).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// Notifications reports how many outbox notifications woke this
// manager's tailer since process start (diagnostics: a steady zero with
// traffic flowing means the bridge is off and polling carries the feed).
func (m *Manager) Notifications() int64 { return m.notified.Load() }
