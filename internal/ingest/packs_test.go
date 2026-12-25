package ingest

// The pack grammar's and index lookups' cells (openspec add-ingest-batch-packs,
// task 2.2): the builders, the strict seven-segment ref, a raw key whose
// name contains "packs/" (never a pack ref), and the two lookups against a
// migrated database.

import (
	"context"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/storage"
)

const (
	gBatchA = "0123456789abcdef0123456789abcdef"
	gBatchB = "fedcba9876543210fedcba9876543210"
	gHashA  = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	gHashB  = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func TestPackRefGrammar(t *testing.T) {
	key := packKey("demo", "run_01", gBatchA)
	if want := "p/demo/l/run_01/packs/" + gBatchA + ".tpk"; key != want {
		t.Fatalf("PackKey = %q, want %q", key, want)
	}
	if got := storage.PacksPrefix("demo", "run_01"); got != "p/demo/l/run_01/packs" {
		t.Fatalf("PacksPrefix = %q", got)
	}
	ref := packRef(key, gHashA)
	if want := key + "/" + gHashA; ref != want {
		t.Fatalf("PackRef = %q, want %q", ref, want)
	}
	if !IsPackRef(ref) {
		t.Fatalf("IsPackRef(%q) = false, want true", ref)
	}
	pk, h, ok := PackRefParts(ref)
	if !ok || pk != key || h != gHashA {
		t.Fatalf("PackRefParts = (%q, %q, %v), want (%q, %q, true)", pk, h, ok, key, gHashA)
	}
	// A project id or run id with characters of its own is opaque to the grammar.
	if !IsPackRef(packRef(packKey("my.project", "RUN-2S4RW67", gBatchA), gHashB)) {
		t.Fatal("a ref under an opaque project and run id must parse")
	}

	// Never a pack ref: every other shape, by the clause that refuses it.
	raw := rawKey("demo", "run_01", "x-result.json", 1)
	never := map[string]string{
		"the blob key":                 "org1/blobs/" + gHashA,
		"the raw key":                  raw,
		"the quarantine key":           "p/demo/l/run_01/quarantine/bad.json",
		"a raw name containing packs/": rawKey("demo", "run_01", "packs/"+gBatchA+".tpk/"+gHashA, 1),
		"a raw name spelling a pack":   rawKey("demo", "run_01", gBatchA+".tpk", 1) + "/" + gHashA,
		"an extra trailing segment":    ref + "/extra",
		"a sixth segment split":        "p/demo/l/run_01/packs/" + gBatchA + "/x.tpk/" + gHashA,
		"no hash":                      key,
		"no extension":                 "p/demo/l/run_01/packs/" + gBatchA + "/" + gHashA,
		"a batch id of another shape":  "p/demo/l/run_01/packs/batch-1.tpk/" + gHashA,
		"a short batch id":             "p/demo/l/run_01/packs/0123.tpk/" + gHashA,
		"an uppercase batch id":        "p/demo/l/run_01/packs/" + strings.ToUpper(gBatchA) + ".tpk/" + gHashA,
		"an uppercase hash":            key + "/" + strings.ToUpper(gHashA),
		"a short hash":                 key + "/" + gHashA[:63],
		"a long hash":                  key + "/" + gHashA + "a",
		"a non-hex hash":               key + "/" + strings.Repeat("g", 64),
		"packs in the wrong place":     "p/demo/packs/l/run_01/" + gBatchA + ".tpk/" + gHashA,
		"raw as the fifth segment":     "p/demo/l/run_01/raw/" + gBatchA + ".tpk/" + gHashA,
		"quarantine as the fifth":      "p/demo/l/run_01/quarantine/" + gBatchA + ".tpk/" + gHashA,
		"an empty project":             "p//l/run_01/packs/" + gBatchA + ".tpk/" + gHashA,
		"an empty run":                 "p/demo/l//packs/" + gBatchA + ".tpk/" + gHashA,
		"a doubled slash":              "p/demo/l/run_01//packs/" + gBatchA + ".tpk/" + gHashA,
		"a leading slash":              "/" + ref,
		"another root":                 "o/demo/l/run_01/packs/" + gBatchA + ".tpk/" + gHashA,
		"the empty string":             "",
	}
	for name, r := range never {
		if IsPackRef(r) {
			t.Errorf("%s: IsPackRef(%q) = true, want false", name, r)
		}
		if _, _, ok := PackRefParts(r); ok {
			t.Errorf("%s: PackRefParts(%q) parsed, want ok=false", name, r)
		}
	}
	// The two classifiers never agree on one string: a blob key is not a
	// pack ref and a pack ref is not a blob key.
	if IsBlobKey(ref) || !IsBlobKey("org1/blobs/"+gHashA) {
		t.Fatal("IsBlobKey and IsPackRef must be disjoint")
	}
}

// seedPack writes one batch, one pack and its members straight into the
// index (the writer's rows, by hand: the write path is task 3.2's).
func seedPack(t *testing.T, s *Service, org, batch, project, run, key string, missingAt int64, members map[string][3]any) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at) VALUES (?, ?, ?, ?, 0, 0, 1)`),
		batch, org, project, run); err != nil {
		t.Fatalf("seed batch %s: %v", batch, err)
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, created_at, missing_at)
		 VALUES (?, ?, ?, ?, ?, ?, 100, ?, 1, ?)`),
		batch, org, project, run, key, gHashB, len(members), missingAt); err != nil {
		t.Fatalf("seed pack %s: %v", batch, err)
	}
	for hash, m := range members {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO raw_pack_members (pack_id, org_id, hash, frame_offset, frame_len, size, encoding) VALUES (?, ?, ?, ?, ?, ?, ?)`),
			batch, org, hash, m[0], m[1], m[2], "zstd"); err != nil {
			t.Fatalf("seed member %s: %v", hash[:8], err)
		}
	}
}

func TestPackIndexLookups(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	const org = "org_00000000000000000000000001"
	keyA := packKey("demo", "run_01", gBatchA)
	keyB := packKey("demo", "run_02", gBatchB)
	seedPack(t, s, org, gBatchA, "demo", "run_01", keyA, 0, map[string][3]any{
		gHashA: {6, 143, 3200},
		gHashB: {149, 2100, 2048},
	})
	seedPack(t, s, org, gBatchB, "demo", "run_02", keyB, 1700000000000, map[string][3]any{
		gHashA: {6, 143, 3200},
	})

	// By (pack key, hash): the member's row with its pack's.
	m, ok, err := s.packMemberByRef(ctx, packRef(keyA, gHashA))
	if err != nil || !ok {
		t.Fatalf("packMemberByRef = ok %v err %v", ok, err)
	}
	want := blobstore.PackMember{PackID: gBatchA, StorageKey: keyA, ProjectID: "demo", TestRunID: "run_01", FormatVersion: 1,
		Hash: gHashA, FrameOffset: 6, FrameLen: 143, Size: 3200, Encoding: "zstd", Place: "hot"}
	if m != want {
		t.Fatalf("packMemberByRef = %+v, want %+v", m, want)
	}
	if m.Ref() != packRef(keyA, gHashA) || m.Flagged() {
		t.Fatalf("Ref() = %q, Flagged() = %v", m.Ref(), m.Flagged())
	}
	m, ok, err = s.packMemberByRef(ctx, packRef(keyB, gHashA))
	if err != nil || !ok || !m.Flagged() || m.MissingAt != 1700000000000 {
		t.Fatalf("the flagged pack's member = ok %v %+v err %v, want flagged", ok, m, err)
	}
	// A ref whose member row the index no longer carries: ok=false, no
	// error, nothing flagged.
	if _, ok, err := s.packMemberByRef(ctx, packRef(keyA, gHashB[:63]+"c")); err != nil || ok {
		t.Fatalf("a purged member = ok %v err %v, want (false, nil)", ok, err)
	}
	// A pack key the index never carried, and a ref of another shape: the
	// same answer, and for the foreign shape no query at all.
	if _, ok, err := s.packMemberByRef(ctx, packRef(packKey("demo", "run_01", "abcdefabcdefabcdefabcdefabcdefab"), gHashA)); err != nil || ok {
		t.Fatalf("an unknown pack = ok %v err %v, want (false, nil)", ok, err)
	}
	for _, foreign := range []string{"org1/blobs/" + gHashA, rawKey("demo", "run_01", "a.json", 1), keyA, ""} {
		if _, ok, err := s.packMemberByRef(ctx, foreign); err != nil || ok {
			t.Errorf("packMemberByRef(%q) = ok %v err %v, want (false, nil)", foreign, ok, err)
		}
	}

	// By hash: in one run, and across the org's runs, oldest pack first.
	got, err := s.packMembersByHash(ctx, org, "run_01", gHashA)
	if err != nil || len(got) != 1 || got[0].PackID != gBatchA {
		t.Fatalf("packMembersByHash(run_01) = %+v err %v, want the one member of pack A", got, err)
	}
	got, err = s.packMembersByHash(ctx, org, "", gHashA)
	if err != nil || len(got) != 2 || got[0].PackID != gBatchA || got[1].PackID != gBatchB || !got[1].Flagged() {
		t.Fatalf("packMembersByHash(org) = %+v err %v, want pack A's member then pack B's (flagged)", got, err)
	}
	if got, err = s.packMembersByHash(ctx, org, "run_02", gHashB); err != nil || len(got) != 0 {
		t.Fatalf("packMembersByHash(run_02, B) = %+v err %v, want none", got, err)
	}
	if got, err = s.packMembersByHash(ctx, "org_00000000000000000000000002", "", gHashA); err != nil || len(got) != 0 {
		t.Fatalf("another org's hash = %+v err %v, want none (the stamp scopes the lookup)", got, err)
	}
}

// TestPackCeilingOption pins the seam's view of the ceiling (task 3.1):
// bytes at the seam, strictly below is a member, AT it is a file's own
// object, 0 is off, the live view wins and follows its source, and no
// value below zero exists.
func TestPackCeilingOption(t *testing.T) {
	s := newBareService(t)
	s.opt.PackCeiling = 64 << 10
	if got := s.packCeiling(); got != 65536 {
		t.Fatalf("packCeiling = %d, want 65536 (64 KiB in bytes)", got)
	}
	if !s.belowCeiling(65535) || s.belowCeiling(65536) || s.belowCeiling(65537) {
		t.Fatalf("belowCeiling(65535, 65536, 65537) = %v %v %v, want true false false (a file AT the ceiling keeps its own object)", s.belowCeiling(65535), s.belowCeiling(65536), s.belowCeiling(65537))
	}
	// Off: the bare constructor's zero.
	bare := newBareService(t)
	if bare.packCeiling() != 0 || bare.belowCeiling(1) {
		t.Fatal("a bare Options{} must be packing off")
	}
	// A negative value is not a ceiling.
	s.opt.PackCeiling = -5
	if s.packCeiling() != 0 || s.belowCeiling(1) {
		t.Fatal("a negative ceiling must read as off")
	}
	// The live view wins over the static value and follows its source.
	s.opt.PackCeiling = 1
	live := int64(2)
	s.opt.PackCeilingFn = func() int64 { return live }
	if s.packCeiling() != 2 || !s.belowCeiling(1) || s.belowCeiling(2) {
		t.Fatalf("the live view must win: packCeiling = %d", s.packCeiling())
	}
	live = 0
	if s.belowCeiling(1) {
		t.Fatal("the live view must follow its source: 0 now means off")
	}
	live = 1 << 20
	if !s.belowCeiling(1<<20 - 1) {
		t.Fatal("the live view must follow its source: a MiB now")
	}
}
