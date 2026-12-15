// Last-Event-ID resume (spec 05): replay id > Last-Event-ID from the
// outbox filtered by the session's topics; where the outbox cannot resume
// the id the client gets ONE frame — event name `resume:reset`, the one
// name every client acts on — and refetches state.
package live

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/burgdev/testorama/internal/events"
)

// ResumeReset is the SSE frame signalling an unrecoverable resume position.
// The EVENT NAME is the signal — `resume:reset`, the one name the web live
// store and the TUI's stream reader act on (the server wrote `resume` with
// an `action` discriminator from its first commit and no client ever
// handled it: fix-live-stream-resume-reset, part (c); the server IT pins
// the wire bytes and the cross-surface pin S3 reads all three sources).
// Data: {"action":"reset","reason":"..."}; no id line (it is never
// resumable, like the view-only frames).
func ResumeResetFrame(reason string) Frame {
	return Frame{Event: "resume:reset", Data: mustJSON(map[string]any{
		"action": "reset", "reason": reason,
	})}
}

// The sides a client's Last-Event-ID can fall on when the outbox cannot
// resume it — the reset frame's reason names the side.
const (
	// ResetNothingRetained: the outbox is empty; everything that id
	// referred to has been pruned.
	ResetNothingRetained = "no event is retained; refetch state"
	// ResetBelowOldest: the window overflowed past the id.
	ResetBelowOldest = "Last-Event-ID predates the retained event window; refetch state"
	// ResetAboveNewest: the server never issued an id above its newest
	// retained row — only a removed row (the outbox repair) or a restored
	// database puts a client there (fix-live-stream-resume-reset, part (a)).
	ResetAboveNewest = "Last-Event-ID is above the newest retained event; refetch state"
)

// CheckResumeWindow reports whether lastEventID can be resumed from the
// retained outbox window, and names the side when it cannot: the id is
// below the OLDEST retained event (the window overflowed past it), above
// the NEWEST retained event (an id the server never issued — retention
// removes from the bottom, the prune keeps the newest rows, so only a
// removed row or a restored database puts a client there), or nothing is
// retained. The reason is empty when no reset is due. An id equal to the
// newest resumes normally: nothing to replay, every live frame passes.
//
// Two seeks, not one statement: measured with EXPLAIN QUERY PLAN, MIN and
// MAX together scan the index while each alone is a one-seek SEARCH —
// sub-millisecond either way, so this takes the two seeks.
func (m *Manager) CheckResumeWindow(ctx context.Context, lastEventID string) (reset bool, reason string, err error) {
	if lastEventID == "" {
		return false, "", nil
	}
	var oldest sql.NullString
	if err := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
		`SELECT MIN(id) FROM event_outbox`)).Scan(&oldest); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, "", err
	}
	if !oldest.Valid {
		return true, ResetNothingRetained, nil // empty outbox: id predates everything we have
	}
	if lastEventID < oldest.String {
		return true, ResetBelowOldest, nil
	}
	var newest sql.NullString
	if err := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
		`SELECT MAX(id) FROM event_outbox`)).Scan(&newest); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, "", err
	}
	if !newest.Valid {
		return true, ResetNothingRetained, nil // the outbox emptied between the two reads
	}
	if lastEventID > newest.String {
		return true, ResetAboveNewest, nil
	}
	return false, "", nil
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
