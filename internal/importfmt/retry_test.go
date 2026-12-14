package importfmt

// retry_test.go — pins the per-fetch transient-retry layer (openspec
// add-remote-import, the mid-walk throttle fix): a stub that refuses
// the first N requests for a file then serves must import clean; a 404
// must still fail fast (one hit, no retry); retries give up after the
// bounded attempts with the typed fetch error.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// throttleServer serves a temp dir over apache-style listings, but the
// FIRST refuse hits on each throttled path answer 503 (Retry-After
// when set) — the origin-throttled mid-burst refusal shape.
func throttleServer(t *testing.T, dir string, refuse int, retryAfter string) (*httptest.Server, map[string]*int64) {
	t.Helper()
	var mu sync.Mutex // guards hits: the fetch pool opens concurrent connections
	hits := map[string]*int64{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if st, err := os.Stat(p); err != nil || st.IsDir() { //nolint:gosec // G703: the test's own throttling fixture server: dir joined with filepath.Clean("/"+r.URL.Path), rooted at the slash so every .. collapses before the join (fix-lint-gosec, R-LG-4)
			if r.URL.Path == "/" || strings.HasSuffix(r.URL.Path, "/") {
				entries, _ := os.ReadDir(p)
				var b strings.Builder
				b.WriteString("<html><body><table>")
				for _, e := range entries {
					href, size := e.Name(), "-"
					if info, ierr := e.Info(); ierr == nil && !e.IsDir() {
						size = fmt.Sprintf("%d", info.Size())
					} else {
						href += "/"
					}
					fmt.Fprintf(&b, `<tr><td><a href="%s">%s</a></td><td>%s</td></tr>`, href, e.Name(), size)
				}
				b.WriteString("</table></body></html>")
				w.Header().Set("Content-Type", "text/html")
				if _, err := w.Write([]byte(b.String())); err != nil {
					t.Errorf("write the listing: %v", err)
				}
				return
			}
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		n, ok := hits[r.URL.Path]
		if !ok {
			n = new(int64)
			hits[r.URL.Path] = n
		}
		mu.Unlock()
		if atomic.AddInt64(n, 1) <= int64(refuse) {
			if retryAfter != "" {
				w.Header().Set("Retry-After", retryAfter)
			}
			http.Error(w, "throttled", http.StatusServiceUnavailable)
			return
		}
		http.ServeFile(w, r, p) //nolint:gosec // G703: the test's own throttling fixture server: the same joined p, served to the test's own client (fix-lint-gosec, R-LG-4)
	}))
	t.Cleanup(srv.Close)
	return srv, hits
}

func retryFixtureDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	genResultsDir(t, dir, 2)
	if err := os.WriteFile(filepath.Join(dir, "uid-0000-attachment.bin"), []byte("attachment-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestFetchTransientRetryRecovers: the first two hits on the attachment
// 503 (the origin throttling mid-burst), the third serves — the import
// lands clean with the attachment admitted.
func TestFetchTransientRetryRecovers(t *testing.T) {
	dir := retryFixtureDir(t)
	srv, hits := throttleServer(t, dir, 2, "")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllureResults, Options{})
	if err != nil {
		t.Fatalf("throttled-then-serving origin must import clean: %v", err)
	}
	if out.Report.Results != 2 || out.Report.Attachments != 1 {
		t.Fatalf("results=%d attachments=%d, want 2/1", out.Report.Results, out.Report.Attachments)
	}
	if n := atomic.LoadInt64(hits["/uid-0000-attachment.bin"]); n != 3 {
		t.Fatalf("attachment hits = %d, want 3 (two refused + one served)", n)
	}
}

// TestFetchRetryGivesUpBounded: an always-throttling origin fails with
// the typed fetch error after the bounded attempts (default 3) — the
// import never spins on a hostile origin.
func TestFetchRetryGivesUpBounded(t *testing.T) {
	dir := retryFixtureDir(t)
	srv, hits := throttleServer(t, dir, 1<<30, "0")
	r := NewRegistry()
	_, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllureResults, Options{})
	var fe *FetchError
	if !errors.As(err, &fe) {
		t.Fatalf("want FetchError, got %v", err)
	}
	if fe.Status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", fe.Status)
	}
	// The result files also fetch through the throttled path — each
	// file gets exactly its 3 attempts, then the walk fails.
	for _, n := range hits {
		if atomic.LoadInt64(n) != 3 {
			t.Fatalf("hits = %d, want exactly the 3 default attempts", *n)
		}
	}
}

// TestFetch404FailsFast: a definitive absence (404) never retries —
// one hit, immediate typed failure.
func TestFetch404FailsFast(t *testing.T) {
	dir := retryFixtureDir(t)
	var hits int64
	fs := http.FileServer(http.Dir(dir)) // listings + file serving
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "-result.json") {
			atomic.AddInt64(&hits, 1)
			http.NotFound(w, r)
			return
		}
		fs.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	r := NewRegistry()
	_, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllureResults, Options{})
	if err == nil {
		t.Fatal("404 result file must fail the import")
	}
	var fe *FetchError
	if !errors.As(err, &fe) || !fe.NotFound {
		t.Fatalf("want the typed not-found FetchError, got %v", err)
	}
	// The fixture's TWO result files each fetch exactly once — one hit
	// per file (the walk fails on the first), never a retry.
	if n := atomic.LoadInt64(&hits); n != 2 {
		t.Fatalf("404 hits = %d, want 2 (one per result file, never retried)", n)
	}
}

// TestTransientFetchErrClasses: exactly the transient classes retry —
// socket refusals/resets and the throttling statuses; definitive
// answers (404/403), other 5xx and generic errors stay fatal.
func TestTransientFetchErrClasses(t *testing.T) {
	refused := &FetchError{Path: "p", Err: fmt.Errorf("dial tcp 10.0.3.30:80: %w", syscall.ECONNREFUSED)}
	reset := &FetchError{Path: "p", Err: fmt.Errorf("read: %w", syscall.ECONNRESET)}
	aborted := &FetchError{Path: "p", Err: fmt.Errorf("write: %w", syscall.ECONNABORTED)}
	eof := &FetchError{Path: "p", Err: io.ErrUnexpectedEOF}
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"refused", refused, true},
		{"reset", reset, true},
		{"aborted", aborted, true},
		{"eof", eof, true},
		{"429", &FetchError{Path: "p", Status: 429}, true},
		{"502", &FetchError{Path: "p", Status: 502}, true},
		{"503", &FetchError{Path: "p", Status: 503}, true},
		{"504", &FetchError{Path: "p", Status: 504}, true},
		{"404", &FetchError{Path: "p", Status: 404, NotFound: true}, false},
		{"403", &FetchError{Path: "p", Status: 403}, false},
		{"500", &FetchError{Path: "p", Status: 500}, false},
		{"dns", &FetchError{Path: "p", Err: fmt.Errorf("no such host")}, false},
		{"nil", nil, false},
	} {
		if got := transientFetchErr(tc.err); got != tc.want {
			t.Errorf("%s: transientFetchErr = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestFetchBackoffBounds: exponential from 250ms doubling to the 5s
// cap; a declared Retry-After replaces it (capped at 30s).
func TestFetchBackoffBounds(t *testing.T) {
	if d := fetchBackoff(0, 0); d != 250*time.Millisecond {
		t.Errorf("backoff(0) = %v, want 250ms", d)
	}
	if d := fetchBackoff(1, 0); d != 500*time.Millisecond {
		t.Errorf("backoff(1) = %v, want 500ms", d)
	}
	if d := fetchBackoff(20, 0); d != fetchBackoffCap {
		t.Errorf("backoff(20) = %v, want the %v cap", d, fetchBackoffCap)
	}
	if d := fetchBackoff(0, time.Minute); d != retryAfterCap {
		t.Errorf("retry-after 1m = %v, want the %v cap", d, retryAfterCap)
	}
	if d := fetchBackoff(0, time.Second); d != time.Second {
		t.Errorf("retry-after 1s = %v, want 1s honored", d)
	}
}

// TestFetchAttemptsResolution: 0 → default 3; −1 → 1 (disabled);
// n → n.
func TestFetchAttemptsResolution(t *testing.T) {
	for tc, want := range map[int]int{0: fetchRetryDefault, -1: 1, 1: 1, 5: 5} {
		if got := fetchAttempts(tc); got != want {
			t.Errorf("fetchAttempts(%d) = %d, want %d", tc, got, want)
		}
	}
}
