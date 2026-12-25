package blobstore

// THE PACK READ (openspec add-ingest-batch-packs, design §5, §6): the one
// dispatch seam every reader of a DB-sourced ref goes through. A ref names
// a pack member by the pack's key and the member's hash (storage.PackRef);
// the reader resolves it through the index — the member row by primary
// key — and issues ONE ranged read of exactly the frame, verifies the
// frame whole before any byte is served, and answers the original bytes.
//
// THE FAILURE PATH answers the storage's not-found when the pack object is
// gone, when the range is not inside the object's real size (a truncated or
// a replaced pack, an index that drifted), or when the frame fails
// verification — every caller's standing miss path — and flags the PACK
// (raw_packs.missing_at, one write between two clears) with one WARN
// naming the pack, its testRun and the operation. A ref whose member row
// the index no longer carries (a purged member) is a miss that flags
// nothing: its pack is whole. A pack of an unknown format version is an
// ERROR (storage.ErrPackVersion), never a miss, and flags nothing. A read
// that fails for any other reason — a cancelled context, a backend error —
// flows on and flags nothing. A flagged pack is not read again: no request
// is spent on a known-missing pack.
//
// THE HAND-OFF to the ledger's own flag (fix-storage-trust-registered-blobs,
// reader.go): that flag records a blob object's absence on the ledger row
// and is set by a blob-key read; this one records a pack's absence on the
// pack's row; a ledger row is never flagged by a packed read.

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// PackMember is one member's index row with its pack's: what a reader
// needs to open one member by range, and what the holds check, the
// landed-hash probe and the repoint read.
type PackMember struct {
	PackID        string
	StorageKey    string // the pack object's key
	ProjectID     string
	TestRunID     string
	FormatVersion int64
	MissingAt     int64  // unix ms when a packed read flagged the pack; 0 = whole
	Hash          string // sha256 hex of the ORIGINAL bytes
	FrameOffset   int64  // the frame's first byte
	FrameLen      int64  // the whole frame: header plus payload
	Size          int64  // the original bytes' length
	Encoding      string // storage.PackEncodingZstd or storage.PackEncodingRaw
	Place         string // the storage root that holds the pack (blobledger.PlaceHot or PlaceCold)
}

// Ref is the member's ref: the pack's key, then its hash.
func (m PackMember) Ref() string { return storage.PackRef(m.StorageKey, m.Hash) }

// Flagged reports whether a packed read flagged the pack.
func (m PackMember) Flagged() bool { return m.MissingAt != 0 }

// packQuerier is what the lookups need: a pool or a transaction.
type packQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

const packMemberColumns = `p.id, p.storage_key, p.project_id, p.testrun_id, p.format_version, p.missing_at,
	m.hash, m.frame_offset, m.frame_len, m.size, m.encoding, p.place`

func scanPackMember(sc interface{ Scan(dest ...any) error }) (PackMember, error) {
	var r PackMember
	err := sc.Scan(&r.PackID, &r.StorageKey, &r.ProjectID, &r.TestRunID, &r.FormatVersion, &r.MissingAt,
		&r.Hash, &r.FrameOffset, &r.FrameLen, &r.Size, &r.Encoding, &r.Place)
	return r, err
}

// PackMemberByRef resolves a pack ref to its member row and the pack's, by
// primary key (the pack's key is unique; (pack, hash) is the member's
// key). A ref of another shape is ok=false and no query; a ref whose
// member row the index no longer carries is ok=false and no error.
func PackMemberByRef(ctx context.Context, q packQuerier, rebind func(string) string, ref string) (PackMember, bool, error) {
	packKey, hash, ok := storage.PackRefParts(ref)
	if !ok {
		return PackMember{}, false, nil
	}
	row := q.QueryRowContext(ctx, rebind(`SELECT `+packMemberColumns+`
		FROM raw_pack_members m JOIN raw_packs p ON p.id = m.pack_id
		WHERE p.storage_key = ? AND m.hash = ?`), packKey, hash)
	r, err := scanPackMember(row)
	if errors.Is(err, sql.ErrNoRows) {
		return PackMember{}, false, nil
	}
	if err != nil {
		return PackMember{}, false, err
	}
	return r, true, nil
}

// PackMembersByHash lists every member row of a hash — in one testRun
// when testRunID is set, in the whole org otherwise — oldest pack first.
func PackMembersByHash(ctx context.Context, q packQuerier, rebind func(string) string, org, testRunID, hash string) ([]PackMember, error) {
	query := `SELECT ` + packMemberColumns + `
		FROM raw_pack_members m JOIN raw_packs p ON p.id = m.pack_id
		WHERE m.org_id = ? AND m.hash = ?`
	args := []any{org, hash}
	if testRunID != "" {
		query += ` AND p.testrun_id = ?`
		args = append(args, testRunID)
	}
	query += ` ORDER BY p.created_at, p.id`
	rows, err := q.QueryContext(ctx, rebind(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PackMember
	for rows.Next() {
		r, err := scanPackMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// FlagPackMissing flags a pack row: sets missing_at on an unflagged row.
// Reports whether it wrote — a flag is set, never cleared, by a read, and
// at most one write lands between two clears.
func FlagPackMissing(ctx context.Context, ex blobledger.Execer, rebind func(string) string, packKey string, now int64) (bool, error) {
	res, err := ex.ExecContext(ctx, rebind(
		`UPDATE raw_packs SET missing_at = ? WHERE storage_key = ? AND missing_at = 0`), now, packKey)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// OpenRef opens a stored address by its SHAPE over store with the pack
// index at d: a pack ref through the index and one ranged read (verified
// whole before a byte is answered; a failed read flags the pack); every
// other key through store.Get as before. The server's own store (Reader)
// carries this dispatch in its Get; a reader outside that store — the
// ingest service's read-backs — calls OpenRef directly. Both shapes open
// in the root their row names (tier.go).
func OpenRef(ctx context.Context, store storage.Storage, d *db.DB, ref string) (io.ReadCloser, error) {
	packKey, hash, ok := storage.PackRefParts(ref)
	if !ok {
		if org, h, isBlob := storage.BlobKeyParts(ref); isBlob {
			return openBlob(ctx, store, d, slog.Default(), ref, org, h)
		}
		return store.Get(ctx, ref)
	}
	content, err := readPackMember(ctx, store, d, slog.Default(), wallClock, packKey, hash, "open")
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(content)), nil
}

// ReadPackBytes answers a pack member's ORIGINAL bytes, verified; the
// failure path and the flag are readPackMember's.
func ReadPackBytes(ctx context.Context, store storage.Storage, d *db.DB, log *slog.Logger, packKey, hash, op string) ([]byte, error) {
	if log == nil {
		log = slog.Default()
	}
	return readPackMember(ctx, store, d, log, wallClock, packKey, hash, op)
}

// wallClock is the clock a reader outside the server's store reads.
func wallClock() int64 { return time.Now().UnixMilli() }

// readPackMember is the pack read: the index row, the format version, the
// flag's short-circuit, ONE ranged read of exactly the frame, and the
// verification — each failure answering exactly as the design's §6 says.
// The clock runs once per flag statement (a test counts them through it).
func readPackMember(ctx context.Context, store storage.Storage, d *db.DB, log *slog.Logger, now func() int64, packKey, hash, op string) ([]byte, error) {
	m, ok, err := PackMemberByRef(ctx, d.Read, d.Rebind, storage.PackRef(packKey, hash))
	if err != nil {
		return nil, fmt.Errorf("blobstore: pack index read %s: %w", packKey, err) // a DB error: evidence of nothing
	}
	if !ok {
		return nil, storage.ErrNotFound // a purged member: its pack is whole, nothing is flagged
	}
	if m.FormatVersion != storage.PackFormatVersion {
		return nil, fmt.Errorf("%w: pack %s is TPK%d, this build reads TPK%d (testRun %s)",
			storage.ErrPackVersion, packKey, m.FormatVersion, storage.PackFormatVersion, m.TestRunID)
	}
	if m.Flagged() {
		return nil, storage.ErrNotFound // a known-missing pack: no request is spent on it
	}
	rowCold := func() (bool, error) { return m.Place == blobledger.PlaceCold, nil }
	frame, err := readNamed(ctx, store, d, log, packKey, rowCold, func(s storage.Storage) ([]byte, error) {
		return storage.StoredOr(s).GetRange(ctx, packKey, m.FrameOffset, m.FrameLen)
	})
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			flagPack(ctx, d, log, m, op, "the ranged read answered not-found (the pack is gone, or the frame's range is not inside the object)", now())
			return nil, storage.ErrNotFound
		}
		return nil, err // a cancelled context, a backend error: not evidence
	}
	if int64(len(frame)) != m.FrameLen {
		flagPack(ctx, d, log, m, op, fmt.Sprintf("the ranged read returned %d bytes for the frame's %d", len(frame), m.FrameLen), now())
		return nil, storage.ErrNotFound
	}
	_, content, verr := storage.DecodeFrame(frame, hash)
	if verr != nil {
		if errors.Is(verr, storage.ErrPackFrame) {
			flagPack(ctx, d, log, m, op, "the frame failed verification: "+verr.Error(), now())
			return nil, storage.ErrNotFound
		}
		return nil, verr
	}
	return content, nil
}

// flagPack flags the pack once between two clears and logs one WARN
// naming the pack, its testRun and the operation.
func flagPack(ctx context.Context, d *db.DB, log *slog.Logger, m PackMember, op, reason string, now int64) {
	wrote, err := FlagPackMissing(ctx, d.Write, d.Rebind, m.StorageKey, now)
	if err != nil {
		log.Warn("blobstore: could not flag the pack", "pack", m.StorageKey, "testRunId", m.TestRunID, "err", err.Error())
		return
	}
	if wrote {
		log.Warn("blobstore: pack flagged missing (the report misses its live packed attachments until the sweep finds it back or a landing repoints them)",
			"pack", m.StorageKey, "testRunId", m.TestRunID, "op", op, "reason", reason)
	}
}

// repointPackedRefs moves the LIVE attachments and run-artifacts rows of
// the hash that name a member of a FLAGGED pack to ref (the landed copy),
// and reports how many moved. The flagged members are found through the
// index: a row's ref equals {pack key}/{hash} of a flagged pack.
func repointPackedRefs(ctx context.Context, ex blobledger.Execer, rebind func(string) string, org, hash, ref string) (int64, error) {
	const flaggedMember = `SELECT p.storage_key || '/' || m.hash FROM raw_pack_members m JOIN raw_packs p ON p.id = m.pack_id
		WHERE m.org_id = ? AND m.hash = ? AND p.missing_at != 0`
	var moved int64
	for _, stmt := range []string{
		`UPDATE attachments SET ref = ? WHERE org_id = ? AND hash = ? AND deleted_at IS NULL AND ref IN (` + flaggedMember + `)`,
		`UPDATE run_artifacts SET ref = ? WHERE org_id = ? AND hash = ? AND deleted_at IS NULL AND ref IN (` + flaggedMember + `)`,
	} {
		res, err := ex.ExecContext(ctx, rebind(stmt), ref, org, hash, org, hash)
		if err != nil {
			return moved, err
		}
		n, _ := res.RowsAffected()
		moved += n
	}
	return moved, nil
}

// PackMembersByKey lists a pack's members by the pack's storage key (the
// holds check and the manual delete read them).
func PackMembersByKey(ctx context.Context, q packQuerier, rebind func(string) string, packKey string) ([]PackMember, error) {
	rows, err := q.QueryContext(ctx, rebind(`SELECT `+packMemberColumns+`
		FROM raw_pack_members m JOIN raw_packs p ON p.id = m.pack_id
		WHERE p.storage_key = ?
		ORDER BY m.hash`), packKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PackMember
	for rows.Next() {
		r, err := scanPackMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
