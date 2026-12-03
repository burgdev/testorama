package triage

import (
	"context"
	"database/sql"

	"github.com/burgdev/testorama/internal/ids"
)

// Defect event types — names come from the canonical registry (spec 01
// "Events emitted": defect.created|updated|state_changed). Defined here,
// not in internal/events, to keep this change zero-touch on the shared
// registry file (the values are the registry's).
const (
	EventDefectCreated      = "defect.created"
	EventDefectUpdated      = "defect.updated"
	EventDefectStateChanged = "defect.state_changed"
)

// Actor values for system-driven actions (spec 01 actor grammar).
const ActorSystem = "system"

// emit writes one outbox row inside the caller's transaction, on the
// caller's context (the transaction was begun under it; the statement
// says so too). Ids come from a per-transaction sequencer so consumers
// replaying by id see exactly the order the transaction emitted (same
// discipline as ingest).
func emit(ctx context.Context, tx *sql.Tx, rebind func(string) string, seq *ids.EventSequencer, typ, projectID, testRunID, actor string, payload map[string]any) error {
	if actor == "" {
		actor = ActorSystem
	}
	raw, err := jsonMarshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, rebind(
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`),
		seq.Next(), typ, projectID, testRunID, actor, raw, nowMillis())
	return err
}

func nowMillis() int64 { return nowFunc().UnixMilli() }
