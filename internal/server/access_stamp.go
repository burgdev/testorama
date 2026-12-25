package server

// THE STAMPING SEAM (openspec add-access-aware-retention, design §2.2):
// the closed list of call sites — the run-scoped GET family (each handler
// stamps where it resolves the run, BEFORE any cache branch can answer:
// a memoized snapshot, an ETag 304 and the finished-run cache all stamp;
// a miss or a refusal resolved nothing and stamps nothing) and the byte
// planes (the objects they serve beside the run: the blob row by (org,
// hash) for a blob-keyed ref, the pack row by the ref's key for a packed
// member). INTERNAL READS NEVER STAMP — the sweep's probes, the rebuild,
// the jobs, the health checks, the export/import planes and the computed
// path (the synthesis's reads) call none of these: anything not in the
// closed list never stamps, or everything would stay warm for ever.
//
// The recording call is IN-MEMORY ONLY (the recorder's touched set,
// flushed on the 60 s cadence and at Close): the read paths issue zero
// DB writes.

import (
	"context"

	"github.com/burgdev/testorama/internal/storage"
)

// stampRun records a run-scoped read: the run's access stamp (the
// testruns.last_accessed_at column, landed by the recorder's flush).
// Idempotent within a request — one request stamps the run once, whatever
// it reads (the touched set coalesces by key).
func (s *Server) stampRun(runID string) {
	if s.access == nil || runID == "" {
		return
	}
	s.access.TouchRun(runID)
}

// stampRef records a byte plane's object read: the blob row by (org,
// hash) for a blob-keyed ref ({org}/blobs/{hash} carries its own org —
// the tenancy layout), the pack row by the ref's key for a packed member
// (a pack is run-scoped; its stamp propagates to the run whose pack row
// it is). A ref of any other shape (a p/{project} path, a legacy flat
// blob key) resolves no object row and stamps nothing.
func (s *Server) stampRef(ref string) {
	if s.access == nil || ref == "" {
		return
	}
	if org, hash, ok := storage.BlobKeyParts(ref); ok {
		s.access.TouchBlob(org, hash)
		return
	}
	if packKey, _, ok := storage.PackRefParts(ref); ok {
		s.access.TouchPack(packKey)
	}
}

// stampBlob records a byte plane's blob read by the row's own key
// (org, hash) — the comment plane's lane, where the ref is not in hand
// but the row's org is the request's own (the write-org law: a write
// never stamps an empty org — a read follows the same key).
func (s *Server) stampBlob(org, hash string) {
	if s.access == nil || org == "" || hash == "" {
		return
	}
	s.access.TouchBlob(org, hash)
}

// FlushAccessStamps lands the touched set now (the recorder's merge
// flush, one transaction) — the test seam and the operator's doctor
// verb: a sweep run right after it sees every stamp the reads landed.
// Returns the recorder's flush error, if any (the entries stay for the
// next cadence).
func (s *Server) FlushAccessStamps(ctx context.Context) error {
	if s.access == nil {
		return nil
	}
	return s.access.Flush(ctx)
}
