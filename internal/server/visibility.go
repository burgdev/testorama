// Standing-filter visibility wiring (openspec add-user-management
// slice 3): resolves a request's row-visibility boundary from the
// principal + the user-management store and hands it to the query and
// triage services' WHERE seams (query.Service.Standing /
// triage.Service.Standing — both set once at route registration).
//
// Resolution rules (design D5):
//   - only KindUser principals carry standing filters — keys, the admin
//     token, PATs and none-mode are identity-free by design (service
//     principals have no group/user identity to bound);
//   - the global-admin flag bypasses everywhere;
//   - a project's boundary bypasses when ANY effective role there holds
//     project-settings write (maintainer/admin) — managers must see what
//     they configure;
//   - otherwise the stored predicates compose: (OR of the group
//     predicates) AND (the user's own predicate).
//
// Effective access resolves cache-first (15s TTL — the same window the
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
	vis map[string]*query.Visibility // composed boundary per project — parsed once per TTL window
}

// standingCache memoizes per-user effective access for the visibility
// resolution (reads hit it on every list — the map keeps the boundary
// off the request hot path).
type standingCache struct {
	mu      sync.Mutex
	entries map[string]*standingEntry
}

// sharedStanding returns the server-wide standing cache (lazily built:
// hand-built bare structs — routes() never ran — stay allocation-free).
// ONE cache backs every consumer of per-user boundaries: the query and
// triage standing resolvers AND the virtual resolver's per-member
// boundary reads — one entry per user per TTL window no matter which
// seam asks.
func (s *Server) sharedStanding() *standingCache {
	if s.standing == nil {
		s.standing = &standingCache{entries: map[string]*standingEntry{}}
	}
	return s.standing
}

// standingResolver builds the per-request boundary resolver handed to
// the query and triage services. It reads the SHARED server-wide cache
// (sharedStanding) — the virtual resolver rides the same entries.
func (s *Server) standingResolver() query.StandingResolver {
	c := s.sharedStanding()
	return func(ctx context.Context, project string) (*query.Visibility, error) {
		p := auth.PrincipalFromContext(ctx)
		if p == nil || p.Kind != auth.KindUser || p.GlobalAdmin {
			return nil, nil
		}
		return c.boundary(ctx, s.users, p.ID, project)
	}
}

// boundary resolves one user's composed boundary in one project (nil =
// unrestricted: no role there, a bypassing role, or no stored
// predicates). The composed *Visibility is memoized in the cache entry —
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
// visibility), maintainer+ (project-settings:write — shared saves and
// edits) and the global-admin management view. nil = none-mode
// single admin (unrestricted).
func (s *Server) filterViewer(ctx context.Context, r *http.Request, project string) *query.FilterViewer {
	p := auth.PrincipalFromContext(ctx)
	if p == nil {
		return nil
	}
	fv := &query.FilterViewer{Actor: p.Actor(), Admin: p.GlobalAdmin}
	if !p.GlobalAdmin {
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
// this request in this project — the envelope hint (honest counts come
// for free: totals are computed post-AND).
func (s *Server) visibilityActive(ctx context.Context, project string) bool {
	if s.q == nil {
		return false
	}
	active, aerr := s.q.VisibilityActive(ctx, project)
	return aerr == nil && active
}

// runInBoundary reports whether one run satisfies a composed boundary —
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
// cleared wholesale on overflow — resolutions are cheap to recompute).
const notifyVisCacheCap = 8192

// notifyVisibility builds the notify router's audience-boundary gate
// (add-user-management slice 3): before any send, the subscription's
// audience must see the event's run.
//
//   - user:<id>: a real user's composed boundary applies (no role in the
//     project = invisible — the run is not theirs to know; bypass roles
//     and global admins see everything). An audience that names no real
//     user ("user:admin", "user:anonymous" — the me-plane's display keys
//     for machine principals) is visible: keys carry no boundary by
//     design (D5).
//   - group:<name-or-id>: the broadcast delivers when ANY member's
//     boundary includes the run — someone in the group could see it.
//   - project:<id>: an admin-configured broadcast; the admin owns its
//     reach. Visible.
//
// Resolutions memoize per (audience, project, run) for the standing TTL
// — one lookup per delivery pass in the common case. Errors fail closed
// (the router skips + audits visibility-unavailable).
func (s *Server) notifyVisibility() notify.VisibilityFunc {
	c := struct {
		mu      sync.Mutex
		entries map[string]notifyVisEntry
	}{entries: map[string]notifyVisEntry{}}
	standing := &standingCache{entries: map[string]*standingEntry{}}
	return func(ctx context.Context, audience, project, testRun string) (bool, error) {
		kind, rest, _ := strings.Cut(audience, ":")
		if kind != "user" && kind != "group" {
			return true, nil // project broadcasts (and anything else the admin typed)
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

// audienceVisible resolves one audience's view of one run (uncached).
func (s *Server) audienceVisible(ctx context.Context, standing *standingCache, kind, rest, project, testRun string) (bool, error) {
	if kind == "user" {
		e, err := standing.get(ctx, s.users, rest)
		if errors.Is(err, auth.ErrNotFound) {
			return true, nil // not a real user: a machine principal's display key — no boundary to apply
		}
		if err != nil {
			return false, err
		}
		if e.ea == nil || e.ea.GlobalAdmin {
			return true, nil
		}
		pa := e.ea.Projects[project]
		if pa == nil {
			return false, nil // no role in the project: the run is not this audience's to see
		}
		if pa.BypassesStandingFilters || len(pa.StandingFilters) == 0 {
			return true, nil
		}
		v, verr := standing.boundary(ctx, s.users, rest, project)
		if verr != nil {
			return false, verr
		}
		return runInBoundary(ctx, s.db, v, project, testRun)
	}
	// group broadcast: deliver when ANY member can see the run (an
	// unknown group name is admin free text — visible, like project
	// broadcasts; an empty group has no one to protect).
	groups, err := s.users.ListGroups(ctx)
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
			if e.ea.GlobalAdmin {
				return true, nil
			}
			if pa := e.ea.Projects[project]; pa == nil {
				continue // this member cannot see the project — not a yes
			} else if pa.BypassesStandingFilters || len(pa.StandingFilters) == 0 {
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
