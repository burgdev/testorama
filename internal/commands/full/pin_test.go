// pin_test.go — the retention pin's CLI verbs (openspec
// add-pin-to-cli-and-ui, task 4.1): `test runs pin <run>` and
// `test runs unpin <run>` against an in-process fake of the run plane
// (the login lane's fakeUserPlane shape). Pins the whole contract:
// pin then unpin with the state read back through the detail route; the
// one line (the run in the display form, the state, the consequence);
// the exit classes (a usage problem answers a UsageError — exit 2 in
// main; a refusal, an unknown run and an unresolved or ambiguous token
// answer action errors — exit 1); the display-form resolution through
// the project's resolve route (resolved, unknown, ambiguous, hidden
// never resolves); the full-id passthrough; --json verbatim; the
// detail verb's pinned word.
//
// Mutants this cell reds: M1 the verb never posts (or posts the wrong
// path) — the read-back stays false; M2 the display form is passed
// through unresolved — the resolution legs red (the 404, not the pin).
package full

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/commands"
)

// fakeRunPlane implements just the run-plane endpoints the pin verbs
// touch: the pin/unpin routes, the run detail, and the project resolve
// route. Every request is recorded; the pin state is real (a map the
// POSTs flip), so the detail route answers an honest read-back.
type fakeRunPlane struct {
	mu       sync.Mutex
	requests []string
	pinned   map[string]bool
	runs     []string // visible run ids (hidden runs leave the resolver's answers)
	denyPin  bool     // answer 403 on the pin routes (the refusal leg)
}

func newFakeRunPlane(runs ...string) *fakeRunPlane {
	f := &fakeRunPlane{pinned: map[string]bool{}, runs: runs}
	for _, r := range runs {
		f.pinned[r] = false
	}
	return f
}

func (f *fakeRunPlane) record(method, path, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, method+" "+path+" body="+body)
}

func (f *fakeRunPlane) requestsOf() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.requests...)
}

func (f *fakeRunPlane) hasRequest(fragment string) bool {
	for _, r := range f.requestsOf() {
		if strings.Contains(r, fragment) {
			return true
		}
	}
	return false
}

// runDetailDoc answers the detail envelope the CLI decodes (the fields
// the verbs and the detail render read).
func (f *fakeRunPlane) runDetailDoc(id string) string {
	f.mu.Lock()
	p := f.pinned[id]
	f.mu.Unlock()
	return fmt.Sprintf(`{"data":{"id":%q,"projectId":"acme","externalRef":"ref-%s","lifecycle":"finished","verdict":"passed","counters":{"passed":1,"failed":0,"broken":0,"skipped":0,"unknown":0,"total":1,"flaky":0},"createdAt":1000,"startedAt":1000,"finishedAt":2000,"pinned":%t}}`,
		id, id, p)
}

func (f *fakeRunPlane) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body := ""
	if r.Body != nil {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
	}
	f.record(r.Method, r.URL.Path, body)
	w.Header().Set("Content-Type", "application/json")
	path := r.URL.Path
	switch {
	case (strings.HasSuffix(path, "/pin") || strings.HasSuffix(path, "/unpin")) && r.Method == "POST":
		if f.denyPin {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"status":403,"error":"forbidden","message":"testruns:write scope required"}`))
			return
		}
		id := path[strings.LastIndex(path, "/testruns/")+len("/testruns/"):]
		id = id[:strings.LastIndex(id, "/")]
		f.mu.Lock()
		_, known := f.pinned[id]
		if known {
			f.pinned[id] = strings.HasSuffix(path, "/pin")
		}
		f.mu.Unlock()
		if !known {
			// the real route's 404: the UPDATE affected no rows
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"status":404,"error":"testrun-not-found","message":"no such test run %s"}`, id) //nolint:gosec // G705: the fake's own 404 document, the request's own path segment under %s in JSON, served to the test's own client
			return
		}
		pin := strings.HasSuffix(path, "/pin")
		fmt.Fprintf(w, `{"data":{"id":%q,"projectId":"acme","pinned":%t}}`, id, pin) //nolint:gosec // G705: the fake's own pin-route answer, ids this test seeded under %q (JSON-escaped), served to the test's own client
	case path == "/api/v1/projects/acme/resolve" && r.Method == "GET":
		tokens := strings.Split(r.URL.Query().Get("refs"), ",")
		refs := map[string]json.RawMessage{}
		for _, tok := range tokens {
			tok = strings.ToUpper(strings.TrimSpace(tok))
			if tok == "" {
				continue
			}
			suffix := tok[len(tok)-7:]
			matches := []string{}
			f.mu.Lock()
			for _, id := range f.runs {
				// the resolver's no-leak law: a hidden run never resolves
				if len(id) >= 7 && strings.HasSuffix(id, suffix) && !f.pinnedHidden(id) {
					matches = append(matches, id)
				}
			}
			f.mu.Unlock()
			count := len(matches)
			id := ""
			if count == 1 {
				id = matches[0]
			}
			refs[tok] = json.RawMessage(fmt.Sprintf(`{"id":%q,"count":%d}`, id, count))
		}
		enc, _ := json.Marshal(map[string]any{"data": map[string]any{"refs": refs}})
		_, _ = fmt.Fprint(w, string(enc))
	case strings.Contains(path, "/testruns/") && r.Method == "GET":
		id := path[strings.LastIndex(path, "/testruns/")+len("/testruns/"):]
		f.mu.Lock()
		_, known := f.pinned[id]
		f.mu.Unlock()
		if !known {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"status":404,"error":"testrun-not-found","message":"no such test run %s"}`, id) //nolint:gosec // G705: the fake's own 404 document, the request's own path segment under %s in JSON, served to the test's own client
			return
		}
		fmt.Fprint(w, f.runDetailDoc(id))
	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"status":404,"error":"not-found","message":"no such route"}`))
	}
}

// pinnedHidden marks a run hidden for the resolver leg (the no-leak law
// test: the ONLY match of a token is hidden).
func (f *fakeRunPlane) pinnedHidden(id string) bool { return strings.HasSuffix(id, "HIDDEN1") }

// runID1/runID2 share the 7-suffix "AMBIGUO" (the ambiguous leg).
const (
	runID1 = "01JABCDEFH0GHIJKLAMBIGUO"
	runID2 = "01JQRSTUVW0XYZ234AMBIGUO"
	runID3 = "01JGHJKLMN0PQRSTUUNIQQQQ"
)

// captureStdout runs fn with os.Stdout piped and returns what it wrote
// (the job lane's pattern: redirect, run, restore).
func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := fn()
	os.Stdout = old
	_ = w.Close()
	buf := &strings.Builder{}
	_, _ = io.Copy(buf, r)
	_ = r.Close()
	return buf.String(), runErr
}

// runVerb runs `test runs <words…>` with stdout captured.
func runVerb(t *testing.T, words ...string) (string, error) {
	t.Helper()
	return captureStdout(t, func() error { return TestGroup(append([]string{"runs"}, words...)) })
}

// readBack fetches the detail route's pinned state through the same
// client factory the verbs use (the honest read-back road).
func readBack(t *testing.T, ts *httptest.Server, id string) bool {
	t.Helper()
	cl := commands.NewClient(ts.URL, "", 5*time.Second)
	var doc struct {
		Data struct {
			Pinned bool `json:"pinned"`
		} `json:"data"`
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := cl.Call(ctx, "GET", "/api/v1/projects/acme/testruns/"+id, "", nil, &doc, nil); err != nil {
		t.Fatalf("read-back detail: %v", err)
	}
	return doc.Data.Pinned
}

func TestRunPinUnpinVerbs(t *testing.T) {
	fake := newFakeRunPlane(runID1, runID2, runID3)
	ts := httptest.NewServer(fake)
	defer ts.Close()
	base := []string{"-a", ts.URL, "-p", "acme"}

	// PIN: one line, the display form, the state, the consequence; the
	// POST carries the route and the optional reason; the read-back
	// answers true.
	out, err := runVerb(t, append(append([]string{"pin"}, base...), runID3, "--reason", "release run")...)
	if err != nil {
		t.Fatalf("pin: %v", err)
	}
	if want := "pinned RUN-UNIQQQQ (exempt from the retention sweep)"; !strings.Contains(out, want) {
		t.Errorf("pin line: %q does not carry %q", out, want)
	}
	if !fake.hasRequest("POST /api/v1/projects/acme/testruns/" + runID3 + "/pin") {
		t.Errorf("pin route missing: %v", fake.requestsOf())
	}
	if !fake.hasRequest(`"reason":"release run"`) {
		t.Errorf("pin body lost the reason: %v", fake.requestsOf())
	}
	if !readBack(t, ts, runID3) {
		t.Error("read-back: pinned=false after the pin (M1: the verb never posts or posts the wrong path)")
	}

	// UNPIN: the same shape, the ladder's consequence; the read-back
	// answers false.
	out, err = runVerb(t, append(append([]string{"unpin"}, base...), runID3)...)
	if err != nil {
		t.Fatalf("unpin: %v", err)
	}
	if want := "unpinned RUN-UNIQQQQ (the retention ladder resumes at the next sweep)"; !strings.Contains(out, want) {
		t.Errorf("unpin line: %q does not carry %q", out, want)
	}
	if !fake.hasRequest("POST /api/v1/projects/acme/testruns/" + runID3 + "/unpin") {
		t.Errorf("unpin route missing: %v", fake.requestsOf())
	}
	if readBack(t, ts, runID3) {
		t.Error("read-back: pinned=true after the unpin")
	}

	// --json: the API's own document, verbatim.
	out, err = runVerb(t, append(append([]string{"pin"}, base...), runID3, "-j")...)
	if err != nil {
		t.Fatalf("pin --json: %v", err)
	}
	if strings.TrimSpace(out) != `{"data":{"id":"`+runID3+`","projectId":"acme","pinned":true}}` {
		t.Errorf("pin --json not verbatim: %q", out)
	}
	_, _ = runVerb(t, append(append([]string{"unpin"}, base...), runID3)...)
}

func TestRunPinDisplayFormResolution(t *testing.T) {
	// a hidden run whose suffix matches nothing visible: the token
	// answers unresolved (the no-leak law).
	hidden := "01JHIDDENRUN00000AHIDDEN1"
	fake := newFakeRunPlane(runID1, runID2, runID3, hidden)
	ts := httptest.NewServer(fake)
	defer ts.Close()
	base := []string{"-a", ts.URL, "-p", "acme"}

	// M2's teeth: the display form resolves through the resolve route
	// BEFORE the POST (one match → the id the route takes).
	out, err := runVerb(t, append(append([]string{"pin"}, base...), "RUN-UNIQQQQ")...)
	if err != nil {
		t.Fatalf("pin by display form: %v", err)
	}
	if !strings.Contains(out, "pinned RUN-UNIQQQQ") {
		t.Errorf("display-form pin line: %q", out)
	}
	if !fake.hasRequest("GET /api/v1/projects/acme/resolve") {
		t.Errorf("the resolve route was never called: %v", fake.requestsOf())
	}
	if !fake.hasRequest("POST /api/v1/projects/acme/testruns/" + runID3 + "/pin") {
		t.Errorf("the resolved id never reached the pin route (M2: the token passed through unresolved): %v", fake.requestsOf())
	}
	if !readBack(t, ts, runID3) {
		t.Error("read-back after the display-form pin: false")
	}
	_, _ = runVerb(t, append(append([]string{"unpin"}, base...), runID3)...)

	// UNKNOWN token: fails naming the token, exit 1 class (not UsageError).
	_, err = runVerb(t, append(append([]string{"pin"}, base...), "RUN-ZZZZZZ9")...)
	if err == nil {
		t.Fatal("unknown token: no error")
	}
	if !strings.Contains(err.Error(), "RUN-ZZZZZZ9") {
		t.Errorf("unknown token error does not name the token: %v", err)
	}
	if isUsageErr(err) {
		t.Errorf("unknown token is a usage error (exit 2), want an action error (exit 1): %v", err)
	}

	// AMBIGUOUS token: fails naming the count and asking for the full id.
	_, err = runVerb(t, append(append([]string{"pin"}, base...), "RUN-AMBIGUO")...)
	if err == nil {
		t.Fatal("ambiguous token: no error")
	}
	if !strings.Contains(err.Error(), "2") || !strings.Contains(err.Error(), "AMBIGUO") {
		t.Errorf("ambiguous token error does not name the count and token: %v", err)
	}
	if isUsageErr(err) {
		t.Errorf("ambiguous token is a usage error (exit 2), want an action error (exit 1): %v", err)
	}

	// A HIDDEN-only match answers unresolved (the resolver never leaks).
	_, err = runVerb(t, append(append([]string{"pin"}, base...), "RUN-HIDDEN1")...)
	if err == nil {
		t.Fatal("hidden-only token: no error")
	}
	if !strings.Contains(err.Error(), "RUN-HIDDEN1") {
		t.Errorf("hidden-only token error does not name the token: %v", err)
	}

	// A full id passes to the route as given (the route's own 404
	// answers an unknown run — an action error, not a usage error).
	_, err = runVerb(t, append(append([]string{"pin"}, base...), "01JNOTAREALRUN0000000000X")...)
	if err == nil {
		t.Fatal("unknown full id: no error")
	}
	if !strings.Contains(err.Error(), "01JNOTAREALRUN0000000000X") {
		t.Errorf("unknown full id error does not name the run: %v", err)
	}
	if isUsageErr(err) {
		t.Errorf("unknown full id is a usage error, want an action error: %v", err)
	}
}

func TestRunPinExitClasses(t *testing.T) {
	fake := newFakeRunPlane(runID3)
	ts := httptest.NewServer(fake)
	defer ts.Close()
	base := []string{"-a", ts.URL, "-p", "acme"}

	// A usage problem (the missing positional) answers UsageError (exit
	// 2 in main's standing map).
	_, err := runVerb(t, append([]string{"pin"}, base...)...)
	if err == nil {
		t.Fatal("missing positional: no error")
	}
	if !isUsageErr(err) {
		t.Errorf("missing positional is not a usage error (exit 2): %v", err)
	}
	// An extra positional is a usage problem too.
	_, err = runVerb(t, append(append([]string{"pin"}, base...), runID3, runID1)...)
	if err == nil || !isUsageErr(err) {
		t.Errorf("extra positional is not a usage error: %v", err)
	}

	// A refusal (the server's 403) is an action error (exit 1) naming
	// the verb.
	fake.denyPin = true
	_, err = runVerb(t, append(append([]string{"pin"}, base...), runID3)...)
	if err == nil {
		t.Fatal("refused pin: no error")
	}
	if isUsageErr(err) {
		t.Errorf("refused pin is a usage error, want an action error: %v", err)
	}
	if !strings.Contains(err.Error(), "pin") {
		t.Errorf("refused pin error does not name the verb: %v", err)
	}

	// A transport failure (a dead server) is an action error (exit 1).
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()
	_, err = runVerb(t, "pin", "-a", deadURL, "-p", "acme", runID3)
	if err == nil {
		t.Fatal("dead server: no error")
	}
	if isUsageErr(err) {
		t.Errorf("transport failure is a usage error, want an action error: %v", err)
	}
}

func TestRunPinDetailWord(t *testing.T) {
	fake := newFakeRunPlane(runID3)
	ts := httptest.NewServer(fake)
	defer ts.Close()
	base := []string{"-a", ts.URL, "-p", "acme"}

	// an unpinned run's detail line carries no pinned word
	out, err := runVerb(t, append(base, runID3)...)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if strings.Contains(out, "pinned") {
		t.Errorf("unpinned detail carries the pinned word: %q", out)
	}

	// a pinned run's detail first line shows the word (the read-back road)
	_, _ = runVerb(t, append(append([]string{"pin"}, base...), runID3)...)
	out, err = runVerb(t, append(base, runID3)...)
	if err != nil {
		t.Fatalf("detail after pin: %v", err)
	}
	if !strings.Contains(out, "pinned") {
		t.Errorf("pinned detail lost the pinned word: %q", out)
	}
	_, _ = runVerb(t, append(append([]string{"unpin"}, base...), runID3)...)
}

// isUsageErr answers whether err is the UsageError class (main's exit 2).
func isUsageErr(err error) bool {
	var ue commands.UsageError
	return errors.As(err, &ue)
}

func TestRunPinHelpPage(t *testing.T) {
	out, err := captureStdout(t, func() error { return TestGroup([]string{"-h"}) })
	if err != nil {
		t.Fatalf("group help: %v", err)
	}
	// the verbs join the page: usage lines, one-liners, real examples
	// showing BOTH argument forms, the shared flag surface
	for _, want := range []string{
		"testorama test runs pin <run>",
		"testorama test runs unpin <run>",
		"keep a test run forever: exempt from the retention sweep and quota tiers",
		"stop keeping a test run forever: the retention ladder resumes at the next sweep",
		"testorama test runs pin RUN-2S4RW67 --reason 'release 1.2'",
		"testorama test runs unpin RUN-2S4RW67",
		"01JD6KPX7QVR2Y4WZN9MAB2CD3",
		"--reason",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("group help page missing %q", want)
		}
	}
	// the title names the run lifecycle action beside its reads (a write
	// verb under a reads-only title is a lie the help would tell)
	if !strings.Contains(out, "reads and run lifecycle actions over the v1 API") {
		t.Error("group title does not name the run lifecycle action beside its reads")
	}
}
