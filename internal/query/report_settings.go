// Report settings queries (milestone: no-iframe report integration,
// slice 2): the per-project default group_by driving the test-selection
// hierarchy. Thin DB adapters — one row per project, upsert on set.
package query

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// reportGroupers is the closed set of default_group_by values the
// report-settings column accepts — it mirrors the migration CHECK
// (00016_report_settings.sql) and the tree API's fixed groupers
// (internal/query/tree.go). Validated in the handler layer so a bogus
// value is a 400, not a 500 from the DB CHECK constraint.
var reportGroupers = map[string]bool{
	"suite": true, "behaviors": true, "package": true, "file": true,
}

// ValidReportGroupBy reports whether v is one of the accepted default
// group_by values (empty is accepted — SetReportSettings substitutes the
// 'suite' default).
func ValidReportGroupBy(v string) bool {
	return v == "" || reportGroupers[v]
}

// GetReportSettings reads the per-project report settings; not-found
// returns the zero-value defaults (group_by = suite), matching the
// requirements-config pattern.
func (s *Service) GetReportSettings(ctx context.Context, org, project string) (model.ReportSettings, *ingest.APIError) {
	var s2 model.ReportSettings
	s2.ProjectID = project
	s2.DefaultGroupBy = "suite" // zero-value default
	var updatedBy string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT default_group_by, updated_at, updated_by FROM report_settings WHERE project_id = ?`), project,
	).Scan(&s2.DefaultGroupBy, &s2.UpdatedAt, &updatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return s2, nil // defaults, not an error
	}
	if err != nil {
		return s2, &ingest.APIError{Status: 500, Code: "internal", Message: err.Error()}
	}
	s2.UpdatedBy = updatedBy
	return s2, nil
}

// SetReportSettings upserts the per-project report settings.
func (s *Service) SetReportSettings(ctx context.Context, org, project, actor string, cfg model.ReportSettings) (model.ReportSettings, *ingest.APIError) {
	cfg.ProjectID = project
	if cfg.DefaultGroupBy == "" {
		cfg.DefaultGroupBy = "suite"
	}
	// Validate against the known groupers before the DB CHECK rejects it:
	// a bogus value is a client error (400), not an internal fault (500).
	if !reportGroupers[cfg.DefaultGroupBy] {
		return cfg, &ingest.APIError{
			Status:  400,
			Code:    "bad-group-by",
			Message: "default_group_by must be one of suite, behaviors, package, file",
		}
	}
	now := time.Now().UnixMilli()
	_, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO report_settings (org_id, project_id, default_group_by, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (project_id) DO UPDATE SET
			default_group_by = excluded.default_group_by,
			updated_at = excluded.updated_at,
			updated_by = excluded.updated_by`),
		org, project, cfg.DefaultGroupBy, now, actor)
	if err != nil {
		return cfg, &ingest.APIError{Status: 500, Code: "internal", Message: err.Error()}
	}
	return s.GetReportSettings(ctx, org, project)
}
