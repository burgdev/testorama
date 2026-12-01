// it_security_tenancy_postgres_test.go — the cross-tenant route matrix
// on POSTGRES (openspec add-security-gates task 4.2, tenancy-isolation
// spec "Run on both stores"): the same foreign-id bundle, the same
// route-table-driven probes and the same 404-no-leak expectations as the
// SQLite matrix (it_foreign_id_matrix_test.go), against a disposable
// testcontainers Postgres. Skips loudly when docker is unavailable —
// CI runs it for real (design D6: "the matrix runs against SQLite and
// against Postgres, and both must pass").
package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// newPGAuthEnv boots the KEYS-MODE server (the SQLite matrix's auth
// shape: admin token bearer) against a disposable Postgres, sharing the
// env/authEnv helper surface so seedForeignBundle + foreignMatrixRows +
// fireForeign run unmodified.
func newPGAuthEnv(t *testing.T) *authEnv {
	t.Helper()
	pgc := startPostgres(t)
	ctx := context.Background()
	dsn, err := pgc.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              dsn,
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		AuthMode:           config.AuthKeys,
		AdminToken:         adminToken,
		KeyPepper:          "pg-matrix-pepper",
		Limits: config.Limits{
			MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10,
		},
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true, DiskCapRatio: 0.9,
		Disk: ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := server.New(cfg, d, st, svc, nil)
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	e := &authEnv{ts: ts, dbh: d, client: ts.Client(), t: t, srv: srv}
	// The bootstrap absorber, pg-shaped (the SQLite env's contract).
	if status, _, body := e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "pg.installer", "password": "password-one"}), nil); status != http.StatusCreated && status != http.StatusServiceUnavailable {
		t.Fatalf("pg bootstrap absorber: %d %v", status, body)
	}
	return e
}

// TestSecurityTenancyMatrixPostgres — the SQLite foreign-id matrix's
// probes over the Postgres store: every ownership-pinning op answers
// 404 (or its documented accept shape) and no foreign marker leaks.
func TestSecurityTenancyMatrixPostgres(t *testing.T) {
	t.Parallel()
	e := newPGAuthEnv(t)
	seedProj(t, e.dbh, fmVictim)
	seedProj(t, e.dbh, fmOwner)
	s := seedForeignBundle(t, e)

	rows := foreignMatrixRows(t, s)
	fired, shapeOnly := 0, 0
	for _, row := range rows {
		row := row
		if row.shapeOnly {
			shapeOnly++
			continue // fabricated ids 404 for any project — the SQLite run pins the shape
		}
		fired++
		t.Run(row.method+" "+row.path, func(t *testing.T) {
			status, raw := fireForeign(t, e, row)
			if row.accept.status != 0 {
				if status != row.accept.status {
					t.Errorf("foreign-id %s %s = %d, documented accept %d (%s): %s",
						row.method, row.path, status, row.accept.status, row.accept.why, truncateFor(raw, 160))
				}
				return
			}
			if status != http.StatusNotFound {
				t.Errorf("foreign-id %s %s = %d, want 404 (resource lives under %q): %s",
					row.method, row.path, status, fmOwner, truncateFor(raw, 160))
				return
			}
			for _, m := range s.markers {
				if strings.Contains(raw, m) {
					t.Errorf("LEAK: foreign marker %q in %d response body: %s", m, status, truncateFor(raw, 200))
				}
			}
		})
	}
	if fired < 60 {
		t.Fatalf("postgres matrix fired only %d ownership-pinning ops — the route scan is broken", fired)
	}
	t.Logf("postgres foreign-id matrix: %d ownership-pinning ops (+%d shape-only skipped) fired against %q with %q-owned ids",
		fired, shapeOnly, fmVictim, fmOwner)
}

// TestSecurityTenancySuggestionConfirmPostgres — the PG guard for the
// id-mint grammar on the suggestion-confirm path (review must 1, the
// 4.2 finding class): ConfirmSuggestion used to mint the NEW defect's
// id with ids.New() — 32 hex chars — into defects.id VARCHAR(30).
// SQLite ignores column lengths so every SQLite test stayed green, but
// Postgres 500s on the overflow (the same class as defects.go's fixed
// create). Confirm a suggestion on PG and read the defect back: the
// confirm must answer 200 and the stored row must carry a
// grammar-conforming dfc_ id (≤ 30 chars).
func TestSecurityTenancySuggestionConfirmPostgres(t *testing.T) {
	t.Parallel()
	e := newPGAuthEnv(t)
	// A finished failing run mints the fingerprint suggestion (the
	// same seed shape the foreign-id matrix feeds its live run).
	status, _, body := e.call("POST", "/api/v1/projects/pg-confirm/testruns", adminToken,
		strings.NewReader(`{"external_ref":"pg-confirm","title":"pg-confirm"}`), nil)
	if status != http.StatusCreated {
		t.Fatalf("create run: %d %v", status, body)
	}
	run, _ := body["id"].(string)
	if status, _, _ := e.call("POST", "/api/v1/projects/pg-confirm/testruns/"+run+"/results", adminToken,
		strings.NewReader(`{"name":"pg confirm probe","status":"failed","start":1,"stop":2}`), nil); status != http.StatusCreated && status != http.StatusOK {
		t.Fatalf("seed failed result: %d", status)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/pg-confirm/testruns/"+run+"/finish", adminToken,
		strings.NewReader(`{"finish_reason":"explicit"}`), nil); status != http.StatusOK {
		t.Fatalf("finish run: %d", status)
	}
	var suggID string
	eventually(t, "open suggestion on PG", func() bool {
		_, _, qb := e.admin("GET", "/api/v1/projects/pg-confirm/triage/queue?state=open", nil)
		raw, _ := json.Marshal(qb["data"])
		var items []map[string]any
		_ = json.Unmarshal(raw, &items)
		if len(items) == 0 {
			return false
		}
		suggID, _ = items[0]["id"].(string)
		return suggID != ""
	})
	// THE BAR: the confirm must not 500 on Postgres (the old ids.New()
	// overflow did) and must hand back the new defect's id.
	status, _, cb := e.admin("POST", "/api/v1/projects/pg-confirm/triage/queue/"+suggID+"/confirm",
		strings.NewReader("{}"))
	if status != http.StatusOK {
		t.Fatalf("confirm suggestion on PG = %d (the 32-hex id overflow 500s on VARCHAR(30)) — body %v", status, cb)
	}
	data, _ := cb["data"].(map[string]any)
	defectID, _ := data["defectId"].(string)
	if defectID == "" {
		t.Fatalf("confirm carried no defectId: %v", cb)
	}
	// Read the defect back from Postgres: the row exists, its id is
	// the one the confirm returned, and it carries the documented
	// grammar (dfc_ prefix + 26-char ULID body — ≤ 30 chars).
	var got string
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT id FROM defects WHERE project_id = ?`), "pg-confirm").Scan(&got); err != nil {
		t.Fatalf("read defect back from PG: %v", err)
	}
	if got != defectID {
		t.Fatalf("stored defect id %q != the confirm's defectId %q", got, defectID)
	}
	if !strings.HasPrefix(got, "dfc_") || len(got) > 30 {
		t.Fatalf("defect id %q violates the defects.id VARCHAR(30) grammar (dfc_ + 26-char ULID body)", got)
	}
}
