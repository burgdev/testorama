package auth

// declared.go — the projects.yaml APPLICATION (add-projects-as-config
// design §3): one transaction carries the whole declaration list to the
// database, in the default org, in two phases. Phase 1 resolves each
// entry and either refuses the WHOLE application (fail-closed, naming
// the entry — nothing is written) or plans it; phase 2 writes the plan,
// the space moves through the membership calls' own tx-aware cores so
// the virtual bindings restamp and the grant cache drops exactly as the
// admin route's move does. The declaration is WHOLE but for the
// repository: after an application every declared row carries exactly
// its declaration, an undeclared row is never read for writing and never
// deleted, and the application is idempotent — the same declarations
// applied twice write nothing the second time, and a lost create race
// reads PRESENT and EQUAL, never a refusal (design §4: the application
// is a function of the file and the database). An entry that declares
// no `repo` makes NO CLAIM on the row's repository (it stays, set by
// hand or by an earlier application); a declared pair is written by the
// repository route's own statement on this transaction and never
// cleared (add-projects-config-repo-key, design §3).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode"

	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/orgs"
	"github.com/burgdev/testorama/internal/repo"
)

// DeclaredProject is one projects.yaml declaration shaped for the
// application — the server maps config.ProjectDeclaration onto it. Line
// and Index ride along so a refusal names the entry exactly as the file
// spells it (the loader's own numbering: Index is 1-based).
type DeclaredProject struct {
	ID          string
	Name        string
	Description string
	// Space is the declared value: "" or "general" = ungrouped; else a
	// space slug or spc_ id, resolved in the transaction.
	Space string
	// Repo is the declared repository pair, NORMALIZED by the repository
	// law at the load (add-projects-config-repo-key) — nil when the entry
	// declares none: the entry makes NO CLAIM on the project's repository
	// (the row's pair stays, whatever it is; an empty pair is never
	// declared, so nil and a present pair are told apart).
	Repo  *repo.RepoRef
	Line  int
	Index int
}

// The outcomes of a successful application (DeclaredChange.Outcome).
const (
	DeclaredCreated   = "created"
	DeclaredUpdated   = "updated"
	DeclaredUnchanged = "unchanged"
)

// DeclaredChange is one entry's outcome of a successful application.
// The Before/After snapshots carry the three declared fields (space as
// the resolved space id, "" = ungrouped) — the record of design §6.
type DeclaredChange struct {
	ID      string
	Outcome string
	// Moved marks a space move (the assign/unassign core ran). The
	// server writes the standing space.project.assign / unassign audit
	// row for it beside the declare.update row.
	Moved bool
	// Unassign marks the move as an ungroup (the unassign core) rather
	// than an assign.
	Unassign bool

	NameBefore, NameAfter               string
	DescriptionBefore, DescriptionAfter string
	SpaceBefore, SpaceAfter             string
	// RepoBefore / RepoAfter carry the row's repository pair before and
	// after the application (nil = none): an entry that declares no pair
	// reads the stored pair on both sides (no claim, nothing written);
	// a declared pair reads the stored one before and the declared one
	// after. RepoSet marks a pair the application WROTE on a present row
	// (the server writes the standing project.repo.set audit row for it);
	// a created row's pair rides its create row and never sets it. THE
	// INVARIANT: RepoSet is set only with RepoAfter non-nil — it is set
	// under repoDiffers, which requires a declared pair — so a reader may
	// dereference RepoAfter under RepoSet without a nil guard.
	RepoBefore, RepoAfter *repo.RepoRef
	RepoSet               bool
}

// DeclaredRefusal is a well-formed file's unappliable entry (design §3's
// A1..A5): the entry's line, ordinal and id, a code and a message. The
// answer reads `config: projects.yaml: line <N>: projects[<i>] (id
// "<id>"): <what>` — the id part rides whenever the entry has one.
type DeclaredRefusal struct {
	Line    int    // the entry's line in projects.yaml
	Index   int    // the entry's 1-based ordinal
	ID      string // the declared id
	Code    string // "A1".."A5"
	Message string // the what
}

// Error formats the refusal with the loader's prefix grammar.
func (r *DeclaredRefusal) Error() string {
	if r == nil {
		return "<nil>"
	}
	prefix := fmt.Sprintf("config: projects.yaml: line %d: projects[%d]", r.Line, r.Index)
	if r.ID != "" {
		prefix += fmt.Sprintf(" (id %q)", r.ID)
	}
	return prefix + ": " + r.Message
}

// The refusal codes (design §3's table).
const (
	declaredForeignOrg  = "A1" // the id is a project of another org
	declaredVirtual     = "A2" // the id is a virtual project
	declaredNameCarried = "A3" // the name is carried by another project
	declaredSlugTaken   = "A4" // the slug is taken where the row would sit
	declaredNoSpace     = "A5" // space names no space of the org
)

// declaredCreateBarrier, when non-nil, runs inside the declared
// application's create path just before the savepoint and INSERT, ON the
// application's own transaction — the P6 pin's barrier (two nodes, one
// database, a lost create race reads PRESENT and EQUAL, design §4): the
// pin scripts the winner's row onto the transaction between the absent
// read and the INSERT, so the unique violation, the savepoint rollback
// and the re-read are exercised for real. Production never sets it.
var declaredCreateBarrier func(tx *sql.Tx, id string)

// ApplyDeclaredProjects applies the declarations to one org in ONE
// transaction: every entry or none. The answer is the per-entry outcome;
// a refusal (a *DeclaredRefusal, non-nil) means NOTHING was written and
// names the entry; a plain error means the transaction rolled back on a
// store failure. org is the caller's resolved default org ("" = the
// model.DefaultOrgID law).
func (s *UserStore) ApplyDeclaredProjects(ctx context.Context, org string, decls []DeclaredProject) ([]DeclaredChange, *DeclaredRefusal, error) {
	if org == "" {
		org = model.DefaultOrgID
	}
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("auth: apply declared projects: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	changes := make([]DeclaredChange, 0, len(decls))
	mutated := false
	for _, d := range decls {
		ch, refusal, err := s.applyDeclaredOne(ctx, tx, org, d)
		if err != nil {
			return nil, nil, err
		}
		if refusal != nil {
			// The first refusal ends the application: NOTHING is written
			// (the deferred rollback drops the plan so far).
			return nil, refusal, nil
		}
		if ch.Outcome == DeclaredCreated || ch.Moved {
			mutated = true
		}
		changes = append(changes, *ch)
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("auth: apply declared projects: %w", err)
	}
	if mutated {
		// A move or an insert happened: the grant cache resets as the
		// admin routes' writes do (after the commit, design §3). A
		// repository pair is no grant's input: setting one leaves the
		// cache untouched (invalidateAll keeps its move-or-insert law).
		s.invalidateAll()
	}
	return changes, nil, nil
}

// declaredRow is the project row the application reads by id — the
// declared fields and the repository pair (read for the record and for
// the write's comparison; never cleared).
type declaredRow struct {
	org          string
	kind         string
	name         string
	description  string
	spaceID      sql.NullString
	repoURL      string
	repoProvider string
}

// repoPair is the row's stored repository pair, nil when the project
// has none (the pair law: the two columns are set together or empty
// together).
func (r declaredRow) repoPair() *repo.RepoRef {
	if r.repoURL == "" && r.repoProvider == "" {
		return nil
	}
	return &repo.RepoRef{URL: r.repoURL, Provider: r.repoProvider}
}

// readDeclaredRow reads one project row on the transaction; present =
// false when no row carries the id.
func readDeclaredRow(ctx context.Context, tx *sql.Tx, rebind func(string) string, id string) (declaredRow, bool, error) {
	var r declaredRow
	err := tx.QueryRowContext(ctx, rebind(
		`SELECT org_id, kind, name, description, space_id, repo_url, repo_provider FROM projects WHERE id = ?`),
		id).Scan(&r.org, &r.kind, &r.name, &r.description, &r.spaceID, &r.repoURL, &r.repoProvider)
	if errors.Is(err, sql.ErrNoRows) {
		return r, false, nil
	}
	if err != nil {
		return r, false, fmt.Errorf("auth: apply declared projects: read row: %w", err)
	}
	return r, true, nil
}

// applyDeclaredOne resolves, refuses or applies ONE entry on the
// transaction (design §3's phases for the entry). A refusal stops the
// caller; nothing this entry planned survives (the caller rolls the
// transaction back whole).
func (s *UserStore) applyDeclaredOne(ctx context.Context, tx *sql.Tx, org string, d DeclaredProject) (*DeclaredChange, *DeclaredRefusal, error) {
	// Phase 1, first thing: the space resolves (WHERE org_id = ? AND
	// (id = ? OR slug = ?)); "general" or absent is ungrouped.
	targetSpace := ""
	if sp := strings.TrimSpace(d.Space); sp != "" && sp != orgs.GeneralSegment {
		var id string
		err := tx.QueryRowContext(ctx, s.d.Rebind(
			`SELECT id FROM spaces WHERE org_id = ? AND (id = ? OR slug = ?)`),
			org, sp, sp).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &DeclaredRefusal{Line: d.Line, Index: d.Index, ID: d.ID, Code: declaredNoSpace,
				Message: fmt.Sprintf("space %q does not exist in this org (create it first: POST /api/v1/admin/spaces)", d.Space)}, nil
		}
		if err != nil {
			return nil, nil, fmt.Errorf("auth: apply declared projects: resolve space: %w", err)
		}
		targetSpace = id
	}

	row, present, err := readDeclaredRow(ctx, tx, s.d.Rebind, d.ID)
	if err != nil {
		return nil, nil, err
	}
	if !present {
		// The create (design §3: kind real, slug = id, the declared
		// fields, created_at now). The create race (two nodes, one id)
		// reads as PRESENT and EQUAL, never as a refusal: a lost INSERT
		// re-reads the row and falls into the present row's plan.
		refusal, err := refuseAbsentEntry(ctx, tx, s.d.Rebind, org, d, targetSpace)
		if err != nil {
			return nil, nil, err
		}
		if refusal != nil {
			return nil, refusal, nil
		}
		savepoint := "declared_create_" + sanitizeSavepoint(d.ID)
		if declaredCreateBarrier != nil {
			declaredCreateBarrier(tx, d.ID)
		}
		if _, err := tx.ExecContext(ctx, s.d.Rebind("SAVEPOINT "+savepoint)); err != nil {
			return nil, nil, fmt.Errorf("auth: apply declared projects: savepoint: %w", err)
		}
		if _, ierr := tx.ExecContext(ctx, s.d.Rebind(
			`INSERT INTO projects (id, org_id, slug, space_id, name, description, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`),
			d.ID, org, d.ID, nilIfEmpty(targetSpace), d.Name, d.Description, s.now().UnixMilli()); ierr != nil {
			if !isUniqueViolation(ierr) {
				return nil, nil, fmt.Errorf("auth: apply declared projects: create %q: %w", d.ID, ierr)
			}
			// Lost the create race: undo the failed INSERT (Postgres
			// aborts the transaction on an error; the savepoint is the
			// only road back), re-read the winner's row and apply the
			// present row's plan — for the same declarations that plan
			// writes nothing and reads PRESENT and EQUAL (design §4).
			if _, rerr := tx.ExecContext(ctx, s.d.Rebind("ROLLBACK TO SAVEPOINT "+savepoint)); rerr != nil {
				return nil, nil, fmt.Errorf("auth: apply declared projects: rollback savepoint: %w", rerr)
			}
			row, present, err = readDeclaredRow(ctx, tx, s.d.Rebind, d.ID)
			if err != nil {
				return nil, nil, err
			}
			if !present {
				// The violation was a slug index, not the id: a
				// concurrent creator holds the slug slot. Not a
				// declaration refusal — a store race the next
				// application converges over.
				return nil, nil, fmt.Errorf("auth: apply declared projects: create %q: lost the race for its slug slot", d.ID)
			}
		} else {
			if _, rerr := tx.ExecContext(ctx, s.d.Rebind("RELEASE SAVEPOINT "+savepoint)); rerr != nil {
				return nil, nil, fmt.Errorf("auth: apply declared projects: release savepoint: %w", rerr)
			}
			// A declared pair is born with the row: the same statement
			// the repository route writes, on this transaction (the
			// txRebindDB adapter), after the INSERT. It rides the create
			// row — never a set row.
			if err := setDeclaredRepo(ctx, tx, s.d.Rebind, org, d.ID, d.Repo); err != nil {
				return nil, nil, err
			}
			return &DeclaredChange{ID: d.ID, Outcome: DeclaredCreated,
				NameAfter: d.Name, DescriptionAfter: d.Description, SpaceAfter: targetSpace,
				RepoAfter: d.Repo}, nil, nil
		}
	}
	// The present row's plan (design §3 phase 1): it must be real and of
	// this org (A1, A2), the declared name carried by no OTHER project
	// (A3), and, when it would move, the slug by no row at the place it
	// would sit (A4); the plan is UPDATE of the differing fields and a
	// MOVE when space_id differs, or NOTHING when the row already equals
	// the declaration.
	if refusal := refusePresentRow(org, d, row); refusal != nil {
		return nil, refusal, nil
	}
	if refusal, err := refuseNameCarried(ctx, tx, s.d.Rebind, d, d.ID); err != nil {
		return nil, nil, err
	} else if refusal != nil {
		return nil, refusal, nil
	}
	curSpace := spaceOrNull(row.spaceID)
	moveHere := curSpace != targetSpace
	if moveHere {
		if refusal, err := refuseSlugTaken(ctx, tx, s.d.Rebind, org, d, targetSpace, d.ID); err != nil {
			return nil, nil, err
		} else if refusal != nil {
			return nil, refusal, nil
		}
	}
	ch := &DeclaredChange{ID: d.ID, Outcome: DeclaredUpdated,
		NameBefore: row.name, NameAfter: d.Name,
		DescriptionBefore: row.description, DescriptionAfter: d.Description,
		SpaceBefore: curSpace, SpaceAfter: targetSpace,
		// The pair before is the row's; after, the declared pair when one
		// is declared, else the row's own (no claim).
		RepoBefore: row.repoPair(), RepoAfter: row.repoPair()}
	if d.Repo != nil {
		ch.RepoAfter = d.Repo
	}
	if moveHere {
		ch.Moved, ch.Unassign = true, targetSpace == ""
	}
	// The repository: a declared pair is written when the stored pair
	// differs (the route's own law: the value already stored writes
	// nothing); an absent pair reads nothing for writing — the row's
	// pair stays, whatever it is. The write makes the entry updated even
	// when it is the entry's only change.
	repoDiffers := d.Repo != nil && !sameRepoPair(row.repoPair(), d.Repo)
	fieldsDiffer := row.name != d.Name || row.description != d.Description
	if !moveHere && !fieldsDiffer && !repoDiffers {
		ch.Outcome = DeclaredUnchanged
		return ch, nil, nil
	}
	// Phase 2 for this entry: the write. A move goes through the store's
	// own tx-aware cores (the unassign core with the row's CURRENT space
	// when the declaration is ungrouped), never a statement of its own.
	if moveHere {
		if curSpace != "" {
			if err := s.unassignProjectTx(ctx, tx, curSpace, d.ID); err != nil {
				return nil, nil, err
			}
		}
		if targetSpace != "" {
			if err := s.assignProjectTx(ctx, tx, targetSpace, d.ID); err != nil {
				return nil, nil, err
			}
		}
	}
	if fieldsDiffer {
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`UPDATE projects SET name = ?, description = ? WHERE id = ?`),
			d.Name, d.Description, d.ID); err != nil {
			return nil, nil, fmt.Errorf("auth: apply declared projects: update %q: %w", d.ID, err)
		}
	}
	if repoDiffers {
		if err := setDeclaredRepo(ctx, tx, s.d.Rebind, org, d.ID, d.Repo); err != nil {
			return nil, nil, err
		}
		ch.RepoSet = true
	}
	return ch, nil, nil
}

// setDeclaredRepo writes a declared repository pair on the application's
// transaction through the generated statement the repository route
// writes — dbqueries.SetProjectRepo(url, provider, id, org), its `?`
// rebound by the dialect through the txRebindDB adapter — never a
// statement of the application's own (add-projects-config-repo-key,
// design §3). A nil pair writes nothing: the application never clears.
func setDeclaredRepo(ctx context.Context, tx *sql.Tx, rebind func(string) string, org, id string, pair *repo.RepoRef) error {
	if pair == nil {
		return nil
	}
	q := dbqueries.New(txRebindDB{tx: tx, rebind: rebind})
	if err := q.SetProjectRepo(ctx, pair.URL, pair.Provider, id, org); err != nil {
		return fmt.Errorf("auth: apply declared projects: set repository of %q: %w", id, err)
	}
	return nil
}

// sameRepoPair reports whether two optional pairs are the same pair
// (nil = none on both sides).
func sameRepoPair(a, b *repo.RepoRef) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// refuseAbsentEntry runs the create-path refusals for an absent id: the
// name carried by no project (A3 — handleProjectCreate's read is
// global) and the slug carried by no row that would share the entry's
// place (A4).
func refuseAbsentEntry(ctx context.Context, tx *sql.Tx, rebind func(string) string, org string, d DeclaredProject, targetSpace string) (*DeclaredRefusal, error) {
	refusal, err := refuseNameCarried(ctx, tx, rebind, d, "")
	if err != nil {
		return nil, err
	}
	if refusal != nil {
		return refusal, nil
	}
	return refuseSlugTaken(ctx, tx, rebind, org, d, targetSpace, "")
}

// refuseNameCarried is A3: the declared name is carried by another
// project (the create route's global read; selfID, when non-empty, is
// the declared row itself, excluded — the update case).
func refuseNameCarried(ctx context.Context, tx *sql.Tx, rebind func(string) string, d DeclaredProject, selfID string) (*DeclaredRefusal, error) {
	q := `SELECT id FROM projects WHERE name = ?`
	args := []any{d.Name}
	if selfID != "" {
		q += ` AND id <> ?`
		args = append(args, selfID)
	}
	q += ` ORDER BY id LIMIT 1`
	var carrier string
	err := tx.QueryRowContext(ctx, rebind(q), args...).Scan(&carrier)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: apply declared projects: read name carrier: %w", err)
	}
	return &DeclaredRefusal{Line: d.Line, Index: d.Index, ID: d.ID, Code: declaredNameCarried,
		Message: fmt.Sprintf("name %q is carried by project %q", d.Name, carrier)}, nil
}

// refuseSlugTaken is A4: the slug (the id) is taken by another row at
// the place the entry would sit — the same place, so a grouped target
// pins the org through the space id and the ungrouped target pins it
// through org_id (the slug namespace is per space / per org, the 00001
// partial indexes). selfID, when non-empty, is the row itself, excluded.
//
// TWO statements by place, never a `? IS NULL` bind: a parameter that
// appears only under IS NULL has no type Postgres can infer (pgx v5
// prepares without OIDs — SQLSTATE 42P18), which ended EVERY application
// that creates or moves on Postgres before the two-statement cure. The
// ungrouped target pins the org through org_id alone; the grouped target
// through the space id (the space resolved in this org above). The
// Postgres leg of the store pins runs this for real
// (declared_pg_test.go).
func refuseSlugTaken(ctx context.Context, tx *sql.Tx, rebind func(string) string, org string, d DeclaredProject, targetSpace, selfID string) (*DeclaredRefusal, error) {
	var q string
	var args []any
	if targetSpace == "" {
		q = `SELECT id, name FROM projects
		      WHERE slug = ? AND space_id IS NULL AND org_id = ?`
		args = []any{d.ID, org}
	} else {
		q = `SELECT id, name FROM projects
		      WHERE slug = ? AND space_id = ?`
		args = []any{d.ID, targetSpace}
	}
	if selfID != "" {
		q += ` AND id <> ?`
		args = append(args, selfID)
	}
	q += ` ORDER BY id LIMIT 1`
	var blockerID, blockerName string
	err := tx.QueryRowContext(ctx, rebind(q), args...).Scan(&blockerID, &blockerName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: apply declared projects: read slug blocker: %w", err)
	}
	return &DeclaredRefusal{Line: d.Line, Index: d.Index, ID: d.ID, Code: declaredSlugTaken,
		Message: fmt.Sprintf("id %q is taken by the virtual project %q", d.ID, blockerName)}, nil
}

// refusePresentRow is A1 and A2 for a row the id already carries: it
// must be of this org and real.
func refusePresentRow(org string, d DeclaredProject, row declaredRow) *DeclaredRefusal {
	if row.org != org {
		return &DeclaredRefusal{Line: d.Line, Index: d.Index, ID: d.ID, Code: declaredForeignOrg,
			Message: fmt.Sprintf("id %q belongs to another organization", d.ID)}
	}
	if row.kind != "real" {
		return &DeclaredRefusal{Line: d.Line, Index: d.Index, ID: d.ID, Code: declaredVirtual,
			Message: fmt.Sprintf("id %q is a virtual project", d.ID)}
	}
	return nil
}

// spaceOrNull renders a row's space column for the change snapshots
// ("" = ungrouped).
func spaceOrNull(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// nilIfEmpty maps "" (ungrouped) to a NULL bind parameter.
func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// sanitizeSavepoint maps a declared id onto a savepoint-name-safe token
// (ids are slug-shaped; a dash would read as minus inside SAVEPOINT).
func sanitizeSavepoint(id string) string {
	b := []byte(id)
	for i, c := range b {
		if !unicode.IsLetter(rune(c)) && !unicode.IsDigit(rune(c)) {
			b[i] = '_'
		}
	}
	return string(b)
}
