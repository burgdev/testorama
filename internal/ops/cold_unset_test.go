package ops

// K6, the unset half (openspec add-cold-storage-tier): without a cold root
// no statement is added to a read or a sweep; and a cold backend without
// the capability moves nothing.

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// sqlLog records every statement the pools issue.
type sqlLog struct {
	mu   sync.Mutex
	seen []string
}

func (l *sqlLog) add(q string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seen = append(l.seen, strings.Join(strings.Fields(q), " "))
}

func (l *sqlLog) take() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := l.seen
	l.seen = nil
	return out
}

type logConnector struct {
	drv driver.Driver
	dsn string
	log *sqlLog
}

func (c logConnector) Driver() driver.Driver { return c.drv }

func (c logConnector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.drv.Open(c.dsn)
	if err != nil {
		return nil, err
	}
	return logConn{Conn: conn, log: c.log}, nil
}

// logConn records the statements on the context paths the sqlite driver
// implements.
type logConn struct {
	driver.Conn
	log *sqlLog
}

func (c logConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	c.log.add(q)
	return c.Conn.(driver.QueryerContext).QueryContext(ctx, q, args)
}

func (c logConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	c.log.add(q)
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, q, args)
}

func (c logConn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	c.log.add(q)
	return c.Conn.(driver.ConnPrepareContext).PrepareContext(ctx, q)
}

func (c logConn) BeginTx(ctx context.Context, o driver.TxOptions) (driver.Tx, error) {
	return c.Conn.(driver.ConnBeginTx).BeginTx(ctx, o)
}

func newLoggedEnv(t *testing.T) (*gcEnv, *sqlLog) {
	t.Helper()
	dir := t.TempDir()
	path := dbtemplate.Copy(t, dir, "ops.db")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	log := &sqlLog{}
	wrap := func(raw *sql.DB) *sql.DB {
		w := sql.OpenDB(logConnector{drv: raw.Driver(), dsn: "file:" + path + "?_pragma=busy_timeout(10000)", log: log})
		w.SetMaxOpenConns(1)
		t.Cleanup(func() { _ = w.Close(); _ = raw.Close() })
		return w
	}
	d.Read, d.Write = wrap(d.Read), wrap(d.Write)
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(400 * 24 * time.Hour)
	e := &gcEnv{t: t, d: d, store: st, fakeNow: now,
		view: RetentionView{Global: DefaultLadder(), Projects: map[string]ProjectRetention{}, ColdAfterDays: 14}}
	e.opts = GCOptions{Now: func() time.Time { return now }, MaxDeletesPerSec: 0}
	return e, log
}

// coldStatements are the statements this change adds that stand alone.
func coldStatements(seen []string) (out []string) {
	for _, q := range seen {
		if strings.Contains(q, "FROM blobs WHERE place = 'cold'") || strings.HasPrefix(q, "SELECT CASE WHEN EXISTS") ||
			strings.HasPrefix(q, "SELECT place FROM") || strings.HasPrefix(q, "UPDATE raw_packs SET place") ||
			strings.HasPrefix(q, "UPDATE blobs SET place") || strings.Contains(q, "p.place = 'hot'") || strings.Contains(q, "b.place = 'hot'") {
			out = append(out, q)
		}
	}
	return out
}

func TestColdK6UnsetRootAddsNothing(t *testing.T) {
	e, log := newLoggedEnv(t)
	_, hash := e.seedAccessRun("R1", 20, []byte("no cold root"))
	e.seedBlobRow(hash, 12, 20)
	log.take()

	rc, err := blobstore.NewReader(e.store, e.d).Get(context.Background(), storage.BlobKey(model.DefaultOrgID, hash))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(rc)
	_ = rc.Close()
	if seen := log.take(); len(seen) != 0 {
		t.Errorf("a blob read issued %d statements: %q", len(seen), seen)
	}

	if _, err := RunGC(context.Background(), e.d, e.store, e.view, e.opts); err != nil {
		t.Fatal(err)
	}
	seen := log.take()
	if len(seen) == 0 {
		t.Fatal("the log saw nothing: the pin is blind")
	}
	if added := coldStatements(seen); len(added) != 0 {
		t.Errorf("a sweep without a cold root issued: %q", added)
	}

	// The same sweep with a cold root does read the cold rows: the pin's
	// filter sees them.
	c := coldOver(t, e)
	if _, err := RunGC(context.Background(), e.d, c.pair, c.view, e.opts); err != nil {
		t.Fatal(err)
	}
	if added := coldStatements(log.take()); len(added) == 0 {
		t.Error("the filter matched nothing with a cold root")
	}
}

// K19 — a cold backend without the capability moves nothing.
func TestColdK19NotMovableMovesNothing(t *testing.T) {
	e := newColdEnv(t)
	_, key := e.blob("R1", 20, "stays")
	back, err := storage.NewFS(e.coldDir)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := storage.NewCompressed(struct{ storage.Storage }{back}, storage.DefaultCompression())
	if err != nil {
		t.Fatal(err)
	}
	e.pair = storage.NewTiered(e.store, wrapped, "fs")
	s := e.gc()
	e.wantAt(key, true, false)
	if s.ColdMovedBlobs != 0 || s.ColdErrors != 0 {
		t.Errorf("summary: %+v", s)
	}
}
