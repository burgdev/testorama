package ops

// Wire-contract regressions (openspec fix-db-bloat-and-storage-view):
//
//   - Ladder's JSON keys are the storage-view contract: the usage
//     envelope embeds ops.Ladder (routes layer), the web client and the
//     TUI read snake_case. Untagged fields marshaled capitalized made
//     every reader see zero values — the owner's ladder rendered
//     "d large attachments" (Vue renders a missing key as empty text).
//   - UsageHistory must return a non-nil slice: a nil marshals as JSON
//     null and crashed the storage view on first open (no snapshots
//     exist until the quota job's first daily write — exactly the
//     mid-first-upload state the owner hit).

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// TestLadderWireContract pins the snake_case keys the embedded marshal
// (the routes layer's usageRetentionView shape) must produce.
func TestLadderWireContract(t *testing.T) {
	view := struct {
		Ladder   Ladder `json:"retention"` // embedded exactly like usageRetentionView
		Override bool   `json:"override"`
		Rules    int    `json:"rules"`
	}{Ladder: DefaultLadder(), Rules: 2}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	// retention flattens (embedded struct) with the snake_case rung keys.
	ret, ok := m["retention"].(map[string]any)
	if !ok {
		t.Fatalf("retention must flatten from the embedded Ladder: %s", raw)
	}
	for _, k := range []string{
		"attachments_large_days", "attachments_days", "raw_passed_days",
		"raw_failed_days", "result_grace_days", "testrun_days", "large_size_bytes",
	} {
		if _, ok := ret[k]; !ok {
			t.Errorf("retention.%s missing from wire payload: %s", k, raw)
		}
	}
	// And the default ladder's values ride through (the numbers render).
	if v, _ := ret["attachments_large_days"].(float64); v != 7 {
		t.Errorf("attachments_large_days = %v, want 7 (default ladder)", ret["attachments_large_days"])
	}
	if v, _ := ret["testrun_days"].(float64); v != 365 {
		t.Errorf("testrun_days = %v, want 365 (default ladder)", ret["testrun_days"])
	}
	// No capitalized Go-name keys leak (the old broken shape).
	for _, k := range []string{"AttachmentsLargeDays", "TestRunDays", "LargeSizeBytes"} {
		if _, ok := ret[k]; ok {
			t.Errorf("retention.%s leaks the Go field name — readers see zero values", k)
		}
	}
}

// TestUsageHistoryEmptyNonNil pins the crash fix: no snapshots written
// yet (fresh DB, mid-first-upload) must yield [] not null.
func TestUsageHistoryEmptyNonNil(t *testing.T) {
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "usage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	pts, err := UsageHistory(ctx, d, "", 14)
	if err != nil {
		t.Fatal(err)
	}
	if pts == nil {
		t.Fatal("UsageHistory must return a non-nil slice: JSON null crashed the storage view on first open")
	}
	if len(pts) != 0 {
		t.Fatalf("fresh DB has no snapshot points, got %d", len(pts))
	}
	raw, err := json.Marshal(struct {
		Trend []UsageTrendPoint `json:"trend"`
	}{pts})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "null") {
		t.Fatalf("empty trend must marshal as [], got %s", raw)
	}
	if want := `{"trend":[]}`; string(raw) != want {
		t.Fatalf("trend = %s, want %s", raw, want)
	}
}
