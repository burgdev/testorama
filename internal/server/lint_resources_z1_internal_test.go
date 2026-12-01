// lint_resources_z1_internal_test.go: the error-path tests of openspec
// fix-lint-resources, Z1 (internal/server's product files), design 7's
// M-R2 and the errorlint writers' M-R3 reading. The linter's `rows.Err`
// and `errors.As` findings are error-path changes, so each changed path
// is proven red on the before tree and green after (a scratch edit that
// removes the check turns it red again).
//
// THE SEAM (M-R2's "a context cancelled after the first row"): a driver
// wrapper on the READ pool whose rows, once the first row is delivered
// and processed, cancel the query's context and fail the next step with
// the context's error. database/sql answers that error from rows.Err
// (Rows.awaitDone stores the context error and closes the rows), and the
// step's own failure makes the reading deterministic.
package server

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// z1CancelRows delivers the first row untouched; the step after it
// cancels the context and fails with the context's error, as the
// cancelled query does (the driver's interrupt, or database/sql's own
// close once the context fires). The cancellation reaches database/sql
// asynchronously (Rows.awaitDone), so a cancel between the first Next
// and its Scan would turn the before tree's answer into the Scan
// failure's nil and read as a false red: the step's error is what makes
// the reading deterministic, and the first row is fully processed.
type z1CancelRows struct {
	driver.Rows
	cancel    func()
	delivered bool
}

func (r *z1CancelRows) Next(dest []driver.Value) error {
	if r.delivered {
		r.cancel()
		return context.Canceled
	}
	if err := r.Rows.Next(dest); err != nil {
		return err
	}
	r.delivered = true
	return nil
}

// z1Seam arms the cancellation on one query, matched by a fragment of
// its text; cancel is nil when the seam is not armed.
type z1Seam struct {
	match  string
	cancel func()
}

// z1Conn wraps the driver conn: QueryContext hands the matched query's
// rows to z1CancelRows; everything else goes to the inner conn.
type z1Conn struct {
	driver.Conn
	seam *z1Seam
}

func (c *z1Conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil || c.seam.cancel == nil || !strings.Contains(query, c.seam.match) {
		return rows, err
	}
	return &z1CancelRows{Rows: rows, cancel: c.seam.cancel}, nil
}

type z1Driver struct {
	inner driver.Driver
	seam  *z1Seam
}

func (d *z1Driver) Open(name string) (driver.Conn, error) {
	conn, err := d.inner.Open(name)
	if err != nil {
		return nil, err
	}
	return &z1Conn{Conn: conn, seam: d.seam}, nil
}

// z1Connector adapts a driver + DSN to driver.Connector.
type z1Connector struct {
	drv driver.Driver
	dsn string
}

func (c z1Connector) Connect(context.Context) (driver.Conn, error) { return c.drv.Open(c.dsn) }
func (c z1Connector) Driver() driver.Driver                        { return c.drv }

// z1ReadDSN mirrors db.openSQLite's read-pool DSN (the pragmas the real
// pool carries; kept adjacent to the seam so drift is visible).
func z1ReadDSN(path string) string {
	return "file:" + path +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(30000)" +
		"&_pragma=foreign_keys(ON)" +
		"&_pragma=synchronous(NORMAL)" +
		"&_pragma=auto_vacuum(INCREMENTAL)" +
		"&_pragma=journal_size_limit(67108864)" +
		"&_pragma=cache_size(-65536)" +
		"&_pragma=mmap_size(134217728)"
}

// z1OpenDB opens a migrated SQLite DB on a temp file; answers the
// handle and the file's path (the read pool's DSN is rebuilt from it).
func z1OpenDB(t *testing.T) (*db.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "z1.db")
	d, err := db.Open(t.Context(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(t.Context()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d, path
}

// z1SeedLinkableRun seeds a testRun with two results, each declaring an
// attachment whose source ends in base: the late-attachment linkage
// scan finds one link per result. Answers the run's id.
func z1SeedLinkableRun(t *testing.T, d *db.DB, base string) string {
	t.Helper()
	const run, case1, proj = "z1-link-run", "z1-link-case", "z1-proj"
	must := func(q string, args ...any) {
		if _, err := d.Write.ExecContext(t.Context(), d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)
		ON CONFLICT (id) DO NOTHING`, proj, proj)
	must(`INSERT INTO testruns (id, org_id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_total)
		VALUES (?, ?, ?, ?, 'finished', 'passed', 1, 1, 2)`, run, model.DefaultOrgID, proj, "z1-ext")
	must(`INSERT INTO test_cases (id, org_id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, ?, 'full-name-hash', ?, ?, ?, 1)`, case1, model.DefaultOrgID, proj, "z1-sk", "z1 test", "z1 test", run)
	for i, res := range []string{"z1-link-res-1", "z1-link-res-2"} {
		must(`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at, is_latest, attachments_json)
			VALUES (?, ?, ?, ?, ?, ?, 'z1.json', ?, 'passed', 'z1 test', 'z1 test', 1, 1, ?)`,
			model.InternalRid(res), res, model.DefaultOrgID, run, proj, case1, i+1,
			fmt.Sprintf(`[{"name":"shot","source":"allure-result/%s"}]`, base))
	}
	return run
}

// TestTusResolveLinksRowsErrAborts (M-R2, R-LR-4; tus.go resolveLinks):
// the linkage scan reads every result of the testRun. A context
// cancelled after the first row used to end the loop early and return
// the links read so far (the partial result); with the rows.Err check
// the scan returns nil. The control reads both links through the raw
// pool, so the seam is the only difference between the two answers.
func TestTusResolveLinksRowsErrAborts(t *testing.T) {
	d, path := z1OpenDB(t)
	run := z1SeedLinkableRun(t, d, "shot.png")
	p := &tusPlane{srv: &Server{db: d}}

	// Control: without the seam the scan links both results.
	if links := p.resolveLinks(t.Context(), run, "shot.png", ""); len(links) != 2 {
		t.Fatalf("control: resolveLinks linked %d result(s), want 2 (the seeding or the scan is wrong)", len(links))
	}

	// The seam on the read pool: the scan's query is cancelled after its
	// first row.
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	raw := d.Read
	d.Read = sql.OpenDB(z1Connector{
		drv: &z1Driver{inner: raw.Driver(), seam: &z1Seam{match: "FROM test_results WHERE testrun_id", cancel: cancel}},
		dsn: z1ReadDSN(path),
	})
	wrapped := d.Read
	t.Cleanup(func() { _ = wrapped.Close() })

	links := p.resolveLinks(ctx, run, "shot.png", "")
	if len(links) != 0 {
		t.Fatalf("a scan cancelled after its first row returned %d link(s) (%v), want none: the partial result must not be served", len(links), links)
	}
}

// TestWriteErrUnwrapsAPIError (R-LR-6, M-R3; server.go writeErr): the
// one error writer surfaces an *ingest.APIError wrapped on its way with
// the APIError's own status and body, where the type assertion answered
// the opaque 500.
func TestWriteErrUnwrapsAPIError(t *testing.T) {
	s := &Server{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	w := httptest.NewRecorder()
	s.writeErr(w, fmt.Errorf("outer: %w", &ingest.APIError{Status: http.StatusConflict, Code: "z1-wrapped", Message: "the typed error's own message"}))
	if w.Code != http.StatusConflict {
		t.Fatalf("writeErr answered %d for a wrapped APIError, want 409 (its own status): %s", w.Code, w.Body.String())
	}
	var got struct {
		Code string `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Code != "z1-wrapped" {
		t.Fatalf("writeErr wrote code %q, want the wrapped APIError's own", got.Code)
	}
	// The unwrapped one still reads the same.
	w2 := httptest.NewRecorder()
	s.writeErr(w2, &ingest.APIError{Status: http.StatusBadRequest, Code: "z1-plain", Message: "m"})
	if w2.Code != http.StatusBadRequest {
		t.Fatalf("writeErr answered %d for an unwrapped APIError, want 400", w2.Code)
	}
	// Anything else stays the opaque 500.
	w3 := httptest.NewRecorder()
	s.writeErr(w3, fmt.Errorf("outer: %w", io.ErrUnexpectedEOF))
	if w3.Code != http.StatusInternalServerError || strings.Contains(w3.Body.String(), io.ErrUnexpectedEOF.Error()) {
		t.Fatalf("writeErr answered %d %q for a non-APIError, want the opaque 500", w3.Code, w3.Body.String())
	}
}

// TestWriteVersionErrUnwrapsAPIError (R-LR-6, M-R3; versioning.go
// writeVersionErr): the versioned plane's error writer, the same reading.
func TestWriteVersionErrUnwrapsAPIError(t *testing.T) {
	w := httptest.NewRecorder()
	writeVersionErr(w, fmt.Errorf("outer: %w", &ingest.APIError{Status: http.StatusNotFound, Code: "z1-wrapped", Message: "m"}))
	if w.Code != http.StatusNotFound {
		t.Fatalf("writeVersionErr answered %d for a wrapped APIError, want 404 (its own status): %s", w.Code, w.Body.String())
	}
	var got struct {
		Code string `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Code != "z1-wrapped" {
		t.Fatalf("writeVersionErr wrote code %q, want the wrapped APIError's own", got.Code)
	}
	w2 := httptest.NewRecorder()
	writeVersionErr(w2, io.ErrUnexpectedEOF)
	if w2.Code != http.StatusInternalServerError {
		t.Fatalf("writeVersionErr answered %d for a non-APIError, want 500", w2.Code)
	}
}

// z1MultipartPart is one multipart part carrying a file: the boundary
// line, the part's headers, the blank line, the content, then the tail
// the case names (a cut, or the complete closing boundary).
const z1MultipartPart = "--b\r\n" +
	"Content-Disposition: form-data; name=\"file\"; filename=\"x.json\"\r\n" +
	"Content-Type: application/json\r\n" +
	"\r\n" + `{"x":1}`

// TestDecodeMultipartTruncatedBodyIs400 (R-LR-6, the review's pin on
// server.go decodeMultipart): the loop ends on the BARE io.EOF alone.
// mime/multipart's NextPart wraps io.EOF ("multipart: NextPart: %w")
// for a body cut before its closing boundary, and that truncation is
// the handler's 400; `errors.Is` would read the wrap as the clean end
// and accept the cut upload as complete (ok, the part read so far).
// The complete body is the control: the same part, closed, is
// accepted with its one file, so the cut is the only difference.
func TestDecodeMultipartTruncatedBodyIs400(t *testing.T) {
	cases := []struct {
		name string
		tail string
		// want: ok, the file count, the status, the error code.
		wantOK   bool
		wantCode int
		wantErr  string
	}{
		{name: "complete", tail: "\r\n--b--\r\n", wantOK: true, wantCode: http.StatusOK},
		{name: "cut at the opening boundary", tail: "\r\n--b", wantOK: false, wantCode: http.StatusBadRequest, wantErr: "bad-multipart"},
		{name: "cut after the opening boundary's blank line", tail: "\r\n--b\r\n\r\n", wantOK: false, wantCode: http.StatusBadRequest, wantErr: "bad-multipart"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &Server{
				cfg: &config.Config{},
				log: slog.New(slog.NewTextHandler(io.Discard, nil)),
			}
			s.cfg.Limits.MaxMultipartParts = 100
			s.cfg.Limits.MaxFileBytes = 1 << 20
			r := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(z1MultipartPart+tc.tail))
			r.Header.Set("Content-Type", "multipart/form-data; boundary=b")
			w := httptest.NewRecorder()

			files, ok := s.decodeMultipart(w, r, &formParams{})

			if ok != tc.wantOK || w.Code != tc.wantCode {
				t.Fatalf("decodeMultipart answered ok=%v, %d with %d file(s) for a body %s, want ok=%v, %d: %s",
					ok, w.Code, len(files), tc.name, tc.wantOK, tc.wantCode, w.Body.String())
			}
			if tc.wantErr == "" {
				// The control: the one file, read in full.
				if len(files) != 1 || files[0].Name != "x.json" || string(files[0].Content) != `{"x":1}` {
					t.Fatalf("the complete body gave %d file(s) (%q), want the one x.json with its content", len(files), files)
				}
				return
			}
			if len(files) != 0 {
				t.Fatalf("a truncated body handed %d file(s) back with ok=false, want none", len(files))
			}
			var got struct {
				Code string `json:"error"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if got.Code != tc.wantErr {
				t.Fatalf("decodeMultipart wrote code %q for a truncated body, want %q", got.Code, tc.wantErr)
			}
		})
	}
}
