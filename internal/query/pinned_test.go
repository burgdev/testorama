// pinned_test.go — the retention pin's row state (openspec
// add-pin-to-cli-and-ui, task 1.1): the testruns list and detail rows
// answer `pinned` on every read through the one scan seam (the hidden
// state's own law: populated always, omitted never), a hidden pinned
// run answers true under the show-hidden read (the pin never changed
// the visibility — both states ride the row independently), and the
// wire document carries the key on unpinned rows too (no omitempty
// drift). Seeding mirrors hiding_test.go: straight core-table rows,
// the API's own write (UPDATE testruns SET pinned), the query plane
// reads. Mutant M7 (the scan drops the field) reds both reads.
package query

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// pinEnv seeds two finished runs in one project.
func pinEnv(t *testing.T) *Service {
	t.Helper()
	s := newReqTestService(t)
	visSeedRun(t, s, "hp", "run-a", "im910")
	visSeedRun(t, s, "hp", "run-b", "elara")
	return s
}

// pinRun is the API's own write, applied directly (the route under
// test elsewhere; this lane reads the row).
func pinRun(t *testing.T, s *Service, id string, pinned bool) {
	t.Helper()
	v := 0
	if pinned {
		v = 1
	}
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`UPDATE testruns SET pinned = ? WHERE id = ?`), v, id); err != nil {
		t.Fatalf("pin %s: %v", id, err)
	}
}

func TestPinnedRidesTheRunRows(t *testing.T) {
	t.Parallel()
	s := pinEnv(t)
	ctx := context.Background()
	pinRun(t, s, "run-a", true)

	// The list: the pinned row answers true, the unpinned one false —
	// never omitted (the field is a plain bool through the one seam).
	res, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "hp", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	if len(res.Items) != 2 {
		t.Fatalf("list rows: %d", len(res.Items))
	}
	for _, it := range res.Items {
		want := it.ID == "run-a"
		if it.Pinned != want {
			t.Fatalf("list row %s: pinned=%v, want %v", it.ID, it.Pinned, want)
		}
	}

	// The detail: the same seam, the same answer.
	d, _, aerr := s.GetTestRunDetail(ctx, model.DefaultOrgID, "hp", "run-a")
	if aerr != nil {
		t.Fatalf("detail: %v", aerr)
	}
	if !d.Pinned {
		t.Fatal("detail row: pinned=false, want true")
	}
	d, _, aerr = s.GetTestRunDetail(ctx, model.DefaultOrgID, "hp", "run-b")
	if aerr != nil {
		t.Fatalf("detail run-b: %v", aerr)
	}
	if d.Pinned {
		t.Fatal("detail run-b: pinned=true, want false")
	}

	// The wire document carries the key on the unpinned row (the
	// never-omitted law: the badge's first paint and the control's
	// initial state read the field off rows they already fetch).
	raw, err := json.Marshal(res.Items)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(raw) {
		t.Fatal("marshalled rows are not valid JSON")
	}
	var docs []map[string]any
	if err := json.Unmarshal(raw, &docs); err != nil {
		t.Fatal(err)
	}
	for _, doc := range docs {
		v, ok := doc["pinned"]
		if !ok {
			t.Fatalf("row %v: the pinned key is omitted from the wire", doc["id"])
		}
		_, isBool := v.(bool)
		if !isBool {
			t.Fatalf("row %v: pinned is not a boolean: %T", doc["id"], v)
		}
	}
}

func TestHiddenPinnedRunAnswersBothStates(t *testing.T) {
	t.Parallel()
	s := pinEnv(t)
	ctx := context.Background()
	pinRun(t, s, "run-a", true)
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE testruns SET hidden = 1, hidden_by = 'user:u', hidden_at = 500 WHERE id = 'run-a'`)); err != nil {
		t.Fatal(err)
	}

	// The default read drops the hidden row (the pin never un-hides).
	res, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "hp", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	for _, it := range res.Items {
		if it.ID == "run-a" {
			t.Fatal("hidden run listed without show=hidden")
		}
	}

	// The maintainer's show-hidden read: the row answers BOTH states,
	// independently intact.
	res, aerr = s.ListTestRuns(ctx, model.DefaultOrgID, "hp", ListOpts{Limit: 100, ShowHidden: true})
	if aerr != nil {
		t.Fatalf("show=hidden list: %v", aerr)
	}
	found := false
	for _, it := range res.Items {
		if it.ID == "run-a" {
			found = true
			if !it.Pinned || !it.Hidden || it.HiddenBy != "user:u" {
				t.Fatalf("hidden+pinned row lost a state: pinned=%v hidden=%v by=%q", it.Pinned, it.Hidden, it.HiddenBy)
			}
		}
	}
	if !found {
		t.Fatal("hidden pinned run missing from show=hidden list")
	}

	// The detail under the same view.
	d, _, aerr := s.GetTestRunDetailForView(ctx, model.DefaultOrgID, "hp", "run-a", true)
	if aerr != nil {
		t.Fatalf("detail show=hidden: %v", aerr)
	}
	if !d.Pinned || !d.Hidden {
		t.Fatalf("detail show=hidden lost a state: pinned=%v hidden=%v", d.Pinned, d.Hidden)
	}
}
