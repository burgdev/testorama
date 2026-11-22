// The finished-run data cache IT (openspec fix-report-overview item 6,
// the owner: "Are test resutls properly cached? When I reaload a test
// detail view it always takes quite long, should be almost instand the
// second time"): the run-FROZEN report data answers with the two-class
// policy the synthesized viewer data already ships — a finished/closed
// run's detail, results projection, tree and failure census carry
// `private, max-age=300` + the data etag, and a conditional GET with
// the matching etag answers 304 (skipping the expensive query); a LIVE
// run keeps the mutable default (no cache headers from the handler —
// the security middleware's no-store stays the final word).
package server_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

const frozenCC = "private, max-age=300"

func cacheCase(status string, start int64) map[string][]byte {
	return map[string][]byte{"c1-result.json": []byte(
		`{"historyId":"cache-h1","name":"c1","fullName":"S.c1","status":"` + status + `","start":` +
			itoa(start) + `,"stop":` + itoa(start+500) +
			`,"labels":[{"name":"suite","value":"S1"}]}`)}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func TestFinishedRunDataCaching(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		c.SSEPollInterval = 30 * time.Millisecond
		c.HeartbeatTimeout = 10 * time.Second
	})
	ensureProject(t, e, "acme")

	// a FINISHED run carrying one passed result
	code, _, body := postJSON(t, e, "/api/v1/projects/acme/testruns",
		map[string]any{"external_ref": "cache#1"})
	if code != 201 && code != 200 {
		t.Fatalf("create: %d %v", code, body)
	}
	frozenID, _ := body["id"].(string)
	if frozenID == "" {
		t.Fatalf("create: no id in %v", body)
	}
	uploadFiles(t, e, "/api/v1/projects/acme/testruns/"+frozenID+"/results",
		cacheCase("passed", 1700000000000), nil)
	finishViaAPI(t, e, "acme", frozenID)

	// a LIVE run (streaming — never finished): the live batch upload
	// creates it via ?live=1 + a run-ref header
	liveBody := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		allureFixture(t), map[string]string{"X-Testrun-Ref": "cache-live"})
	liveID, _ := liveBody["testrunId"].(string)
	if liveID == "" {
		t.Fatalf("live upload: no testrunId in %v", liveBody)
	}

	// the results projection actually carries the uploaded row (the
	// tree's rows come from the same seam; ingestion is async — the
	// suite's eventually law)
	eventually(t, "the frozen run's results land", func() bool {
		code, _, rb := getJSON(t, e, "/api/v1/projects/acme/testruns/"+frozenID+"/results?limit=100")
		return code == 200 && len(listItems(t, rb)) == 1
	})

	// ── the frozen surfaces answer max-age=300 + etag ────────────────
	for _, path := range []string{
		"/api/v1/projects/acme/testruns/" + frozenID,
		"/api/v1/projects/acme/testruns/" + frozenID + "/results?limit=100",
		"/api/v1/projects/acme/testruns/" + frozenID + "/results/tree?group_by=suite",
		"/api/v1/projects/acme/testruns/" + frozenID + "/failure-groups?limit=50",
	} {
		code, hdr, b := getJSON(t, e, path)
		if code != 200 {
			t.Fatalf("%s: %d %v", path, code, b)
		}
		if got := hdr.Get("Cache-Control"); got != frozenCC {
			t.Fatalf("%s: Cache-Control = %q, want %q", path, got, frozenCC)
		}
		if hdr.Get("ETag") == "" {
			t.Fatalf("%s: no etag on a frozen answer", path)
		}
	}

	// the conditional GET on the heavy projection answers 304 with the
	// SAME etag (the query string rides the etag — a different query is
	// a different key)
	_, phdr, _ := getJSON(t, e, "/api/v1/projects/acme/testruns/"+frozenID+"/results?limit=100")
	etag := phdr.Get("ETag")
	req, _ := http.NewRequest(http.MethodGet,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+frozenID+"/results?limit=100", nil)
	req.Header.Set("If-None-Match", etag)
	resp, _ := e.do(t, req)
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("conditional results: %d, want 304", resp.StatusCode)
	}
	// a varied query must NOT 304 against the other query's etag
	req2, _ := http.NewRequest(http.MethodGet,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+frozenID+"/results?limit=50", nil)
	req2.Header.Set("If-None-Match", etag)
	resp2, _ := e.do(t, req2)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("varied query: %d, want 200 (the query varies the etag)", resp2.StatusCode)
	}

	// ── the LIVE run keeps the mutable default (handler adds nothing;
	//    the middleware's no-store is the last word in production) ────
	for _, path := range []string{
		"/api/v1/projects/acme/testruns/" + liveID,
		"/api/v1/projects/acme/testruns/" + liveID + "/results?limit=100",
		"/api/v1/projects/acme/testruns/" + liveID + "/results/tree?group_by=suite",
		"/api/v1/projects/acme/testruns/" + liveID + "/failure-groups?limit=50",
	} {
		code, hdr, _ := getJSON(t, e, path)
		if code != 200 && code != 404 {
			t.Fatalf("%s: %d", path, code)
		}
		if code == 200 && hdr.Get("Cache-Control") == frozenCC {
			t.Fatalf("%s: live run must not answer the frozen policy", path)
		}
	}
}
