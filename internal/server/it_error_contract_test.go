// The opaque 500's sentence at its writers (openspec
// fix-alpha3-key-and-error-contract, item 7 — P11). An internal error
// answers the ONE sentence the three writers share — `internal error;
// quote correlation id <id> when reporting this` — and the web shell reads
// the id from it (the api-platform delta). Legs in this file: the query
// writer, reached by the project list on a broken-schema server, and the
// ingest writer, reached by an upload on the same server; the ONE error
// writer's leg is the internal test beside this file (the recorder). A
// reworded sentence in any one of the writers reds its own leg (M12).
package server_test

import (
	"context"
	"regexp"
	"testing"
)

// opaqueSentence is the three writers' shared sentence; the id is
// alphanumeric (today twelve lowercase hex of ids.New()[:12]).
var opaqueSentence = regexp.MustCompile(`^internal error; quote correlation id ([0-9A-Za-z]{8,64}) when reporting this$`)

// assertOpaqueSentence reads a 500 as the shared sentence and returns its id.
func assertOpaqueSentence(t *testing.T, where string, status int, body map[string]any) string {
	t.Helper()
	msg, _ := body["message"].(string)
	if status != 500 || body["error"] != "internal" || !opaqueSentence.MatchString(msg) {
		t.Fatalf("%s: want 500 internal with the shared sentence, got %d %v", where, status, body)
	}
	return opaqueSentence.FindStringSubmatch(msg)[1]
}

// TestOpaque500SentenceAtTheQueryAndIngestWriters breaks the schema ONE
// way — the testruns table leaves — and reads the sentence off the two
// writers that road reaches: the project list (the query writer's
// internalQ, at the list's LEFT JOIN on testruns) and an upload (the
// ingest writer's internalErr, at its testrun lookup). The org
// resolution the middleware runs first reads projects alone, which
// stays, so the upload reaches ingest and not a 503.
func TestOpaque500SentenceAtTheQueryAndIngestWriters(t *testing.T) {
	e := newAuthEnv(t, nil)
	// the witness: both roads answer on the intact server
	if status, _, _ := e.call("GET", "/api/v1/projects", adminToken, nil, nil); status != 200 {
		t.Fatalf("the project list must answer 200 before the break: %d", status)
	}
	if status, body := pushBatch(t, e, adminToken, "ci", "w-1", nil); status != 200 && status != 201 {
		t.Fatalf("the upload must answer 2xx before the break: %d %v", status, body)
	}
	// the broken-schema server: the testruns table is gone by name
	if _, err := e.dbh.Write.ExecContext(context.Background(), `ALTER TABLE testruns RENAME TO testruns_broken`); err != nil {
		t.Fatalf("break the schema: %v", err)
	}
	// the query writer: the project list
	status, _, body := e.call("GET", "/api/v1/projects", adminToken, nil, nil)
	queryID := assertOpaqueSentence(t, "the project list (the query writer)", status, body)
	// the ingest writer: an upload
	status, body = pushBatch(t, e, adminToken, "ci", "w-2", nil)
	ingestID := assertOpaqueSentence(t, "an upload (the ingest writer)", status, body)
	// two writers, two mints, two ids
	if queryID == ingestID {
		t.Fatalf("two writers minted one id %q: the legs did not reach two writers", queryID)
	}
}
