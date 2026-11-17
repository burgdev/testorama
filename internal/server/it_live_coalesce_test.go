package server_test

// it_live_coalesce_test.go — B5-06's SSE frame coalescing (fix-b5-tier3):
// a committed batch of N results emits exactly ONE live summary frame
// (`batch.ingested`), never one frame per result — on the live tail AND
// on Last-Event-ID replay. A 50k batch used to flood 50k frames against
// the 1,024-frame subscriber buffer and the 4,096-row replay window
// (overflow ⇒ drop ⇒ resume: reset); the wire now carries O(1) frames
// per batch while the outbox keeps per-result rows for direct tailers
// (triage, notify, tracker — pinned by their own suites).
import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// synthResults builds n distinct-case allure2 single-result files (the
// B5-06 shape: unique historyId per file, 6 labels, failures carry a
// message).
func synthResults(n int) map[string][]byte {
	files := map[string][]byte{}
	for i := 0; i < n; i++ {
		failing := i%9 == 4 || i%9 == 6
		details := "{}"
		if failing {
			details = fmt.Sprintf(`{"message":"AssertionError %d: expected 200"}`, i)
		}
		files[fmt.Sprintf("co-%04d-result.json", i)] = []byte(fmt.Sprintf(`{
			"uuid": "coe%08x-0000-4000-8000-%012d",
			"historyId": "hist-coalesce-%d",
			"name": "coalesce_case_%04d",
			"fullName": "com.acme.coalesce.coalesce_case_%04d",
			"status": %q,
			"statusDetails": %s,
			"stage": "finished",
			"start": %d, "stop": %d,
			"labels": [
				{"name": "suite", "value": "com.acme.coalesce"},
				{"name": "severity", "value": "critical"},
				{"name": "framework", "value": "pytest"}
			],
			"parameters": [{"name": "env", "value": "staging"}]
		}`, i, i, i, i, i,
			[]string{"passed", "failed", "broken", "skipped", "unknown"}[i%5],
			details, 1794000000000+i*13, 1794000000123+i*13))
	}
	return files
}

// TestSSEOneFramePerBatch: the red-green core of B5-06 — a batch of N
// results rides the wire as exactly ONE batch.ingested frame (carrying
// the result count), ZERO result.ingested frames, for a stable
// subscriber and for a resuming one.
func TestSSEOneFramePerBatch(t *testing.T) {
	t.Parallel()
	e := newEnv(t, liveOpts)

	// Marker batch FIRST: its batch.ingested frame id is the resume
	// cursor for the replay half.
	marker := openSSE(t, e, "", "")
	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		synthResults(2), map[string]string{"X-Testrun-Ref": "coalesce-marker"})
	mark := marker.wait(t, 5*time.Second, "batch.ingested", "")
	if mark.id == "" {
		t.Fatal("batch.ingested frame must carry an outbox id")
	}
	marker.close()

	// The batch under test: 12 results, one committed batch.
	conn := openSSE(t, e, "", "")
	defer conn.close()
	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		synthResults(12), map[string]string{"X-Testrun-Ref": "coalesce-burst"})

	var batchFrames, resultFrames int
	var sawSummary string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && batchFrames == 0 {
		for _, f := range conn.drain(150 * time.Millisecond) {
			switch f.event {
			case "batch.ingested":
				batchFrames++
				sawSummary = f.data
				if f.id == "" {
					t.Fatal("batch.ingested frame without outbox id")
				}
			case "result.ingested":
				resultFrames++
			}
		}
	}
	// Let any straggler per-result frames surface (the old behavior's
	// flood would land here immediately).
	for _, f := range conn.drain(400 * time.Millisecond) {
		switch f.event {
		case "batch.ingested":
			batchFrames++
		case "result.ingested":
			resultFrames++
		}
	}
	if resultFrames != 0 {
		t.Fatalf("a 12-result batch emitted %d result.ingested frames on the wire — want 0 (coalesced)", resultFrames)
	}
	if batchFrames != 1 {
		t.Fatalf("a 12-result batch emitted %d batch.ingested frames — want exactly 1", batchFrames)
	}
	if !strings.Contains(sawSummary, `"results":12`) {
		t.Fatalf("batch.ingested summary lacks the result count: %s", sawSummary)
	}

	// Replay coalesces identically: reconnect from BEFORE the burst.
	conn2 := openSSE(t, e, "", mark.id)
	defer conn2.close()
	var rBatch, rResult int
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && rBatch == 0 {
		for _, f := range conn2.drain(150 * time.Millisecond) {
			switch f.event {
			case "batch.ingested":
				rBatch++
			case "result.ingested":
				rResult++
			}
		}
	}
	if rResult != 0 {
		t.Fatalf("replay carried %d result.ingested frames — replay must coalesce like the tail", rResult)
	}
	if rBatch != 1 {
		t.Fatalf("replay carried %d batch.ingested frames for the 12-result batch — want exactly 1", rBatch)
	}
}
