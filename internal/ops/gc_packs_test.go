package ops

// gc_packs_test.go — the packs' retention pins (openspec add-ingest-batch-
// packs, design §9 P11, P12) over the GC's harness with a counting store
// around the real fs backend: a pack survives while any row holds it and
// goes past the grace window when the last hold is released (object, then
// rows; a failed delete keeps the rows); a purged file's member row dies
// when nothing else names it, a content-deduped twin's noop row keeps it
// (M18: the holds reduced to registry rows; M19: rows deleted before the
// object; M26: the registry-row hold dropped); the listing takes orphans
// past the grace, flags an absent pack after one confirming probe, clears
// a stale flag when the object is back, costs one listing and no probe on
// a healthy run, and a dying run's prefix is swept once (M20: the probe
// removed; M21: the grace window ignored).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// opCounters counts the backend's calls by method around the fs store.
type opCounters struct {
	storage.Storage
	lists, exists, deletes int
}

func (c *opCounters) List(ctx context.Context, prefix string) ([]storage.Object, error) {
	c.lists++
	return c.Storage.List(ctx, prefix)
}

func (c *opCounters) Exists(ctx context.Context, key string) (bool, error) {
	c.exists++
	return c.Storage.Exists(ctx, key)
}

func (c *opCounters) Delete(ctx context.Context, key string) error {
	c.deletes++
	return c.Storage.Delete(ctx, key)
}

func (c *opCounters) Unwrap() storage.Storage { return c.Storage }

// failingDelete refuses the next Delete of a key once.
type failingDelete struct {
	*opCounters
	key  string
	once bool
}

func (f *failingDelete) Delete(ctx context.Context, key string) error {
	if f.once && key == f.key {
		f.once = false
		return fmt.Errorf("injected: the backend refused the delete")
	}
	return f.opCounters.Delete(ctx, key)
}

// seedPack writes a real pack for run L1 under the batch id, its object
// aged ageDays, the index rows beside it, and answers the members' refs
// by name. Aged rows: created_at ageDays ago.
func (e *gcEnv) seedPack(t *testing.T, batch string, ageDays int, files map[string][]byte) (string, map[string]string) {
	t.Helper()
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	// Deterministic member order.
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && names[j] < names[j-1]; j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	inputs := make([]storage.PackInput, 0, len(names))
	for _, n := range names {
		inputs = append(inputs, storage.PackInput{Name: n, Version: 1, Content: files[n]})
	}
	pack, members, err := storage.EncodePack(inputs, storage.PackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	key := storage.PackKey("p1", "L1", batch)
	if _, err := e.store.PutStored(context.Background(), key, bytes.NewReader(pack)); err != nil {
		t.Fatal(err)
	}
	e.touch(t, key, e.ago(ageDays))
	e.exec(`INSERT INTO upload_batches (id, project_id, testrun_id, created_at) VALUES (?, 'p1', 'L1', ?)`, batch, e.ago(ageDays))
	e.exec(`INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, created_at)
	        VALUES (?, ?, 'p1', 'L1', ?, ?, ?, ?, ?)`, batch, model.DefaultOrgID, key, hashOf(pack), len(pack), len(members), e.ago(ageDays))
	refs := map[string]string{}
	for _, m := range members {
		e.exec(`INSERT INTO raw_pack_members (pack_id, org_id, hash, frame_offset, frame_len, size, encoding)
		        VALUES (?, ?, ?, ?, ?, ?, ?)`, batch, model.DefaultOrgID, m.Hash, m.Offset, m.FrameLen, m.Size, m.Encoding)
		refs[m.Name] = storage.PackRef(key, m.Hash)
	}
	return key, refs
}

// touch sets an object's mtime (the listing's age).
func (e *gcEnv) touch(t *testing.T, key string, at int64) {
	t.Helper()
	p := filepath.Join(e.store.Root(), filepath.FromSlash(key))
	when := time.UnixMilli(at)
	if err := os.Chtimes(p, when, when); err != nil {
		t.Fatal(err)
	}
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (e *gcEnv) packFlag(key string) int64 {
	var at int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT missing_at FROM raw_packs WHERE storage_key = ?`), key).Scan(&at); err != nil {
		e.t.Fatalf("pack %s: %v", key, err)
	}
	return at
}

// TestP11HoldsRetainThePack: the holds, one at a time — a registry row,
// a live attachment, a live run artifact each keep the pack through a
// sweep past the grace window; the last hold gone, the next sweep deletes
// the object and then the rows and counts one (M18: the holds reduced to
// registry rows drops the pack while an attachment still names it; M19:
// rows deleted before the object loses them when the delete fails); a
// failed delete keeps the rows and the next sweep retries.
func TestP11HoldsRetainThePack(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.opts.Log = slog.Default()
	e.seed(seedSpec{testRunAgeDays: 20, results: []struct {
		file   string
		status string
		age    int
	}{{"a-result.json", "passed", 20}}}) // the run itself, so the ladder has a world (alive: 20d < the 365d run TTL)
	key, refs := e.seedPack(t, "0123456789abcdef0123456789abcdef", 30, map[string][]byte{
		"by-registry.json":  []byte(`{"name":"by-registry","status":"passed","start":1,"stop":2}`),
		"by-attachment.png": namedBytes("att", 64),
		"by-artifact.txt":   []byte("artifact bytes"),
	})
	org := model.DefaultOrgID
	// Hold 1: a registry row.
	e.exec(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version, content_hash, size, storage_key, status, created_at)
	        VALUES ('f_hold', ?, '0123456789abcdef0123456789abcdef', 'L1', 'p1', 'by-registry.json', 1, ?, 60, ?, 'stored', ?)`, org, hashOf([]byte(`{"name":"by-registry","status":"passed","start":1,"stop":2}`)), refs["by-registry.json"], e.ago(30))
	// Hold 2: a live attachments row.
	attHash := hashOf(namedBytes("att", 64))
	e.exec(`INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	        VALUES (?, 'a_hold', ?, 'p1', 'L1', 'r1', 'shot', 'image/png', 64, ?, ?, ?)`, e.rid(), org, attHash, refs["by-attachment.png"], e.ago(30))
	// Hold 3: a live run-artifacts row.
	artHash := hashOf([]byte("artifact bytes"))
	e.exec(`INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, size, hash, ref, source, created_at)
	        VALUES (?, 'ra_hold', ?, 'p1', 'L1', 'attachment', 'log', 14, ?, ?, 'ingested', ?)`, e.rid(), org, artHash, refs["by-artifact.txt"], e.ago(30))

	s := e.runGC()
	if s.PacksDeleted != 0 || e.count(`SELECT COUNT(*) FROM raw_packs WHERE storage_key = ?`, key) != 1 {
		t.Fatalf("a held pack was deleted (%d packs deleted): every hold must retain it (M18)", s.PacksDeleted)
	}
	if ok, _ := e.store.Exists(context.Background(), key); !ok {
		t.Fatal("the held pack's object is gone")
	}
	// Hold 1 gone: the attachment and the artifact still hold it.
	e.exec(`DELETE FROM upload_files WHERE id = 'f_hold'`)
	s = e.runGC()
	if s.PacksDeleted != 0 || e.count(`SELECT COUNT(*) FROM raw_packs WHERE storage_key = ?`, key) != 1 {
		t.Fatalf("the pack went with its registry row while a live attachment and a run artifact still name members (M18): %d", s.PacksDeleted)
	}
	// Hold 2 gone (tombstoned): the artifact still holds it.
	e.exec(`UPDATE attachments SET deleted_at = 1 WHERE id = 'a_hold'`)
	s = e.runGC()
	if s.PacksDeleted != 0 {
		t.Fatalf("the pack went while a live run artifact still names a member: %d", s.PacksDeleted)
	}
	// Hold 3 gone: the next sweep deletes it — but a failed delete keeps
	// the rows for the retry (M19: rows deleted before the object).
	e.exec(`UPDATE run_artifacts SET deleted_at = 1 WHERE id = 'ra_hold'`)
	failing := &failingDelete{opCounters: &opCounters{Storage: e.store}, key: key, once: true}
	opts := e.opts
	if sf, err := RunGC(context.Background(), e.d, failing, e.view, opts); err != nil {
		t.Fatalf("gc: %v", err)
	} else if sf.Errors == 0 || sf.PacksDeleted != 0 {
		t.Fatalf("the failed delete: errors %d packs deleted %d, want an error and nothing counted", sf.Errors, sf.PacksDeleted)
	}
	// The PACK ROW stays for the retry (M19: rows deleted before the
	// object lose it here); the member rows were released the moment the
	// last hold went (purgeRaw's law: nothing resolves an unheld member).
	if e.count(`SELECT COUNT(*) FROM raw_packs WHERE storage_key = ?`, key) != 1 {
		t.Fatal("a failed object delete took the pack's row: it must stay for the next sweep (M19)")
	}
	// The next sweep retries: object, then rows; one object counted.
	s = e.runGC()
	if s.PacksDeleted != 1 {
		t.Fatalf("%d packs deleted past the grace with the last hold gone, want 1", s.PacksDeleted)
	}
	if ok, _ := e.store.Exists(context.Background(), key); ok {
		t.Fatal("the unheld pack's object survived")
	}
	if e.count(`SELECT COUNT(*) FROM raw_packs WHERE storage_key = ?`, key) != 0 || e.count(`SELECT COUNT(*) FROM raw_pack_members WHERE pack_id = '0123456789abcdef0123456789abcdef'`) != 0 {
		t.Fatal("the rows survived their object")
	}

}

// TestP11PurgedFileReleasesItsMember: a packed file's registry rows die
// in purgeRaw without an object delete; its member's index row dies with
// them when nothing else names it, while a member a live attachments row
// names stays; a content-deduped twin's noop row keeps its anchor's member
// after the anchor's own rows die, until the twin's row dies too (M26).
func TestP11PurgedFileReleasesItsMember(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.opts.Log = slog.Default()
	e.seed(seedSpec{testRunAgeDays: 20, results: []struct {
		file   string
		status string
		age    int
	}{{"a-result.json", "passed", 20}}})
	// The pack aged WITH the run (add-access-aware-retention): a pack
	// written days after its run refreshes the run's effective access (its
	// write is its stamp, 0 = never read) — a 5-day-old pack would hold
	// the run's raw tier inside the 14-day grace and the ladder would
	// rightly not take the file. 20 days: the run's whole world is past
	// the grace, the ladder takes the file as the test pins.
	key, refs := e.seedPack(t, "1123456789abcdef0123456789abcdef", 20, map[string][]byte{
		"pruned.json": []byte(`{"name":"pruned","status":"passed","start":1,"stop":2}`),
		"kept.png":    namedBytes("kept", 64),
		"anchor.json": []byte(`{"name":"anchor","status":"failed","start":1,"stop":2}`),
	})
	org := model.DefaultOrgID
	// pruned.json: a result file whose raw the ladder takes (passed, 400d).
	prunedContent := []byte(`{"name":"pruned","status":"passed","start":1,"stop":2}`)
	e.exec(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version, content_hash, size, storage_key, status, created_at)
	        VALUES ('f_pruned', ?, '1123456789abcdef0123456789abcdef', 'L1', 'p1', 'pruned.json', 1, ?, 60, ?, 'stored', ?)`, org, hashOf(prunedContent), refs["pruned.json"], e.ago(20))
	e.exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, full_name, created_at)
	        VALUES (?, 'r_pruned', 'L1', 'p1', 'c1', 'pruned.json', 2, 'passed', 'suite.login', ?)`, e.rid(), e.ago(20))
	// kept.png: an orphan raw member a live attachments row names.
	keptHash := hashOf(namedBytes("kept", 64))
	e.exec(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version, content_hash, size, storage_key, status, created_at)
	        VALUES ('f_kept', ?, '1123456789abcdef0123456789abcdef', 'L1', 'p1', 'kept.png', 1, ?, 64, ?, 'stored', ?)`, org, keptHash, refs["kept.png"], e.ago(5))
	e.exec(`INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	        VALUES (?, 'a_kept', ?, 'p1', 'L1', 'r1', 'kept', 'image/png', 64, ?, ?, ?)`, e.rid(), org, keptHash, refs["kept.png"], e.ago(30))
	// anchor.json with a content-deduped twin: the anchor's stored row
	// and the twin's noop shadow carry the same member ref.
	anchorContent := []byte(`{"name":"anchor","status":"failed","start":1,"stop":2}`)
	e.exec(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version, content_hash, size, storage_key, status, created_at)
	        VALUES ('f_anchor', ?, '1123456789abcdef0123456789abcdef', 'L1', 'p1', 'anchor.json', 1, ?, 59, ?, 'stored', ?)`, org, hashOf(anchorContent), refs["anchor.json"], e.ago(5))
	e.exec(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version, content_hash, size, storage_key, status, detail, created_at)
	        VALUES ('f_twin', ?, '1123456789abcdef0123456789abcdef', 'L1', 'p1', 'twin/anchor.json', 1, ?, 59, ?, 'noop', 'identical content already in this testRun (deduped)', ?)`, org, hashOf(anchorContent), refs["anchor.json"], e.ago(5))

	s := e.runGC()
	// The pack survives (the kept and anchor members are held).
	if s.PacksDeleted != 0 || e.count(`SELECT COUNT(*) FROM raw_packs WHERE storage_key = ?`, key) != 1 {
		t.Fatalf("the pack went (%d): held members retain it", s.PacksDeleted)
	}
	// pruned.json's registry row died in the ladder purge, without an
	// object delete (the pack object is whole), and its member row died
	// with it: nothing resolves it any more.
	if e.count(`SELECT COUNT(*) FROM upload_files WHERE id = 'f_pruned'`) != 0 {
		t.Fatal("the pruned file's registry row survived the ladder")
	}
	if e.count(`SELECT COUNT(*) FROM raw_pack_members WHERE pack_id = '1123456789abcdef0123456789abcdef' AND hash = ?`, hashOf(prunedContent)) != 0 {
		t.Fatal("the purged file's member row survived: nothing may resolve a purged member")
	}
	if ok, _ := e.store.Exists(context.Background(), key); !ok {
		t.Fatal("the pack object was deleted with a purged member: a pack is immutable, its bytes leave with its last hold")
	}
	if e.count(`SELECT COUNT(*) FROM raw_pack_members WHERE pack_id = '1123456789abcdef0123456789abcdef' AND hash = ?`, keptHash) != 1 {
		t.Fatal("the member a live attachments row names was released")
	}
	if s.PackMembersReleased != 1 {
		t.Fatalf("%d members released, want 1 (the purged file's)", s.PackMembersReleased)
	}
	// The anchor's own row dies; the twin's noop row keeps the member.
	e.exec(`DELETE FROM upload_files WHERE id = 'f_anchor'`)
	if released, err := releaseUnheldMembers(context.Background(), e.d, "L1", false); err != nil || released != 0 {
		t.Fatalf("release with the twin's noop row holding: %d %v, want 0 (M26: the registry-row hold must count the twin's row)", released, err)
	}
	if e.count(`SELECT COUNT(*) FROM raw_pack_members WHERE pack_id = '1123456789abcdef0123456789abcdef' AND hash = ?`, hashOf(anchorContent)) != 1 {
		t.Fatal("the twin's noop row did not keep its anchor's member (M26)")
	}
	// The twin's row dies too: now nothing names the member.
	e.exec(`DELETE FROM upload_files WHERE id = 'f_twin'`)
	if released, err := releaseUnheldMembers(context.Background(), e.d, "L1", false); err != nil || released != 1 {
		t.Fatalf("release after the twin's row died: %d %v, want 1", released, err)
	}
	// The dry run writes nothing.
	e2 := newGCEnv(t, Ladder{}, nil)
	e2.opts.Log = slog.Default()
	e2.seed(seedSpec{testRunAgeDays: 20, results: []struct {
		file   string
		status string
		age    int
	}{{"a-result.json", "passed", 20}}})
	k2, _ := e2.seedPack(t, "3123456789abcdef0123456789abcdef", 30, map[string][]byte{"x.json": []byte(`{"name":"x","status":"passed","start":1,"stop":2}`)})
	e2.opts.DryRun = true
	s2 := e2.runGC()
	if s2.PacksDeleted != 1 || e2.count(`SELECT COUNT(*) FROM raw_packs WHERE storage_key = ?`, k2) != 1 {
		t.Fatalf("the dry run: %d packs deleted, %d rows left — it counts and writes nothing", s2.PacksDeleted, e2.count(`SELECT COUNT(*) FROM raw_packs`))
	}
	if ok, _ := e2.store.Exists(context.Background(), k2); !ok {
		t.Fatal("the dry run deleted the object")
	}
}

// TestP12TheListing: one listing per run with packs and no probe on a
// healthy run; an orphan object past the grace window is deleted and one
// inside it is not; an absent object is flagged after one confirming
// probe (M20: the probe removed); a flag older than the sweep is cleared
// when the object is back; (M21: the grace window ignored takes the fresh
// orphan).
func TestP12TheListing(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.opts.Log = slog.Default()
	e.seed(seedSpec{testRunAgeDays: 20, results: []struct {
		file   string
		status string
		age    int
	}{{"a-result.json", "passed", 20}}})
	key, refs := e.seedPack(t, "2123456789abcdef0123456789abcdef", 10, map[string][]byte{"held.json": []byte(`{"name":"held","status":"passed","start":1,"stop":2}`)})
	e.exec(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version, content_hash, size, storage_key, status, created_at)
	        VALUES ('f_held', ?, '2123456789abcdef0123456789abcdef', 'L1', 'p1', 'held.json', 1, ?, 59, ?, 'stored', ?)`, model.DefaultOrgID, hashOf([]byte(`{"name":"held","status":"passed","start":1,"stop":2}`)), refs["held.json"], e.ago(5))
	// Two orphans under the prefix: one past the grace, one inside it.
	oldOrphan := storage.PackKey("p1", "L1", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	freshOrphan := storage.PackKey("p1", "L1", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	for _, o := range []struct {
		key string
		age int
	}{{oldOrphan, 20}, {freshOrphan, 2}} {
		if _, err := e.store.PutStored(context.Background(), o.key, bytes.NewReader([]byte("orphan"))); err != nil {
			t.Fatal(err)
		}
		e.touch(t, o.key, e.ago(o.age))
	}
	counting := &opCounters{Storage: e.store}
	s, err := RunGC(context.Background(), e.d, counting, e.view, e.opts)
	if err != nil {
		t.Fatal(err)
	}
	if s.PackOrphansDeleted != 1 {
		t.Fatalf("%d orphans deleted, want 1 (the one past the grace; the fresh one is a write whose rows may be in flight)", s.PackOrphansDeleted)
	}
	if ok, _ := e.store.Exists(context.Background(), oldOrphan); ok {
		t.Fatal("the orphan past the grace survived")
	}
	if ok, _ := e.store.Exists(context.Background(), freshOrphan); !ok {
		t.Fatal("the orphan inside the grace was taken (M21)")
	}
	if counting.exists != 0 {
		t.Fatalf("%d probes on a healthy run, want none", counting.exists)
	}
	// One listing for the pack phase (the run's packs/ prefix) — the blob
	// sweep and the others list their own prefixes; count this one's.
	packListings := 0
	// (The counter above saw every listing; the pack phase's is the one
	// under the packs/ prefix — re-run the phase alone to read it.)
	counting2 := &opCounters{Storage: e.store}
	if err := sweepPacks(context.Background(), e.d, counting2, e.view, e.opts, s, e.opts.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	packListings = counting2.lists
	if packListings != 1 {
		t.Fatalf("%d listings for one run with packs, want 1", packListings)
	}
	if counting2.exists != 0 {
		t.Fatalf("%d probes on a healthy listing, want none", counting2.exists)
	}

	// An absent object: flagged after ONE confirming probe.
	if err := e.store.Delete(context.Background(), key); err != nil {
		t.Fatal(err)
	}
	counting3 := &opCounters{Storage: e.store}
	s3 := &GCSummary{}
	if err := sweepPacks(context.Background(), e.d, counting3, e.view, e.opts, s3, e.opts.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if s3.PacksFlagged != 1 || e.packFlag(key) == 0 {
		t.Fatalf("an absent pack: %d flagged, missing_at %d — want the flag after the probe", s3.PacksFlagged, e.packFlag(key))
	}
	if counting3.exists != 1 {
		t.Fatalf("%d probes for one absent pack, want exactly 1 (M20: the confirming probe)", counting3.exists)
	}
	// The object is back: a flag older than the sweep is cleared, no probe.
	if _, err := e.store.PutStored(context.Background(), key, bytes.NewReader([]byte("restored"))); err != nil {
		t.Fatal(err)
	}
	e.touch(t, key, e.ago(10))
	counting4 := &opCounters{Storage: e.store}
	s4 := &GCSummary{}
	e.opts.Now = func() time.Time { return time.Now().Add(401 * 24 * time.Hour) } // a later sweep
	sweepStart := e.opts.Now().UnixMilli()                                        // the flag written above is older than it
	if err := sweepPacks(context.Background(), e.d, counting4, e.view, e.opts, s4, sweepStart); err != nil {
		t.Fatal(err)
	}
	if s4.PackFlagsCleared != 1 || e.packFlag(key) != 0 {
		t.Fatalf("a returned pack: %d cleared, missing_at %d — want the stale flag cleared", s4.PackFlagsCleared, e.packFlag(key))
	}
	if counting4.exists != 0 {
		t.Fatalf("%d probes for a pack back in its listing, want none", counting4.exists)
	}
}

// TestP12DyingRunSweepsItsPrefix: when the GC hard-deletes a run's rows,
// one listing of the run's prefix finds every object left under it — its
// raw, its packs — and each is deleted; the run's pack rows go with them.
func TestP12DyingRunSweepsItsPrefix(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.opts.Log = slog.Default()
	e.seed(seedSpec{testRunAgeDays: 400, results: []struct {
		file   string
		status string
		age    int
	}{{"a-result.json", "passed", 400}}})
	key, _ := e.seedPack(t, "4123456789abcdef0123456789abcdef", 30, map[string][]byte{"held.json": []byte(`{"name":"held","status":"passed","start":1,"stop":2}`)})
	e.seedFloorFillers() // the keep-floor's two newer runs, so the 400-day run may die
	stray := "p/p1/l/L1/raw/stray-result.json"
	if _, err := e.store.Put(context.Background(), stray, bytes.NewReader([]byte("{}"))); err != nil {
		t.Fatal(err)
	}
	counting := &opCounters{Storage: e.store}
	s, err := RunGC(context.Background(), e.d, counting, e.view, e.opts)
	if err != nil {
		t.Fatal(err)
	}
	if s.TestRunsDeleted == 0 {
		t.Fatalf("the run did not die in this world (deleted %d): the pin needs a dying run", s.TestRunsDeleted)
	}
	if s.DyingRunObjectsDeleted < 2 {
		t.Fatalf("%d objects taken under the dying run's prefix, want at least the pack and the stray raw", s.DyingRunObjectsDeleted)
	}
	for _, k := range []string{key, stray} {
		if ok, _ := e.store.Exists(context.Background(), k); ok {
			t.Fatalf("%s survived the run's death", k)
		}
	}
	if e.count(`SELECT COUNT(*) FROM raw_packs WHERE testrun_id = 'L1'`) != 0 {
		t.Fatal("the dead run's pack rows survived their objects")
	}
}
