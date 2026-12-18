package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// User management (openspec add-user-management): users (login + bcrypt
// password + global-admin flag), groups with membership, and per-project
// role assignment — the group lane and the direct user lane. Effective
// access in a project = union of the user's groups' roles there plus the
// user's direct role; each role expands to a scope bundle
// (ProjectRoleScopes). The store also renders login principals
// (PrincipalFor) with the per-project scope map the middleware consults.

// loginRe is the user-login shape: lowercase-first identifier, 3-64
// chars, dots/underscores/hyphens allowed (email-like logins are the
// email field's job; the login is a handle).
var loginRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{2,63}$`)

// ErrNotFound is the typed not-found for the management surface (handlers
// map it to honest 404s).
var ErrNotFound = errors.New("auth: not found")

// ErrLoginTaken is the duplicate-login violation (CREATE/UPDATE both hit
// the users.login UNIQUE).
var ErrLoginTaken = errors.New("auth: login already taken")

// ErrEmailTaken is the duplicate-email violation (add-mcp-oidc fix
// round): emails are UNIQUE identity keys for the SSO account mapping —
// the existing account always wins, the create/update refuses.
var ErrEmailTaken = errors.New("auth: email already in use by another account")

// ErrGroupNameTaken is the duplicate group-name violation.
var ErrGroupNameTaken = errors.New("auth: group name already taken")

// ErrProjectNotFound marks a role assignment against a project that does
// not exist (the FK would catch it — this answers with an honest 404
// instead of a raw constraint error). A project OUTSIDE the assignee's
// org answers the same error (add-orgs-tenancy slice 2: cross-org grants
// are refused with the same no-leak shape as unknown projects).
var ErrProjectNotFound = errors.New("auth: no such project")

// UserRecord is the user row as the domain sees it — the password hash is
// NEVER on this shape (it exists only inside CheckPassword).
type UserRecord struct {
	ID          string `json:"id"`
	Login       string `json:"login"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	// OrgID is the user's ONE org (add-orgs-tenancy slice 2: a user
	// exists in exactly one org — users.org_id, NOT NULL). It is the
	// default-org POINTER; the membership (role, door state) lives in
	// org_members (add-rbac-model plane 1 — single-org in v1, the schema
	// is multi-org ready).
	OrgID string `json:"org_id"`
	// OrgRole is the user's HOME-ORG membership role ("" when the row is
	// missing or disabled — the stamp-gate law keeps every live user
	// carrying one; EffectiveAccess resolves it).
	OrgRole string `json:"org_role"`
	// Disabled blocks login and invalidates live sessions at resolve time
	// (the principal cache shortens the window to its TTL).
	Disabled bool `json:"disabled"`
	// InstanceAdmin is the users.instance_admin flag (renamed from
	// is_admin by add-rbac-model): the operations plane. IsAdmin is the
	// deprecated wire mirror kept until the web lane migrates.
	InstanceAdmin bool  `json:"instance_admin"`
	IsAdmin       bool  `json:"is_admin"` // DEPRECATED mirror of InstanceAdmin
	CreatedAt     int64 `json:"created_at"`
	// OIDCAppliedRole is THE RECORD (add-oidc-jit-provisioning, design
	// §6): the org role the system — the just-in-time creation or the
	// operator's role map — last applied to this account; "" = a
	// PRE-EXISTING account the map never wrote (made by an
	// administrator, or bound by email before the map was turned on).
	// Internal: never on the wire (json:"-").
	OIDCAppliedRole string `json:"-"`
	// OIDCRoleByHand is THE MARK: an administrator's hand is on the org
	// role since the system wrote the record; the map stays off it until
	// an administrator sets the role back to the record's value.
	OIDCRoleByHand bool `json:"-"`
}

// GroupRecord is one group row.
type GroupRecord struct {
	ID          string `json:"id"`
	OrgID       string `json:"org_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   int64  `json:"created_at"`
	// Members/assignments are filled by the detail/list queries that ask
	// for them (flat list rows carry the count only).
	MemberCount int64              `json:"member_count,omitempty"`
	Members     []UserRecord       `json:"members,omitempty"`
	Roles       []ProjectRoleEntry `json:"roles,omitempty"`
}

// ProjectRoleEntry is one per-project role assignment (group or user lane).
type ProjectRoleEntry struct {
	ProjectID      string `json:"project_id"`
	Role           string `json:"role"`
	StandingFilter string `json:"standing_filter,omitempty"`
	UpdatedAt      int64  `json:"updated_at"`
	UpdatedBy      string `json:"updated_by,omitempty"`
}

// StandingFilter is one row-visibility predicate imposed on a viewer:
// group predicates OR together, the user's own ANDs on top (the
// visibility slice enforces this in the query plane).
type StandingFilter struct {
	Source    string `json:"source"` // "group:<id>" | "user"
	Predicate string `json:"predicate"`
}

// ProjectAccess is the effective access in ONE project.
type ProjectAccess struct {
	Project string   `json:"project"`
	Roles   []string `json:"roles"` // effective role set (sorted union)
	Scopes  ScopeSet `json:"-"`
	// BypassesStandingFilters: any effective role (or the global-admin
	// flag) carries project-settings write — managers see everything.
	BypassesStandingFilters bool             `json:"bypasses_standing_filters"`
	StandingFilters         []StandingFilter `json:"standing_filters,omitempty"`
	// ViaSpace names the space whose grant FILLED this access ("" = an
	// explicit project grant or none). Explicit-beats-inherited: the
	// field is set only when the project itself had no grant for the user.
	ViaSpace string `json:"via_space,omitempty"`
}

// EffectiveAccess is the full resolution for one user.
type EffectiveAccess struct {
	User *UserRecord
	// InstanceAdmin mirrors the flag (plane 2).
	InstanceAdmin bool
	// OrgRole is the ACTIVE home-org membership role ("" = none: no
	// org content reach — the instance flag and self plane remain).
	OrgRole string
	// OrgScopes / GovScopes are the org role's content and governance
	// bundles (empty for a non-member).
	OrgScopes ScopeSet
	GovScopes ScopeSet
	// OrgSeesAll reports whether the org role carries ANY content reach
	// (every role except the content-blind admin) — the coverage audits
	// consult it instead of enumerating every org project.
	OrgSeesAll bool
	// Projects maps project -> effective OVERRIDE access. The org role
	// rides ABOVE this map (GrantsIn unions OrgScopes in) — a user with
	// no overrides has an empty map, never "no access" when the org
	// role carries content.
	Projects map[string]*ProjectAccess
}

// Principal renders the request principal for this access.
func (ea *EffectiveAccess) Principal() *Principal {
	if ea == nil || ea.User == nil {
		return nil
	}
	u := ea.User
	p := &Principal{Kind: KindUser, ID: u.ID, Name: u.DisplayName,
		OrgID: u.OrgID, OrgRole: ea.OrgRole, OrgScopes: ea.OrgScopes, GovScopes: ea.GovScopes,
		InstanceAdmin:           ea.InstanceAdmin,
		BypassesStandingFilters: ea.InstanceAdmin || OrgRoleBypassesStandingFilters(ea.OrgRole)}
	if ea.InstanceAdmin {
		// The operations plane rides the flat set (explicit scopes, never
		// a star); content stays membership-bound (GrantsIn / OrgScopes).
		for _, raw := range InstanceAdminScopes {
			if sc, err := ParseScope(raw); err == nil {
				p.Scopes = append(p.Scopes, sc)
			}
		}
	}
	// Display union across planes + override projects (enforcement is
	// GrantsIn/GovGrants — this set is metadata for /me and the me-plane
	// PAT ceiling).
	union := map[string]bool{}
	add := func(set ScopeSet) {
		for _, sc := range set {
			union[sc.Resource+":"+sc.Action] = true
		}
	}
	add(p.OrgScopes)
	add(p.GovScopes)
	p.Projects = make([]string, 0, len(ea.Projects)) // empty = overrides only
	p.ProjectScopes = make(map[string]ScopeSet, len(ea.Projects))
	for proj, pa := range ea.Projects {
		p.Projects = append(p.Projects, proj)
		p.ProjectScopes[proj] = pa.Scopes
		if pa.BypassesStandingFilters {
			p.BypassesStandingFilters = true
		}
		add(pa.Scopes)
	}
	add(p.Scopes)
	sort.Strings(p.Projects)
	for k := range union {
		if sc, err := ParseScope(k); err == nil {
			p.Scopes = append(p.Scopes, sc)
		}
	}
	return p
}

// NewUser is the creation request. Password may be empty — a user without
// a password cannot log in (service accounts, identity-provider-only
// principals); the login path simply refuses. Org is REQUIRED (a user
// lives in exactly one org; the store refuses an org-less create — the
// schema default never stamps a user). OrgRole is the home-org
// membership role; "" defaults to viewer (the least-privilege member —
// overrides raise from there). The FIRST user of an empty install is
// forced to instance_admin + owner regardless of the request (the
// self-hosted zero-ceremony story).
type NewUser struct {
	Login         string
	DisplayName   string
	Email         string
	Password      string
	InstanceAdmin bool
	OrgRole       string
	Org           string
}

// UserUpdate is a partial admin update (nil fields keep their values).
type UserUpdate struct {
	DisplayName   *string
	Email         *string
	Disabled      *bool
	InstanceAdmin *bool
	// Password, when set, is an admin RESET (revoking the user's sessions
	// is the caller's job — it owns the SessionStore).
	Password string
}

// UserStore owns the user-management tables.
type UserStore struct {
	d   *db.DB
	now func() time.Time
	log *slog.Logger

	// ValidateFilter checks a standing predicate at write time (the
	// server wires query.ParseFilter; nil = unvalidated — production
	// wiring always sets it, tests may not).
	ValidateFilter func(string) error

	// principal cache: userID -> resolved access (short TTL; invalidated
	// in-process by every mutation). Cross-node changes propagate within
	// the TTL — role changes are admin-rare events.
	cacheTTL time.Duration
	mu       sync.Mutex
	cache    map[string]pcEntry
}

type pcEntry struct {
	p  *Principal
	at time.Time
}

const defaultPrincipalTTL = 15 * time.Second

// NewUserStore binds the store.
func NewUserStore(d *db.DB) *UserStore {
	return &UserStore{d: d, now: Now, log: slog.Default(), cacheTTL: defaultPrincipalTTL, cache: map[string]pcEntry{}}
}

// invalidate drops the principal cache for one user (call after every
// mutation that can change effective access).
func (s *UserStore) invalidate(userID string) {
	s.mu.Lock()
	delete(s.cache, userID)
	s.mu.Unlock()
}

// invalidateAll drops the whole cache (membership/role writes affect
// more than one user's resolution — user ids are not enumerable from the
// assignment row alone in the group lane, so the reset is whole-table;
// the table is admin-rare writes, the cost is one re-read per active
// user).
func (s *UserStore) invalidateAll() {
	s.mu.Lock()
	s.cache = map[string]pcEntry{}
	s.mu.Unlock()
}

// --- users --------------------------------------------------------------------

func validateLogin(login string) error {
	l := strings.ToLower(strings.TrimSpace(login))
	if !loginRe.MatchString(l) {
		return fmt.Errorf("auth: login %q is not a login handle (lowercase-first, 3-64 chars of [a-z0-9_.-])", login)
	}
	return nil
}

func validateEmail(email string) error {
	if email == "" {
		return nil
	}
	if len(email) > 254 || !strings.Contains(email, "@") || strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@") {
		return fmt.Errorf("auth: email %q is not an email address", email)
	}
	return nil
}

// canonicalEmail is the storage form (add-mcp-oidc fix round): trimmed
// AND lowercased — emails are identity keys for the SSO account mapping,
// and case-folding at every write seam is what makes the unique index
// and GetUserByEmail honest ('Alice@Corp.com' and 'alice@corp.com' are
// the same account, never two).
func canonicalEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// CreateUser validates and inserts a user PLUS their home-org membership
// row (the stamp-gate law: every user is a member of their home org).
// The password (when non-empty) is bcrypt-hashed; it is never stored or
// logged in plaintext. The org is REQUIRED — org-less creates are
// refused (the tenancy law: no row is ever stamped by the schema default
// from the API lane). The FIRST user of an EMPTY install (users table
// empty) is forced to instance_admin + org owner — the self-hosted
// story: one account, zero ceremony, everything on (add-rbac-model
// task 1.4; pinned by TestFirstUserBootstrap).
func (s *UserStore) CreateUser(ctx context.Context, nu NewUser) (*UserRecord, error) {
	login := strings.ToLower(strings.TrimSpace(nu.Login))
	if err := validateLogin(login); err != nil {
		return nil, err
	}
	if err := validateEmail(nu.Email); err != nil {
		return nil, err
	}
	if model.IDKind(nu.Org) != model.PrefixOrg {
		return nil, fmt.Errorf("auth: create user: org must be an org_ id (got %q)", nu.Org)
	}
	orgRole := nu.OrgRole
	if orgRole == "" {
		orgRole = OrgViewer // the least-privilege member default
	}
	if !ValidOrgRole(orgRole) {
		return nil, fmt.Errorf("auth: create user: unknown org role %q (want one of %s)", orgRole, strings.Join(OrgRoles, "|"))
	}
	instanceAdmin := nu.InstanceAdmin
	// THE FIRST-USER BOOTSTRAP (task 1.4): an EMPTY install's first user
	// is the instance admin AND the default org's owner — nothing less
	// can bootstrap a self-hosted box.
	var users int
	if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT COUNT(*) FROM users`)).Scan(&users); err != nil {
		return nil, fmt.Errorf("auth: create user: first-user probe: %w", err)
	}
	if users == 0 {
		instanceAdmin = true
		orgRole = OrgOwner
	}
	hash := ""
	if nu.Password != "" {
		h, err := HashPassword(nu.Password)
		if err != nil {
			return nil, err
		}
		hash = h
	}
	rec := &UserRecord{ID: model.NewID(model.PrefixUser), Login: login,
		DisplayName: strings.TrimSpace(nu.DisplayName), Email: canonicalEmail(nu.Email),
		OrgID: nu.Org, OrgRole: orgRole, InstanceAdmin: instanceAdmin, IsAdmin: instanceAdmin,
		CreatedAt: s.now().UnixMilli()}
	admin := 0
	if instanceAdmin {
		admin = 1
	}
	// User + membership in ONE transaction — a user without their home-org
	// membership row would violate the stamp-gate law the moment the
	// second insert failed.
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("auth: create user: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO users (id, org_id, login, display_name, email, password_hash, disabled, instance_admin, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?)`),
		rec.ID, rec.OrgID, rec.Login, rec.DisplayName, rec.Email, hash, admin, rec.CreatedAt); err != nil {
		if isUniqueViolation(err) {
			// Which unique key tripped: the login or the email identity?
			// Both dialects name the offending column/index in the message
			// (SQLite "users.login" / "users.email"; Postgres the
			// constraint name uq_users_email / the users_login key).
			if nu.Email != "" && isEmailViolation(err) {
				return nil, ErrEmailTaken
			}
			return nil, ErrLoginTaken
		}
		return nil, fmt.Errorf("auth: create user: %w", err)
	}
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO org_members (user_id, org_id, role, disabled, created_at)
			 VALUES (?, ?, ?, 0, ?)`),
		rec.ID, rec.OrgID, orgRole, rec.CreatedAt); err != nil {
		return nil, fmt.Errorf("auth: create user: membership: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("auth: create user: %w", err)
	}
	return rec, nil
}

func scanUser(sc interface{ Scan(...any) error }) (*UserRecord, error) {
	var u UserRecord
	var disabled, admin int
	var byHand int
	if err := sc.Scan(&u.ID, &u.Login, &u.DisplayName, &u.Email, &u.OrgID, &disabled, &admin, &u.CreatedAt,
		&u.OIDCAppliedRole, &byHand); err != nil {
		return nil, err
	}
	u.Disabled, u.InstanceAdmin, u.IsAdmin, u.OIDCRoleByHand = disabled != 0, admin != 0, admin != 0, byHand != 0
	return &u, nil
}

const userCols = `id, login, display_name, email, org_id, disabled, instance_admin, created_at,
	oidc_applied_role, oidc_role_by_hand`

// userMemberCols joins the home-org membership (role; disabled rows and
// missing rows both read "") — the listing/detail shape.
const userMemberCols = `u.id, u.login, u.display_name, u.email, u.org_id, u.disabled, u.instance_admin, u.created_at,
	COALESCE(m.role, ''), u.oidc_applied_role, u.oidc_role_by_hand`

// scanUserMember scans the membership-joined shape (userMemberCols: the
// 8 user columns + the home-org role; a missing/disabled membership row
// reads "").
func scanUserMember(sc interface{ Scan(...any) error }) (*UserRecord, error) {
	var u UserRecord
	var disabled, admin, byHand int
	if err := sc.Scan(&u.ID, &u.Login, &u.DisplayName, &u.Email, &u.OrgID, &disabled, &admin, &u.CreatedAt, &u.OrgRole,
		&u.OIDCAppliedRole, &byHand); err != nil {
		return nil, err
	}
	u.Disabled, u.InstanceAdmin, u.IsAdmin, u.OIDCRoleByHand = disabled != 0, admin != 0, admin != 0, byHand != 0
	return &u, nil
}

// GetUser returns one user by id.
func (s *UserStore) GetUser(ctx context.Context, id string) (*UserRecord, error) {
	u, err := scanUser(s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+userCols+` FROM users WHERE id = ?`), id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

// GetUserInOrg returns one user by id, org-scoped: a foreign-org user
// is the same ErrNotFound as an unknown one (the admin plane's no-leak
// read; "" org = the operator's unrestricted scope). The row carries
// the home-org membership role.
func (s *UserStore) GetUserInOrg(ctx context.Context, org, id string) (*UserRecord, error) {
	where, args := `u.id = ?`, []any{id}
	if org != "" {
		where += ` AND u.org_id = ?`
		args = append(args, org)
	}
	u, err := scanUserMember(s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+userMemberCols+` FROM users u
			 LEFT JOIN org_members m ON m.user_id = u.id AND m.org_id = u.org_id
			 WHERE `+where), args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

// GetUserByLogin returns one user by login (the login path).
func (s *UserStore) GetUserByLogin(ctx context.Context, login string) (*UserRecord, error) {
	u, err := scanUser(s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+userCols+` FROM users WHERE login = ?`), strings.ToLower(strings.TrimSpace(login))))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

// isEmailViolation reports whether a unique-violation error names the
// email identity key (vs the login).
func isEmailViolation(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "users.email") || strings.Contains(msg, "uq_users_email")
}

// GetUserByEmail returns the ONE user owning this email (storage form:
// trimmed, lowercased). FAILS CLOSED on duplicates: two rows sharing an
// email (legacy data predating the unique index, or a corrupted table)
// resolve to NO account — never an arbitrary one, which could be an
// admin's (add-mcp-oidc fix round: defense in depth under the index).
func (s *UserStore) GetUserByEmail(ctx context.Context, email string) (*UserRecord, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT `+userCols+` FROM users WHERE email = ?`), canonicalEmail(email))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var got *UserRecord
	n := 0
	for rows.Next() {
		u, serr := scanUser(rows)
		if serr != nil {
			return nil, serr
		}
		n++
		got = u
	}
	if rerr := rows.Err(); rerr != nil {
		return nil, rerr
	}
	switch {
	case n == 0:
		return nil, ErrNotFound
	case n > 1:
		s.log.Error("auth: multiple accounts share an email — refusing the SSO mapping (fail closed)",
			"email", canonicalEmail(email))
		return nil, fmt.Errorf("auth: multiple accounts share email %q — refusing to pick one; an admin must dedupe (the SSO mapping stays closed)", canonicalEmail(email))
	}
	return got, nil
}

// --- OIDC identity binding (add-mcp-oidc fix round) ---------------------------
//
// The FIRST login binds (issuer, sub) → user; every later login maps
// through the binding, so an email change at the IdP (or a second
// account created under a claimed email) can never remap SSO onto a
// different local account — the silent-takeover class the review
// flagged.

// ErrOIDCIdentityTaken: another account already holds this (issuer, sub).
var ErrOIDCIdentityTaken = errors.New("auth: this single sign-on identity is already linked to another account")

// UserByOIDCIdentity resolves the account bound to (issuer, sub)
// (ErrNotFound when never linked).
func (s *UserStore) UserByOIDCIdentity(ctx context.Context, issuer, sub string) (*UserRecord, error) {
	var userID string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT user_id FROM oidc_identities WHERE issuer = ? AND sub = ?`), issuer, sub).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.GetUser(ctx, userID)
}

// LinkOIDCIdentity binds (issuer, sub) → userID (first login). The
// stored email is the claim at link time — an audit trail, never a
// live mapping. A binding that already exists for another account
// refuses (ErrOIDCIdentityTaken); re-linking the SAME pair is a no-op.
func (s *UserStore) LinkOIDCIdentity(ctx context.Context, issuer, sub, userID, email string) error {
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO oidc_identities (issuer, sub, user_id, email, linked_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT (issuer, sub) DO NOTHING`),
		issuer, sub, userID, canonicalEmail(email), s.now().UnixMilli()); err != nil {
		return fmt.Errorf("auth: link oidc identity: %w", err)
	}
	// ON CONFLICT DO NOTHING hides a foreign binding — check what won.
	var bound string
	if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT user_id FROM oidc_identities WHERE issuer = ? AND sub = ?`), issuer, sub).Scan(&bound); err != nil {
		return err
	}
	if bound != userID {
		return ErrOIDCIdentityTaken
	}
	return nil
}

// --- just-in-time provisioning (add-oidc-jit-provisioning) -------------------
//
// design §4 (the creation) and §6 (the sticky hand): the single
// sign-on callback creates an account through CreateUserFromOIDC and
// applies the operator's role map through ApplyOIDCOrgRole. The two
// columns these write — users.oidc_applied_role, THE RECORD, and
// users.oidc_role_by_hand, THE MARK (migration 00062) — are internal to
// the store and its audit rows.

// CreateUserFromOIDC creates an account at a single sign-on (design §4):
// the user row, the home-org membership row and THE RECORD in ONE
// transaction. THE CREATION NEVER BOOTSTRAPS: instance_admin is 0 and
// the role is the GIVEN one whatever the users table holds — the
// empty-install probe is the callback's policy (CountUsers); this is the
// guarantee (CreateUser's own first-user probe is never run here). The
// display name is prepared by OIDCDisplayName (cut at 128 runes); a
// password is refused (a just-in-time account carries none).
func (s *UserStore) CreateUserFromOIDC(ctx context.Context, nu NewUser) (*UserRecord, error) {
	login := strings.ToLower(strings.TrimSpace(nu.Login))
	if err := validateLogin(login); err != nil {
		return nil, err
	}
	if err := validateEmail(nu.Email); err != nil {
		return nil, err
	}
	if nu.Email == "" {
		return nil, fmt.Errorf("auth: create user from oidc: the verified email is the account's identity and may not be empty")
	}
	if model.IDKind(nu.Org) != model.PrefixOrg {
		return nil, fmt.Errorf("auth: create user from oidc: org must be an org_ id (got %q)", nu.Org)
	}
	orgRole := nu.OrgRole
	if orgRole == "" {
		orgRole = OrgViewer
	}
	if !ValidOrgRole(orgRole) {
		return nil, fmt.Errorf("auth: create user from oidc: unknown org role %q (want one of %s)", orgRole, strings.Join(OrgRoles, "|"))
	}
	if nu.Password != "" || nu.InstanceAdmin {
		return nil, fmt.Errorf("auth: create user from oidc: a just-in-time account carries no password and never the instance-admin flag")
	}
	rec := &UserRecord{ID: model.NewID(model.PrefixUser), Login: login,
		DisplayName: OIDCDisplayName(nu.DisplayName, login), Email: canonicalEmail(nu.Email),
		OrgID: nu.Org, OrgRole: orgRole, OIDCAppliedRole: orgRole, CreatedAt: s.now().UnixMilli()}
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("auth: create user from oidc: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO users (id, org_id, login, display_name, email, password_hash, disabled, instance_admin,
			 oidc_applied_role, oidc_role_by_hand, created_at)
		 VALUES (?, ?, ?, ?, ?, '', 0, 0, ?, 0, ?)`),
		rec.ID, rec.OrgID, rec.Login, rec.DisplayName, rec.Email, orgRole, rec.CreatedAt); err != nil {
		if isUniqueViolation(err) {
			if isEmailViolation(err) {
				return nil, ErrEmailTaken
			}
			return nil, ErrLoginTaken
		}
		return nil, fmt.Errorf("auth: create user from oidc: %w", err)
	}
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO org_members (user_id, org_id, role, disabled, created_at)
		 VALUES (?, ?, ?, 0, ?)`),
		rec.ID, rec.OrgID, orgRole, rec.CreatedAt); err != nil {
		return nil, fmt.Errorf("auth: create user from oidc: membership: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("auth: create user from oidc: %w", err)
	}
	return rec, nil
}

// CountUsers is the empty-install probe (design §4): the callback
// refuses to create while the users table is empty — the first account
// is the operator's to make (TestFirstUserBootstrap's law: it is the
// instance admin and the default org's owner), never a sign-in's.
func (s *UserStore) CountUsers(ctx context.Context) (int, error) {
	var n int
	if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT COUNT(*) FROM users`)).Scan(&n); err != nil {
		return 0, fmt.Errorf("auth: count users: %w", err)
	}
	return n, nil
}

// OIDCRoleEvent is one audit fact of the sync, in the order the store
// produced it (design §9): Action is the suffix of the audit action
// (`applied` is the bare `user.oidc.role`), Before and After the row's
// maps. An unchanged sign-in produces none.
type OIDCRoleEvent struct {
	Action string
	Before map[string]any
	After  map[string]any
}

// The sync's verdicts (design §6's rows; the log line and the tests
// read them): the verdict returned is the LAST event's action, or
// steady / kept when none was written.
const (
	OIDCRoleAbsent   = "absent"
	OIDCRoleKept     = "kept"
	OIDCRoleSteady   = "steady"
	OIDCRoleApplied  = "applied"
	OIDCRoleRefused  = "refused"
	OIDCRoleReleased = "released"
	OIDCRoleResumed  = "resumed"
	OIDCRoleDeferred = "deferred"
	OIDCRoleAdopted  = "adopted"
)

// oidcRoleSyncHook, when set (tests only), runs between the compare and
// the write of the sync's transaction; tx is the transaction the compare
// ran in — nil under a mutant that moved the compare outside it (M12e:
// a hand edit landing between them is overwritten). Never set outside
// tests.
var oidcRoleSyncHook func(stage string, tx *sql.Tx)

// ApplyOIDCOrgRole runs design §6's decision for one sign-in, in the
// table's order. derived is nil when the configured claim is ABSENT
// (row 1: nothing changes, one `absent` row names claimName); takeover
// is the operator's oidc_takeover_existing. The compare — the raw read
// of the stored role C, the record A and the mark H — the verdict, the
// membership write and the record write are ONE transaction under the
// org's governance lock (D2): an administrator's edit either precedes
// the read (→ released) or follows the commit (→ released at the next
// sign-in); the sync's write never overwrites it. The membership write
// is the one SetOrgMembership runs (setOrgMembershipTx), so the
// last-owner guard and the partial update (a suspension stays) hold
// here too. ErrLastOwner is NOT an error here: the sign-in proceeds and
// a `refused` event is written; the record stays.
func (s *UserStore) ApplyOIDCOrgRole(ctx context.Context, org, userID, claimName string, derived *OIDCDerivedRole, takeover bool) ([]OIDCRoleEvent, string, error) {
	events := []OIDCRoleEvent{}
	role := func(v string) map[string]any { return map[string]any{"org_role": v} }
	if derived == nil {
		// Row 1 — ABSENT IS NOT EMPTY (design §5): nothing changes.
		var c string
		_ = s.d.Read.QueryRowContext(ctx, s.d.Rebind(
			`SELECT COALESCE(m.role, '') FROM users u
			 LEFT JOIN org_members m ON m.user_id = u.id AND m.org_id = u.org_id
			 WHERE u.id = ?`), userID).Scan(&c)
		events = append(events, OIDCRoleEvent{Action: OIDCRoleAbsent, Before: role(c),
			After: map[string]any{"claim": claimName, "org_role": c}})
		return events, OIDCRoleAbsent, nil
	}
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, "", fmt.Errorf("auth: apply oidc org role: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// The governance lock — the statement withLastOwnerGuard and
	// SetOrgMembership take: every statement below runs under it.
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`UPDATE orgs SET created_at = created_at WHERE id = ?`), org); err != nil {
		return nil, "", fmt.Errorf("auth: apply oidc org role: %w", err)
	}
	// The compare, INSIDE the transaction: the raw stored role C (the
	// membership row as stored, suspended or not), the record A and the
	// mark H from the user row.
	var c string
	if err := tx.QueryRowContext(ctx, s.d.Rebind(
		`SELECT COALESCE(m.role, '') FROM org_members m WHERE m.user_id = ? AND m.org_id = ?`),
		userID, org).Scan(&c); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, "", fmt.Errorf("auth: apply oidc org role: %w", err)
	}
	u, err := scanUser(tx.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+userCols+` FROM users WHERE id = ?`), userID))
	if err != nil {
		return nil, "", fmt.Errorf("auth: apply oidc org role: %w", err)
	}
	a, h := u.OIDCAppliedRole, u.OIDCRoleByHand
	if oidcRoleSyncHook != nil {
		oidcRoleSyncHook("compare", tx)
	}
	r := derived.Role
	writeRecord := func(applied string, byHand bool) error {
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`UPDATE users SET oidc_applied_role = ?, oidc_role_by_hand = ? WHERE id = ?`),
			applied, boolInt(byHand), userID); err != nil {
			return fmt.Errorf("auth: apply oidc org role: record: %w", err)
		}
		return nil
	}
	// apply is rows 4′ and 7: the role write through the shared seam
	// (the last-owner guard may refuse — a `refused` event, the record
	// stays) and the record.
	apply := func() error {
		want := r
		if _, _, err := setOrgMembershipTx(ctx, tx, s, u, userID, &want, nil); err != nil {
			if errors.Is(err, ErrLastOwner) {
				events = append(events, OIDCRoleEvent{Action: OIDCRoleRefused, Before: role(c),
					After: map[string]any{"org_role": c, "wanted": r, "reason": "last-owner"}})
				return writeRecord(a, h)
			}
			return err
		}
		events = append(events, OIDCRoleEvent{Action: OIDCRoleApplied, Before: role(c),
			After: map[string]any{"org_role": r, "via": derived.Via, "matched": derived.Matched}})
		return writeRecord(r, h)
	}
	finish := func(fallback string) ([]OIDCRoleEvent, string, error) {
		if err := tx.Commit(); err != nil {
			return nil, "", fmt.Errorf("auth: apply oidc org role: %w", err)
		}
		s.invalidate(userID)
		verdict := fallback
		if n := len(events); n > 0 {
			verdict = events[n-1].Action
		}
		return events, verdict, nil
	}
	// Row 2 — the mark is set and the role is not the record's: the hand
	// is sticky, whatever the map derives. Nothing written, no row.
	if h && c != a {
		return finish(OIDCRoleKept)
	}
	// Row 3 — the mark is set and the role IS the record's: the
	// administrator handed the role back. The mark clears (a `resumed`
	// row), then rows 5–7 run with it clear — c equals a here, so row 6
	// or row 7.
	if h {
		h = false
		events = append(events, OIDCRoleEvent{Action: OIDCRoleResumed, Before: role(c),
			After: map[string]any{"org_role": c, "record": a}})
		if err := writeRecord(a, false); err != nil {
			return nil, "", err
		}
		if r == c {
			return finish(OIDCRoleResumed)
		}
		if err := apply(); err != nil {
			return nil, "", err
		}
		return finish(OIDCRoleResumed)
	}
	// Rows 4 and 4′ — the record is empty: a PRE-EXISTING account.
	if a == "" {
		if !takeover {
			// Row 4 — NAME: the map would change the role; nothing is written.
			if r != c {
				events = append(events, OIDCRoleEvent{Action: OIDCRoleDeferred, Before: role(c),
					After: map[string]any{"org_role": c, "wanted": r}})
				return finish(OIDCRoleDeferred)
			}
			return finish(OIDCRoleSteady)
		}
		// Row 4′ — TAKE OVER (the operator's key).
		if r == c {
			events = append(events, OIDCRoleEvent{Action: OIDCRoleAdopted, Before: role(c), After: role(r)})
			if err := writeRecord(r, false); err != nil {
				return nil, "", err
			}
			return finish(OIDCRoleAdopted)
		}
		if err := apply(); err != nil {
			return nil, "", err
		}
		return finish(OIDCRoleApplied)
	}
	// Row 5 — the stored role differs from the record: an administrator's
	// hand is on the role since the system wrote it. Marked, once.
	if c != a {
		events = append(events, OIDCRoleEvent{Action: OIDCRoleReleased, Before: role(a),
			After: map[string]any{"org_role": c, "record": a}})
		if err := writeRecord(a, true); err != nil {
			return nil, "", err
		}
		return finish(OIDCRoleReleased)
	}
	// Row 6 — the steady state: nothing written, no row.
	if c == r {
		return finish(OIDCRoleSteady)
	}
	// Row 7 — APPLY.
	if err := apply(); err != nil {
		return nil, "", err
	}
	return finish(OIDCRoleApplied)
}

// PasswordHash returns the stored bcrypt hash for the login check
// ("" when none was ever set — the user cannot log in).
func (s *UserStore) PasswordHash(ctx context.Context, id string) (string, error) {
	var hash string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT password_hash FROM users WHERE id = ?`), id).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return hash, err
}

// ListUsers returns the org's users (admin surface; newest first). ""
// org = every org (the instance/operator scope). Rows carry the
// home-org membership role.
func (s *UserStore) ListUsers(ctx context.Context, org string) ([]*UserRecord, error) {
	where, args := "", []any{}
	if org != "" {
		where = ` WHERE u.org_id = ?`
		args = append(args, org)
	}
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT `+userMemberCols+` FROM users u
			 LEFT JOIN org_members m ON m.user_id = u.id AND m.org_id = u.org_id`+where+
			` ORDER BY u.created_at DESC, u.id`), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []*UserRecord{}
	for rows.Next() {
		u, err := scanUserMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// UpdateUser applies a partial update. An admin password RESET is
// distinguished from a self CHANGE by the caller (which checks the old
// password first) — both land here. Disabling the USER row of an org's
// last active owner refuses with ErrLastOwner (the same lock-out as a
// membership demotion — guarded in one org-locked tx, never a racy
// read-then-write).
func (s *UserStore) UpdateUser(ctx context.Context, id string, upd UserUpdate) (*UserRecord, error) {
	if upd.Email != nil {
		if err := validateEmail(*upd.Email); err != nil {
			return nil, err
		}
		// Canonical storage form (see canonicalEmail): the unique email
		// identity key lowercases at every seam.
		lower := canonicalEmail(*upd.Email)
		upd.Email = &lower
	}
	hash := ""
	if upd.Password != "" {
		h, err := HashPassword(upd.Password)
		if err != nil {
			return nil, err
		}
		hash = h
	}
	sets := []string{"display_name = display_name"} // UPDATE .. SET needs one true column
	args := []any{}
	if upd.DisplayName != nil {
		sets = append(sets, "display_name = ?")
		args = append(args, strings.TrimSpace(*upd.DisplayName))
	}
	if upd.Email != nil {
		sets = append(sets, "email = ?")
		args = append(args, *upd.Email)
	}
	if upd.Disabled != nil {
		v := 0
		if *upd.Disabled {
			v = 1
		}
		sets = append(sets, "disabled = ?")
		args = append(args, v)
	}
	if upd.InstanceAdmin != nil {
		v := 0
		if *upd.InstanceAdmin {
			v = 1
		}
		sets = append(sets, "instance_admin = ?")
		args = append(args, v)
	}
	if hash != "" {
		sets = append(sets, "password_hash = ?")
		args = append(args, hash)
	}
	args = append(args, id)
	update := func(q interface {
		ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	}) (sql.Result, error) {
		return q.ExecContext(ctx, s.d.Rebind(
			`UPDATE users SET `+strings.Join(sets, ", ")+` WHERE id = ?`), args...)
	}
	if upd.Disabled != nil && *upd.Disabled {
		// The disable path rides the last-owner guard: one org-locked
		// transaction covers the count and the write (review blocker 4:
		// the user-level disable must not strand an org ownerless).
		u, err := s.GetUser(ctx, id)
		if err != nil {
			return nil, err
		}
		if err := s.withLastOwnerGuard(ctx, u, func(tx *sql.Tx) error {
			res, err := update(tx)
			if err != nil {
				return fmt.Errorf("auth: update user: %w", err)
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return ErrNotFound
			}
			return nil
		}); err != nil {
			return nil, err
		}
	} else {
		res, err := update(s.d.Write)
		if err != nil {
			// The UPDATE can trip the same unique keys as CREATE (login, or
			// the email identity key) — map them to the same honest errors.
			if isUniqueViolation(err) {
				if upd.Email != nil && *upd.Email != "" && isEmailViolation(err) {
					return nil, ErrEmailTaken
				}
				return nil, ErrLoginTaken
			}
			return nil, fmt.Errorf("auth: update user: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, ErrNotFound
		}
	}
	s.invalidate(id)
	return s.GetUser(ctx, id)
}

// DeleteUser removes a user and, by FK cascade, their memberships, role
// assignments and sessions. The principal-keyed prefs rows have no FK —
// they are cleaned here explicitly. Deleting an org's last active owner
// refuses with ErrLastOwner (same guard, same tx as every other
// owner-removing path).
func (s *UserStore) DeleteUser(ctx context.Context, id string) (bool, error) {
	u, err := s.GetUser(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var n int64
	if err := s.withLastOwnerGuard(ctx, u, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, s.d.Rebind(
			`DELETE FROM users WHERE id = ?`), id)
		if err != nil {
			return fmt.Errorf("auth: delete user: %w", err)
		}
		n, _ = res.RowsAffected()
		if n == 0 {
			return nil // vanished between resolve and delete — honest not-found
		}
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`DELETE FROM user_prefs WHERE principal = ?`), "user:"+id); err != nil {
			// Best-effort hygiene: the user row is already gone; a stray
			// prefs row is inert (no principal will ever read it).
			_ = err
		}
		return nil
	}); err != nil {
		return false, err
	}
	if n == 0 {
		return false, nil
	}
	s.invalidate(id)
	return true, nil
}

// withLastOwnerGuard runs fn inside one transaction that first takes the
// org's governance lock and refuses when u is the org's only ACTIVE
// owner (membership enabled AND user row enabled — either disable locks
// governance as surely as a demotion). Every owner-removing write
// (membership demote/suspend, user disable, delete) rides this or its
// in-tx equivalent inside SetOrgMembership, so the count can never race
// a concurrent removal (review blocker 4: the old read-then-write let
// two demotions interleave to an ownerless org).
func (s *UserStore) withLastOwnerGuard(ctx context.Context, u *UserRecord, fn func(tx *sql.Tx) error) error {
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("auth: last-owner guard: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// The governance lock: a self-assigning UPDATE on the org row
	// serializes this org's owner-removing writers (Postgres row lock;
	// SQLite's single writer) for the life of the tx.
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`UPDATE orgs SET created_at = created_at WHERE id = ?`), u.OrgID); err != nil {
		return fmt.Errorf("auth: last-owner guard: %w", err)
	}
	var role string
	var mdis int
	switch err := tx.QueryRowContext(ctx, s.d.Rebind(
		`SELECT role, disabled FROM org_members WHERE user_id = ? AND org_id = ?`), u.ID, u.OrgID).
		Scan(&role, &mdis); {
	case errors.Is(err, sql.ErrNoRows):
		// No membership row: not an owner, nothing to guard.
	case err != nil:
		return fmt.Errorf("auth: last-owner guard: %w", err)
	case role == OrgOwner && mdis == 0 && !u.Disabled:
		if others, err := countActiveOwnersExcept(ctx, tx, s, u.OrgID, u.ID); err != nil {
			return err
		} else if others == 0 {
			return ErrLastOwner
		}
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// --- groups ---------------------------------------------------------------------

// CreateGroup validates and inserts a group in one org (required — a
// group is an org-internal permission container; the org comes from the
// creating principal's resolved context).
func (s *UserStore) CreateGroup(ctx context.Context, org, name, description string) (*GroupRecord, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return nil, fmt.Errorf("auth: group name must be 1-128 characters")
	}
	if model.IDKind(org) != model.PrefixOrg {
		return nil, fmt.Errorf("auth: create group: org must be an org_ id (got %q)", org)
	}
	rec := &GroupRecord{ID: model.NewID(model.PrefixGroup), OrgID: org, Name: name,
		Description: strings.TrimSpace(description), CreatedAt: s.now().UnixMilli()}
	_, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO groups (id, org_id, name, description, created_at) VALUES (?, ?, ?, ?, ?)`),
		rec.ID, rec.OrgID, rec.Name, rec.Description, rec.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrGroupNameTaken
		}
		return nil, fmt.Errorf("auth: create group: %w", err)
	}
	return rec, nil
}

// groupCols selects group rows with the member count. The subquery
// correlates on the table ALIAS g — every query using groupCols must
// alias `FROM groups g` (SQLite resolves the alias, not the table name,
// once one exists).
const groupCols = `g.id, g.org_id, g.name, g.description, g.created_at,
	(SELECT COUNT(*) FROM group_members m WHERE m.group_id = g.id)`

func scanGroup(sc interface{ Scan(...any) error }) (*GroupRecord, error) {
	var g GroupRecord
	if err := sc.Scan(&g.ID, &g.OrgID, &g.Name, &g.Description, &g.CreatedAt, &g.MemberCount); err != nil {
		return nil, err
	}
	return &g, nil
}

// GetGroup returns one group by id. org (when non-empty) scopes the
// read — a foreign-org group is the same ErrNotFound as an unknown one.
func (s *UserStore) GetGroup(ctx context.Context, org, id string) (*GroupRecord, error) {
	where, args := `g.id = ?`, []any{id}
	if org != "" {
		where += ` AND g.org_id = ?`
		args = append(args, org)
	}
	g, err := scanGroup(s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+groupCols+` FROM groups g WHERE `+where), args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if g.Members, err = s.ListMembers(ctx, id); err != nil {
		return nil, err
	}
	if g.Roles, err = s.ListGroupProjectRoles(ctx, id); err != nil {
		return nil, err
	}
	return g, nil
}

// ListGroups returns the org's groups with their member counts ("" org =
// every org, the operator scope).
func (s *UserStore) ListGroups(ctx context.Context, org string) ([]*GroupRecord, error) {
	where, args := "", []any{}
	if org != "" {
		where = ` WHERE g.org_id = ?`
		args = append(args, org)
	}
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT `+groupCols+` FROM groups g`+where+` ORDER BY g.name`), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []*GroupRecord{}
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// UpdateGroup renames / redescription a group.
func (s *UserStore) UpdateGroup(ctx context.Context, id string, name, description *string) (*GroupRecord, error) {
	sets := []string{}
	args := []any{}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" || len(n) > 128 {
			return nil, fmt.Errorf("auth: group name must be 1-128 characters")
		}
		sets = append(sets, "name = ?")
		args = append(args, n)
	}
	if description != nil {
		sets = append(sets, "description = ?")
		args = append(args, strings.TrimSpace(*description))
	}
	if len(sets) > 0 {
		args = append(args, id)
		res, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
			`UPDATE groups SET `+strings.Join(sets, ", ")+` WHERE id = ?`), args...)
		if err != nil {
			if isUniqueViolation(err) {
				return nil, ErrGroupNameTaken
			}
			return nil, fmt.Errorf("auth: update group: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, ErrNotFound
		}
		s.invalidateAll() // group rows surface in resolutions
	}
	return s.GetGroup(ctx, "", id)
}

// DeleteGroup removes a group and atomically sweeps its group-scoped saved
// filters in the same transaction; memberships, role assignments, and
// per-viewer filter_favorites cascade by foreign key.
func (s *UserStore) DeleteGroup(ctx context.Context, id string) (bool, error) {
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("auth: delete group: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM groups WHERE id = ?`), id)
	if err != nil {
		return false, fmt.Errorf("auth: delete group: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return false, nil
	}
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM saved_filters WHERE scope = 'group' AND group_id = ?`), id); err != nil {
		return false, fmt.Errorf("auth: delete group saved filters: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("auth: delete group commit: %w", err)
	}
	s.invalidateAll()
	return true, nil
}

// AddMember puts a user in a group (idempotent — a duplicate insert is
// the desired end state, not an error). The user must belong to the
// group's org (a group is an org-internal permission container).
func (s *UserStore) AddMember(ctx context.Context, groupID, userID string) error {
	u, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	gorg, err := s.groupOrg(ctx, groupID)
	if err != nil {
		return err
	}
	if u.OrgID != gorg {
		return ErrNotFound // no org-existence oracle: same shape as an unknown group
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO group_members (org_id, group_id, user_id, added_at)
			 VALUES ((SELECT org_id FROM groups WHERE id = ?), ?, ?, ?)`),
		groupID, groupID, userID, s.now().UnixMilli()); err != nil {
		if isUniqueViolation(err) {
			return nil // already a member — idempotent admin UX
		}
		return fmt.Errorf("auth: add member: %w", err)
	}
	s.invalidate(userID)
	s.invalidateAll()
	return nil
}

// RemoveMember drops a user from a group (idempotent).
func (s *UserStore) RemoveMember(ctx context.Context, groupID, userID string) error {
	if err := s.groupExists(ctx, groupID); err != nil {
		return err
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM group_members WHERE group_id = ? AND user_id = ?`), groupID, userID); err != nil {
		return fmt.Errorf("auth: remove member: %w", err)
	}
	s.invalidate(userID)
	s.invalidateAll()
	return nil
}

// ListMembers returns a group's members (login order).
func (s *UserStore) ListMembers(ctx context.Context, groupID string) ([]UserRecord, error) {
	if err := s.groupExists(ctx, groupID); err != nil {
		return nil, err
	}
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT `+userMemberCols+`
			FROM users u
			JOIN group_members gm ON gm.user_id = u.id
			LEFT JOIN org_members m ON m.user_id = u.id AND m.org_id = u.org_id
			WHERE gm.group_id = ? ORDER BY u.login`), groupID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []UserRecord{}
	for rows.Next() {
		u, err := scanUserMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

// ListUserGroups returns the groups a user belongs to.
func (s *UserStore) ListUserGroups(ctx context.Context, userID string) ([]*GroupRecord, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT `+groupCols+` FROM groups g
			JOIN group_members m ON m.group_id = g.id
			WHERE m.user_id = ? ORDER BY g.name`), userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []*GroupRecord{}
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *UserStore) groupExists(ctx context.Context, id string) error {
	var one int
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT 1 FROM groups WHERE id = ?`), id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// groupOrg resolves a group's org (ErrNotFound for an unknown group).
func (s *UserStore) groupOrg(ctx context.Context, id string) (string, error) {
	var org string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT org_id FROM groups WHERE id = ?`), id).Scan(&org)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return org, err
}

// groupOrgIn resolves a group's org inside the CALLER's org ("" = the
// operator's unrestricted scope): a foreign-org group is the same
// ErrNotFound as an unknown one — the no-leak law the role lanes'
// pre-check and their store predicate share (add-audit-fixes-4
// finding 2).
func (s *UserStore) groupOrgIn(ctx context.Context, callerOrg, id string) (string, error) {
	q, args := `SELECT org_id FROM groups WHERE id = ?`, []any{id}
	if callerOrg != "" {
		q += ` AND org_id = ?`
		args = append(args, callerOrg)
	}
	var org string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(q), args...).Scan(&org)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return org, err
}

// --- per-project role assignment ----------------------------------------------

// projectExists checks the FK target for a readable error.
func (s *UserStore) projectExists(ctx context.Context, id string) error {
	var one int
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT 1 FROM projects WHERE id = ?`), id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrProjectNotFound
	}
	return err
}

// projectOrg resolves a project's org ("" = no such project).
func (s *UserStore) projectOrg(ctx context.Context, id string) string {
	var org string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT org_id FROM projects WHERE id = ?`), id).Scan(&org)
	if err != nil {
		return ""
	}
	return org
}

// checkProjectInOrg enforces the org-aware grant lane (add-orgs-tenancy
// slice 2): a role assignment may only name a project in the ASSIGNEE'S
// org — a cross-org project answers the same ErrProjectNotFound as an
// unknown one (grants gain org awareness; byte-identical refusal).
func (s *UserStore) checkProjectInOrg(ctx context.Context, project, org string) error {
	if err := s.projectExists(ctx, project); err != nil {
		return err
	}
	if s.projectOrg(ctx, project) != org {
		return ErrProjectNotFound
	}
	return nil
}

// validateAssignment checks role + standing predicate shape.
func (s *UserStore) validateAssignment(role, standingFilter string) error {
	if !ValidProjectRole(role) {
		return fmt.Errorf("auth: unknown role %q (want one of %s)", role, strings.Join(ProjectRoles, "|"))
	}
	if standingFilter != "" {
		if len(standingFilter) > 4096 {
			return fmt.Errorf("auth: standing filter exceeds 4096 bytes")
		}
		if s.ValidateFilter != nil {
			if err := s.ValidateFilter(standingFilter); err != nil {
				return fmt.Errorf("auth: standing filter: %w", err)
			}
		}
	}
	return nil
}

// SetGroupProjectRole upserts a group's role (and standing filter) in one
// project. The project must be in the GROUP's org (org-aware grants), and
// the group must resolve inside the CALLER's org (add-audit-fixes-4
// finding 2: callerOrg "" = the operator plane; a foreign-org group is
// the same ErrNotFound as an unknown one).
func (s *UserStore) SetGroupProjectRole(ctx context.Context, callerOrg, groupID, project, role, standingFilter, actor string) error {
	gorg, err := s.groupOrgIn(ctx, callerOrg, groupID)
	if err != nil {
		return err
	}
	if err := s.checkProjectInOrg(ctx, project, gorg); err != nil {
		return err
	}
	if err := s.validateAssignment(role, standingFilter); err != nil {
		return err
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO group_project_roles (org_id, group_id, project_id, role, standing_filter, updated_at, updated_by)
			 VALUES ((SELECT org_id FROM projects WHERE id = ?), ?, ?, ?, ?, ?, ?)
			 ON CONFLICT (group_id, project_id) DO UPDATE SET
			role = excluded.role, standing_filter = excluded.standing_filter,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		project, groupID, project, role, standingFilter, s.now().UnixMilli(), actor); err != nil {
		return fmt.Errorf("auth: set group role: %w", err)
	}
	s.invalidateAll()
	return nil
}

// ClearGroupProjectRole removes a group's role in one project. The
// caller-org predicate resolves the group first (finding 2: foreign
// group = no-leak ErrNotFound) and belts the DELETE with the same org.
func (s *UserStore) ClearGroupProjectRole(ctx context.Context, callerOrg, groupID, project string) error {
	if _, err := s.groupOrgIn(ctx, callerOrg, groupID); err != nil {
		return err
	}
	q, args := `DELETE FROM group_project_roles WHERE group_id = ? AND project_id = ?`, []any{groupID, project}
	if callerOrg != "" {
		q += ` AND org_id = ?`
		args = append(args, callerOrg)
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(q), args...); err != nil {
		return fmt.Errorf("auth: clear group role: %w", err)
	}
	s.invalidateAll()
	return nil
}

// ListGroupProjectRoles returns a group's per-project assignments.
func (s *UserStore) ListGroupProjectRoles(ctx context.Context, groupID string) ([]ProjectRoleEntry, error) {
	if err := s.groupExists(ctx, groupID); err != nil {
		return nil, err
	}
	return s.listRoles(ctx, `SELECT project_id, role, standing_filter, updated_at, updated_by
		FROM group_project_roles WHERE group_id = ? ORDER BY project_id`, groupID)
}

// SetUserProjectRole upserts the user's DIRECT role (and standing filter)
// in one project. The project must be in the USER's org (org-aware
// grants: a cross-org assignment is refused like an unknown project), and
// the user must resolve inside the CALLER's org (add-audit-fixes-4
// finding 2: callerOrg "" = the operator plane; a foreign-org user is
// the same ErrNotFound as an unknown one).
func (s *UserStore) SetUserProjectRole(ctx context.Context, callerOrg, userID, project, role, standingFilter, actor string) error {
	u, err := s.GetUserInOrg(ctx, callerOrg, userID)
	if err != nil {
		return err
	}
	if err := s.checkProjectInOrg(ctx, project, u.OrgID); err != nil {
		return err
	}
	if err := s.validateAssignment(role, standingFilter); err != nil {
		return err
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO user_project_roles (org_id, user_id, project_id, role, standing_filter, updated_at, updated_by)
			 VALUES ((SELECT org_id FROM projects WHERE id = ?), ?, ?, ?, ?, ?, ?)
			 ON CONFLICT (user_id, project_id) DO UPDATE SET
			role = excluded.role, standing_filter = excluded.standing_filter,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		project, userID, project, role, standingFilter, s.now().UnixMilli(), actor); err != nil {
		return fmt.Errorf("auth: set user role: %w", err)
	}
	s.invalidate(userID)
	s.invalidateAll()
	return nil
}

// ClearUserProjectRole removes the user's direct role in one project.
// The caller-org predicate resolves the user first (finding 2: foreign
// user = no-leak ErrNotFound) and belts the DELETE with the same org.
func (s *UserStore) ClearUserProjectRole(ctx context.Context, callerOrg, userID, project string) error {
	if _, err := s.GetUserInOrg(ctx, callerOrg, userID); err != nil {
		return err
	}
	q, args := `DELETE FROM user_project_roles WHERE user_id = ? AND project_id = ?`, []any{userID, project}
	if callerOrg != "" {
		q += ` AND org_id = ?`
		args = append(args, callerOrg)
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(q), args...); err != nil {
		return fmt.Errorf("auth: clear user role: %w", err)
	}
	s.invalidate(userID)
	s.invalidateAll()
	return nil
}

// ListUserProjectRoles returns a user's direct per-project assignments.
func (s *UserStore) ListUserProjectRoles(ctx context.Context, userID string) ([]ProjectRoleEntry, error) {
	if _, err := s.GetUser(ctx, userID); err != nil {
		return nil, err
	}
	return s.listRoles(ctx, `SELECT project_id, role, standing_filter, updated_at, updated_by
		FROM user_project_roles WHERE user_id = ? ORDER BY project_id`, userID)
}

func (s *UserStore) listRoles(ctx context.Context, q, id string) ([]ProjectRoleEntry, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(q), id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []ProjectRoleEntry{}
	for rows.Next() {
		var e ProjectRoleEntry
		if err := rows.Scan(&e.ProjectID, &e.Role, &e.StandingFilter, &e.UpdatedAt, &e.UpdatedBy); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// --- org membership (add-rbac-model plane 1) ---------------------------------

// Membership is the ACTIVE home-org membership row: (role, true) for an
// enabled row; ("", false) when the row is missing OR disabled — both
// are "not a member" for every reach question (login, content, gates).
func (s *UserStore) Membership(ctx context.Context, userID, org string) (string, bool) {
	var role string
	var disabled int
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT role, disabled FROM org_members WHERE user_id = ? AND org_id = ?`), userID, org).
		Scan(&role, &disabled)
	if err != nil || disabled != 0 {
		return "", false // no row, store error, or suspended: all read "not a member"
	}
	return role, true
}

// ErrLastOwner guards the last-owner demotion (an org without an active
// owner is unauditable — the owner rung assigns admins/owners).
var ErrLastOwner = errors.New("auth: cannot demote the last owner of the org")

// CanAssignOrgRole is the escalation ladder of org-role writes
// (add-rbac-model task 4.3): only OWNERS assign admin/owner; org admins
// assign viewer/developer/maintainer; the instance plane (operator token
// or instance_admin flag) assigns anything — every membership write is
// audited at the handler seam, so an instance-admin mint is visible.
func CanAssignOrgRole(callerOrgRole string, callerInstance bool, target string) bool {
	if !ValidOrgRole(target) {
		return false
	}
	if callerInstance {
		return true
	}
	switch callerOrgRole {
	case OrgOwner:
		return true
	case OrgAdmin:
		return target == OrgViewer || target == OrgDeveloper || target == OrgMaintainer
	default:
		return false
	}
}

// SetOrgMembership upserts the target's home-org membership (role change
// and/or suspend). It returns the previous state for the audit row.
// Guards (besides the caller-plane check the handler owns): the target
// must exist in the org, the role must be valid, and demoting an org's
// LAST active owner refuses (ErrLastOwner — counted inside the same
// org-locked transaction as the write, never a racy read-then-write).
//
// PARTIAL-UPDATE SEMANTICS (review blocker 3): only the columns the
// request named are written — a role-only edit preserves `disabled`
// (the old upsert resurrected suspended members), and a disabled-only
// edit preserves the role (the old shape fed the door-collapsed ""
// role into the insert and tripped the CHECK constraint with a 400).
func (s *UserStore) SetOrgMembership(ctx context.Context, org, userID string, role *string, disabled *bool) (before string, wasDisabled bool, err error) {
	if role != nil && !ValidOrgRole(*role) {
		return "", false, fmt.Errorf("auth: unknown org role %q (want one of %s)", *role, strings.Join(OrgRoles, "|"))
	}
	u, err := s.GetUserInOrg(ctx, org, userID)
	if err != nil {
		return "", false, err
	}
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return "", false, fmt.Errorf("auth: set org membership: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	before, wasDisabled, err = setOrgMembershipTx(ctx, tx, s, u, userID, role, disabled)
	if err != nil {
		return before, wasDisabled, err
	}
	if err := tx.Commit(); err != nil {
		return before, wasDisabled, fmt.Errorf("auth: set org membership: %w", err)
	}
	s.invalidate(userID)
	return before, wasDisabled, nil
}

// setOrgMembershipTx is the membership write SetOrgMembership and the
// single sign-on role sync (ApplyOIDCOrgRole) run inside their OWN
// transaction (add-oidc-jit-provisioning, design §6, D2): the org's
// governance lock, the RAW stored row, the last-owner guard and the
// partial upsert — SetOrgMembership's own body between its BeginTx and
// its Commit, lifted out unchanged, so both writers serialize on the
// same org row and neither wraps the other's transaction. u is the
// target (its org and its disabled flag feed the guard); role and
// disabled are the partial-update pointers (nil keeps that column).
func setOrgMembershipTx(ctx context.Context, tx *sql.Tx, s *UserStore, u *UserRecord, userID string, role *string, disabled *bool) (before string, wasDisabled bool, err error) {
	// The governance lock (see withLastOwnerGuard): the count below cannot
	// race a concurrent owner-removing write of the same org.
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`UPDATE orgs SET created_at = created_at WHERE id = ?`), u.OrgID); err != nil {
		return "", false, fmt.Errorf("auth: set org membership: %w", err)
	}
	// The RAW stored row — NOT the door-collapsed Membership() shape: the
	// stored role must feed the write-back even when the row is disabled.
	var cur string
	var curDis int
	rowMissing := false
	switch err := tx.QueryRowContext(ctx, s.d.Rebind(
		`SELECT role, disabled FROM org_members WHERE user_id = ? AND org_id = ?`), userID, u.OrgID).
		Scan(&cur, &curDis); {
	case errors.Is(err, sql.ErrNoRows):
		cur, curDis, rowMissing = "", 0, true
	case err != nil:
		return "", false, fmt.Errorf("auth: set org membership: %w", err)
	}
	before, wasDisabled = cur, curDis != 0
	newRole := cur
	switch {
	case role != nil:
		newRole = *role
	case rowMissing:
		newRole = OrgViewer // a disabled-only write on a row-less user creates the default membership
	}
	// Last-owner guard: moving the only ACTIVE owner off owner (demotion
	// or suspension) locks the org's governance ladder.
	if cur == OrgOwner && curDis == 0 && !u.Disabled && ((role != nil && *role != OrgOwner) || (disabled != nil && *disabled)) {
		if others, err := countActiveOwnersExcept(ctx, tx, s, u.OrgID, userID); err != nil {
			return before, wasDisabled, err
		} else if others == 0 {
			return before, wasDisabled, ErrLastOwner
		}
	}
	if role != nil || disabled != nil {
		dis := curDis
		if disabled != nil {
			dis = boolInt(*disabled)
		}
		sets := "role = excluded.role"
		if disabled != nil {
			sets += ", disabled = excluded.disabled"
		}
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`INSERT INTO org_members (user_id, org_id, role, disabled, created_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT (user_id, org_id) DO UPDATE SET `+sets),
			userID, u.OrgID, newRole, dis, s.now().UnixMilli()); err != nil {
			return before, wasDisabled, fmt.Errorf("auth: set org membership: %w", err)
		}
	}
	return before, wasDisabled, nil
}

// countActiveOwnersExcept counts the org's ACTIVE owners besides the
// named user: membership row enabled AND user row enabled — either
// disable is as locky as a demotion for governance purposes (the
// last-owner invariant covers the user-level disable path too).
func countActiveOwnersExcept(ctx context.Context, tx *sql.Tx, s *UserStore, org, exceptUserID string) (int, error) {
	var n int
	if err := tx.QueryRowContext(ctx, s.d.Rebind(
		`SELECT COUNT(*) FROM org_members m
			 JOIN users u ON u.id = m.user_id
			 WHERE m.org_id = ? AND m.role = 'owner' AND m.disabled = 0
			   AND u.disabled = 0 AND m.user_id != ?`), org, exceptUserID).Scan(&n); err != nil {
		return 0, fmt.Errorf("auth: count active owners: %w", err)
	}
	return n, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- effective access ------------------------------------------------------------

// rawAssignment is one loaded (role, standing-filter, source) row of the
// per-project (and per-space) resolution — the shared shape of both lanes.
type rawAssignment struct {
	role, standing, source string
}

// EffectiveAccess resolves everything the user can do: the user row, the
// instance flag, the ORG membership (add-rbac-model: the org role is the
// default across all org projects — content and governance bundles ride
// the EffectiveAccess/principal, not the per-project map), per-project
// OVERRIDE roles (union of group roles + direct role, each expanded to
// its scope bundle) and — add-spaces — the space-grant lane: a member
// project WITHOUT an explicit grant for this user inherits the space's
// grant (explicit-beats-inherited).
func (s *UserStore) EffectiveAccess(ctx context.Context, userID string) (*EffectiveAccess, error) {
	u, err := s.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	ea := &EffectiveAccess{User: u, InstanceAdmin: u.InstanceAdmin, Projects: map[string]*ProjectAccess{}}
	// MEMBERSHIP IS THE DOOR: no active home-org row → no org role, no
	// content reach, no governance. The instance flag (if set) and the
	// self plane remain — the flag is operations, never content.
	if role, active := s.Membership(ctx, userID, u.OrgID); active {
		ea.OrgRole = role
		if raw, ok := OrgContentScopes(role); ok {
			for _, r := range raw {
				if sc, err := ParseScope(r); err == nil {
					ea.OrgScopes = append(ea.OrgScopes, sc)
				}
			}
		}
		if raw, ok := OrgGovScopes(role); ok {
			for _, r := range raw {
				if sc, err := ParseScope(r); err == nil {
					ea.GovScopes = append(ea.GovScopes, sc)
				}
			}
		}
		ea.OrgSeesAll = ContentRank(role) > 0
	}
	perProject := map[string][]rawAssignment{}
	spaceFilled := map[string]string{} // project -> the space whose grant filled it

	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT gpr.project_id, gpr.role, gpr.standing_filter, gpr.group_id
			 FROM group_members gm
			 JOIN group_project_roles gpr ON gpr.group_id = gm.group_id
			 JOIN projects p ON p.id = gpr.project_id AND p.org_id = ?
			 WHERE gm.user_id = ?`), u.OrgID, userID)
	if err != nil {
		return nil, fmt.Errorf("auth: resolve group roles: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var proj, role, standing, groupID string
		if err := rows.Scan(&proj, &role, &standing, &groupID); err != nil {
			return nil, err
		}
		perProject[proj] = append(perProject[proj], rawAssignment{role, standing, "group:" + groupID})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT r.project_id, r.role, r.standing_filter FROM user_project_roles r
			 JOIN projects p ON p.id = r.project_id AND p.org_id = ?
			 WHERE r.user_id = ?`), u.OrgID, userID)
	if err != nil {
		return nil, fmt.Errorf("auth: resolve user roles: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var proj, role, standing string
		if err := rows.Scan(&proj, &role, &standing); err != nil {
			return nil, err
		}
		perProject[proj] = append(perProject[proj], rawAssignment{role, standing, "user"})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Space-grant lane (add-spaces): one-grant-covers-many. A space's
	// grant fills the gap in member projects WITHOUT an explicit
	// assignment for this user — a project role always wins over the
	// space role (explicit-beats-inherited, one hop, no chains). Space
	// grants never widen powers beyond member projects: the membership
	// map below keys on projects.space_id, so an unassigned project is
	// unreachable by construction.
	if perSpace, err := s.resolveSpaceAssignments(ctx, userID, u.OrgID); err != nil {
		return nil, err
	} else if len(perSpace) > 0 {
		members, err := s.spaceMembers(ctx, perSpace)
		if err != nil {
			return nil, err
		}
		for spaceID, grants := range perSpace {
			for _, proj := range members[spaceID] {
				if len(perProject[proj]) > 0 {
					continue // the project's explicit grant wins
				}
				perProject[proj] = append(perProject[proj], grants...)
				spaceFilled[proj] = spaceID
			}
		}
	}

	for proj, assignments := range perProject {
		pa := &ProjectAccess{Project: proj}
		roleSeen := map[string]bool{}
		scopeSeen := map[string]bool{}
		addRole := func(role string) {
			if roleSeen[role] {
				return
			}
			roleSeen[role] = true
			pa.Roles = append(pa.Roles, role)
			if BypassesStandingFilters(role) {
				pa.BypassesStandingFilters = true
			}
			if scopes, ok := ProjectRoleScopes(role); ok {
				for _, raw := range scopes {
					if sc, err := ParseScope(raw); err == nil && !scopeSeen[raw] {
						scopeSeen[raw] = true
						pa.Scopes = append(pa.Scopes, sc)
					}
				}
			}
		}
		for _, a := range assignments {
			addRole(a.role)
			if a.standing != "" {
				pa.StandingFilters = append(pa.StandingFilters, StandingFilter{Source: a.source, Predicate: a.standing})
			}
		}
		sort.Strings(pa.Roles)
		pa.ViaSpace = spaceFilled[proj]
		ea.Projects[proj] = pa
	}
	return ea, nil
}

// PrincipalFor builds the request principal for a login session,
// cache-first (short TTL, invalidated in-process by every mutation).
// Returns (nil, nil) for unknown or disabled users — the session resolves
// to nothing and the middleware answers 401.
func (s *UserStore) PrincipalFor(ctx context.Context, userID string) (*Principal, error) {
	s.mu.Lock()
	if e, ok := s.cache[userID]; ok && s.now().Sub(e.at) < s.cacheTTL {
		s.mu.Unlock()
		return e.p, nil
	}
	s.mu.Unlock()
	ea, err := s.EffectiveAccess(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if ea.User.Disabled {
		return nil, nil
	}
	p := ea.Principal()
	s.mu.Lock()
	s.cache[userID] = pcEntry{p: p, at: s.now()}
	s.mu.Unlock()
	return p, nil
}

// isUniqueViolation reports a unique/primary-key violation across the
// SQLite and Postgres drivers (portable idempotence checks).
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") || // SQLite
		strings.Contains(msg, "duplicate key value") // Postgres
}
