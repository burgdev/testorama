// ListDefects state-filter unit tests (openspec add-ui-nav FIX): the
// registry's Open|Closed lanes read state=open|closed server-side —
// closed = fixed|verified|invalid. Defects are seeded by direct SQL (the
// state machine is not under test; the WHERE clause is).
package triage

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

func seedDefect(t *testing.T, env *consumerEnv, id, project, state string) {
	t.Helper()
	now := int64(1_700_000_000_000)
	if _, err := env.d.Write.ExecContext(context.Background(),
		`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, occurrences)
		 VALUES (?, ?, ?, ?, 'product', 'tester', ?, ?, 1)`,
		id, project, "defect "+id, state, now, now); err != nil {
		t.Fatalf("seed defect %s: %v", id, err)
	}
}

// newDefectsEnv: one migrated database; the service only needs the DB for
// ListDefects's read path.
func newDefectsEnv(t *testing.T) *consumerEnv {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "defects.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	// defects.project_id is FK-bound: both scopes exist
	for _, p := range []string{"p1", "p2"} {
		if _, err := d.Write.ExecContext(ctx,
			`INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)`, p, p, int64(1)); err != nil {
			t.Fatal(err)
		}
	}
	return &consumerEnv{d: d, svc: NewService(d, DefaultSettings())}
}

func TestListDefectsStateClosed(t *testing.T) {
	e := newDefectsEnv(t)
	// every state once, then a second fixed one past the first page
	states := []string{"new", "known", "fixed", "verified", "invalid", "fixed"}
	for i, s := range states {
		seedDefect(t, e, fmt.Sprintf("d-%02d-%s", i, s), "p1", s)
	}
	// wrong project: never seen regardless of state
	seedDefect(t, e, "other-project", "p2", "fixed")

	ctx := context.Background()

	closed, total, err := e.svc.ListDefects(ctx, "p1", "closed", "", "", "", "", 50, 0, "", nil)
	if err != nil {
		t.Fatalf("state=closed: %v", err)
	}
	if total != 4 || len(closed) != 4 {
		t.Fatalf("state=closed: want 4 fixed|verified|invalid, got %d rows / total %d", len(closed), total)
	}
	for _, d := range closed {
		switch d.State {
		case "fixed", "verified", "invalid":
		default:
			t.Fatalf("state=closed returned %q (%s)", d.State, d.ID)
		}
	}

	open, total, err := e.svc.ListDefects(ctx, "p1", "open", "", "", "", "", 50, 0, "", nil)
	if err != nil {
		t.Fatalf("state=open: %v", err)
	}
	if total != 2 || len(open) != 2 {
		t.Fatalf("state=open: want 2, got %d / %d", len(open), total)
	}

	all, total, err := e.svc.ListDefects(ctx, "p1", "all", "", "", "", "", 50, 0, "", nil)
	if err != nil {
		t.Fatalf("state=all: %v", err)
	}
	if total != 6 || len(all) != 6 {
		t.Fatalf("state=all: want 6, got %d / %d", len(all), total)
	}

	one, _, err := e.svc.ListDefects(ctx, "p1", "verified", "", "", "", "", 50, 0, "", nil)
	if err != nil {
		t.Fatalf("state=verified: %v", err)
	}
	if len(one) != 1 || one[0].State != "verified" {
		t.Fatalf("state=verified: want exactly the verified defect, got %d rows", len(one))
	}

	if _, _, err := e.svc.ListDefects(ctx, "p1", "bogus", "", "", "", "", 50, 0, "", nil); err == nil {
		t.Fatal("state=bogus must 400")
	}
}

// The pagination contract the Closed lane relies on: total counts the
// WHOLE closed set even when the page is capped below it (badge truth).
func TestListDefectsStateClosedPagesPastCap(t *testing.T) {
	e := newDefectsEnv(t)
	const n = 25 // > one page of 10
	for i := 0; i < n; i++ {
		seedDefect(t, e, fmt.Sprintf("d-fixed-%02d", i), "p1", "fixed")
	}
	for i := 0; i < 3; i++ {
		seedDefect(t, e, fmt.Sprintf("d-new-%02d", i), "p1", "new")
	}

	page, total, err := e.svc.ListDefects(context.Background(), "p1", "closed", "", "", "", "", 10, 0, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 10 {
		t.Fatalf("capped page: want 10 rows, got %d", len(page))
	}
	if total != int64(n) {
		t.Fatalf("capped page: total must be the whole closed set (%d), got %d", n, total)
	}
}
