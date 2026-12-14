// Report-snapshot artifact seam (add-ui-refactor D0, fed by add-remote-
// import D5): a testRun carrying an uploaded pre-generated report serves
// THAT artifact at the /testruns/{id}/report/ URL instead of the
// synthesized vendored mount. This file is the single resolution point —
// when the remote-import lane lands its artifact registry, only
// ReportArtifact below changes.
//
// Provisional link contract (zero migrations, existing tables): the
// testrun property `report_snapshot` names the snapshot's storage key
// (blobs/<sha256>), and the key MUST be registered in upload_files FOR
// THIS TESTRUN. The registry check is the ownership rule: storage keys are
// content-addressed and global, so a property alone would let a project-A
// uploader link another project's blob into their run and read it through
// the viewer mount. A property that fails the ownership check or whose
// blob is gone (retention) is a STALE link, never a silent fallback — the
// mount answers the explicit report-unavailable error with guidance.
package reports

import (
	"github.com/burgdev/testorama/internal/storage"

	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
)

// ReportSnapshotProp is the testrun property that links a run's uploaded
// report snapshot (value: the storage key of the snapshot zip).
const ReportSnapshotProp = "report_snapshot"

// ErrNoArtifact marks a testRun without a report-snapshot link (the
// synthesized vendored mount serves).
var ErrNoArtifact = errors.New("reports: no report snapshot artifact")

// ErrArtifactStale marks a snapshot link that fails validation (not
// registered for this testRun, or the blob is gone): an explicit error
// state, never a silent fallback to the synthesized viewer.
var ErrArtifactStale = errors.New("reports: report snapshot link is stale")

// ReportArtifact is one resolved snapshot link.
type ReportArtifact struct {
	Ref  string // storage key (blobs/<sha256> — content-addressed, immutable)
	Name string // download filename
}

// ReportArtifact resolves the testRun's report-snapshot link: property →
// upload_files ownership → blob existence. ErrNoArtifact when the run
// carries no link; ErrArtifactStale when the link fails validation.
func (s *Synthesizer) ReportArtifact(ctx context.Context, testRun string) (*ReportArtifact, error) {
	st := &store{db: s.db}
	meta, err := st.loadTestRun(ctx, "", testRun)
	if err != nil {
		return nil, err // ErrTestRunNotFound flows to the mount's miss path
	}
	ref := meta.Prop(ReportSnapshotProp)
	if ref == "" {
		return nil, ErrNoArtifact
	}
	var one int
	// optimize-db-schema: the ownership probe reads the LANDED rows only
	// (status != 'noop') so it seeks the partial uq_upload_files_version
	// (ix_upload_files_latest was dropped as redundant). Same answer by
	// construction: a noop shadow row always carries its ANCHOR row's
	// storage key (stagedFile.registryKey — the only noop writer), and the
	// anchor is a non-noop row of the same testrun, so any key a noop row
	// would witness is witnessed by a landed row too (pinned by
	// TestUploadNoopAnchorInvariant in internal/ingest).
	err = st.db.Read.QueryRowContext(ctx, st.db.Rebind(
		`SELECT 1 FROM upload_files WHERE testrun_id = ? AND storage_key = ? AND status != 'noop' LIMIT 1`),
		testRun, ref).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s is not registered for this testRun", ErrArtifactStale, ref)
	}
	if err != nil {
		return nil, fmt.Errorf("reports: snapshot ownership check: %w", err)
	}
	if s.blobs == nil {
		return nil, fmt.Errorf("%w: %s (no storage configured)", ErrArtifactStale, ref)
	}
	ok, err := s.blobs.Exists(ctx, ref)
	if err != nil {
		return nil, fmt.Errorf("reports: snapshot blob probe: %w", err)
	}
	if !ok {
		return nil, fmt.Errorf("%w: %s is pruned or missing from storage", ErrArtifactStale, ref)
	}
	return &ReportArtifact{Ref: ref, Name: "report-" + testRun + ".zip"}, nil
}

// ArtifactStream opens the snapshot blob for streaming (as-is download).
func (s *Synthesizer) ArtifactStream(ctx context.Context, art *ReportArtifact) (io.ReadCloser, error) {
	return s.blobs.Get(ctx, art.Ref)
}

// ArtifactHash extracts the content hash from a {org}/blobs/<sha256>
// key ("" for foreign key shapes — no ETag then, just no-store). Both
// the org-scoped tenancy layout and the legacy blobs/<sha256> shape
// parse (dev roots regenerate; old exports still read).
func ArtifactHash(ref string) string {
	if orgID, hash, ok := storage.BlobKeyParts(ref); ok {
		_ = orgID
		return hash
	}
	const prefix = "blobs/"
	if len(ref) == len(prefix)+64 && ref[:len(prefix)] == prefix {
		return ref[len(prefix):]
	}
	return ""
}
