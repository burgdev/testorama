package storage_test

// s3_garage_packs_test.go — the Garage leg's second half (openspec
// add-ingest-batch-packs, design §9 P14; the client's test): the measure's
// fixture ingested through the real service over a REAL Garage — the
// store behind the leg's counting proxy, compression on — lands 53 objects
// (49 packs, 4 blobs) where the earlier layout held one per file, with 53
// writes; a sample of members and every blob read back byte-identical by
// their rows through one ranged read each (M4 at the e2e: a per-file put
// restored). The earlier layout's count (ceiling 0) is logged beside it
// for the record, not asserted. Skips ONLY when no docker daemon answers.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

type garageFile struct {
	name  string
	bytes []byte
	kind  string
}

// garageFixture is design §9's fixture: 2,000 result files of about 2 KB,
// 400 attachments of 8 KB referenced by a result of their own batch, 4
// attachments of 200 KB, each attachment right after the result that
// declares it, chunked 50 files at a time (49 batches).
func garageFixture() (batches [][]ingest.FileInput, files []garageFile) {
	var flat []garageFile
	for i := 1; i <= 2000; i++ {
		var atts []map[string]string
		if i <= 400 {
			atts = append(atts, map[string]string{"name": "screenshot", "source": fmt.Sprintf("att-%d.png", i), "type": "image/png"})
		}
		if i <= 4 {
			atts = append(atts, map[string]string{"name": "archive", "source": fmt.Sprintf("big-%d.zip", i), "type": "application/zip"})
		}
		// One distinct, VALID result of about 2 KB: the padding rides in a
		// string field (a pad spliced before the closing brace once made
		// every result unparsable, and the object count hid it).
		doc := map[string]any{
			"uuid": fmt.Sprintf("9a0f6c3e-4444-4aaa-9001-%012d", i), "historyId": fmt.Sprintf("h%d", i), "testCaseId": fmt.Sprintf("c%d", i),
			"name": fmt.Sprintf("result %d", i), "fullName": fmt.Sprintf("F.r%d", i), "status": "passed", "stage": "finished", "start": 1, "stop": 2,
			"attachments": atts,
		}
		result, _ := json.Marshal(doc)
		if pad := 2048 - len(result); pad > 0 {
			doc["pad"] = strings.Repeat("p", pad)
			result, _ = json.Marshal(doc)
		}
		name := fmt.Sprintf("%04d-result.json", i)
		flat = append(flat, garageFile{name: name, bytes: result, kind: "result"})
		if i <= 400 {
			b := make([]byte, 8<<10)
			copy(b, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'})
			copy(b[8:], []byte(fmt.Sprintf("attachment-%d|", i)))
			for j := 24; j < len(b); j++ {
				b[j] = byte(i*7 + j%13)
			}
			flat = append(flat, garageFile{name: fmt.Sprintf("att-%d.png", i), bytes: b, kind: "small"})
		}
		if i <= 4 {
			b := make([]byte, 200<<10)
			copy(b, []byte{'P', 'K', 0x03, 0x04})
			for j := 4; j < len(b); j++ {
				b[j] = byte(i*11 + j%7)
			}
			flat = append(flat, garageFile{name: fmt.Sprintf("big-%d.zip", i), bytes: b, kind: "large"})
		}
	}
	for start := 0; start < len(flat); start += 50 {
		end := start + 50
		if end > len(flat) {
			end = len(flat)
		}
		var batch []ingest.FileInput
		for _, f := range flat[start:end] {
			batch = append(batch, ingest.FileInput{Name: f.name, Content: f.bytes})
		}
		batches = append(batches, batch)
	}
	return batches, flat
}

func garageHash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// TestP14GarageFixtureObjectCount: the client's test, on Garage.
func TestP14GarageFixtureObjectCount(t *testing.T) {
	endpoint := storage.GarageEndpoint(t)
	ctx := context.Background()
	batches, flat := garageFixture()
	if len(batches) != 49 {
		t.Fatalf("the fixture chunked into %d batches, want 49", len(batches))
	}
	byHash := map[string]garageFile{}
	for _, f := range flat {
		byHash[garageHash(f.bytes)] = f
	}

	run := func(project string, ceilingKB int) (storage.Storage, *storage.CountingProxy, *db.DB, string, int) {
		proxy := storage.NewCountingProxy(t, endpoint)
		st, err := storage.Open("s3://testorama?endpoint=" + url.QueryEscape(proxy.URL()) + "&region=garage&pathstyle=1")
		if err != nil {
			t.Fatalf("open the s3 store through the proxy: %v", err)
		}
		dir := t.TempDir()
		d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
		if err != nil {
			t.Fatalf("open db: %v", err)
		}
		t.Cleanup(func() { _ = d.Close() })
		svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true, PackCeiling: int64(ceilingKB) << 10})
		runID := ""
		for i, b := range batches {
			res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{Project: project, ExternalRef: "ci#garage", Files: b})
			if aerr != nil {
				t.Fatalf("batch %d: %d %s (%s)", i, aerr.Status, aerr.Message, aerr.Code)
			}
			runID = res.TestRunID
		}
		objs, err := st.List(ctx, "")
		if err != nil {
			t.Fatalf("list the bucket: %v", err)
		}
		return st, proxy, d, runID, len(objs)
	}

	st, proxy, d, runID, objects := run("packed", 64)
	if runID == "" {
		t.Fatal("no run id")
	}
	if objects != 53 {
		t.Fatalf("the bucket holds %d objects after the fixture, want 53 (49 packs + 4 blobs; the earlier layout held 2,404) (M4)", objects)
	}
	if puts := proxy.Count("PUT"); puts != 53 {
		t.Fatalf("%d PUTs through the proxy, want 53 (one per pack, one per large attachment)", puts)
	}
	if heads := proxy.Count("HEAD"); heads != 0 {
		t.Fatalf("%d HEADs on the write path, want none", heads)
	}
	// Every pack and blob object is one object: no object per file.
	packs, blobs := 0, 0
	objs, _ := st.List(ctx, "")
	for _, o := range objs {
		switch {
		case storage.IsPackKey(o.Key):
			packs++
		case strings.Contains(o.Key, "/blobs/"):
			blobs++
		default:
			t.Fatalf("an object that is neither a pack nor a blob: %s", o.Key)
		}
	}
	if packs != 49 || blobs != 4 {
		t.Fatalf("%d packs and %d blobs, want 49 and 4", packs, blobs)
	}
	// A sample of members and every blob read back byte-identical by their
	// rows through the seam (one ranged read each on a real Garage).
	for _, probe := range []struct {
		query string
		limit int
	}{
		{`SELECT storage_key FROM upload_files WHERE status != 'noop' ORDER BY filename LIMIT 60`, 60},
		{`SELECT ref FROM attachments WHERE size < 65536 ORDER BY hash LIMIT 60`, 60},
		{`SELECT ref FROM attachments WHERE size >= 65536 ORDER BY hash`, 4},
	} {
		rows, err := d.Read.QueryContext(ctx, d.Rebind(probe.query))
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for rows.Next() {
			var ref string
			if err := rows.Scan(&ref); err != nil {
				t.Fatal(err)
			}
			rc, err := blobstore.OpenRef(ctx, st, d, ref)
			if err != nil {
				t.Fatalf("open %s by range: %v", ref, err)
			}
			b, _ := io.ReadAll(rc)
			_ = rc.Close()
			want, ok := byHash[garageHash(b)]
			if !ok || !bytes.Equal(want.bytes, b) {
				t.Fatalf("the bytes at %s match no uploaded file", ref)
			}
			n++
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		_ = rows.Close()
		if n != probe.limit {
			t.Fatalf("%d rows read back for %s, want %d", n, probe.query, probe.limit)
		}
	}
	// Every result parsed and every attachment linked: 404 attachment rows
	// (400 small members, 4 blobs) — the composition the count alone can
	// hide (a broken fixture lands 53 by another road).
	var attRows, largeBlobs int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM attachments`).Scan(&attRows); err != nil {
		t.Fatal(err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM attachments WHERE size >= 65536 AND ref LIKE '%/blobs/%'`).Scan(&largeBlobs); err != nil {
		t.Fatal(err)
	}
	if attRows != 404 || largeBlobs != 4 {
		t.Fatalf("%d attachment rows (%d large blobs), want 404 (400 packed members, 4 blobs)", attRows, largeBlobs)
	}

	// The earlier layout's count, for the record (not asserted): the same
	// fixture with the ceiling off, one object per file — broken down by
	// prefix and by request, so the number can be read, not just quoted.
	// The baseline's own namespace only: the bucket still holds the first
	// run's packs, and the org's blob plane is shared by content (the 4
	// large blobs are the first run's objects, overwritten).
	st0, proxy0, d0, _, _ := run("unpacked", 0)
	rawObjs, _ := st0.List(ctx, "p/unpacked/")
	blobObjs, _ := st0.List(ctx, model.DefaultOrgID+"/blobs/")
	objects0 := len(rawObjs) + len(blobObjs)
	byPrefix := map[string]int{"raw": len(rawObjs), "blobs": len(blobObjs)}
	byMethod := map[string]int{}
	for _, r := range proxy0.Responses() {
		byMethod[strings.SplitN(r, " ", 2)[0]]++
	}
	var rawRows0 int
	_ = d0.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM upload_files WHERE status != 'noop'`).Scan(&rawRows0)
	t.Logf("the record: the earlier layout (ceiling 0) holds %d objects after the fixture (by prefix %v; %d registry rows) with %d PUT requests (%v by method); the packs hold %d objects with %d PUT requests",
		objects0, byPrefix, rawRows0, proxy0.Count("PUT"), byMethod, objects, proxy.Count("PUT"))
}
