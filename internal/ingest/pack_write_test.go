package ingest

// The writer's pins (openspec add-ingest-batch-packs, design §9): P3 THE MEASURE
// (the fixture of 2,000 results, 400 small attachments and 4 large ones lands 53
// objects with 53 writes; every file reads back by its row; a pack's bytes are
// deterministic; a twin adds no member) with M4 and M5; P4 the ceiling's
// boundary (a file AT it is its own object, one below is a member; 0 stores
// every file as its own object and reads earlier packs) with M6; P5 the all-noop
// batch (no pack, no row) and the failed write (nothing commits; the pack is
// deleted when it can: a landed pack and a transaction that fails for good, or a
// landed pack and a failed above-ceiling sibling's PUT — on an open run and on a
// closed one's rejected batch) with M7 and M8; P6 the attachments (a small one a
// member with no blob object and a 'pack' ledger row, a large one a blob, a late
// one linked without a second copy, a parse failure one member and no quarantine
// object) with M9; P7 the noop-anchor invariant over pack refs with M11. The
// reader's own pin (P8) lives in internal/blobstore beside the seam.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// tallyStore counts every backend method by name; it carries the stored
// capability itself so the pack's byte-exact write and ranged reads are
// counted (storage.AsStored would otherwise walk past it to the backend).
type tallyStore struct {
	storage.Storage
	mu sync.Mutex
	n  map[string]int
}

func newTallyStore(inner storage.Storage) *tallyStore {
	return &tallyStore{Storage: inner, n: map[string]int{}}
}

func (t *tallyStore) hit(op string) {
	t.mu.Lock()
	t.n[op]++
	t.mu.Unlock()
}

func (t *tallyStore) count(op string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.n[op]
}

func (t *tallyStore) Unwrap() storage.Storage { return t.Storage }

func (t *tallyStore) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	t.hit("put")
	return t.Storage.Put(ctx, key, r)
}

func (t *tallyStore) PutStored(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	t.hit("put_stored")
	return storage.StoredOr(t.Storage).PutStored(ctx, key, r)
}

func (t *tallyStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	t.hit("get")
	return t.Storage.Get(ctx, key)
}

func (t *tallyStore) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	t.hit("get_range")
	return storage.StoredOr(t.Storage).GetRange(ctx, key, offset, length)
}

func (t *tallyStore) Exists(ctx context.Context, key string) (bool, error) {
	t.hit("exists")
	return t.Storage.Exists(ctx, key)
}

func (t *tallyStore) Delete(ctx context.Context, key string) error {
	t.hit("delete")
	return t.Storage.Delete(ctx, key)
}

func (t *tallyStore) List(ctx context.Context, prefix string) ([]storage.Object, error) {
	t.hit("list")
	return t.Storage.List(ctx, prefix)
}

var _ storage.Stored = (*tallyStore)(nil)

// newPackService is newBareService with the pack ceiling ON (ceilingKB KiB;
// 0 = packing off): a real SQLite + fs service behind a counting store.
func newPackService(t *testing.T, ceilingKB int) (*Service, *tallyStore, *storage.FS) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	fs, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	tally := newTallyStore(fs)
	return NewService(d, tally, Options{AutoCreateProjects: true, PackCeiling: int64(ceilingKB) << 10}), tally, fs
}

// objectCount walks the fs root: every object but the staging plane's.
func objectCount(t *testing.T, fs *storage.FS) int {
	t.Helper()
	n := 0
	err := filepath.WalkDir(fs.Root(), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == filepath.Join(fs.Root(), "tmp") {
				return filepath.SkipDir
			}
			return nil
		}
		n++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func packIngest(t *testing.T, s *Service, project, ref string, files []FileInput) *BatchResult {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{Project: project, ExternalRef: ref, Files: files})
	if aerr != nil {
		t.Fatalf("IngestBatch (%d files): %d %s (%s)", len(files), aerr.Status, aerr.Message, aerr.Code)
	}
	return res
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// readRef opens a stored address by its shape through the seam.
func readRef(t *testing.T, s *Service, ref string) []byte {
	t.Helper()
	rc, err := blobstore.OpenRef(context.Background(), s.st, s.db, ref)
	if err != nil {
		t.Fatalf("open %q: %v", ref, err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read %q: %v", ref, err)
	}
	return b
}

// allureResult builds one distinct allure2 result of about size bytes,
// declaring the attachments (name, source, type).
func packResultJSON(i int, size int, atts [][3]string) []byte {
	steps := []map[string]any{}
	for len(steps) < 8 {
		steps = append(steps, map[string]any{"name": fmt.Sprintf("step %d of result %d — the fixture's padding, distinct per result so no two files share bytes", len(steps), i), "status": "passed"})
	}
	doc := map[string]any{
		"uuid":       fmt.Sprintf("9a0f6c3e-1111-4aaa-9001-%012d", i),
		"historyId":  fmt.Sprintf("hist-%d", i),
		"testCaseId": fmt.Sprintf("tc-%d", i),
		"name":       fmt.Sprintf("result %d", i),
		"fullName":   fmt.Sprintf("FixtureTests.result%d", i),
		"status":     "passed",
		"stage":      "finished",
		"start":      1767139200000 + int64(i)*10,
		"stop":       1767139201500 + int64(i)*10,
		"labels":     []map[string]string{{"name": "suite", "value": "Fixture"}, {"name": "severity", "value": "critical"}},
		"parameters": []map[string]string{{"name": "env", "value": "staging"}, {"name": "index", "value": fmt.Sprint(i)}},
		"steps":      steps,
	}
	if len(atts) > 0 {
		list := []map[string]string{}
		for _, a := range atts {
			list = append(list, map[string]string{"name": a[0], "source": a[1], "type": a[2]})
		}
		doc["attachments"] = list
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	// Pad with whitespace inside the document to reach about size bytes
	// (distinct per result already; the padding keeps the file's shape).
	if len(b) < size {
		pad := size - len(b)
		b = append(b[:len(b)-2], []byte(strings.Repeat(" ", pad))...)
		b = append(b, '}', '\n')
	}
	return b
}

// pngBytes makes a distinct PNG-headed payload of n bytes (the skip-list
// stores it raw: the realistic small attachment).
func pngBytes(i, n int) []byte {
	b := make([]byte, n)
	copy(b, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'})
	copy(b[8:], []byte(fmt.Sprintf("attachment-%d|", i)))
	for j := 24; j < n; j++ {
		b[j] = byte((i*7 + j%13) & 0xff)
	}
	return b
}

// fixtureFile is one file of the measure's fixture with its bytes, so every
// file can be read back by its row afterwards.
type fixtureFile struct {
	name  string
	bytes []byte
	kind  string // "result", "small", "large"
}

// measureFixture builds design §9's fixture: 2,000 result files of about
// 2 KB, 400 attachments of 8 KB referenced by a result of their own batch,
// 4 attachments of 200 KB — each attachment right after the result that
// declares it — chunked 50 files at a time.
func measureFixture() (batches [][]FileInput, files []fixtureFile) {
	var flat []fixtureFile
	for i := 1; i <= 2000; i++ {
		var atts [][3]string
		if i <= 400 {
			atts = append(atts, [3]string{"screenshot", fmt.Sprintf("att-%d.png", i), "image/png"})
		}
		if i <= 4 {
			atts = append(atts, [3]string{"archive", fmt.Sprintf("big-%d.zip", i), "application/zip"})
		}
		name := fmt.Sprintf("%04d-result.json", i)
		flat = append(flat, fixtureFile{name: name, bytes: packResultJSON(i, 2048, atts), kind: "result"})
		if i <= 400 {
			n := fmt.Sprintf("att-%d.png", i)
			flat = append(flat, fixtureFile{name: n, bytes: pngBytes(i, 8<<10), kind: "small"})
		}
		if i <= 4 {
			n := fmt.Sprintf("big-%d.zip", i)
			b := pngBytes(i, 200<<10) // distinct, incompressible enough: its own object either way
			copy(b, []byte{'P', 'K', 0x03, 0x04})
			flat = append(flat, fixtureFile{name: n, bytes: b, kind: "large"})
		}
	}
	for start := 0; start < len(flat); start += 50 {
		end := start + 50
		if end > len(flat) {
			end = len(flat)
		}
		var batch []FileInput
		for _, f := range flat[start:end] {
			batch = append(batch, FileInput{Name: f.name, Content: f.bytes})
		}
		batches = append(batches, batch)
	}
	return batches, flat
}

// TestP3TheMeasure: THE MEASURE (design §9, the client's P0). The fixture
// lands 49 packs and 4 blob objects — 53, where the earlier layout held one
// object per file (2,404) — with 53 writes: one per pack, one per large
// attachment; no object or write scales with the number of files (M4: a
// per-file put restored). Every file reads back byte-identical by its row;
// a pack's bytes are deterministic for its member list; a twin of a staged
// member adds no member (M5: the per-hash dedupe removed).
func TestP3TheMeasure(t *testing.T) {
	s, tally, fs := newPackService(t, 64)
	ctx := context.Background()
	batches, flat := measureFixture()
	if len(batches) != 49 {
		t.Fatalf("the fixture chunked into %d batches, want 49", len(batches))
	}
	var first *BatchResult
	for i, b := range batches {
		res := packIngest(t, s, "proj", "ci#measure", b)
		if first == nil {
			first = res
		} else if res.TestRunID != first.TestRunID {
			t.Fatalf("batch %d landed on another run", i)
		}
	}
	// 49 packs + 4 blobs.
	if got := objectCount(t, fs); got != 53 {
		t.Fatalf("storage holds %d objects, want 53 (49 packs + 4 blobs; the earlier layout held 2,404) (M4)", got)
	}
	var packs int
	if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM raw_packs`).Scan(&packs); err != nil {
		t.Fatal(err)
	}
	if packs != 49 {
		t.Fatalf("%d pack rows, want one per batch (49)", packs)
	}
	var members int
	if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM raw_pack_members`).Scan(&members); err != nil {
		t.Fatal(err)
	}
	if members != 2400 {
		t.Fatalf("%d member rows, want 2,400 (every file but the 4 large ones)", members)
	}
	writes := tally.count("put_stored") + tally.count("put")
	if writes != 53 {
		t.Fatalf("%d writes (put_stored %d + put %d), want 53", writes, tally.count("put_stored"), tally.count("put"))
	}
	if tally.count("put") != 4 || tally.count("put_stored") != 49 {
		t.Fatalf("put %d / put_stored %d, want 4 large blobs / 49 packs", tally.count("put"), tally.count("put_stored"))
	}
	// No HEAD on any write path.
	if tally.count("exists") != 0 {
		t.Fatalf("%d HEADs, want none", tally.count("exists"))
	}
	// Every file reads back byte-identical by its row: the result files by
	// their registry rows, every attachment by its attachments row.
	byName := map[string]fixtureFile{}
	for _, f := range flat {
		byName[f.name] = f
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`SELECT filename, storage_key FROM upload_files WHERE status != 'noop'`))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var name, key string
		if err := rows.Scan(&name, &key); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(readRef(t, s, key), byName[name].bytes) {
			t.Fatalf("registry row %s does not read back byte-identical", name)
		}
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if n != 2000 {
		t.Fatalf("%d registry rows read back, want 2,000 (the result files; attachments skip the registry)", n)
	}
	attRows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`SELECT hash, ref FROM attachments`))
	if err != nil {
		t.Fatal(err)
	}
	defer attRows.Close()
	atts := 0
	byHash := map[string]fixtureFile{}
	for _, f := range flat {
		if f.kind != "result" {
			byHash[hashOf(f.bytes)] = f
		}
	}
	for attRows.Next() {
		var h, ref string
		if err := attRows.Scan(&h, &ref); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(readRef(t, s, ref), byHash[h].bytes) {
			t.Fatalf("attachment %s does not read back byte-identical by its row", h[:12])
		}
		atts++
	}
	if err := attRows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := attRows.Err(); err != nil {
		t.Fatal(err)
	}
	if atts != 404 {
		t.Fatalf("%d attachment rows read back, want 404 (400 small + 4 large)", atts)
	}
	// Every small attachment's row names a member; every large one a blob.
	var smallPacked, largeBlob int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT SUM(CASE WHEN a.size < 65536 AND `+storageIsPackRefSQL("a.ref")+` THEN 1 ELSE 0 END),
		       SUM(CASE WHEN a.size >= 65536 AND `+storageIsBlobRefSQL("a.ref")+` THEN 1 ELSE 0 END)
		FROM attachments a`)).Scan(&smallPacked, &largeBlob); err != nil {
		t.Fatal(err)
	}
	if smallPacked != 400 || largeBlob != 4 {
		t.Fatalf("small packed %d / large blob %d, want 400 / 4", smallPacked, largeBlob)
	}
	// A pack's bytes are deterministic: re-encoding the members a walk of
	// the object recovers gives byte for byte the same pack.
	prow, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`SELECT id, storage_key, sha256 FROM raw_packs ORDER BY created_at, id LIMIT 3`))
	if err != nil {
		t.Fatal(err)
	}
	defer prow.Close()
	type pr struct{ id, key, sum string }
	var sample []pr
	for prow.Next() {
		var p pr
		if err := prow.Scan(&p.id, &p.key, &p.sum); err != nil {
			t.Fatal(err)
		}
		sample = append(sample, p)
	}
	if err := prow.Err(); err != nil {
		t.Fatal(err)
	}
	if err := prow.Err(); err != nil {
		t.Fatal(err)
	}
	for _, p := range sample {
		var inputs []storage.PackInput
		err := storage.WalkPack(readRef(t, s, p.key), func(m storage.PackMember, content []byte) error {
			inputs = append(inputs, storage.PackInput{Name: m.Name, Version: m.Version, Content: content})
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", p.key, err)
		}
		again, _, err := storage.EncodePack(inputs, storage.PackOptionsOf(s.st))
		if err != nil {
			t.Fatal(err)
		}
		if hashOf(again) != p.sum {
			t.Fatalf("pack %s re-encoded to another sha256: the bytes are not deterministic for their member list", p.key)
		}
	}

	// A twin adds no member. The shape that reaches the writer twice with
	// one hash: a same-batch referenced attachment (it never joins the
	// landed set — the attachments plane is its record) AND an
	// unreferenced raw file of the same bytes (it stages fresh through the
	// raw arm). ONE frame serves both: the orphan's registry row carries
	// the same member's ref (M5: the per-hash dedupe removed makes a
	// second frame of one hash, and the member insert refuses it).
	s2, _, _ := newPackService(t, 64)
	shot := pngBytes(7, 300)
	packIngest(t, s2, "proj", "ci#twin", []FileInput{
		{Name: "01-result.json", Content: packResultJSON(1, 600, [][3]string{{"shot", "a.png", "image/png"}})},
		{Name: "a.png", Content: shot},
		{Name: "copy-of-a.bin", Content: shot},
	})
	var members2 int
	if err := s2.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM raw_pack_members`).Scan(&members2); err != nil {
		t.Fatal(err)
	}
	if members2 != 2 {
		t.Fatalf("the batch carries %d members, want 2 (the result and ONE frame for the attachment's hash: M5)", members2)
	}
	var aRef, copyRef string
	if err := s2.db.Read.QueryRowContext(ctx, s2.db.Rebind(`SELECT ref FROM attachments WHERE hash = ?`), hashOf(shot)).Scan(&aRef); err != nil {
		t.Fatal(err)
	}
	if err := s2.db.Read.QueryRowContext(ctx, s2.db.Rebind(`SELECT storage_key FROM upload_files WHERE filename = 'copy-of-a.bin'`)).Scan(&copyRef); err != nil {
		t.Fatal(err)
	}
	if aRef != copyRef || !storage.IsPackRef(aRef) {
		t.Fatalf("the attachment names %q and its raw twin %q: one member must serve both", aRef, copyRef)
	}
	if !bytes.Equal(readRef(t, s2, aRef), shot) || !bytes.Equal(readRef(t, s2, copyRef), shot) {
		t.Fatal("the shared member does not read back for both rows")
	}
}

// storageIsPackRefSQL is the SQL spelling of the pack-ref shape (the
// strict grammar lives in Go; a test's aggregate reads the shape loosely).
func storageIsPackRefSQL(col string) string {
	return col + " LIKE 'p/%/packs/%'"
}

func storageIsBlobRefSQL(col string) string {
	return col + " LIKE '%/blobs/%'"
}

// TestP4CeilingBoundary: a file AT the ceiling keeps its own object under
// the raw key law, one byte below is a member (M6: the comparison off by
// one); a bare Options{} (ceiling 0) stores every file as its own object,
// and earlier packs still read under 0.
func TestP4CeilingBoundary(t *testing.T) {
	ctx := context.Background()
	s, tally, fs := newPackService(t, 4) // a 4 KiB ceiling keeps the fixture small; the result JSON (~1.1 KB) stays a member
	at := pngBytes(1, 4096)
	below := pngBytes(2, 4095)
	packIngest(t, s, "proj", "ci#b", []FileInput{
		{Name: "01-result.json", Content: packResultJSON(1, 600, nil)},
		{Name: "orphan-at.bin", Content: at},
		{Name: "orphan-below.bin", Content: below},
	})
	var atKey, belowKey string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT storage_key FROM upload_files WHERE filename = 'orphan-at.bin'`)).Scan(&atKey); err != nil {
		t.Fatal(err)
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT storage_key FROM upload_files WHERE filename = 'orphan-below.bin'`)).Scan(&belowKey); err != nil {
		t.Fatal(err)
	}
	if storage.IsPackRef(atKey) || !strings.HasPrefix(atKey, "p/proj/l/") || !strings.Contains(atKey, "/raw/orphan-at.bin") {
		t.Fatalf("a file AT the ceiling has key %q, want its own object under the raw key law (M6)", atKey)
	}
	if !storage.IsPackRef(belowKey) {
		t.Fatalf("a file one below the ceiling has key %q, want a member's ref", belowKey)
	}
	if !bytes.Equal(readRef(t, s, atKey), at) || !bytes.Equal(readRef(t, s, belowKey), below) {
		t.Fatal("the boundary pair does not read back byte-identical")
	}
	// Objects: the pack (the result and the below-ceiling file) and the
	// at-ceiling file's own object.
	if got := objectCount(t, fs); got != 2 {
		t.Fatalf("%d objects, want 2 (the pack and the at-ceiling file)", got)
	}
	if tally.count("put") != 1 || tally.count("put_stored") != 1 {
		t.Fatalf("put %d / put_stored %d, want 1 / 1", tally.count("put"), tally.count("put_stored"))
	}

	// The ceiling turned off after a packed batch (a runtime change): new
	// files keep their own objects under the earlier key laws, and the
	// earlier pack still reads — the reader dispatches on the REF, never on
	// any ceiling.
	s.opt.PackCeiling = 0
	late := pngBytes(5, 512)
	packIngest(t, s, "proj", "ci#b", []FileInput{
		{Name: "02-result.json", Content: packResultJSON(2, 600, nil)},
		{Name: "orphan-late.bin", Content: late},
	})
	var lateKey string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT storage_key FROM upload_files WHERE filename = 'orphan-late.bin'`)).Scan(&lateKey); err != nil {
		t.Fatal(err)
	}
	if storage.IsPackRef(lateKey) || !strings.Contains(lateKey, "/raw/orphan-late.bin") {
		t.Fatalf("with the ceiling off the file has key %q, want its own object under the raw key law", lateKey)
	}
	if !bytes.Equal(readRef(t, s, lateKey), late) {
		t.Fatal("the ceiling-off file does not read back")
	}
	if !bytes.Equal(readRef(t, s, belowKey), below) {
		t.Fatal("the earlier pack's member no longer reads with the ceiling off")
	}
	if got := objectCount(t, fs); got != 4 {
		t.Fatalf("%d objects, want 4 (the pack, the at-ceiling file, the late result's own object, the late orphan)", got)
	}
}

// TestP5NoopBatchWritesNoPack: a batch re-sent whole and all-noop writes no
// pack object and no pack row (M7: the empty-pack guard removed); a retry
// after a failed pack write lands the batch once (M8: the compensation
// delete removed leaves the first attempt's object behind).
func TestP5NoopBatchWritesNoPack(t *testing.T) {
	ctx := context.Background()
	s, tally, fs := newPackService(t, 64)
	files := []FileInput{
		{Name: "01-result.json", Content: packResultJSON(1, 600, nil)},
		{Name: "orphan.bin", Content: pngBytes(3, 400)},
	}
	packIngest(t, s, "proj", "ci#n", files)
	before, writes := objectCount(t, fs), tally.count("put_stored")
	// Re-sent whole: every file a noop against its registry row.
	res := packIngest(t, s, "proj", "ci#n", files)
	for i := range res.Files {
		if res.Files[i].Status != OutcomeNoop {
			t.Fatalf("re-sent file %s = %s, want noop", res.Files[i].Filename, res.Files[i].Status)
		}
	}
	if got := objectCount(t, fs); got != before {
		t.Fatalf("the all-noop batch moved the object count %d → %d (M7)", before, got)
	}
	if got := tally.count("put_stored"); got != writes {
		t.Fatalf("the all-noop batch wrote %d pack(s) (M7)", got-writes)
	}
	var packs int
	if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM raw_packs`).Scan(&packs); err != nil {
		t.Fatal(err)
	}
	var batches int
	if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM upload_batches`).Scan(&batches); err != nil {
		t.Fatal(err)
	}
	if packs != 1 || batches != 2 {
		t.Fatalf("%d pack rows for %d batches, want 1 for 2 (the noop batch writes no pack row)", packs, batches)
	}
}

// failingStore fails the pack's byte-exact write once, then heals; or
// lands the pack and cancels the batch's context right after (a failure
// for good AFTER the PUT); or refuses every above-ceiling file's Put while
// the pack's PutStored lands (a sibling's failure beside a landed pack).
//
// packLanded pins the ORDER of the last case: inside writePack the pack's
// PUT and a sibling's PUT run on the prepare pool and race — a sibling
// that fails before the frames stand skips the pack (the pass has already
// failed) — so a failing raw Put WAITS for the landed pack (bounded: a
// pool that could not spare it fails the cell at its own clause, never a
// hang) and "the pack landed, then the sibling failed" is the one order
// the cell runs: the path the code review's D1 names.
type failingStore struct {
	*tallyStore
	failNextPutStored bool
	failRawPut        bool
	packLanded        chan struct{}
	packLandedOnce    sync.Once
	cancelAfterPut    context.CancelFunc
}

func (f *failingStore) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	if f.failRawPut {
		if f.packLanded != nil {
			select {
			case <-f.packLanded:
			case <-time.After(10 * time.Second):
			}
		}
		f.hit("put_failed")
		return storage.Object{}, errors.New("storage: the backend refused the raw object (injected)")
	}
	return f.tallyStore.Put(ctx, key, r)
}

func (f *failingStore) PutStored(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	if f.failNextPutStored {
		f.failNextPutStored = false
		f.hit("put_stored_failed")
		return storage.Object{}, errors.New("storage: the backend refused the pack (injected)")
	}
	obj, err := f.tallyStore.PutStored(ctx, key, r)
	if err == nil {
		if f.packLanded != nil {
			f.packLandedOnce.Do(func() { close(f.packLanded) })
		}
		if f.cancelAfterPut != nil {
			f.cancelAfterPut() // the request dies between the PUT and the commit
			f.cancelAfterPut = nil
		}
	}
	return obj, err
}

// TestP5FailedPackWriteCommitsNothing: a pack write that fails (a backend
// error) commits nothing — no batch, registry, index or attachments row —
// and no object is visible; the client's retry lands the batch once. A
// write that lands and a transaction that then fails for good (a cancelled
// context before the commit) deletes the pack before the batch answers
// (M8: the compensation delete removed) and commits nothing either.
func TestP5FailedPackWriteCommitsNothing(t *testing.T) {
	ctx := context.Background()
	s, tally, fs := newPackService(t, 64)
	failing := &failingStore{tallyStore: tally}
	s.st = failing
	s.door = blobstore.NewDoor(failing, s.db) // the door follows the store (as AttachMetrics makes it)
	files := []FileInput{
		{Name: "01-result.json", Content: packResultJSON(1, 600, [][3]string{{"shot", "a.png", "image/png"}})},
		{Name: "a.png", Content: pngBytes(1, 300)},
	}
	failing.failNextPutStored = true
	if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "proj", ExternalRef: "ci#f", Files: files}); aerr == nil {
		t.Fatal("a failed pack write must fail the batch")
	}
	for table, want := range map[string]int{"upload_batches": 0, "upload_files": 0, "raw_packs": 0, "raw_pack_members": 0, "attachments": 0, "test_results": 0} {
		var n int
		if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Fatalf("after the failed write %s holds %d rows, want %d: the batch's transaction must roll back whole", table, n, want)
		}
	}
	if got := objectCount(t, fs); got != 0 {
		t.Fatalf("%d objects are visible after the failed write, want none", got)
	}
	// The compensation is owed to a LANDED pack alone: the write that
	// never landed is deleted by nothing (no request, no WARN).
	if got := tally.count("delete"); got != 0 {
		t.Fatalf("%d deletes after a pack write that never landed, want none", got)
	}
	// The retry lands the batch once.
	packIngest(t, s, "proj", "ci#f", files)
	if got := objectCount(t, fs); got != 1 {
		t.Fatalf("%d objects after the retry, want 1 (the pack)", got)
	}
	var results int
	if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM test_results`).Scan(&results); err != nil {
		t.Fatal(err)
	}
	if results != 1 {
		t.Fatalf("%d result rows after the retry, want 1 (landed once)", results)
	}

	// A landed PUT and a transaction that fails for good: the pack is
	// deleted before the batch answers (M8), nothing commits.
	s2, tally2, fs2 := newPackService(t, 64)
	cctx, cancel := context.WithCancel(ctx)
	failing2 := &failingStore{tallyStore: tally2, cancelAfterPut: cancel}
	s2.st = failing2
	s2.door = blobstore.NewDoor(failing2, s2.db)
	if _, aerr := s2.IngestBatch(cctx, model.DefaultOrgID, BatchRequest{Project: "proj", ExternalRef: "ci#g", Files: files}); aerr == nil {
		t.Fatal("a batch cancelled before its commit must fail")
	}
	for table, want := range map[string]int{"upload_batches": 0, "raw_packs": 0, "upload_files": 0} {
		var n int
		if err := s2.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Fatalf("after the cancelled commit %s holds %d rows, want %d", table, n, want)
		}
	}
	if got := objectCount(t, fs2); got != 0 {
		t.Fatalf("%d objects survive the cancelled commit, want none (M8: the compensation delete)", got)
	}
	if tally2.count("delete") != 1 {
		t.Fatalf("%d compensation deletes, want 1", tally2.count("delete"))
	}
}

// TestP5SiblingPutFailureAfterALandedPackDeletesThePack: the pack's PUT
// lands and an above-ceiling sibling's PUT fails (the code review's D1:
// the compensation missed this path). The batch fails for good, nothing
// commits, and the landed pack is deleted before the batch answers — no
// object survives with no row naming it (the orphan the sweep would
// otherwise take only past the grace window), exactly one delete.
func TestP5SiblingPutFailureAfterALandedPackDeletesThePack(t *testing.T) {
	ctx := context.Background()
	s, tally, fs := newPackService(t, 64)
	failing := &failingStore{tallyStore: tally, failRawPut: true, packLanded: make(chan struct{})}
	s.st = failing
	s.door = blobstore.NewDoor(failing, s.db)
	files := []FileInput{
		{Name: "01-result.json", Content: packResultJSON(1, 600, nil)},
		{Name: "big.bin", Content: pngBytes(7, 70<<10)}, // above the 64 KiB ceiling: its own object
	}
	if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "proj", ExternalRef: "ci#sibling", Files: files}); aerr == nil {
		t.Fatal("a failed above-ceiling PUT must fail the batch")
	}
	if got := tally.count("put_stored"); got != 1 {
		t.Fatalf("%d pack writes landed, want 1 (the path under test: a landed pack)", got)
	}
	if got := tally.count("put_failed"); got != 1 {
		t.Fatalf("%d above-ceiling puts refused, want 1 (the sibling)", got)
	}
	for table, want := range map[string]int{"upload_batches": 0, "upload_files": 0, "raw_packs": 0, "raw_pack_members": 0, "test_results": 0} {
		var n int
		if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Fatalf("after the sibling's failed PUT %s holds %d rows, want %d: the batch's transaction must roll back whole", table, n, want)
		}
	}
	if got := objectCount(t, fs); got != 0 {
		t.Fatalf("%d object(s) survive the failed batch with no row naming them: the pack landed and the compensation must delete it", got)
	}
	if got := tally.count("delete"); got != 1 {
		t.Fatalf("%d compensation deletes, want exactly 1 (the landed pack)", got)
	}
}

// TestP5ClosedRunSiblingPutFailureDeletesThePack: the same path on a CLOSED
// run's rejected batch (quarantineBatch writes one pack before its rows):
// the pack lands, an above-ceiling sibling's PUT fails — the batch is
// refused (409) with nothing of it committed, and the landed pack is
// deleted: the run's own earlier pack is the only object left.
func TestP5ClosedRunSiblingPutFailureDeletesThePack(t *testing.T) {
	ctx := context.Background()
	s, tally, fs := newPackService(t, 64)
	res := packIngest(t, s, "proj", "ci#closed", []FileInput{{Name: "01-result.json", Content: packResultJSON(1, 600, nil)}})
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`UPDATE testruns SET lifecycle = 'closed' WHERE id = ?`), res.TestRunID); err != nil {
		t.Fatal(err)
	}
	objects := objectCount(t, fs)
	failing := &failingStore{tallyStore: tally, failRawPut: true, packLanded: make(chan struct{})}
	s.st = failing
	s.door = blobstore.NewDoor(failing, s.db)
	files := []FileInput{
		{Name: "02-result.json", Content: packResultJSON(2, 600, nil)},
		{Name: "big.bin", Content: pngBytes(7, 70<<10)}, // above the 64 KiB ceiling: its own object
	}
	_, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "proj", TestRunID: res.TestRunID, ExternalRef: "ci#closed", Files: files})
	if aerr == nil || aerr.Status != 409 {
		t.Fatalf("a batch against a closed run = %v, want 409", aerr)
	}
	if got := tally.count("put_stored"); got != 2 {
		t.Fatalf("%d pack writes landed, want 2 (the run's own, then the rejected batch's: the path under test)", got)
	}
	for table, want := range map[string]int{"upload_batches": 1, "raw_packs": 1} {
		var n int
		if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Fatalf("after the rejected batch %s holds %d rows, want %d (the first batch's alone)", table, n, want)
		}
	}
	if got := objectCount(t, fs); got != objects {
		t.Fatalf("%d objects after the rejected batch, want %d (the run's own pack alone: the rejected batch's landed pack must be deleted)", got, objects)
	}
	if got := tally.count("delete"); got != 1 {
		t.Fatalf("%d compensation deletes, want exactly 1 (the rejected batch's pack)", got)
	}
}

// TestP6AttachmentsPacked: a small attachment referenced by its result in
// the same batch is a member of the batch's pack — no blob object exists
// for its hash, the attachments row names the member, the ledger row
// carries 'pack' (M9: a small attachment sent through the door); a large
// one is a blob object through the door with a 'blob' row; a late
// attachment (its result in an earlier batch) links without a second
// copy; a parse failure is one member and no object under any quarantine
// prefix.
func TestP6AttachmentsPacked(t *testing.T) {
	ctx := context.Background()
	s, tally, fs := newPackService(t, 64)
	small := pngBytes(1, 8<<10)
	large := pngBytes(2, 200<<10)
	bad := []byte("{not json at all")
	packIngest(t, s, "proj", "ci#a", []FileInput{
		{Name: "01-result.json", Content: packResultJSON(1, 600, [][3]string{{"shot", "a.png", "image/png"}, {"big", "b.zip", "application/zip"}})},
		{Name: "a.png", Content: small},
		{Name: "b.zip", Content: large},
		{Name: "bad-result.json", Content: bad},
	})
	// The small one: a member, no blob object, a 'pack' ledger row.
	var ref, storedAs string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT ref FROM attachments WHERE hash = ?`), hashOf(small)).Scan(&ref); err != nil {
		t.Fatal(err)
	}
	if !storage.IsPackRef(ref) {
		t.Fatalf("the small attachment's row names %q, want a pack member's ref", ref)
	}
	if _, err := s.st.Get(ctx, blobKey(model.DefaultOrgID, hashOf(small))); err == nil {
		t.Fatal("a blob object exists for the small attachment (M9: it must be a member, never a blob object)")
	}
	if !bytes.Equal(readRef(t, s, ref), small) {
		t.Fatal("the small attachment does not read back by its row")
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT stored_as FROM blobs WHERE org_id = ? AND hash = ?`), model.DefaultOrgID, hashOf(small)).Scan(&storedAs); err != nil {
		t.Fatal(err)
	}
	if storedAs != "pack" {
		t.Fatalf("the small attachment's ledger row is %q, want 'pack' (M10 is the ledger's own pin; this is the writer's clause)", storedAs)
	}
	var n int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT COUNT(*) FROM upload_files WHERE filename = 'a.png'`), model.DefaultOrgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("the referenced small attachment has %d registry rows, want 0", n)
	}
	// The large one: a blob through the door, a 'blob' row.
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT ref FROM attachments WHERE hash = ?`), hashOf(large)).Scan(&ref); err != nil {
		t.Fatal(err)
	}
	if !IsBlobKey(ref) || ref != blobKey(model.DefaultOrgID, hashOf(large)) {
		t.Fatalf("the large attachment's row names %q, want the blob key", ref)
	}
	if !bytes.Equal(readRef(t, s, ref), large) {
		t.Fatal("the large attachment does not read back by its row")
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT stored_as FROM blobs WHERE org_id = ? AND hash = ?`), model.DefaultOrgID, hashOf(large)).Scan(&storedAs); err != nil {
		t.Fatal(err)
	}
	if storedAs != "blob" {
		t.Fatalf("the large attachment's ledger row is %q, want 'blob'", storedAs)
	}
	// The parse failure: one member (its registry row names it) and no
	// object under a quarantine prefix.
	var badKey string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT storage_key FROM upload_files WHERE filename = 'bad-result.json' AND status = 'quarantined'`)).Scan(&badKey); err != nil {
		t.Fatal(err)
	}
	if !storage.IsPackRef(badKey) || !bytes.Equal(readRef(t, s, badKey), bad) {
		t.Fatalf("the parse failure's registry row names %q: want the member's ref, reading back the bytes", badKey)
	}
	objs, err := s.st.List(ctx, "p/proj/l/")
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range objs {
		if strings.Contains(o.Key, "/quarantine/") {
			t.Fatalf("an object under the quarantine prefix was written: %s", o.Key)
		}
	}
	// Objects: ONE pack (the result, the small attachment, the parse
	// failure) and ONE blob (the large attachment).
	if got := objectCount(t, fs); got != 2 {
		t.Fatalf("%d objects, want 2 (the pack and the large blob)", got)
	}
	// The quarantine event's key names the member (a servable ref), and
	// one event stands for the one parse failure.
	var payload string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT payload FROM event_outbox WHERE event_type = 'ingest.quarantine' ORDER BY created_at, id LIMIT 1`)).Scan(&payload); err != nil {
		t.Fatalf("the quarantine event: %v", err)
	}
	var ev struct {
		QuarantineKey string `json:"quarantineKey"`
		Filename      string `json:"filename"`
	}
	if err := json.Unmarshal([]byte(payload), &ev); err != nil {
		t.Fatalf("the quarantine event's payload %s: %v", payload, err)
	}
	if ev.QuarantineKey != badKey || ev.Filename != "bad-result.json" {
		t.Fatalf("the quarantine event names %q for %q, want the member's ref %q", ev.QuarantineKey, ev.Filename, badKey)
	}

	// A late attachment: its result landed in an earlier batch; the file
	// arrives alone below the ceiling — a raw member with its registry
	// row — and the link names the SAME member, no blob object, no second
	// copy. Objects move by exactly one pack.
	lateBytes := pngBytes(9, 4<<10)
	beforeObjects := objectCount(t, fs)
	packIngest(t, s, "proj", "ci#a", []FileInput{
		{Name: "02-result.json", Content: packResultJSON(2, 600, [][3]string{{"late", "late.png", "image/png"}})},
	})
	packIngest(t, s, "proj", "ci#a", []FileInput{{Name: "late.png", Content: lateBytes}})
	if got := objectCount(t, fs); got != beforeObjects+2 {
		t.Fatalf("%d objects after the late link, want %d (one pack per batch; no blob for the late attachment)", got, beforeObjects+2)
	}
	var lateRef string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT ref FROM attachments WHERE hash = ?`), hashOf(lateBytes)).Scan(&lateRef); err != nil {
		t.Fatal(err)
	}
	if !storage.IsPackRef(lateRef) {
		t.Fatalf("the late attachment's row names %q, want the member of its own batch's pack", lateRef)
	}
	if !bytes.Equal(readRef(t, s, lateRef), lateBytes) {
		t.Fatal("the late attachment does not read back")
	}
	if _, err := s.st.Get(ctx, blobKey(model.DefaultOrgID, hashOf(lateBytes))); err == nil {
		t.Fatal("a blob object was written for the late attachment: a second copy")
	}
	var membersOfLate int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT COUNT(*) FROM raw_pack_members WHERE hash = ?`), hashOf(lateBytes)).Scan(&membersOfLate); err != nil {
		t.Fatal(err)
	}
	if membersOfLate != 1 {
		t.Fatalf("the late attachment has %d member rows, want 1 (one copy)", membersOfLate)
	}
	if tally.count("put") != 1 {
		t.Fatalf("%d blob writes in the whole scenario, want 1 (the large attachment alone)", tally.count("put"))
	}
}

// TestUploadNoopAnchorInvariantPacked is TestUploadNoopAnchorInvariant
// over pack refs (P7, M11: a shadow row re-keyed): the same three uploads —
// first, the same bytes under other names, the same bytes under the same
// names — with packing on, and the same anti-join: no noop row lacks a
// non-noop witness of its run carrying its exact (version, storage_key).
func TestUploadNoopAnchorInvariantPacked(t *testing.T) {
	s, _, _ := newPackService(t, 64)
	ctx := context.Background()
	files := parityFiles(t)
	packIngest(t, s, "p", "ci#42p", files)
	packIngest(t, s, "p", "ci#42p", renamedFiles("cross/", files))
	packIngest(t, s, "p", "ci#42p", files)
	var orphans, noop, packedNoop int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT COUNT(*) FROM upload_files n
		WHERE n.status = 'noop' AND NOT EXISTS (
			SELECT 1 FROM upload_files t
			WHERE t.status != 'noop' AND t.testrun_id = n.testrun_id
			  AND t.version = n.version AND t.storage_key = n.storage_key)`)).Scan(&orphans); err != nil {
		t.Fatal(err)
	}
	if orphans != 0 {
		t.Fatalf("noop-anchor invariant broken over pack refs: %d noop row(s) without a non-noop (version, storage_key) twin (M11)", orphans)
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT COUNT(*) FROM upload_files WHERE status = 'noop'`)).Scan(&noop); err != nil {
		t.Fatal(err)
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT COUNT(*) FROM upload_files WHERE storage_key LIKE 'p/%/packs/%'`)).Scan(&packedNoop); err != nil {
		t.Fatal(err)
	}
	if noop == 0 || packedNoop == 0 {
		t.Fatalf("the fixture seeded %d noop rows of which %d carry pack refs: both must be non-zero for the pin to pin", noop, packedNoop)
	}
}

// TestP6EventDedupFlagForAPackedMember (task 4.3): the attachment.stored
// event's dedup flag for a packed member is the ledger's verdict — the
// verdict a blob write would report: no dedup when the hash is new to the
// org, a dedup when the org already registered it (another run's packed
// link of the same bytes stands).
func TestP6EventDedupFlagForAPackedMember(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newPackService(t, 64)
	shot := pngBytes(77, 2<<10)
	dedupOf := func(run string) bool {
		t.Helper()
		var payload string
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT payload FROM event_outbox WHERE event_type = 'attachment.stored' AND testrun_id = ? ORDER BY created_at, id LIMIT 1`), run).Scan(&payload); err != nil {
			t.Fatalf("the attachment.stored event of run %s: %v", run, err)
		}
		var ev struct {
			Dedup bool   `json:"dedup"`
			Ref   string `json:"ref"`
		}
		if err := json.Unmarshal([]byte(payload), &ev); err != nil {
			t.Fatalf("payload %s: %v", payload, err)
		}
		if !storage.IsPackRef(ev.Ref) {
			t.Fatalf("the event's ref %q is not a member's ref", ev.Ref)
		}
		return ev.Dedup
	}
	first := packIngest(t, s, "proj", "ci#d1", []FileInput{
		{Name: "01-result.json", Content: packResultJSON(1, 600, [][3]string{{"shot", "a.png", "image/png"}})},
		{Name: "a.png", Content: shot},
	})
	if dedupOf(first.TestRunID) {
		t.Fatal("a packed member whose hash is new to the org reports a dedup: the verdict must be no dedup")
	}
	second := packIngest(t, s, "proj", "ci#d2", []FileInput{
		{Name: "01-result.json", Content: packResultJSON(2, 600, [][3]string{{"shot", "a.png", "image/png"}})},
		{Name: "a.png", Content: shot},
	})
	if !dedupOf(second.TestRunID) {
		t.Fatal("a packed member whose hash the org already registered reports no dedup: the ledger's verdict is a dedup")
	}
	// Each run's pack holds its own member of the hash (no reference
	// crosses a run's packs), and no blob object exists.
	var members int
	if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM raw_pack_members WHERE hash = ?`, hashOf(shot)).Scan(&members); err != nil {
		t.Fatal(err)
	}
	if members != 2 {
		t.Fatalf("%d member rows for the hash, want 2 (one per run's pack)", members)
	}
	if _, err := s.st.Get(ctx, blobKey(model.DefaultOrgID, hashOf(shot))); err == nil {
		t.Fatal("a blob object exists for a packed-only hash")
	}
}
