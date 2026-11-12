package ingest

// textdict_test.go — the message/trace dictionary writer resolve
// (openspec add-message-search): failure texts dedupe through
// content-addressed dictionaries at insert (hash-keyed, NO read-back),
// the result rows carry message_id/trace_id alongside the raw columns
// (dual-write), repeats within a batch and across batches collapse to
// one dictionary row, and empty texts never touch the dictionary.
import (
	"context"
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
