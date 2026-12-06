package triage

// custom_patterns.go — the tier-0 authoring surface (openspec
// add-custom-patterns): project-level custom patterns with the
// optional signature ref, the 2×2 (ref × auto_merge), pattern-born
// defects for standalone customs, the ''-not-NULL dedup, the preview
// breadth guard, the no-resurrection gate maintenance, and the
// synchronous narrowing + the claim release on clear.
//
// THE NO-BACKFILL DEFAULT (the owner's ruling, verbatim: "Usually no
// backfill on pattern change (maybe optional as long running
// background job)"): a pattern change re-matches only ITS OWN world
// synchronously — the target's occurrences the narrowed regex no
// longer claims detach and re-resolve, the covered open suggestions
// absorb — and never kicks a project-wide rescan. The optional job is
// custom_backfill.go's (start/status/cancel, chunked, resumable).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// breadthConfirmThreshold is the preview guard's line (the spec's fix
// 7): a pattern matching more than 10% of the project's failures needs
// an explicit confirm before it saves.
//
// THE SMALL-WORLD FLOOR (a ruling, recorded): the gate arms only when
// the project carries at least breadthConfirmFloor failures — below
// that a percentage is noise (1-of-1 is 100% and every targeted
// pattern would demand a confirm; the guard exists to catch
// accidentally-broad regexes, and a 9-failure project cannot show
// one). The spec's letter is the line; the floor is its honest
// denominator.
const (
	breadthConfirmThreshold = 10.0
	breadthConfirmFloor     = 10
)

// CustomPattern is the API view of one tier-0 routing rule.
type CustomPattern struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	MessageRe string `json:"messageRe"`
	TraceRe   string `json:"traceRe"`
	// TargetDefectID is the optional signature ref ("" = standalone:
	// the pattern-born defect answers by its pattern-hash fingerprint).
	TargetDefectID string `json:"targetDefectId,omitempty"`
	TargetTitle    string `json:"targetTitle,omitempty"`
	TargetState    string `json:"targetState,omitempty"`
	Priority       int    `json:"priority"`
	Mode           string `json:"mode"`
	AutoMerge      bool   `json:"autoMerge"`
	// Standalone mirrors TargetDefectID == "" for the client's 2×2.
	Standalone bool `json:"standalone"`
	// MatchCount/LastMatchedAt are the observability pair (fix 11):
	// how many results the pattern routed (a freshly written link
	// counts once; replays and no-ops never do) and when it last did.
	MatchCount    int64  `json:"matchCount"`
	LastMatchedAt *int64 `json:"lastMatchedAt,omitempty"`
	CreatedBy     string `json:"createdBy"`
	CreatedAt     int64  `json:"createdAt"`
	UpdatedAt     int64  `json:"updatedAt"`
	Active        bool   `json:"active"`
	// The plugin rules' nine (openspec add-plugin-supplied-rules, R-R1,
	// R-R10): the provenance (proposed_by `plugin:<id>`, '' for a human's
	// row; the key and the content hash are the identity among plugin
	// rows), the lifecycle (authored, proposed, accepted, auto_merged,
	// revoked) and its stamps. A human row reads ('', '', '', 'authored').
	ProposedBy  string `json:"proposedBy,omitempty"`
	RuleKey     string `json:"ruleKey,omitempty"`
	ContentHash string `json:"contentHash,omitempty"`
	Lifecycle   string `json:"lifecycle"`
	AcceptedBy  string `json:"acceptedBy,omitempty"`
	AcceptedAt  *int64 `json:"acceptedAt,omitempty"`
	RevokedBy   string `json:"revokedBy,omitempty"`
	RevokedAt   *int64 `json:"revokedAt,omitempty"`
	RevokedKind string `json:"revokedKind,omitempty"`
}

// customPatternRow is the stored row (the write path's shape).
type customPatternRow struct {
	CustomPattern
}

const customPatternCols = `id, project_id, message_re, trace_re, COALESCE(target_defect_id,''),
	priority, mode, auto_merge, match_count, last_matched_at,
	COALESCE(created_by,''), created_at, updated_at, active,
	COALESCE(proposed_by,''), COALESCE(rule_key,''), COALESCE(content_hash,''),
	COALESCE(lifecycle,'authored'), COALESCE(accepted_by,''), accepted_at,
	COALESCE(revoked_by,''), revoked_at, COALESCE(revoked_kind,'')`

func scanCustomPattern(sc interface{ Scan(...any) error }) (*customPatternRow, error) {
	var p CustomPattern
	var lastMatched, acceptedAt, revokedAt sql.NullInt64
	var autoMerge, active int
	if err := sc.Scan(&p.ID, &p.ProjectID, &p.MessageRe, &p.TraceRe, &p.TargetDefectID,
		&p.Priority, &p.Mode, &autoMerge, &p.MatchCount, &lastMatched,
		&p.CreatedBy, &p.CreatedAt, &p.UpdatedAt, &active,
		&p.ProposedBy, &p.RuleKey, &p.ContentHash, &p.Lifecycle, &p.AcceptedBy, &acceptedAt,
		&p.RevokedBy, &revokedAt, &p.RevokedKind); err != nil {
		return nil, err
	}
	p.AutoMerge = autoMerge == 1
	p.Active = active == 1
	p.Standalone = p.TargetDefectID == ""
	if lastMatched.Valid {
		v := lastMatched.Int64
		p.LastMatchedAt = &v
	}
	if acceptedAt.Valid {
		v := acceptedAt.Int64
		p.AcceptedAt = &v
	}
	if revokedAt.Valid {
		v := revokedAt.Int64
		p.RevokedAt = &v
	}
	return &customPatternRow{CustomPattern: p}, nil
}

// CustomPatternInput is the create/edit body (nil pointers keep their
// values on edit; ConfirmBreadth answers the preview guard).
type CustomPatternInput struct {
	MessageRe *string `json:"messageRe"`
	TraceRe   *string `json:"traceRe"`
	// TargetDefectID: the optional signature ref. An explicit "" on
	// edit RETARGETS to standalone (a fresh pattern-born defect is NOT
	// minted — the edit's rehash probes the old hash; a standalone
	// edit target therefore requires the pattern to already be one).
	TargetDefectID *string `json:"targetDefectId"`
	Priority       *int    `json:"priority"`
	Mode           *string `json:"mode"`
	AutoMerge      *bool   `json:"autoMerge"`
	Active         *bool   `json:"active"`
	// ConfirmBreadth answers the >10% preview guard affirmatively.
	ConfirmBreadth bool   `json:"confirmBreadth"`
	Note           string `json:"note"`
}

// validatePatternPair compiles the pair and refuses the both-empty
// shape (an override must narrow or broaden something).
func validatePatternPair(messageRe, traceRe string) error {
	if messageRe == "" && traceRe == "" {
		return badReq("a custom pattern needs at least one non-empty regex (message or trace)")
	}
	for name, pat := range map[string]string{"message": messageRe, "trace": traceRe} {
		if pat == "" {
			continue
		}
		if _, err := regexp.Compile(pat); err != nil {
			return badReq("custom pattern %s regex does not compile: %v", name, err)
		}
	}
	return nil
}

// ListCustomPatterns answers the project's patterns (newest first)
// with their target's title/state for the registry lane list.
func (s *Service) ListCustomPatterns(ctx context.Context, project string) ([]CustomPattern, error) {
	var one int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM projects WHERE id = ?`), project).Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("project", project)
		}
		return nil, fmt.Errorf("check project: %w", err)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT c.id, c.project_id, c.message_re, c.trace_re, COALESCE(c.target_defect_id,''),
		        c.priority, c.mode, c.auto_merge, c.match_count, c.last_matched_at,
		        COALESCE(c.created_by,''), c.created_at, c.updated_at, c.active,
		        COALESCE(d.title,''), COALESCE(d.state,''),
		        COALESCE(c.proposed_by,''), COALESCE(c.rule_key,''), COALESCE(c.content_hash,''),
		        COALESCE(c.lifecycle,'authored'), COALESCE(c.accepted_by,''), c.accepted_at,
		        COALESCE(c.revoked_by,''), c.revoked_at, COALESCE(c.revoked_kind,'')
		 FROM custom_patterns c LEFT JOIN defects d ON d.id = c.target_defect_id
		 WHERE c.project_id = ?
		 ORDER BY c.created_at DESC, c.id`), project)
	if err != nil {
		return nil, fmt.Errorf("list custom patterns: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []CustomPattern{}
	for rows.Next() {
		var p CustomPattern
		var lastMatched, acceptedAt, revokedAt sql.NullInt64
		var autoMerge, active int
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.MessageRe, &p.TraceRe, &p.TargetDefectID,
			&p.Priority, &p.Mode, &autoMerge, &p.MatchCount, &lastMatched,
			&p.CreatedBy, &p.CreatedAt, &p.UpdatedAt, &active,
			&p.TargetTitle, &p.TargetState,
			&p.ProposedBy, &p.RuleKey, &p.ContentHash, &p.Lifecycle, &p.AcceptedBy, &acceptedAt,
			&p.RevokedBy, &revokedAt, &p.RevokedKind); err != nil {
			return nil, fmt.Errorf("scan custom pattern: %w", err)
		}
		p.AutoMerge = autoMerge == 1
		p.Active = active == 1
		p.Standalone = p.TargetDefectID == ""
		if lastMatched.Valid {
			v := lastMatched.Int64
			p.LastMatchedAt = &v
		}
		if acceptedAt.Valid {
			v := acceptedAt.Int64
			p.AcceptedAt = &v
		}
		if revokedAt.Valid {
			v := revokedAt.Int64
			p.RevokedAt = &v
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// dupActivePatternTx answers the id of the ACTIVE pattern already
// holding the pair ("" = free). The ”-not-NULL columns make the
// unique index total over the pair space (fix 8).
func (s *Service) dupActivePatternTx(ctx context.Context, q queryer, project, messageRe, traceRe, excludeID string) (string, error) {
	var id string
	err := q.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id FROM custom_patterns
		 WHERE project_id = ? AND message_re = ? AND trace_re = ? AND active = 1 AND id <> ?`),
		project, messageRe, traceRe, excludeID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("dedup probe: %w", err)
	}
	return id, nil
}

// customPatternShape is a custom pattern's FINAL shape: the body over a
// base pair with the create path's law applied once, nothing written
// (openspec add-plugin-supplied-rules, R-R10; the code review of record,
// item 2: ONE final-shape law for the create and the accept — the
// accept's second copy had drifted: its dedup ran only on a moved pair
// and on the proposal's, its compare-and-set activated the OLD pair).
type customPatternShape struct {
	messageRe, traceRe string
	mode, target       string
	autoMerge          bool
	priority           int
	// regexChanged: the final pair differs from the base (the accept's
	// edit; the create's empty base makes it true whenever a pair is given).
	regexChanged bool
}

// resolveCustomPatternShape applies the create path's law to a body
// over a base pair: the pair law; the defaults (mode replace, the flag
// on, no target, priority 0); THE 2×2 (fix 8, the owner verbatim: "User
// can decide for auto merge, then the signature ref is needed"):
//
//	ref + auto_merge on  -> attach directly
//	ref + auto_merge off -> suggestions on the target (confirm gate)
//	standalone           -> auto_merge=on is a 400; attaches directly
//	                        to the pattern-born defect anyway.
//
// a ref needing a visible target (the honest 404: scope + standing
// boundary); the dedup (fix 8: one ACTIVE pattern per (project, pair),
// on the FINAL pair, ALWAYS — never only when the pair moved); and the
// preview guard (fix 7: a pattern matching >10% of the project's
// failures needs the explicit confirm). The create passes the empty
// base and excludes no row; the accept passes the proposal's own pair
// and excludes the row itself. q carries the dedup probe: the create's
// read pool (advisory under REVIEW FIX 11, the index maps the race) or
// the accept's own transaction.
func (s *Service) resolveCustomPatternShape(ctx context.Context, q queryer, project string, in CustomPatternInput, baseMessageRe, baseTraceRe, excludeID string) (*customPatternShape, error) {
	sh := &customPatternShape{messageRe: baseMessageRe, traceRe: baseTraceRe, mode: ModeReplace, autoMerge: true}
	if in.MessageRe != nil && *in.MessageRe != sh.messageRe {
		sh.messageRe = *in.MessageRe
		sh.regexChanged = true
	}
	if in.TraceRe != nil && *in.TraceRe != sh.traceRe {
		sh.traceRe = *in.TraceRe
		sh.regexChanged = true
	}
	if err := validatePatternPair(sh.messageRe, sh.traceRe); err != nil {
		return nil, err
	}
	if in.Mode != nil && *in.Mode != "" {
		sh.mode = *in.Mode
	}
	if sh.mode != ModeReplace && sh.mode != ModeSupplement {
		return nil, badReq("mode must be replace or supplement, got %q", sh.mode)
	}
	if in.AutoMerge != nil {
		sh.autoMerge = *in.AutoMerge
	}
	if in.TargetDefectID != nil {
		sh.target = strings.TrimSpace(*in.TargetDefectID)
	}
	if in.Priority != nil {
		sh.priority = *in.Priority
	}
	if sh.target == "" {
		if in.AutoMerge != nil && sh.autoMerge {
			return nil, badReq("auto_merge needs a signature reference (the target defect the matches merge into); a standalone pattern always attaches to its own pattern-born defect")
		}
		if sh.mode == ModeSupplement {
			return nil, badReq("mode %q needs a signature reference: replace|supplement only apply WITH a ref (a standalone pattern's computed signature does not exist to replace)", sh.mode)
		}
		sh.autoMerge = true // the row's routing truth: standalone attaches directly
	} else {
		if _, _, _, _, _, err := s.GetDefect(ctx, project, sh.target); err != nil {
			return nil, err // the honest 404 (scope + standing boundary)
		}
	}
	// The dedup (fix 8): one ACTIVE pattern per (project, pair) — on the
	// final pair, always.
	if dup, err := s.dupActivePatternTx(ctx, q, project, sh.messageRe, sh.traceRe, excludeID); err != nil {
		return nil, err
	} else if dup != "" {
		return nil, conflict("an active custom pattern with this regex pair already exists (%s)", dup)
	}
	// The preview guard (fix 7).
	pv, err := s.previewPatternPair(ctx, project, sh.messageRe, sh.traceRe)
	if err != nil {
		return nil, err
	}
	if pv.NeedsConfirm && !in.ConfirmBreadth {
		return nil, &BreadthError{preview: pv}
	}
	return sh, nil
}

// CreateCustomPattern authors one tier-0 rule (the 2×2 lives in
// resolveCustomPatternShape, shared with the accept).
func (s *Service) CreateCustomPattern(ctx context.Context, actor, project string, in CustomPatternInput) (out *CustomPattern, err error) {
	// The pair law first (a bad regex is a 400 before the project gate's
	// 404: the body is judged before the address).
	messageRe, traceRe := "", ""
	if in.MessageRe != nil {
		messageRe = *in.MessageRe
	}
	if in.TraceRe != nil {
		traceRe = *in.TraceRe
	}
	if err := validatePatternPair(messageRe, traceRe); err != nil {
		return nil, err
	}
	// The project gate (every sibling surface's honest 404).
	var one int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM projects WHERE id = ?`), project).Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("project", project)
		}
		return nil, fmt.Errorf("check project: %w", err)
	}
	// THE FINAL SHAPE: the create path's law, run once for the create
	// and the accept (the 2x2, the dedup on the final pair, the preview
	// with its 409).
	shape, err := s.resolveCustomPatternShape(ctx, s.db.Read, project, in, "", "", "")
	if err != nil {
		return nil, err
	}
	messageRe, traceRe, mode, autoMerge, target, priority := shape.messageRe, shape.traceRe, shape.mode, shape.autoMerge, shape.target, shape.priority

	caller := ctx
	tx, save, done, err := s.beginPatternSaveTx(ctx)
	if err != nil {
		return nil, err
	}
	ctx = save // THE BUDGET (fix-triage-followups B1): the budgeted context from here to the commit
	defer func() {
		_ = tx.Rollback()
		err = patternSaveErr(caller, save, err)
		done()
	}()
	seq := ids.NewEventSequencer()
	now := nowMillis()
	id := model.NewID(model.PrefixPattern)
	var targetID any
	if target != "" {
		targetID = target
	}
	// THE PATTERN-BORN DEFECT (fix 9): a standalone custom creates its
	// defect in the SAME transaction through the extracted mint
	// (mintPatternBornTx: state new, category the create default,
	// fp_type per the pattern's column, fingerprint = the pattern hash,
	// signature = the pattern's own lines, message_key ''; the reuse
	// probe, and the reactivate by a HUMAN's hand — the create path's
	// law, REVIEW FIX 7: a hash whose defect a human voided comes back).
	if target == "" {
		if _, voided, err := s.mintPatternBornTx(ctx, tx, seq, actor, project, id, messageRe, traceRe, "", true); err != nil {
			return nil, err
		} else if voided {
			return nil, conflict("the pattern-born defect is voided") // unreachable with reactivate true
		}
	}
	// under the savepoint (fix-triage-followups, design 5, R2): REVIEW
	// FIX 11's race — a concurrent create that won the pair between the
	// read pool's advisory probe and the INSERT — answers the honest 409
	// on BOTH engines, naming the winner; before, only SQLite's text was
	// recognised (Postgres: the raw 500) and the re-probe ran inside the
	// transaction Postgres had just aborted. A create needs no lock
	// order: its row is invisible until the commit, so no live attach
	// waits for it (design 1.1, lawful by order).
	conflictErr, werr := s.patternRowWriteTx(ctx, tx, project, messageRe, traceRe, "", func() error {
		_, ierr := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO custom_patterns (id, project_id, message_re, trace_re, target_defect_id,
		     priority, mode, auto_merge, created_by, created_at, updated_at, active)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)`),
			id, project, messageRe, traceRe, targetID, priority, mode, boolToInt(autoMerge), actor, now, now)
		return ierr
	})
	if conflictErr != nil {
		return nil, conflictErr
	}
	if werr != nil {
		return nil, fmt.Errorf("create custom pattern: %w", werr)
	}
	// THE NO-RESURRECTION GATE (r3 spot 1): a replace-mode custom with
	// a ref abandons the target's own computed shape — set on create;
	// supplement targets stay 'computed'. THE GATE BEFORE THE NARROWING
	// (the delegated save's ordering law): the suggest-role claims
	// release before the split-off shapes re-enter matching.
	var applied customEditApplied
	if target != "" {
		tgt, terr := s.defectTxVis(ctx, tx, project, target)
		if terr != nil {
			return nil, terr
		}
		if mode == ModeReplace {
			if _, err := s.setOverrideGateTx(ctx, tx, seq, actor, project, target, true, id); err != nil {
				return nil, err
			}
			// The synchronous narrowing runs ONLY for replace customs
			// (review fix 5): supplement mode never touches the target's
			// computed world — the computed match stays (that IS the
			// supplement contract), so detaching target occurrences would
			// reopen history the human never asked to move and a fixed
			// defect would resurface. With auto_merge off the absorb only
			// re-targets suggestions — the confirm gate, never an attach.
			applied, err = s.applyCustomNarrowingTx(ctx, tx, seq, tgt, messageRe, traceRe, autoMerge, actor)
			if err != nil {
				return nil, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	done()
	ctx = caller // the rows after the commit and the reload ride the caller's context (B1)
	s.auditReleasedClaims(ctx, actor, target, applied.releasedClaims)
	s.auditf(ctx, actor, "pattern.create", "pattern:"+id, nil, map[string]any{
		"messageRe": messageRe, "traceRe": traceRe, "targetDefectId": target,
		"mode": mode, "autoMerge": autoMerge, "priority": priority,
		"breadthConfirmed": in.ConfirmBreadth,
		"detached":         applied.detached, "released": applied.released,
		"absorbed": applied.absorbed, "attached": applied.attached,
	})
	return s.GetCustomPattern(ctx, project, id)
}

// BreadthError is the preview guard's refusal (a 409 carrying the
// numbers so the client can render the confirm ask; the route layer
// shapes the body with the preview payload).
type BreadthError struct {
	preview *CustomPatternPreview
}

func (e *BreadthError) Error() string {
	p := e.preview
	return fmt.Sprintf("the pattern would match %d of the project's %d failures (%.1f%%) — confirm the breadth to save",
		p.Matched, p.Total, p.Percent)
}

// APIError shapes the refusal for the generic error mapper (a 409 the
// client recognizes by code and re-asks with confirmBreadth).
func (e *BreadthError) APIError() *ingest.APIError {
	return &ingest.APIError{Status: 409, Code: "pattern-breadth-confirm", Message: e.Error()}
}

// Preview answers the numbers behind the refusal (the confirm ask's
// payload).
func (e *BreadthError) Preview() *CustomPatternPreview { return e.preview }

// GetCustomPattern loads one pattern (the honest 404 on miss).
func (s *Service) GetCustomPattern(ctx context.Context, project, id string) (*CustomPattern, error) {
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT `+customPatternCols+` FROM custom_patterns WHERE project_id = ? AND id = ?`), project, id)
	p, err := scanCustomPattern(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("custom pattern", id)
	}
	if err != nil {
		return nil, fmt.Errorf("load custom pattern: %w", err)
	}
	if p.TargetDefectID != "" {
		_ = s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT COALESCE(title,''), COALESCE(state,'') FROM defects WHERE id = ?`),
			p.TargetDefectID).Scan(&p.TargetTitle, &p.TargetState)
	}
	return &p.CustomPattern, nil
}

// firstPatternTitle renders the pattern-born defect's title: the first
// line of the carrying regex (the human-readable name of the shape),
// bounded like every title.
func firstPatternTitle(messageRe, traceRe string) string {
	src := messageRe
	if src == "" {
		src = traceRe
	}
	line := src
	if i := strings.IndexByte(src, '\n'); i >= 0 {
		line = src[:i]
	}
	line = strings.TrimSpace(line)
	if line == "" {
		line = "Custom pattern"
	}
	return boundText(line, 300)
}

// mintPatternBornTx is the create path's pattern-born mint, extracted
// (openspec add-plugin-supplied-rules task 3, R-R8 gate b) with an
// explicit reactivate flag: the human create passes true and keeps
// today's law; the auto-merge passes false and a hash whose defect
// reads invalid (a human voided it) answers voided — the auto-merge
// writer never writes defects.state. The reuse probe is the create
// path's own (any state): the pattern hash may already own a
// pattern-born defect — an earlier custom with the same regex that was
// DELETED (its defect lives on by the standalone-clear ruling) or
// voided; reuse it, never fork a second defect onto one registry key
// (the probe in customPassTx would go nondeterministic and the
// registry's one-key-one-defect law breaks). The minted defect: state
// new, category the create default (product; no project-level default
// category exists), fp_type per the pattern's column, fingerprint =
// the pattern hash, signature = the pattern's own lines (the
// round-trip law), message_key empty (the message-only tier's partial
// index excludes it by construction), match_source computed. The title
// is the pattern's first regex line (a proposal carries no name: the
// wire refuses one — the code review of record, item 6, RULED — so a
// plugin's pattern-born defect is titled like any other's; the title
// parameter stays for a human path that names its defect).
// Answers the defect (nil when voided).
func (s *Service) mintPatternBornTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, actor, project, patternID, messageRe, traceRe, title string, reactivate bool) (*Defect, bool, error) {
	fpType := patternFPType(messageRe, traceRe)
	fp := patternFingerprintOf(messageRe, traceRe)
	now := nowMillis()
	reuse, err := s.patternBornDefectAnyStateTx(ctx, tx, project, fpType, fp)
	if err != nil {
		return nil, false, err
	}
	if reuse != nil {
		if reuse.State != StateInvalid {
			return reuse, false, nil
		}
		if !reactivate {
			return nil, true, nil // R-R8 gate b: a voided pattern-born defect stops the auto-merge
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE defects SET state = ?, updated_at = ? WHERE id = ?`), StateNew, now, reuse.ID); err != nil {
			return nil, false, fmt.Errorf("reactivate pattern-born defect: %w", err)
		}
		if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
			"defectId": reuse.ID, "change": "pattern-born-reactivate", "patternId": patternID,
		}); err != nil {
			return nil, false, err
		}
		if err := triageRow(ctx, tx, s.db.Rebind, project, reuse.ID, "", actor,
			"pattern-born defect reactivated by custom pattern "+patternID+" (re-created with the same regex)"); err != nil {
			return nil, false, err
		}
		reuse.State = StateNew
		return reuse, false, nil
	}
	sigJSON, err := json.Marshal(patternSignatureOf(messageRe, traceRe))
	if err != nil {
		return nil, false, err
	}
	if title == "" {
		title = firstPatternTitle(messageRe, traceRe)
	}
	d := &Defect{ID: model.NewID(model.PrefixDefect), ProjectID: project, Title: boundText(title, 300),
		State: StateNew, Category: CatProduct, Fingerprint: fp,
		FpType: fpType, CreatedBy: actor, CreatedAt: now, UpdatedAt: now}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, fingerprint, fp_type,
		     signature, message_key, match_source, created_by, created_at, updated_at, occurrences)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, '', 'computed', ?, ?, ?, 0)`),
		d.ID, d.ProjectID, d.Title, d.State, d.Category, d.Fingerprint, d.FpType,
		string(sigJSON), actor, now, now); err != nil {
		return nil, false, fmt.Errorf("create pattern-born defect: %w", err)
	}
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectCreated, project, "", actor, map[string]any{
		"defectId": d.ID, "title": d.Title, "category": d.Category, "state": d.State,
		"patternId": patternID, "patternBorn": true,
	}); err != nil {
		return nil, false, err
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, d.ID, "", actor,
		"pattern-born defect created by custom pattern "+patternID); err != nil {
		return nil, false, err
	}
	return d, false, nil
}

// setOverrideGateTx maintains the no-resurrection gate for one defect:
// on — the defect's own computed shape is abandoned by a replace
// custom (set at create/edit time ONLY: a merge re-point never flips
// the survivor); off — restored when NO active replace custom targets
// the defect (current-target semantics: a re-pointed replace custom
// still routes the target, so the abandoned-shape gate belongs to it
// as long as it routes). The set releases the defect's suggest-role
// claims (the override ruling: the message hint is not the pattern's
// to give) and answers how many claims that release freed (the save's
// ClaimsReleased report counts them alongside the narrowing's).
func (s *Service) setOverrideGateTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, actor, project, defectID string, on bool, excludePatternID string) (int, error) {
	released := 0
	if on {
		// THE OVERRIDE GATE'S WHERE stays '= computed' BY RULING
		// (add-async-detector-substrate, the match_source read-side
		// sweep): fallback-born defects NEVER take a pattern override —
		// the override path requires a computed defect; a fallback birth
		// is the engine's honest "I could not compute" — a human pattern
		// on top would claim a precision the birth never had (supersede
		// via a new computed defect or resolve manually).
		res, err := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE defects SET match_source = 'override', updated_at = ? WHERE id = ? AND match_source = 'computed'`),
			nowMillis(), defectID)
		if err != nil {
			return released, fmt.Errorf("set override gate: %w", err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			if cnt, rerr := s.releaseSuggestClaimsTx(ctx, tx, project, defectID); rerr != nil {
				return released, rerr
			} else {
				released += int(cnt)
			}
			if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
				"defectId": defectID, "change": "pattern-gate", "matchSource": MatchOverride,
			}); err != nil {
				return released, err
			}
		}
		return released, nil
	}
	var held bool
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT EXISTS(SELECT 1 FROM custom_patterns
		 WHERE project_id = ? AND target_defect_id = ? AND mode = 'replace' AND active = 1 AND id <> ?)`),
		project, defectID, excludePatternID).Scan(&held); err != nil {
		return released, fmt.Errorf("override gate probe: %w", err)
	}
	if held {
		return released, nil // another replace custom still routes the target
	}
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		// the revert therefore always writes 'computed' BY THE SAME
		// RULING: only computed defects ever held 'override' (the set
		// path above refuses fallback-born rows), so the clear path's
		// WHERE can never strand a fallback birth in 'override'.
		`UPDATE defects SET match_source = 'computed', updated_at = ? WHERE id = ? AND match_source = 'override'`),
		nowMillis(), defectID)
	if err != nil {
		return released, fmt.Errorf("clear override gate: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
			"defectId": defectID, "change": "pattern-gate", "matchSource": MatchComputed,
		}); err != nil {
			return released, err
		}
	}
	return released, nil
}

// boolToInt is the portable boolean column helper.
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// CustomPatternPreview is the breadth answer (fix 7 + fix 11): what
// fraction of the project's failures the pair would claim, split by
// whether a primary already owns them, plus the pattern row's
// historical match count when previewing an edit.
type CustomPatternPreview struct {
	MessageRe string `json:"messageRe"`
	TraceRe   string `json:"traceRe"`
	// Total: the project's visible failed/broken results (the
	// denominator of the 10% rule).
	Total int64 `json:"total"`
	// Matched: how many of those the pair matches.
	Matched int64 `json:"matched"`
	// Unowned: matched results with NO primary defect yet — what a
	// replace custom attaches going forward (and what the optional
	// backfill would land).
	Unowned int64 `json:"unowned"`
	// Owned: matched results whose primary is another defect — a
	// replace custom reroutes them only via the optional backfill.
	Owned int64 `json:"owned"`
	// Percent: Matched/Total*100 (0 when Total is 0).
	Percent float64 `json:"percent"`
	// NeedsConfirm: Percent above the 10% line.
	NeedsConfirm bool `json:"needsConfirm"`
	// SampleRids: capped navigation samples (newest first).
	SampleRids []string `json:"sampleRids"`
	// HistoricalMatchCount: the stored row's counter when the preview
	// names a pattern (the edit surface's "matched N times" chip).
	HistoricalMatchCount int64 `json:"historicalMatchCount"`
	// LastMatchedAt rides the same row read.
	LastMatchedAt *int64 `json:"lastMatchedAt,omitempty"`
}

// previewPatternPair walks the project's visible failures (keyset
// chunks on the read pool) and answers the breadth numbers. The walk
// is exact — the 10% gate must not guess — and compiles the pair once.
func (s *Service) previewPatternPair(ctx context.Context, project, messageRe, traceRe string) (*CustomPatternPreview, error) {
	matcher := compileOverridePair(messageRe, traceRe)
	out := &CustomPatternPreview{MessageRe: messageRe, TraceRe: traceRe, SampleRids: []string{}}
	var lastCreatedAt int64
	var lastRid int64
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT r.id, r.rid, r.created_at, r.message, r.trace,
		        (SELECT COUNT(*) FROM defect_occurrences mo WHERE mo.result_id = r.id AND mo.link_kind = 'match')
		 FROM test_results r
		 WHERE r.status IN ('failed','broken') AND r.hidden = 0
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)
		   AND r.project_id = ?
		   AND (r.created_at > ? OR (r.created_at = ? AND r.rid > ?))
		 ORDER BY r.created_at, r.rid
		 LIMIT 500`), project, lastCreatedAt, lastCreatedAt, lastRid)
		if err != nil {
			return nil, fmt.Errorf("pattern preview scan: %w", err)
		}
		type pvRow struct {
			id        string
			rid       int64
			createdAt int64
			message   string
			trace     string
			matchHeld int64
		}
		var batch []pvRow
		for rows.Next() {
			var r pvRow
			if err := rows.Scan(&r.id, &r.rid, &r.createdAt, &r.message, &r.trace, &r.matchHeld); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the page loop: a defer would stack one close per page until the function returns
				return nil, err
			}
			batch = append(batch, r)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
		if len(batch) == 0 {
			break
		}
		for _, r := range batch {
			out.Total++
			if !matcher.matches(preNormalize(r.message), preNormalize(r.trace)) {
				continue
			}
			out.Matched++
			if r.matchHeld > 0 {
				out.Owned++
			} else {
				out.Unowned++
			}
			if len(out.SampleRids) < previewSampleCap {
				out.SampleRids = append(out.SampleRids, r.id)
			}
		}
		last := batch[len(batch)-1]
		lastCreatedAt, lastRid = last.createdAt, last.rid
		if len(batch) < 500 {
			break
		}
	}
	if out.Total > 0 {
		out.Percent = float64(out.Matched) * 100.0 / float64(out.Total)
	}
	out.NeedsConfirm = out.Total >= breadthConfirmFloor && out.Percent > breadthConfirmThreshold
	return out, nil
}

// customPatternTx loads one pattern row inside a transaction.
func (s *Service) customPatternTx(ctx context.Context, tx *sql.Tx, project, id string) (*customPatternRow, error) {
	row := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT `+customPatternCols+` FROM custom_patterns WHERE project_id = ? AND id = ?`), project, id)
	p, err := scanCustomPattern(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("custom pattern", id)
	}
	if err != nil {
		return nil, fmt.Errorf("load custom pattern: %w", err)
	}
	return p, nil
}

// PreviewCustomPattern is the authoring surface's "Check on server":
// an explicit pair (create) or a stored pattern's pair with optional
// edits (edit), evaluated read-only. Carries the row's historical
// match count when a pattern is named.
func (s *Service) PreviewCustomPattern(ctx context.Context, project string, patternID, messageRe, traceRe string) (*CustomPatternPreview, error) {
	if patternID != "" {
		p, err := s.GetCustomPattern(ctx, project, patternID)
		if err != nil {
			return nil, err
		}
		if messageRe == "" && traceRe == "" {
			messageRe, traceRe = p.MessageRe, p.TraceRe
		}
		pv, err := s.previewPatternPair(ctx, project, messageRe, traceRe)
		if err != nil {
			return nil, err
		}
		pv.HistoricalMatchCount = p.MatchCount
		pv.LastMatchedAt = p.LastMatchedAt
		return pv, nil
	}
	if err := validatePatternPair(messageRe, traceRe); err != nil {
		return nil, err
	}
	return s.previewPatternPair(ctx, project, messageRe, traceRe)
}

// customEditApplied reports what an edit's synchronous pass did.
type customEditApplied struct {
	detached int // occurrences split off (re-entered triage)
	released int // fingerprint claims released
	absorbed int // open suggestions the broadened pair resolved
	attached int // occurrence rows the absorb WROTE
	// releasedClaims are the registry claims the narrowing deleted,
	// collected INSIDE the Tx (no I/O there) in the release loop's order;
	// the entry point writes their audit rows AFTER its commit
	// (auditReleasedClaims): the write pool's one connection is the Tx's.
	releasedClaims []releasedClaim
}

// releasedClaim is one registry claim the narrowing deleted: the shape's
// typed fingerprint, the audit row's before state.
type releasedClaim struct {
	fpType      string
	fingerprint string
}

// auditReleasedClaims writes one defect.fingerprint_claim.release row per
// claim a narrowing deleted, on the caller's context. It runs ONLY after
// the save's commit and before its summary row: the audit writer is bound
// to the SQLite write pool's single connection, which an open Tx holds
// (a statement issued inside the Tx waits on itself). A row that fails to
// write is logged by the writer with the action named and never undoes
// the committed save.
func (s *Service) auditReleasedClaims(ctx context.Context, actor, defectID string, claims []releasedClaim) {
	for _, c := range claims {
		s.auditf(ctx, actor, "defect.fingerprint_claim.release", "defect:"+defectID,
			map[string]any{"fingerprint": c.fingerprint, "fpType": c.fpType},
			map[string]any{"reason": "custom pattern narrowing split the shape off"})
	}
}

// UpdateCustomPattern edits one rule. The synchronous law: a regex
// change re-matches the pattern's OWN world (the target's match-kind
// occurrences the new pair no longer claims detach and re-resolve,
// covered open suggestions absorb); a standalone's regex edit rehashes
// its pattern-born defect in the same tx; mode/target/auto_merge
// changes maintain the no-resurrection gate; deactivation releases.
// NEVER a project-wide rescan (the no-backfill default — the optional
// job is custom_backfill.go's).
func (s *Service) UpdateCustomPattern(ctx context.Context, actor, project, id string, in CustomPatternInput) (out *CustomPattern, err error) {
	caller := ctx
	tx, save, done, err := s.beginPatternSaveTx(ctx)
	if err != nil {
		return nil, err
	}
	ctx = save // THE BUDGET (fix-triage-followups B1): the budgeted context from here to the commit
	defer func() {
		_ = tx.Rollback()
		err = patternSaveErr(caller, save, err)
		done()
	}()
	seq := ids.NewEventSequencer()
	old, err := s.customPatternTx(ctx, tx, project, id)
	if err != nil {
		return nil, err
	}
	// THE PLUGIN RULES' LIFECYCLES (openspec add-plugin-supplied-rules,
	// R-R10): an EDIT ADOPTS an auto_merged row — the accept with the
	// edits, the human becomes its author and the row leaves the fence.
	// This transaction has written nothing; the write pool is the single
	// serialized writer, so it is released BEFORE the accept opens its
	// own (a second BeginTx on the held connection would wait forever).
	// The accept takes its own budget, on the CALLER's context (B1: the
	// adoption's answer is the accept's, never this save's 503).
	// A proposed or revoked row is not editable: accept it (the accept
	// body carries the edits). Authored and accepted rows: today's path.
	switch old.Lifecycle {
	case LifecycleAutoMerged:
		if err := tx.Rollback(); err != nil {
			return nil, err
		}
		done()
		ctx = caller
		return s.AcceptPluginRule(ctx, actor, project, id, in)
	case LifecycleProposed, LifecycleRevoked:
		return nil, patternNotAProposal(id, old.Lifecycle)
	}
	messageRe, traceRe := old.MessageRe, old.TraceRe
	regexChanged := false
	if in.MessageRe != nil && *in.MessageRe != messageRe {
		messageRe = *in.MessageRe
		regexChanged = true
	}
	if in.TraceRe != nil && *in.TraceRe != traceRe {
		traceRe = *in.TraceRe
		regexChanged = true
	}
	if regexChanged {
		if err := validatePatternPair(messageRe, traceRe); err != nil {
			return nil, err
		}
		if dup, derr := s.dupActivePatternTx(ctx, tx, project, messageRe, traceRe, id); derr != nil {
			return nil, derr
		} else if dup != "" {
			return nil, conflict("an active custom pattern with this regex pair already exists (%s)", dup)
		}
		pv, perr := s.previewPatternPair(ctx, project, messageRe, traceRe)
		if perr != nil {
			return nil, perr
		}
		if pv.NeedsConfirm && !in.ConfirmBreadth {
			return nil, &BreadthError{preview: pv}
		}
	}
	mode := old.Mode
	if in.Mode != nil && *in.Mode != "" {
		mode = *in.Mode
	}
	if mode != ModeReplace && mode != ModeSupplement {
		return nil, badReq("mode must be replace or supplement, got %q", mode)
	}
	autoMerge := old.AutoMerge
	if in.AutoMerge != nil {
		autoMerge = *in.AutoMerge
	}
	target := old.TargetDefectID
	retargeted := false
	if in.TargetDefectID != nil {
		nt := strings.TrimSpace(*in.TargetDefectID)
		if nt != target {
			retargeted = true
			target = nt
		}
	}
	priority := old.Priority
	if in.Priority != nil {
		priority = *in.Priority
	}
	active := old.Active
	deactivating := false
	if in.Active != nil {
		na := *in.Active
		if !na && old.Active {
			deactivating = true
		}
		active = na
	}
	// The 2×2 validation on the NEW shape.
	if target == "" {
		if in.AutoMerge != nil && autoMerge {
			return nil, badReq("auto_merge needs a signature reference; a standalone pattern always attaches to its own pattern-born defect")
		}
		if in.Mode != nil && mode == ModeSupplement {
			return nil, badReq("mode %q needs a signature reference: replace|supplement only apply WITH a ref", mode)
		}
		autoMerge = true
	} else {
		if _, _, _, _, _, err := s.GetDefect(ctx, project, target); err != nil {
			return nil, err
		}
	}
	// REVIEW FIX 10 (the dead standalone): a REF'D custom retargeted to
	// standalone would probe a pattern-born defect that does not exist
	// (the old target's defect was never pattern-born; nothing mints one
	// on a retarget) — the pattern would silently never match. Refuse.
	if old.TargetDefectID != "" && target == "" {
		return nil, badReq("retargeting a referenced custom to standalone is not supported: no pattern-born defect exists for the hash (delete the pattern and create a fresh standalone instead)")
	}
	// A standalone regex edit rehashes the pattern-born defect — the
	// registry rewrite (occurrences keep their links: they were routed
	// by the pattern, and the pattern's identity is the row, not the
	// hash). Only for a pattern that STAYS standalone; a retarget to a
	// ref keeps the defect untouched (it is a defect like any other now).
	var applied customEditApplied
	if regexChanged && old.TargetDefectID == "" && target == "" {
		if err := s.rehashPatternBornTx(ctx, tx, seq, actor, project, old.MessageRe, old.TraceRe, messageRe, traceRe); err != nil {
			return nil, err
		}
	}
	// THE ROW WRITE PRECEDES EVERY RE-MATCH IN THIS TX (openspec
	// fix-pattern-update-order): the narrowing below re-matches through
	// the Tx, whose tier 0 reads the customs; written first, it reads the
	// EDITED row (pair, target, mode, auto_merge, active), never the old
	// pair that would re-attach the split-off occurrence.
	//
	// THE LOCK ORDER (fix-triage-followups, design 1.2): the old target's
	// row and the new target's — the two defects the gate upkeep and the
	// release below write — are locked BEFORE the pattern row, the live
	// attach's own order (it locks the defect, bumps the pattern last).
	// The standalone rehash above is a defect write BEFORE the row:
	// lawful without the helper.
	if err := s.lockDefectRowsTx(ctx, tx, old.TargetDefectID, target); err != nil {
		return nil, err
	}
	now := nowMillis()
	var targetID any
	if target != "" {
		targetID = target
	}
	// under the savepoint (design 5, R2): REVIEW FIX 11's race (a
	// reactivation or a concurrent pair change that won the unique index
	// between the probe and the UPDATE) is the honest 409 on both engines
	conflictErr, werr := s.patternRowWriteTx(ctx, tx, project, messageRe, traceRe, id, func() error {
		_, ierr := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE custom_patterns SET message_re = ?, trace_re = ?, target_defect_id = ?,
		     priority = ?, mode = ?, auto_merge = ?, active = ?, updated_at = ?
		 WHERE id = ? AND project_id = ?`),
			messageRe, traceRe, targetID, priority, mode, boolToInt(autoMerge), boolToInt(active), now, id, project)
		return ierr
	})
	if conflictErr != nil {
		return nil, conflictErr
	}
	if werr != nil {
		return nil, fmt.Errorf("update custom pattern: %w", werr)
	}
	// A ref'd regex change re-matches the (possibly new) target's own
	// world synchronously — ONLY for replace customs (review fix 5: a
	// supplement never touches the target's computed world; the computed
	// match staying put IS the supplement contract, and detaching the
	// target's occurrences would reopen history nobody asked to move).
	// With auto_merge off the absorb re-targets suggestions at most,
	// never attaches (the confirm gate).
	if regexChanged && target != "" && mode == ModeReplace && active {
		var tgt *Defect
		tgt, err = s.defectTxVis(ctx, tx, project, target)
		if err != nil {
			return nil, err
		}
		// THE GATE BEFORE THE RE-MATCH (the delegated save's ordering
		// law): a replace custom's narrowing releases the target's
		// suggest-role claims before the split-off shapes re-enter
		// matching — the fresh suggestions must be plain.
		if _, err := s.setOverrideGateTx(ctx, tx, seq, actor, project, target, true, id); err != nil {
			return nil, err
		}
		applied, err = s.applyCustomNarrowingTx(ctx, tx, seq, tgt, messageRe, traceRe, autoMerge, actor)
		if err != nil {
			return nil, err
		}
	}
	// THE NO-RESURRECTION GATE maintenance (r3 spot 1): sets happen at
	// create/edit time only (a merge re-point never flips the
	// survivor); clears when no active replace custom targets the
	// defect. Retargets maintain BOTH sides; replace→supplement clears;
	// supplement→replace sets. Deactivation releases the gate too.
	if old.TargetDefectID != "" && old.Mode == ModeReplace && old.Active {
		if deactivating || retargeted || mode != ModeReplace {
			if _, err := s.setOverrideGateTx(ctx, tx, seq, actor, project, old.TargetDefectID, false, id); err != nil {
				return nil, err
			}
		}
	}
	if target != "" && mode == ModeReplace && active {
		if _, err := s.setOverrideGateTx(ctx, tx, seq, actor, project, target, true, id); err != nil {
			return nil, err
		}
	}
	// Deactivation is a CLEAR: release what the pattern routed (the
	// claim release, fix 6 — occurrences AND aliases re-resolve).
	if deactivating {
		if _, err := s.releaseCustomTx(ctx, tx, seq, actor, old); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	done()
	ctx = caller // the rows after the commit and the reload ride the caller's context (B1)
	s.auditReleasedClaims(ctx, actor, target, applied.releasedClaims)
	s.auditf(ctx, actor, "pattern.update", "pattern:"+id, old.CustomPattern, map[string]any{
		"messageRe": messageRe, "traceRe": traceRe, "targetDefectId": target,
		"mode": mode, "autoMerge": autoMerge, "priority": priority, "active": active,
		"detached": applied.detached, "released": applied.released,
		"absorbed": applied.absorbed, "breadthConfirmed": in.ConfirmBreadth,
	})
	return s.GetCustomPattern(ctx, project, id)
}

// rehashPatternBornTx rewrites the pattern-born defect's registry key
// when a standalone custom's regex changes: the new pattern hash and
// type, the new signature lines, message_key ” (the message-only tier
// stays excluded by construction). Occurrences keep their links (the
// ruling above).
func (s *Service) rehashPatternBornTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, actor, project, oldMsg, oldTrace, newMsg, newTrace string) error {
	oldFp := patternFingerprintOf(oldMsg, oldTrace)
	oldType := patternFPType(oldMsg, oldTrace)
	var defectID string
	err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id FROM defects WHERE project_id = ? AND fingerprint = ? AND fp_type = ?`),
		project, oldFp, oldType).Scan(&defectID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // the pattern-born defect is gone (merged away): nothing to rewrite
	}
	if err != nil {
		return fmt.Errorf("probe pattern-born defect: %w", err)
	}
	sigJSON, merr := json.Marshal(patternSignatureOf(newMsg, newTrace))
	if merr != nil {
		return merr
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE defects SET fingerprint = ?, fp_type = ?, signature = ?, message_key = '', updated_at = ?
		 WHERE id = ?`),
		patternFingerprintOf(newMsg, newTrace), patternFPType(newMsg, newTrace), string(sigJSON), nowMillis(), defectID); err != nil {
		return fmt.Errorf("rehash pattern-born defect: %w", err)
	}
	return emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
		"defectId": defectID, "change": "pattern-rehash",
	})
}

// applyCustomNarrowingTx is the custom-world twin of the override
// save's synchronous pass, scoped to ONE target (and to REPLACE
// customs only — review fix 5): occurrences the NEW pair no longer
// claims detach and re-enter the matching order (their shape claims on
// this defect release first — tier 1b must not recapture the split),
// and open suggestions the broadened pair covers absorb. With
// autoMerge ON the absorb resolves confirmed WITH its attach (the
// absorb-attach law); with autoMerge OFF it RETARGETS at most — the
// covered open suggestion's candidate becomes the target (the confirm
// gate's queue), never an attach (fix 5: matches arrive as
// suggestions). The walk is bounded to the defect's own occurrences —
// never a project-wide scan (the no-backfill default).
func (s *Service) applyCustomNarrowingTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer,
	tgt *Defect, messageRe, traceRe string, autoMerge bool, actor string) (customEditApplied, error) {
	out := customEditApplied{}
	matcher := compileOverridePair(messageRe, traceRe)
	cfg := s.fpCfgFor(ctx, tx, tgt.ProjectID)
	rows, err := tx.QueryContext(ctx, s.db.Rebind(`SELECT o.result_id, o.case_id, o.testrun_id, r.status, r.message, r.trace,
		        COALESCE(r.stable_key,''), r.created_at
		 FROM defect_occurrences o JOIN test_results r ON r.id = o.result_id
		 WHERE o.defect_id = ? AND o.link_kind = 'match' AND r.hidden = 0
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
		 ORDER BY o.created_at`), tgt.ID)
	if err != nil {
		return out, fmt.Errorf("load occurrences for re-match: %w", err)
	}
	defer rows.Close()
	type rematch struct{ in matchInput }
	var queue []rematch
	for rows.Next() {
		var in matchInput
		if err := rows.Scan(&in.resultID, &in.caseID, &in.testRunID, &in.status,
			&in.message, &in.trace, &in.stableKey, &in.resultCreatedAt); err != nil {
			return out, err
		}
		in.project = tgt.ProjectID
		if matcher.matches(preNormalize(in.message), preNormalize(in.trace)) {
			continue // still claimed by the new pattern
		}
		queue = append(queue, rematch{in: in})
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	// THE CLAIM RELEASE (fix 6): the shapes being split off leave this
	// defect in EVERY type before the re-match — otherwise tier 1b
	// recaptures the detached occurrence and the split undoes itself.
	seen := map[string]bool{}
	for _, rm := range queue {
		shapes := s.shapesOfResultTx(ctx, tx, s.db.Rebind, cfg, rm.in)
		for _, sh := range shapes {
			if sh.hash == "" || seen[sh.fpType+"\x00"+sh.hash] {
				continue
			}
			seen[sh.fpType+"\x00"+sh.hash] = true
			res, rerr := tx.ExecContext(ctx, s.db.Rebind(
				`DELETE FROM defect_fingerprint_aliases WHERE project_id = ? AND fp_type = ? AND fingerprint = ? AND defect_id = ?`),
				tgt.ProjectID, sh.fpType, sh.hash, tgt.ID)
			if rerr != nil {
				return out, fmt.Errorf("release narrowed-away fingerprint claim: %w", rerr)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				out.released += int(n)
				out.releasedClaims = append(out.releasedClaims, releasedClaim{fpType: sh.fpType, fingerprint: sh.hash})
			}
		}
	}
	for _, rm := range queue {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`DELETE FROM defect_occurrences WHERE defect_id = ? AND result_id = ? AND link_kind = 'match'`), tgt.ID, rm.in.resultID); err != nil {
			return out, fmt.Errorf("detach occurrence: %w", err)
		}
		out.detached++
		rm.in.splitFromDefect = tgt.ID
		if err := s.matchResultTx(ctx, tx, seq, rm.in, cfg, nil); err != nil {
			return out, fmt.Errorf("re-match detached occurrence: %w", err)
		}
	}
	if out.detached > 0 {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET occurrences = (SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
		   last_occurrence_at = (SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
		   updated_at = ? WHERE id = ?`), tgt.ID, tgt.ID, nowMillis(), tgt.ID); err != nil {
			return out, fmt.Errorf("recount occurrences: %w", err)
		}
	}
	// Absorb: open fingerprint suggestions the broadened pair covers
	// resolve confirmed — with the attach (the absorb-attach fix, the
	// same law the override save carries). Candidates: rows pointing at
	// this defect and unowned rows; another human's explicit target is
	// left for that human.
	srows, err := tx.QueryContext(ctx, s.db.Rebind(`SELECT sg.id, sg.sample_status, sg.sample_message, sg.sample_trace, COALESCE(sg.case_id,''), COALESCE(sg.result_id,'')
		 FROM triage_suggestions sg
		 WHERE sg.project_id = ? AND sg.kind = 'fingerprint' AND sg.state = 'open'
		   AND (sg.defect_id = ? OR sg.defect_id IS NULL OR sg.defect_id = '')`), tgt.ProjectID, tgt.ID)
	if err != nil {
		return out, fmt.Errorf("load absorbable suggestions: %w", err)
	}
	defer srows.Close()
	type absorbable struct{ id, caseID, resultID string }
	var absorb []absorbable
	for srows.Next() {
		var ab absorbable
		var st, msg, tr string
		if err := srows.Scan(&ab.id, &st, &msg, &tr, &ab.caseID, &ab.resultID); err != nil {
			return out, err
		}
		if matcher.matches(preNormalize(msg), preNormalize(tr)) {
			absorb = append(absorb, ab)
		}
	}
	if err := srows.Err(); err != nil {
		return out, err
	}
	for _, ab := range absorb {
		if !autoMerge {
			// REVIEW FIX 5 (auto_merge off): the absorb RETARGETS at most —
			// the covered open suggestion's candidate becomes the target
			// (the human confirms from the queue); no resolution, no
			// attach. Matches arrive as suggestions; that is the 2×2's
			// confirm-gate cell, and an attach here would bypass it.
			if _, err := tx.ExecContext(ctx, s.db.Rebind(
				`UPDATE triage_suggestions SET defect_id = ?, updated_at = ?
				 WHERE id = ? AND state = 'open' AND (defect_id IS NULL OR defect_id = '' OR defect_id = ?)`),
				tgt.ID, nowMillis(), ab.id, tgt.ID); err != nil {
				return out, fmt.Errorf("retarget suggestion: %w", err)
			}
			out.absorbed++
			continue
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE triage_suggestions SET state = 'confirmed', resolution = ?, defect_id = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
			 WHERE id = ? AND state = 'open'`), ResPatternAbsorb, tgt.ID, nowMillis(), actor, nowMillis(), ab.id); err != nil {
			return out, fmt.Errorf("absorb suggestion: %w", err)
		}
		out.absorbed++
		if ab.resultID == "" {
			continue
		}
		if runID := testRunOfResult(ctx, tx, s.db.Rebind, ab.resultID); runID != "" {
			// THE MATCH-LINK GATE (review fix 1): the absorb-attach consults
			// the holder — a foreign primary stays (the evidence the
			// suggestion carried is the queue's answer, not a steal).
			added, _, aerr := s.attachMatchTx(ctx, tx, seq, tgt, ab.resultID, ab.caseID, tgt.ProjectID, runID,
				resultCreatedAtTx(ctx, tx, s.db.Rebind, ab.resultID), false, actor, attachPlan{})
			if aerr != nil {
				return out, fmt.Errorf("absorb-attach occurrence: %w", aerr)
			}
			if added {
				out.attached++
			}
			if err := s.linkCaseTx(ctx, tx, seq, tgt.ProjectID, tgt.ID, ab.caseID, actor); err != nil {
				return out, fmt.Errorf("absorb-link case: %w", err)
			}
		}
	}
	return out, nil
}

// DeleteCustomPattern removes the rule AND releases what it routed
// (the clear, fix 6): the target's occurrences the pattern matched
// detach, their shape claims on the target release, and every released
// failure re-resolves through the ladder (computed fingerprints first,
// then suggestions — matchResultTx's own order). A standalone custom's
// occurrences KEEP their links (they are the pattern-born defect's own
// history, not stolen claims; the defect lives on, closed to new
// matches). The no-resurrection gate clears when no other active
// replace custom targets the defect. NEVER a project-wide scan.
func (s *Service) DeleteCustomPattern(ctx context.Context, actor, project, id string) (err error) {
	caller := ctx
	tx, save, done, err := s.beginPatternSaveTx(ctx)
	if err != nil {
		return err
	}
	ctx = save // THE BUDGET (fix-triage-followups B1): the budgeted context from here to the commit
	defer func() {
		_ = tx.Rollback()
		err = patternSaveErr(caller, save, err)
		done()
	}()
	seq := ids.NewEventSequencer()
	old, err := s.customPatternTx(ctx, tx, project, id)
	if err != nil {
		return err
	}
	// THE LOCK ORDER (fix-triage-followups, design 1.2): the old target's
	// row — the release below writes it — before the pattern row, the
	// live attach's own order (it locks the defect, bumps the pattern last).
	if err := s.lockDefectRowsTx(ctx, tx, old.TargetDefectID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM custom_patterns WHERE id = ? AND project_id = ?`), id, project); err != nil {
		return fmt.Errorf("delete custom pattern: %w", err)
	}
	applied, err := s.releaseCustomTx(ctx, tx, seq, actor, old)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	done()
	ctx = caller // the row after the commit rides the caller's context (B1)
	s.auditf(ctx, actor, "pattern.delete", "pattern:"+id, old.CustomPattern, map[string]any{
		"detached": applied.detached, "released": applied.released,
	})
	return nil
}

// releaseCustomTx is the clear's core (also the deactivation path):
// the row is already gone/inactive, so the re-resolve can never
// re-capture through this pattern. REVIEW FIX 4: mode-aware — a
// SUPPLEMENT custom's world is the custom-kind evidence rows it wrote
// (never the target's match links); releasing it deletes exactly
// those rows (identified by the pattern's regex — occurrence rows
// carry no pattern id) and never touches the computed primary. A
// REPLACE custom keeps the match-walk release below.
func (s *Service) releaseCustomTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, actor string, old *customPatternRow) (customEditApplied, error) {
	out := customEditApplied{}
	if old.TargetDefectID == "" {
		// standalone: occurrences keep their links (the ruling); no
		// gate was ever set (only ref'd replace customs set it).
		return out, nil
	}
	if old.Mode == ModeSupplement {
		// REVIEW FIX 4: delete THIS pattern's custom rows, skip the match
		// walk. The old code walked link_kind='match' — the target's
		// COMPUTED occurrences — detaching results the supplement never
		// owned (churning the target's history and reopening fixed
		// defects) while the custom links it DID write lingered forever.
		// No gate was set (only replace sets it), no claims were written
		// (supplements never claim), and custom links are not occurrences
		// — no recount, just the evidence going away.
		tgt, terr := s.defectTx(ctx, tx, old.ProjectID, old.TargetDefectID)
		if terr != nil {
			var apiErr *ingest.APIError
			if errors.As(terr, &apiErr) && apiErr.Status == 404 {
				return out, nil // the target is gone: nothing to release on it
			}
			return out, terr
		}
		matcher := compileOverridePair(old.MessageRe, old.TraceRe)
		rows, rerr := tx.QueryContext(ctx, s.db.Rebind(`SELECT o.result_id, r.message, r.trace
			 FROM defect_occurrences o JOIN test_results r ON r.id = o.result_id
			 WHERE o.defect_id = ? AND o.link_kind = 'custom' AND r.hidden = 0
			   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
			 ORDER BY o.created_at`), tgt.ID)
		if rerr != nil {
			return out, fmt.Errorf("load supplement evidence links: %w", rerr)
		}
		defer rows.Close()
		type evLink struct{ resultID string }
		var doomed []evLink
		for rows.Next() {
			var ev evLink
			var msg, tr string
			if serr := rows.Scan(&ev.resultID, &msg, &tr); serr != nil {
				return out, serr
			}
			if matcher.matches(preNormalize(msg), preNormalize(tr)) {
				doomed = append(doomed, ev) // this pattern's routing (the regex is the only fingerprint the row carries)
			}
		}
		if serr := rows.Err(); serr != nil {
			return out, serr
		}
		for _, ev := range doomed {
			if _, derr := tx.ExecContext(ctx, s.db.Rebind(
				`DELETE FROM defect_occurrences WHERE defect_id = ? AND result_id = ? AND link_kind = 'custom'`), tgt.ID, ev.resultID); derr != nil {
				return out, fmt.Errorf("release supplement evidence link: %w", derr)
			}
			out.detached++
		}
		if out.detached > 0 {
			if err := triageRow(ctx, tx, s.db.Rebind, old.ProjectID, tgt.ID, "", actor,
				fmt.Sprintf("supplement custom pattern %s cleared: %d evidence link(s) removed (the computed matches stay)", old.ID, out.detached)); err != nil {
				return out, err
			}
		}
		return out, nil
	}
	// THE GATE CLEARS FIRST (the release's own law): the released
	// occurrences re-resolve through the ladder — computed fingerprints
	// FIRST — and the target's own computed shape may only re-claim its
	// occurrences while the no-resurrection gate is already down (the
	// r3-spot ordering: a clear-then-resolve that kept the gate up
	// would strand the target's own shape as suggestions).
	if old.Mode == ModeReplace {
		if _, err := s.setOverrideGateTx(ctx, tx, seq, actor, old.ProjectID, old.TargetDefectID, false, old.ID); err != nil {
			return out, err
		}
	}
	tgt, err := s.defectTx(ctx, tx, old.ProjectID, old.TargetDefectID)
	if err != nil {
		var apiErr *ingest.APIError
		if errors.As(err, &apiErr) && apiErr.Status == 404 {
			// the target defect is gone (hard-deleted rows keep no FK):
			// nothing to release on it; the gate is moot.
			return out, nil
		}
		return out, err
	}
	matcher := compileOverridePair(old.MessageRe, old.TraceRe)
	cfg := s.fpCfgFor(ctx, tx, old.ProjectID)
	rows, err := tx.QueryContext(ctx, s.db.Rebind(`SELECT o.result_id, o.case_id, o.testrun_id, r.status, r.message, r.trace,
		        COALESCE(r.stable_key,''), r.created_at
		 FROM defect_occurrences o JOIN test_results r ON r.id = o.result_id
		 WHERE o.defect_id = ? AND o.link_kind = 'match' AND r.hidden = 0
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
		 ORDER BY o.created_at`), tgt.ID)
	if err != nil {
		return out, fmt.Errorf("load released occurrences: %w", err)
	}
	defer rows.Close()
	type rematch struct{ in matchInput }
	var queue []rematch
	for rows.Next() {
		var in matchInput
		if err := rows.Scan(&in.resultID, &in.caseID, &in.testRunID, &in.status,
			&in.message, &in.trace, &in.stableKey, &in.resultCreatedAt); err != nil {
			return out, err
		}
		in.project = old.ProjectID
		if matcher.matches(preNormalize(in.message), preNormalize(in.trace)) {
			queue = append(queue, rematch{in: in}) // everything the pattern routed releases
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	seen := map[string]bool{}
	for _, rm := range queue {
		shapes := s.shapesOfResultTx(ctx, tx, s.db.Rebind, cfg, rm.in)
		for _, sh := range shapes {
			if sh.hash == "" || seen[sh.fpType+"\x00"+sh.hash] {
				continue
			}
			seen[sh.fpType+"\x00"+sh.hash] = true
			res, rerr := tx.ExecContext(ctx, s.db.Rebind(
				`DELETE FROM defect_fingerprint_aliases WHERE project_id = ? AND fp_type = ? AND fingerprint = ? AND defect_id = ?`),
				old.ProjectID, sh.fpType, sh.hash, tgt.ID)
			if rerr != nil {
				return out, fmt.Errorf("release cleared pattern's fingerprint claim: %w", rerr)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				out.released += int(n)
			}
		}
	}
	for _, rm := range queue {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`DELETE FROM defect_occurrences WHERE defect_id = ? AND result_id = ? AND link_kind = 'match'`), tgt.ID, rm.in.resultID); err != nil {
			return out, fmt.Errorf("detach released occurrence: %w", err)
		}
		out.detached++
		rm.in.splitFromDefect = tgt.ID
		if err := s.matchResultTx(ctx, tx, seq, rm.in, cfg, nil); err != nil {
			return out, fmt.Errorf("re-resolve released occurrence: %w", err)
		}
	}
	if out.detached > 0 {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET occurrences = (SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
		   last_occurrence_at = (SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
		   updated_at = ? WHERE id = ?`), tgt.ID, tgt.ID, nowMillis(), tgt.ID); err != nil {
			return out, fmt.Errorf("recount occurrences: %w", err)
		}
		if err := triageRow(ctx, tx, s.db.Rebind, old.ProjectID, tgt.ID, "", actor,
			fmt.Sprintf("custom pattern %s cleared: %d occurrence(s) re-entered triage, %d claim(s) released", old.ID, out.detached, out.released)); err != nil {
			return out, err
		}
	}
	return out, nil
}
