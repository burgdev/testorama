// Virtual-project wiring (openspec add-virtual-projects): the store +
// the three resolvers handed to the auth middleware (raw member list),
// the query plane (per-principal EFFECTIVE scope with per-member
// standing boundaries) and the SSE fan — one TTL cache (the standing
// cache precedent: mutations invalidate in-process, cross-node within
// the window; admin-rare events by the same reasoning).
package server

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/query"
)

// virtualTTL mirrors the standing-cache window.
const virtualTTL = 15 * time.Second

type virtualEntry struct {
	vp     *query.VirtualProject
	miss   bool // a resolved miss (not virtual) — cached like a hit
	at     time.Time
	member map[string]bool // raw member set (nil on miss)
}

// virtualCache memoizes stored virtual projects (read fan-out: the
// middleware, the query seam and the SSE handler all resolve per
// request). Mutations through this server invalidate in-process.
type virtualCache struct {
	mu      sync.Mutex
	entries map[string]*virtualEntry
}

func (c *virtualCache) get(ctx context.Context, s *Server, org, id string) (*query.VirtualProject, bool, error) {
	c.mu.Lock()
	if e, ok := c.entries[id]; ok && time.Since(e.at) < virtualTTL {
		c.mu.Unlock()
		if e.miss {
			return nil, false, nil
		}
		return e.vp, true, nil
	}
	c.mu.Unlock()
	vp, err := s.vstore.Get(ctx, org, id)
	if err != nil {
		var ae *ingest.APIError
		if errors.As(err, &ae) && ae.Status == 404 {
			c.put(&virtualEntry{miss: true, at: time.Now()}, id)
			return nil, false, nil
		}
		return nil, false, err
	}
	e := &virtualEntry{vp: vp, at: time.Now(), member: map[string]bool{}}
	for _, m := range vp.Members {
		e.member[m] = true
	}
	c.put(e, id)
	return vp, true, nil
}

func (c *virtualCache) put(e *virtualEntry, id string) {
	c.mu.Lock()
	c.entries[id] = e
	c.mu.Unlock()
}

func (c *virtualCache) invalidate(id string) {
	c.mu.Lock()
	delete(c.entries, id)
	c.mu.Unlock()
}

// virtualProject loads one virtual project through the cache.
func (s *Server) virtualProject(ctx context.Context, org, id string) (*query.VirtualProject, error) {
	if s.vstore == nil || s.vcache == nil {
		return nil, nil // unwired (hand-built test servers)
	}
	vp, _, err := s.vcache.get(ctx, s, org, id)
	return vp, err
}

// invalidateVirtual drops cache entries after a mutation (this node
// sees its own writes immediately; peers within the TTL).
func (s *Server) invalidateVirtual(id string) { s.vcache.invalidate(id) }

// resolveVirtualMembers is the auth middleware hook: the RAW member
// list for the access check (≥1 member), the read-only surface table
// and events admission. Virtual projects are projects rows
// (kind='virtual', add-orgs-tenancy rule 6) — the old vp_ prefix test
// retired; the kind lookup rides the TTL cache (real projects are
// memoized misses, so the hot path stays one cache read). A store
// error PROPAGATES (add-audit-fixes-3 finding 6): the middleware fails
// closed with the uniform 503 instead of degrading the id to
// real-project treatment — the write lanes would otherwise pass the
// read-only virtual surface while the resolver is erroring.
func (s *Server) resolveVirtualMembers(ctx context.Context, id string) ([]string, bool, error) {
	if s.vstore == nil {
		return nil, false, nil
	}
	vp, err := s.virtualProject(ctx, auth.OrgFromContext(ctx), id)
	if err != nil {
		return nil, false, err
	}
	if vp == nil {
		return nil, false, nil
	}
	return vp.Members, true, nil
}

// memberAllowed: the principal's reach covers this member (nil
// principal = an unauthenticated hand-built context — the middleware
// gates real requests).
func memberAllowed(p *auth.Principal, member string) bool {
	if p == nil {
		return true
	}
	return p.AllowedProject(member)
}

// virtualScopeFor is the query-plane resolver: the per-principal
// EFFECTIVE member set — members without access are EXCLUDED (never
// silently unrestricted), accessible members carry their own standing
// boundary (nil = unrestricted inside the member). This is the
// composition law's source data: the viewer sees exactly the union of
// what they may see in each member, narrowed by the virtual predicate.
func (s *Server) virtualScopeFor(standing *standingCache) query.VirtualResolver {
	return func(ctx context.Context, org, project string) (*query.VirtualScope, error) {
		vp, err := s.virtualProject(ctx, org, project)
		if err != nil {
			return nil, err
		}
		if vp == nil {
			return nil, nil
		}
		p := auth.PrincipalFromContext(ctx)
		scope := &query.VirtualScope{ID: vp.ID, Name: vp.Name, Predicate: vp.Predicate}
		for _, m := range vp.Members {
			if !memberAllowed(p, m) {
				continue // excluded: no access, nothing of this member is theirs
			}
			vm := query.VirtualMember{Project: m}
			if p != nil && p.Kind == auth.KindUser && !p.InstanceAdmin {
				vis, verr := standing.boundary(ctx, s.users, p.ID, m)
				if verr != nil {
					return nil, verr
				}
				vm.Vis = vis
			}
			scope.Members = append(scope.Members, vm)
		}
		return scope, nil
	}
}

// expandVirtualTopics fans project.<vp> SSE topics over the principal's
// effective member topics (deduped) — subscribe-time expansion, so the
// manager, the replay filter and the per-project frame gate all see the
// member topics and gate frames exactly as they do today. A virtual
// project whose member set evaporated (every member project deleted)
// must NOT widen to match-all (empty topics = all): it subscribes to an
// unmatchable sentinel instead.
func (s *Server) expandVirtualTopics(ctx context.Context, topics []string) []string {
	out := make([]string, 0, len(topics))
	seen := map[string]bool{}
	add := func(t string) {
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	fanned := false
	p := auth.PrincipalFromContext(ctx)
	for _, t := range topics {
		id, ok := strings.CutPrefix(t, "project.")
		if !ok {
			add(t)
			continue
		}
		vp, verr := s.virtualProject(ctx, auth.OrgFromContext(ctx), id)
		if verr != nil || vp == nil {
			add(t) // a real project (or a store error): the topic is literal
			continue
		}
		fanned = true
		for _, m := range vp.Members {
			if memberAllowed(p, m) {
				add("project." + m)
			}
		}
	}
	if fanned && len(out) == 0 {
		add("project.\x00virtual-project-empty") // matches no real frame id
	}
	return out
}

// virtualProjectItems renders the projects-list entries for the virtual
// projects this principal can reach (≥1 member). members is the
// EFFECTIVE count — the full membership is not leaked to non-admins.
// The space binding rides the defs row (add-space-scope): non-admin
// viewers read it here instead of deriving it from member ids they
// cannot see ("" = ungrouped or grandfathered mixed — same honesty as
// the admin view).
func (s *Server) virtualProjectItems(ctx context.Context, q string) ([]query.ProjectItem, error) {
	if s.vstore == nil {
		return nil, nil // unwired (hand-built test servers)
	}
	vps, err := s.vstore.List(ctx, auth.OrgFromContext(ctx), q)
	if err != nil {
		return nil, err
	}
	p := auth.PrincipalFromContext(ctx)
	out := []query.ProjectItem{}
	for _, vp := range vps {
		n := 0
		for _, m := range vp.Members {
			if memberAllowed(p, m) {
				n++
			}
		}
		if n == 0 {
			continue
		}
		out = append(out, query.ProjectItem{
			ID: vp.ID, Name: vp.Name, Kind: "virtual", Members: n,
			SpaceID: vp.SpaceID, SpaceName: vp.SpaceName, SpaceSlug: vp.SpaceSlug, SpaceIcon: vp.SpaceIcon,
			CreatedAt: vp.CreatedAt, Position: vp.Position,
		})
	}
	return out, nil
}

// --- the partial-visibility audit -------------------------------------------------
//
// The exclamation-marker data (design D4): effective member coverage
// per user and per group — group roles + direct assignments resolved
// per member project, the global-admin flag seeing all — plus the
// inverted per-member gap lists.

// VirtualUserCoverage is one user's view of one virtual project.
type VirtualUserCoverage struct {
	UserID        string   `json:"userId"`
	Login         string   `json:"login,omitempty"`
	Name          string   `json:"name,omitempty"`
	InstanceAdmin bool     `json:"instanceAdmin,omitempty"`
	Sees          []string `json:"sees"`
	Missing       []string `json:"missing,omitempty"`
	ViaGroups     []string `json:"viaGroups,omitempty"`
}

// VirtualGroupCoverage is one group's view of one virtual project.
type VirtualGroupCoverage struct {
	GroupID string   `json:"groupId"`
	Name    string   `json:"name"`
	Sees    []string `json:"sees"`
	Missing []string `json:"missing,omitempty"`
}

// VirtualMemberGap is the inverted view: who cannot see ONE member.
type VirtualMemberGap struct {
	Project     string   `json:"project"`
	BlindUsers  []string `json:"blindUsers,omitempty"`
	BlindGroups []string `json:"blindGroups,omitempty"`
}

// VirtualCoverageView is the audit response.
type VirtualCoverageView struct {
	VirtualProject virtualProjectView     `json:"virtualProject"`
	Users          []VirtualUserCoverage  `json:"users"`
	Groups         []VirtualGroupCoverage `json:"groups"`
	MemberGaps     []VirtualMemberGap     `json:"memberGaps"`
}

// virtualCoverage computes the audit (admin plane). Failures bubble as
// store errors — the handler 500s rather than serving partial coverage.
func (s *Server) virtualCoverage(ctx context.Context, vp *query.VirtualProject) (*VirtualCoverageView, error) {
	members := vp.Members
	inSet := func(m string) bool {
		for _, x := range members {
			if x == m {
				return true
			}
		}
		return false
	}
	out := &VirtualCoverageView{VirtualProject: virtualProjectViewOf(vp),
		Users: []VirtualUserCoverage{}, Groups: []VirtualGroupCoverage{}, MemberGaps: []VirtualMemberGap{}}
	gaps := map[string]*VirtualMemberGap{}
	for _, m := range members {
		gaps[m] = &VirtualMemberGap{Project: m}
	}

	users, err := s.users.ListUsers(ctx, auth.OrgFromContext(ctx))
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		uc := VirtualUserCoverage{UserID: u.ID, Login: u.Login, Name: u.DisplayName, Sees: []string{}}
		ea, err := s.users.EffectiveAccess(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		uc.InstanceAdmin = ea.InstanceAdmin
		for _, m := range members {
			if ea.InstanceAdmin || ea.OrgSeesAll || ea.Projects[m] != nil {
				uc.Sees = append(uc.Sees, m)
			} else {
				uc.Missing = append(uc.Missing, m)
				gaps[m].BlindUsers = append(gaps[m].BlindUsers, u.Login)
			}
		}
		gs, err := s.users.ListUserGroups(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		for _, g := range gs {
			uc.ViaGroups = append(uc.ViaGroups, g.Name)
		}
		sort.Strings(uc.ViaGroups)
		out.Users = append(out.Users, uc)
	}

	groups, err := s.users.ListGroups(ctx, auth.OrgFromContext(ctx))
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		gc := VirtualGroupCoverage{GroupID: g.ID, Name: g.Name, Sees: []string{}}
		roles, err := s.users.ListGroupProjectRoles(ctx, g.ID)
		if err != nil {
			return nil, err
		}
		roleSet := map[string]bool{}
		for _, r := range roles {
			if inSet(r.ProjectID) {
				roleSet[r.ProjectID] = true
			}
		}
		for _, m := range members {
			if roleSet[m] {
				gc.Sees = append(gc.Sees, m)
			} else {
				gc.Missing = append(gc.Missing, m)
				gaps[m].BlindGroups = append(gaps[m].BlindGroups, g.Name)
			}
		}
		out.Groups = append(out.Groups, gc)
	}
	for _, m := range members {
		out.MemberGaps = append(out.MemberGaps, *gaps[m])
	}
	return out, nil
}
