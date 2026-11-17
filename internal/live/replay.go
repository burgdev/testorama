// Last-Event-ID resume (spec 05): replay id > Last-Event-ID from the
// outbox filtered by the session's topics; beyond the retained window the
// client gets a `resume: reset` signal and refetches state.
package live

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/burgdev/testorama/internal/events"
)

// ResumeReset is the SSE frame signalling an unrecoverable resume position.
// Data: {"action":"reset","reason":"..."} - clients must refetch state.
func ResumeResetFrame(reason string) Frame {
	return Frame{Event: "resume", Data: mustJSON(map[string]any{
		"action": "reset", "reason": reason,
	})}
}

// CheckResumeWindow reports whether lastEventID is older than the retained
// outbox window (reset required). An empty outbox with any client id also
// resets: everything that id referred to has been pruned.
func (m *Manager) CheckResumeWindow(ctx context.Context, lastEventID string) (bool, error) {
	if lastEventID == "" {
		return false, nil
	}
	var minID sql.NullString
	err := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
		`SELECT MIN(id) FROM event_outbox`)).Scan(&minID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if !minID.Valid {
		return true, nil // empty outbox: id predates everything we have
	}
	return lastEventID < minID.String, nil
}

// ReplayRow is one replayable outbox row.
type ReplayRow struct {
	ID, Type, ProjectID, TestRunID, Actor, Payload string
}

// Replay loads outbox rows after lastEventID (ascending), topic-filtered by
// the subscriber. The handler updates sub.since with the last sent id.
// Frames of HIDDEN runs are never replayed - the same NOT EXISTS filter
// the live tail applies (openspec add-deletion-hiding: hidden entities
// vanish from SSE on BOTH the live and the resume path; run-3 fix - the
// replay used to serve what the tail skipped).
func (m *Manager) Replay(ctx context.Context, sub *subscriber, lastEventID string) ([]Frame, error) {
	// FRAME COALESCING (fix-b5-tier3, B5-06): the replay applies the SAME
	// filter the live tail does — per-result result.ingested rows never ride
	// the wire, live or replayed. A reconnecting client must not receive the
	// per-result flood the moment it resumes (50k frames against the
	// 1,024-frame subscriber buffer was the overflow → resume:reset loop);
	// it gets the coalesced batch.ingested summaries whose ids advance past
	// every skipped row.
	rows, err := m.db.Read.QueryContext(ctx, m.db.Rebind(
		`SELECT id, event_type, project_id, testrun_id, actor, payload
			 FROM event_outbox e WHERE e.id > ?
			 AND event_type <> ?
			 AND (e.testrun_id = '' OR NOT EXISTS
			(SELECT 1 FROM testruns h WHERE h.id = e.testrun_id AND h.hidden = 1))
			 ORDER BY e.id LIMIT 5000`), lastEventID, events.ResultIngested)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var frames []Frame
	for rows.Next() {
		var e ReplayRow
		if err := rows.Scan(&e.ID, &e.Type, &e.ProjectID, &e.TestRunID, &e.Actor, &e.Payload); err != nil {
			return nil, err
		}
		f, ferr := e.frame()
		if ferr != nil {
			continue
		}
		if sub.matches(f) {
			frames = append(frames, f)
		}
	}
	return frames, rows.Err()
}

// frame converts an outbox row to its SSE wire frame (payload fields merged
// with type/project/testRun/actor routing context).
func (e ReplayRow) frame() (Frame, error) {
	data := payloadMap(e.Payload)
	data["type"] = e.Type
	if e.Actor != "" {
		data["actor"] = e.Actor
	}
	if e.ProjectID != "" {
		data["project"] = e.ProjectID
	}
	if e.TestRunID != "" {
		data["testrun"] = e.TestRunID
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return Frame{}, err
	}
	return Frame{ID: e.ID, Event: e.Type, Data: raw, ProjectID: e.ProjectID, TestRunID: e.TestRunID}, nil
}
