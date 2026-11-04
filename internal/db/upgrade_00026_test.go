package db

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

// TestTriageSignatureUpgrade00026 pins the 00026 upgrade path
// (add-triage-signature-ux): a deployment with pre-existing defects and
// suggestions migrates additively — every legacy row keeps its behavior
// (computed fingerprint matching, unmarked suggestions) and gains the
// transparency/ownership columns at their defaults. The partial
// message-tier index lands without touching legacy rows.
func TestTriageSignatureUpgrade00026(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer d.Close()
	ctx := context.Background()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	// Roll back to the pre-00026 world (down only the signature migration).
	mfs, err := migrations()
	if err != nil {
		t.Fatalf("migrations fs: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, mfs)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 25); err != nil {
		t.Fatalf("down to 25: %v", err)
	}

	// Legacy world: one project, one defect carrying a fingerprint, one
	// open fingerprint suggestion pointing at it the old way (no
	// confidence, no signature columns exist yet).
	seed := []struct {
		q  string
		as []any
	}{
		{`INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`, nil},
		{`INSERT INTO testruns (id, project_id, created_at) VALUES ('l1', 'p1', 1)`, nil},
		{`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES ('c1', 'p1', 'sk1', 'history-id', 'Case.one', 'one', 1)`, nil},
		{`INSERT INTO test_results (id, testrun_id, project_id, case_id, filename, seq, status, message, trace, created_at)
		  VALUES ('r1', 'l1', 'p1', 'c1', 'r.json', 1, 'failed', 'boom', 'at own (a.ts:1)', 1)`, nil},
		{`INSERT INTO defects (id, project_id, title, state, category, fingerprint, message, created_by, created_at, updated_at, occurrences)
		  VALUES ('d1', 'p1', 'legacy defect', 'known', 'product', 'fp-legacy', 'boom', 'u1', 1, 1, 1)`, nil},
		{`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
		  VALUES ('d1', 'r1', 'p1', 'c1', 'l1', 1)`, nil},
		{`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, case_id, result_id,
		  category, state, sample_status, sample_message, sample_trace, occurrences, last_result_id,
		  first_seen_at, last_seen_at, updated_at)
		  VALUES ('s1', 'p1', 'fingerprint', 'fp-legacy', NULL, 'c1', 'r1',
		  'product', 'open', 'failed', 'boom', 'at own (a.ts:1)', 1, 'r1', 1, 1, 1)`, nil},
	}
	for _, s := range seed {
		if _, err := d.Write.ExecContext(ctx, s.q, s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}

	// Up: the migration applies over the legacy rows.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}

	// Legacy defect: computed matching, empty signature/message_key,
	// override columns at their neutral defaults.
	var matchSource, signature, messageKey, overrideMsg string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT match_source, signature, message_key, override_message FROM defects WHERE id = 'd1'`).
		Scan(&matchSource, &signature, &messageKey, &overrideMsg); err != nil {
		t.Fatalf("read upgraded defect: %v", err)
	}
	if matchSource != "computed" || signature != "" || messageKey != "" || overrideMsg != "" {
		t.Fatalf("legacy defect must stay computed + unmarked: %q %q %q %q",
			matchSource, signature, messageKey, overrideMsg)
	}
	// Legacy suggestion: unmarked confidence, no stored signature.
	var confidence, suggSig string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(confidence,''), COALESCE(signature,'') FROM triage_suggestions WHERE id = 's1'`).
		Scan(&confidence, &suggSig); err != nil {
		t.Fatalf("read upgraded suggestion: %v", err)
	}
	if confidence != "" || suggSig != "" {
		t.Fatalf("legacy suggestion must stay unmarked: %q %q", confidence, suggSig)
	}
	// The new columns are writable (the new-world paths function on an
	// upgraded database): flip the defect to overridden and back.
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE defects SET match_source = 'override', override_message = 'boom', message_key = 'mk1'
		 WHERE id = 'd1'`); err != nil {
		t.Fatalf("write override state: %v", err)
	}
	var ms2 string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT match_source FROM defects WHERE id = 'd1'`).Scan(&ms2); err != nil {
		t.Fatal(err)
	}
	if ms2 != "override" {
		t.Fatalf("override write did not stick: %q", ms2)
	}
	// CHECK constraint rejects an unknown match source.
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE defects SET match_source = 'magic' WHERE id = 'd1'`); err == nil {
		t.Fatal("match_source CHECK must reject unknown values")
	}

	// Down: the columns drop cleanly and legacy rows survive.
	if _, err := provider.DownTo(ctx, 25); err != nil {
		t.Fatalf("down to 25 (rollback): %v", err)
	}
	var occ int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT occurrences FROM defects WHERE id = 'd1'`).Scan(&occ); err != nil {
		t.Fatal(err)
	}
	if occ != 1 {
		t.Fatalf("legacy defect lost data on rollback: occurrences = %d", occ)
	}
}
