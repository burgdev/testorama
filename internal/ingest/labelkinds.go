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
