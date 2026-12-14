// Standing-filter visibility wiring (openspec add-user-management
// slice 3): resolves a request's row-visibility boundary from the
// principal + the user-management store and hands it to the query and
// triage services' WHERE seams (query.Service.Standing /
// triage.Service.Standing - both set once at route registration).
//
// Resolution rules (design D5):
//   - only KindUser principals carry standing filters - keys, the admin
//     token, PATs and none-mode are identity-free by design (service
//     principals have no group/user identity to bound);
//   - the global-admin flag bypasses everywhere;
//   - a project's boundary bypasses when ANY effective role there holds
//     project-settings write (maintainer/admin) - managers must see what
//     they configure;
//   - otherwise the stored predicates compose: (OR of the group
//     predicates) AND (the user's own predicate).
//
// Effective access resolves cache-first (15s TTL - the same window the
// auth store's principal cache uses, invalidated in-process on every
// mutation there; cross-node role writes propagate within the TTL,
// admin-rare events by the same reasoning as the principal cache).
package server

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/notify"
	"github.com/burgdev/testorama/internal/query"
)

// standingTTL mirrors the auth store's principal-cache window.
const standingTTL = 15 * time.Second

type standingEntry struct {
	ea  *auth.EffectiveAccess
	at  time.Time
	vis map[string]*query.Visibility // composed boundary per project - parsed once per TTL window
}

// standingCache memoizes per-user effective access for the visibility
// resolution (reads hit it on every list - the map keeps the boundary
// off the request hot path).
type standingCache struct {
	mu      sync.Mutex
	entries map[string]*standingEntry
}

// sharedStanding returns the server-wide standing cache (lazily built:
// hand-built bare structs - routes() never ran - stay allocation-free).
// ONE cache backs every consumer of per-user boundaries: the query and
// triage standing resolvers AND the virtual resolver's per-member
// boundary reads - one entry per user per TTL window no matter which
// seam asks.
func (s *Server) sharedStanding() *standingCache {
	if s.standing == nil {
		s.standing = &standingCache{entries: map[string]*standingEntry{}}
	}
	return s.standing
}

// standingResolver builds the per-request boundary resolver handed to
// the query and triage services. It reads the SHARED server-wide cache
// (sharedStanding) - the virtual resolver rides the same entries.
//
// KindKey principals (run-5 MED): a PAT is its MINTER's credential - the
// key row records created_by "user:<id>" at mint (pat.go), so the
// boundary resolves against the minter's live standing filters at use
// time (tightening propagates within the standing TTL, exactly like the
// session lane; the PAT never held more than the minter). Admin-issued
// keys ("admin"/"key:…" creators) carry no user identity to bound and
// stay identity-free by design (D5). A vanished minter resolves to no
// boundary - the key's own scopes still cap it.
func (s *Server) standingResolver() query.StandingResolver {
	c := s.sharedStanding()
	keyMinters := &keyMinterCache{entries: map[string]keyMinterEntry{}}
	return func(ctx context.Context, project string) (*query.Visibility, error) {
		p := auth.PrincipalFromContext(ctx)
		if p == nil || p.InstanceAdmin {
			return nil, nil
		}
		switch p.Kind {
		case auth.KindUser:
			return c.boundary(ctx, s.users, p.ID, project)
		case auth.KindKey:
			minter, kerr := s.keyMinter(ctx, keyMinters, p.ID)
			if kerr != nil {
				// A store FAILURE is never a silent no-boundary (fix round):
				// fail closed for the read instead of serving unbounded rows
				// through a transient error.
				return nil, kerr
			}
			if minter == "" {
				return nil, nil
			}
			v, err := c.boundary(ctx, s.users, minter, project)
			if errors.Is(err, auth.ErrNotFound) {
				return nil, nil // stale minter linkage (deleted user): nothing to bound
			}
			return v, err
		}
		return nil, nil
	}
}

// keyMinterEntry memoizes one key id's minter resolution (the mapping is
// row-immutable; the TTL only bounds memory).
type keyMinterEntry struct {
	minter string
	at     time.Time
}

// keyMinterCache is the resolver-local memo of key id → minter user id.
type keyMinterCache struct {
	mu      sync.Mutex
	entries map[string]keyMinterEntry
}

// keyMinter resolves the user id a PAT was minted by ("" = no user
// minter: an admin/operator-issued key - identity-free by design - or a
// key that no longer resolves). ONLY definitive resolutions are
// memoized; a store error is returned UNcached so a transient failure
// never pins a 15s no-boundary window (fix round - fail closed).
func (s *Server) keyMinter(ctx context.Context, cache *keyMinterCache, keyID string) (string, error) {
	if s.keys == nil {
		return "", nil // no key plane wired (none mode): no KindKey principals exist
	}
	cache.mu.Lock()
	if e, ok := cache.entries[keyID]; ok && time.Since(e.at) < standingTTL {
		cache.mu.Unlock()
		return e.minter, nil
	}
	cache.mu.Unlock()
	rec, err := s.keys.Get(ctx, "", keyID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, auth.ErrNotFound) {
			// A key that no longer resolves names no minter - cacheable.
			cache.mu.Lock()
			cache.entries[keyID] = keyMinterEntry{minter: "", at: time.Now()}
			cache.mu.Unlock()
			return "", nil
		}
		return "", err // transient/store failure - NOT cached, fail closed
	}
	minter := strings.TrimPrefix(rec.CreatedBy, "user:")
	if minter == rec.CreatedBy {
		minter = "" // "admin" / "key:…" creators have no user identity
	}
	cache.mu.Lock()
	cache.entries[keyID] = keyMinterEntry{minter: minter, at: time.Now()}
	cache.mu.Unlock()
	return minter, nil
}

// boundary resolves one user's composed boundary in one project (nil =
// unrestricted: no role there, a bypassing role, or no stored
// predicates). The composed *Visibility is memoized in the cache entry -
// a stored predicate is parsed ONCE per TTL window, not once per read
// (the parse is the expensive half of resolution and reads hit this on
// every list). Parse failures are never memoized: every read refuses.
func (c *standingCache) boundary(ctx context.Context, users *auth.UserStore, userID, project string) (*query.Visibility, error) {
	e, err := c.get(ctx, users, userID)
	if err != nil {
		return nil, err
	}
	if e.ea == nil {
		return nil, nil
	}
	pa := e.ea.Projects[project]
	if pa == nil || pa.BypassesStandingFilters || len(pa.StandingFilters) == 0 {
		return nil, nil
	}
	c.mu.Lock()
	if v, ok := e.vis[project]; ok {
		c.mu.Unlock()
		return v, nil
	}
	c.mu.Unlock()
	preds := make([]query.StandingPredicate, 0, len(pa.StandingFilters))
	for _, sf := range pa.StandingFilters {
		preds = append(preds, query.StandingPredicate{Source: sf.Source, Predicate: sf.Predicate})
	}
	v, verr := query.NewVisibility(preds)
	if verr != nil {
		return nil, verr
	}
	c.mu.Lock()
	if e.vis == nil {
		e.vis = map[string]*query.Visibility{}
	}
	e.vis[project] = v
	c.mu.Unlock()
	return v, nil
}

// get resolves (and memoizes) a user's effective access. The entry
// pointer is stable for the TTL window; a fresh fetch REPLACES the
// entry (and its per-project visibility memo) so tightened or revoked
// boundaries take effect within the window.
func (c *standingCache) get(ctx context.Context, users *auth.UserStore, userID string) (*standingEntry, error) {
	c.mu.Lock()
	if e, ok := c.entries[userID]; ok && time.Since(e.at) < standingTTL {
		c.mu.Unlock()
		return e, nil
	}
	c.mu.Unlock()
	ea, err := users.EffectiveAccess(ctx, userID)
	if err != nil {
		return nil, err
	}
	e := &standingEntry{ea: ea, at: time.Now(), vis: map[string]*query.Visibility{}}
	c.mu.Lock()
	c.entries[userID] = e
	c.mu.Unlock()
	return e, nil
}

// filterViewer resolves the saved-filter caller (slice 4) for one
// project: the audit actor, the viewer's groups (group-scope read
// visibility), maintainer+ (project-settings:write - shared saves and
// edits) and the global-admin management view. nil = none-mode
// single admin (unrestricted).
func (s *Server) filterViewer(ctx context.Context, r *http.Request, project string) *query.FilterViewer {
	p := auth.PrincipalFromContext(ctx)
	if p == nil {
		return nil
	}
	fv := &query.FilterViewer{Actor: p.Actor(), Admin: p.InstanceAdmin}
	if !p.InstanceAdmin {
		fv.SharedWrite = p.GrantsIn(project, auth.Scope{Resource: "project-settings", Action: "write"})
	}
	if p.Kind == auth.KindUser {
		if gs, err := s.users.ListUserGroups(ctx, p.ID); err == nil {
			for _, g := range gs {
				fv.Groups = append(fv.Groups, g.ID)
			}
		}
	}
	return fv
}

// visibilityActive reports whether a standing-filter boundary applies to
// this request in this project - the envelope hint (honest counts come
// for free: totals are computed post-AND).
func (s *Server) visibilityActive(ctx context.Context, project string) bool {
	if s.q == nil {
		return false
	}
	active, aerr := s.q.VisibilityActive(ctx, auth.OrgFromContext(ctx), project)
	return aerr == nil && active
}

// runInBoundary reports whether one run satisfies a composed boundary -
// the notify delivery gate's check (no request principal in scope there,
// so query.Service's principal-aware helpers don't apply). nil boundary =
// visible.
func runInBoundary(ctx context.Context, d *db.DB, v *query.Visibility, project, run string) (bool, error) {
	if !v.Active() {
		return true, nil
	}
	frag, args, err := v.RunWhere()
	if err != nil {
		return false, err
	}
	q := "SELECT 1 FROM testruns l WHERE l.id = ? AND l.project_id = ? AND l.hidden = 0"
	args = append([]any{run, project}, args...)
	if frag != "" {
		q += " AND (" + frag + ")"
	}
	var one int
	err = d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// notifyVisEntry is one cached audience×project×run resolution.
type notifyVisEntry struct {
	ok bool
	at time.Time
}

// notifyVisCacheCap bounds the gate's memo (a full pass worth of keys;
// cleared wholesale on overflow - resolutions are cheap to recompute).
const notifyVisCacheCap = 8192

// notifyVisibility builds the notify router's audience-boundary gate
// (add-user-management slice 3): before any send, the subscription's
// audience must see the event - run-scoped events resolve the run
// against the audience's composed boundary, run-less project events
// (defect.*, case.comment.*, schedule.failed) resolve PROJECT access.
//
//   - user:<id>: a real user's composed boundary applies (no role in the
//     project = invisible - the run is not theirs to know; bypass roles
//     and global admins see everything). An audience that names no real
//     user is resolved as a MACHINE principal's display key (run-4 fix):
//     "user:admin"/"user:anonymous" are the unrestricted principals'
//     own audiences, any other id resolves against the api_keys store -
//     the KEY's project set is the boundary, and an id that resolves to
//     nothing fails CLOSED (the old fail-open let a scoped viewer key
//     subscribe itself to foreign projects' events).
//   - group:<name-or-id>: the broadcast delivers when ANY member's
//     boundary includes the event - someone in the group could see it.
//   - project:<id>: an admin-configured broadcast; the admin owns its
//     reach. Visible.
//
// Resolutions memoize per (audience, project, run) for the standing TTL
// - one lookup per delivery pass in the common case. Errors fail closed
// (the router skips + audits visibility-unavailable).
func (s *Server) notifyVisibility() notify.VisibilityFunc {
	c := struct {
		mu      sync.Mutex
		entries map[string]notifyVisEntry
	}{entries: map[string]notifyVisEntry{}}
	standing := &standingCache{entries: map[string]*standingEntry{}}
	return func(ctx context.Context, audience, project, testRun, org string) (bool, error) {
		kind, rest, _ := strings.Cut(audience, ":")
		if kind != "user" && kind != "group" {
			return true, nil // project broadcasts (and anything else the admin typed)
		}
		// ORG-SCOPED events (openspec add-js-detector-runtime task 9, Zone E):
		// a project-less, run-less event (detector.generation.activated)
		// is the org's GOVERNANCE business — its default audience is the
		// org's admins. The question is membership, not content reach; the
		// resolution memoizes per (audience, org) like every other leg.
		if project == "" && testRun == "" {
			key := audience + "\x00org\x00" + org
			c.mu.Lock()
			if e, ok := c.entries[key]; ok && time.Since(e.at) < standingTTL {
				c.mu.Unlock()
				return e.ok, nil
			}
			c.mu.Unlock()
			ok, err := s.orgGovernanceVisible(ctx, standing, kind, rest, org)
			if err != nil {
				return false, err
			}
			c.mu.Lock()
			if len(c.entries) >= notifyVisCacheCap {
				c.entries = map[string]notifyVisEntry{}
			}
			c.entries[key] = notifyVisEntry{ok: ok, at: time.Now()}
			c.mu.Unlock()
			return ok, nil
		}
		key := audience + "\x00" + project + "\x00" + testRun
		c.mu.Lock()
		if e, ok := c.entries[key]; ok && time.Since(e.at) < standingTTL {
			c.mu.Unlock()
			return e.ok, nil
		}
		c.mu.Unlock()
		ok, err := s.audienceVisible(ctx, standing, kind, rest, project, testRun)
		if err != nil {
			return false, err
		}
		c.mu.Lock()
		if len(c.entries) >= notifyVisCacheCap {
			c.entries = map[string]notifyVisEntry{}
		}
		c.entries[key] = notifyVisEntry{ok: ok, at: time.Now()}
		c.mu.Unlock()
		return ok, nil
	}
}

// orgGovernanceVisible resolves one audience's view of one ORG-SCOPED
// event (project "", run "" — detector.generation.activated): the
// event's default audience is the org's admins, so an active owner/admin
// member of the event's org sees it, the instance plane sees it, and a
// content role (maintainer/developer/viewer) or another org's member
// does not — the content-blind ruling inverted for governance: content
// reach never unlocks the org's governance events, governance does. A
// group sees it when ANY member does. The operator principals' own
// display keys (user:admin, user:anonymous) see it; an API key's display
// key never does (a key is a content credential, not a governance
// audience). An unstamped event (org "") has no audience — fail closed.
func (s *Server) orgGovernanceVisible(ctx context.Context, standing *standingCache, kind, rest, org string) (bool, error) {
	if org == "" {
		return false, nil
	}
	member := func(userID string) (bool, error) {
		e, err := standing.get(ctx, s.users, userID)
		if errors.Is(err, auth.ErrNotFound) {
			// A machine principal's display key: only the operator shapes.
			return userID == "admin" || userID == "anonymous", nil
		}
		if err != nil {
			return false, err
		}
		if e.ea == nil || e.ea.InstanceAdmin {
			return true, nil
		}
		if e.ea.User == nil || e.ea.User.OrgID != org {
			return false, nil
		}
		return e.ea.OrgRole == auth.OrgOwner || e.ea.OrgRole == auth.OrgAdmin, nil
	}
	if kind == "user" {
		return member(rest)
	}
	groups, err := s.users.ListGroups(ctx, org)
	if err != nil {
		return false, err
	}
	gid := ""
	for _, g := range groups {
		if g.Name == rest || g.ID == rest {
			gid = g.ID
			break
		}
	}
	if gid == "" {
		return false, nil // an unknown group has no member to admit (unlike project broadcasts, governance never free-texts)
	}
	members, err := s.users.ListMembers(ctx, gid)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			return false, nil // the group vanished between list and members
		}
		return false, err
	}
	for _, m := range members {
		ok, err := member(m.ID)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

// audienceVisible resolves one audience's view of one event (uncached).
// testRun "" asks the PROJECT-scope question (run-less event); a non-empty
// testRun asks the run question against the audience's composed boundary.
func (s *Server) audienceVisible(ctx context.Context, standing *standingCache, kind, rest, project, testRun string) (bool, error) {
	if kind == "user" {
		e, err := standing.get(ctx, s.users, rest)
		if errors.Is(err, auth.ErrNotFound) {
			// Not a real user: a MACHINE principal's display key (run-4 fix) -
			// resolve the key's own boundary instead of failing open.
			return s.machineAudienceVisible(ctx, rest, project)
		}
		if err != nil {
			return false, err
		}
		if e.ea == nil || e.ea.InstanceAdmin {
			return true, nil
		}
		pa := e.ea.Projects[project]
		if pa == nil {
			// add-rbac-model: the org viewer floor REACHES every org
			// project — reach is not a boundary bypass. With no
			// assignment in this project there are also no standing
			// filters of the member's own there: the floor sees all of
			// it. (The pre-RBAC refusal was the project restriction the
			// floor lifted.)
			return e.ea.OrgSeesAll, nil
		}
		if pa.BypassesStandingFilters || len(pa.StandingFilters) == 0 {
			return true, nil
		}
		if testRun == "" {
			// Run-less project event: standing filters narrow RUN visibility
			// - project access alone decides (no run to tie).
			return true, nil
		}
		v, verr := standing.boundary(ctx, s.users, rest, project)
		if verr != nil {
			return false, verr
		}
		return runInBoundary(ctx, s.db, v, project, testRun)
	}
	// group broadcast: deliver when ANY member can see the run (an
	// unknown group name is admin free text - visible, like project
	// broadcasts; an empty group has no one to protect).
	groups, err := s.users.ListGroups(ctx, auth.OrgFromContext(ctx))
	if err != nil {
		return false, err
	}
	gid := ""
	for _, g := range groups {
		if g.Name == rest || g.ID == rest {
			gid = g.ID
			break
		}
	}
	if gid == "" {
		return true, nil
	}
	members, err := s.users.ListMembers(ctx, gid)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			return true, nil // the group vanished between list and members
		}
		return false, err
	}
	anyErr := false
	for _, m := range members {
		e, err := standing.get(ctx, s.users, m.ID)
		if err != nil && !errors.Is(err, auth.ErrNotFound) {
			anyErr = true
			continue
		}
		if err == nil && e.ea != nil {
			if e.ea.InstanceAdmin {
				return true, nil
			}
			if pa := e.ea.Projects[project]; pa == nil {
				// add-rbac-model: the org viewer floor reaches the
				// project with no filters of the member's own (see
				// audienceVisible) — a yes, never a bypass of composed
				// boundaries elsewhere.
				if e.ea.OrgSeesAll {
					return true, nil
				}
				continue // this member cannot see the project - not a yes
			} else if pa.BypassesStandingFilters || len(pa.StandingFilters) == 0 {
				return true, nil
			} else if testRun == "" {
				// Run-less project event: any member with project access is a
				// yes (standing filters narrow RUN visibility - no run to tie).
				return true, nil
			} else if v, verr := standing.boundary(ctx, s.users, m.ID, project); verr != nil {
				anyErr = true
			} else if ok, rerr := runInBoundary(ctx, s.db, v, project, testRun); rerr != nil {
				anyErr = true
			} else if ok {
				return true, nil
			}
		}
	}
	if anyErr {
		return false, errors.New("audience boundary resolution failed for at least one member")
	}
	return false, nil // every bounded member is outside the boundary
}

// machineAudienceVisible resolves a "user:" audience that names no real
// user (run-4 HIGH notify fix): the self plane pins a machine principal's
// audience to "user:<key-id>", so the id is resolved against the api_keys
// store and the KEY's own project set is the boundary - a key may only
// receive events from projects it can read (an empty project set is an
// admin-issued global key: unrestricted). "admin"/"anonymous" are the
// unrestricted principals' own display keys. Anything else - an unknown,
// free-text or vanished id - fails CLOSED: an audience that resolves to
// nothing has no boundary to grant.
func (s *Server) machineAudienceVisible(ctx context.Context, id, project string) (bool, error) {
	switch id {
	case "admin", "anonymous":
		return true, nil // the admin token / anonymous-read display keys: unrestricted by construction
	}
	if s.keys == nil {
		return false, nil // no key plane wired (none mode): nothing to resolve - fail closed
	}
	rec, err := s.keys.Get(ctx, "", id)
	if err != nil {
		// Unknown id (or store error): no boundary to grant - fail closed.
		// Deliberately not an error return: an audience that names nothing
		// is a skip-with-audit at most, never a cursor hold.
		return false, nil
	}
	if len(rec.Projects) == 0 {
		return true, nil // admin-issued global key
	}
	for _, p := range rec.Projects {
		if p == project {
			return true, nil
		}
	}
	return false, nil // the event's project is outside the key's reach
}
