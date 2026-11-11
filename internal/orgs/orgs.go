// Package orgs: the org tenancy surface (openspec add-orgs-tenancy
// slice 3) — the root-plane org CRUD (org_ entities; the saas-root
// lane rides the landed instance_admin operations plane), the slug
// laws (org slug ≤ 20 chars, the URL identity; slug_history soft
// forwarding with current-owner-wins and prune-on-yield) and the org
// settings tier (the KV plane's org scope).
//
// ZONE LAWS this package pins (design add-orgs-tenancy):
//   - org_id is stamped by the resolved context — this package's reads
//     take org ids as REQUIRED arguments; no function defaults to the
//     schema's default-org literal (db.EnsureDefaultOrg is the only
//     literal writer, on boot, for empty installs).
//   - Slugs are display/lookup ONLY (rule 5): nothing here joins on a
//     slug; the slug_history table is a redirect resolver, never an FK.
//   - ONLY orgs/spaces/projects carry slugs (rule 6b); slug_history
//     carries exactly the two below-org kinds (orgs ride the HOST
//     redirect table instead).
package orgs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// Typed errors (the handlers map them to honest status codes).
var (
	// ErrOrgNotFound: unknown org — and the no-leak answer for a
	// foreign-org probe from an org-bound principal (same shape as an
	// unknown id: no existence oracle).
	ErrOrgNotFound = errors.New("orgs: no such org")
	// ErrSlugTaken: the org slug (the URL/host identity) is claimed.
	ErrSlugTaken = errors.New("orgs: slug already in use")
	// ErrSlugInvalid: the slug violates the naming laws.
	ErrSlugInvalid = errors.New("orgs: invalid slug")
	// ErrOrgNotEmpty: deletion refuses while ANY org-stamped row class
	// references the org — members, projects, spaces, groups, keys,
	// instance-consumer rows and every data class below orgs (the
	// census walks the live schema catalog) — tenancy data is not
	// silently destroyed.
	ErrOrgNotEmpty = errors.New("orgs: org still owns members, projects, spaces, groups or keys")
	// ErrLastOrg: the instance's last org cannot be deleted (every row
	// carries a NOT NULL org_id — the schema would refuse anyway; this
	// answers an honest 409 instead of an FK error).
	ErrLastOrg = errors.New("orgs: the last org cannot be deleted")
)

// orgSlugMax is the org slug length law (design URL grammar ruling 3):
// the slug is the URL identity (the subdomain label), enforced ≤ 20
// chars AT CREATION. A second short code was rejected; renames ride
// the host redirect table.
const orgSlugMax = 20

// orgSlugRe is the subdomain-label grammar: lowercase alphanumerics and
// inner hyphens; must start and end alphanumerically (DNS label law —
// the slug becomes {org}.host in subdomain mode).
var orgSlugRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,18}[a-z0-9])?$`)

// identRe is the census guard: table names interpolated into the
// delete census come from the schema catalog alone; only bare
// lowercase identifiers may ever ride the query text (belt to the
// catalog being the sole source — the org_id VALUE stays a
// parameter).
var identRe = regexp.MustCompile(`^[a-z0-9_]+$`)

// reservedOrgSlugs are infra labels the instance itself may need under
// wildcard-DNS subdomain mode — an org claiming one would shadow (or
// phish) platform surfaces. Small and fixed; "default" is NOT reserved
// (the boot org owns it, and a rename can free it).
var reservedOrgSlugs = map[string]bool{
	"api": true, "app": true, "admin": true, "www": true, "mail": true,
	"smtp": true, "auth": true, "cdn": true, "static": true, "mcp": true,
	"status": true, "metrics": true, "files": true,
}

// ValidateOrgSlug enforces the org naming laws: ≤ 20 chars (orgSlugMax),
// the DNS-label grammar, and the reserved-label denylist. The byte-exact
// length bound lives in the regex; this doubles as the message source.
func ValidateOrgSlug(slug string) error {
	if len(slug) < 1 || len(slug) > orgSlugMax {
		return fmt.Errorf("%w: must be 1-%d characters (got %d)", ErrSlugInvalid, orgSlugMax, len(slug))
	}
	if !orgSlugRe.MatchString(slug) {
		return fmt.Errorf("%w: %q is not a DNS label (lowercase letters, digits and inner hyphens; alphanumeric first and last)", ErrSlugInvalid, slug)
	}
	if reservedOrgSlugs[strings.ToLower(slug)] {
		return fmt.Errorf("%w: %q is reserved for the instance itself", ErrSlugInvalid, slug)
	}
	return nil
}

// validateOrgName bounds the display name (mirrors the space/group name
// grammar: short, single-line, human).
func validateOrgName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return fmt.Errorf("orgs: name must be 1-128 characters")
	}
	if strings.ContainsAny(name, "\x00\r\n") {
		return fmt.Errorf("orgs: name must not contain control characters")
	}
	return nil
}

// OrgRecord is one org row with the census counts the admin surface
// renders (members counts ACTIVE memberships; the door-collapsed view
// the governance ladder sees).
type OrgRecord struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	// Census (filled by list/get): active members, projects (real +
	// virtual), spaces.
	Members  int64 `json:"member_count,omitempty"`
	Projects int64 `json:"project_count,omitempty"`
	Spaces   int64 `json:"space_count,omitempty"`
}

// MemberRecord is one org_members row joined with its user (the org
// admin surface's member list — governance data, never a password hash).
type MemberRecord struct {
	UserID      string `json:"user_id"`
	Login       string `json:"login"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	Disabled    bool   `json:"disabled"`
	MemberSince int64  `json:"member_since"`
}

// Store owns the orgs plane (root CRUD + members + slug laws + the org
// settings tier). It shares the *db.DB with the other stores; every
// method takes org ids as REQUIRED arguments (compile-time tenancy).
type Store struct {
	d *db.DB
}

// NewStore binds the store.
func NewStore(d *db.DB) *Store { return &Store{d: d} }

const orgCols = `o.id, o.slug, o.name, o.created_at,
	(SELECT COUNT(*) FROM org_members m JOIN users u ON u.id = m.user_id
	  WHERE m.org_id = o.id AND m.disabled = 0 AND u.disabled = 0),
	(SELECT COUNT(*) FROM projects p WHERE p.org_id = o.id),
	(SELECT COUNT(*) FROM spaces sp WHERE sp.org_id = o.id)`

func scanOrg(sc interface{ Scan(...any) error }) (*OrgRecord, error) {
	var r OrgRecord
	if err := sc.Scan(&r.ID, &r.Slug, &r.Name, &r.CreatedAt, &r.Members, &r.Projects, &r.Spaces); err != nil {
		return nil, err
	}
	return &r, nil
}

// CreateOrg mints a new org (the saas-root lane; orgs:write on the
// instance plane). The slug is the URL identity and validated by the
// naming laws; the name is the display label.
func (s *Store) CreateOrg(ctx context.Context, slug, name string) (*OrgRecord, error) {
	slug = strings.TrimSpace(slug)
	if err := ValidateOrgSlug(slug); err != nil {
		return nil, err
	}
	if err := validateOrgName(name); err != nil {
		return nil, err
	}
	rec := &OrgRecord{ID: model.NewID(model.PrefixOrg), Slug: slug,
		Name: strings.TrimSpace(name), CreatedAt: time.Now().UnixMilli()}
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("orgs: create org: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// Claiming a slug prunes any stale redirect row that would shadow
	// the new LIVE owner (current-owner-wins). Inside the transaction:
	// a failed insert rolls the prune back too — a create that never
	// happened must not consume another org's stale alias.
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM org_host_redirects WHERE old_slug = ?`), slug); err != nil {
		return nil, fmt.Errorf("orgs: create org: %w", err)
	}
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, ?, ?)`),
		rec.ID, rec.Slug, rec.Name, rec.CreatedAt); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSlugTaken
		}
		return nil, fmt.Errorf("orgs: create org: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("orgs: create org: %w", err)
	}
	return rec, nil
}

// GetOrg reads one org by id.
func (s *Store) GetOrg(ctx context.Context, id string) (*OrgRecord, error) {
	rec, err := scanOrg(s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+orgCols+` FROM orgs o WHERE o.id = ?`), id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOrgNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: get org: %w", err)
	}
	return rec, nil
}

// GetOrgBySlug reads one org by slug (the host-label resolution lane;
// subdomain mode's Host → org map).
func (s *Store) GetOrgBySlug(ctx context.Context, slug string) (*OrgRecord, error) {
	rec, err := scanOrg(s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+orgCols+` FROM orgs o WHERE o.slug = ?`), slug))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOrgNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: get org by slug: %w", err)
	}
	return rec, nil
}

// ListOrgs reads every org with census counts (the root plane's list —
// instance scope only; org-bound admins read their own org by id).
func (s *Store) ListOrgs(ctx context.Context) ([]*OrgRecord, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT `+orgCols+` FROM orgs o ORDER BY o.created_at, o.id`))
	if err != nil {
		return nil, fmt.Errorf("orgs: list orgs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []*OrgRecord{}
	for rows.Next() {
		r, err := scanOrg(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpdateOrg renames an org (display name and/or slug). A SLUG rename is
// a HOST change (subdomain mode): the old slug lands in the
// org_host_redirects table (301) and any redirect row shadowed by the
// claimed new slug is pruned — the current owner of a name always wins,
// aliases yield (the same law as slug_history).
func (s *Store) UpdateOrg(ctx context.Context, id string, name, slug *string) (*OrgRecord, error) {
	cur, err := s.GetOrg(ctx, id)
	if err != nil {
		return nil, err
	}
	newName, newSlug := cur.Name, cur.Slug
	if name != nil {
		if err := validateOrgName(*name); err != nil {
			return nil, err
		}
		newName = strings.TrimSpace(*name)
	}
	if slug != nil {
		newSlug = strings.TrimSpace(*slug)
		if err := ValidateOrgSlug(newSlug); err != nil {
			return nil, err
		}
	}
	if newName != cur.Name || newSlug != cur.Slug {
		tx, err := s.d.Write.BeginTx(ctx, nil)
		if err != nil {
			return nil, fmt.Errorf("orgs: update org: %w", err)
		}
		defer func() { _ = tx.Rollback() }()
		if newSlug != cur.Slug {
			now := time.Now().UnixMilli()
			// CURRENT-OWNER-WINS, thrice over:
			//   (a) the org's EARLIER redirect rows repoint to the new
			//       current slug — a stale host never forwards into a
			//       label another org may come to own (org1 renames
			//       aaa→bbb→ccc, org2 then claims bbb: aaa keeps
			//       answering ccc, org1's host — NEVER org2's);
			//   (b) claiming newSlug prunes any redirect row that would
			//       shadow the new owner (an old host pointing here or
			//       elsewhere — the live org owns the label now);
			//   (c) the freed cur.Slug gets a redirect row to newSlug;
			//       if some OTHER org's redirect already claims that old
			//       label, this org is the returning owner and replaces it.
			if _, err := tx.ExecContext(ctx, s.d.Rebind(
				`UPDATE org_host_redirects SET new_slug = ? WHERE org_id = ?`), newSlug, id); err != nil {
				return nil, fmt.Errorf("orgs: update org: %w", err)
			}
			if _, err := tx.ExecContext(ctx, s.d.Rebind(
				`DELETE FROM org_host_redirects WHERE old_slug IN (?, ?)`), newSlug, cur.Slug); err != nil {
				return nil, fmt.Errorf("orgs: update org: %w", err)
			}
			if _, err := tx.ExecContext(ctx, s.d.Rebind(
				`INSERT INTO org_host_redirects (old_slug, org_id, new_slug, created_at)
				 VALUES (?, ?, ?, ?)`), cur.Slug, id, newSlug, now); err != nil {
				return nil, fmt.Errorf("orgs: update org: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`UPDATE orgs SET name = ?, slug = ? WHERE id = ?`), newName, newSlug, id); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrSlugTaken
			}
			return nil, fmt.Errorf("orgs: update org: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("orgs: update org: %w", err)
		}
	}
	return s.GetOrg(ctx, id)
}

// DeleteOrg removes an EMPTY org: ANY org-stamped row referencing
// the org refuses the delete (the census walks every org_id-FK table
// in the live schema — members, projects, spaces, keys, link
// templates, consumers, …; tenancy data is never silently destroyed,
// the B2 refuse-don't-migrate posture), and the instance's last org is
// untouchable (every row carries a NOT NULL org_id). The org's OWN
// footprint goes with it — settings rows, redirect/history rows and
// its audit trail (an org that ceases to exist takes its trail; the
// org.delete audit itself lands on the DELETING org and survives).
func (s *Store) DeleteOrg(ctx context.Context, id string) error {
	if _, err := s.GetOrg(ctx, id); err != nil {
		return err
	}
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("orgs: delete org: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// The delete census: EVERY org-stamped table in the LIVE schema
	// must hold zero rows for the org. The catalog walk (orgRefTables)
	// is the drift-proof list — a migration's new table joins the
	// refusal the moment it lands; the schema's FK backstop below
	// catches anything the walk cannot see (same honest 409).
	tables, err := s.orgRefTables(ctx, tx)
	if err != nil {
		return fmt.Errorf("orgs: delete org: %w", err)
	}
	for _, tb := range tables {
		if orgOwnFootprint[tb] {
			continue // the org's own rows go WITH it (deleted below)
		}
		if !identRe.MatchString(tb) {
			// The catalog is the only source of these names; the guard
			// is belt (a quoted identifier can never carry a clause).
			return fmt.Errorf("orgs: delete org: refuse census on non-identifier table %q", tb)
		}
		var occupied bool
		// tb is a schema-catalog-derived identifier (orgRefTables' allowlist,
		// never user input); id is a ? parameter - the catalog walk's law.
		// REBIND WRAP (add-audit-fixes-4 finding 11): the census SQL is
		// fmt-assembled, so it must pass through s.d.Rebind like every
		// hand-written query — on Postgres the raw ? placeholder is a
		// syntax error (SQLSTATE 42601) and DeleteOrg was entirely
		// unavailable on PG (fail-closed). Pinned by the rebind sweep's
		// orgs leg (it_postgres_rebind_sweep_test.go).
		// pi-lens-ignore: sql-injection-sink
		census := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM "%s" WHERE org_id = ?)`, tb)
		if err := tx.QueryRowContext(ctx, s.d.Rebind(census), id).Scan(&occupied); err != nil {
			return fmt.Errorf("orgs: delete org: %w", err)
		}
		if occupied {
			return ErrOrgNotEmpty
		}
	}
	var orgCount int64
	if err := tx.QueryRowContext(ctx, s.d.Rebind(`SELECT COUNT(*) FROM orgs`)).Scan(&orgCount); err != nil {
		return fmt.Errorf("orgs: delete org: %w", err)
	}
	if orgCount <= 1 {
		return ErrLastOrg
	}
	for _, q := range []string{
		`DELETE FROM org_settings WHERE org_id = ?`,
		`DELETE FROM org_host_redirects WHERE org_id = ?`,
		`DELETE FROM slug_history WHERE org_id = ?`,
		`DELETE FROM audit_log WHERE org_id = ?`,
		`DELETE FROM orgs WHERE id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, s.d.Rebind(q), id); err != nil {
			if isFKViolation(err) {
				// The schema's backstop (a class the census could not
				// see): the same honest 409, never a raw engine error.
				return ErrOrgNotEmpty
			}
			return fmt.Errorf("orgs: delete org: %w", err)
		}
	}
	return tx.Commit()
}

// orgOwnFootprint lists the org's OWN rows that go WITH the org (the
// delete clears them before the org row itself): counting them would
// make every org that ever wrote a setting or a rename undeletable.
var orgOwnFootprint = map[string]bool{
	"org_settings":       true,
	"org_host_redirects": true,
	"slug_history":       true,
	"audit_log":          true,
}

// orgRefTables walks the schema catalog for every table carrying an
// org_id foreign key to orgs(id) — the drift-proof delete census. The
// stamp law guarantees the column on every table below orgs, so the
// catalog IS the list: a new migration's table refuses org deletion
// the moment it lands, without this file learning its name. q is the
// delete transaction (catalog reads need no extra visibility).
func (s *Store) orgRefTables(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) ([]string, error) {
	var query string
	if s.d.Dialect == db.DialectSQLite {
		// pragma table-valued functions take correlated arguments — the
		// documented sqlite_master walk pattern.
		query = `SELECT m.name
			FROM sqlite_master m, pragma_table_info(m.name) ti, pragma_foreign_key_list(m.name) fk
			WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%'
			  AND ti.name = 'org_id' AND fk."from" = 'org_id' AND fk."table" = 'orgs'`
	} else {
		query = `SELECT DISTINCT tc.table_name
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage k
			  ON k.constraint_name = tc.constraint_name AND k.table_name = tc.table_name
			 AND k.column_name = 'org_id'
			JOIN information_schema.constraint_column_usage u
			  ON u.constraint_name = tc.constraint_name AND u.table_name = 'orgs'
			WHERE tc.constraint_type = 'FOREIGN KEY' AND tc.table_schema = 'public'`
	}
	rows, err := q.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out, rows.Err()
}

// ListMembers reads the org's membership roster (governance plane: the
// org admin surface; role + door state per user, id order — stable for
// the UI).
func (s *Store) ListMembers(ctx context.Context, org string) ([]*MemberRecord, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT m.user_id, u.login, u.display_name, u.email, m.role, m.disabled, m.created_at
		 FROM org_members m JOIN users u ON u.id = m.user_id
		 WHERE m.org_id = ? ORDER BY m.user_id`), org)
	if err != nil {
		return nil, fmt.Errorf("orgs: list members: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []*MemberRecord{}
	for rows.Next() {
		var r MemberRecord
		var disabled int
		if err := rows.Scan(&r.UserID, &r.Login, &r.DisplayName, &r.Email, &r.Role, &disabled, &r.MemberSince); err != nil {
			return nil, err
		}
		r.Disabled = disabled != 0
		out = append(out, &r)
	}
	return out, rows.Err()
}

// ResolveHostRedirect maps a pre-rename org slug to the org's current
// slug (the 301 seam for subdomain mode; slice 4's routing is the
// consumer). ok=false: no redirect — the slug is either live or dead.
func (s *Store) ResolveHostRedirect(ctx context.Context, oldSlug string) (org, newSlug string, ok bool, err error) {
	err = s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT org_id, new_slug FROM org_host_redirects WHERE old_slug = ?`), oldSlug).Scan(&org, &newSlug)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, fmt.Errorf("orgs: resolve host redirect: %w", err)
	}
	return org, newSlug, true, nil
}

// isUniqueViolation mirrors the auth store's cross-engine check.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") || // SQLite
		strings.Contains(msg, "duplicate key value") // Postgres
}

// isFKViolation is the delete-census backstop's cross-engine check:
// an org-referencing row the walk could not see surfaces as the
// engine's FOREIGN KEY refusal — mapped to the honest ErrOrgNotEmpty.
func isFKViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "FOREIGN KEY constraint failed") || // SQLite
		strings.Contains(msg, "violates foreign key constraint") // Postgres
}
