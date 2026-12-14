package db

// backfill_messages_test.go — the message-search dictionary backfill
// (openspec add-message-search): legacy rows resolve their message/trace
// hashes through the Go pass (SQL cannot sha256), the dictionaries
// dedupe, empty texts stay '', the marker lands on done, a second pass
// is a no-op, a pinned cursor resumes mid-table, and the SQLite FTS
// index is searchable right after the pass (the dictionary INSERTs fired
// the 00044 triggers — the pass never touches the FTS tables).
import (
	"context"
	"path/filepath"
	"strconv"
	"testing"
)

// msSeed seeds one failed result with a raw message/trace pair.
func msSeed(t *testing.T, d *DB, p, r, c, res, message, trace string) {
	t.Helper()
	s2Seed(t, d, p, r, c, res)
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE test_results SET message = ?, trace = ? WHERE id = ?`), message, trace, res); err != nil {
		t.Fatalf("seed message: %v", err)
	}
}

func TestMessageSearchBackfill(t *testing.T) {
	d, err := Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "msb.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// Three results: two SHARE a message (the dedupe law), one has none;
	// traces: two distinct, one empty.
	const shared = "Connection timeout after 30s"
	msSeed(t, d, "p", "run_a", "c1", "res_a", shared, "TimeoutError: connect\n  at net.connect")
	msSeed(t, d, "p", "run_b", "c2", "res_b", shared, "TimeoutError: read\n  at net.read")
	msSeed(t, d, "p", "run_c", "c3", "res_c", "", "")

	// The pass already ran inside Migrate on the empty table ('done');
	// production legacy rows only exist while the marker is pending, so
	// the test rewinds it (the storage-v2 test's pattern).
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE storage_meta SET value = 'pending' WHERE key = 'message_search_backfill'`); err != nil {
		t.Fatal(err)
	}
	if err := d.runMessageSearchBackfill(ctx); err != nil {
		t.Fatalf("backfill: %v", err)
	}

	one := func(q string) int64 {
		var n int64
		if err := d.Read.QueryRowContext(ctx, q).Scan(&n); err != nil {
			t.Fatalf("probe %s: %v", q, err)
		}
		return n
	}
	if n := one(`SELECT COUNT(*) FROM messages`); n != 1 {
		t.Fatalf("messages dictionary = %d rows; want the ONE distinct text (the dedupe law)", n)
	}
	if n := one(`SELECT COUNT(*) FROM traces`); n != 2 {
		t.Fatalf("traces dictionary = %d rows; want the 2 distinct texts", n)
	}
	// The shared message's hash references both results; the message-less
	// result carries ''.
	h := MessageHash(shared)
	if n := one(`SELECT COUNT(*) FROM test_results WHERE message_id = '` + h + `'`); n != 2 {
		t.Fatalf("results referencing the shared hash = %d; want 2", n)
	}
	var gotID string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT message_id FROM test_results WHERE id = 'res_c'`)).Scan(&gotID); err != nil || gotID != "" {
		t.Fatalf("empty message id = %q (err %v); want ''", gotID, err)
	}
	// Trace ids resolve per distinct trace.
	if n := one(`SELECT COUNT(*) FROM test_results WHERE trace_id IN (SELECT hash FROM traces)`); n != 2 {
		t.Fatalf("results keyed to trace hashes = %d; want 2", n)
	}
	// The FTS index is live right after the pass (trigger sync, not a
	// rebuild): the dictionary's text matches a word-prefix query.
	if n := one(`SELECT COUNT(*) FROM messages m JOIN messages_fts f ON f.rowid = m.rowid
		WHERE messages_fts MATCH '"conn"*'`); n != 1 {
		t.Fatalf("FTS prefix match over the dictionary = %d; want 1", n)
	}

	var marker string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT value FROM storage_meta WHERE key = 'message_search_backfill'`).Scan(&marker); err != nil || marker != "done" {
		t.Fatalf("marker = %q (err %v); want done", marker, err)
	}
	// Second pass: a no-op (idempotent dictionary inserts, untouched ids).
	if err := d.runMessageSearchBackfill(ctx); err != nil {
		t.Fatalf("second backfill: %v", err)
	}
	if n := one(`SELECT COUNT(*) FROM messages`); n != 1 {
		t.Fatalf("second pass grew the dictionary to %d; want 1", n)
	}
	// External content = no second text copy: the _content shadow table
	// (contentless mode's private copy) must not exist, and the vtable
	// reads through to the dictionary (COUNT over it = dictionary rows).
	if n := one(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'messages_fts_content'`); n != 0 {
		t.Fatalf("FTS5 grew a private content copy (_content shadow exists); it must reference the dictionary")
	}
	if n := one(`SELECT COUNT(*) FROM messages_fts`); n != 1 {
		t.Fatalf("the vtable reads through to the dictionary: COUNT = %d; want 1 (the dictionary row)", n)
	}
}

// TestMessageSearchBackfillResume proves the cursor: a marker pinned
// mid-table resumes from there; already-processed rows keep their ids,
// later rows resolve, and the final marker is done.
func TestMessageSearchBackfillResume(t *testing.T) {
	d, err := Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "msr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	msSeed(t, d, "p", "run_a", "c1", "res_a", "first failure text", "trace one")
	msSeed(t, d, "p", "run_b", "c2", "res_b", "second failure text", "trace two")
	msSeed(t, d, "p", "run_c", "c3", "res_c", "third failure text", "trace three")

	// res_a already processed (ids set by hand = the writer's dual-write
	// shape, INCLUDING its dictionary rows — the writer inserts them);
	// the cursor sits ON it, so the pass starts at res_b.
	firstHash := MessageHash("first failure text")
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO messages (hash, text) VALUES (?, ?) ON CONFLICT (hash) DO NOTHING`),
		firstHash, "first failure text"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO traces (hash, text) VALUES (?, ?) ON CONFLICT (hash) DO NOTHING`),
		MessageHash("trace one"), "trace one"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE test_results SET message_id = ?, trace_id = ? WHERE id = 'res_a'`),
		firstHash, MessageHash("trace one")); err != nil {
		t.Fatal(err)
	}
	var firstAt, firstRid int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT created_at, rid FROM test_results WHERE id = 'res_a'`).Scan(&firstAt, &firstRid); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE storage_meta SET value = ? WHERE key = 'message_search_backfill'`),
		strconv.FormatInt(firstAt, 10)+":"+strconv.FormatInt(firstRid, 10)); err != nil {
		t.Fatal(err)
	}
	if err := d.runMessageSearchBackfill(ctx); err != nil {
		t.Fatalf("resume backfill: %v", err)
	}
	var withIDs int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM test_results WHERE message_id <> ''`).Scan(&withIDs); err != nil || withIDs != 3 {
		t.Fatalf("results carrying message ids = %d (err %v); want all 3", withIDs, err)
	}
	var dict int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM messages`).Scan(&dict); err != nil || dict != 3 {
		t.Fatalf("dictionary = %d rows (err %v); want the 3 distinct texts", dict, err)
	}
	var marker string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT value FROM storage_meta WHERE key = 'message_search_backfill'`).Scan(&marker); err != nil || marker != "done" {
		t.Fatalf("marker = %q (err %v); want done", marker, err)
	}
}
