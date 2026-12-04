package ops

// The usage rollup (openspec add-usage-precompute): usage_snapshots IS
// the rollup the storage view reads — these tests pin the reader (latest
// bucket + as-of stamp + nil-on-empty), the one-query history, the
// recompute verb (the shared build for the analytics job carrier and the
// manual refresh verb), and that the analytics-rollup job's pass carries
// the usage snapshot write (the existing cadence, no second scheduler).
//
// TestUsageSpecimenBudgets (guarded by TESTORAMA_USAGE_SPECIMEN) is the
// acceptance instrument: it measures the view's ROLLUP read path (<500ms
// law) and one maintenance pass (<2s law) against an owner-shape
// database, plus the legacy live path on the same DB for contrast. The
// specimen itself (.demo/testorama.db) is NEVER opened by these tests —
// the operator takes a read-only backup (mode=ro .backup) and points the
// env var at the copy; the test then works on its own TempDir copy.

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// TestLatestUsageRollupEmpty: no snapshots anywhere → nil, nil (the
// live-fallback signal), never an error and never a zero-valued rollup.
func TestLatestUsageRollupEmpty(t *testing.T) {
	ctx := context.Background()
	// A copy of the template the binary migrated once (openspec
	// add-db-template-fixture, design 2).
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	ru, err := LatestUsageRollup(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if ru != nil {
		t.Fatalf("empty DB rollup = %+v, want nil (the live-fallback signal)", ru)
	}
}

// TestLatestUsageRollupReadsBucket: the reader answers the NEWEST bucket
// (not the first), stamps as-of with the bucket's last write, splits the
// org-total row from project rows, and passes figure parity through.
func TestLatestUsageRollupReadsBucket(t *testing.T) {
	ctx := context.Background()
	// A copy of the template the binary migrated once (openspec
	// add-db-template-fixture, design 2).
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	day1 := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 11, 10, 11, 30, 0, 0, time.UTC)
	// The projects must EXIST: WriteUsageSnapshots upserts rows for
	// listProjects() + the org sentinel — a per-map entry for a project
	// with no row writes nothing.
	for _, p := range []string{"pa", "pb"} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)`),
			p, p, day1.UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	// Two writes, two days; figures grow on day 2 (the latest wins).
	w1 := time.Date(2026, 11, 9, 22, 0, 0, 0, time.UTC)
	w2 := time.Date(2026, 11, 10, 23, 45, 0, 0, time.UTC)
	if err := WriteUsageSnapshots(ctx, d, day1, map[string]int64{"pa": 100}, 100); err != nil {
		t.Fatal(err)
	}
	if err := touchSnapshotStamp(t, d, day1, w1); err != nil {
		t.Fatal(err)
	}
	if err := WriteUsageSnapshots(ctx, d, day2, map[string]int64{"pa": 300, "pb": 50}, 350); err != nil {
		t.Fatal(err)
	}
	if err := touchSnapshotStamp(t, d, day2, w2); err != nil {
		t.Fatal(err)
	}
	ru, err := LatestUsageRollup(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if ru == nil {
		t.Fatal("rollup = nil after writes")
	}
	if ru.BucketDay != "2026-11-10" {
		t.Fatalf("bucket day = %q, want the newest 2026-11-10", ru.BucketDay)
	}
	if ru.AsOf != w2.UnixMilli() {
		t.Fatalf("as-of = %d, want the latest write %d", ru.AsOf, w2.UnixMilli())
	}
	if ru.Org.BlobBytes != 350 || ru.Org.Day != "2026-11-10" {
		t.Fatalf("org row = %+v, want blob 350 on the latest day", ru.Org)
	}
	if got := ru.Projects["pa"]; got.BlobBytes != 300 {
		t.Fatalf("pa row = %+v, want blob 300 (the latest bucket's figure)", got)
	}
	if got, ok := ru.Projects["pb"]; !ok || got.BlobBytes != 50 {
		t.Fatalf("pb row = %+v (present=%v), want blob 50", got, ok)
	}
}

// touchSnapshotStamp rewrites a bucket's created_at rows so the as-of
// stamp is deterministic (WriteUsageSnapshots stamps wall-clock now).
func touchSnapshotStamp(t *testing.T, d *db.DB, day time.Time, at time.Time) error {
	t.Helper()
	_, err := d.Write.ExecContext(t.Context(), d.Rebind(
		`UPDATE usage_snapshots SET created_at = ? WHERE bucket_day = ?`),
		at.UnixMilli(), day.UTC().Format("2006-01-02"))
	return err
}

// TestUsageHistoryAll: one query answers every project's trailing series
// (oldest first per project), the org-total (” sentinel) row never
// leaks in, and days without buckets stay absent (sparse).
func TestUsageHistoryAll(t *testing.T) {
	ctx := context.Background()
	// A copy of the template the binary migrated once (openspec
	// add-db-template-fixture, design 2).
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	// Seeded relative to the clock: UsageHistoryAll reads time.Now()
	// directly (no seam), so fixed dates rot out of the window.
	today := time.Now().UTC().Truncate(24 * time.Hour)
	day1 := today.AddDate(0, 0, -2).Add(10 * time.Hour)
	day2 := today.AddDate(0, 0, -1).Add(11 * time.Hour)
	dayOld := today.AddDate(0, 0, -30).Add(10 * time.Hour) // outside the 14d window
	for _, p := range []string{"pa", "pb"} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)`),
			p, p, day1.UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	if err := WriteUsageSnapshots(ctx, d, dayOld, map[string]int64{"pa": 7}, 7); err != nil {
		t.Fatal(err)
	}
	if err := WriteUsageSnapshots(ctx, d, day1, map[string]int64{"pa": 100}, 100); err != nil {
		t.Fatal(err)
	}
	if err := WriteUsageSnapshots(ctx, d, day2, map[string]int64{"pa": 300, "pb": 50}, 350); err != nil {
		t.Fatal(err)
	}
	hist, err := UsageHistoryAll(ctx, d, 14)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := hist[""]; ok {
		t.Fatal("the org-total sentinel row leaked into the per-project history")
	}
	if len(hist["pa"]) != 2 {
		t.Fatalf("pa series = %+v, want 2 points in the window", hist["pa"])
	}
	if want1, want2 := day1.Format("2006-01-02"), day2.Format("2006-01-02"); hist["pa"][0].Day != want1 || hist["pa"][1].Day != want2 {
		t.Fatalf("pa series must be oldest-first: %+v", hist["pa"])
	}
	if len(hist["pb"]) != 2 || hist["pb"][1].BlobBytes != 50 {
		t.Fatalf("pb series = %+v, want the zero day-1 row (snapshots write the COMPLETE world every pass) then 50", hist["pb"])
	}
}

// TestRecomputeUsageRollup: the shared build verb — ledger usage →
// snapshot write → fresh rollup — returns the live world it just
// snapshotted (the refresh verb and the analytics carrier both ride it).
func TestRecomputeUsageRollup(t *testing.T) {
	ctx := context.Background()
	// A copy of the template the binary migrated once (openspec
	// add-db-template-fixture, design 2).
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	seedUsageShape(t, d, 20) // 20 live refs, distinct hashes, 1600 bytes each
	now := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	ru, err := RecomputeUsageRollup(ctx, d, now)
	if err != nil {
		t.Fatal(err)
	}
	if ru == nil {
		t.Fatal("recompute returned a nil rollup")
	}
	const want = 20 * 1600
	if ru.Org.BlobBytes != want {
		t.Fatalf("org blob bytes = %d, want %d (the ledger union)", ru.Org.BlobBytes, want)
	}
	if ru.Projects["pa"].BlobBytes != want/2 || ru.Projects["pb"].BlobBytes != want/2 {
		t.Fatalf("project rows = %d/%d, want %d each", ru.Projects["pa"].BlobBytes, ru.Projects["pb"].BlobBytes, want/2)
	}
	if ru.AsOf == 0 {
		t.Fatal("fresh rollup must carry the write's as-of stamp")
	}
	// The rollup the view would read is the same world.
	again, err := LatestUsageRollup(ctx, d)
	if err != nil || again == nil || again.Org.BlobBytes != want {
		t.Fatalf("latest rollup after recompute = %+v err=%v, want org blob %d", again, err, want)
	}
}

// TestAnalyticsRollupCarriesUsageSnapshot: the analytics job's pass (the
// existing hourly cadence) writes today's usage snapshot — no second
// scheduler exists; the summary reports the fresh as-of stamp.
func TestAnalyticsRollupCarriesUsageSnapshot(t *testing.T) {
	ctx := context.Background()
	d := newAnalyticsJobDB(t)
	now := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	ajWorld(t, d, now.UnixMilli())
	s, err := RunAnalyticsRollup(ctx, d, AnalyticsOptions{Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	if s.UsageAsOf == 0 {
		t.Fatalf("analytics pass must carry the usage snapshot write: %+v", s)
	}
	ru, err := LatestUsageRollup(ctx, d)
	if err != nil || ru == nil {
		t.Fatalf("rollup after analytics pass = %+v err=%v", ru, err)
	}
	if ru.BucketDay != "2026-11-10" {
		t.Fatalf("bucket day = %q, want the pass day 2026-11-10", ru.BucketDay)
	}
	if ru.AsOf != s.UsageAsOf {
		t.Fatalf("rollup as-of %d != summary as-of %d", ru.AsOf, s.UsageAsOf)
	}
}

// TestUsageSpecimenBudgets is the acceptance instrument (openspec
// add-usage-precompute): against an OWNER-SHAPE database it measures
// (1) the view's rollup read path — the <500ms interactive law,
// (2) one RecomputeUsageRollup pass — the <2s maintenance law,
// (3) the legacy live read path — the "before" number for the report.
//
// Skipped unless TESTORAMA_USAGE_SPECIMEN points at a database COPY: the
// specimen (.demo/testorama.db) is read-only evidence — the operator
// takes it with `sqlite3 "file:SPECIMEN?mode=ro" ".backup COPY"`; this
// test then copies that file into its own TempDir (db.Open opens RW +
// WAL, and two runs must never share the copy). Nothing here touches
// .demo itself.
func TestUsageSpecimenBudgets(t *testing.T) {
	src := os.Getenv("TESTORAMA_USAGE_SPECIMEN")
	if src == "" {
		t.Skip("acceptance instrument: set TESTORAMA_USAGE_SPECIMEN=<owner-shape db copy> to run")
	}
	ctx := context.Background()
	work := filepath.Join(t.TempDir(), "specimen.db")
	if err := copyFile(t, src, work); err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, "sqlite://"+work)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	// The just-now read path (what the view's open does, rollup path):
	// latest bucket + org trend + every project's trend + the project
	// the project list, drained as the view's open reads it. Asserts the
	// <500ms law and logs the measured number.
	t0 := time.Now()
	ru, err := LatestUsageRollup(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := UsageHistory(ctx, d, "", 14); err != nil {
		t.Fatal(err)
	}
	if _, err := UsageHistoryAll(ctx, d, 14); err != nil {
		t.Fatal(err)
	}
	rows, err := d.Read.QueryContext(ctx, `SELECT id FROM projects ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	readPath := time.Since(t0)
	t.Logf("specimen shape: bucket=%s as_of=%d projects=%d", ru.BucketDay, ru.AsOf, len(ru.Projects))
	t.Logf("MEASURED view read path (rollup): %s (law <500ms)", readPath)
	if readPath > 500*time.Millisecond {
		t.Fatalf("view read path at the specimen = %s, over the 500ms interactive law", readPath)
	}

	// One maintenance pass (the hourly carrier / the manual refresh
	// verb): the live aggregation happens HERE, never at open.
	t1 := time.Now()
	fresh, err := RecomputeUsageRollup(ctx, d, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	maint := time.Since(t1)
	t.Logf("MEASURED rollup maintenance pass: %s (law <2s), fresh as_of=%d", maint, fresh.AsOf)
	if maint > 2*time.Second {
		t.Fatalf("rollup maintenance at the specimen = %s, over the 2s sweep budget", maint)
	}

	// The legacy live path for contrast (the number this change removes
	// from the open path) — logged, never asserted: it is the "before".
	t2 := time.Now()
	if _, err := GlobalUsage(ctx, d); err != nil {
		t.Fatal(err)
	}
	if _, err := ProjectUsageAll(ctx, d); err != nil {
		t.Fatal(err)
	}
	if _, err := PinnedUsageAll(ctx, d); err != nil {
		t.Fatal(err)
	}
	if _, _, err := DBBytes(ctx, d); err != nil {
		t.Fatal(err)
	}
	if _, err := ProjectDBBytes(ctx, d); err != nil {
		t.Fatal(err)
	}
	t.Logf("MEASURED legacy live read path (before): %s", time.Since(t2))
}

func copyFile(t *testing.T, src, dst string) error {
	t.Helper()
	in, err := os.Open(src) //nolint:gosec // G304: the measurement operator's own TESTORAMA_USAGE_SPECIMEN, the owner-shape database copy the acceptance instrument was pointed at, copied into the test's own temp dir; G703: the taint source is that environment variable, the operator's configuration, never a network input (fix-lint-gosec, R-LG-4)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst) //nolint:gosec // G304: dst is the test's own working copy, specimen.db under its t.TempDir() (fix-lint-gosec, R-LG-4)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
