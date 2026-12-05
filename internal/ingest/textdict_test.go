package ingest

// textdict_test.go — the message/trace dictionary writer resolve
// (openspec add-message-search): failure texts dedupe through
// content-addressed dictionaries at insert (hash-keyed, NO read-back),
// the result rows carry message_id/trace_id alongside the raw columns
// (dual-write), repeats within a batch and across batches collapse to
// one dictionary row, empty texts never touch the dictionary, and the
// writer's table is a closed set (a name outside it errors before any
// statement runs: fix-micro-2026-12-05-tools, R5).
import (
	"context"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

func TestTextDictWriterDualWrite(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	uploadBatch(t, s)
	var ingested int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results`)).Scan(&ingested); err != nil || ingested == 0 {
		t.Fatalf("test harness: the fixture batch ingested no results (%d, err %v)", ingested, err)
	}
	one := func(q string, args ...any) (int64, string) {
		var n int64
		var v string
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...).Scan(&n, &v); err != nil {
			t.Fatalf("probe %s: %v", q, err)
		}
		return n, v
	}
	// The fixture's one failed result carries the checkout message; the
	// passed results carry no message. Dictionary: exactly one row,
	// keyed by the sha256 of the text.
	wantMsg := "expected 'OK' got 'CARD_DECLINED'"
	wantTrace := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)"
	n, got := one(`SELECT COUNT(*), MIN(text) FROM messages`)
	if n != 1 || got != wantMsg {
		t.Fatalf("messages dictionary = %d rows, text %q; want 1 row %q", n, got, wantMsg)
	}
	n, got = one(`SELECT COUNT(*), MIN(text) FROM traces`)
	if n != 1 || got != wantTrace {
		t.Fatalf("traces dictionary = %d rows, text %q; want 1 row (the fixture trace)", n, got)
	}
	// Dual-write: the failed result's ids are the hashes; every
	// message-less result carries ''.
	var failed string
	var msgID, trID string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id, message_id, trace_id FROM test_results WHERE status = 'failed'`)).
		Scan(&failed, &msgID, &trID); err != nil {
		t.Fatalf("failed result: %v", err)
	}
	if msgID != db.MessageHash(wantMsg) || trID != db.MessageHash(wantTrace) {
		t.Fatalf("ids = (%s, %s); want the sha256 hashes of message/trace", msgID, trID)
	}
	var empties int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE message = '' AND message_id != ''`)).
		Scan(&empties); err != nil || empties != 0 {
		t.Fatalf("message-less results with ids: %d (err %v)", empties, err)
	}
	// The raw columns stay (dual-write until the readers migrate).
	var raw int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE message != '' AND message = (SELECT text FROM messages WHERE hash = message_id)`)).
		Scan(&raw); err != nil || raw != 1 {
		t.Fatalf("raw column disagrees with the dictionary: %d rows (err %v)", raw, err)
	}
	// The dictionary insert is idempotent across batches: the SAME
	// failed fixture re-uploaded (a new run) conflicts away, and both
	// runs' results reference the one row.
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "ci#2", Files: fixtureFiles(t)}); aerr != nil {
		t.Fatalf("re-upload: %d %s", aerr.Status, aerr.Message)
	}
	n, _ = one(`SELECT COUNT(*), MIN(text) FROM messages`)
	if n != 1 {
		t.Fatalf("messages dictionary grew to %d on a repeat upload; want the one row", n)
	}
	var refs int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE message_id = ?`), msgID).Scan(&refs); err != nil || refs < 2 {
		t.Fatalf("results referencing the dictionary row = %d (err %v); want >= 2 (both runs)", refs, err)
	}
}

// TestTextDictIDRefusesAnUnknownTable pins textDictID's closed set
// (fix-micro-2026-12-05-tools, R5; the gosec reading's note, fix-lint-gosec
// task 9): the table is chosen by a two-case switch, and a name outside
// the set errors BEFORE any statement runs — the error names the set,
// not a database's complaint about a table it lacks; nothing is written
// and the memo stays empty — while the two names of the set each write
// their own dictionary, in the one transaction, each with its own memo
// (the shape of the two callers in service.go). THE NAMED MUTANT (M9):
// a default arm answering ("", nil) leaves this red on the error, and
// a default arm that builds the statement from the name reds it on the
// set's name in the error (a database error carries none).
func TestTextDictIDRefusesAnUnknownTable(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	const text = "the text dictionary's closed set"
	const set = "messages, traces"
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	memo := map[string]bool{}
	id, err := s.textDictID(ctx, tx, "shadows", text, memo)
	if err == nil {
		t.Fatalf("textDictID with a table outside the set answered (%q, nil); want an error", id)
	}
	if !strings.Contains(err.Error(), "shadows") || !strings.Contains(err.Error(), "messages") || !strings.Contains(err.Error(), "traces") {
		t.Fatalf("the error names neither the refused table nor the set %q: %v", set, err)
	}
	if id != "" || len(memo) != 0 {
		t.Fatalf("a refused name answered %q and wrote the memo %v; want an empty id and an empty memo", id, memo)
	}
	for _, table := range []string{"messages", "traces"} {
		memo := map[string]bool{}
		got, err := s.textDictID(ctx, tx, table, text, memo)
		if err != nil || got != db.MessageHash(text) || !memo[got] {
			t.Fatalf("%s: (%q, %v), memo %v; want the text's hash, no error and the memo hit", table, got, err, memo)
		}
		var n int64
		if err := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT COUNT(*) FROM `+table+` WHERE hash = ?`), got).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d rows carry the hash (err %v); want the one row", table, n, err)
		}
	}
}
