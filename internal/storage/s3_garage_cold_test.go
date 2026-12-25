package storage_test

// s3_garage_cold_test.go — the cold tier on Garage (openspec
// add-cold-storage-tier, K20): a pack and a framed blob move to a second
// bucket, and the ranged read of a cold member returns its bytes. Skips
// ONLY when no docker daemon answers.

import (
	"context"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

func TestColdK20Garage(t *testing.T) {
	endpoint := storage.GarageEndpoint(t)
	ctx := context.Background()
	spell := func(bucket string) string {
		return "s3://" + bucket + "?endpoint=" + url.QueryEscape(endpoint) + "&region=garage&pathstyle=1"
	}
	pair, err := storage.OpenPair(spell("testorama"), spell("testorama-cold"), storage.OpenOptions{})
	if err != nil {
		t.Fatalf("open pair: %v", err)
	}
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "cold.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	// One small attachment (into the pack) and one above the pack ceiling
	// (its own blob, compressible, so it is stored framed).
	small := "a small log line\n"
	large := strings.Repeat("a compressible line of a large log\n", 8000)
	result := `{"uuid":"9a0f6c3e-4444-4aaa-9001-000000000001","historyId":"h1","testCaseId":"c1","name":"r","fullName":"F.r","status":"failed","stage":"finished","start":1,"stop":2,` +
		`"attachments":[{"name":"small","source":"small-attachment.txt","type":"text/plain"},{"name":"large","source":"large-attachment.txt","type":"text/plain"}]}`
	svc := ingest.NewService(d, pair, ingest.Options{AutoCreateProjects: true, PackCeiling: 64 << 10})
	if _, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{Project: "cold", ExternalRef: "ci#cold", Files: []ingest.FileInput{
		{Name: "a-result.json", Content: []byte(result)},
		{Name: "small-attachment.txt", Content: []byte(small)},
		{Name: "large-attachment.txt", Content: []byte(large)},
	}}); aerr != nil {
		t.Fatalf("ingest: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE testruns SET lifecycle = 'finished'`); err != nil {
		t.Fatal(err)
	}
	refs := map[string]string{}
	rows, err := d.Read.QueryContext(ctx, `SELECT name, ref FROM attachments`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var name, ref string
		if err := rows.Scan(&name, &ref); err != nil {
			t.Fatal(err)
		}
		refs[name] = ref
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if !storage.IsPackRef(refs["small"]) || storage.IsPackRef(refs["large"]) {
		t.Fatalf("refs: %v, want a packed small and a blob large", refs)
	}

	later := time.Now().Add(20 * 24 * time.Hour)
	view := ops.RetentionView{Global: ops.DefaultLadder(), Projects: map[string]ops.ProjectRetention{}, ColdAfterDays: 14}
	s, err := ops.RunGC(ctx, d, pair, view, ops.GCOptions{Now: func() time.Time { return later }})
	if err != nil {
		t.Fatalf("gc: %v", err)
	}
	if s.ColdMovedPacks < 1 || s.ColdMovedBlobs < 1 || s.ColdErrors != 0 {
		t.Fatalf("summary: %+v", s)
	}
	cold := storage.ColdOf(pair).Store()
	for name, want := range map[string]string{"small": small, "large": large} {
		key := refs[name]
		if packKey, _, ok := storage.PackRefParts(key); ok {
			key = packKey
		}
		for root, st := range map[string]storage.Storage{"hot": pair, "cold": cold} {
			ok, err := st.Exists(ctx, key)
			if err != nil || ok != (root == "cold") {
				t.Errorf("%s in the %s bucket: %t, %v", name, root, ok, err)
			}
		}
		rc, err := blobstore.OpenRef(ctx, pair, d, refs[name])
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		got, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil || string(got) != want {
			t.Errorf("%s: %d bytes, %v; want %d", name, len(got), err, len(want))
		}
	}
}
