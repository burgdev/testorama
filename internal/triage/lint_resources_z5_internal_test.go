// lint_resources_z5_internal_test.go: the error-path tests of openspec
// fix-lint-resources, Z5 (internal/triage's product files), design 7's
// M-R2 and M-R3. The linter's `rows.Err` findings and the `%w`
// conversions are error-path changes, so each changed path that a test
// can reach is proven red on the before tree (the partial result
// served, the cause unreachable) and green after (a scratch edit that
// removes the check, or puts a `%v` back, turns it red again).
//
// THE SEAM: a driver wrapper on the READ pool (the query package's
// querycount_test.go connector shape, the Z1 and Z4 lanes' rows shape)
// whose rows, at a named step, fail with a plain driver error while the
// context stays live: database/sql stores the step's error in the rows
// and answers it from rows.Err, exactly the "error after the loop" the
// linter names.
package triage

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// z5StepSeam names one read (a predicate on its text) and the step at
// which its rows fail; hits counts the queries it wrapped, so a test
// can tell a seam never reached from a tree that passes.
type z5StepSeam struct {
	match     func(query string) bool
	failAfter int // rows delivered untouched before the failing step
	stepErr   error
	hits      int
}

// z5StepRows delivers failAfter rows untouched; the step after it fails
// as the linter's "error after the loop" does.
type z5StepRows struct {
	driver.Rows
	seam *z5StepSeam
	n    int
}

func (r *z5StepRows) Next(dest []driver.Value) error {
	if r.n >= r.seam.failAfter {
		return r.seam.stepErr
	}
	if err := r.Rows.Next(dest); err != nil {
		return err
	}
	r.n++
	return nil
}

// z5StepConn wraps the driver conn: QueryContext hands a matched
// query's rows to z5StepRows; every other interface goes to the inner
// conn.
type z5StepConn struct {
	driver.Conn
	seam *z5StepSeam
}

func (c *z5StepConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil || !c.seam.match(query) {
		return rows, err
	}
	c.seam.hits++
	return &z5StepRows{Rows: rows, seam: c.seam}, nil
}

func (c *z5StepConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if pc, ok := c.Conn.(driver.ConnPrepareContext); ok {
		return pc.PrepareContext(ctx, query)
	}
	return c.Prepare(query)
}

func (c *z5StepConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if ec, ok := c.Conn.(driver.ExecerContext); ok {
		return ec.ExecContext(ctx, query, args)
	}
	return nil, driver.ErrSkip
}

func (c *z5StepConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if bt, ok := c.Conn.(driver.ConnBeginTx); ok {
		return bt.BeginTx(ctx, opts)
	}
	return c.Begin()
}

type z5StepDriver struct {
	inner driver.Driver
	seam  *z5StepSeam
}

func (d *z5StepDriver) Open(name string) (driver.Conn, error) {
	conn, err := d.inner.Open(name)
	if err != nil {
		return nil, err
	}
	return &z5StepConn{Conn: conn, seam: d.seam}, nil
}

type z5DSNConnector struct {
	drv driver.Driver
	dsn string
}

func (c z5DSNConnector) Connect(context.Context) (driver.Conn, error) { return c.drv.Open(c.dsn) }
func (c z5DSNConnector) Driver() driver.Driver                        { return c.drv }

// z5ReadDSN mirrors db.openSQLite's read-pool DSN (the pragmas the real
// pool carries; kept adjacent to the seam so drift is visible).
func z5ReadDSN(path string) string {
	return "file:" + path +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(30000)" +
		"&_pragma=foreign_keys(ON)" +
		"&_pragma=synchronous(NORMAL)" +
		"&_pragma=journal_size_limit(67108864)" +
		"&_pragma=cache_size(-65536)" +
		"&_pragma=mmap_size(134217728)"
}

// z5Service opens a copy of the template this binary migrated once (openspec
// add-db-template-fixture, design 2) through db.Open with no Migrate; the
// service and the file's path (z5ArmRead rebuilds the read pool's DSN from
// it, a second connection on the copy's own path).
func z5Service(t *testing.T) (*Service, string) {
	t.Helper()
	path := dbtemplate.Copy(t, t.TempDir(), "z5.db")
	d, err := db.Open(t.Context(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	s := NewService(d, DefaultSettings())
	// The GC's warn lines go to the test's buffer, never the default logger.
	s.log = slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	return s, path
}

// z5ArmRead replaces the service's read pool with one behind the seam;
// the raw pool is restored before the DB's own cleanup closes it.
func z5ArmRead(t *testing.T, s *Service, path string, seam *z5StepSeam) {
	t.Helper()
	raw := s.db.Read
	wrapped := sql.OpenDB(z5DSNConnector{drv: &z5StepDriver{inner: raw.Driver(), seam: seam}, dsn: z5ReadDSN(path)})
	t.Cleanup(func() { _ = wrapped.Close(); s.db.Read = raw })
	s.db.Read = wrapped
}

func z5Must(t *testing.T, s *Service, q string, args ...any) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(q), args...); err != nil {
		t.Fatalf("seed: %v", err)
	}
}

func z5Count(t *testing.T, s *Service, q string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(q), args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

// TestMarkerGCSkipsPrefixOnRowsErr (M-R2, R-LR-4; seed_job.go
// detectionMarkerGC's marker scan): a step failure after the first
// marker row used to end the walk and hand the collector the orphans
// read so far, which it deleted, silently. After, the failed scan takes
// the query failure's own posture: a warn line, and the prefix is
// skipped whole this pass (the hourly cadence retries).
func TestMarkerGCSkipsPrefixOnRowsErr(t *testing.T) {
	s, path := z5Service(t)
	ctx := context.Background()
	seedMarkers := func() {
		// two orphaned seed markers: their project exists in no projects row
		z5Must(t, s, `INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, '{}', 0, 1, 'z5')`,
			seedMarkerPrefix+"z5-ghost:top")
		z5Must(t, s, `INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, '{}', 0, 1, 'z5')`,
			seedMarkerPrefix+"z5-ghost:bottom")
	}
	orphans := func() int {
		return z5Count(t, s, `SELECT COUNT(*) FROM settings WHERE name >= ? AND name < ?`,
			seedMarkerPrefix, seedMarkerPrefix+"\U0010FFFF")
	}
	forceGC := func() {
		s.seedState.mu.Lock()
		s.seedState.lastGC = time.Time{} // the hourly cadence: due now
		s.seedState.mu.Unlock()
	}

	// Control: a whole walk collects both orphans and the GC deletes them.
	seedMarkers()
	s.detectionMarkerGC(ctx)
	if n := orphans(); n != 0 {
		t.Fatalf("control: %d orphaned marker(s) left after a whole scan, want 0", n)
	}

	seedMarkers()
	seam := &z5StepSeam{
		match: func(q string) bool {
			return strings.Contains(q, "SELECT name FROM settings WHERE name >= ? AND name < ?")
		},
		failAfter: 1,
		stepErr:   errors.New("z5: the step after the first marker row failed"),
	}
	z5ArmRead(t, s, path, seam)
	forceGC()
	s.detectionMarkerGC(ctx)
	if seam.hits == 0 {
		t.Fatal("the seam was never reached")
	}
	if n := orphans(); n != 2 {
		t.Fatalf("a failed scan deleted %d of the 2 orphans read so far: the GC must skip the prefix whole (want 2 left)", 2-n)
	}
}

// TestRunPropsRowsErrAnswersEmpty (M-R2, R-LR-4; verify.go
// TestRunPropsIn and loadTestRunProps, behind the exported TestRunProps):
// a step failure after the first property row used to end the walk and
// answer the properties read so far. The contract is "last source wins
// per key", so a half-walked map may hold a key at a superseded value;
// after, the walk's failure answers the empty namespace, the posture
// the functions already take on a failed query.
func TestRunPropsRowsErrAnswersEmpty(t *testing.T) {
	s, path := z5Service(t)
	ctx := context.Background()
	z5Must(t, s, `INSERT INTO projects (id, name, created_at) VALUES ('z5p', 'z5p', 1)`)
	z5Must(t, s, `INSERT INTO testruns (id, project_id, created_at) VALUES ('z5-run', 'z5p', 1)`)
	z5Must(t, s, `INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('z5-run', 'env', 'prod', 'file')`)
	z5Must(t, s, `INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('z5-run', 'team', 'core', 'file')`)

	readers := map[string]func() map[string]string{
		"TestRunPropsIn": func() map[string]string { return TestRunPropsIn(ctx, s.db.Read, s.db.Rebind, "z5-run", "z5p") },
		"TestRunProps":   func() map[string]string { return TestRunProps(ctx, s.db.Read, s.db.Rebind, "z5-run") },
	}
	for name, read := range readers {
		// Control: both properties load.
		if p := read(); len(p) != 2 {
			t.Fatalf("control (%s): %d propert(y/ies) loaded, want 2", name, len(p))
		}
	}
	for name, read := range readers {
		t.Run(name, func(t *testing.T) {
			seam := &z5StepSeam{
				match:     func(q string) bool { return strings.Contains(q, "FROM testrun_properties") },
				failAfter: 1,
				stepErr:   errors.New("z5: the step after the first property row failed"),
			}
			z5ArmRead(t, s, path, seam)
			got := read()
			if seam.hits == 0 {
				t.Fatal("the seam was never reached")
			}
			if len(got) != 0 {
				t.Fatalf("a failed walk answered %d propert(y/ies) read so far, want the empty namespace", len(got))
			}
		})
	}
}

// TestLintResourcesWrappedCauses (M-R3, R-LR-6): the `%v` to `%w`
// conversions, each row a cause a caller can now reach with errors.Is
// or errors.As and could not before (the message is byte-identical on
// both trees). The sentinel a chain already carried stays matched.
func TestLintResourcesWrappedCauses(t *testing.T) {
	cause := errors.New("z5: the group's failure")
	isJSONSyntax := func(t *testing.T, err error) {
		t.Helper()
		var se *json.SyntaxError
		if !errors.As(err, &se) {
			t.Fatalf("the json cause is unreachable through the wrap: %v", err)
		}
	}

	t.Run("pluginDidNotRun reaches the group's failure beside its sentinel", func(t *testing.T) {
		err := pluginDidNotRun(cause)
		if !errors.Is(err, errPluginDidNotRun) {
			t.Fatalf("the sentinel left the chain: %v", err)
		}
		if !errors.Is(err, cause) {
			t.Fatalf("the cause is unreachable through pluginDidNotRun: %v", err)
		}
	})
	t.Run("a poison payload reaches its json cause under errPermanent", func(t *testing.T) {
		c := &Consumer{}
		err := c.processResult(context.Background(), outboxEvt{id: "z5", payload: "{"}, nil)
		if !errors.Is(err, errPermanent) {
			t.Fatalf("the poison marker left the chain: %v", err)
		}
		isJSONSyntax(t, err)
	})
	t.Run("the inert plugin config's json cause", func(t *testing.T) {
		isJSONSyntax(t, checkInertPluginConfig(json.RawMessage("{")))
	})
	t.Run("ParseFingerprintPolicy's two causes", func(t *testing.T) {
		_, _, err := ParseFingerprintPolicy([]byte("{"))
		isJSONSyntax(t, z5WantErr(t, err))
		_, _, err = ParseFingerprintPolicy([]byte(`{"enabled":5}`))
		var te *json.UnmarshalTypeError
		if !errors.As(z5WantErr(t, err), &te) {
			t.Fatalf("the type cause is unreachable through the malformed-policy wrap: %v", err)
		}
	})
	t.Run("ParseResolutionPolicy's two causes", func(t *testing.T) {
		_, _, err := ParseResolutionPolicy([]byte("{"))
		isJSONSyntax(t, z5WantErr(t, err))
		_, _, err = ParseResolutionPolicy([]byte(`{"mode":5}`))
		var te *json.UnmarshalTypeError
		if !errors.As(z5WantErr(t, err), &te) {
			t.Fatalf("the type cause is unreachable through the malformed-policy wrap: %v", err)
		}
	})
	t.Run("the detector config's causes through ValidateDetectionPolicy", func(t *testing.T) {
		e := newDPolicyEnv(t)
		registerFakes(e.svc, &fakeAsyncDetector{id: "beta", typeName: "js:g.beta", role: RoleSuggest, schema: fakeSchema})
		compiled := e.svc.compiledSchema("beta", json.RawMessage(fakeSchema))
		if compiled == nil {
			t.Fatal("the fake schema did not compile")
		}
		malformed := json.RawMessage(`{"salt":}`)
		t.Run("checkDetectorConfig's refusal", func(t *testing.T) {
			err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: map[string]json.RawMessage{"beta": json.RawMessage("{not json")}})
			if err == nil || !strings.HasPrefix(err.Error(), "detectors.beta: not valid JSON: ") {
				t.Fatalf("want the detector's JSON refusal, got %v", err)
			}
			isJSONSyntax(t, err)
		})
		t.Run("validateInstance's JSON refusal", func(t *testing.T) {
			isJSONSyntax(t, z5WantErr(t, e.svc.validateInstance(compiled, malformed)))
		})
		t.Run("validateCompiledBounded's JSON refusal", func(t *testing.T) {
			isJSONSyntax(t, z5WantErr(t, validateCompiledBounded(compiled, malformed)))
		})
		t.Run("validateInstance's schema refusal", func(t *testing.T) {
			var ve *jsonschema.ValidationError
			if err := e.svc.validateInstance(compiled, json.RawMessage(`{"salt":1}`)); !errors.As(err, &ve) {
				t.Fatalf("the schema's refusal is unreachable through validateInstance: %v", err)
			}
		})
		t.Run("validateCompiledBounded's schema refusal", func(t *testing.T) {
			var ve *jsonschema.ValidationError
			if err := validateCompiledBounded(compiled, json.RawMessage(`{"salt":1}`)); !errors.As(err, &ve) {
				t.Fatalf("the schema's refusal is unreachable through validateCompiledBounded: %v", err)
			}
		})
	})
}

// z5WantErr fails the test on a nil error and hands the error back.
func z5WantErr(t *testing.T, err error) error {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	return err
}

// z5OneReadConn caps the read pool at ONE connection and leaves exactly
// one in it, whatever it held. Lowering the cap touches neither the
// open nor the idle connections (sql.go's SetMaxOpenConns), and a
// completed query hands its connection back only while the pool is
// within the cap and the idle list under it (putConnDBLocked), so each
// completed query closes one connection until one is left. With two,
// the pin below is vacuous: the second connection answers the read that
// must wait. The read pool opens at most eight (db.go), so the ninth
// query would mean this model is wrong.
func z5OneReadConn(t *testing.T, read *sql.DB) {
	t.Helper()
	read.SetMaxOpenConns(1)
	read.SetMaxIdleConns(1)
	for i := 0; read.Stats().Idle != 1; i++ {
		if i == 8 {
			t.Fatalf("the read pool still holds %d idle connection(s) after eight completed queries, want 1", read.Stats().Idle)
		}
		var one int
		if err := read.QueryRowContext(context.Background(), `SELECT 1`).Scan(&one); err != nil {
			t.Fatalf("drain the read pool: %v", err)
		}
	}
}

// TestSubjectRunsProbeRowReleasesReadConn (the Z5 review's item 1;
// subject_runs.go walkSubjectRuns): a FULL page ends its walk on the
// probe row (the +1 over the limit), which leaves the rows un-exhausted,
// so they keep the read connection until the function returns. The
// reads that build the page (the runs' properties, the latest matches,
// the attempts) run before that, each asking the pool for a connection:
// on a pool of one, the page waits for itself until its context expires
// ("run properties: context deadline exceeded"; eight concurrent full
// pages starve the real pool of eight the same way). The rows are
// released right after the walk, and the page completes.
func TestSubjectRunsProbeRowReleasesReadConn(t *testing.T) {
	e := newSVEnv(t)
	msg := "SYNC_ERROR: replication lag"
	tr := "at Sync.Pull (sync.py:11)\nat Core.Boot (core.py:2)"
	e.seed(t, "p1", "l1", "r1", "c1", "failed", msg, tr)
	e.seed(t, "p1", "l2", "r4", "c1", "failed", msg, tr)
	e.seed(t, "p1", "l3", "r5", "c1", "failed", msg, tr)
	e.poll(t)
	sg := e.openSuggestion(t, "p1", "SYNC_ERROR", "Sync.Pull")
	z5OneReadConn(t, e.d.Read)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	// limit 1 over three runs: the probe row is read and the walk breaks on it
	page, err := e.svc.ListSuggestionOccurrences(ctx, "p1", sg.ID, "runs", "", "", 1)
	if err != nil {
		t.Fatalf("a full page (the probe row's break) starved its own follow-up reads: %v", err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("items %d, want the page's one", len(page.Items))
	}
	if page.Cursor == "" {
		t.Fatal("a full page carries the next cursor: the probe row was never read")
	}
}
