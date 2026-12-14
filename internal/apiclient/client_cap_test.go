package apiclient

// client_cap_test.go — B5-03 (the Block 5 judgment's must half): the
// CLI reported FAILURE (rc=2) for a batch that committed and was
// announced — the batch POST ack carries one per-file outcome per
// uploaded file and exceeded the fixed 4MiB client cap at ~56k files
// (block-5-evidence §2.4 Run A), which also triggered the full re-POST
// loop (the upload_files shadow-row multiplier). The cap must stay a
// bounded-read GUARANTEE (explicit error, never silent truncation) but
// become per-client, sized to the batch the client itself posted.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// bigAckServer serves one payload of n bytes for every request.
func bigAckServer(t *testing.T, n int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"padding":"` + strings.Repeat("x", n-32) + `"}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestClientResponseCapDefaultPinsTheBoundedRead: the 4MiB default
// still refuses an oversized body with the explicit cap error — the
// guarantee itself is not up for negotiation.
func TestClientResponseCapDefaultPinsTheBoundedRead(t *testing.T) {
	srv := bigAckServer(t, 5<<20) // 5 MiB > the 4 MiB default
	c := New(srv.URL, "", 10*time.Second)
	_, err := c.CallRaw(context.Background(), http.MethodGet, "/api/v1/x", "", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "client cap") {
		t.Fatalf("err = %v, want the explicit cap error (never silent truncation)", err)
	}
}

// TestClientResponseCapScaledReadsTheBigAck: a client that sized its
// cap to the batch it posted reads a >4MiB ack in full.
func TestClientResponseCapScaledReadsTheBigAck(t *testing.T) {
	srv := bigAckServer(t, 5<<20)
	c := New(srv.URL, "", 10*time.Second)
	c.SetMaxResponseBytes(6 << 20)
	data, err := c.CallRaw(context.Background(), http.MethodGet, "/api/v1/x", "", nil, nil)
	if err != nil {
		t.Fatalf("scaled cap read: %v", err)
	}
	if len(data) <= 4<<20 {
		t.Fatalf("read %d bytes, want the full >4MiB payload", len(data))
	}
}

// TestBatchAckCap: the upload lanes' sizing law — the default plus a
// per-file budget that covers one FileOutcome JSON (filename + hash +
// status ≈ 220B; 512B leaves a 2x margin for long paths).
func TestBatchAckCap(t *testing.T) {
	if got := BatchAckCap(0); got != MaxResponseBytes {
		t.Fatalf("BatchAckCap(0) = %d, want the plain default", got)
	}
	// The incident's shape: a 56,250-file batch ack (~10MiB of JSON)
	// reads through with margin.
	if got := BatchAckCap(56250); got <= 10<<20 {
		t.Fatalf("BatchAckCap(56250) = %d, want > the ~10MiB ack the incident measured", got)
	}
	// Monotone in the batch size.
	if BatchAckCap(100) >= BatchAckCap(200) {
		t.Fatal("BatchAckCap must grow with the file count")
	}
}

// TestBatchAckCapRejectsNonsense: a non-positive file count or a silly
// per-file budget can only mean a caller bug — fall back to the default
// rather than disabling the cap.
func TestBatchAckCapRejectsNonsense(t *testing.T) {
	if got := BatchAckCap(-5); got != MaxResponseBytes {
		t.Fatalf("BatchAckCap(-5) = %d, want the default", got)
	}
}
