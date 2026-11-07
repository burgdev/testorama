// Org helpers (openspec add-orgs-tenancy slice 2): the project-chain org
// resolution and the boot-time default-org guarantee.
//
// LAWS (design rule 7): org_id is stamped by the resolved context, never
// a literal default (the migration seed and the empty-install boot are
// the only literal writers); the middleware resolves the org BEFORE any
// query runs. These helpers are the DB-side halves of that law:
//
//   - ProjectOrg resolves a project id to its org (the third resolution
//     source after session membership and PAT org — every background
//     job and out-of-request writer derives its org through this chain);
//   - EnsureDefaultOrg creates the default org on boot for EMPTY
//     installs only (task 2.4): when the orgs table already carries any
//     row the boot stamp is a no-op — a multi-org database is never
//     re-defaulted. The migration seeds the row on fresh databases;
//     this covers the empty-table edge (restored/partial databases).
package db

import (
	"context"
	"database/sql"
	"errors"

	"github.com/burgdev/testorama/internal/model"
)

// ProjectOrg resolves the org a project belongs to. ok=false with a
// nil error means the project genuinely does not exist; a non-nil
// error is a store FAILURE — callers must fail CLOSED (refuse the
// request), never treat it as "no such project" (the fix-round
// hardening: a DB blip must not open the tenancy gate).
func (d *DB) ProjectOrg(ctx context.Context, projectID string) (string, bool, error) {
	var org string
	err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT org_id FROM projects WHERE id = ?`), projectID).Scan(&org)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return org, true, nil
}

// OrgOfProjects resolves the org for a set of project ids, failing
// closed on MIXED or unknown sets ("" = not one org — a virtual project
// spanning orgs, or a stale id). Cross-org virtual projects are refused
// at write (rule B3); this is the read-side backstop for any surface
// handed several ids at once. A store error propagates (fail closed).
func (d *DB) OrgOfProjects(ctx context.Context, projectIDs []string) (string, error) {
	org := ""
	for _, pid := range projectIDs {
		o, ok, err := d.ProjectOrg(ctx, pid)
		if err != nil {
			return "", err
		}
		if !ok || (org != "" && o != org) {
			return "", nil
		}
		org = o
	}
	return org, nil
}

// EnsureDefaultOrg creates the default org when the orgs table is EMPTY
// (task 2.4: default-org creation on boot for EMPTY installs only).
// Concurrent boots converge through the PK conflict clause (the
// migration's INSERT has the same shape); a non-empty table — default
// org or a real multi-org database — is left untouched.
func (d *DB) EnsureDefaultOrg(ctx context.Context) error {
	var n int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM orgs`)).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at)
		 VALUES (?, 'default', 'default', 0)
		 ON CONFLICT (id) DO NOTHING`), model.DefaultOrgID); err != nil {
		return err
	}
	return nil
}
