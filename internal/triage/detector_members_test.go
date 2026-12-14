package triage

// detector_members_test.go — the members-pass role law regression
// (the equivalence oracle's finding, add-detector-interface task 3):
// the X7 enrichment feeds the bulk-confirm members pass, and a
// SUGGEST-role shape (the message identity) must never route it — a
// retry attempt whose anchor shapes are foreign (a longer raise chain)
// and whose case-scoped keys belong to its own case would otherwise be
// pointed at whichever defect last confirmed within the MESSAGE
// family; the resolve gate rightly refuses the wrong target and the
// attempt never reaches its own defect.

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// membersFile builds one allure2 file; name controls the sort position.
func membersFile(name, history, status, message, trace string) ingest.FileInput {
	uuid := ids.New()
	return ingest.FileInput{
		Name: name + "-result.json",
		Content: []byte(fmt.Sprintf(`{
  "uuid": %q,
  "historyId": "hist-%s",
  "testCaseId": "tc-%s",
  "name": %q,
  "fullName": "Members.%s",
  "status": %q,
  "stage": "finished",
  "statusDetails": {"message": %q, "trace": %q},
  "start": 1767139202000,
  "stop": 1767139203400,
  "labels": [{"name": "suite", "value": "Members"}],
  "parameters": [], "steps": [], "attachments": []
}`, uuid, history, history, name, name, status, message, trace)),
	}
}

// TestMembersPassSuggestRoleNeverRoutes: one shape family shares a
// message with sibling shapes; the family's case arrives as a retry
// pair whose SECOND attempt carries a longer raise chain (its bottom
// and case_bottom hashes go foreign). The bulk confirm's members pass
// must attach BOTH attempts to the family defect — the message shape
// must not reroute the second attempt at a message sibling.
func TestMembersPassSuggestRoleNeverRoutes(t *testing.T) {
	e := newStampEnv(t)
	ctx := context.Background()

	msg := "expected receipt status PAID, got CARD_DECLINED"
	trace := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)\n    at Net.dial (net.ts:1)"

	files := []ingest.FileInput{}
	for i := 0; i < 3; i++ { // the family: plain failures of the shape
		files = append(files, membersFile(fmt.Sprintf("a-plain-%02d", i), fmt.Sprintf("h-plain-%02d", i), "failed", msg, trace))
	}
	for i := 0; i < 6; i++ { // message-sharing siblings (distinct tops)
		tr := fmt.Sprintf("AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at Sib%02d.first (s.ts:%d)\n    at Common.one (c.ts:1)\n    at Common.two (c.ts:2)", i, i+1)
		files = append(files, membersFile(fmt.Sprintf("b-sib-%02d", i), fmt.Sprintf("h-sib-%02d", i), "failed", msg, tr))
	}
	if _, aerr := e.ing.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "p1", ExternalRef: "members#1", Live: true, Files: files,
	}); aerr != nil {
		t.Fatalf("upload family: %v", aerr)
	}
	// the retry pair arrives as its own (late) chunk, files sorting last
	if _, aerr := e.ing.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "p1", ExternalRef: "members#1", Live: true, Files: []ingest.FileInput{
			membersFile("z-retry-1", "h-retry", "failed", msg, trace),
			// the second attempt: the SAME top window, a LONGER raise
			// chain — bottom/case_bottom go foreign, case_top belongs to
			// the pair's own case: only top and the MESSAGE remain family
			membersFile("z-retry-2", "h-retry", "failed", msg, trace+"\n    at Extra.tail (e.ts:9)"),
		},
	}); aerr != nil {
		t.Fatalf("upload pair: %v", aerr)
	}
	e.poll(t)

	// bulk-confirm every open fingerprint suggestion in the oracle's
	// canonical order ((fp_type, fingerprint) — deterministic across
	// servers whatever the suggestion ids are)
	items, _, err := e.tri.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 500, 0)
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].FpType+items[i].Fingerprint < items[j].FpType+items[j].Fingerprint
	})
	ids2 := make([]string, 0, len(items))
	for _, sg := range items {
		ids2 = append(ids2, sg.ID)
	}
	if _, _, _, err := e.tri.BulkSuggestions(ctx, "human", "p1", "confirm", "", "", ids2, DismissOptions{}); err != nil {
		t.Fatal(err)
	}
	// the members pass is async: drive it to convergence like the oracle
	for i := 0; i < 400; i++ {
		var n int
		if err := e.d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM defect_occurrences`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		var open int
		if err := e.d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM triage_suggestions WHERE state='open'`).Scan(&open); err != nil {
			t.Fatal(err)
		}
		if n >= len(files)+2 && open == 0 {
			break
		}
		time.Sleep(20 * time.Millisecond) // the async lane may start late under load
		if i == 399 {
			t.Fatalf("members pass did not converge: occ=%d open=%d", n, open)
		}
	}

	// BOTH pair members belong to the family defect (the plain shape's
	// defect — the pair's top hash is the family's)
	var fam string
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(defect_id,'') FROM test_results WHERE filename = 'a-plain-00-result.json'`).Scan(&fam); err != nil || fam == "" {
		t.Fatalf("the family's plain failure must be attached: %q (%v)", fam, err)
	}
	for _, fn := range []string{"z-retry-1-result.json", "z-retry-2-result.json"} {
		var got string
		if err := e.d.Read.QueryRowContext(ctx,
			`SELECT COALESCE(defect_id,'') FROM test_results WHERE filename = ?`, fn).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != fam {
			t.Fatalf("%s attached to %q, want the family defect %s (the message shape must not reroute the members pass)", fn, got, fam)
		}
	}
}
