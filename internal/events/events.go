// Package events defines the canonical event registry (spec 01 "Events
// emitted" — naming authority) and the outbox row shape. The outbox is
// persistence for later SSE resume / webhook replay (spec 05/07); this change
// only writes it, from the ingest service's batch transaction. Two view
// events (testrun.progress, project.activity) are NOT part of this set and
// never enter the outbox.
package events

import (
	"time"

	"github.com/burgdev/testorama/internal/ids"
)

// Event types written by the data plane (canonical names).
const (
	ProjectCreated  = "project.created"
	TestRunStarted  = "testrun.started"
	TestRunFinished = "testrun.finished" // reason: explicit|implicit-batch|heartbeat|timeout
	// TestRunUploadStarted fires when an upload lease is OPENED (NULL →
	// set; refreshes never re-emit — every batch would flood the outbox).
	// Payload: {uploading: true}. Lets live UIs flip a run to uploading
	// the moment its uploader session begins (openspec add-upload-lease).
	TestRunUploadStarted = "testrun.upload_started"
	ResultIngested       = "result.ingested"
	// BatchIngested (add-chunked-uploads, B5-06): one summary frame
	// per COMMITTED batch — {batch, files, results, counters} — so live
	// consumers track chunk-level progress without parsing one frame per
	// result. fix-b5-tier3's coalescing half: this is the ONLY ingest
	// progress frame on the SSE wire (the live tail and replay skip
	// result.ingested rows — internal/live); the per-result OUTBOX rows
	// stay for the direct tailers (triage consumer, notify router,
	// tracker plane).
	BatchIngested         = "batch.ingested"
	TestCaseFirstSeen     = "testcase.first_seen"
	TestCaseStatusChanged = "testcase.status_changed" // kind: regression|new_failure|recovered|flaky (canonical order, spec 01)
	AttachmentStored      = "attachment.stored"
	IngestQuarantine      = "ingest.quarantine"
	StorageDiskAlarm      = "storage.disk_alarm"
	TestRunClosedEvent    = "testrun.closed"
	JobFinished           = "job.finished" // background job registry (spec 09); payload carries outcome + duration + summary

	// Deletion & hiding (openspec add-deletion-hiding). Hidden entities
	// vanish from SSE: the live tail filters every frame of a hidden run.
	// Honesty note: the testrun.hidden/result.hidden events themselves
	// carry the now-hidden run's id, so the tail suppresses them too —
	// live UIs learn a run-hide from the action's HTTP response (or the
	// next refetch), not from a frame; the UNHIDE events do ride the
	// stream (their run is visible again). Resurrection is the ingest-
	// side auto-unhide of a hidden case seen in a NEW run (actor=system).
	TestRunHidden       = "testrun.hidden"
	TestRunUnhidden     = "testrun.unhidden"
	ResultHidden        = "result.hidden"
	ResultUnhidden      = "result.unhidden"
	TestCaseHidden      = "testcase.hidden"
	TestCaseUnhidden    = "testcase.unhidden"
	TestCaseResurrected = "testcase.resurrected"

	// Run-level artifacts (openspec add-run-artifacts): a global error /
	// global attachment row landed on the run (ingest *-globals.json, the
	// API route, or the testo CLI). Payload carries kind/name/hash + via.
	RunArtifactStored = "testrun.artifact_stored"

	// Retention pin rung (add-storage-analytics-retention): a pinned run
	// is exempt from the TTL sweep and quota enforcement; pin never
	// changes visibility, so these ride the stream like the unhide
	// events (the run's visibility did not change).
	TestRunPinned   = "testrun.pinned"
	TestRunUnpinned = "testrun.unpinned"

	// Marker frames for write paths that reshape a run's classic-grouped
	// tree (fix-pg2-markers): the tree-response cache's invalidation
	// clock is MAX(event_outbox.id) per run, so every committed
	// transaction that changes a run's tree shape leaves a run-scoped
	// row here. Neither type is in the notify router's closed
	// subscribable set (never routed); the SSE tail passes event types
	// through opaquely, so both are additive on every consumer plane.
	TestRunRepairApplied = "testrun.repair_applied" // ONE per repaired run per collapse pass; payload: reason/collapsed/cases
	ResultPurged         = "result.purged"          // one per quota rows-tier hard-deleted result; payload: resultId/via
)

// TestRunFinished reasons (normative set).
const (
	ReasonExplicit      = "explicit"
	ReasonImplicitBatch = "implicit-batch"
	ReasonHeartbeat     = "heartbeat"
	ReasonTimeout       = "timeout"
)

// Actor values: system | plugin:<name> | user:<id>.
const ActorSystem = "system"

// Event is one outbox row.
type Event struct {
	ID        string
	Type      string
	ProjectID string
	TestRunID string
	Actor     string
	Payload   map[string]any
	CreatedAt int64 // unix ms
}

// New builds an event with a time-ordered id and resolved actor.
func New(typ, projectID, testRunID string, payload map[string]any) Event {
	actor := ActorSystem
	if v, ok := payload["actor"].(string); ok && v != "" {
		actor = v
	}
	delete(payload, "actor")
	return Event{
		ID:        ids.NewEvent(),
		Type:      typ,
		ProjectID: projectID,
		TestRunID: testRunID,
		Actor:     actor,
		Payload:   payload,
		CreatedAt: time.Now().UnixMilli(),
	}
}
