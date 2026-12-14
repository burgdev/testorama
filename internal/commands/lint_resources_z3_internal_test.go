package commands

// lint_resources_z3_internal_test.go: the pins of the lint debt's
// resource class on this package (openspec fix-lint-resources, task 2,
// Z3): the upload flag errors' wrapped causes reach the caller through
// the UsageError box (M-R3, the chain rule on upload.go's eight %w
// conversions), and the tus lane's response bodies are closed on the
// success and the error path of an upload (M-R4, tus.go:359 and :376).

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestUploadUsageErrorUnwrapsCause pins the chain rule on upload.go's eight
// %w conversions: a flag error's cause reaches the caller through the
// UsageError box, where before the conversion the chain ended at the box
// (%v formatted the cause and dropped it). Two of the eight chains, the
// ones a test can reach before any client setting loads: :156, the
// malformed TESTORAMA_IMPORT_JOB_TIMEOUT (time.ParseDuration's error, an
// unexported type, so the reach is read with errors.Unwrap); :211, the
// --global-stdout capture os.Open cannot read (globalArtifactInputs wraps
// the *fs.PathError once, the exported type errors.As reaches). The
// caller's comparison (main.go's errors.As on the box, the form the five
// test assertions take) holds on both; the message is byte-identical, %w
// formatting as %v. The third row pins the review's ruling on :233 (the
// fix round of the review): units.ParseBytes answers 0 and nil for "0",
// so a non-positive --batch-bytes is a range refusal with its own
// message, never a %w of a nil cause (which formatted as %!w(<nil>)).
func TestUploadUsageErrorUnwrapsCause(t *testing.T) {
	t.Run("the env timeout's cause is reachable through the box", func(t *testing.T) {
		t.Setenv("TESTORAMA_IMPORT_JOB_TIMEOUT", "not-a-duration")
		_, want := time.ParseDuration("not-a-duration")
		err := Upload(nil)
		if err == nil {
			t.Fatal("Upload returned nil for a malformed TESTORAMA_IMPORT_JOB_TIMEOUT, want a UsageError")
		}
		var ue UsageError
		if !errors.As(err, &ue) {
			t.Fatalf("errors.As(err, &UsageError) = false for %v (%T), want the box", err, err)
		}
		cause := errors.Unwrap(errors.Unwrap(err))
		if cause == nil {
			t.Fatalf("the cause is unreachable for %q: the chain ends at the box", err)
		}
		if cause.Error() != want.Error() {
			t.Fatalf("reached cause %q, want time.ParseDuration's %q", cause, want)
		}
		if got, wantMsg := err.Error(), "upload: TESTORAMA_IMPORT_JOB_TIMEOUT: "+want.Error(); got != wantMsg {
			t.Fatalf("err = %q, want the byte-identical message %q", got, wantMsg)
		}
	})
	t.Run("the missing capture's typed cause is reached with errors.As", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "no-such-capture.log")
		err := Upload([]string{"--testrun-ref", "ci#1", "--global-stdout", missing})
		if err == nil {
			t.Fatal("Upload returned nil for a --global-stdout no process can read, want a UsageError")
		}
		var ue UsageError
		if !errors.As(err, &ue) {
			t.Fatalf("errors.As(err, &UsageError) = false for %v (%T), want the box", err, err)
		}
		var pe *fs.PathError
		if !errors.As(err, &pe) {
			t.Fatalf("errors.As(err, &*fs.PathError) = false for %q: the cause must be reachable through the box", err)
		}
		if pe.Op != "open" || pe.Path != missing || !errors.Is(pe.Err, fs.ErrNotExist) {
			t.Fatalf("reached *fs.PathError = %v, want os.Open's refusal of %s", pe, missing)
		}
		if got, wantMsg := err.Error(), "upload: --global-stdout: "+pe.Error(); got != wantMsg {
			t.Fatalf("err = %q, want the box's text around the cause %q", got, wantMsg)
		}
	})
	t.Run("a zero --batch-bytes is the range check's own message, never a nil cause under %w", func(t *testing.T) {
		err := Upload([]string{"--api-url", "http://x.test", "--project", "p1", "--testrun-ref", "ci#1", "--results-dir", t.TempDir(), "--batch-bytes", "0"})
		if err == nil {
			t.Fatal("Upload returned nil for --batch-bytes 0, want a UsageError")
		}
		var ue UsageError
		if !errors.As(err, &ue) {
			t.Fatalf("errors.As(err, &UsageError) = false for %v (%T), want the box", err, err)
		}
		if strings.Contains(err.Error(), "%!") {
			t.Fatalf("err = %q: a %%-verb formatted a nil cause (units.ParseBytes answers 0, nil for \"0\"), want the range check's own message", err)
		}
		if got, wantMsg := err.Error(), "upload: --batch-bytes: must be > 0 (want e.g. 64mb)"; got != wantMsg {
			t.Fatalf("err = %q, want the range check's own message %q", got, wantMsg)
		}
	})
}

// --- the recording transport (M-R4's named seam) ------------------------------

// closeRecorder is the http.Client transport that records Close: every
// response body the lane receives is wrapped and its Close recorded, so
// a test can assert that none stays open after the upload returns.
type closeRecorder struct {
	base   http.RoundTripper
	mu     sync.Mutex
	bodies []*recordedBody
}

// recordedBody is one response body handed out by closeRecorder.
type recordedBody struct {
	io.ReadCloser
	mu     sync.Mutex
	closed bool
}

func (b *recordedBody) Close() error {
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()
	return b.ReadCloser.Close()
}

func (b *recordedBody) isClosed() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closed
}

func (r *closeRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := r.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	body := &recordedBody{ReadCloser: resp.Body}
	r.mu.Lock()
	r.bodies = append(r.bodies, body)
	r.mu.Unlock()
	resp.Body = body
	return resp, nil
}

// counts returns the bodies handed out and how many of them stay open.
func (r *closeRecorder) counts() (handed, open int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, b := range r.bodies {
		handed++
		if !b.isClosed() {
			open++
		}
	}
	return handed, open
}

// newFakeTusServer is the smallest tus endpoint uploadFile walks: OPTIONS
// advertises creation, POST creates (or answers createStatus on every
// call when that is not 201), HEAD reports the upload as already
// complete at size bytes, so the success path needs no PATCH.
func newFakeTusServer(t *testing.T, createStatus int, size int64) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Tus-Resumable", "1.0.0")
		switch r.Method {
		case http.MethodOptions:
			w.Header().Set("Tus-Extension", "creation,termination")
			w.WriteHeader(http.StatusNoContent)
		case http.MethodPost:
			if createStatus != http.StatusCreated {
				http.Error(w, "create refused", createStatus)
				return
			}
			w.Header().Set("Location", "/api/v1/projects/p1/testruns/r1/attachments/upload/f1")
			w.WriteHeader(http.StatusCreated)
		case http.MethodHead:
			w.Header().Set("Upload-Offset", strconv.FormatInt(size, 10))
			w.Header().Set("Upload-Length", strconv.FormatInt(size, 10))
			w.WriteHeader(http.StatusOK)
		default:
			http.Error(w, "unexpected method", http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestTusUploadFileClosesResponseBodies pins M-R4: on the success path
// (create, then sync reporting the upload complete) and on the error
// path (create refused with a 5xx until the retry budget is spent) every
// response body the lane's client receives is closed by the time
// uploadFile returns. The seam is the lane's transport, through
// tusLane.tr; the recorder sits under DebugTransport, where the lane's
// http.Client (and through it tusgo's client) does its requests.
//
// It stays green if the two product closes are removed (tusgo closes the
// real body and hands back an io.NopCloser: client.go:452 to 459 of
// v0.3.0 reads the body to its end under its own defer and swaps in the
// NopCloser before the response reaches tus.go): it pins the contract
// that makes them a no-op, and goes red if tusgo ever stops closing. The
// closes stay as the convention's form on a returned *http.Response,
// keeping tus.go suppression-free (the review's ruling, M-R4).
func TestTusUploadFileClosesResponseBodies(t *testing.T) {
	root := t.TempDir()
	const body = `{"name":"a","status":"passed"}`
	if err := os.WriteFile(filepath.Join(root, "a-result.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name         string
		createStatus int
		wantErr      string // "" = success
	}{
		{"create then sync: the success path", http.StatusCreated, ""},
		{"create refused with a 5xx: the error path", http.StatusInternalServerError, "tus: create a-result.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := newFakeTusServer(t, tc.createStatus, int64(len(body)))
			rec := &closeRecorder{base: http.DefaultTransport}
			lane := &tusLane{base: srv.URL, project: "p1", testRunID: "r1", retries: 1, tr: rec}
			err := lane.uploadFile(context.Background(), root, "a-result.json", "")
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("uploadFile = %v, want nil", err)
			case tc.wantErr != "" && (err == nil || !strings.HasPrefix(err.Error(), tc.wantErr)):
				t.Fatalf("uploadFile = %v, want an error starting with %q", err, tc.wantErr)
			}
			handed, open := rec.counts()
			if handed == 0 {
				t.Fatal("the lane made no request through the recording transport: the seam is void")
			}
			if open != 0 {
				t.Fatalf("%d of %d response bodies left open after the upload returned", open, handed)
			}
		})
	}
}
