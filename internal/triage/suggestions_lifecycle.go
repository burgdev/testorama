package triage

// suggestions_lifecycle.go: the queue row's own verbs (openspec
// fix-suggestion-lifecycle S3/S4). The suggestion stops being a
// read-only aggregate the UI decorates client-side and becomes an
// editable, dismissable, reopenable entity:
//
//   - DismissSuggestion ASKS: the caller names the mode. "future"
//     (the classic dismiss) makes the row sticky: it stays live in the
//     unique index, new failures bump it SILENTLY (dismissed_seen++),
//     an optional until-date resurfaces it on the failure that arrives
//     past it, and no until means "until a human reopens it". "run"
//     hides the row from exactly one run's scoped feed (the "dismiss
//     for this run" answer): the row itself stays open and keeps
//     counting, because other runs keep failing this shape.
//   - ReopenSuggestion flips a dismissed row back open (the quiet
//     counter's history stays visible: dismissed_seen is a record,
//     never a debt).
//   - PatchSuggestion edits the row: title (never a bare hash), the
//     persisted DRAFT pattern (retiring the client-only draft that
//     lived in one browser tab), a note, a pin. A confirm that creates
//     a defect picks the draft up as the born override.

import (
	"context"
	"database/sql"
	"fmt"
)

// Dismiss modes (the ask's two answers).
const (
	DismissFuture = "future" // stop surfacing this shape (optionally until a date)
	DismissRun    = "run"    // hide from this run's feed only; the row stays open
)

// DismissOptions is the dismiss ask's answer (fix-suggestion-lifecycle
// S3, the owner's ruling: "we should probably distinguish between just
// dismiss for this run or ignore in future .. (should ask on a
// dismiss)").
type DismissOptions struct {
	// Mode: "future" (default) or "run".
	Mode string
	// RunID names the run for Mode "run" (required there).
	RunID string
	// Until (Mode "future"): the resurface date. NULL/nil = indefinite
	// (only a human reopen, or a failure arriving past a set date,
	// flips the row back).
	Until *int64
}

// DismissSuggestion closes or hides a suggestion by the caller's
// chosen mode. The zero DismissOptions is the classic future-dismiss
// without a date (back-compat with every existing caller).
func (s *Service) DismissSuggestion(ctx context.Context, actor, project, id, note string, opts DismissOptions) error {
	if opts.Mode == "" {
		opts.Mode = DismissFuture
	}
	switch opts.Mode {
	case DismissFuture, DismissRun:
	default:
		return badReq("dismiss mode must be %q or %q, got %q", DismissFuture, DismissRun, opts.Mode)
	}
	if opts.Mode == DismissRun && opts.RunID == "" {
		return badReq("a run dismiss needs the run id (mode %q)", DismissRun)
	}
	// the honest 400 instead of the storage 500: run ids are VARCHAR(30)
	// on every table that carries one
	if len(opts.RunID) > 30 {
		return badReq("runId is not a run id (over 30 characters)")
	}
	if len(id) > 30 {
		return badReq("the suggestion id is not a grammar-conforming id (over 30 characters)")
	}
	if opts.Mode == DismissRun && opts.Until != nil {
		return badReq("an until date rides only a future dismiss (a run hide ends with the run)")
	}
	sg, err := s.GetSuggestion(ctx, project, id)
	if err != nil {
		return err
	}
	if sg.State != SuggOpen {
		return conflict("suggestion %s is %s, not open", id, sg.State)
	}
	now := nowMillis()
	if opts.Mode == DismissRun {
		// The run-scoped hide: the row STAYS open (the live index never
		// notices), only the named run's feed filters it out. Other runs'
		// failures keep bumping it; the general queue keeps showing it.
		res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`UPDATE triage_suggestions SET dismissed_run_id = ?, updated_at = ?
			 WHERE id = ? AND project_id = ? AND state = 'open'`),
			opts.RunID, now, id, project)
		if err != nil {
			return fmt.Errorf("dismiss suggestion for run: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return conflict("suggestion %s is no longer open", id)
		}
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		if note == "" {
			note = "dismissed for this run (the shape stays open; later runs resurface it)"
		}
		if err := triageSubjectRow(ctx, tx, s.db.Rebind, project, sg.DefectID, sg.ResultID, id, actor, note); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		s.auditf(ctx, actor, "suggestion.dismiss.run", "triage.suggestion:"+id, SuggOpen, SuggOpen)
		return nil
	}
	// The future-dismiss: the row goes dismissed but stays LIVE (the
	// unique index keeps it): the next failure of the shape bumps it
	// silently instead of minting a fresh row (the P4 fix).
	var until any
	if opts.Until != nil {
		until = *opts.Until
	}
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE triage_suggestions SET state = ?, resolution = ?, dismissed_until = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
		 WHERE id = ? AND project_id = ? AND state = 'open'`),
		SuggDismissed, ResDismiss, until, now, actor, now, id, project)
	if err != nil {
		return fmt.Errorf("dismiss suggestion: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return conflict("suggestion %s is no longer open", id)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if note == "" {
		if opts.Until != nil {
			note = "dismissed until the given date: later failures stay quiet, then the row resurfaces on its own"
		} else {
			note = "dismissed (ignored in future): later failures of this shape bump this row quietly until it is reopened"
		}
	}
	if err := triageSubjectRow(ctx, tx, s.db.Rebind, project, sg.DefectID, sg.ResultID, id, actor, note); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.auditf(ctx, actor, "suggestion.dismiss", "triage.suggestion:"+id, SuggOpen, SuggDismissed)
	return nil
}

// ReopenSuggestion flips a dismissed row back open: the human's answer
// to a quiet counter that kept growing (the registry shows "N quiet
// failures since dismissal"). The dismissed_seen history stays on the
// row as a record. A this-run hide clears with the same verb (it is
// the weaker dismiss). Terminal rows never reopen: a confirmed or
// absorbed row is history.
func (s *Service) ReopenSuggestion(ctx context.Context, actor, project, id, note string) (*Suggestion, error) {
	sg, err := s.GetSuggestion(ctx, project, id)
	if err != nil {
		return nil, err
	}
	switch sg.State {
	case SuggOpen:
		// A this-run hide rides an OPEN row: the reopen clears it.
		if sg.DismissedRunID == "" {
			return nil, conflict("suggestion %s is already open", id)
		}
	case SuggDismissed:
	default:
		return nil, conflict("suggestion %s is %s (terminal: only a dismissed row reopens)", id, sg.State)
	}
	now := nowMillis()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE triage_suggestions SET state = ?, resolution = '', dismissed_until = NULL, dismissed_run_id = '',
		   resolved_at = NULL, resolved_by = '', updated_at = ?
		 WHERE id = ? AND project_id = ? AND state IN ('open','dismissed')`),
		SuggOpen, now, id, project)
	if err != nil {
		return nil, fmt.Errorf("reopen suggestion: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, conflict("suggestion %s is no longer reopenable", id)
	}
	if note == "" {
		note = "reopened: the shape surfaces again"
	}
	if err := triageSubjectRow(ctx, tx, s.db.Rebind, project, sg.DefectID, sg.ResultID, id, actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "suggestion.reopen", "triage.suggestion:"+id, sg.State, SuggOpen)
	return s.GetSuggestion(ctx, project, id)
}

// SuggestionPatch is the PATCH body (nil pointer = field untouched).
// The draft pattern validates exactly like a confirm pattern: at least
// one non-empty side, both sides compiling under RE2; the empty pair
// CLEARS the draft.
type SuggestionPatch struct {
	Title        *string         `json:"title"`
	DraftPattern *ConfirmPattern `json:"draftPattern"`
	Note         *string         `json:"note"`
	Pinned       *bool           `json:"pinned"`
}

// PatchSuggestion edits a LIVE (open or dismissed) suggestion row:
// title, persisted draft pattern, note, pin. Terminal rows refuse with
// 409: a confirmed or absorbed row is history, editable copy belongs
// to the defect it became.
func (s *Service) PatchSuggestion(ctx context.Context, actor, project, id string, p SuggestionPatch) (*Suggestion, error) {
	if p.Title == nil && p.DraftPattern == nil && p.Note == nil && p.Pinned == nil {
		return nil, badReq("nothing to update: provide title, draftPattern, note and/or pinned")
	}
	if p.DraftPattern != nil {
		if p.DraftPattern.Message == "" && p.DraftPattern.Trace == "" {
			// the empty pair is the documented CLEAR, not a validation
			// error: the caller distinguishes "no change" (nil) from
			// "remove the draft" (empty pair).
		} else if err := validateConfirmPattern(p.DraftPattern); err != nil {
			return nil, err
		}
	}
	if p.Title != nil && len(*p.Title) > 300 {
		v := boundText(*p.Title, 300)
		p.Title = &v
	}
	if p.Note != nil {
		v := boundText(*p.Note, 2000)
		p.Note = &v
	}
	sg, err := s.GetSuggestion(ctx, project, id)
	if err != nil {
		return nil, err
	}
	if sg.State != SuggOpen && sg.State != SuggDismissed {
		return nil, conflict("suggestion %s is %s (terminal): a resolved row is history; edit the defect it became", id, sg.State)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	now := nowMillis()
	sets, args := []string{"updated_at = ?"}, []any{now}
	if p.Title != nil {
		sets, args = append(sets, "title = ?"), append(args, *p.Title)
	}
	if p.Note != nil {
		sets, args = append(sets, "note = ?"), append(args, *p.Note)
	}
	if p.Pinned != nil {
		pin := 0
		if *p.Pinned {
			pin = 1
		}
		sets, args = append(sets, "pinned = ?"), append(args, pin)
	}
	drafted := false
	if p.DraftPattern != nil {
		drafted = true
		var draftAt any
		if p.DraftPattern.Message != "" || p.DraftPattern.Trace != "" {
			draftAt = now
		}
		sets = append(sets, "draft_message_re = ?", "draft_trace_re = ?", "draft_by = ?", "draft_at = ?")
		args = append(args, p.DraftPattern.Message, p.DraftPattern.Trace, actor, draftAt)
	}
	q := fmt.Sprintf(`UPDATE triage_suggestions SET %s WHERE id = ? AND project_id = ? AND state IN ('open','dismissed')`,
		joinSQLSets(sets))
	res, err := tx.ExecContext(ctx, s.db.Rebind(q), append(args, id, project)...)
	if err != nil {
		return nil, fmt.Errorf("patch suggestion: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, conflict("suggestion %s is no longer live", id)
	}
	note := "edited"
	if p.Title != nil {
		note += " title"
	}
	if drafted {
		if p.DraftPattern.Message == "" && p.DraftPattern.Trace == "" {
			note += " draft (cleared)"
		} else {
			note += " draft pattern"
		}
	}
	if p.Note != nil {
		note += " note"
	}
	if p.Pinned != nil {
		if *p.Pinned {
			note += " pinned"
		} else {
			note += " unpinned"
		}
	}
	if err := triageSubjectRow(ctx, tx, s.db.Rebind, project, sg.DefectID, sg.ResultID, id, actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	before := map[string]any{}
	if p.Title != nil {
		before["title"] = sg.Title
	}
	if p.Pinned != nil {
		before["pinned"] = sg.Pinned
	}
	s.auditf(ctx, actor, "suggestion.patch", "triage.suggestion:"+id, before, map[string]any{
		"title": p.Title, "note": p.Note, "pinned": p.Pinned, "draft": p.DraftPattern != nil,
	})
	return s.GetSuggestion(ctx, project, id)
}

// joinSQLSets joins SET fragments with ", " (the PATCH builder's tiny
// helper; fragments are compile-time constants, values stay bound).
func joinSQLSets(sets []string) string {
	out := ""
	for i, s := range sets {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}

// suggestionQuietCount answers a dismissed row's quiet-failure count
// for the registry's "N quiet failures since dismissal" line (the
// design's risk-3 mitigation: an indefinite dismiss must stay
// observable). It is DismissedSeen by another name for callers that
// already hold the row.
func suggestionQuietCount(sg *Suggestion) int64 { return sg.DismissedSeen }

var _ = sql.ErrNoRows // keep the import honest for future point reads
