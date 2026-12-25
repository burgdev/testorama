package server

// it_reports_attachment_read_internal_test.go — the REAL verdict path of the
// report's attachment read (openspec fix-attachment-read-failure-distinction;
// the external twin, it_reports_attachment_read_test.go, stages the typed
// verdict itself over the fs backend and walks the three roads): the fake S3
// (internal/testutil/fakes3) answers 503 to every attempt of the object's GET
// behind the real SDK client, gate and retryer; the retries end in the
// storage's slow verdict ((*S3).verdict: a *storage.SlowError of op get and
// class server) and the route answers the one error writer's 503 storage-slow
// with Retry-After the gate's wait rounded up — nothing flagged, no ERROR
// line, the next report status present, and the backend saw the retries run
// before the verdict. BEFORE the cure the route answered the placeholder 404
// report-attachment-unavailable to the outage (the hole, on record under the
// lane's logs).

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/storage"
)

// TestAttachmentReadCauseTheS3VerdictPath: the storage's own verdict after
// its retries, met on the route. Mutants: the kinds collapsed back into the
// placeholder (reds on the status); a 503 that flags (reds on the row).
func TestAttachmentReadCauseTheS3VerdictPath(t *testing.T) {
	e := newBackpressureEnv(t, storage.OpenOptions{MaxInflight: 2, InflightWait: 2500 * time.Millisecond}, 0, nil)
	// One result with one attachment above any ceiling (packing is off at 0):
	// its row names a blob key, and the read is one whole GET.
	ans := e.post(t, e.ts.Client(), "/api/v1/projects/proj/uploads", resultsOf(1, 70<<10, 0), map[string]string{"X-Testrun-Ref": "ci#slow"})
	if ans.status != http.StatusOK {
		t.Fatalf("seed upload = %d: %v", ans.status, ans.body)
	}
	runID, _ := ans.body["testrunId"].(string)
	if runID == "" {
		t.Fatalf("no testrunId in %v", ans.body)
	}
	var hash, ref string
	if err := e.dbh.Read.QueryRow("SELECT hash, ref FROM attachments WHERE testrun_id = ? LIMIT 1", runID).Scan(&hash, &ref); err != nil {
		t.Fatalf("attachments row: %v", err)
	}
	if storage.IsPackRef(ref) {
		t.Fatalf("the attachment's ref %q names a pack member, want a blob key (packing is off)", ref)
	}
	// Present first: the object is in the backend and the stream answers.
	path := "/testruns/" + runID + "/report/awesome/data/attachments/" + hash
	if got := e.get(t, path); got.status != http.StatusOK {
		t.Fatalf("a present attachment answered %d, want the stream: %s", got.status, got.body)
	}

	// The outage: every attempt of the object's GET answers 503.
	e.fake.Fail = func(r *http.Request, _ int) (int, string) {
		if r.Method == http.MethodGet && strings.Contains(r.URL.Path, hash) {
			return http.StatusServiceUnavailable, ""
		}
		return 0, ""
	}
	errorLines := len(e.logs.lines(slog.LevelError, ""))
	got := e.get(t, path)
	t.Logf("the answer on the wire: status=%d headers=%v body=%q", got.status, got.header, got.body)
	if got.status != http.StatusServiceUnavailable {
		t.Errorf("status %d under a storage that answers 503 to every attempt, want 503 (the storage's verdict is the writer's read answer, never the placeholder): %s", got.status, got.body)
	}
	if got.header.Get("Retry-After") != "3" {
		t.Errorf("Retry-After = %q, want 3 (the gate's wait of 2500ms rounded up)", got.header.Get("Retry-After"))
	}
	if cc := got.header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
	if et := got.header.Get("ETag"); et != "" {
		t.Errorf("ETag = %q, want none on an error answer", et)
	}
	var env map[string]any
	_ = json.Unmarshal([]byte(got.body), &env)
	if env["error"] != "storage-slow" {
		t.Errorf("error = %v, want storage-slow", env["error"])
	}
	if want := "the object storage did not answer within its budget (server); the request was not served"; env["message"] != want {
		t.Errorf("message = %v, want the writer's own %q", env["message"], want)
	}
	// The retries ran before the verdict: the backend saw more than one GET.
	attempts := 0
	for _, line := range e.fake.Requests() {
		if strings.HasPrefix(line, "GET ") && strings.Contains(line, hash) {
			attempts++
		}
	}
	// (the present read above was one)
	if attempts < 2 {
		t.Errorf("the backend saw %d GETs of the object, want the SDK's retries before the verdict", attempts)
	}
	t.Logf("the backend saw %d GETs of the object (the present read, then the SDK's attempts ending in the verdict)", attempts)
	// Nothing flagged, no ERROR line, the next report status present.
	var missingAt int64
	if err := e.dbh.Read.QueryRow("SELECT missing_at FROM blobs WHERE hash = ?", hash).Scan(&missingAt); err != nil {
		t.Fatalf("blobs row: %v", err)
	}
	if missingAt != 0 {
		t.Errorf("blobs.missing_at = %d, want 0 (a verdict is no evidence: nothing is flagged)", missingAt)
	}
	if n := len(e.logs.lines(slog.LevelError, "")) - errorLines; n != 0 {
		t.Errorf("%d ERROR line(s) during the slow answer (a verdict is no fault)", n)
	}
	st := e.get(t, "/api/v1/projects/proj/testruns/"+runID+"/report")
	if st.status != http.StatusOK {
		t.Fatalf("report status = %d: %s", st.status, st.body)
	}
	var stBody struct {
		Data struct {
			SynthesisOK string `json:"synthesis_ok"`
		} `json:"data"`
	}
	_ = json.Unmarshal([]byte(st.body), &stBody)
	if stBody.Data.SynthesisOK != "ok" {
		t.Errorf("synthesis_ok after the slow answer = %q, want ok (the attachment is present)", stBody.Data.SynthesisOK)
	}
}

// slowAnswer is one GET's answer as the bpEnv reads it: the status, the
// headers and the raw body.
type slowAnswer struct {
	status int
	header http.Header
	body   string
}

func (e *bpEnv) get(t *testing.T, path string) slowAnswer {
	t.Helper()
	res, err := e.ts.Client().Get(e.ts.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	raw, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	return slowAnswer{status: res.StatusCode, header: res.Header, body: string(raw)}
}
