// Case-description manual surface (openspec add-case-descriptions-
// versions): the pin semantics, the tagged revision history, and the
// revision reads. The AUTO sync lives in internal/ingest (the batch
// path); THIS file is the human side:
//
//   - SetCaseDescription: a manual edit writes the description, PINS
//     the case (later results stop overwriting), appends one revision
//     (kind description) tagged with the version label's current value
//     when cases.version_label is configured, and writes the audit row
//     the Activity timeline renders (the ONE changelog — every
//     revision's audit row carries the revision id/number/tag).
//   - ResetCaseDescription: the un-pin — re-syncs from the case's
//     newest result (result_descriptions) and appends the pin
//     revision.
//   - Revisions append on MANUAL edits only: whether SYNCED changes
//     append too is BLOCKED on the owner's ruling; the hook stays
//     clean for it.
//
// The version tag capture (the owner's combine rule): the qualified
// key label:<kind> reads the case's latest result's LABELS;
// property:<key> reads that result's RUN's properties. The tag NEVER
// replaces the increment — it rides beside it.
package query

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// nowMsCaseDesc is the plane's clock.
func nowMsCaseDesc() int64 { return time.Now().UnixMilli() }

// CaseDescriptionView is the case's description block (the case view
// seam — the web lane renders it with the pin state and the promoted
// label chips).
type CaseDescriptionView struct {
	CaseID        string        `json:"caseId"`
	Description   string        `json:"description"`
	Pinned        bool          `json:"pinned"`
	SourceAt      int64         `json:"sourceAt,omitempty"` // result time the synced value came from (0 = manual/never)
	Labels        []model.Label `json:"labels,omitempty"`   // the promoted case-level set (kind asc, value asc)
	RevisionCount int64         `json:"revisionCount"`
}

// CaseRevisionItem is one revision row (the Activity tab's history
// list; the audit timeline carries the same number/tag — this read is
// the value-carrying complement).
type CaseRevisionItem struct {
	ID        string `json:"id"` // crev_ + 32 hex (display law: prefix + last 7)
	Number    int64  `json:"number"`
	Kind      string `json:"kind"` // description | labels | pin
	Tag       string `json:"tag,omitempty"`
	Author    string `json:"author"`
	Value     string `json:"value,omitempty"` // the new value (bounded)
	CreatedAt int64  `json:"createdAt"`
}

// CaseVersionLabelView is the project's effective-settings read's answer
// for the version label (openspec effective-version-label, F1): exactly
// two members, always present. Value is the parsed key, "" for off, or
// null where the instance row that applies parses to a key and is
// flagged secret; Source is the plane that answered.
type CaseVersionLabelView struct {
	Value  *string `json:"value"`
	Source string  `json:"source"` // project | global | default
}

// The three source words of CaseVersionLabelView: the project's own row,
// the instance's row (the plane the web's Settings page calls global),
// or neither (off).
const (
	caseVersionLabelSourceProject = "project"
	caseVersionLabelSourceGlobal  = "global"
	caseVersionLabelSourceDefault = "default"
)

// caseVersionLabel is the resolver's whole answer: the key in force, the
// plane that answered and, for the instance's row, whether it is flagged
// secret. The revision's tag and the project's effective read both take
// it from ONE walk (S1), so the read can never state a label the server
// does not apply.
type caseVersionLabel struct {
	Key    model.CaseVersionKey
	Source string
	Secret bool
}

// view renders the resolver's answer for the wire (F1's table): the
// parsed key, "" for off on either plane, null where the instance row
// that applies parses to a key and is flagged secret (S4: the flag means
// write-only, for every reader alike; the parse comes first, so a
// flagged text that is no key is off), "" and default where no row stands.
func (c caseVersionLabel) view() CaseVersionLabelView {
	v := CaseVersionLabelView{Source: c.Source}
	switch {
	case c.Key.Off():
		off := ""
		v.Value = &off
	case c.Secret:
		// null: it applies, its text is not stated
	default:
		s := c.Key.String()
		v.Value = &s
	}
	return v
}

// CaseDescription reads the case's description block.
func (s *Service) CaseDescription(ctx context.Context, org, project, caseID string) (*CaseDescriptionView, *ingest.APIError) {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, aerr
	}
	v := &CaseDescriptionView{CaseID: caseID}
	var labelsRaw string
	var revCount int64
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT description, description_pinned, description_source_at, labels_json,
			(SELECT COUNT(*) FROM case_revisions r WHERE r.case_id = test_cases.id)
		 FROM test_cases WHERE id = ? AND project_id = ? AND org_id = ?`),
		caseID, project, org)
	var pinned int
	if err := row.Scan(&v.Description, &pinned, &v.SourceAt, &labelsRaw, &revCount); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("case", caseID)
		}
		return nil, s.internalQ(err)
	}
	v.Pinned = pinned == 1
	v.RevisionCount = revCount
	if labelsRaw != "" {
		_ = json.Unmarshal([]byte(labelsRaw), &v.Labels)
	}
	return v, nil
}

// SetCaseDescription writes a MANUAL description edit: pin + revision
// + audit row, one transaction. The edit pins the case — later results
// stop overwriting (reset to re-sync).
func (s *Service) SetCaseDescription(ctx context.Context, org, project, caseID, actor, description string) (*CaseRevisionItem, *ingest.APIError) {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, aerr
	}
	if len(description) > model.MaxCaseDescriptionBytes {
		return nil, badReq("bad-case-description",
			"description exceeds %d bytes", model.MaxCaseDescriptionBytes)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	now := nowMsCaseDesc()
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE test_cases SET description = ?, description_hash = ?, description_pinned = 1,
		 description_source_at = 0 WHERE id = ? AND project_id = ?`),
		description, model.DescriptionSyncHash(description), caseID, project)
	if err != nil {
		return nil, s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("case", caseID)
	}
	rev, aerr := s.appendCaseRevisionTx(ctx, tx, org, project, caseID,
		model.CaseRevisionDescription, actor, description, now)
	if aerr != nil {
		return nil, aerr
	}
	if err := s.emitCaseDescEventTx(ctx, tx, project, actor, caseID, "edit", description); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return rev, nil
}

// ResetCaseDescription un-pins and re-syncs from the case's NEWEST
// result (by result time — the same LAST rule the ingest sync uses).
// A case whose newest result carried no description resets to empty:
// "the last result's description" is honestly nothing.
func (s *Service) ResetCaseDescription(ctx context.Context, org, project, caseID, actor string) (*CaseDescriptionView, *CaseRevisionItem, *ingest.APIError) {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, nil, aerr
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	now := nowMsCaseDesc()

	// The newest result BY RESULT TIME and its description.
	var desc string
	var sourceAt int64
	err = tx.QueryRowContext(ctx, s.db.Rebind(`
		SELECT COALESCE(rd.description, ''),
		       CASE WHEN r.stop_ms > 0 THEN r.stop_ms
		            WHEN r.start_ms > 0 THEN r.start_ms
		            ELSE r.created_at END
		FROM test_results r
		JOIN testruns l ON l.id = r.testrun_id
		LEFT JOIN result_descriptions rd ON rd.result_rid = r.rid
		WHERE r.case_id = ? AND r.hidden = 0 AND l.hidden = 0
		ORDER BY CASE WHEN r.stop_ms > 0 THEN r.stop_ms
		              WHEN r.start_ms > 0 THEN r.start_ms
		              ELSE r.created_at END DESC, r.rid DESC
		LIMIT 1`), caseID).Scan(&desc, &sourceAt)
	if errors.Is(err, sql.ErrNoRows) {
		desc, sourceAt = "", 0
	} else if err != nil {
		return nil, nil, s.internalQ(err)
	}
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE test_cases SET description = ?, description_hash = ?, description_pinned = 0,
		 description_source_at = ? WHERE id = ? AND project_id = ?`),
		desc, model.DescriptionSyncHash(desc), sourceAt, caseID, project)
	if err != nil {
		return nil, nil, s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, nil, notFound("case", caseID)
	}
	rev, aerr := s.appendCaseRevisionTx(ctx, tx, org, project, caseID,
		model.CaseRevisionPin, actor, desc, now)
	if aerr != nil {
		return nil, nil, aerr
	}
	if err := s.emitCaseDescEventTx(ctx, tx, project, actor, caseID, "reset", desc); err != nil {
		return nil, nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, s.internalQ(err)
	}
	view, aerr := s.CaseDescription(ctx, org, project, caseID)
	if aerr != nil {
		return nil, rev, aerr
	}
	return view, rev, nil
}

// ListCaseRevisions reads the case's revision history (newest first,
// paginated) — the Activity tab's value-carrying complement to the
// audit timeline.
func (s *Service) ListCaseRevisions(ctx context.Context, org, project, caseID string, limit, offset int) ([]CaseRevisionItem, int64, *ingest.APIError) {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, 0, aerr
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM case_revisions WHERE case_id = ?`), caseID).Scan(&total); err != nil {
		return nil, 0, s.internalQ(err)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, number, kind, tag, author, value, created_at
		 FROM case_revisions WHERE case_id = ?
		 ORDER BY number DESC LIMIT ? OFFSET ?`), caseID, limit, offset)
	if err != nil {
		return nil, 0, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []CaseRevisionItem{}
	for rows.Next() {
		var it CaseRevisionItem
		if err := rows.Scan(&it.ID, &it.Number, &it.Kind, &it.Tag, &it.Author, &it.Value, &it.CreatedAt); err != nil {
			return nil, 0, s.internalQ(err)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, s.internalQ(err)
	}
	return out, total, nil
}

// appendCaseRevisionTx appends one revision inside the caller's
// transaction: per-case increment (MAX+1), the version tag captured
// from the case's latest result when cases.version_label is
// configured, and the audit row the changelog renders — atomic with
// the write it explains.
func (s *Service) appendCaseRevisionTx(ctx context.Context, tx *sql.Tx, org, project, caseID,
	kind, actor, value string, now int64) (*CaseRevisionItem, *ingest.APIError) {
	if !model.ValidCaseRevisionKind(kind) {
		return nil, badReq("bad-revision-kind", "revision kind %q is not in the vocabulary", kind)
	}
	author := strings.TrimSpace(actor)
	if author == "" {
		author = "system"
	}
	var number int64
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(MAX(number), 0) + 1 FROM case_revisions WHERE case_id = ?`),
		caseID).Scan(&number); err != nil {
		return nil, s.internalQ(err)
	}
	tag, terr := s.captureRevisionTagTx(ctx, tx, project, caseID)
	if terr != nil {
		return nil, s.internalQ(terr)
	}
	rev := &CaseRevisionItem{
		ID: ids.NewWithPrefix("crev_"), Number: number, Kind: kind,
		Tag: tag, Author: author, Value: boundRevisionValue(value), CreatedAt: now,
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO case_revisions (id, org_id, project_id, case_id, number, kind, tag, author, value, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		rev.ID, org, project, caseID, number, kind, tag, author, rev.Value, now); err != nil {
		return nil, s.internalQ(err)
	}
	// The ONE timeline: the audit row carries the revision id/number/
	// tag, so the existing changelog read (Activity) renders the edit
	// history without a second endpoint or a join.
	after := map[string]any{"revision": rev.ID, "number": number, "kind": kind}
	if tag != "" {
		after["tag"] = tag
	}
	afterValue := rev.Value
	if len(afterValue) > 512 {
		afterValue = afterValue[:512] + "…"
	}
	after["value"] = afterValue
	raw, _ := json.Marshal(after)
	action := model.AuditCaseDescriptionEdit
	if kind == model.CaseRevisionPin {
		action = model.AuditCaseDescriptionReset
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO audit_log (id, org_id, actor, action, target, old_value, new_value, source_ip, created_at)
		VALUES (?, ?, ?, ?, ?, '', ?, '', ?)`),
		ids.New(), org, author, action, "case:"+caseID, string(raw), now); err != nil {
		return nil, s.internalQ(err)
	}
	return rev, nil
}

// captureRevisionTagTx resolves the revision's version tag: the
// project's (or global's) cases.version_label setting, qualified
// label:<kind> | property:<key>; the value reads the case's latest
// result's labels (label:) or that result's RUN's properties
// (property:). "" when unset or the source carries no value — an
// untagged revision is a legal state, never an error.
func (s *Service) captureRevisionTagTx(ctx context.Context, tx *sql.Tx, project, caseID string) (string, error) {
	label, err := s.caseVersionLabelTx(ctx, tx, project)
	if err != nil || label.Key.Off() {
		return "", err
	}
	vk := label.Key
	switch vk.Scope {
	case model.CaseVersionLabelQualifierLabel:
		var val string
		q := `SELECT lv.value FROM test_results r
			JOIN testruns l ON l.id = r.testrun_id
			JOIN result_labels rl ON rl.result_rid = r.rid
			JOIN label_values lv ON lv.id = rl.label_id
			WHERE r.case_id = ? AND r.hidden = 0 AND l.hidden = 0 AND lv.kind = ?
			ORDER BY CASE WHEN r.stop_ms > 0 THEN r.stop_ms
			              WHEN r.start_ms > 0 THEN r.start_ms
			              ELSE r.created_at END DESC, r.rid DESC
			LIMIT 1`
		err = tx.QueryRowContext(ctx, s.db.Rebind(q), caseID, vk.Key).Scan(&val)
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return val, err
	case model.CaseVersionLabelQualifierProperty:
		var val string
		q := `SELECT tp.value FROM test_results r
			JOIN testruns l ON l.id = r.testrun_id
			JOIN testrun_properties tp ON tp.testrun_id = r.testrun_id
			WHERE r.case_id = ? AND r.hidden = 0 AND l.hidden = 0 AND tp.key = ?
			ORDER BY CASE WHEN r.stop_ms > 0 THEN r.stop_ms
			              WHEN r.start_ms > 0 THEN r.start_ms
			              ELSE r.created_at END DESC, r.rid DESC
			LIMIT 1`
		err = tx.QueryRowContext(ctx, s.db.Rebind(q), caseID, vk.Key).Scan(&val)
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return val, err
	}
	return "", nil
}

// caseVersionLabelTx resolves cases.version_label (project > global >
// off) — the plane law the spec states — and names the plane that
// answered and, for the instance's row, its secret flag. It asks the two
// planes that tag revisions and NO other (S2: a user, space or org row of
// the name never answers). A stored value that is no valid key is off on
// either plane, a flagged row alike (S3, S5): the project plane's writers
// refuse the shape, so only a hand-edited row holds one, and the read
// must not turn it into a 500 for every client of the project.
func (s *Service) caseVersionLabelTx(ctx context.Context, tx *sql.Tx, project string) (caseVersionLabel, error) {
	var raw []byte
	err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM project_settings WHERE project_id = ? AND key = ?`),
		project, model.CaseVersionLabelKey).Scan(&raw)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		// Global plane: the settings row. The writer stores a PLAIN string
		// ("label:epic"); some writers wrap in JSON quotes — accept BOTH:
		// JSON-string first, then the raw trimmed value (review fix 6: the
		// JSON-only decode failed on every plain-stored row and the setting
		// never took effect). The flag is read beside the value: a flagged
		// row still tags the revisions and is stated to no reader (S4).
		var graw string
		var secret int
		gerr := tx.QueryRowContext(ctx, s.db.Rebind(
			`SELECT value, secret FROM settings WHERE name = ?`), model.CaseVersionLabelKey).Scan(&graw, &secret)
		if errors.Is(gerr, sql.ErrNoRows) {
			return caseVersionLabel{Source: caseVersionLabelSourceDefault}, nil
		}
		if gerr != nil {
			return caseVersionLabel{}, gerr
		}
		var gs string
		if jerr := json.Unmarshal([]byte(graw), &gs); jerr != nil {
			gs = strings.TrimSpace(graw)
		}
		label := caseVersionLabel{Source: caseVersionLabelSourceGlobal, Secret: secret != 0}
		vk, perr := model.ParseCaseVersionKey(gs)
		if perr != nil {
			return label, nil // corrupt global row: off, never fatal
		}
		label.Key = vk
		return label, nil
	case err != nil:
		return caseVersionLabel{}, err
	default:
		label := caseVersionLabel{Source: caseVersionLabelSourceProject}
		var ps string
		if jerr := json.Unmarshal(raw, &ps); jerr != nil {
			return label, nil // corrupt project row: off, never fatal
		}
		vk, perr := model.ParseCaseVersionKey(ps)
		if perr != nil {
			return label, nil // a project text that is no key: off (S5)
		}
		label.Key = vk
		return label, nil
	}
}

// CaseVersionLabel states the label in force for a project and the plane
// that answered: the resolver's own answer (S1), for the project's
// effective-settings read. The caller checks the project first (S6: the
// list's 404 stands and nothing of the label is read for an unknown
// project), so the read asks no project table; the name is the constant
// (P4), never anything of the request. A database fault is the caller's
// opaque 500 — never a default. One read transaction: one snapshot on
// SQLite; on Postgres (READ COMMITTED) each plane's row has its own.
func (s *Service) CaseVersionLabel(ctx context.Context, project string) (CaseVersionLabelView, *ingest.APIError) {
	tx, err := s.db.Read.BeginTx(ctx, nil)
	if err != nil {
		return CaseVersionLabelView{}, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	label, err := s.caseVersionLabelTx(ctx, tx, project)
	if err != nil {
		return CaseVersionLabelView{}, s.internalQ(err)
	}
	return label.view(), nil
}

// emitCaseDescEventTx writes the SSE outbox row (manual edits only —
// the sync stays silent by design).
func (s *Service) emitCaseDescEventTx(ctx context.Context, tx *sql.Tx, project, actor, caseID, action, description string) error {
	if actor == "" {
		actor = "system"
	}
	payload, err := json.Marshal(map[string]any{
		"caseId": caseID, "action": action, "pinned": action == "edit",
		"descriptionLen": len(description),
	})
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, COALESCE((SELECT org_id FROM projects WHERE id = ?), 'org_00000000000000000000000001'), ?, ?, '', ?, ?, ?)`),
		ids.NewEvent(), project, model.EventCaseDescriptionUpdated, project, actor, string(payload), nowMsCaseDesc())
	return err
}

// boundRevisionValue bounds the stored revision payload (the value is
// the history record, not the live document — the live description
// stays on test_cases).
func boundRevisionValue(v string) string {
	if len(v) <= model.MaxCaseDescriptionBytes {
		return v
	}
	return v[:model.MaxCaseDescriptionBytes] + "\n\n…(truncated)"
}
