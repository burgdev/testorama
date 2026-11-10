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

// migrations returns the SQL files at the FS root (goose globs at root).
func migrations() (fs.FS, error) {
	return fs.Sub(migrationsFS, "migrations")
}

// Dialect names ("sqlite" / "postgres") used by callers that need dialect SQL.
const (
	DialectSQLite   = "sqlite"
	DialectPostgres = "postgres"
)

// DB bundles the read and write pools. Write is serialized for SQLite;
// for Postgres it is a normal pool (uniqueness + retry handles races).
type DB struct {
	Read    *sql.DB
	Write   *sql.DB
	Dialect string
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
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("db: create data dir: %w", err)
		}
	}
	// Pragmas per the SQLite discipline: WAL, busy timeout, FK enforcement,
	// NORMAL sync is safe with WAL and keeps ingest fast. busy_timeout is
	// 30s (raised from 10s by the locked-517 incident): cross-process
	// writers sharing the file (job run on cron, worker replicas) now wait
	// out each other's batches instead of surfacing SQLITE_BUSY.
	dsn := "file:" + path +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(30000)" +
		"&_pragma=foreign_keys(ON)" +
		"&_pragma=synchronous(NORMAL)"
	// The write pool takes the write lock at BEGIN (_txlock=immediate):
	// no deferred read-to-write upgrade window, hence no SQLITE_BUSY_
	// SNAPSHOT from a second process's interleaved commit. See the package
	// comment. Harmless for Postgres (this DSN is SQLite-only).
	write, err := sql.Open("sqlite", dsn+"&_txlock=immediate")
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
	return &DB{Read: read, Write: write, Dialect: DialectSQLite}, nil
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
	mfs, err := migrations()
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
