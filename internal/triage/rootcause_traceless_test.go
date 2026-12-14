// Review regression: trace-less (and pre-recompute) defects have no raise
// chain, so the root-cause group must stay empty for them.
package triage

import (
	"context"
	"testing"
)

func TestRootCauseGroupTracelessIsEmpty(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	mk := func(rid, cid, msg string) *Defect {
		e.seedResultFull(t, rid, cid, "failed", msg, "")
		e.consumer.initCursor(ctx)
		if err := e.consumer.pollOnce(ctx); err != nil {
			t.Fatal(err)
		}
		items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
		out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[0].ID, "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		return out.Defect
	}
	d1 := mk("r1", "c1", "payment gateway timeout")
	d2 := mk("r2", "c2", "image upload quota exceeded")
	g, err := e.svc.RootCauseGroup(ctx, "p1", d1.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("group of d1 (%s): total=%d members=%+v (d2=%s)", d1.ID, g.DefectTotal, g.Defects, d2.ID)
	if g.DefectTotal != 0 {
		t.Fatalf("unrelated trace-less defects must NOT share a root-cause group (fast merge would merge unrelated defects)")
	}
}
