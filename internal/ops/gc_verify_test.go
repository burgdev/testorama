package ops

// gc_verify_test.go — the sweep's pins under the ledger-aware door (openspec
// fix-storage-trust-registered-blobs, design §8): P12 (the verify phase:
// the listing nominates, one probe confirms; the clear; the dry run),
// P13 (the sweep's own confession: a reference landing inside the sweep's
// window flags the row, the summary counts it) and P14 (the standing
// TestGCNoLiveBlobDeletion, untouched). The verify store counts every
// Exists; on fs an Exists is a stat and stands for S3's HEAD.

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// verifyStorage counts Exists and can hide keys from List (a listing
// taken before an object landed).
type verifyStorage struct {
	storage.Storage
	exists atomic.Int64
	hide   map[string]bool
}

func (v *verifyStorage) Exists(ctx context.Context, k string) (bool, error) {
	v.exists.Add(1)
	return v.Storage.Exists(ctx, k)
}

func (v *verifyStorage) List(ctx context.Context, p string) ([]storage.Object, error) {
	objs, err := v.Storage.List(ctx, p)
	if err != nil {
		return nil, err
	}
	if len(v.hide) == 0 {
		return objs, nil
	}
	out := objs[:0]
	for _, o := range objs {
		if !v.hide[o.Key] {
			out = append(out, o)
		}
	}
	return out, nil
}

// onDeleteStore wraps a store and runs onDelete before the inner Delete.
type onDeleteStore struct {
	storage.Storage
	onDelete func(key string)
}

func (o *onDeleteStore) Delete(ctx context.Context, k string) error {
	if o.onDelete != nil {
		o.onDelete(k)
	}
	return o.Storage.Delete(ctx, k)
}

type oneAttachment = struct {
	name   string
	mime   string
	size   int
	age    int
	onFile string
}

// blobSpec is one seeded blob of a world.
type blobSpec struct {
	size      int   // the object's byte count
	refcount  int   // its ledger row's refcount
	missingAt int64 // its ledger row's flag (0 = trusted)
}

// seedWithBlobs seeds ONE run (ageDays old) with one result and one
// attachment per spec (the seed's own content law: namedBytes(name, size)),
// each with its ledger row beside it; it answers the hashes in order.
func (e *gcEnv) seedWithBlobs(t *testing.T, ageDays int, specs ...blobSpec) []string {
	t.Helper()
	atts := make([]oneAttachment, 0, len(specs))
	hashes := make([]string, 0, len(specs))
	for i, sp := range specs {
		name := fmt.Sprintf("a%d.bin", i)
		atts = append(atts, oneAttachment{name, "application/octet-stream", sp.size, ageDays, "res.json"})
		hashes = append(hashes, attachmentHash(t, namedBytes(name, sp.size)))
	}
	_, _ = e.seed(seedSpec{testRunAgeDays: ageDays,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", ageDays}},
		attachments: atts,
	})
	for i, sp := range specs {
		e.exec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at, missing_at)
		        VALUES (?, ?, ?, ?, ?, ?, ?)`, model.DefaultOrgID, hashes[i], sp.size, sp.size, sp.refcount, e.ago(ageDays), sp.missingAt)
	}
	return hashes
}

func (e *gcEnv) row(hash string) (refcount, missingAt int64, ok bool) {
	err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT refcount, missing_at FROM blobs WHERE hash = ?`), hash).Scan(&refcount, &missingAt)
	if err != nil {
		return 0, 0, false
	}
	return refcount, missingAt, true
}

// TestP12VerifyPhase: the listing nominates, one `Exists` confirms; a
// present row costs no probe; a row whose object landed after the listing
// was taken is present to the probe and is not flagged; a flag older than
// the sweep is cleared for a returned object; the dry run reports the same
// counts and writes nothing; a healthy instance issues no request.
func TestP12VerifyPhase(t *testing.T) {
	t.Run("an absent live row is flagged with one probe", func(t *testing.T) {
		e := newGCEnv(t, Ladder{}, nil)
		hashes := e.seedWithBlobs(t, 1, blobSpec{30, 1, 0})
		hash := hashes[0]
		// The object vanishes behind the ledger's back.
		if err := e.store.Delete(context.Background(), storage.BlobKey(model.DefaultOrgID, hash)); err != nil {
			t.Fatal(err)
		}
		v := &verifyStorage{Storage: e.store}
		s, err := RunGC(context.Background(), e.d, v, e.view, e.opts)
		if err != nil {
			t.Fatal(err)
		}
		if v.exists.Load() != 1 {
			t.Fatalf("probes = %d, want exactly 1", v.exists.Load())
		}
		if _, missingAt, ok := e.row(hash); !ok || missingAt == 0 {
			t.Fatalf("row = (ok=%v, missing_at=%d), want flagged", ok, missingAt)
		}
		if s.BlobsMissingFlagged != 1 || s.BlobsFlagCleared != 0 {
			t.Fatalf("summary = %+v, want blobs_missing_flagged 1", s)
		}
		// The second sweep: the row is flagged already — one probe, no
		// second write.
		s2 := e.runGC()
		if s2.BlobsMissingFlagged != 0 {
			t.Fatalf("a flagged row was counted again: %+v", s2)
		}
	})

	t.Run("a present row is untouched at zero probes", func(t *testing.T) {
		e := newGCEnv(t, Ladder{}, nil)
		e.seedWithBlobs(t, 1, blobSpec{30, 1, 0}, blobSpec{40, 2, 0})
		v := &verifyStorage{Storage: e.store}
		s, err := RunGC(context.Background(), e.d, v, e.view, e.opts)
		if err != nil {
			t.Fatal(err)
		}
		if v.exists.Load() != 0 || s.BlobsMissingFlagged != 0 || s.BlobsFlagCleared != 0 {
			t.Fatalf("healthy instance: probes=%d summary=%+v, want 0 probes and no flag writes", v.exists.Load(), s)
		}
	})

	t.Run("a row landed after the listing was taken is present to the probe and is not flagged", func(t *testing.T) {
		e := newGCEnv(t, Ladder{}, nil)
		hashes := e.seedWithBlobs(t, 1, blobSpec{30, 1, 0}, blobSpec{40, 1, 0})
		// The first blob landed after the listing was taken: absent from
		// it, present to the probe. The second is simply in its listing.
		v := &verifyStorage{Storage: e.store, hide: map[string]bool{storage.BlobKey(model.DefaultOrgID, hashes[0]): true}}
		s, err := RunGC(context.Background(), e.d, v, e.view, e.opts)
		if err != nil {
			t.Fatal(err)
		}
		if _, missingAt, _ := e.row(hashes[0]); missingAt != 0 {
			t.Fatalf("a row landed after the listing was flagged (missing_at=%d)", missingAt)
		}
		if v.exists.Load() != 1 {
			t.Fatalf("probes = %d, want exactly 1 (the confirm of the one nominee)", v.exists.Load())
		}
		if s.BlobsMissingFlagged != 0 {
			t.Fatalf("summary = %+v, want nothing flagged", s)
		}
	})

	t.Run("a returned object clears a flag older than the sweep", func(t *testing.T) {
		e := newGCEnv(t, Ladder{}, nil)
		hashes := e.seedWithBlobs(t, 1, blobSpec{30, 1, 5}) // flagged long ago; its object is back
		v := &verifyStorage{Storage: e.store}
		s, err := RunGC(context.Background(), e.d, v, e.view, e.opts)
		if err != nil {
			t.Fatal(err)
		}
		if v.exists.Load() != 1 {
			t.Fatalf("probes = %d, want exactly 1 (the confirming probe)", v.exists.Load())
		}
		if _, missingAt, _ := e.row(hashes[0]); missingAt != 0 {
			t.Fatalf("the returned object's flag was not cleared (missing_at=%d)", missingAt)
		}
		if s.BlobsFlagCleared != 1 {
			t.Fatalf("summary = %+v, want blobs_flag_cleared 1", s)
		}
	})

	t.Run("a flag set during the sweep is left alone", func(t *testing.T) {
		e := newGCEnv(t, Ladder{}, nil)
		// missing_at == the sweep's own clock (the fake now): set "during".
		hashes := e.seedWithBlobs(t, 1, blobSpec{30, 1, e.fakeNow.UnixMilli()})
		v := &verifyStorage{Storage: e.store}
		s, err := RunGC(context.Background(), e.d, v, e.view, e.opts)
		if err != nil {
			t.Fatal(err)
		}
		if v.exists.Load() != 0 || s.BlobsFlagCleared != 0 {
			t.Fatalf("probes=%d summary=%+v, want no probe and no clear for a flag set during the sweep", v.exists.Load(), s)
		}
		if _, missingAt, _ := e.row(hashes[0]); missingAt == 0 {
			t.Fatal("a flag set during the sweep was cleared")
		}
	})

	t.Run("the dry run reports the same counts and writes nothing", func(t *testing.T) {
		e := newGCEnv(t, Ladder{}, nil)
		hashes := e.seedWithBlobs(t, 1, blobSpec{30, 1, 0}, blobSpec{40, 1, 5}) // the second: flagged before, its object in the store
		absent := hashes[0]
		if err := e.store.Delete(context.Background(), storage.BlobKey(model.DefaultOrgID, absent)); err != nil {
			t.Fatal(err)
		}
		v := &verifyStorage{Storage: e.store}
		e.opts.DryRun = true
		s, err := RunGC(context.Background(), e.d, v, e.view, e.opts)
		if err != nil {
			t.Fatal(err)
		}
		if v.exists.Load() != 2 {
			t.Fatalf("probes = %d, want 2 (the nominee's confirm and the flagged row's)", v.exists.Load())
		}
		if s.BlobsMissingFlagged != 1 || s.BlobsFlagCleared != 1 {
			t.Fatalf("dry run = %+v, want would-flag 1 and would-clear 1", s)
		}
		if _, missingAt, _ := e.row(absent); missingAt != 0 {
			t.Fatalf("the dry run flagged the absent row (missing_at=%d)", missingAt)
		}
		if _, missingAt, _ := e.row(hashes[1]); missingAt != 5 {
			t.Fatalf("the dry run cleared the older flag (missing_at=%d)", missingAt)
		}
	})
}

// TestP13SweepConfessesADeletedLiveObject: the sweep's third window — a
// reference lands between the re-check and the delete (the drop is
// refused), or between the delete and the count after it (the reference's
// own landing re-creates the dropped row): the object IS deleted, the row
// survives live and flagged, and the summary counts the confession.
func TestP13SweepConfessesADeletedLiveObject(t *testing.T) {
	landRef := func(e *gcEnv, content []byte, hash string) {
		e.exec(`INSERT INTO testruns (id, project_id, lifecycle, created_at) VALUES ('L2', 'p1', 'finished', ?)`, e.ago(0))
		e.exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		        VALUES (abs(random()), 'r9', 'L2', 'p1', 'c1', 'late.json', 1, 'failed', ?)`, e.ago(0))
		e.exec(`INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		        VALUES (abs(random()), 'a9', ?, 'p1', 'L2', 'r9', 'late.bin', 'application/octet-stream', ?, ?, ?, ?)`,
			model.DefaultOrgID, len(content), hash, storage.BlobKey(model.DefaultOrgID, hash), e.ago(0))
		if err := blobledger.Ref(context.Background(), e.d.Write, e.d.Rebind, model.DefaultOrgID, hash, int64(len(content)), int64(len(content)), e.ago(0)); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name string
		hook func(e *gcEnv, content []byte, hash string) storage.Storage
	}{
		{
			name: "the reference lands between the re-check and the delete",
			hook: func(e *gcEnv, content []byte, hash string) storage.Storage {
				return &onDeleteStore{Storage: e.store, onDelete: func(string) { landRef(e, content, hash) }}
			},
		},
		{
			// afterBlobDrop: the reference's transaction commits after the
			// sweep dropped the (then refcount-0) row; its Ref re-creates it.
			name: "the reference lands between the delete and the count",
			hook: func(e *gcEnv, content []byte, hash string) storage.Storage {
				afterBlobDrop = func(org, h string) {
					if h == hash {
						afterBlobDrop = nil
						landRef(e, content, hash)
					}
				}
				return e.store
			},
		},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(func() { afterBlobDrop = nil })
			e := newGCEnv(t, Ladder{}, nil)
			e.seed(seedSpec{testRunAgeDays: 1, results: []struct {
				file   string
				status string
				age    int
			}{{"res.json", "passed", 1}}}) // a world with its own live run (the keep floor)
			content := bytesOf(30)
			hash := attachmentHash(t, content)
			// An old orphan: the object, no reference, past the grace window.
			if _, err := e.store.Put(context.Background(), storage.BlobKey(model.DefaultOrgID, hash), bytesReader(content)); err != nil {
				t.Fatal(err)
			}
			var st storage.Storage = e.store
			if tc.hook != nil {
				st = tc.hook(e, content, hash)
			}
			s, err := RunGC(context.Background(), e.d, st, e.view, e.opts)
			if err != nil {
				t.Fatal(err)
			}
			if s.BlobsDeleted != 1 {
				t.Fatalf("the orphan must be deleted inside the window: %+v", s)
			}
			if e.blobExists(hash) {
				t.Fatal("the object survived (the window did not open)")
			}
			refcount, missingAt, ok := e.row(hash)
			if !ok || refcount != 1 || missingAt == 0 {
				t.Fatalf("row = (refcount %d, missing_at %d, ok %v), want live (1) and flagged", refcount, missingAt, ok)
			}
			if s.BlobsMissingFlagged != 1 {
				t.Fatalf("summary = %+v, want the confession counted (blobs_missing_flagged 1)", s)
			}
			// A count of zero (a drift-high refcount with no referrer left)
			// is not that case: the next sweep over the same world writes
			// nothing more.
			s2 := e.runGC()
			if s2.BlobsMissingFlagged != 0 {
				t.Fatalf("a settled world confessed again: %+v", s2)
			}
		})
	}
}
