package notify

// detector_event_test.go — detector.generation.activated in the closed
// subscribable set (openspec add-js-detector-runtime task 9, Zone E): the
// FIRST org-scoped event of the set (project "" — the activation's
// re-seed obligation spans every project the tier reaches). The router
// tails it, matches it against the all-projects subscriptions naming it
// (a project-scoped subscription never matches an org-scoped event),
// carries the org stamp through to the visibility gate, and a digest
// subscription's buffered row keeps the stamp through the flush.

import (
	"context"
	"testing"
)

const detEventPayload = `{"orgId":"org_00000000000000000000000001","detectorId":"det_01JDGZ3KQ7W8X9Y0ABCDEFGHJK",` +
	`"displayId":"DET-BCDEFGHJK","type":"js:p.flaky-retry","tier":"project","slug":"flaky-retry","name":"Flaky retry",` +
	`"generationId":"dgn_01JDGZ3KQ7W8X9Y0ABCDEFGHJM","codeHashPrefix":"bbbbbbbb","activatedBy":"user:usr_1",` +
	`"reseedProjects":3,"message":"JS detector DET-BCDEFGHJK activated — 3 projects under this org re-seed"}`

func insertOrgEvent(t *testing.T, f *fixture, id, typ, org, payload string) {
	t.Helper()
	insertEvent(t, f.db, id, typ, "", "", payload)
	if _, err := f.db.Write.ExecContext(context.Background(),
		`UPDATE event_outbox SET org_id = ? WHERE id = ?`, org, id); err != nil {
		t.Fatalf("stamp org on %s: %v", id, err)
	}
}

func TestDetectorGenerationActivatedIsSubscribable(t *testing.T) {
	found := false
	for _, s := range SubscribableEvents {
		if s == "detector.generation.activated" {
			found = true
		}
	}
	if !found {
		t.Fatal("detector.generation.activated is not in the closed set — a subscription naming it is refused at write time")
	}
	sub := Subscription{Audience: "user:usr_1", EventType: "detector.generation.activated", Channel: "testorama.email",
		Recipient: "ops@example.test", Digest: DigestImmediate, QuietStart: -1, QuietEnd: -1, Predicate: `tier == "project"`}
	if err := ValidateSubscription(&sub); err != nil {
		t.Fatalf("a subscription naming the event must validate: %v", err)
	}
}

func TestDetectorGenerationActivatedRoutes(t *testing.T) {
	f := newFixture(t)
	const org = "org_00000000000000000000000001"
	f.sub("user:usr_1", "detector.generation.activated", "chan.det", DigestImmediate, `tier == "project"`)
	f.sub("user:usr_2", "*", "chan.star", DigestImmediate, "")
	f.sub("user:usr_3", "detector.generation.activated", "chan.nomatch", DigestImmediate, `tier == "org"`)
	// A PROJECT-scoped subscription never matches the org-scoped event.
	scoped := Subscription{Audience: "user:usr_4", ProjectID: "pro_1", EventType: "detector.generation.activated",
		Channel: "chan.scoped", Recipient: "ops@example.test", Digest: DigestImmediate, QuietStart: -1, QuietEnd: -1}
	if err := ValidateSubscription(&scoped); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Create(context.Background(), scoped); err != nil {
		t.Fatal(err)
	}
	// The org stamp reaches the visibility gate (nil gate here: no
	// server); assert the Event the deliverer receives carries it.
	var seenOrg string
	f.router.Visible = func(_ context.Context, _, project, testRun, orgID string) (bool, error) {
		if project == "" && testRun == "" {
			seenOrg = orgID
		}
		return true, nil
	}
	insertOrgEvent(t, f, "e-det-1", "detector.generation.activated", org, detEventPayload)
	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v", err)
	}
	if seenOrg != org {
		t.Fatalf("the visibility gate saw org %q for the org-scoped event, want %q", seenOrg, org)
	}
	if got := f.deliverer.count("chan.det"); got != 1 {
		t.Fatalf("chan.det deliveries = %d, want 1 (the predicate tier == project matches)", got)
	}
	if got := f.deliverer.count("chan.star"); got != 1 {
		t.Fatalf("chan.star deliveries = %d, want 1 (the wildcard matches)", got)
	}
	if got := f.deliverer.count("chan.nomatch"); got != 0 {
		t.Fatalf("chan.nomatch deliveries = %d, want 0 (tier == org does not match)", got)
	}
	if got := f.deliverer.count("chan.scoped"); got != 0 {
		t.Fatalf("chan.scoped deliveries = %d, want 0 (a project-scoped subscription never matches an org-scoped event)", got)
	}
	d := f.deliverer.last("chan.det")
	if d.Event.ID != "e-det-1" || d.Event.OrgID != org || d.Event.ProjectID != "" {
		t.Fatalf("delivered event = %+v, want the org-scoped row with its stamp", d.Event)
	}
	if d.Event.Payload["displayId"] != "DET-BCDEFGHJK" || d.Event.Payload["reseedProjects"] != float64(3) || d.Event.Payload["tier"] != "project" {
		t.Fatalf("the payload must carry the detector, tier and generation: %v", d.Event.Payload)
	}
}

func TestDetectorGenerationActivatedDigestKeepsOrgStamp(t *testing.T) {
	f := newFixture(t)
	// The default org: the only orgs row the bare fixture seeds (the FK
	// on event_outbox.org_id) — the stamp's survival is the point, not
	// which org.
	const org = "org_00000000000000000000000001"
	f.sub("user:usr_1", "detector.generation.activated", "chan.daily", DigestDaily, "")
	var flushOrg string
	f.router.Visible = func(_ context.Context, _, project, testRun, orgID string) (bool, error) {
		if project == "" && testRun == "" {
			flushOrg = orgID
		}
		return true, nil
	}
	insertOrgEvent(t, f, "e-det-2", "detector.generation.activated", org, detEventPayload)
	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v", err)
	}
	if got := f.deliverer.count("chan.daily"); got != 0 {
		t.Fatalf("daily deliveries before the flush = %d, want 0 (buffered)", got)
	}
	// Age the row past today so the daily flush finds it due.
	if _, err := f.db.Write.ExecContext(context.Background(),
		`UPDATE notify_digest SET created_at = 0 WHERE event_id = 'e-det-2'`); err != nil {
		t.Fatal(err)
	}
	if err := f.router.FlushDaily(context.Background()); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if got := f.deliverer.count("chan.daily"); got != 1 {
		t.Fatalf("daily deliveries after the flush = %d, want 1", got)
	}
	if flushOrg != org {
		t.Fatalf("the flushed row lost its org stamp: the gate saw %q, want %q", flushOrg, org)
	}
	if d := f.deliverer.last("chan.daily"); d.Event.ID != "e-det-2" || d.Event.OrgID != org {
		t.Fatalf("flushed event = %+v, want the stamped row", d.Event)
	}
}
