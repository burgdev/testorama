// Per-result report synthesis (openspec: add-ui-complete): the dataset for
// exactly ONE result — the chosen attempt plus its retry chain — served at
// /testruns/{testRun}/result/{id}/ so the UI can open a single test's
// report in a pane without the suite-selection view.
//
// NO VIEWER FORK (design decision): the data shape is identical to a full
// testRun dataset — the derivation filters at synthesis. The tree carries
// one leaf, statistic counts one test, retries ride along as attempts of
// the same case, suite labels survive for breadcrumbs, and the testRun
// trend stays as honest testRun context.
package reports

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// ErrResultNotFound marks a result id absent from the testRun (or a testRun
// miss underneath — the handler answers the same 404 either way).
var ErrResultNotFound = fmt.Errorf("reports: result not found in testRun")

// ResultSnapshotFor derives the single-result snapshot on top of the
// memoized testRun snapshot (the SnapshotFor cache discipline applies
// unchanged: the freshness check is the testRun's ETag inputs, and the
// per-result derivation is a cheap in-memory filter — no second build).
//
// ETag: the testRun's inputs PLUS the result's own identity (id, seq,
// status, stop, duration, latest flag) — a new attempt of the same case
// moves the testRun stamp (result seq), and any counter change does too.
func (s *Synthesizer) ResultSnapshotFor(ctx context.Context, project, testRun, result string) (*Snapshot, error) {
	snap, err := s.SnapshotFor(ctx, project, testRun)
	if err != nil {
		return nil, err
	}
	return resultSnapshot(snap, result)
}

// resultSnapshot filters one testRun snapshot down to a result (exported
// test seam: the derivation itself must stay deterministic and cheap).
func resultSnapshot(snap *Snapshot, resultID string) (*Snapshot, error) {
	r, ok := snap.byID[resultID]
	if !ok {
		return nil, ErrResultNotFound
	}

	// The case's every attempt rides along (retry chain), ordered by seq —
	// the same order the testRun view shows attempts in.
	attempts := make([]ResultRow, 0, 2)
	for i := range snap.Results {
		if snap.Results[i].CaseID == r.CaseID {
			attempts = append(attempts, snap.Results[i])
		}
	}

	// Meta copy: counters describe the ONE test, the window describes the
	// attempt, the display name is the test's. Props stay shared (read-only
	// by convention — environment rendering only).
	meta := *snap.Meta
	meta.Total, meta.Passed, meta.Failed = 1, 0, 0
	meta.Broken, meta.Skipped, meta.Unknown, meta.Flaky = 0, 0, 0, 0
	switch r.Status {
	case "passed":
		meta.Passed = 1
	case "failed":
		meta.Failed = 1
	case "broken":
		meta.Broken = 1
	case "skipped":
		meta.Skipped = 1
	default:
		meta.Unknown = 1
	}
	if r.Flaky {
		meta.Flaky = 1
	}
	meta.StartedAt, meta.EndedAt = r.StartMs, r.StopMs
	meta.Title = firstNonEmpty(r.Name, r.CaseName, resultID)

	out := &Snapshot{
		Meta:       &meta,
		Results:    attempts,
		Latest:     []ResultRow{*r},
		byID:       map[string]*ResultRow{},
		retries:    map[string]int{},
		Trend:      snap.Trend,
		CaseHist:   map[string][]CaseHistoryItem{r.CaseID: snap.CaseHist[r.CaseID]},
		Policy:     snap.Policy,
		MetricRefs: snap.MetricRefs, // read-only share (slice2: pane + augmentation)
		partial:    snap.partial,    // refined below: only this case's attachments matter
		// fix-report-steps: the run-wide shared-fixture index rides along
		// read-only — the fade is a RUN property (≥2 results re-listing the
		// same window); deriving it from the attempts subset would un-mark
		// every shared fixture on the per-result doc the UI renders.
		sharedStageIdx: snap.sharedStageIdx,
		// The paired containers ride along the same way (openspec
		// add-allure2-container-ingest): the Set up and Tear down groups of
		// the per-result document are the testRun snapshot's own read.
		containers: snap.containers,
	}
	for i := range attempts {
		out.byID[attempts[i].ID] = &attempts[i]
		if !attempts[i].IsLatest {
			out.retries[attempts[i].CaseID]++
		}
	}

	// Honest degradation: partial only when THIS case lost a blob.
	out.partial = false
	for i := range attempts {
		for _, a := range attempts[i].Attachments {
			if a.Missing {
				out.partial = true
			}
		}
	}

	out.etag = etagForResult(snap.etag, r)
	return out, nil
}

// etagForResult folds the testRun stamp with the result's own inputs: the
// result id + attempt fingerprint. Any change that moves either side
// (testRun counters/case-stats via the testRun etag, this attempt's status,
// stop or duration via the fingerprint) produces a new entity tag.
func etagForResult(testRunETag string, r *ResultRow) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s|res|%s|%d|%s|%d|%d|%t", testRunETag, r.ID, r.Seq, r.Status, r.StopMs, r.DurationMs, r.IsLatest)
	return hex.EncodeToString(h.Sum(nil))[:20]
}

// AttachmentInfo is the results-attachment listing item: the row's
// metadata plus the honest missed flag (blob pruned/absent at build time)
// and the viewer URL the bytes stream from (strict inline allowlist,
// never active content from our origin — see routes_reports).
type AttachmentInfo struct {
	Name   string `json:"name"`
	Mime   string `json:"mime"`
	Size   int64  `json:"size"`
	Hash   string `json:"hash"`
	Missed bool   `json:"missed"`
	URL    string `json:"url"`
}

// AttachmentsFor lists one result's attachments from the memoized testRun
// snapshot (missed flags probed at build time — same caveat as the
// snapshot's: a retention prune after caching surfaces on the next
// stamp-moving change, and the URL itself degrades to the explicit
// placeholder, never fabricated bytes).
func (s *Synthesizer) AttachmentsFor(ctx context.Context, project, testRun, result string) ([]AttachmentInfo, error) {
	snap, err := s.SnapshotFor(ctx, project, testRun)
	if err != nil {
		return nil, err
	}
	r, ok := snap.byID[result]
	if !ok {
		return nil, ErrResultNotFound
	}
	out := make([]AttachmentInfo, 0, len(r.Attachments))
	for _, a := range r.Attachments {
		out = append(out, AttachmentInfo{
			Name:   a.Name,
			Mime:   a.Mime,
			Size:   a.Size,
			Hash:   a.Hash,
			Missed: a.Missing,
			// URL under the AWESOME style prefix (D0.4 relocated the
			// pre-namespace mount; data files answer under both styles — the
			// awesome prefix keeps these URLs on the vendored mount's contract).
			URL: "/testruns/" + testRun + "/report/awesome/data/attachments/" + a.Hash,
		})
	}
	return out, nil
}
