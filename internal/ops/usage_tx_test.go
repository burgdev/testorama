package ops

// The usage bucket written whole (openspec fix-usage-rollup-transaction):
// WriteUsageSnapshots writes a day's rows, every project row and the
// org-total row, in ONE transaction, and its package hook
// usageRowWritten (a no-op in production) lets a test READ between the
// rows. The two pins here are SERIAL with the rest of the package by
// construction: no test in the package calls t.Parallel, and these swap
// the package var for their own duration (t.Cleanup restores it), so
// they must never run alongside a test that writes snapshots.
//
//   - TestWriteUsageSnapshotsLandsABucketWhole, the read-between pin: a
//     fresh day reads EMPTY at every hook and a rewrite day reads the
//     OLD set at every hook; the NEW set appears only after the write
//     returned.
//   - TestWriteUsageSnapshotsRacingWritersLeaveTheLastWhole: two writers
//     racing through the same day leave the last writer's bucket WHOLE.

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// hookReading is one reading of a day's rows, taken on the Read pool
// right after one row's upsert (after = that row's project id; "" = the
// org-total row).
type hookReading struct {
	after string
	rows  map[string]int64
}

// readDayRows reads one bucket day's (project_id, blob_bytes) rows on
// the Read pool: what a reader of the day sees NOW.
func readDayRows(ctx context.Context, d *db.DB, day time.Time) (map[string]int64, error) {
	rows, err := d.Read.QueryContext(ctx, d.Rebind(
		`SELECT project_id, blob_bytes FROM usage_snapshots WHERE bucket_day = ?`),
		bucketDay(day))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var p string
		var n int64
		if err := rows.Scan(&p, &n); err != nil {
			return nil, err
		}
		out[p] = n
	}
	return out, rows.Err()
}

// bucketEqual: two readings of a day are the same set.
func bucketEqual(a, b map[string]int64) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// formatBucket renders a day's rows in the design's notation: the
// projects by id, the org-total sentinel last: {pa: 100, pb: 0, "": 7}.
func formatBucket(rows map[string]int64) string {
	keys := make([]string, 0, len(rows))
	for k := range rows {
		if k != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	_, hasOrg := rows[""]
	if hasOrg {
		keys = append(keys, "")
	}
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		if k == "" {
			parts = append(parts, fmt.Sprintf(`"": %d`, rows[k]))
		} else {
			parts = append(parts, fmt.Sprintf("%s: %d", k, rows[k]))
		}
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// rowName names the row a reading follows in a failure message.
func rowName(projectID string) string {
	if projectID == "" {
		return "org-total"
	}
	return projectID
}

// newUsageTxDB opens a SQLite database with the projects pa and pb created
// (TestLatestUsageRollupReadsBucket's shape): the writer writes a row for
// EVERY project listProjects() returns, so pb exists for its row to land,
// and a project with no per-map entry gets a row of zeros. The database is
// a copy of the template the binary migrated once (openspec
// add-db-template-fixture, design 2), opened through db.Open with no
// Migrate.
func newUsageTxDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(t.Context(), "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	for _, p := range []string{"pa", "pb"} {
		if _, err := d.Write.ExecContext(t.Context(), d.Rebind(
			`INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)`),
			p, p, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

// recordUsageRowHooks replaces usageRowWritten for the test's remaining
// life: every call reads the day's rows on the Read pool, at the call,
// and appends the reading (the read between the rows). The old hook is
// restored by t.Cleanup.
func recordUsageRowHooks(t *testing.T, d *db.DB, day time.Time, readings *[]hookReading) {
	t.Helper()
	old := usageRowWritten
	usageRowWritten = func(projectID string) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		rows, err := readDayRows(ctx, d, day)
		if err != nil {
			t.Errorf("the reading after the %s row: %v", rowName(projectID), err)
			return
		}
		*readings = append(*readings, hookReading{after: projectID, rows: rows})
	}
	t.Cleanup(func() { usageRowWritten = old })
}

// assertHookRows is the read-between pin's own precondition (mutant M4):
// the hook fired exactly once per row of the write, the project rows in
// id order and then the org-total row. The readings the pin asserts are
// one per project row AND one for the org row, so a narrowed seam cannot
// pass silently.
func assertHookRows(t *testing.T, readings []hookReading) {
	t.Helper()
	got := make([]string, 0, len(readings))
	for _, r := range readings {
		got = append(got, fmt.Sprintf("%q", r.after))
	}
	want := []string{`"pa"`, `"pb"`, `""`}
	if !slices.Equal(got, want) {
		t.Errorf("the hook fired after the rows %s, want exactly %s (once per project row, the org-total row last)",
			strings.Join(got, " "), strings.Join(want, " "))
	}
}

// assertDay reads the day's rows on the Read pool and compares the set.
func assertDay(t *testing.T, d *db.DB, day time.Time, want map[string]int64, when string) {
	t.Helper()
	got, err := readDayRows(t.Context(), d, day)
	if err != nil {
		t.Fatal(err)
	}
	if !bucketEqual(got, want) {
		t.Errorf("the day's rows %s = %s, want %s", when, formatBucket(got), formatBucket(want))
	}
}

// TestWriteUsageSnapshotsLandsABucketWhole: a read between the rows of
// one bucket's write never finds a partial day. The hook reads the day's
// rows on the Read pool at every call (after each project row and after
// the org-total row): on a FRESH day every reading is EMPTY (nothing of
// the write is visible before the commit); on a REWRITE day every
// reading is exactly the OLD set (never the new project rows under the
// old org row); after the write returns the reading is the NEW set. The
// write is {pa: 100, pb: 50}, org 150.
func TestWriteUsageSnapshotsLandsABucketWhole(t *testing.T) {
	d := newUsageTxDB(t)
	newPer, newGlobal := map[string]int64{"pa": 100, "pb": 50}, int64(150)
	newSet := map[string]int64{"pa": 100, "pb": 50, "": 150}
	oldPer, oldGlobal := map[string]int64{"pa": 7}, int64(7)
	oldSet := map[string]int64{"pa": 7, "pb": 0, "": 7}

	t.Run("fresh day", func(t *testing.T) {
		day := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
		var readings []hookReading
		recordUsageRowHooks(t, d, day, &readings)
		if err := WriteUsageSnapshots(t.Context(), d, day, newPer, newGlobal); err != nil {
			t.Fatal(err)
		}
		assertHookRows(t, readings)
		for _, r := range readings {
			if len(r.rows) != 0 {
				t.Errorf("fresh day: the reading after the %s row = %s, want EMPTY (nothing of the write is visible before the commit)",
					rowName(r.after), formatBucket(r.rows))
			}
		}
		assertDay(t, d, day, newSet, "after the write returned")
	})

	t.Run("rewrite day", func(t *testing.T) {
		day := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
		// The day already holds the OLD set from an earlier write.
		if err := WriteUsageSnapshots(t.Context(), d, day, oldPer, oldGlobal); err != nil {
			t.Fatal(err)
		}
		assertDay(t, d, day, oldSet, "after the earlier write")
		var readings []hookReading
		recordUsageRowHooks(t, d, day, &readings)
		if err := WriteUsageSnapshots(t.Context(), d, day, newPer, newGlobal); err != nil {
			t.Fatal(err)
		}
		assertHookRows(t, readings)
		for _, r := range readings {
			if !bucketEqual(r.rows, oldSet) {
				t.Errorf("rewrite day: the reading after the %s row = %s, want the OLD set %s (never the new project rows under the old org row)",
					rowName(r.after), formatBucket(r.rows), formatBucket(oldSet))
			}
		}
		assertDay(t, d, day, newSet, "after the write returned")
	})
}

// TestWriteUsageSnapshotsRacingWritersLeaveTheLastWhole: two writers
// racing through the same day leave the LAST writer's bucket WHOLE,
// never a row-by-row mix.
//
// THE INTERLEAVING (design R-H4): writer A ({pa: 100}, org 100) parks on
// the hook's FIRST call only (a once-flag: every later call, A's own or
// B's, passes through); the test starts writer B ({pa: 300, pb: 50}, org
// 350) only after A signalled that it parked, so B's own hook calls pass
// through and B never parks; A waits until B is done OR a 2 s bound
// passes (a channel wait, never a sleep), then resumes. THE SETS: A's
// FULL set is {pa: 100, pb: 0, "": 100} (its pb row of zeros, then the
// org row); B's is {pa: 300, pb: 50, "": 350}.
//
// WITH THE TRANSACTION: B's BeginTx waits for the Write connection A's
// transaction holds (the Write pool is one connection), so B is never
// done inside the bound; A commits its whole set; B then writes its
// whole set over it. BEFORE IT each upsert autocommitted and took the
// Write connection per statement, so B ran whole between A's rows and
// A's remaining rows landed over B's: {pa: 300, pb: 0, "": 100}, B's pa
// under A's org total with A's zero for pb.
func TestWriteUsageSnapshotsRacingWritersLeaveTheLastWhole(t *testing.T) {
	d := newUsageTxDB(t)
	day := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	aPer, aGlobal := map[string]int64{"pa": 100}, int64(100)
	bPer, bGlobal := map[string]int64{"pa": 300, "pb": 50}, int64(350)
	aSet := map[string]int64{"pa": 100, "pb": 0, "": 100}
	bSet := map[string]int64{"pa": 300, "pb": 50, "": 350}

	parked := make(chan struct{}) // closed by the hook's first call, before it waits
	bDone := make(chan struct{})  // closed when B's write returned
	const parkBound = 2 * time.Second
	var parkedOnce atomic.Bool
	var bDoneInsideBound bool // A's goroutine writes it inside the park; read after A returned
	old := usageRowWritten
	usageRowWritten = func(projectID string) {
		if !parkedOnce.CompareAndSwap(false, true) {
			return // every later call passes through
		}
		// THE PARK: A's first row (pa) landed. Signal first, then wait.
		close(parked)
		select {
		case <-bDone:
			bDoneInsideBound = true
		case <-time.After(parkBound):
		}
	}
	t.Cleanup(func() { usageRowWritten = old })

	ctx := t.Context()
	aErr := make(chan error, 1)
	bErr := make(chan error, 1)
	go func() { aErr <- WriteUsageSnapshots(ctx, d, day, aPer, aGlobal) }()
	<-parked // A signalled that it parked on its first row
	go func() {
		bErr <- WriteUsageSnapshots(ctx, d, day, bPer, bGlobal)
		close(bDone)
	}()
	// Both writers return before the day is read; a writer that never
	// returns is a deadlock and is reported, not waited out.
	waitWriter := func(name string, ch <-chan error) {
		select {
		case err := <-ch:
			if err != nil {
				t.Fatalf("writer %s: %v", name, err)
			}
		case <-time.After(30 * time.Second):
			t.Fatalf("writer %s did not return within 30s (a deadlock in the write)", name)
		}
	}
	waitWriter("A", aErr)
	waitWriter("B", bErr)
	t.Logf("the park: B done inside A's %s bound = %v", parkBound, bDoneInsideBound)
	if bDoneInsideBound {
		t.Errorf("B's write finished inside A's %s park bound: B's BeginTx must wait for the Write connection A's transaction holds (one upsert per statement, autocommitted, takes it per statement instead)", parkBound)
	}
	got, err := readDayRows(t.Context(), d, day)
	if err != nil {
		t.Fatal(err)
	}
	if !bucketEqual(got, aSet) && !bucketEqual(got, bSet) {
		t.Errorf("the day after both writers returned = %s, want exactly A's set %s or exactly B's set %s (the last writer whole, never a row-by-row mix)",
			formatBucket(got), formatBucket(aSet), formatBucket(bSet))
	}
	t.Logf("the day after both writers returned = %s", formatBucket(got))
}
