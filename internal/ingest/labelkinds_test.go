// Label-kind discovery tests (openspec add-project-properties): unseen
// label kinds become draft registry rows inside the batch transaction;
// default kinds never materialize; re-ingest never rewrites; operator rows
// (confirmed / materialized defaults) are untouchable by discovery.
package ingest

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// labelKindRows reads the project's stored label_kinds rows.
func labelKindRows(t *testing.T, s *Service, project string) map[string]string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT kind, status FROM label_kinds WHERE project_id = ?`), project)
	if err != nil {
		t.Fatalf("select label kinds: %v", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var kind, status string
		if err := rows.Scan(&kind, &status); err != nil {
			t.Fatalf("scan label kind: %v", err)
		}
		out[kind] = status
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLabelKindDiscoveryAtIngest(t *testing.T) {
	s := newBareService(t)

	// batch with a default kind, a custom kind, and a malformed "kind"
	ingestReqBatch(t, s, "proj", "ci#1",
		reqResultFile("one", "h1", "passed", []model.Label{
			{Name: "epic", Value: "EP-1"},
			{Name: "band", Value: "high"},
			{Name: "not a kind!", Value: "junk"},
		}, nil))

	kinds := labelKindRows(t, s, "proj")
	if len(kinds) != 1 {
		t.Fatalf("stored rows: %v (only the custom kind should exist)", kinds)
	}
	if kinds["band"] != model.LabelKindDraft {
		t.Fatalf("band status: %q", kinds["band"])
	}
	if _, ok := kinds["epic"]; ok {
		t.Fatal("default kind materialized at ingest")
	}
	if _, ok := kinds["not a kind!"]; ok {
		t.Fatal("malformed kind name registered")
	}

	// re-ingest (new result, same kind): no rewrite, no duplicate
	ingestReqBatch(t, s, "proj", "ci#2",
		reqResultFile("two", "h2", "passed", []model.Label{{Name: "band", Value: "low"}}, nil))
	kinds = labelKindRows(t, s, "proj")
	if len(kinds) != 1 || kinds["band"] != model.LabelKindDraft {
		t.Fatalf("re-ingest rewrote discovery: %v", kinds)
	}

	// an operator-confirmed row is never touched by later batches
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`UPDATE label_kinds SET status = 'confirmed', hidden = 0 WHERE project_id = 'proj' AND kind = 'band'`)); err != nil {
		t.Fatal(err)
	}
	ingestReqBatch(t, s, "proj", "ci#3",
		reqResultFile("three", "h3", "passed", []model.Label{{Name: "band", Value: "mid"}}, nil))
	kinds = labelKindRows(t, s, "proj")
	if kinds["band"] != model.LabelKindConfirmed {
		t.Fatalf("discovery rewrote a confirmed row: %v", kinds)
	}

	// a materialized default kind stays materialized (never re-drafted)
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO label_kinds (project_id, kind, display_name, position, use_tree, use_metadata,
			use_facet, hidden, status, first_seen_at, updated_at, updated_by)
		 VALUES ('proj', 'epic', 'Epics', 3, 1, 1, 1, 0, 'default', 0, 1, 'test')`)); err != nil {
		t.Fatal(err)
	}
	ingestReqBatch(t, s, "proj", "ci#4",
		reqResultFile("four", "h4", "passed", []model.Label{{Name: "epic", Value: "EP-2"}}, nil))
	kinds = labelKindRows(t, s, "proj")
	if kinds["epic"] != model.LabelKindDefault {
		t.Fatalf("discovery rewrote a materialized default: %v", kinds)
	}

	// discovery is project-scoped: another project's batch creates its own row
	ingestReqBatch(t, s, "other", "ci#1",
		reqResultFile("five", "h5", "passed", []model.Label{{Name: "band", Value: "x"}}, nil))
	if got := labelKindRows(t, s, "other"); len(got) != 1 || got["band"] != model.LabelKindDraft {
		t.Fatalf("cross-project discovery: %v", got)
	}
}
