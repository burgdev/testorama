package server

// writeerr_retryafter_internal_test.go — B5-04: a busy-classified 503
// (fix-b5-quick's storage-busy APIError) carries a machine Retry-After
// header, so non-CLI clients (curl, CI plugins, reporters) converge
// instead of guessing. The header is stamped at the server's ONE error
// writer — no route may forget it.

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

func TestWriteErrStampsRetryAfterOn503(t *testing.T) {
	s := &Server{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	rec := httptest.NewRecorder()
	s.writeErr(rec, &ingest.APIError{
		Status: 503, Code: "storage-busy", Message: "busy",
		RetryAfterSeconds: 2,
	})
	if got := rec.Header().Get("Retry-After"); got != "2" {
		t.Fatalf("Retry-After = %q, want \"2\" on a 503 with a retry hint", got)
	}
	// Only hinted errors carry the header — an ordinary 500 or a 503
	// without a hint stays header-free.
	rec2 := httptest.NewRecorder()
	s.writeErr(rec2, &ingest.APIError{Status: 500, Code: "internal", Message: "x"})
	if got := rec2.Header().Get("Retry-After"); got != "" {
		t.Fatalf("ordinary 500 Retry-After = %q, want none", got)
	}
}
