package offline

// export_packs_test.go — the export's pack clause (openspec
// add-ingest-batch-packs, task 5.1): the attachment copy opens a ref by its
// shape. The offline lane ingests unpacked (ruling 13), so a packed run
// reaches its export only from a packing server's data — staged here: the
// attachment's bytes moved into a pack in the scratch's store and index,
// its row repointed to the member, its blob object removed. The export
// still writes the attachment, by one ranged read through the Reader.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

func TestExportCopiesAPackedAttachment(t *testing.T) {
	s := bootFixture(t)
	ctx := context.Background()
	d := s.dbHandle()
	var id, hash, blobRef string
	var blobBytes []byte
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT id, hash, ref FROM attachments WHERE deleted_at IS NULL ORDER BY stored_at LIMIT 1`)).Scan(&id, &hash, &blobRef); err != nil {
		t.Fatalf("attachments row: %v", err)
	}
	rc, err := s.Store.Get(ctx, blobRef)
	if err != nil {
		t.Fatalf("the fixture's blob at %s: %v", blobRef, err)
	}
	blobBytes, _ = io.ReadAll(rc)
	_ = rc.Close()

	// The bytes move into a pack of the scratch's run (a packing server's
	// shape), the row names the member, the blob object goes.
	batch := "0123456789abcdef0123456789abcdef"
	pack, members, err := storage.EncodePack([]storage.PackInput{{Name: "shot.png", Version: 1, Content: blobBytes}}, storage.PackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	key := storage.PackKey(s.Project, s.TestRun, batch)
	if _, err := s.Store.PutStored(ctx, key, bytes.NewReader(pack)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at, completed_at) VALUES (?, ?, ?, ?, 0, 0, 1, 1)`),
		batch, model.DefaultOrgID, s.Project, s.TestRun); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, format_version, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, 1, 1, 1)`),
		batch, model.DefaultOrgID, s.Project, s.TestRun, key, hashOf(pack), len(pack)); err != nil {
		t.Fatal(err)
	}
	m := members[0]
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO raw_pack_members (pack_id, org_id, hash, frame_offset, frame_len, size, encoding) VALUES (?, ?, ?, ?, ?, ?, ?)`),
		batch, model.DefaultOrgID, m.Hash, m.Offset, m.FrameLen, m.Size, m.Encoding); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`UPDATE attachments SET ref = ? WHERE id = ?`), storage.PackRef(key, m.Hash), id); err != nil {
		t.Fatal(err)
	}
	if err := s.Store.Delete(ctx, blobRef); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.Store.Exists(ctx, blobRef); ok {
		t.Fatal("the blob object should be gone: only the member holds the bytes")
	}

	dst := filepath.Join(t.TempDir(), "site")
	if err := s.Export(ctx, dst); err != nil {
		t.Fatalf("export: %v", err)
	}
	exported := filepath.Join(dst, "data", "attachments")
	entries, err := os.ReadDir(exported)
	if err != nil {
		t.Fatalf("the export wrote no attachments dir: %v", err)
	}
	var found bool
	for _, e := range entries {
		b, rerr := os.ReadFile(filepath.Join(exported, e.Name())) //nolint:gosec // G304: the test's own export destination under its t.TempDir(), read back to compare (fix-lint-gosec, R-LG-4)
		if rerr != nil {
			t.Fatal(rerr)
		}
		if bytes.Equal(b, blobBytes) {
			found = true
		}
	}
	if !found {
		t.Fatalf("the packed attachment's bytes are not among the %d exported attachments: the copy must open the member's ref by its shape", len(entries))
	}
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
