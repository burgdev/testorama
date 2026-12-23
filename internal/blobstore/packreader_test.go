package blobstore

// packreader_test.go — the pack read's pin (openspec add-ingest-batch-packs,
// design §9 P8) over the server's store (the Reader) around a real fs
// backend with the index seeded by hand: a packed read is ONE ranged read
// of exactly the frame and nothing else; a missing pack, a range beyond it
// (a truncated object) and a tampered member answer not-found and flag the
// pack ONCE (M12: the flag write removed); a ref whose member row the index
// no longer carries, a cancelled read and a pack of an unknown version
// flag nothing (M13: the flag written on any error) — the last as an
// error, never a miss. Every flag write is counted through the reader's
// clock; every request through the counting store.

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/storage"
)

const (
	p8Batch   = "0123456789abcdef0123456789abcdef"
	p8PackKey = "p/proj/l/run_01/packs/" + p8Batch + ".tpk"
)

// p8Pack is a seeded pack: two members written byte-exact through the
// store, the index rows by hand (one batch row for the pack's FK).
type p8Pack struct {
	e       *env
	reader  *Reader
	clocks  *int // the reader's clock calls: one per flag statement
	a, b    []byte
	hashA   string
	members []storage.PackMember
}

func seedP8Pack(t *testing.T) *p8Pack {
	t.Helper()
	e := newEnv(t)
	a := []byte(strings.Repeat("member-a;", 40)) // 400 bytes, distinct
	b := []byte(strings.Repeat("member-b!", 90)) // 810 bytes, distinct
	pack, members, err := storage.EncodePack([]storage.PackInput{
		{Name: "01-result.json", Version: 1, Content: a},
		{Name: "orphan.bin", Version: 2, Content: b},
	}, storage.PackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.PutStored(context.Background(), p8PackKey, bytes.NewReader(pack)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(
		`INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at) VALUES (?, ?, 'proj', 'run_01', 0, 0, 1)`),
		p8Batch, testOrg); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(
		`INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, created_at) VALUES (?, ?, 'proj', 'run_01', ?, ?, ?, 2, 1)`),
		p8Batch, testOrg, p8PackKey, hashOf(pack), len(pack)); err != nil {
		t.Fatal(err)
	}
	for _, m := range members {
		if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(
			`INSERT INTO raw_pack_members (pack_id, org_id, hash, frame_offset, frame_len, size, encoding) VALUES (?, ?, ?, ?, ?, ?, ?)`),
			p8Batch, testOrg, m.Hash, m.Offset, m.FrameLen, m.Size, m.Encoding); err != nil {
			t.Fatal(err)
		}
	}
	clocks := new(int)
	r := NewReader(e.st, e.d)
	r.now = func() int64 { *clocks++; return 1700000000000 + int64(*clocks) }
	return &p8Pack{e: e, reader: r, clocks: clocks, a: a, b: b, hashA: members[0].Hash, members: members}
}

func (p *p8Pack) ref(i int) string { return storage.PackRef(p8PackKey, p.members[i].Hash) }

func (p *p8Pack) missingAt() int64 {
	p.t().Helper()
	var at int64
	if err := p.e.d.Read.QueryRowContext(context.Background(), p.e.d.Rebind(
		`SELECT missing_at FROM raw_packs WHERE storage_key = ?`), p8PackKey).Scan(&at); err != nil {
		p.t().Fatal(err)
	}
	return at
}

func (p *p8Pack) t() *testing.T { return p.e.t }

func (p *p8Pack) get(ref string) ([]byte, error) {
	rc, err := p.reader.Get(context.Background(), ref)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// TestP8PackedReadIsOneRangedRead: a member opens through the server's
// store with exactly one GetRange of the frame's range, the bytes hash to
// the ref, and no whole-pack read, presence probe or write is issued.
func TestP8PackedReadIsOneRangedRead(t *testing.T) {
	p := seedP8Pack(t)
	got, err := p.get(p.ref(0))
	if err != nil || string(got) != string(p.a) {
		t.Fatalf("member A = %q err=%v", got, err)
	}
	if n := p.e.st.getRanges.Load(); n != 1 {
		t.Fatalf("%d ranged reads, want 1", n)
	}
	if p.e.st.gets.Load() != 0 || p.e.st.exists.Load() != 0 || p.e.st.puts.Load() != 0 || p.e.st.putStoreds.Load() != 1 {
		t.Fatalf("gets %d exists %d puts %d put_stored %d: a packed read issues no whole read, probe or write", p.e.st.gets.Load(), p.e.st.exists.Load(), p.e.st.puts.Load(), p.e.st.putStoreds.Load())
	}
	if got, err := p.get(p.ref(1)); err != nil || string(got) != string(p.b) {
		t.Fatalf("member B = %q err=%v", got, err)
	}
	if *p.clocks != 0 || p.missingAt() != 0 {
		t.Fatalf("a healthy read flagged the pack (%d flag statements, missing_at %d)", *p.clocks, p.missingAt())
	}
	// The same through OpenRef (the ingest service's door to the seam).
	rc, err := OpenRef(context.Background(), p.e.st, p.e.d, p.ref(1))
	if err != nil {
		t.Fatal(err)
	}
	whole, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(whole) != string(p.b) {
		t.Fatal("OpenRef answered other bytes")
	}
	// A foreign shape is no pack read: a blob key passes to the store.
	if _, err := p.reader.Get(context.Background(), "org_bs/blobs/"+p.hashA); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a blob key through the reader = %v, want the store's not-found", err)
	}
}

// TestP8MissingPackFlagsOnce: the object gone — not-found, the pack
// flagged once; a second read spends no request and writes no second flag.
func TestP8MissingPackFlagsOnce(t *testing.T) {
	p := seedP8Pack(t)
	if err := p.e.st.Delete(context.Background(), p8PackKey); err != nil {
		t.Fatal(err)
	}
	if _, err := p.get(p.ref(0)); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a missing pack = %v, want ErrNotFound", err)
	}
	if *p.clocks != 1 || p.missingAt() == 0 {
		t.Fatalf("flag statements %d, missing_at %d: the pack must be flagged once (M12)", *p.clocks, p.missingAt())
	}
	if _, err := p.get(p.ref(1)); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("the flagged pack's second read = %v, want ErrNotFound", err)
	}
	if *p.clocks != 1 {
		t.Fatalf("a second flag was written (%d statements): a flag lands once between two clears", *p.clocks)
	}
	if n := p.e.st.getRanges.Load(); n != 1 {
		t.Fatalf("%d ranged reads: a flagged pack is not read again", n)
	}
	// The ledger row is never flagged by a packed read.
	if s, ok := p.e.standing(p.hashA); ok && s.MissingAt != 0 {
		t.Fatal("a packed read flagged the ledger row")
	}
}

// TestP8RangeBeyondThePackFlags: a truncated object — the index names a
// range the object's real size does not contain — answers not-found and
// flags the pack.
func TestP8RangeBeyondThePackFlags(t *testing.T) {
	p := seedP8Pack(t)
	path := filepath.Join(p.e.st.Storage.(*storage.FS).Root(), filepath.FromSlash(p8PackKey))
	raw, err := os.ReadFile(path) //nolint:gosec // the test's own object under its temp root (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw[:len(raw)-20], 0o600); err != nil { //nolint:gosec // the test's own object under its temp root (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
	// Member B's frame now runs past the end; member A's is still whole.
	if _, err := p.get(p.ref(1)); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a range beyond the pack = %v, want ErrNotFound", err)
	}
	if *p.clocks != 1 || p.missingAt() == 0 {
		t.Fatalf("flag statements %d, missing_at %d: the pack must be flagged (M12)", *p.clocks, p.missingAt())
	}
}

// TestP8TamperedMemberFlags: a member whose decoded bytes do not hash to
// its ref serves no byte and flags the pack; a frame that yields more than
// its declared size likewise.
func TestP8TamperedMemberFlags(t *testing.T) {
	p := seedP8Pack(t)
	// Member A is raw (compression off in the seed): flip a byte of its
	// content inside its frame.
	frames := p.members
	path := filepath.Join(p.e.st.Storage.(*storage.FS).Root(), filepath.FromSlash(p8PackKey))
	raw, err := os.ReadFile(path) //nolint:gosec // the test's own object under its temp root (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	at := frames[0].Offset + int64(59) + int64(len("01-result.json"))
	raw[at] ^= 0xFF
	if err := os.WriteFile(path, raw, 0o600); err != nil { //nolint:gosec // the test's own object under its temp root (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
	if got, err := p.get(p.ref(0)); !errors.Is(err, storage.ErrNotFound) || got != nil {
		t.Fatalf("a tampered member = %q err=%v, want no byte and ErrNotFound", got, err)
	}
	if *p.clocks != 1 || p.missingAt() == 0 {
		t.Fatalf("flag statements %d, missing_at %d: the pack must be flagged (M12)", *p.clocks, p.missingAt())
	}
}

// TestP8PurgedMemberFlagsNothing: a ref whose member row the index no
// longer carries answers not-found, writes no flag and spends no request:
// its pack is whole.
func TestP8PurgedMemberFlagsNothing(t *testing.T) {
	p := seedP8Pack(t)
	if _, err := p.e.d.Write.ExecContext(context.Background(), p.e.d.Rebind(
		`DELETE FROM raw_pack_members WHERE hash = ?`), p.hashA); err != nil {
		t.Fatal(err)
	}
	if _, err := p.get(p.ref(0)); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a purged member = %v, want ErrNotFound", err)
	}
	if *p.clocks != 0 || p.missingAt() != 0 {
		t.Fatalf("a purged member flagged its whole pack (%d statements, missing_at %d) (M13)", *p.clocks, p.missingAt())
	}
	if n := p.e.st.getRanges.Load(); n != 0 {
		t.Fatalf("%d ranged reads for a ref the index does not carry", n)
	}
	// The pack's other member still reads.
	if got, err := p.get(p.ref(1)); err != nil || string(got) != string(p.b) {
		t.Fatalf("the pack's other member = %q err=%v: the pack is whole", got, err)
	}
}

// TestP8OtherFailuresFlagNothing: a cancelled context flows on as itself
// and flags nothing; a pack of an unknown format version is an ERROR (not
// a miss) and flags nothing, spending no request.
func TestP8OtherFailuresFlagNothing(t *testing.T) {
	p := seedP8Pack(t)
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	rc, err := p.reader.Get(cctx, p.ref(0))
	if rc != nil {
		_ = rc.Close()
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled read = %v, want context.Canceled", err)
	}
	if *p.clocks != 0 || p.missingAt() != 0 {
		t.Fatalf("a cancelled read flagged the pack (%d statements, missing_at %d) (M13)", *p.clocks, p.missingAt())
	}
	// An unknown version: an error, not a miss.
	if _, err := p.e.d.Write.ExecContext(context.Background(), p.e.d.Rebind(
		`UPDATE raw_packs SET format_version = 2 WHERE storage_key = ?`), p8PackKey); err != nil {
		t.Fatal(err)
	}
	ranges := p.e.st.getRanges.Load()
	if _, err := p.get(p.ref(0)); !errors.Is(err, storage.ErrPackVersion) || errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a pack of another version = %v, want ErrPackVersion and never ErrNotFound", err)
	}
	if *p.clocks != 0 || p.missingAt() != 0 {
		t.Fatalf("an unknown version flagged the pack (%d statements, missing_at %d) (M13)", *p.clocks, p.missingAt())
	}
	if p.e.st.getRanges.Load() != ranges {
		t.Fatal("a request was spent on a pack the reader knows it cannot read")
	}
}
