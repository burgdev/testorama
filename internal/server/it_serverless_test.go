package server_test

// it_serverless_test.go — the multi-instance state audit (openspec
// add-serverless-deploy task 5): live-run lifecycle and tus chunk state
// must be owned by STATE A SHARED SECOND INSTANCE CAN SEE (the DB, the
// shared storage/staging volume) — never by process memory. Two
// servers over one DB + storage root are the model; what holds in that
// shape holds a fortiori on the real fleet.
//
// Findings pinned here (the audit's conclusions, see the change's
// proposal for the write-up):
//   1. tus staging is FILE-backed with the binding IN the .info; boot
//      recovery re-feeds completed leftovers through the same idempotent
//      promote path — so a SECOND instance over the shared staging dir
//      recovers the first instance's died-mid-promote uploads (dedup by
//      the ledger-aware landing + ON CONFLICT DO NOTHING makes double-recovery safe).
//   2. live-run lifecycle/counters live in the DB: a run created and fed
//      through instance A reads finished through instance B the moment
//      B's finish endpoint commits — no in-memory ownership to lose.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/events"
)

// stageCompletedUpload hand-writes a COMPLETED staged upload into dir —
// exactly what a dead instance leaves behind: the .info (binding in
// MetaData, size declared) plus a data file that fills it (the durable
// offset, see recoverableUpload).
func stageCompletedUpload(t *testing.T, dir, id, filename, project, testRun string, content []byte) {
	t.Helper()
	info := map[string]any{
		"ID":   id,
		"Size": len(content),
		"MetaData": map[string]any{
			"filename":  filename,
			"trproject": project,
			"trtestrun": testRun,
		},
		"IsFinal": false,
	}
	raw, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id+".info"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id), content, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestTusCrossInstanceRecovery: instance A dies mid-promote (its staged
// completed upload stays in the SHARED staging dir); instance B boots
// over the same DB + storage root and its boot-recovery pass promotes
// the upload — attachment row landed, attachment.stored event emitted,
// staged bytes spent. The recovery law extended to the fleet: whoever
// boots next finishes the salvage, idempotently.
func TestTusCrossInstanceRecovery(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	e1 := bootTusEnv(t, dir) // instance A (its recovery pass runs now, over an empty staging)

	runID := seedResultWithAttachmentRef(t, e1, "crossinst.bin")
	content := []byte("cross-instance payload: an instance died mid-promote")

	// Instance A's death-mid-promote leftover lands in the SHARED staging
	// dir AFTER A's boot (A's own recovery already ran; its live consumer
	// only sees its OWN protocol events — nothing promotes this).
	staging := filepath.Join(e1.store.Root(), "tus-staging")
	stageCompletedUpload(t, staging, "handstage0000000000000000000000001",
		"crossinst.bin", "ci", runID, content)

	// Instance B boots over the same DB + storage: its boot-recovery pass
	// walks the shared staging and finishes the salvage.
	e2 := bootTusEnv(t, dir)

	sum := sha256.Sum256(content)
	hash := hex.EncodeToString(sum[:])
	waitFor(t, 5*time.Second, "instance B to promote the recovered upload", func() bool {
		_, _, _, ok := attachmentRow(t, e2, hash)
		return ok
	})
	// The staged bytes are spent (the fully-successful promote clears
	// them). That cleanup is DEFERRED on the one-connection pool, three
	// writes after the row the wait above read: the absence is a state to
	// wait for, never a fact to read in the same instant (openspec
	// fix-server-red-set-2, R9 — the T1 read it before the removeStaged
	// landed).
	waitFor(t, 5*time.Second, "the staged bytes to be spent", func() bool {
		_, err := os.Stat(filepath.Join(staging, "handstage0000000000000000000000001"))
		return os.IsNotExist(err)
	})
	if _, err := os.Stat(filepath.Join(staging, "handstage0000000000000000000000001")); !os.IsNotExist(err) {
		t.Errorf("staged data file still present after cross-instance recovery: %v", err)
	}
	// The event rode the shared outbox (visible on the SSE stream of ANY
	// instance): attachment.stored via tus — emitted in its own write after
	// the attachment row (tusPlane.insertAttachment), so it too is a state
	// to wait for (R9). The wait decodes exactly what the assertion reads.
	tusStoredInOutbox := func() (via string, found bool) {
		rows, err := e2.dbh.Read.Query(`SELECT event_type, payload FROM event_outbox ORDER BY id`)
		if err != nil {
			return "", false // a transient read error is a retry, never a verdict
		}
		defer rows.Close()
		for rows.Next() {
			var typ, p string
			if err := rows.Scan(&typ, &p); err != nil {
				return "", false
			}
			if typ != events.AttachmentStored {
				continue
			}
			var pl struct {
				Via string `json:"via"`
			}
			if json.Unmarshal([]byte(p), &pl) == nil && pl.Via == "tus" {
				return pl.Via, true
			}
		}
		if err := rows.Err(); err != nil {
			return "", false // a transient read error is a retry, never a verdict
		}
		return "", false
	}
	waitFor(t, 5*time.Second, "attachment.stored (via tus) in the shared outbox", func() bool {
		_, found := tusStoredInOutbox()
		return found
	})
	via, found := tusStoredInOutbox()
	if !found {
		t.Errorf("no attachment.stored (via tus) event in the shared outbox after cross-instance recovery")
	}
	_ = via

	// And the promotion is IDEMPOTENT when a THIRD boot re-sees a
	// completed leftover (crash between row commit and cleanup): re-stage
	// + re-boot leaves exactly one attachment row (ON CONFLICT DO
	// NOTHING) — the double-recovery safety the fleet relies on.
	stageCompletedUpload(t, staging, "handstage0000000000000000000000002",
		"crossinst.bin", "ci", runID, content)
	e3 := bootTusEnv(t, dir)
	waitFor(t, 5*time.Second, "instance C to re-promote (idempotent)", func() bool {
		_, _, _, ok := attachmentRow(t, e3, hash)
		return ok
	})
	n := 0
	if err := e3.dbh.Read.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM attachments WHERE hash = ?`, hash).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("attachment rows for hash after double recovery: %d, want 1 (idempotent promotes)", n)
	}
}

// TestLiveRunStateIsDBTruth: a live run created + fed through instance
// A finishes through instance B and reads finished through BOTH — the
// lifecycle (and its counters/verdict snapshot) is DB state, visible to
// every instance at commit time. Nothing about a live run lives in
// process memory except the SSE view caches (progress/activity), which
// re-derive from the DB on every pass.
func TestLiveRunStateIsDBTruth(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	e1 := bootTusEnv(t, dir) // instance A
	e2 := bootTusEnv(t, dir) // instance B — same DB, same storage

	// A creates the live run and ingests one passing result.
	status, _, body := postJSON(t, e1, "/api/v1/projects/ci/testruns",
		map[string]any{"external_ref": "dbtruth-1"})
	if status != http.StatusCreated {
		t.Fatalf("create testRun via A = %d: %v", status, body)
	}
	runID, _ := body["id"].(string)
	result := map[string]any{
		"uuid":   "dbtruth-0001-4bbb-9002-aaaaaaaaaaaa",
		"name":   "db truth probe",
		"status": "passed",
		"stage":  "finished",
		"start":  time.Now().UnixMilli() - 1000,
		"stop":   time.Now().UnixMilli(),
	}
	status, _, body = postJSON(t, e1, "/api/v1/projects/ci/testruns/"+runID+"/results", result)
	if status != http.StatusOK {
		t.Fatalf("post result via A = %d: %v", status, body)
	}

	// B finishes the run — a write B's own process had no prior in-memory
	// knowledge of (A created the run; B never saw it).
	status, _, body = postJSON(t, e2, "/api/v1/projects/ci/testruns/"+runID+"/finish", nil)
	if status != http.StatusOK {
		t.Fatalf("finish via B = %d: %v", status, body)
	}

	// Both instances read the same committed truth: finished, counters
	// landed, verdict computed.
	get := func(e *env) map[string]any {
		t.Helper()
		resp, err := e.client.Get(e.ts.URL + "/api/v1/projects/ci/testruns/" + runID)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out struct {
			Data map[string]any `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out.Data
	}
	for i, e := range []*env{e1, e2} {
		d := get(e)
		if d["lifecycle"] != "finished" {
			t.Errorf("instance %d lifecycle = %v, want finished (DB is the owner)", i+1, d["lifecycle"])
		}
		cnt, _ := d["counters"].(map[string]any)
		if cnt == nil || cnt["passed"] != float64(1) {
			t.Errorf("instance %d counters = %v, want passed=1", i+1, cnt)
		}
	}
}
