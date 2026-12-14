package ingest

// defectstamp.go — the ingest-side half of the defect match-on-insert
// stamp (openspec add-defect-view-refactoring, DATA BUG B1). The triage
// domain owns every matching SEMANTIC (pattern overrides, computed
// fingerprints, the attach state machine); this file is only the SEAM:
// one interface + one attach point, mirroring pluginhooks.go's
// activation gate (nil = off, zero added work per batch beyond one nil
// check). internal/triage imports this package, so the dependency can
// only ever point THIS way — the server wires the implementation onto
// the service after construction (initTriage), never at NewService.

import (
	"context"
	"database/sql"
)

// DefectMatchInput carries one just-inserted failed/broken result to
// the defect matcher. Field-for-field the same shape the triage
// consumer's matchInput holds (spec 12 matching order): the matcher
// recomputes the fingerprint from these primitives inside the caller's
// transaction.
type DefectMatchInput struct {
	ProjectID, TestRunID, ResultID, CaseID string
	Status, Message, Trace, StableKey      string
	CreatedAt                              int64
}

// DefectMatcher resolves one failure against EXISTING defects inside
// the CALLER'S transaction — the same tx that inserted the result row
// (the durability law: test_results.defect_id and the
// defect_occurrences row commit atomically with the result, never on a
// consumer's later good graces). Implementations run the ATTACH tiers
// of the matching order only (pattern overrides, then computed
// fingerprint): on a full-confidence match they stamp the result and
// record the occurrence; on no match they return nil and the async
// consumer still mints suggestions (tiers 3/4 stay there). An error
// fails the batch — a half-stamped ingest is never committed.
//
// Implemented by *triage.Service (MatchFailureTx).
type DefectMatcher interface {
	MatchFailureTx(ctx context.Context, tx *sql.Tx, in DefectMatchInput) error
}

// AttachDefectMatcher wires (or with nil, detaches) the ingest-time
// defect stamp. Attach before serving traffic; the batch path reads the
// field once per result via defectMatcher().
func (s *Service) AttachDefectMatcher(m DefectMatcher) {
	s.defectMu.Lock()
	defer s.defectMu.Unlock()
	s.defectStamp = m
}

// defectMatcher snapshots the attached matcher (nil = stamp off).
func (s *Service) defectMatcher() DefectMatcher {
	s.defectMu.RLock()
	defer s.defectMu.RUnlock()
	return s.defectStamp
}
