package ops

// THE ACCESS RECORDER (openspec add-access-aware-retention, design §2.4):
// one recorder per server process, holding the in-memory touched set of
// the newest read per key (a run id, an (org, hash) blob key, a pack
// key) and flushing it on a CADENCE (60 s, R3) and at the server's
// close. NEVER A WRITE PER READ: the recording call is an in-memory
// operation only — the read paths issue zero DB writes; the stamp's DB
// cost is the flush alone (the writer's time law,
// add-storage-backpressure).
//
// The flush MERGES, never regresses: last_accessed_at = MAX(., ?) (the
// scalar max — MAX on SQLite, GREATEST on Postgres), so a stale or
// retried flush cannot move a stamp backwards. A failed flush is WARNed
// and the entries stay for the next tick; a crash or a failed flush
// loses at most one cadence (60 s) of stamps — acceptable against
// day-scale graces (the stated failure mode). A row deleted mid-cadence
// loses its stamp with the row (the UPDATE matches nothing — harmless).
//
// The cap (R4): 65536 entries; an overflow drops the entry with the
// OLDEST recorded read (the least protective within the cadence — its
// access is the stalest), so the set stays bounded.

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// DefaultAccessCadence is the flush cadence (design R3): far under any
// day-scale grace, one short write transaction per tick on the
// serialized writer, 60 s of stamp loss on a hard crash immaterial
// against 14-day thresholds.
const DefaultAccessCadence = 60 * time.Second

// DefaultAccessCap is the touched-set cap (design R4): the set stays
// bounded (a few MB at the cap); the oldest-stamped entry is the least
// protective, so the loss is the least harmful.
const DefaultAccessCap = 65536

// accessFlushWait... (the server's own bound; see internal/server —
// named there, not here, the tusCloseWait precedent).

// AccessOptions tunes the recorder (tests inject clocks, cadences and
// caps; production takes the defaults).
type AccessOptions struct {
	// Cadence is the flush interval (default 60 s).
	Cadence time.Duration
	// Cap is the touched-set size bound (default 65536).
	Cap int
	// Now is the clock (default time.Now).
	Now func() time.Time
	// Log is the logger (default slog.Default).
	Log *slog.Logger
}

// stampKey is one touched-set key: table + the row's identity —
// ("testruns", run id, ""), ("blobs", org, hash), ("raw_packs", pack
// key, ""). The table name rides the key so one map serves all three
// planes and the flush groups by its own SQL.
type stampKey struct {
	table string
	a, b  string
}

// stamp is one flushed entry: the key and the newest read (unix sec).
type stamp struct {
	key stampKey
	at  int64
}

// AccessRecorder records the last access of testruns, blobs and packs
// in memory and lands them on the flush. Construct one per process
// (NewAccessRecorder), start its cadence loop on the server's lifecycle
// (Start), and settle it at close (Close: one final flush, bounded,
// best-effort). Safe for concurrent use; the Touch family never blocks
// on the database.
type AccessRecorder struct {
	db      *db.DB
	log     *slog.Logger
	now     func() time.Time
	cadence time.Duration
	cap     int

	// mu guards entries (the touched set: the newest read per key).
	mu      sync.Mutex
	entries map[stampKey]int64

	// flushMu serializes flushes (the cadence loop's and Close's): two
	// flushes racing would both land (the merge makes them idempotent),
	// but one at a time keeps the touched-set bookkeeping simple.
	flushMu sync.Mutex

	// loopDone closes when the cadence loop returns (nil until Start).
	loopDone chan struct{}

	// stmts/rows are the flush's own accounting (the counting double's
	// cell reads them): flush UPDATE statements issued and rows merged.
	// The Touch family never touches them — zero DB writes on the read
	// paths is the law, and the counters are the proof.
	stmts atomic.Int64
	rows  atomic.Int64
}

// NewAccessRecorder builds the recorder over the DB (the flush's
// MAX/GREATEST follows the DB's dialect).
func NewAccessRecorder(d *db.DB, opts AccessOptions) *AccessRecorder {
	if opts.Cadence <= 0 {
		opts.Cadence = DefaultAccessCadence
	}
	if opts.Cap <= 0 {
		opts.Cap = DefaultAccessCap
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	return &AccessRecorder{
		db:      d,
		log:     opts.Log,
		now:     opts.Now,
		cadence: opts.Cadence,
		cap:     opts.Cap,
		entries: map[stampKey]int64{},
	}
}

// TouchRun records a run-scoped read (the stamp lands with the flush).
func (r *AccessRecorder) TouchRun(runID string) {
	r.touch(stampKey{table: "testruns", a: runID})
}

// TouchBlob records a read of a blob (org, hash) — a byte plane's
// blob-keyed serve.
func (r *AccessRecorder) TouchBlob(org, hash string) {
	r.touch(stampKey{table: "blobs", a: org, b: hash})
}

// TouchPack records a read of a pack (its storage key) — a byte plane's
// packed-member serve.
func (r *AccessRecorder) TouchPack(packKey string) {
	r.touch(stampKey{table: "raw_packs", a: packKey})
}

// touch coalesces the read into the touched set: the newest read per
// key wins (N reads of one key cost one entry), and an overflow drops
// the entry with the oldest recorded read. In-memory only.
func (r *AccessRecorder) touch(k stampKey) {
	if r == nil || k.a == "" {
		return
	}
	at := r.now().Unix()
	r.mu.Lock()
	defer r.mu.Unlock()
	if cur, ok := r.entries[k]; !ok || at > cur {
		r.entries[k] = at
	}
	if len(r.entries) > r.cap {
		var oldest stampKey
		min := int64(1<<62 - 1)
		for k2, v := range r.entries {
			if v < min {
				min, oldest = v, k2
			}
		}
		delete(r.entries, oldest)
	}
}

// lenEntries is the touched set's size (the overflow cell's read).
func (r *AccessRecorder) lenEntries() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.entries)
}

// Start starts the cadence loop on the caller's lifecycle (the
// server's own base context): one flush per cadence, ended by the
// context. The loop does NOT flush on exit — Close owns the final
// flush (a mid-close cadence tick under a cancelled context would
// abort its transaction anyway).
func (r *AccessRecorder) Start(ctx context.Context) {
	if r.loopDone == nil {
		r.loopDone = make(chan struct{})
	}
	go r.Run(ctx)
}

// Run is the cadence loop (started by Start; direct use is for tests
// that want the loop's lifecycle in hand). Returns when ctx ends.
func (r *AccessRecorder) Run(ctx context.Context) {
	if r.loopDone == nil {
		r.loopDone = make(chan struct{})
	}
	defer close(r.loopDone)
	t := time.NewTicker(r.cadence)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			// A failed flush is WARNed inside; the entries stay for the
			// next tick (the WARN-and-retry law).
			_ = r.Flush(ctx)
		}
	}
}

// Done reports the loop's end (closed when Run returns; nil channel
// before Start — the close wait treats that as already gone).
func (r *AccessRecorder) Done() <-chan struct{} {
	return r.loopDone
}

// Flush lands the touched set now: per-entry MAX-merged UPDATEs (one
// transaction on SQLite, one commit per statement on Postgres), the
// flushed entries dropped on success (the entries stay on failure for
// the next tick). A row deleted mid-cadence matches nothing — harmless.
func (r *AccessRecorder) Flush(ctx context.Context) error {
	r.flushMu.Lock()
	defer r.flushMu.Unlock()

	r.mu.Lock()
	if len(r.entries) == 0 {
		r.mu.Unlock()
		return nil
	}
	snap := make([]stamp, 0, len(r.entries))
	for k, v := range r.entries {
		snap = append(snap, stamp{key: k, at: v})
	}
	r.mu.Unlock()
	sort.Slice(snap, func(i, j int) bool {
		if snap[i].key.table != snap[j].key.table {
			return snap[i].key.table < snap[j].key.table
		}
		if snap[i].key.a != snap[j].key.a {
			return snap[i].key.a < snap[j].key.a
		}
		return snap[i].key.b < snap[j].key.b
	})

	// SQLite: one transaction, one turn of the serialized writer. Postgres:
	// one statement, one commit: a transaction would hold every flushed row's
	// lock to its end and close a lock cycle with an ingest transaction (the
	// run row, then a blob row). A partial flush is safe: the merge is
	// idempotent and a failure keeps every entry.
	var ex interface {
		ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	} = r.db.Write
	commit, rollback := func() error { return nil }, func() {}
	if r.db.Dialect != db.DialectPostgres {
		tx, err := r.db.Write.BeginTx(ctx, nil)
		if err != nil {
			r.warnFlush(err)
			return err
		}
		ex, commit, rollback = tx, tx.Commit, func() { _ = tx.Rollback() }
	}
	// The scalar max: MAX on SQLite, GREATEST on Postgres (one
	// convention, stated per dialect — the merge never regresses).
	maxFn := "MAX"
	if r.db.Dialect == db.DialectPostgres {
		maxFn = "GREATEST"
	}
	for _, e := range snap {
		q, args := r.flushStatement(maxFn, e)
		res, err := ex.ExecContext(ctx, r.db.Rebind(q), args...)
		if err != nil {
			rollback()
			r.warnFlush(err)
			return err
		}
		r.stmts.Add(1)
		if n, _ := res.RowsAffected(); n > 0 {
			r.rows.Add(n)
		}
	}
	if err := commit(); err != nil {
		r.warnFlush(err)
		return err
	}
	// Success: drop the entries whose recorded read has not advanced
	// since the snapshot (a newer Touch in between keeps its entry).
	r.mu.Lock()
	for _, e := range snap {
		if cur, ok := r.entries[e.key]; ok && cur <= e.at {
			delete(r.entries, e.key)
		}
	}
	r.mu.Unlock()
	return nil
}

// flushStatement builds one entry's merge UPDATE for its table.
func (r *AccessRecorder) flushStatement(maxFn string, e stamp) (string, []any) {
	set := fmt.Sprintf("last_accessed_at = %s(last_accessed_at, ?)", maxFn)
	switch e.key.table {
	case "blobs":
		return "UPDATE blobs SET " + set + " WHERE org_id = ? AND hash = ?", []any{e.at, e.key.a, e.key.b}
	case "raw_packs":
		return "UPDATE raw_packs SET " + set + " WHERE storage_key = ?", []any{e.at, e.key.a}
	default:
		return "UPDATE testruns SET " + set + " WHERE id = ?", []any{e.at, e.key.a}
	}
}

// warnFlush logs the failed flush (WARN) — the entries stay for the
// next tick; the loss of one cadence is the stated failure mode.
func (r *AccessRecorder) warnFlush(err error) {
	r.log.Warn("access: recorder flush failed (stamps stay for the next cadence)",
		"err", err.Error())
}

// Close settles the recorder: one final flush, bounded by the caller's
// context (the server's accessFlushWait), best-effort — a failure past
// the bound logs and proceeds — and the cadence loop gone (it ended
// with its context; the wait is bounded by the same deadline). The
// lost cadence is the stamp law's stated failure mode.
func (r *AccessRecorder) Close(ctx context.Context) error {
	err := r.Flush(ctx)
	if err != nil {
		r.log.Warn("access: recorder final flush did not settle at close; proceeding",
			"err", err.Error())
	}
	if r.loopDone != nil {
		select {
		case <-r.loopDone:
		case <-ctx.Done():
			r.log.Warn("access: recorder cadence loop did not settle at close; proceeding")
		}
	}
	return err
}

// accessFlushStats is the counting double's read (the internal test
// seam): the flush's statements issued and rows merged.
func (r *AccessRecorder) accessFlushStats() (stmts, rows int64) {
	return r.stmts.Load(), r.rows.Load()
}
