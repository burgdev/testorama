package ingest

// The flag's consumers (openspec add-ingest-batch-packs, design §9 P9):
// a live packed attachment of a FLAGGED pack is missed by the report and a
// tombstoned packed one from its tombstone; a healthy packed attachment is
// not; the memo's stamp moves with the run's flagged-pack set; the
// landed-hash probe omits a hash landed only in flagged packs; a re-sent
// hash whose live row names a flagged pack's member lands through the door
// and the live rows repoint to the landed copy, registry rows and noop
// shadows keeping the member's ref. M14 removes the report's pack probe,
// M15 reads a tombstoned packed row as present, M24 removes the
// linked-to-flagged-pack repair job, M25 the repoint.

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/storage"
)

// p9Env is a packed service with a report synthesizer over the server's
// verifying store (the Reader): the report reads a ref by its shape.
type p9Env struct {
	s     *Service
	tally *tallyStore
	synth *reports.Synthesizer
	runID string
	shot  []byte
	shotH string
}

func newP9(t *testing.T) *p9Env {
	t.Helper()
	s, tally, _ := newPackService(t, 64)
	reader := blobstore.NewReader(s.st, s.db)
	synth := reports.NewSynthesizer(s.db, reader)
	p := &p9Env{s: s, tally: tally, synth: synth, shot: pngBytes(11, 5<<10)}
	p.shotH = hashOf(p.shot)
	res := packIngest(t, s, "proj", "ci#p9", []FileInput{
		{Name: "01-result.json", Content: packResultJSON(1, 600, [][3]string{{"shot", "a.png", "image/png"}})},
		{Name: "a.png", Content: p.shot},
		{Name: "orphan.bin", Content: pngBytes(12, 300)},
	})
	p.runID = res.TestRunID
	return p
}

// attachmentMissing reads the live attachments row's Missing from a FRESH
// build (the truth of the moment, never the memo).
func (p *p9Env) attachmentMissing(t *testing.T) bool {
	t.Helper()
	snap, err := p.synth.Build(context.Background(), "proj", p.runID)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	for i := range snap.Results {
		for j := range snap.Results[i].Attachments {
			a := snap.Results[i].Attachments[j]
			if a.Hash == p.shotH && a.Name == "shot" { // the live link (the tombstoned twin below shares the hash)
				return a.Missing
			}
		}
	}
	t.Fatalf("the attachment %s (shot) is not in the snapshot", p.shotH[:12])
	return false
}

func (p *p9Env) attachmentRef(t *testing.T) string {
	t.Helper()
	var ref string
	if err := p.s.db.Read.QueryRowContext(context.Background(), p.s.db.Rebind(
		`SELECT ref FROM attachments WHERE testrun_id = ? AND hash = ? AND deleted_at IS NULL`), p.runID, p.shotH).Scan(&ref); err != nil {
		t.Fatalf("attachments row: %v", err)
	}
	return ref
}

func (p *p9Env) landed(t *testing.T, hashes ...string) map[string]bool {
	t.Helper()
	got, aerr := p.s.LandedHashes(context.Background(), model.DefaultOrgID, "proj", p.runID, hashes)
	if aerr != nil {
		t.Fatalf("LandedHashes: %d %s", aerr.Status, aerr.Message)
	}
	out := map[string]bool{}
	for _, h := range got {
		out[h] = true
	}
	return out
}

// TestP9FlaggedPackIsMissedAndRepaired: the whole arc of design §6.
func TestP9FlaggedPackIsMissedAndRepaired(t *testing.T) {
	ctx := context.Background()
	p := newP9(t)
	memberRef := p.attachmentRef(t)
	if !storage.IsPackRef(memberRef) {
		t.Fatalf("the attachment's row names %q, want a pack member", memberRef)
	}
	// Healthy: not missed, not partial; the memoized path answers the same.
	if p.attachmentMissing(t) {
		t.Fatal("a healthy packed attachment is missed")
	}
	if snap, err := p.synth.SnapshotFor(ctx, "proj", p.runID); err != nil || snap.Partial() {
		t.Fatalf("the healthy report: %v partial=%v", err, snap != nil && snap.Partial())
	}
	if !p.landed(t, p.shotH)[p.shotH] {
		t.Fatal("a landed packed hash is not answered by the probe")
	}

	// The pack vanishes behind the ledger's back; one live read flags it.
	packKey, _, _ := storage.PackRefParts(memberRef)
	if err := p.tally.Storage.Delete(ctx, packKey); err != nil {
		t.Fatal(err)
	}
	if _, err := blobstore.OpenRef(ctx, p.s.st, p.s.db, memberRef); err == nil {
		t.Fatal("a read of the vanished pack succeeded")
	}
	// The report misses the live packed attachment; the memoized path
	// rebuilt because the run's flagged-pack set moved the stamp.
	if !p.attachmentMissing(t) {
		t.Fatal("a live attachment of a flagged pack is not missed (M14)")
	}
	snap, err := p.synth.SnapshotFor(ctx, "proj", p.runID)
	if err != nil || !snap.Partial() {
		t.Fatalf("the memoized report after the flag: %v partial=%v — the stamp must move with the flagged-pack set", err, snap != nil && snap.Partial())
	}
	// The probe does not answer a hash landed only in flagged packs.
	if p.landed(t, p.shotH)[p.shotH] {
		t.Fatal("the probe answered a hash landed only in a flagged pack")
	}
	// The registry row (the orphan raw member) keeps its ref: raw anchors
	// are served or missed with their pack; nothing repoints them.
	var orphanKey string
	if err := p.s.db.Read.QueryRowContext(ctx, p.s.db.Rebind(
		`SELECT storage_key FROM upload_files WHERE testrun_id = ? AND filename = 'orphan.bin'`), p.runID).Scan(&orphanKey); err != nil {
		t.Fatal(err)
	}
	if !storage.IsPackRef(orphanKey) {
		t.Fatalf("the orphan's registry row names %q, want its member's ref", orphanKey)
	}

	// A tombstoned packed attachment is missed from its tombstone (M15):
	// its bytes cannot be reclaimed alone.
	if _, err := p.s.db.Write.ExecContext(ctx, p.s.db.Rebind(
		`UPDATE attachments SET deleted_at = 1 WHERE testrun_id = ? AND hash = ? AND name = 'ghost'`), p.runID, p.shotH); err != nil {
		t.Fatal(err)
	}
	// Seed a second, tombstoned link of the same bytes on the result and
	// check the report reads it as missed while a BLOB-shaped tombstone
	// with its row standing is not.
	if _, err := p.s.db.Write.ExecContext(ctx, p.s.db.Rebind(`
		INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at, deleted_at)
		SELECT 999001, 'att_ghost', org_id, project_id, testrun_id, result_id, 'ghost', mime, size, hash, ref, stored_at, 1
		FROM attachments WHERE testrun_id = ? AND hash = ? AND deleted_at IS NULL`), p.runID, p.shotH); err != nil {
		t.Fatal(err)
	}
	snap, err = p.synth.Build(ctx, "proj", p.runID)
	if err != nil {
		t.Fatal(err)
	}
	var ghostFound bool
	for i := range snap.Results {
		for j := range snap.Results[i].Attachments {
			a := snap.Results[i].Attachments[j]
			if a.Name == "ghost" {
				ghostFound = true
				if !a.Missing {
					t.Fatal("a tombstoned packed attachment is not missed from its tombstone (M15)")
				}
			}
		}
	}
	if !ghostFound {
		t.Fatal("the ghost link is not in the snapshot")
	}

	// THE REPAIR: the client re-sends the attachment alone (the resume
	// shape). The linked noop marks the hash (its live row names a flagged
	// pack's member), the pass adds a repair job, the door writes the blob
	// (the row is 'pack', so not registered), and the landing repoints the
	// live attachments row to the landed copy — the registry row and the
	// noop shadows keep the member's ref (M24: the repair job removed;
	// M25: the repoint removed).
	writes := p.tally.count("put")
	packIngest(t, p.s, "proj", "ci#p9", []FileInput{{Name: "a.png", Content: p.shot}})
	if got := p.tally.count("put") - writes; got != 1 {
		t.Fatalf("the re-sent attachment wrote %d blob(s), want exactly 1 (the repair through the door) (M24)", got)
	}
	if ref := p.attachmentRef(t); ref != blobKey(model.DefaultOrgID, p.shotH) {
		t.Fatalf("after the landing the live row names %q, want the landed copy %q (M25)", ref, blobKey(model.DefaultOrgID, p.shotH))
	}
	if err := p.s.db.Read.QueryRowContext(ctx, p.s.db.Rebind(
		`SELECT storage_key FROM upload_files WHERE testrun_id = ? AND filename = 'orphan.bin'`), p.runID).Scan(&orphanKey); err != nil {
		t.Fatal(err)
	}
	if !storage.IsPackRef(orphanKey) {
		t.Fatalf("a registry row was repointed (%q): registry rows and noop shadows keep the member's ref", orphanKey)
	}
	var storedAs string
	if err := p.s.db.Read.QueryRowContext(ctx, p.s.db.Rebind(
		`SELECT stored_as FROM blobs WHERE org_id = ? AND hash = ?`), model.DefaultOrgID, p.shotH).Scan(&storedAs); err != nil {
		t.Fatal(err)
	}
	if storedAs != "blob" {
		t.Fatalf("the ledger row is %q after the landing, want blob", storedAs)
	}
	// The next synthesis reports the live row present; the probe answers
	// the hash again (its live row names the landed copy).
	if p.attachmentMissing(t) {
		t.Fatal("after the repair the live attachment is still missed")
	}
	if !p.landed(t, p.shotH)[p.shotH] {
		t.Fatal("after the repair the probe does not answer the hash")
	}
	// The pack is still flagged: a registry row on it reads as a miss
	// (raw anchors are missed with their pack), the blob serves.
	if _, err := blobstore.OpenRef(ctx, p.s.st, p.s.db, orphanKey); err == nil {
		t.Fatal("a member of the flagged pack was served")
	}
	if got := readRef(t, p.s, blobKey(model.DefaultOrgID, p.shotH)); string(got) != string(p.shot) {
		t.Fatal("the landed blob does not serve the bytes")
	}
}
