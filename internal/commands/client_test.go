// client_test.go — unit coverage for the shared client's response-size
// cap (review finding #3): a body over the 4 MiB limit must surface as a
// clear "narrow it" error, never silently truncated bytes that fail
// downstream JSON decoding with a confusing syntax error.
package commands

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCallRawCapErrorOnOversizedBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := strings.Repeat("x", maxResponseBytes+1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	cl := newClient(srv.URL, "", 5*time.Second)
	_, err := cl.CallRaw(context.Background(), "GET", "/api/v1/projects/p/testruns", "", nil, nil)
	if err == nil {
		t.Fatal("oversized body must be an error, not truncated bytes")
	}
	if !strings.Contains(err.Error(), "client cap") || !strings.Contains(err.Error(), "--limit") {
		t.Fatalf("cap error must say what to do, got: %v", err)
	}
	var ae *apiError
	if errors.As(err, &ae) {
		t.Fatalf("cap hit is a client error, not an API error: %v", err)
	}
}

func TestCallRawUnderCapPasses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	cl := newClient(srv.URL, "", 5*time.Second)
	data, err := cl.CallRaw(context.Background(), "GET", "/x", "", nil, nil)
	if err != nil {
		t.Fatalf("normal body must pass: %v", err)
	}
	if string(data) != `{"ok":true}` {
		t.Fatalf("body = %q", data)
	}
}
