// Package db opens the database (SQLite or Postgres, architecture §3.1) and
// applies goose migrations from a single portable SQL set.
//
// SQLite discipline (Opus review, normative, hardened by the locked-517
// incident): single serialized writer — the Write pool has
// max-open-conns=1 — plus WAL, busy_timeout and foreign keys on. The
// Write pool additionally begins transactions IMMEDIATELY (_txlock): a
// plain deferred BEGIN takes only a read snapshot, and when a SECOND
// process writes to the same file mid-transaction (testorama job run on
// cron, a worker-role replica, reconcile --repair), the snapshot goes
// stale and the first write fails SQLITE_BUSY_SNAPSHOT (517) at once —
// busy_timeout never fires for it (SQLite does not invoke the busy
// handler for snapshot staleness: retrying cannot help). BEGIN IMMEDIATE
// takes the write lock up front, under busy_timeout, so there is no
// read-to-write upgrade window at all. The Read pool is a separate
// connection set that benefits from concurrent WAL readers (nothing
// writes through it, so its transactions stay deferred). Postgres needs
// no serialization: both pools are ordinary pgx pools and the unique
// indexes settle races with a retry.
package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // postgres driver via database/sql
	"github.com/pressly/goose/v3"
	// The modernc sqlite driver links behind the !srv build tag
	// (internal/db/sqlite_driver.go — openspec add-serverless-deploy: the
	// serverless flavor is PG-only and drops the ~10MB pure-Go driver from
	// its closure; every other build registers it exactly as before).
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// MigrationsFS returns the migration files visible to a dialect — the
// exported form for out-of-package callers (the up/down cycle test's
// provider, doctor-class tooling): dialect-split twins are filtered to
// the caller's engine.
func MigrationsFS(dialect string) (fs.FS, error) {
	return migrations(dialect)
}

// migrations returns the SQL files at the FS root (goose globs at root).
// Dialect-split files (add-storage-v2): a migration whose portable
// parts cannot express both engines ships as a PAIR —
// <n>_name.sqlite.sql + <n>_name.postgres.sql — and only the current
// dialect's twin is visible to the provider (goose rejects duplicate
// versions, so the filter runs before collection). Unmarked files
// stay shared: the "single portable SQL set" policy governs
// everything that is portable.
func migrations(dialect string) (fs.FS, error) {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return nil, err
	}
	return &dialectFS{FS: sub, dialect: dialect}, nil
}

// dialectFS hides the other dialect's split files (suffix convention:
// .sqlite.sql / .postgres.sql).
type dialectFS struct {
	fs.FS
	dialect string
}

func (d *dialectFS) Open(name string) (fs.File, error) {
	if d.hide(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return d.FS.Open(name)
}

func (d *dialectFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if rds, ok := d.FS.(fs.ReadDirFS); ok {
		ents, err := rds.ReadDir(name)
		if err != nil {
			return nil, err
		}
		out := ents[:0]
		for _, e := range ents {
			if !d.hide(e.Name()) {
				out = append(out, e)
			}
		}
		return out, nil
	}
	return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrInvalid}
}

func (d *dialectFS) hide(name string) bool {
	base := path.Base(name)
	for _, split := range [...]string{DialectSQLite, DialectPostgres} {
		if split != d.dialect && strings.HasSuffix(base, "."+split+".sql") {
			return true
		}
	}
	return false
}

// Dialect names ("sqlite" / "postgres") used by callers that need dialect SQL.
const (
	DialectSQLite   = "sqlite"
	DialectPostgres = "postgres"
)

// SQLiteBusyTimeout is the SQLite write pool's busy timeout — how long
// the database's busy handler waits out another writer of the same file
// (cross-process batches: `job run` on cron, worker replicas) before
// SQLITE_BUSY. 30 s, raised from 10 s by the locked-517 incident. Exported
// so the jobs registry's release bound derives from it (internal/ops,
// fix-job-lease-lifetime: the release outlives the loop's cancellation by
// this plus the family's five seconds) and the two cannot drift: the DSN
// openSQLite builds carries this value and no other.
const SQLiteBusyTimeout = 30 * time.Second

// DB bundles the read and write pools. Write is serialized for SQLite;
// for Postgres it is a normal pool (uniqueness + retry handles races).
type DB struct {
	Read    *sql.DB
	Write   *sql.DB
	Dialect string
	// path is the SQLite file (empty on Postgres) — the auto_vacuum
	// conversion's disk guard and WAL checkpoint need it.
	path string
}

// Open connects to the database named by raw ("sqlite://path" or
// "postgres://dsn") and returns its read/write pools.
func Open(ctx context.Context, raw string) (*DB, error) {
	scheme, rest, err := splitURL(raw)
	if err != nil {
		return nil, err
	}
	switch scheme {
	case "sqlite", "sqlite3":
		return openSQLite(rest)
	case "postgres", "postgresql":
		return openPostgres(ctx, raw)
	default:
		return nil, fmt.Errorf("db: unsupported scheme %q (want sqlite:// or postgres://)", scheme)
	}
}

func openSQLite(path string) (*DB, error) {
	if path == "" {
		return nil, fmt.Errorf("db: sqlite URL needs a file path")
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // G703: dir is filepath.Dir of the service's own database file, the path of the operator's TESTORAMA_DB sqlite URL (the operator's configuration, never a network input); the directory is the service's own, 0750 (fix-lint-gosec, R-LG-4)
			return nil, fmt.Errorf("db: create data dir: %w", err)
		}
	}
	// Pragmas per the SQLite discipline: WAL, busy timeout, FK enforcement,
	// NORMAL sync is safe with WAL and keeps ingest fast. busy_timeout is
	// 30s (raised from 10s by the locked-517 incident): cross-process
	// writers sharing the file (job run on cron, worker replicas) now wait
	// out each other's batches instead of surfacing SQLITE_BUSY.
	//
	// Two DSNs, one pragma apart. Every _pragma here runs at EVERY
	// connection open, so the read pool's DSN carries no pragma that takes
	// the database's write lock: these seven are connection-local settings
	// or (journal_mode(WAL)) a no-op on a file already in WAL. The eighth,
	// auto_vacuum, takes the write lock, and the write pool's DSN alone
	// carries it (below).
	dsn := "file:" + path +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(" + strconv.Itoa(int(SQLiteBusyTimeout/time.Millisecond)) + ")" +
		"&_pragma=foreign_keys(ON)" +
		"&_pragma=synchronous(NORMAL)" +
		// WAL hygiene + read-path working set (advisor items 3/7,
		// fix-db-bloat-and-storage-view): without journal_size_limit a
		// post-VACUUM (or any large-write) WAL stays at its high-water mark
		// on disk — the shrink would make the disk WORSE; 64MiB bounds it
		// (checkpoints truncate it back). The default 2MB page cache is
		// tiny for 1GB databases — 64MB keeps the usage scans off the OS
		// page cache round-trips; a modest mmap lets reads share pages.
		"&_pragma=journal_size_limit(67108864)" +
		"&_pragma=cache_size(-65536)" +
		"&_pragma=mmap_size(134217728)"
	// auto_vacuum=INCREMENTAL (fix-db-bloat-and-storage-view): purged
	// rows' pages return to the OS on PRAGMA incremental_vacuum (the gc
	// sweep runs it after its delete passes). The WRITE pool's DSN alone
	// carries it (fix-sqlite-auto-vacuum-lock): the pragma takes the
	// database's write lock at open, and on the read pool every connection
	// first opened under a write transaction stalled for busy_timeout and
	// failed SQLITE_BUSY. The setting lives in the file header, which a
	// read connection reads with no pragma. The driver runs it before
	// journal_mode(WAL) on a fresh file (it sorts the _pragma list:
	// auto_vacuum before journal_mode), so a fresh file whose first
	// connection is the write pool's carries the flag from creation; on a
	// database created before fix-db-bloat-and-storage-view the
	// connection-level pragma is inert until Migrate's one-time VACUUM
	// converts the file — see Migrate.
	//
	// The write pool takes the write lock at BEGIN (_txlock=immediate):
	// no deferred read-to-write upgrade window, hence no SQLITE_BUSY_
	// SNAPSHOT from a second process's interleaved commit. See the package
	// comment. Harmless for Postgres (this DSN is SQLite-only).
	write, err := sql.Open("sqlite", dsn+"&_pragma=auto_vacuum(INCREMENTAL)&_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("db: open sqlite (write): %w", err)
	}
	write.SetMaxOpenConns(1) // the single serialized writer
	write.SetMaxIdleConns(1)
	write.SetConnMaxLifetime(0)

	read, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("db: open sqlite (read): %w", err)
	}
	read.SetMaxOpenConns(8)
	read.SetConnMaxLifetime(0)
	return &DB{Read: read, Write: write, Dialect: DialectSQLite, path: path}, nil
}

func openPostgres(ctx context.Context, raw string) (*DB, error) {
	write, err := sql.Open("pgx", raw)
	if err != nil {
		return nil, fmt.Errorf("db: open postgres: %w", err)
	}
	write.SetMaxOpenConns(8)
	read, err := sql.Open("pgx", raw)
	if err != nil {
		return nil, fmt.Errorf("db: open postgres (read): %w", err)
	}
	read.SetMaxOpenConns(8)
	// Retry the initial ping: Postgres may reset connections while finishing
	// startup (docker-compose/testcontainers race), and the server binary must
	// also tolerate starting alongside a cold database.
	pingCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	for attempt := 0; ; attempt++ {
		perr := write.PingContext(pingCtx)
		if perr == nil {
			break
		}
		if attempt >= 20 || pingCtx.Err() != nil {
			return nil, fmt.Errorf("db: ping postgres: %w", perr)
		}
		select {
		case <-time.After(1500 * time.Millisecond):
		case <-pingCtx.Done():
			return nil, fmt.Errorf("db: ping postgres: %w", perr)
		}
	}
	warnNonCCollation(pingCtx, write)
	return &DB{Read: read, Write: write, Dialect: DialectPostgres}, nil
}

// warnNonCCollation implements the COLLATE "C" ruling (add-orgs-tenancy
// design rule 10): byte-wise comparison on TEXT id columns — locale-aware
// collation is slower AND sorts ULID/base32 correctly only under C. The
// collation is a DATABASE-level property (created with LC_COLLATE='C'
// LC_CTYPE='C' TEMPLATE template0 — see the deploy how-to), so db.Open()
// only WARNS when SHOW lc_collate reports a non-C locale: byte-wise order
// is then not guaranteed; ids still function, only ordering/compare cost
// degrades. SQLite TEXT is BINARY by default — nothing to do there.
// Encoding (UTF8) is untouched: human-language storage is unaffected.
func warnNonCCollation(ctx context.Context, pool *sql.DB) {
	var coll string
	if err := pool.QueryRowContext(ctx, `SHOW lc_collate`).Scan(&coll); err != nil {
		return // never block boot on the probe
	}
	if !strings.EqualFold(coll, "C") {
		slog.Warn("postgres lc_collate is not \"C\": id ordering/compare degrades (byte-wise order not guaranteed); recreate the database with LC_COLLATE='C' LC_CTYPE='C' TEMPLATE template0 (see the deploy how-to)",
			"lc_collate", coll)
	}
}

// Migrate applies all embedded goose migrations (idempotent).
func (d *DB) Migrate(ctx context.Context) error {
	dialect := goose.DialectSQLite3
	if d.Dialect == DialectPostgres {
		dialect = goose.DialectPostgres
	}
	mfs, err := migrations(d.Dialect)
	if err != nil {
		return fmt.Errorf("db: migrations fs: %w", err)
	}
	provider, err := goose.NewProvider(dialect, d.Write, mfs)
	if err != nil {
		return fmt.Errorf("db: goose provider: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("db: migrate up: %w", err)
	}
	// Storage-v2 content pass (add-storage-v2): SQL cannot zstd, so
	// pre-existing rows are rewritten here (steps compressed, attachment
	// refs retired). Runs BEFORE the auto_vacuum conversion below when
	// both are due: the conversion's VACUUM then compacts the label wave
	// (00043) AND the content wave in one rewrite. Resumable via the
	// storage_meta cursor; a failure warns and retries at the next boot
	// (never blocks serving on a partially rewritten DB — the codec is
	// transparent to both shapes).
	if err := d.runStorageV2Backfill(ctx); err != nil {
		slog.Warn("db: storage_v2 backfill incomplete (resumed at next boot)", "err", err.Error())
	}
	// Message-search dictionary pass (add-message-search): SQL cannot
	// sha256, so pre-existing rows resolve their message/trace hashes
	// here — the same resumable-cursor shape (00044's marker; rows born
	// after the writer change carry ids at insert and pass untouched).
	// Runs after the storage-v2 pass so a due auto_vacuum conversion
	// (below) compacts both waves in one rewrite when both land together.
	if err := d.runMessageSearchBackfill(ctx); err != nil {
		slog.Warn("db: message_search backfill incomplete (resumed at next boot)", "err", err.Error())
	}
	// Numeric property projection pass (fable B3-01, migration 00045):
	// SQL cannot parse the strict decimal grammar portably (SQLite's
	// CAST coerces junk to 0, Postgres's raises 22P02), so pre-existing
	// testrun_properties rows get their num_value computed here — the
	// same resumable-cursor shape; rows born after the writer change
	// carry the projection at insert and pass untouched.
	if err := d.runPropsNumBackfill(ctx); err != nil {
		slog.Warn("db: props_num backfill incomplete (resumed at next boot)", "err", err.Error())
	}
	// One-time auto_vacuum conversion (fix-db-bloat-and-storage-view):
	// databases created before INCREMENTAL was the default keep the NONE
	// flag in their header until a VACUUM rewrites the file — without it,
	// retention purges free pages internally but page_count (the DB-bytes
	// probe, and the file on disk) NEVER shrinks: the owner-shape report's
	// "DB only grows" half. A fresh database whose first connection is the
	// write pool's carries the flag from creation (the write pool's DSN)
	// and skips this in one cheap pragma read; one first opened by a read
	// connection is born NONE (the pragma is inert once page 1 exists) and
	// converts here too (fix-sqlite-auto-vacuum-lock).
	if d.Dialect == DialectSQLite {
		var mode int
		if err := d.Read.QueryRowContext(ctx, `PRAGMA auto_vacuum`).Scan(&mode); err == nil && mode != 2 {
			// The conversion rewrites the whole file under an exclusive
			// lock: guard the DISK first (advisor item 3) — VACUUM needs
			// roughly a second copy of the database free, and in WAL mode
			// the rewrite streams through the -wal; without enough headroom
			// the attempt fails (and, unguarded, would retry that rewrite
			// at EVERY boot). Free-space unknown (non-statfs platforms) →
			// decline: no conversion rather than an unguarded rewrite.
			var pages, pageSize int64
			perr1 := d.Read.QueryRowContext(ctx, `PRAGMA page_count`).Scan(&pages)
			perr2 := d.Read.QueryRowContext(ctx, `PRAGMA page_size`).Scan(&pageSize)
			dbBytes := uint64(pages * pageSize) //nolint:gosec // G115: pages and pageSize are PRAGMA page_count (never negative) and page_size (a power of two, 512 to 65536) scanned as int64; a failed scan leaves 0 and the guard declines on the probe error below; the product is far below MaxInt64 (fix-lint-gosec, R-LG-1)
			free, ferr := freeBytes(filepath.Dir(d.path))
			if perr1 != nil || perr2 != nil {
				// An unknown size would zero the guard's requirement — decline.
				slog.Warn("db: auto_vacuum conversion skipped — size probe failed", "page_count_err", fmt.Sprint(perr1), "page_size_err", fmt.Sprint(perr2))
			} else if ferr != nil {
				slog.Warn("db: auto_vacuum conversion skipped — free-space probe failed", "err", ferr.Error())
			} else if free < 2*dbBytes+(64<<20) {
				slog.Warn("db: auto_vacuum conversion skipped — not enough free disk (needs ~2x the database; run `testorama db compact`-class maintenance with headroom, or free space and restart)",
					"db_bytes", dbBytes, "free_bytes", free)
			} else {
				start := time.Now()
				// Two statements, two Execs: VACUUM cannot run inside a
				// transaction, and a multi-statement Exec under
				// _txlock=immediate wraps in one.
				if _, perr := d.Write.ExecContext(ctx, `PRAGMA auto_vacuum = INCREMENTAL`); perr != nil {
					slog.Warn("db: auto_vacuum conversion failed; retaining NONE mode (retried on the next boot)", "err", perr.Error())
				} else if _, verr := d.Write.ExecContext(ctx, `VACUUM`); verr != nil {
					slog.Warn("db: auto_vacuum conversion failed; retaining NONE mode (retried on the next boot)", "err", verr.Error())
				} else {
					// The rewrite streamed through the WAL: truncate it back
					// NOW or the -wal keeps the whole-database high-water mark
					// on disk (the shrink would otherwise make disk worse).
					if _, cerr := d.Write.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); cerr != nil {
						slog.Warn("db: post-conversion WAL checkpoint failed (wal truncates on the next one)", "err", cerr.Error())
					}
					slog.Info("db: converted to auto_vacuum=INCREMENTAL (pages now return after purges)",
						"took", time.Since(start).Round(time.Millisecond).String(),
						"db_bytes", dbBytes)
				}
			}
		}
	}
	return nil
}

// LatestEmbeddedMigration returns the largest migration number compiled
// into the binary (doctor compares it with the applied goose version).
func LatestEmbeddedMigration() int {
	ents, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return 0
	}
	latest := 0
	for _, e := range ents {
		name := e.Name()
		if i := strings.IndexByte(name, '_'); i > 0 {
			if n, err := strconv.Atoi(name[:i]); err == nil && n > latest {
				latest = n
			}
		}
	}
	return latest
}

// Close closes both pools.
func (d *DB) Close() error {
	var first error
	if err := d.Read.Close(); err != nil {
		first = err
	}
	if err := d.Write.Close(); err != nil && first == nil {
		first = err
	}
	return first
}

// Rebind rewrites `?` placeholders to the dialect's form ($1, $2, … for
// Postgres; unchanged for SQLite). Queries in this codebase contain no
// literal `?` inside string constants, so positional rewriting is safe.
func (d *DB) Rebind(query string) string {
	if d.Dialect != DialectPostgres {
		return query
	}
	var b strings.Builder
	n := 0
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			n++
			fmt.Fprintf(&b, "$%d", n)
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

// Placeholder resolves the dialect's placeholder for a bind parameter.
func (d *DB) Placeholder(n int) string {
	if d.Dialect == DialectPostgres {
		return fmt.Sprintf("$%d", n)
	}
	return "?"
}

// Placeholders builds a comma-joined list of n placeholders for the dialect.
func (d *DB) Placeholders(from, n int) string {
	parts := make([]string, n)
	for i := 0; i < n; i++ {
		parts[i] = d.Placeholder(from + i)
	}
	return strings.Join(parts, ",")
}

func splitURL(raw string) (scheme, rest string, err error) {
	i := strings.Index(raw, "://")
	if i <= 0 {
		return "", "", fmt.Errorf("db: %q needs a scheme (sqlite:// or postgres://)", raw)
	}
	return raw[:i], raw[i+3:], nil
}

// IsSQLiteBusy reports whether err is SQLite lock contention — the
// SQLITE_BUSY primary code (5), including the extended forms the driver
// surfaces verbatim: SQLITE_BUSY_RECOVERY (261), SQLITE_BUSY_SNAPSHOT
// (517, the stale-snapshot read-to-write upgrade) and SQLITE_BUSY_TIMEOUT
// (773). busy_timeout only waits out TRANSIENT contention; callers use
// this to decide whether restarting an idempotent transaction (fresh
// snapshot / fresh lock attempt) can converge where waiting cannot.
// IsSQLiteBusy lives in the tag-split pair sqlite_driver.go /
// sqlite_none.go (the srv build links no sqlite driver at all — its
// answer is a constant false).

// RetryOnBusy runs fn, restarting it WHOLE while its error classifies as
// SQLite lock contention (IsSQLiteBusy), up to `attempts` calls with
// exponentially growing pauses between them (p, 2p, 4p …). Non-contention
// errors pass through after the first call; a context cancellation during
// a backoff returns the pending error at once. Generic so every
// busy-class seam shares one bounded-retry shape (fix-b5-quick B5-04):
// the ingest batch commit, the post-commit attachment lane, and the ops
// job registry. Bounded on purpose — a permanently-held lock must
// surface, not spin.
func RetryOnBusy[T any](ctx context.Context, attempts int, pause time.Duration, fn func() (T, error)) (T, error) {
	var out T
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return out, err
			case <-time.After(pause * (1 << (attempt - 1))):
			}
		}
		out, err = fn()
		if err == nil || !IsSQLiteBusy(err) {
			return out, err
		}
	}
	return out, err
}
