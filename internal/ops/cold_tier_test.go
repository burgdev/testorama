package ops

// The cold tier's pins (openspec add-cold-storage-tier, design §10): the
// move, what stays, the order, the two bad copies, the guard, the second
// look, the marker, the residues and the deletes over two roots.

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/fakes3"
)

// b1 is the seeded pack's batch id (32 lowercase hex, a pack ref's shape).
const b1 = "000000000000000000000000000000b1"

type coldEnv struct {
	*gcEnv
	pair    storage.Storage // what RunGC and the readers are handed
	cold    *storage.FS     // the cold root's own files
	coldDir string
}

func newColdEnv(t *testing.T) *coldEnv {
	t.Helper()
	return coldOver(t, newGCEnv(t, Ladder{}, nil))
}

// coldOver pairs an env's hot root with a fresh cold directory.
func coldOver(t *testing.T, e *gcEnv) *coldEnv {
	t.Helper()
	c := &coldEnv{gcEnv: e, coldDir: t.TempDir()}
	c.view.ColdAfterDays = 14
	c.open()
	return c
}

func (e *coldEnv) open() {
	e.t.Helper()
	pair, err := storage.OpenPair("fs://"+e.store.Root(), "fs://"+e.coldDir, storage.OpenOptions{})
	if err != nil {
		e.t.Fatalf("open pair: %v", err)
	}
	e.pair = pair
	e.cold = storage.AsFS(storage.ColdOf(pair).Store())
}

func (e *coldEnv) gc() *GCSummary {
	e.t.Helper()
	s, err := RunGC(context.Background(), e.d, e.pair, e.view, e.opts)
	if err != nil {
		e.t.Fatalf("gc: %v", err)
	}
	return s
}

// noExpiry keeps the attachment TTL out of a pin that advances the clock.
func (e *coldEnv) noExpiry() { e.view.Global.AttachmentsDays = 1000 }

// blob seeds a finished run of ageDays holding one attachment blob: the
// object, the rows and the ledger row.
func (e *coldEnv) blob(run string, ageDays int, content string) (hash, key string) {
	e.t.Helper()
	_, hash = e.seedAccessRun(run, ageDays, []byte(content))
	e.seedBlobRow(hash, len(content), ageDays)
	return hash, storage.BlobKey(model.DefaultOrgID, hash)
}

// pack seeds run L1 (finished, ageDays) with one pack of the files, each
// member held by a live attachments row.
func (e *coldEnv) pack(batch string, ageDays int, files map[string]string) (key string, refs map[string]string) {
	e.t.Helper()
	if e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`) == 0 {
		e.blob("L1", ageDays, "anchor of L1")
	}
	raw := map[string][]byte{}
	for n, c := range files {
		raw[n] = []byte(c)
	}
	key, refs = e.seedPack(e.t, batch, ageDays, raw)
	for name, ref := range refs {
		_, member, _ := storage.PackRefParts(ref)
		e.exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		        VALUES (?, ?, 'p1', 'L1', 'r-L1', ?, 'text/plain', ?, ?, ?, ?)`,
			e.rid(), "ap-"+batch+"-"+name, name, len(files[name]), member, ref, e.ago(ageDays))
	}
	return key, refs
}

func (e *coldEnv) place(hash string) (place string, placedAt int64) {
	e.t.Helper()
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT place, placed_at FROM blobs WHERE hash = ?`), hash).Scan(&place, &placedAt); err != nil {
		e.t.Fatalf("place of %s: %v", hash, err)
	}
	return place, placedAt
}

func (e *coldEnv) packPlace(key string) string {
	e.t.Helper()
	var place string
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT place FROM raw_packs WHERE storage_key = ?`), key).Scan(&place); err != nil {
		e.t.Fatalf("place of %s: %v", key, err)
	}
	return place
}

func (e *coldEnv) flag(hash string) int64 {
	e.t.Helper()
	var at int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT missing_at FROM blobs WHERE hash = ?`), hash).Scan(&at); err != nil {
		e.t.Fatalf("flag of %s: %v", hash, err)
	}
	return at
}

func stands(t *testing.T, st storage.Storage, key string) bool {
	t.Helper()
	ok, err := st.Exists(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// wantAt asserts which root(s) hold the object.
func (e *coldEnv) wantAt(key string, hot, cold bool) {
	e.t.Helper()
	if h, c := stands(e.t, e.store, key), stands(e.t, e.cold, key); h != hot || c != cold {
		e.t.Errorf("%s: hot=%t cold=%t, want hot=%t cold=%t", key, h, c, hot, cold)
	}
}

// fileBytes is an object's stored bytes on a root (the raw fs backend: no
// decoding; a blob key fans out, so the backend resolves the path).
func fileBytes(t *testing.T, st *storage.FS, key string) []byte {
	t.Helper()
	rc, err := st.Get(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// writeFile puts raw bytes at a root's key.
func writeFile(t *testing.T, st *storage.FS, key string, content []byte) {
	t.Helper()
	if _, err := st.PutStored(context.Background(), key, bytes.NewReader(content)); err != nil {
		t.Fatal(err)
	}
}

// read is a reader's byte plane: the server's verifying, place-aware read.
func (e *coldEnv) read(ref string) (string, error) {
	rc, err := blobstore.NewReader(e.pair, e.d).Get(context.Background(), ref)
	if err != nil {
		return "", err
	}
	defer func() { _ = rc.Close() }()
	b, err := io.ReadAll(rc)
	return string(b), err
}

func (e *coldEnv) wantRead(ref, want string) {
	e.t.Helper()
	got, err := e.read(ref)
	if err != nil || got != want {
		e.t.Errorf("read %s = %q, %v; want %q", ref, got, err, want)
	}
}

func onStep(t *testing.T, fn func(step, key string) error) {
	t.Helper()
	tierStepDone = fn
	t.Cleanup(func() { tierStepDone = nil })
}

// K1 — an unread blob past the age moves, and a pack byte for byte.
func TestColdK1UnreadObjectsMove(t *testing.T) {
	e := newColdEnv(t)
	body := strings.Repeat("a compressible attachment line\n", 200)
	hash, key := e.blob("R1", 20, body)
	pkey, refs := e.pack(b1, 20, map[string]string{"one.txt": "member one", "two.txt": "member two"})
	before := fileBytes(t, e.store, pkey)

	s := e.gc()

	e.wantAt(key, false, true)
	e.wantAt(pkey, false, true)
	if got := fileBytes(t, e.cold, pkey); !bytes.Equal(got, before) {
		t.Errorf("the cold pack differs from the hot one: %d bytes, want %d", len(got), len(before))
	}
	place, at := e.place(hash)
	if place != "cold" || at != e.fakeNow.UnixMilli() {
		t.Errorf("blob row: place=%s placed_at=%d, want cold at %d", place, at, e.fakeNow.UnixMilli())
	}
	if got := e.packPlace(pkey); got != "cold" {
		t.Errorf("pack row place = %s", got)
	}
	// Both anchor and R1 blobs move.
	if s.ColdMovedBlobs != 2 || s.ColdMovedPacks != 1 || s.ColdMovedPackBytes != int64(len(before)) ||
		s.ColdErrors != 0 || s.ColdPending != 0 || s.ColdAfterDays != 14 || s.ColdResiduesDeleted != 0 {
		t.Errorf("summary: %+v", s)
	}
	if !stands(t, e.cold, storage.ColdMarkerKey) {
		t.Error("the marker was not written")
	}
	e.wantRead(key, body)
	e.wantRead(refs["two.txt"], "member two")
	e.wantAt(key, false, true) // C20: a read never moves an object back

	// The next sweep finds nothing to do.
	s = e.gc()
	if s.ColdMovedBlobs != 0 || s.ColdMovedPacks != 0 || s.ColdResiduesDeleted != 0 ||
		s.ColdPlacesCorrected != 0 || s.BlobsMissingFlagged != 0 || s.PacksFlagged != 0 || s.ColdErrors != 0 {
		t.Errorf("a second sweep over a settled tier: %+v", s)
	}
}

// K2 — a blob read yesterday stays; so does a pack read through one member.
func TestColdK2ReadObjectsStay(t *testing.T) {
	e := newColdEnv(t)
	hash, key := e.blob("R1", 20, "read yesterday")
	pkey, _ := e.pack(b1, 20, map[string]string{"one.txt": "m1", "two.txt": "m2"})
	yesterday := e.ago(1) / 1000
	e.exec(`UPDATE blobs SET last_accessed_at = ? WHERE hash = ?`, yesterday, hash)
	e.exec(`UPDATE raw_packs SET last_accessed_at = ? WHERE storage_key = ?`, yesterday, pkey)

	e.gc()

	e.wantAt(key, true, false)
	e.wantAt(pkey, true, false)
}

// K3 — a never-read young object stays: the write time holds it.
func TestColdK3YoungStays(t *testing.T) {
	e := newColdEnv(t)
	_, key := e.blob("R1", 3, "three days old")
	pkey, _ := e.pack(b1, 3, map[string]string{"one.txt": "m1"})
	e.gc()
	e.wantAt(key, true, false)
	e.wantAt(pkey, true, false)
}

// K4 — an unheld object, a space icon and a live run's pack are not moved.
func TestColdK4WhatNeverMoves(t *testing.T) {
	t.Run("unheld blob and pack are the delete phase's", func(t *testing.T) {
		e := newColdEnv(t)
		e.opts.GraceDays = 1000 // the delete phase holds them this sweep
		hash, key := e.blob("R1", 20, "released")
		pkey, _ := e.pack(b1, 20, map[string]string{"one.txt": "m1"})
		// The raw ladder is out of reach, so no member is released: the
		// pack stands with members that nothing holds.
		e.view.Global.RawPassedDays, e.view.Global.RawFailedDays = 300, 300
		e.exec(`DELETE FROM attachments`)
		e.exec(`UPDATE blobs SET refcount = 0 WHERE hash = ?`, hash)
		e.exec(`DELETE FROM upload_files`)
		e.gc()
		e.wantAt(key, true, false)
		e.wantAt(pkey, true, false)
		if n := e.count(`SELECT COUNT(*) FROM raw_pack_members`); n != 1 {
			t.Errorf("pack members = %d, want the unheld one still there", n)
		}
	})
	t.Run("a space icon", func(t *testing.T) {
		e := newColdEnv(t)
		hash, key := e.blob("R1", 20, "an icon")
		e.exec(`INSERT INTO spaces (id, slug, name, created_at, icon_hash) VALUES ('spc_1', 's', 'S', ?, ?)`, e.ago(30), hash)
		e.gc()
		e.wantAt(key, true, false)
	})
	t.Run("a live run's pack", func(t *testing.T) {
		e := newColdEnv(t)
		pkey, _ := e.pack(b1, 20, map[string]string{"one.txt": "m1"})
		e.exec(`UPDATE testruns SET lifecycle = 'live' WHERE id = 'L1'`)
		e.gc()
		e.wantAt(pkey, true, false)
	})
}

// K5 — a pinned run's objects move and are never deleted.
func TestColdK5PinnedMovesAndStays(t *testing.T) {
	e := newColdEnv(t)
	_, key := e.blob("R1", 500, "pinned bytes")
	pkey, refs := e.pack(b1, 500, map[string]string{"one.txt": "pinned member"})
	e.exec(`UPDATE testruns SET pinned = 1`)

	for range 3 {
		e.gc()
		e.fakeNow = e.fakeNow.Add(100 * 24 * time.Hour)
	}

	e.wantAt(key, false, true)
	e.wantAt(pkey, false, true)
	e.wantRead(key, "pinned bytes")
	e.wantRead(refs["one.txt"], "pinned member")
}

// K6 (the age half) — age 0 moves nothing; cold objects stay readable.
func TestColdK6AgeZeroMovesNothing(t *testing.T) {
	e := newColdEnv(t)
	_, key := e.blob("R1", 20, "stays hot")
	e.view.ColdAfterDays = 0
	s := e.gc()
	e.wantAt(key, true, false)
	if s.ColdMovedBlobs != 0 || stands(t, e.cold, storage.ColdMarkerKey) {
		t.Errorf("age 0 moved %d blobs", s.ColdMovedBlobs)
	}
}

// K7 — the order: at every stop a reader gets the bytes, no flag is set,
// and later sweeps finish the move or remove the spare copy.
func TestColdK7StopAfterEveryStep(t *testing.T) {
	stop := errors.New("the process dies here")
	for _, step := range []string{stepCopy, stepVerify, stepRecord, stepDelete} {
		for _, kind := range []string{"blob", "pack"} {
			t.Run(kind+"/after "+step, func(t *testing.T) {
				e := newColdEnv(t)
				e.noExpiry()
				var hash, key, ref, want string
				if kind == "blob" {
					hash, key = e.blob("R1", 20, "moved in steps")
					ref, want = key, "moved in steps"
				} else {
					var refs map[string]string
					key, refs = e.pack(b1, 20, map[string]string{"one.txt": "a member"})
					e.exec(`DELETE FROM attachments WHERE id = 'a-L1'`) // only the pack qualifies
					e.exec(`UPDATE blobs SET refcount = 0`)
					ref, want = refs["one.txt"], "a member"
				}
				onStep(t, func(s, k string) error {
					if s == step && k == key {
						return stop
					}
					return nil
				})
				if _, err := RunGC(context.Background(), e.d, e.pair, e.view, e.opts); !errors.Is(err, stop) {
					t.Fatalf("the sweep did not stop: %v", err)
				}
				e.wantRead(ref, want)
				tierStepDone = nil

				// Design §4's table: the place the row says and the roots that
				// hold the object, at this stop.
				place := ""
				if kind == "blob" {
					place, _ = e.place(hash)
				} else {
					place = e.packPlace(key)
				}
				wantPlace, wantHot := "hot", true
				if step == stepRecord || step == stepDelete {
					wantPlace = "cold"
				}
				if step == stepDelete {
					wantHot = false
				}
				if place != wantPlace {
					t.Errorf("stopped after %s: place = %s, want %s", step, place, wantPlace)
				}
				e.wantAt(key, wantHot, true)

				// Later sweeps: finish, then take the spare copy past the grace.
				for range 3 {
					e.fakeNow = e.fakeNow.Add(8 * 24 * time.Hour)
					s := e.gc()
					if s.BlobsMissingFlagged != 0 || s.PacksFlagged != 0 {
						t.Errorf("a stop after %s flagged: %+v", step, s)
					}
					e.wantRead(ref, want)
				}
				if h, c := stands(t, e.store, key), stands(t, e.cold, key); h == c {
					t.Errorf("after the later sweeps: hot=%t cold=%t, want exactly one copy", h, c)
				}
			})
		}
	}
}

// K8 — a corrupt cold copy never costs the hot one.
func TestColdK8CorruptColdCopy(t *testing.T) {
	for _, kind := range []string{"blob", "pack"} {
		t.Run(kind, func(t *testing.T) {
			e := newColdEnv(t)
			hash, key := e.blob("R1", 20, "the good bytes")
			ref, want := key, "the good bytes"
			if kind == "pack" {
				var refs map[string]string
				key, refs = e.pack(b1, 20, map[string]string{"one.txt": "good member"})
				ref, want = refs["one.txt"], "good member"
			}
			target := key
			onStep(t, func(s, k string) error {
				if s == stepCopy && k == target {
					writeFile(t, e.cold, k, []byte("rotten on the cold disk"))
				}
				return nil
			})
			s := e.gc()
			e.wantAt(target, true, false)
			if s.ColdErrors != 1 {
				t.Errorf("cold_errors = %d, want 1", s.ColdErrors)
			}
			if kind == "blob" {
				if place, _ := e.place(hash); place != "hot" || e.flag(hash) != 0 {
					t.Errorf("row: place=%s flag=%d, want hot and unflagged", place, e.flag(hash))
				}
			} else if e.packPlace(target) != "hot" || e.packFlag(target) != 0 {
				t.Errorf("pack row: place=%s flag=%d", e.packPlace(target), e.packFlag(target))
			}
			e.wantRead(ref, want)
		})
	}
}

// K9 — a corrupt hot copy is flagged, not moved.
func TestColdK9CorruptHotCopy(t *testing.T) {
	for _, kind := range []string{"blob", "pack"} {
		t.Run(kind, func(t *testing.T) {
			e := newColdEnv(t)
			hash, key := e.blob("R1", 20, "what the key names")
			if kind == "pack" {
				key, _ = e.pack(b1, 20, map[string]string{"one.txt": "good member"})
			}
			writeFile(t, e.store, key, []byte("rotten on the hot disk"))
			s := e.gc()
			e.wantAt(key, true, false)
			if s.ColdErrors != 1 {
				t.Errorf("cold_errors = %d, want 1", s.ColdErrors)
			}
			if kind == "blob" {
				if place, _ := e.place(hash); place != "hot" || e.flag(hash) == 0 {
					t.Errorf("row: place=%s flag=%d, want hot and flagged", place, e.flag(hash))
				}
			} else if e.packPlace(key) != "hot" || e.packFlag(key) == 0 {
				t.Errorf("pack row: place=%s flag=%d", e.packPlace(key), e.packFlag(key))
			}
		})
	}
}

// K10 — a read between copy and record keeps the object hot.
func TestColdK10ReadDuringTheMove(t *testing.T) {
	for _, kind := range []string{"blob", "pack"} {
		t.Run(kind, func(t *testing.T) {
			e := newColdEnv(t)
			hash, key := e.blob("R1", 20, "read mid-move")
			if kind == "pack" {
				key, _ = e.pack(b1, 20, map[string]string{"one.txt": "m"})
			}
			onStep(t, func(s, k string) error {
				if s == stepVerify && k == key {
					now := e.fakeNow.Unix()
					e.exec(`UPDATE blobs SET last_accessed_at = ? WHERE hash = ?`, now, hash)
					e.exec(`UPDATE raw_packs SET last_accessed_at = ? WHERE storage_key = ?`, now, key)
				}
				return nil
			})
			s := e.gc()
			e.wantAt(key, true, false)
			if s.ColdErrors != 0 {
				t.Errorf("cold_errors = %d", s.ColdErrors)
			}
			if kind == "blob" {
				if place, _ := e.place(hash); place != "hot" {
					t.Errorf("place = %s", place)
				}
			} else if e.packPlace(key) != "hot" {
				t.Errorf("pack place = %s", e.packPlace(key))
			}
		})
	}
}

// restoreHot turns rows back to what a database restored from before the
// moves says.
func (e *coldEnv) restoreHot() {
	e.exec(`UPDATE blobs SET place = 'hot', placed_at = 0`)
	e.exec(`UPDATE raw_packs SET place = 'hot', placed_at = 0`)
}

// A stopped pass left both copies. A whole cold one is recorded and never
// written over, although the hot one rotted meanwhile, and it stays when the
// record is refused; a rotten cold one is copied again.
func TestReviewRottenHotOverGoodCold(t *testing.T) {
	const good = "the good bytes"
	const moved, readFirst, rottenCold = "moved", "read before the record", "rotten cold copy"
	for _, kind := range []string{"blob", "pack"} {
		for _, cell := range []string{moved, readFirst, rottenCold} {
			t.Run(kind+"/"+cell, func(t *testing.T) {
				e := newColdEnv(t)
				e.noExpiry()
				// The clock here runs ahead of the files' own times: without
				// this the night-old leftover would already be past the grace
				// window, where the leftover delete asks only whether the named
				// copy exists.
				e.opts.GraceDays = 1000
				hash, key := e.blob("R1", 20, good)
				ref := key
				if kind == "pack" {
					var refs map[string]string
					key, refs = e.pack(b1, 20, map[string]string{"one.txt": good})
					ref = refs["one.txt"]
				}
				stop := errors.New("the process dies here")
				onStep(t, func(s, k string) error {
					if s == stepCopy && k == key {
						return stop
					}
					return nil
				})
				if _, err := RunGC(context.Background(), e.d, e.pair, e.view, e.opts); !errors.Is(err, stop) {
					t.Fatalf("the sweep did not stop: %v", err)
				}
				e.wantAt(key, true, true)
				whole := fileBytes(t, e.cold, key)
				rotten := e.store
				if cell == rottenCold {
					rotten = e.cold
				}
				writeFile(t, rotten, key, []byte("rotten on the disk"))
				onStep(t, func(s, k string) error {
					if cell == readFirst && s == stepVerify && k == key {
						now := e.fakeNow.Unix()
						e.exec(`UPDATE blobs SET last_accessed_at = ? WHERE hash = ?`, now, hash)
						e.exec(`UPDATE raw_packs SET last_accessed_at = ? WHERE storage_key = ?`, now, key)
					}
					return nil
				})

				s := e.gc()

				if !stands(t, e.cold, key) || !bytes.Equal(fileBytes(t, e.cold, key), whole) {
					t.Fatal("no good copy stands in the cold root")
				}
				if cell == readFirst {
					return // the row stays hot; the good copy stands beside it
				}
				e.wantAt(key, false, true)
				e.wantRead(ref, good)
				if s.ColdErrors != 0 || s.BlobsMissingFlagged != 0 || s.PacksFlagged != 0 {
					t.Errorf("errors=%d flagged blobs=%d packs=%d", s.ColdErrors, s.BlobsMissingFlagged, s.PacksFlagged)
				}
			})
		}
	}
}

// K12 — the second look: row hot, object only cold.
func TestColdK12SecondLook(t *testing.T) {
	for _, age := range []string{"young for the pass", "met by the tier pass first"} {
		t.Run(age, func(t *testing.T) {
			e := newColdEnv(t)
			hash, key := e.blob("R1", 20, "only cold")
			pkey, refs := e.pack(b1, 20, map[string]string{"one.txt": "cold member"})
			e.gc()
			e.restoreHot()
			if age == "young for the pass" {
				e.view.ColdAfterDays = 400
			}
			e.wantRead(key, "only cold")
			e.wantRead(refs["one.txt"], "cold member")
			if e.flag(hash) != 0 || e.packFlag(pkey) != 0 {
				t.Fatal("the second look flagged")
			}
			s := e.gc()
			e.wantAt(key, false, true)
			e.wantAt(pkey, false, true)
			if place, _ := e.place(hash); place != "cold" || e.packPlace(pkey) != "cold" {
				t.Errorf("places: blob %s pack %s, want cold", place, e.packPlace(pkey))
			}
			if s.BlobsMissingFlagged != 0 || s.PacksFlagged != 0 || s.BlobsDeleted != 0 || s.PacksDeleted != 0 {
				t.Errorf("summary: %+v", s)
			}
		})
	}
}

// K13 — missing in both roots flags once, also before the first move.
func TestColdK13MissingInBothRoots(t *testing.T) {
	for _, moved := range []bool{false, true} {
		name := "before the first move"
		if moved {
			name = "after a move"
		}
		t.Run(name, func(t *testing.T) {
			e := newColdEnv(t)
			if moved {
				e.blob("R0", 20, "another object")
				e.gc()
			}
			hash, key := e.blob("R1", 3, "gone for good")
			if err := e.store.Delete(context.Background(), key); err != nil {
				t.Fatal(err)
			}
			if _, err := e.read(key); !errors.Is(err, storage.ErrNotFound) {
				t.Fatalf("read = %v, want not found", err)
			}
			first := e.flag(hash)
			if first == 0 {
				t.Fatal("the read flagged nothing")
			}
			_, _ = e.read(key)
			if e.flag(hash) != first {
				t.Error("a second read wrote the flag again")
			}
			e.exec(`UPDATE blobs SET missing_at = 0 WHERE hash = ?`, hash)
			if s := e.gc(); s.BlobsMissingFlagged != 1 || e.flag(hash) == 0 {
				t.Errorf("the sweep: flagged=%d", s.BlobsMissingFlagged)
			}
		})
	}
	t.Run("a cold row", func(t *testing.T) {
		e := newColdEnv(t)
		hash, key := e.blob("R1", 20, "gone from the cold disk")
		e.gc()
		if err := e.cold.Delete(context.Background(), key); err != nil {
			t.Fatal(err)
		}
		if _, err := e.read(key); !errors.Is(err, storage.ErrNotFound) || e.flag(hash) == 0 {
			t.Fatalf("read = %v, flag = %d, want not found and flagged", err, e.flag(hash))
		}
		e.exec(`UPDATE blobs SET missing_at = 0 WHERE hash = ?`, hash)
		if s := e.gc(); s.BlobsMissingFlagged != 1 || e.flag(hash) == 0 {
			t.Errorf("the sweep: flagged=%d", s.BlobsMissingFlagged)
		}
	})
}

// wantUntouched asserts an unavailable cold root: reads answer an error,
// the sweep flags nothing, moves nothing and changes no cold row.
func (e *coldEnv) wantUntouched(st storage.Storage, hash, pkey, ref string) {
	e.t.Helper()
	r := blobstore.NewReader(st, e.d)
	for _, k := range []string{storage.BlobKey(model.DefaultOrgID, hash), ref} {
		_, err := r.Get(context.Background(), k)
		if !errors.Is(err, storage.ErrColdUnavailable) || errors.Is(err, storage.ErrNotFound) {
			e.t.Errorf("read %s = %v, want the cold-unavailable error", k, err)
		}
	}
	_, fresh := e.blob("R9", 20, "uploaded while away")
	s, err := RunGC(context.Background(), e.d, st, e.view, e.opts)
	if err != nil {
		e.t.Fatal(err)
	}
	if s.BlobsMissingFlagged != 0 || s.PacksFlagged != 0 || s.ColdMovedBlobs != 0 || s.BlobsDeleted != 0 || s.PacksDeleted != 0 {
		e.t.Errorf("summary with the root away: %+v", s)
	}
	if place, _ := e.place(hash); place != "cold" || e.packPlace(pkey) != "cold" || e.flag(hash) != 0 || e.packFlag(pkey) != 0 {
		e.t.Error("a cold row changed while its root was away")
	}
	e.wantAt(fresh, true, false)
}

// K14 — an empty or unset cold root flags nothing and is left alone.
func TestColdK14RootAway(t *testing.T) {
	seed := func(t *testing.T) (*coldEnv, string, string, string) {
		e := newColdEnv(t)
		hash, _ := e.blob("R1", 20, "on the cold disk")
		pkey, refs := e.pack(b1, 20, map[string]string{"one.txt": "cold member"})
		e.gc()
		return e, hash, pkey, refs["one.txt"]
	}
	t.Run("an unmounted disk", func(t *testing.T) {
		e, hash, pkey, ref := seed(t)
		parked := e.coldDir + "-parked"
		if err := os.Rename(e.coldDir, parked); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(e.coldDir, 0o700); err != nil {
			t.Fatal(err)
		}
		e.wantUntouched(e.pair, hash, pkey, ref)
		if err := os.RemoveAll(e.coldDir); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(parked, e.coldDir); err != nil {
			t.Fatal(err)
		}
		e.wantRead(storage.BlobKey(model.DefaultOrgID, hash), "on the cold disk")
		e.wantRead(ref, "cold member")
	})
	t.Run("the setting unset, then the objects copied back", func(t *testing.T) {
		e, hash, pkey, ref := seed(t)
		hotOnly, err := storage.OpenPair("fs://"+e.store.Root(), "", storage.OpenOptions{})
		if err != nil {
			t.Fatal(err)
		}
		e.wantUntouched(hotOnly, hash, pkey, ref)

		key := storage.BlobKey(model.DefaultOrgID, hash)
		writeFile(t, e.store, key, fileBytes(t, e.cold, key))
		writeFile(t, e.store, pkey, fileBytes(t, e.cold, pkey))
		s, err := RunGC(context.Background(), e.d, hotOnly, e.view, e.opts)
		if err != nil {
			t.Fatal(err)
		}
		if place, _ := e.place(hash); place != "hot" || e.packPlace(pkey) != "hot" {
			t.Errorf("places after the copy back: blob %s pack %s (corrected=%d)", place, e.packPlace(pkey), s.ColdPlacesCorrected)
		}
		r := blobstore.NewReader(hotOnly, e.d)
		for _, k := range []string{key, ref} {
			rc, err := r.Get(context.Background(), k)
			if err != nil {
				t.Errorf("read %s: %v", k, err)
				continue
			}
			_ = rc.Close()
		}
	})
}

// swapColdRoot parks the cold root and leaves an empty directory, as a lost
// mount does; the answer puts the disk back.
func (e *coldEnv) swapColdRoot() (remount func()) {
	e.t.Helper()
	parked, under := e.coldDir+"-parked", e.coldDir+"-under"
	must := func(err error) {
		e.t.Helper()
		if err != nil {
			e.t.Fatal(err)
		}
	}
	must(os.Rename(e.coldDir, parked))
	must(os.MkdirAll(e.coldDir, 0o700))
	return func() {
		e.t.Helper()
		must(os.Rename(e.coldDir, under))
		must(os.Rename(parked, e.coldDir))
	}
}

// K14 — the disk goes away while the sweep runs: the marker read at its
// start is no evidence at its end, so nothing is flagged; and a move that
// would land in the empty mount point is not recorded.
func TestColdK14RootLostDuringTheSweep(t *testing.T) {
	t.Run("the object sweeps flag nothing", func(t *testing.T) {
		e := newColdEnv(t)
		hash, _ := e.blob("R1", 20, "on the cold disk")
		pkey, refs := e.pack(b1, 20, map[string]string{"one.txt": "cold member"})
		e.gc()
		e.blob("R2", 20, "the second sweep's one move")
		remount := func() {}
		onStep(t, func(s, _ string) error {
			if s == stepDelete {
				remount = e.swapColdRoot()
			}
			return nil
		})
		s := e.gc()
		tierStepDone = nil
		if s.BlobsMissingFlagged != 0 || s.PacksFlagged != 0 || e.flag(hash) != 0 || e.packFlag(pkey) != 0 {
			t.Errorf("flagged with the cold root gone: blobs=%d packs=%d", s.BlobsMissingFlagged, s.PacksFlagged)
		}
		remount()
		e.wantRead(refs["one.txt"], "cold member")
	})
	t.Run("no later move is recorded", func(t *testing.T) {
		e := newColdEnv(t)
		_, first := e.blob("R1", 30, "moved while mounted")
		hash, second := e.blob("R2", 20, "due after the mount was lost")
		remount := func() {}
		onStep(t, func(s, k string) error {
			if s == stepDelete && k == first {
				remount = e.swapColdRoot()
			}
			return nil
		})
		s := e.gc()
		tierStepDone = nil
		remount()
		e.wantAt(first, false, true)
		e.wantAt(second, true, false)
		if place, _ := e.place(hash); place != "hot" || s.ColdMovedBlobs != 1 || s.ColdErrors != 1 || s.ColdPending != 1 {
			t.Errorf("place=%s moved=%d errors=%d pending=%d", place, s.ColdMovedBlobs, s.ColdErrors, s.ColdPending)
		}
		e.wantRead(second, "due after the mount was lost")
	})
}

// K14 — the disk goes before a copy and is back before the record, just
// before or just after the read-back: the copy sits in the mount point, so
// the move must not be recorded.
func TestColdK14RootBackAroundTheCopy(t *testing.T) {
	for _, back := range []string{stepCopy, stepVerify} {
		t.Run("back after the "+back, func(t *testing.T) {
			e := newColdEnv(t)
			_, first := e.blob("R1", 30, "moved while mounted")
			_, second := e.blob("R2", 20, "copied while the mount was away")
			var remount func()
			putBack := func() {
				if remount != nil {
					remount()
					remount = nil
				}
			}
			onStep(t, func(s, k string) error {
				switch {
				case s == stepDelete && k == first:
					remount = e.swapColdRoot()
				case s == back && k == second:
					putBack()
				}
				return nil
			})
			e.gc()
			putBack() // a pass that ended before that step
			e.wantAt(second, true, false)
			e.wantRead(second, "copied while the mount was away")
		})
	}
}

// K14 — the disk goes between the record and the hot delete: the copy was
// read back on it, so it stands when the disk is back.
func TestColdK14RootLostAfterTheRecord(t *testing.T) {
	e := newColdEnv(t)
	hash, key := e.blob("R1", 20, "recorded, then the mount goes")
	remount := func() {}
	onStep(t, func(s, k string) error {
		if s == stepRecord && k == key {
			remount = e.swapColdRoot()
		}
		return nil
	})
	e.gc()
	remount()
	e.wantAt(key, false, true)
	if place, _ := e.place(hash); place != "cold" || e.flag(hash) != 0 {
		t.Errorf("place=%s flag=%d", place, e.flag(hash))
	}
	e.wantRead(key, "recorded, then the mount goes")
}

// K8 — a standing cold copy that cannot be read leaves its object hot and
// does not end the pass: a hot pack's leftover is never listed, so it would
// end the pass every night.
func TestColdK8UnreadableLeftover(t *testing.T) {
	e := newColdEnv(t)
	_, behind := e.blob("R2", 20, "behind it")
	pkey, refs := e.pack(b1, 28, map[string]string{"one.txt": "member"})
	writeFile(t, e.cold, pkey, fileBytes(t, e.store, pkey))
	e.refusing(&refusingStore{refuseRead: pkey})
	s := e.gc()
	e.wantAt(behind, false, true)
	e.wantAt(pkey, true, true)
	e.wantRead(refs["one.txt"], "member")
	if s.ColdErrors != 1 || s.ColdPending != 0 {
		t.Errorf("errors=%d pending=%d", s.ColdErrors, s.ColdPending)
	}
}

// K12 — a flag older than the sweep goes with the place's correction, also
// for a pack whose run had no cold row, so its cold prefix was not listed.
func TestColdK12OldFlagGoesWithThePlace(t *testing.T) {
	e := newColdEnv(t)
	hash, _ := e.blob("R1", 20, "only cold")
	pkey, _ := e.pack(b1, 20, map[string]string{"one.txt": "cold member"})
	e.gc()
	e.restoreHot()
	e.exec(`UPDATE blobs SET missing_at = ? WHERE hash = ?`, e.ago(1), hash)
	e.exec(`UPDATE raw_packs SET missing_at = ?`, e.ago(1))
	e.view.ColdAfterDays = 400
	s := e.gc()
	if e.flag(hash) != 0 || e.packFlag(pkey) != 0 || e.packPlace(pkey) != "cold" || s.PackFlagsCleared != 1 {
		t.Errorf("blob flag=%d pack flag=%d place=%s cleared=%d", e.flag(hash), e.packFlag(pkey), e.packPlace(pkey), s.PackFlagsCleared)
	}
}

// K15 — a cold hash uploaded again lands one hot write and stays hot.
func TestColdK15UploadedAgain(t *testing.T) {
	e := newColdEnv(t)
	e.noExpiry()
	body := "uploaded twice"
	hash, key := e.blob("R1", 20, body)
	// An old row with no live reference of its own times: only placed_at
	// can hold it hot.
	e.gc()
	door := blobstore.NewDoor(e.pair, e.d)
	verdict, err := door.Land(context.Background(), model.DefaultOrgID, hash, int64(len(body)), strings.NewReader(body), nil)
	if err != nil {
		t.Fatal(err)
	}
	if verdict.Registered {
		t.Fatal("a cold hash counted as registered")
	}
	if _, at := e.place(hash); at < time.Now().Add(-time.Hour).UnixMilli() {
		t.Fatalf("placed_at = %d, want the landing's time", at)
	}
	// The door stamps the real clock; the sweep's runs 400 days ahead.
	e.exec(`UPDATE blobs SET placed_at = ? WHERE hash = ?`, e.fakeNow.UnixMilli(), hash)
	e.wantAt(key, true, true)
	if place, _ := e.place(hash); place != "hot" {
		t.Fatalf("place = %s after the landing", place)
	}

	s := e.gc()
	e.wantAt(key, true, false) // the cold copy is past the grace window
	if place, _ := e.place(hash); place != "hot" || s.ColdMovedBlobs != 0 || s.ColdResiduesDeleted != 1 {
		t.Errorf("place=%s moved=%d residues=%d", place, s.ColdMovedBlobs, s.ColdResiduesDeleted)
	}
	e.wantRead(key, body)

	e.fakeNow = e.fakeNow.Add(15 * 24 * time.Hour)
	e.gc()
	e.wantAt(key, false, true) // a full age later it moves again
}

// K16 — a cleared flag keeps the place cold.
func TestColdK16ClearedFlagStaysCold(t *testing.T) {
	e := newColdEnv(t)
	hash, key := e.blob("R1", 20, "flagged and back")
	e.gc()
	e.exec(`UPDATE blobs SET missing_at = ? WHERE hash = ?`, e.ago(1), hash)
	s := e.gc()
	if place, _ := e.place(hash); place != "cold" || e.flag(hash) != 0 || s.BlobsFlagCleared != 1 {
		t.Errorf("place=%s flag=%d cleared=%d", place, e.flag(hash), s.BlobsFlagCleared)
	}
	e.wantRead(key, "flagged and back")
}

// K17 — the residue sweep keeps the last copy.
func TestColdK17LastCopyStays(t *testing.T) {
	for _, kind := range []string{"blob", "pack"} {
		t.Run(kind, func(t *testing.T) {
			e := newColdEnv(t)
			hash, key := e.blob("R1", 20, "the only copy")
			if kind == "pack" {
				key, _ = e.pack(b1, 20, map[string]string{"one.txt": "m"})
			}
			// The row says cold; the object stands in the hot root alone.
			e.exec(`UPDATE blobs SET place = 'cold' WHERE hash = ?`, hash)
			e.exec(`UPDATE raw_packs SET place = 'cold' WHERE storage_key = ?`, key)
			writeFile(t, e.cold, storage.ColdMarkerKey, []byte("x"))
			e.view.ColdAfterDays = 400

			s := e.gc()

			e.wantAt(key, true, false)
			if s.ColdResiduesDeleted != 0 {
				t.Errorf("residues deleted = %d", s.ColdResiduesDeleted)
			}
			if kind == "blob" {
				if place, _ := e.place(hash); place != "hot" {
					t.Errorf("place = %s, want hot", place)
				}
			} else if e.packPlace(key) != "hot" {
				t.Errorf("pack place = %s, want hot", e.packPlace(key))
			}
		})
	}
}

// refusingStore refuses one key's delete or read, every object's write, or
// the probe's.
type refusingStore struct {
	storage.Storage
	refuseDelete string
	refuseRead   string
	refusePut    bool
	refuseProbe  bool
	puts         int
}

func (f *refusingStore) Unwrap() storage.Storage { return f.Storage }

func (f *refusingStore) Delete(ctx context.Context, key string) error {
	if key == f.refuseDelete {
		return errors.New("injected: the cold root refused the delete")
	}
	return f.Storage.Delete(ctx, key)
}

func (f *refusingStore) GetStored(ctx context.Context, key string) (io.ReadCloser, error) {
	if key == f.refuseRead {
		return nil, errors.New("injected: input/output error")
	}
	return storage.GetStored(ctx, f.Storage, key)
}

func (f *refusingStore) PutStored(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	if f.refuseProbe && strings.HasPrefix(key, "tier/probe-") {
		return storage.Object{}, errors.New("injected: the probe cannot be written")
	}
	if f.refusePut && key != storage.ColdMarkerKey && !strings.HasPrefix(key, "tier/") {
		f.puts++
		return storage.Object{}, errors.New("injected: the cold disk is full")
	}
	return storage.StoredOr(f.Storage).PutStored(ctx, key, r)
}

func (f *refusingStore) GetRange(ctx context.Context, key string, off, n int64) ([]byte, error) {
	return storage.StoredOr(f.Storage).GetRange(ctx, key, off, n)
}

// refusing replaces the pair with one whose cold root refuses.
func (e *coldEnv) refusing(f *refusingStore) {
	f.Storage = storage.ColdOf(e.pair).Store()
	hot, err := storage.OpenPair("fs://"+e.store.Root(), "", storage.OpenOptions{})
	if err != nil {
		e.t.Fatal(err)
	}
	e.pair = storage.NewTiered(hot, f, "fs")
}

// K18 — deletion covers both roots; a cold delete that fails keeps the row.
func TestColdK18DeletionCoversBothRoots(t *testing.T) {
	t.Run("an expired cold blob and an unheld cold pack", func(t *testing.T) {
		e := newColdEnv(t)
		hash, key := e.blob("R1", 20, "to expire")
		pkey, _ := e.pack(b1, 20, map[string]string{"one.txt": "m"})
		e.gc()
		e.wantAt(key, false, true)
		e.wantAt(pkey, false, true)
		e.fakeNow = e.fakeNow.Add(40 * 24 * time.Hour) // past the attachment TTL
		e.gc()
		e.exec(`UPDATE blobs SET refcount = 0 WHERE hash = ?`, hash)
		e.exec(`DELETE FROM upload_files WHERE storage_key LIKE '%#%'`)
		e.gc()
		e.wantAt(key, false, false)
		e.wantAt(pkey, false, false)
		if n := e.count(`SELECT COUNT(*) FROM blobs WHERE hash = ?`, hash); n != 0 {
			t.Errorf("blob rows left: %d", n)
		}
		if n := e.count(`SELECT COUNT(*) FROM raw_packs`); n != 0 {
			t.Errorf("pack rows left: %d", n)
		}
	})
	t.Run("a run's death", func(t *testing.T) {
		e := newColdEnv(t)
		pkey, _ := e.pack(b1, 20, map[string]string{"one.txt": "m"})
		e.seedFloorFillers()
		e.gc()
		e.wantAt(pkey, false, true)
		e.fakeNow = e.fakeNow.Add(400 * 24 * time.Hour)
		s := e.gc()
		e.wantAt(pkey, false, false)
		if n := e.count(`SELECT COUNT(*) FROM raw_packs`); n != 0 || s.TestRunsDeleted == 0 {
			t.Errorf("pack rows left: %d, runs deleted: %d", n, s.TestRunsDeleted)
		}
	})
	t.Run("a cold delete that fails keeps the rows", func(t *testing.T) {
		e := newColdEnv(t)
		pkey, _ := e.pack(b1, 20, map[string]string{"one.txt": "m"})
		e.seedFloorFillers()
		e.gc()
		e.fakeNow = e.fakeNow.Add(400 * 24 * time.Hour)
		e.refusing(&refusingStore{refuseDelete: pkey})
		e.gc()
		e.wantAt(pkey, false, true)
		if n := e.count(`SELECT COUNT(*) FROM raw_packs`); n != 1 {
			t.Errorf("pack rows = %d, want the row kept", n)
		}
	})
	t.Run("a cold blob delete that fails keeps the row", func(t *testing.T) {
		e := newColdEnv(t)
		hash, key := e.blob("R1", 20, "stuck")
		e.gc()
		e.exec(`UPDATE attachments SET deleted_at = ?`, e.ago(1))
		e.exec(`UPDATE blobs SET refcount = 0`)
		e.fakeNow = e.fakeNow.Add(40 * 24 * time.Hour)
		e.refusing(&refusingStore{refuseDelete: key})
		s := e.gc()
		if n := e.count(`SELECT COUNT(*) FROM blobs WHERE hash = ?`, hash); n != 1 || s.ColdErrors == 0 {
			t.Errorf("blob rows = %d (cold_errors %d), want the row kept", n, s.ColdErrors)
		}
	})
	t.Run("a run holding a cold pack stands while the root is away", func(t *testing.T) {
		e := newColdEnv(t)
		e.pack(b1, 20, map[string]string{"one.txt": "m"})
		e.seedFloorFillers()
		e.gc()
		e.fakeNow = e.fakeNow.Add(400 * 24 * time.Hour)
		hotOnly, err := storage.OpenPair("fs://"+e.store.Root(), "", storage.OpenOptions{})
		if err != nil {
			t.Fatal(err)
		}
		s, err := RunGC(context.Background(), e.d, hotOnly, e.view, e.opts)
		if err != nil {
			t.Fatal(err)
		}
		if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 || s.RunsProjected != 0 {
			t.Errorf("run rows = %d, projected = %d", n, s.RunsProjected)
		}
		if n := e.count(`SELECT COUNT(*) FROM raw_packs`); n != 1 {
			t.Errorf("pack rows = %d", n)
		}
	})
}

// K19 — two spellings of one endpoint: the probe moves nothing and removes
// no copy, with and without an object to move.
func TestColdK19OneStoreTwoNames(t *testing.T) {
	for _, movable := range []bool{true, false} {
		name := "with an object to move"
		if !movable {
			name = "with nothing to move"
		}
		t.Run(name, func(t *testing.T) {
			e := newGCEnv(t, Ladder{}, nil)
			fake := fakes3.Start(t)
			t.Setenv("AWS_ACCESS_KEY_ID", "test")
			t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
			spell := func(endpoint string) string {
				return "s3://testorama?endpoint=" + url.QueryEscape(endpoint) + "&region=us-east-1&pathstyle=1"
			}
			pair, err := storage.OpenPair(spell(fake.URL()), spell(strings.Replace(fake.URL(), "127.0.0.1", "localhost", 1)), storage.OpenOptions{})
			if err != nil {
				t.Fatalf("open pair: %v", err)
			}
			c := &coldEnv{gcEnv: e, pair: pair}
			c.view.ColdAfterDays = 14
			c.noExpiry()
			if !movable {
				c.view.ColdAfterDays = 4000
			}
			_, hash := c.seedAccessRun("R1", 20, []byte("one store, two names"))
			c.seedBlobRow(hash, 20, 20)
			key := storage.BlobKey(model.DefaultOrgID, hash)
			if _, err := pair.Put(context.Background(), key, strings.NewReader("one store, two names")); err != nil {
				t.Fatal(err)
			}
			// A row that says cold beside the marker: without the probe the
			// sweep would take "the hot copy" as a leftover, which is the
			// object itself.
			s := c.gc()
			if !stands(t, pair, key) {
				t.Fatal("the object was deleted")
			}
			if s.ColdMovedBlobs != 0 || s.ColdResiduesDeleted != 0 || s.BlobsMissingFlagged != 0 {
				t.Errorf("summary: %+v", s)
			}
			c.exec(`UPDATE blobs SET place = 'cold' WHERE hash = ?`, hash)
			if _, err := storage.StoredOr(storage.ColdOf(pair).Store()).PutStored(context.Background(), storage.ColdMarkerKey, strings.NewReader("m")); err != nil {
				t.Fatal(err)
			}
			c.fakeNow = c.fakeNow.Add(10 * 24 * time.Hour) // past the grace, short of the result rows' TTL
			s = c.gc()
			if !stands(t, pair, key) {
				t.Fatal("the object was deleted as its own leftover")
			}
			if s.ColdResiduesDeleted != 0 {
				t.Errorf("residues deleted = %d", s.ColdResiduesDeleted)
			}
		})
	}
}

// K19 — a probe that cannot be written proves nothing: no move and no
// leftover's delete, while the deletions that are due still cover both roots.
func TestColdK19ProbeNotWritten(t *testing.T) {
	e := newColdEnv(t)
	e.noExpiry()
	_, spare := e.blob("R1", 20, "cold, with a hot leftover")
	due, dueKey := e.blob("R2", 20, "cold and due")
	e.gc()
	writeFile(t, e.store, spare, []byte("cold, with a hot leftover"))
	e.exec(`UPDATE attachments SET deleted_at = ? WHERE hash = ?`, e.ago(2), due)
	e.exec(`UPDATE blobs SET refcount = 0 WHERE hash = ?`, due)
	_, fresh := e.blob("R3", 20, "due to move")
	e.refusing(&refusingStore{refuseProbe: true})

	s := e.gc()

	e.wantAt(fresh, true, false)
	e.wantAt(spare, true, true)
	e.wantAt(dueKey, false, false)
	if s.ColdMovedBlobs != 0 || s.ColdResiduesDeleted != 0 || s.ColdErrors != 1 || s.BlobsDeleted != 1 {
		t.Errorf("moved=%d residues=%d errors=%d deleted=%d", s.ColdMovedBlobs, s.ColdResiduesDeleted, s.ColdErrors, s.BlobsDeleted)
	}

	// The probe written again: the move and the leftover's delete resume.
	e.open()
	s = e.gc()
	e.wantAt(fresh, false, true)
	e.wantAt(spare, false, true)
	if s.ColdMovedBlobs != 1 || s.ColdResiduesDeleted != 1 {
		t.Errorf("after the probe is back: moved=%d residues=%d", s.ColdMovedBlobs, s.ColdResiduesDeleted)
	}
}

// K21 — the dry run reports K1's counts and bytes and writes nothing.
func TestColdK21DryRun(t *testing.T) {
	e := newColdEnv(t)
	hash, key := e.blob("R1", 20, "dry")
	pkey, _ := e.pack(b1, 20, map[string]string{"one.txt": "m"})
	e.opts.DryRun = true
	s := e.gc()
	if s.ColdMovedBlobs != 2 || s.ColdMovedPacks != 1 || s.ColdMovedBlobBytes == 0 || s.ColdMovedPackBytes == 0 {
		t.Errorf("summary: %+v", s)
	}
	e.wantAt(key, true, false)
	e.wantAt(pkey, true, false)
	if place, at := e.place(hash); place != "hot" || at != 0 || e.packPlace(pkey) != "hot" {
		t.Errorf("a row changed: %s %d %s", place, at, e.packPlace(pkey))
	}
	if objs, err := e.cold.List(context.Background(), ""); err != nil || len(objs) != 0 {
		t.Errorf("the cold root holds %d objects (%v)", len(objs), err)
	}
}

// K22 — the hour's bound, and a cold root that fails every write.
func TestColdK22Bounds(t *testing.T) {
	t.Run("the hour", func(t *testing.T) {
		e := newColdEnv(t)
		_, k1 := e.blob("R1", 20, "first")
		e.blob("R2", 20, "second")
		e.blob("R3", 20, "third")
		due, dueKey := e.blob("R4", 3, "due for deletion")
		e.exec(`UPDATE attachments SET deleted_at = ? WHERE hash = ?`, e.ago(2), due)
		e.exec(`UPDATE blobs SET refcount = 0 WHERE hash = ?`, due)
		clock := e.fakeNow
		e.opts.Now = func() time.Time { return clock }
		onStep(t, func(s, _ string) error {
			if s == stepDelete {
				clock = clock.Add(2 * time.Hour)
			}
			return nil
		})
		s := e.gc()
		if s.ColdMovedBlobs != 1 || s.ColdPending != 2 || s.BlobsDeleted != 1 {
			t.Errorf("moved=%d pending=%d deleted=%d", s.ColdMovedBlobs, s.ColdPending, s.BlobsDeleted)
		}
		e.wantAt(dueKey, false, false)
		_ = k1
	})
	t.Run("a cold root failing every write", func(t *testing.T) {
		e := newColdEnv(t)
		e.blob("R1", 20, "first")
		e.blob("R2", 20, "second")
		f := &refusingStore{refusePut: true}
		e.refusing(f)
		s := e.gc()
		if f.puts != 1 || s.ColdErrors != 1 || s.ColdPending != 2 || s.ColdMovedBlobs != 0 {
			t.Errorf("puts=%d errors=%d pending=%d moved=%d", f.puts, s.ColdErrors, s.ColdPending, s.ColdMovedBlobs)
		}
	})
}

// The cold listing fails: hot rows are swept as usual, no cold row is
// flagged, changed or deleted, and the summary counts the error.
func TestColdListingFailure(t *testing.T) {
	e := newColdEnv(t)
	hash, key := e.blob("R1", 20, "cold one")
	e.gc()
	due, dueKey := e.blob("R2", 3, "due")
	e.exec(`UPDATE attachments SET deleted_at = ? WHERE hash = ?`, e.ago(2), due)
	e.exec(`UPDATE blobs SET refcount = 0 WHERE hash = ?`, due)
	f := &failingList{Storage: storage.ColdOf(e.pair).Store()}
	hot, err := storage.OpenPair("fs://"+e.store.Root(), "", storage.OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	e.pair = storage.NewTiered(hot, f, "fs")
	s := e.gc()
	if s.ColdErrors == 0 || s.BlobsMissingFlagged != 0 || s.BlobsDeleted != 1 {
		t.Errorf("errors=%d flagged=%d deleted=%d", s.ColdErrors, s.BlobsMissingFlagged, s.BlobsDeleted)
	}
	e.wantAt(dueKey, false, false)
	e.wantAt(key, false, true)
	if place, _ := e.place(hash); place != "cold" {
		t.Errorf("place = %s", place)
	}
}

type failingList struct{ storage.Storage }

func (f *failingList) Unwrap() storage.Storage { return f.Storage }

func (f *failingList) List(context.Context, string) ([]storage.Object, error) {
	return nil, errors.New("injected: the cold root does not answer")
}

// The move on Postgres: the record's guard, the candidate scans and the
// sweep over two roots on the second dialect.
func TestPostgresColdTier(t *testing.T) {
	d := startPG(t)
	st, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatal(err)
	}
	e := coldOver(t, &gcEnv{t: t, d: d, store: st, fakeNow: time.Now().Add(400 * 24 * time.Hour),
		view: RetentionView{Global: DefaultLadder(), Projects: map[string]ProjectRetention{}}})
	now := e.fakeNow
	e.opts = GCOptions{Now: func() time.Time { return now }, MaxDeletesPerSec: 0}
	hash, key := e.blob("R1", 20, "on postgres")
	pkey, refs := e.pack(b1, 20, map[string]string{"one.txt": "pg member"})
	s := e.gc()
	if s.ColdMovedBlobs != 2 || s.ColdMovedPacks != 1 || s.ColdErrors != 0 {
		t.Fatalf("summary: %+v", s)
	}
	e.wantAt(key, false, true)
	e.wantAt(pkey, false, true)
	e.wantRead(key, "on postgres")
	e.wantRead(refs["one.txt"], "pg member")
	e.exec(`UPDATE blobs SET missing_at = ? WHERE hash = ?`, e.ago(1), hash)
	if s = e.gc(); s.BlobsFlagCleared != 1 || s.ColdErrors != 0 {
		t.Errorf("second sweep: %+v", s)
	}
}
