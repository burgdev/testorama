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
	ProjectCreated        = "project.created"
	TestRunStarted        = "testrun.started"
	TestRunFinished       = "testrun.finished" // reason: explicit|implicit-batch|heartbeat|timeout
	ResultIngested        = "result.ingested"
	TestCaseFirstSeen     = "testcase.first_seen"
	TestCaseStatusChanged = "testcase.status_changed" // kind: regression|new_failure|recovered|flaky (canonical order, spec 01)
	AttachmentStored      = "attachment.stored"
	IngestQuarantine      = "ingest.quarantine"
	StorageDiskAlarm      = "storage.disk_alarm"
	TestRunClosedEvent    = "testrun.closed"
	JobFinished           = "job.finished" // background job registry (spec 09); payload carries outcome + duration + summary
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
