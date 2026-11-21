// Label-kind discovery (openspec add-project-properties): runs at
// case-commit inside the ingest batch transaction — every label KIND seen
// in the batch that is neither a code-level default (model.DefaultLabelKinds)
// nor already registered is inserted as a DRAFT registry row. Drafts stay
// hidden from filter facets and group_by options until an operator confirms
// them (noise control: one odd upload never floods the UI with kinds).
//
// Discovery only ever INSERTS (ON CONFLICT DO NOTHING): it never rewrites
// existing rows — a confirmed kind stays confirmed, an edited default
// stays edited — and it never fails the batch (an insert error here is a
// real DB error and rolls back with everything else, same as a label
// insert would).
package ingest

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	"github.com/burgdev/testorama/internal/model"
)

// draftLabelKindPosition seeds discovered kinds below the default registry
// (defaults occupy 0..16) so drafts land below the fold in listings.
const draftLabelKindPosition = 1000

// labelValueID resolves (or inserts) the project's dictionary row for a
// label pair and returns its integer id — the storage-v2 write path
// (add-storage-v2): one dictionary row per DISTINCT (project, kind,
// value), int-keyed pairs on result_labels. The batch-local memo
// collapses the per-report repeats (the specimen: 78k label rows carry
// ~780 distinct pairs); the INSERT is ON CONFLICT DO NOTHING, so an
// existing dictionary row (another batch, a retry) resolves through
// the SELECT — the idempotency contract the old
// UNIQUE(result_id, name, value) writer carried.
func (s *Service) labelValueID(ctx context.Context, tx *sql.Tx,
	projectID, kind, value string, memo map[string]map[string]int64) (int64, error) {
	if byValue := memo[kind]; byValue != nil {
		if id, ok := byValue[value]; ok {
			return id, nil
		}
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO label_values (project_id, kind, value) VALUES (?, ?, ?)
		ON CONFLICT (project_id, kind, value) DO NOTHING`), projectID, kind, value); err != nil {
		return 0, fmt.Errorf("label dictionary insert %s=%s: %w", kind, value, err)
	}
	var id int64
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id FROM label_values WHERE project_id = ? AND kind = ? AND value = ?`),
		projectID, kind, value).Scan(&id); err != nil {
		return 0, fmt.Errorf("label dictionary resolve %s=%s: %w", kind, value, err)
	}
	if memo[kind] == nil {
		memo[kind] = map[string]int64{}
	}
	memo[kind][value] = id
	return id, nil
}

// discoverLabelKinds registers unseen label kinds as drafts (see the file
// comment). names is the distinct label kinds of the whole batch.
func (s *Service) discoverLabelKinds(ctx context.Context, tx *sql.Tx,
	projectID string, names map[string]bool, now int64) error {
	if len(names) == 0 {
		return nil
	}
	kinds := make([]string, 0, len(names))
	for name := range names {
		if !model.ValidLabelKind(name) || model.DefaultLabelKindSet(name) {
			continue // malformed or preseeded: nothing to discover
		}
		kinds = append(kinds, name)
	}
	sort.Strings(kinds) // deterministic write order
	for _, kind := range kinds {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO label_kinds (org_id, project_id, kind, display_name, position, use_tree,
				use_metadata, use_facet, hidden, status, first_seen_at, updated_at, updated_by)
			VALUES ((SELECT org_id FROM projects WHERE id = ?), ?, ?, '', ?, 1, 1, 1, 0, 'draft', ?, ?, 'system')
			ON CONFLICT(project_id, kind) DO NOTHING`),
			projectID, projectID, kind, draftLabelKindPosition, now, now); err != nil {
			return fmt.Errorf("label kind discovery %s: %w", kind, err)
		}
	}
	return nil
}

// useCaseLabelKindsTx resolves the project's EFFECTIVE promoted kinds
// (openspec add-case-descriptions-versions): the kinds whose values
// promote from a case's latest result to case-level labels. Same merge
// law as the query plane's ListLabelKinds — the code-level defaults
// (severity/epic/feature/story/owner default ON) overridden by stored
// rows (a materialized or custom row's use_case column is the
// operator's word). Drafts discovered at ingest carry use_case=0 by
// the column default, so discovery never promotes anything on its own.
// Runs inside the batch transaction (one read per batch).
func (s *Service) useCaseLabelKindsTx(ctx context.Context, tx *sql.Tx, projectID string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, k := range model.DefaultLabelKinds() {
		if k.UseCase {
			out[k.Kind] = true
		}
	}
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT kind, use_case FROM label_kinds WHERE project_id = ?`), projectID)
	if err != nil {
		return nil, fmt.Errorf("read label kind use_case flags: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var useCase int
		if err := rows.Scan(&kind, &useCase); err != nil {
			return nil, fmt.Errorf("scan label kind use_case flag: %w", err)
		}
		if useCase == 1 {
			out[kind] = true
		} else {
			delete(out, kind) // a stored row is the operator's override, both ways
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate label kind use_case flags: %w", err)
	}
	return out, nil
}
