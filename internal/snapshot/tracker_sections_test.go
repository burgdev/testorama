package snapshot_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/snapshot"
)

// seedDefect inserts the defects-section FK root for mappings.
func seedDefect(t *testing.T, d *db.DB, project, id string) {
	t.Helper()
	exec(t, d, `INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
		VALUES (?, ?, 'Login broken', 'known', 'product', 'alice', 100, 200)`, id, project)
}

// TestTrackerSectionsRoundTrip: tracker definitions + defect↔issue mappings
// serialize into their sections and restore into a fresh DB; a mapping
// whose tracker definition is missing is skipped, counted, never fatal.
func TestTrackerSectionsRoundTrip(t *testing.T) {
	t.Parallel()
	d := openDB(t)
	seedProject(t, d, "proj")
	seedDefect(t, d, "proj", "def-1")
	exec(t, d, `INSERT INTO trackers (name, type, enabled, base_url, repo, project, projects,
		    issue_title, issue_body, comment_tpl, labels, create_on, close_map, state_map,
		    timeout_ms, rate_per_min, updated_at, updated_by)
		VALUES ('gh', 'github', 1, 'https://api.github.com', 'acme/app', '', '["proj"]',
		    '[{defect.category}] {defect.title}', 'body {defect.id}', '', '["testorama"]',
		    'known', '{"fixed":"closed"}', '{"closed":"fixed"}', 10000, 60, 123, 'op')`)
	exec(t, d, `INSERT INTO tracker_issues (id, project_id, tracker, defect_id, issue_key, issue_url, state, created_at, updated_at)
		VALUES ('ti-1', 'proj', 'gh', 'def-1', '42', 'https://gh/42', 'open', 200, 201)`)
	exec(t, d, `INSERT INTO tracker_issues (id, project_id, tracker, defect_id, issue_key, issue_url, state, created_at, updated_at)
		VALUES ('ti-2', 'proj', 'ghost', 'def-1', '9', 'https://gh/9', 'open', 200, 201)`)

	ser := snapshot.NewSerializer(d, snapshot.SerializerOptions{Now: func() time.Time { return time.UnixMilli(0) }})
	snap, err := ser.Serialize(context.Background(), "proj")
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}
	if len(snap.Sections.Trackers.Trackers) != 1 {
		t.Fatalf("trackers section: %+v", snap.Sections.Trackers)
	}
	def := snap.Sections.Trackers.Trackers[0]
	if def.Name != "gh" || def.Repo != "acme/app" || !def.Enabled ||
		len(def.Projects) != 1 || def.Projects[0] != "proj" ||
		def.CloseMap["fixed"] != "closed" || def.StateMap["closed"] != "fixed" ||
		len(def.Labels) != 1 {
		t.Fatalf("tracker def round-trip shape: %+v", def)
	}
	if len(snap.Sections.TrackerIssues.Issues) != 2 {
		t.Fatalf("tracker_issues section: %+v", snap.Sections.TrackerIssues)
	}
	// The serialized document carries no secret-shaped keys at all.
	raw, _ := json.Marshal(snap)
	for _, banned := range []string{"token", "webhook_secret", "password"} {
		if strings.Contains(string(raw), `"`+banned+`"`) {
			t.Fatalf("document mentions %q", banned)
		}
	}

	// Fresh DB: import restores the def and the mapping for a known def;
	// the ghost-tracker mapping is skipped + counted.
	fresh := openDB(t)
	seedProject(t, fresh, "proj")
	seedDefect(t, fresh, "proj", "def-1")
	im := snapshot.NewImporter(fresh, snapshot.ImporterOptions{AllowProjectCreate: true,
		GlobalAuth: func(string) bool { return true }}) // round-trip lane: the denial has its own suite
	doc, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := im.Import(context.Background(), "proj", doc)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if sum.Counts["trackers"] != 1 || sum.Counts["tracker_issues"] != 1 ||
		sum.Counts["tracker_issues_skipped"] != 1 {
		t.Fatalf("summary: %+v", sum)
	}
	var repo, projects string
	if err := fresh.Read.QueryRowContext(context.Background(),
		`SELECT repo, projects FROM trackers WHERE name = 'gh'`).Scan(&repo, &projects); err != nil {
		t.Fatalf("restored def: %v", err)
	}
	if repo != "acme/app" || projects != `["proj"]` {
		t.Fatalf("restored def shape: %s %s", repo, projects)
	}
	var url string
	if err := fresh.Read.QueryRowContext(context.Background(),
		`SELECT issue_url FROM tracker_issues WHERE tracker = 'gh' AND defect_id = 'def-1'`).Scan(&url); err != nil {
		t.Fatalf("restored mapping: %v", err)
	}
	if url != "https://gh/42" {
		t.Fatalf("restored mapping url: %s", url)
	}

	// The cheap fingerprint moves with the sections (dirty signal).
	f1, err := ser.CheapFingerprint(context.Background(), "proj")
	if err != nil {
		t.Fatal(err)
	}
	exec(t, d, `UPDATE tracker_issues SET state = 'closed', updated_at = 999 WHERE id = 'ti-1'`)
	f2, err := ser.CheapFingerprint(context.Background(), "proj")
	if err != nil {
		t.Fatal(err)
	}
	if f1 == f2 {
		t.Fatal("tracker_issues change must move the cheap fingerprint")
	}
}
