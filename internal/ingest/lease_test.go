// Upload lease unit law (openspec add-upload-lease): the batch lane's
// stamp asymmetry (carrying batches open-or-refresh; headerless batches
// refresh only a WARM lease), the warm-lease suppression of the
// implicit batch finish, and the lease grace defaults/lockstep.
package ingest

import (
	"context"
	"testing"
	"time"
)

func TestLeaseWarmLaw(t *testing.T) {
	now := int64(1_700_000_000_000)
	grace := 15 * time.Minute
	cases := []struct {
		lease int64
		want  bool
	}{
		{0, false},                              // never leased
		{now - 1, true},                         // just refreshed
		{now - grace.Milliseconds() + 1, true},  // inside the window
		{now - grace.Milliseconds(), false},     // exactly cold
		{now - grace.Milliseconds() - 1, false}, // past it
		{now + 60_000, true},                    // clock skew: future stamp reads warm
	}
	for _, c := range cases {
		if got := LeaseWarm(c.lease, now, grace); got != c.want {
			t.Errorf("LeaseWarm(%d, grace=%s) = %v, want %v", c.lease, grace, got, c.want)
		}
	}
}

func TestLeaseGraceDefaultAndAlignment(t *testing.T) {
	if DefaultLeaseGrace != 15*time.Minute {
		t.Fatalf("DefaultLeaseGrace = %v, want 15m (finisher lockstep)", DefaultLeaseGrace)
	}
	s := newBareService(t)
	if got := s.leaseGrace(); got != DefaultLeaseGrace {
		t.Fatalf("default lease grace = %v, want %v", got, DefaultLeaseGrace)
	}
	// Alignment never overrides an explicitly pinned window.
	s2 := NewService(s.db, s.st, Options{LeaseGrace: time.Minute})
	s2.AlignLeaseGrace(time.Hour)
	if got := s2.leaseGrace(); got != time.Minute {
		t.Fatalf("pinned grace must win: %v", got)
	}
	// A defaulted service aligns with the finisher's timeout.
	s3 := NewService(s.db, s.st, Options{})
	s3.AlignLeaseGrace(30 * time.Minute)
	if got := s3.leaseGrace(); got != 30*time.Minute {
		t.Fatalf("aligned grace = %v, want 30m", got)
	}
}

func TestLeaseCarryingBatchSuppressesImplicitFinish(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()

	// A lease-carrying batch with NO live=1: the batch it would normally
	// finish implicitly stays live — its own stamp protects it.
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "acme", ExternalRef: "lease-1", Lease: true, Files: fixtureFiles(t)})
	if aerr != nil {
		t.Fatalf("lease batch: %v", aerr)
	}
	if res.Lifecycle != "live" {
		t.Fatalf("lease batch lifecycle = %s, want live (implicit finish suppressed)", res.Lifecycle)
	}

	// The headerless batch on the WARM lease also stays live.
	res, aerr = s.IngestBatch(ctx, "", BatchRequest{
		Project: "acme", ExternalRef: "lease-1", Files: fixtureFiles(t)})
	if aerr != nil {
		t.Fatalf("headerless batch: %v", aerr)
	}
	if res.Lifecycle != "live" {
		t.Fatalf("headerless batch on warm lease lifecycle = %s, want live", res.Lifecycle)
	}

	// A classic batch on a run with NO lease finishes implicitly (the
	// default lane is untouched by the handshake).
	res, aerr = s.IngestBatch(ctx, "", BatchRequest{
		Project: "acme", ExternalRef: "classic-1", Files: fixtureFiles(t)})
	if aerr != nil {
		t.Fatalf("classic batch: %v", aerr)
	}
	if res.Lifecycle != "finished" {
		t.Fatalf("classic batch lifecycle = %s, want finished (implicit)", res.Lifecycle)
	}
}

func TestColdLeaseHeaderlessBatchFinishesImplicitly(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()

	res, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "acme", ExternalRef: "cold-1", Lease: true, Files: fixtureFiles(t)})
	if aerr != nil || res.Lifecycle != "live" {
		t.Fatalf("lease batch: %v %s", aerr, res.Lifecycle)
	}
	// Age the lease past the grace (the uploader died): a headerless
	// batch must NOT resurrect the dead session — the classic implicit
	// finish owns the run.
	cold := time.Now().UnixMilli() - DefaultLeaseGrace.Milliseconds() - 1
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`), cold, res.TestRunID); err != nil {
		t.Fatalf("cold stamp: %v", err)
	}
	res2, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "acme", ExternalRef: "cold-1", Files: fixtureFiles(t)})
	if aerr != nil {
		t.Fatalf("cold headerless batch: %v", aerr)
	}
	if res2.Lifecycle != "finished" {
		t.Fatalf("cold headerless batch lifecycle = %s, want finished (implicit)", res2.Lifecycle)
	}

	// The carrying header STILL re-warms a cold lease on a live run (the
	// --resume shape: re-run after a pause longer than the grace).
	res3, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "acme", ExternalRef: "resume-1", Lease: true, Files: fixtureFiles(t)})
	if aerr != nil {
		t.Fatalf("resume open: %v", aerr)
	}
	cold2 := time.Now().UnixMilli() - DefaultLeaseGrace.Milliseconds() - 1
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`), cold2, res3.TestRunID); err != nil {
		t.Fatalf("cold stamp 2: %v", err)
	}
	res4, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "acme", ExternalRef: "resume-1", Lease: true, Files: fixtureFiles(t)})
	if aerr != nil {
		t.Fatalf("resume re-warm batch: %v", aerr)
	}
	if res4.Lifecycle != "live" {
		t.Fatalf("carrying batch on cold lease lifecycle = %s, want live (handshake re-warms)", res4.Lifecycle)
	}
}

func TestRefreshUploadLeaseRefusals(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()

	// Seed a LIVE run WITHOUT the lease (live=1 keeps it open) so the
	// begin below is the true OPEN (the event fires there).
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "acme", ExternalRef: "begin-1", Live: true, Files: fixtureFiles(t)})
	if aerr != nil {
		t.Fatalf("seed: %v", aerr)
	}

	// Begin/refresh on the live run: idempotent, stamps, reports open on
	// the FIRST call only.
	at1, opened, aerr := s.RefreshUploadLease(ctx, "", "acme", res.TestRunID)
	if aerr != nil || !opened || at1 <= 0 {
		t.Fatalf("begin: %v opened=%v at=%d", aerr, opened, at1)
	}
	at2, opened, aerr := s.RefreshUploadLease(ctx, "", "acme", res.TestRunID)
	if aerr != nil || opened || at2 < at1 {
		t.Fatalf("refresh: %v opened=%v at=%d (want >= %d)", aerr, opened, at2, at1)
	}

	// Bad grammar: 400.
	if _, _, aerr := s.RefreshUploadLease(ctx, "", "acme", "not-a-run"); aerr == nil || aerr.Status != 400 {
		t.Fatalf("bad id: %v", aerr)
	}
	// Unknown run: 404.
	if _, _, aerr := s.RefreshUploadLease(ctx, "", "acme", "run_01MMMMMMMMMMMMMMMMMMMMMMMM"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown run: %v", aerr)
	}
	// Foreign project under the same org: the same 404, never a lease.
	if _, _, aerr := s.RefreshUploadLease(ctx, "", "other", res.TestRunID); aerr == nil || aerr.Status != 404 {
		t.Fatalf("foreign project: %v", aerr)
	}
	// Not live: 409 after the explicit finish.
	if _, ferr := s.FinishTestRun(ctx, "", "acme", res.TestRunID, "", nil); ferr != nil {
		t.Fatalf("finish: %v", ferr)
	}
	if _, _, aerr := s.RefreshUploadLease(ctx, "", "acme", res.TestRunID); aerr == nil || aerr.Status != 409 || aerr.Code != "testRun-not-live" {
		t.Fatalf("finished run begin: %v", aerr)
	}
}
