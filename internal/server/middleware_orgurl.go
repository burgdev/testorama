// Org URL grammar (openspec add-orgs-tenancy slice 4, task 4.3 — the
// design's "URLs & org resolution" ruling): how a request NAMES its org.
// This file consumes slice 3's storage laws (GetOrgBySlug's current-owner
// map, org_host_redirects' 301 seam) and wires them into the request
// chain. Resolution order, design law: HOST → PATH → single-org stamp.
//
//   - SUBDOMAIN (canonical for SaaS): a Host of exactly {label}.{suffix}
//     resolves the label as an org slug — current slug first, else the
//     org_host_redirects 301 seam. A STALE host forwards to the current
//     owner's canonical host: the target derives from the LIVE org row,
//     never the redirect table's new_slug, so no stale row can ever
//     forward ACROSS orgs — the storage law slice 3's fix review pinned,
//     honored end-to-end here. A miss is a terminal 404: an unknown host
//     NEVER falls through to the default org (that would serve one
//     tenant's data under another tenant's host). Reserved infra labels
//     (www, api, mcp, …), the bare suffix and deeper hosts are PLATFORM
//     surfaces and pass through untouched.
//   - PATH ({prefix}/{org-slug}/…, canonical prefix /o): the prefix
//     resolves the org and strips BEFORE the auth middleware sees the
//     path (it gates on /api/v1 and /files prefixes — the strip must
//     precede it); routes stay org-free internally. Stale slugs forward
//     to /{prefix}/{current}/… the same law — the Location is built from
//     the request's ESCAPED remainder, so %XX path bytes survive the 301
//     unchanged; a miss 404s.
//   - SINGLE-ORG (self-host): both knobs off — the middleware is a no-op
//     and slice 2's stamp discipline is the whole resolution.
//
// The modes are INSTANCE-level and boot-time (the config seam:
// TESTORAMA_ORG_HOST_SUFFIX / TESTORAMA_ORG_PATH_PREFIX) — routing is an
// infrastructure property (DNS/TLS/cookie scope), never per-org.
//
// PROJECT/SPACE URL GRAMMAR (tasks 4.1/4.2 — orgURL resolves the org
// first, then the shell-lane project paths resolve against it):
//
//		/projects/{seg}…              the FLAT shape
//		/spaces/{space}/projects/{seg}…  the SPACED shape
//
//	  - The segment accepts id OR slug interchangeably (the id resolves
//	    first, then the slug IN SCOPE — the space the URL names, or the
//	    ungrouped namespace under the reserved /spaces/general/).
//	  - The URL SHAPE is org-level uniformity: an org with no spaces
//	    answers the flat shape, an org using spaces answers the spaced
//	    one (NULL space = the "general" segment). A URL never flips
//	    shape because a duplicate slug appeared elsewhere; the one-time
//	    adoption flip (first space) 301s every flat URL to its spaced
//	    canonical once, deliberately.
//	  - Deep links are id-stable: the segment is decorative below the
//	    landing (…/testruns/{run_id} resolves by the run id live), so an
//	    UNRESOLVABLE segment with a deeper path serves the shell — only
//	    the bare landing answers the honest 404.
//	  - Stale slugs heal: a segment the current owners do not answer but
//	    slug_history does 301s to the project's ID url (immutable
//	    forever); a wrong space segment heals to the live canonical the
//	    same way. The 301 Location preserves the request's %XX path
//	    bytes (the slice-4 fold law) and query.
//	  - An ambiguous flat landing in a spaces org (the same slug in two
//	    spaces — legal, unique-per-space) serves the shell: the client
//	    picker decides, never a redirect guess.
//
// CREDENTIAL cross-check (orgCheck, mounted INSIDE the auth middleware
// so it sees the middleware's org stamp): the URL names the tenant, the
// credential decides the data — on an org-addressed request a
// foreign-org principal gets the byte-identical 404 of an unknown org
// host (B6, "a PAT never works across orgs", made structural at the URL
// layer; the auth middleware's own project-route cross-check stays
// untouched — internal/auth is not this lane's). The instance scope (the
// operator principals) passes every host by design. For paths the auth
// middleware does not stamp (the SPA lane, public routes), the resolved
// URL org IS the request's stamp — the org-host browsing surface.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/orgs"
)

// orgRouting is the instance's parsed org URL grammar. Zero value (both
// seams off) is the single-org no-op — today's behavior, unchanged.
type orgRouting struct {
	// suffix: a Host of exactly {label}.{suffix} is org-addressed;
	// "" = subdomain mode off.
	suffix string
	// prefix: a path of {prefix}/{slug}/… is org-addressed (canonical
	// /o); "" = path mode off.
	prefix string
	on     bool
}

// newOrgRouting normalizes the config knobs (defensive for hand-built
// Configs that bypass FromEnv's validation): the suffix lowercases and
// sheds stray dots; backslash prefixes are refused back to off, and extra
// leading or trailing slashes collapse to a single leading slash. A bare
// "/" prefix would address EVERY first path segment as an org — degenerate,
// refused back to off (fix-codeql-first-sweep R6).
func newOrgRouting(suffix, prefix string) orgRouting {
	rt := orgRouting{
		suffix: strings.ToLower(strings.Trim(strings.TrimSpace(suffix), ".")),
		prefix: strings.TrimSpace(prefix),
	}
	if rt.prefix != "" {
		if strings.Contains(rt.prefix, "\\") {
			rt.prefix = ""
		} else {
			trimmed := strings.Trim(rt.prefix, "/")
			if trimmed == "" {
				rt.prefix = ""
			} else {
				rt.prefix = "/" + trimmed
			}
		}
	}
	rt.on = rt.suffix != "" || rt.prefix != ""
	return rt
}

// hostLabel reports the org label when the request Host is
// org-addressed: exactly one label under the configured suffix, port
// stripped, DNS case folded, the FQDN trailing dot shed (RFC 3986 dot
// labeling: acme.{suffix}. names the SAME host as acme.{suffix} — a
// trailing dot must never demote an org host to a platform pass-through,
// nor shield a ghost host from its 404), and NOT a reserved platform
// label (www, api, … — those belong to the instance; an org can never
// own one, so the two label sets cannot drift).
func (rt orgRouting) hostLabel(hostport string) (string, bool) {
	if rt.suffix == "" {
		return "", false
	}
	host := strings.ToLower(strings.TrimSpace(hostport))
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.TrimSuffix(host, ".")
	if !strings.HasSuffix(host, "."+rt.suffix) {
		return "", false
	}
	label := strings.TrimSuffix(host, "."+rt.suffix)
	if label == "" || strings.Contains(label, ".") {
		return "", false // the bare suffix, or deeper than one label: platform
	}
	if orgs.IsReservedSlug(label) {
		return "", false
	}
	return label, true
}

// pathLabel splits an org-addressed path into its slug and the decoded
// remainder ("/o/acme/projects/x" → "acme", "/projects/x"; "/o/acme" →
// "acme", "/"). The label carries no grammar precheck: resolution
// decides — an exact-match miss is the same honest 404 as the host
// seam's (org slugs are lowercase DNS labels; junk never matches a live
// row).
func (rt orgRouting) pathLabel(p string) (label, rest string, ok bool) {
	label, rest, _, ok = rt.pathLabelEsc(p, p)
	return label, rest, ok
}

// pathLabelEsc is pathLabel carrying the remainder in BOTH grammars:
// the decoded rest the router consumes, and the ESCAPED rest (split the
// same way over the URL's EscapedPath()) that the path seam's 301
// Location must be built from — a Location assembled from the decoded
// rest re-encodes %XX bytes into their decoded meaning (/o/old/a%3Fb
// would land on /o/new/a?b: a query separator born from a path byte).
// The escaped split is trusted only when the label arrived unescaped
// (escLabel == label): resolvable slugs are plain [a-z0-9-], so that is
// every real request; a percent-encoded label that decodes onto a live
// slug is a degenerate probe and keeps the decoded rest — the same
// semantics the router itself applies to the decoded path.
func (rt orgRouting) pathLabelEsc(p, esc string) (label, rest, escRest string, ok bool) {
	if rt.prefix == "" || (p != rt.prefix && !strings.HasPrefix(p, rt.prefix+"/")) {
		return "", "", "", false
	}
	trimmed := strings.TrimPrefix(strings.TrimPrefix(p, rt.prefix), "/")
	if trimmed == "" {
		return "", "", "", false // the bare prefix: not an org address
	}
	label, rest = trimmed, "/"
	if i := strings.Index(trimmed, "/"); i >= 0 {
		label, rest = trimmed[:i], trimmed[i:]
	}
	escRest = rest
	if et := strings.TrimPrefix(strings.TrimPrefix(esc, rt.prefix), "/"); et != "" {
		el, er := et, "/"
		if i := strings.Index(et, "/"); i >= 0 {
			el, er = et[:i], et[i:]
		}
		if el == label {
			escRest = er
		}
	}
	return label, rest, escRest, true
}

// urlOrgCtxKey carries the URL-grammar resolution alongside the auth
// stamp: orgCheck compares the two without the auth middleware ever
// learning the seam (internal/auth is not this lane's to edit).
type urlOrgCtxKey struct{}

func withURLOrg(ctx context.Context, org string) context.Context {
	return context.WithValue(ctx, urlOrgCtxKey{}, org)
}

func urlOrgFromContext(ctx context.Context) string {
	v, _ := ctx.Value(urlOrgCtxKey{}).(string)
	return v
}

// orgLabelResolution is one org label's answer.
type orgLabelResolution struct {
	OrgID string
	// Slug is the org's CURRENT slug — the canonical identity a stale
	// label redirects to.
	Slug string
	// Stale: the label is a pre-rename host/path — 301 to Slug's URL.
	Stale bool
}

// resolveOrgLabel resolves one org label (a host label or a path slug):
// the CURRENT owner first (GetOrgBySlug), else org_host_redirects. The
// redirect target is NEVER the table's new_slug: the org row is the
// ownership truth, so a stale row forwards to the current owner's LIVE
// canonical slug — across-org forwards are structurally impossible.
// ok=false: neither live nor forwarded — a genuine miss (terminal 404).
func (s *Server) resolveOrgLabel(ctx context.Context, label string) (orgLabelResolution, bool, error) {
	rec, err := s.orgs.GetOrgBySlug(ctx, label)
	switch {
	case err == nil:
		return orgLabelResolution{OrgID: rec.ID, Slug: rec.Slug}, true, nil
	case errors.Is(err, orgs.ErrOrgNotFound):
		// fall through to the redirect seam
	default:
		return orgLabelResolution{}, false, err
	}
	orgID, _, found, err := s.orgs.ResolveHostRedirect(ctx, label)
	if err != nil || !found {
		return orgLabelResolution{}, false, err
	}
	rec, err = s.orgs.GetOrg(ctx, orgID)
	switch {
	case err == nil:
		return orgLabelResolution{OrgID: rec.ID, Slug: rec.Slug, Stale: true}, true, nil
	case errors.Is(err, orgs.ErrOrgNotFound):
		// A redirect row whose org is gone is a dead label (DeleteOrg
		// clears its rows; this only catches a hand-edited table).
		return orgLabelResolution{}, false, nil
	default:
		return orgLabelResolution{}, false, err
	}
}

// spaProjectPath is a parsed shell-lane project URL: the flat
// (/projects/{seg}…) or spaced (/spaces/{space}/projects/{seg}…)
// shape, with the remainder (decoded + escaped — the escaped tail
// rides the 301 Location verbatim, the slice-4 %XX fold law).
type spaProjectPath struct {
	spaced   bool
	spaceSeg string
	seg      string
	rest     string // decoded remainder ("/testruns/x" or "")
	escRest  string // the remainder's ESCAPED bytes
}

// parseSPAProjectPath parses the decoded path p (with its escaped
// form esc) against the project URL grammar. ok=false: the path is not
// a project URL (every other plane passes through untouched). The
// escaped tail is trusted only when the parsed head segments arrived
// unescaped (esc head == decoded head): real segments are
// [a-z0-9-_] and never percent-encode, so that is every real request;
// a %-encoded head is a degenerate probe that keeps the decoded rest.
func parseSPAProjectPath(p, esc string) (spaProjectPath, bool) {
	var pp spaProjectPath
	// Two splits: the flat shape caps at the segment (index 2 = the
	// unsplit remainder), the spaced shape at the project segment
	// (index 4) — a deeper tail always stays ONE remainder string.
	flat := strings.SplitN(strings.TrimPrefix(p, "/"), "/", 3)
	sp := strings.SplitN(strings.TrimPrefix(p, "/"), "/", 5)
	tail := func(segs []string, n int) string {
		if len(segs) <= n {
			return ""
		}
		return "/" + segs[n]
	}
	switch {
	case len(flat) >= 2 && flat[0] == "projects" && flat[1] != "":
		pp.seg, pp.rest = flat[1], tail(flat, 2)
		pp.escRest = escTail(esc, "/projects/"+flat[1], pp.rest)
	case len(sp) >= 4 && sp[0] == "spaces" && sp[1] != "" &&
		sp[2] == "projects" && sp[3] != "":
		pp.spaced, pp.spaceSeg, pp.seg = true, sp[1], sp[3]
		pp.rest = tail(sp, 4)
		pp.escRest = escTail(esc, "/spaces/"+sp[1]+"/projects/"+sp[3], pp.rest)
	default:
		return spaProjectPath{}, false
	}
	return pp, true
}

// escTail derives the remainder's escaped bytes: the escaped path's
// tail after the same head, trusted only when the escaped head equals
// the decoded head (no %XX inside the segments this grammar owns);
// otherwise the decoded remainder re-escapes (meaning-preserving
// fallback for degenerate probes).
func escTail(esc, head, rest string) string {
	if strings.HasPrefix(esc, head) {
		return esc[len(head):]
	}
	// The decoded remainder must RE-ESCAPE: Location bytes are written
	// verbatim, so a decoded "?" / "#" / CR-LF would change meaning (a
	// query separator born from a path byte).
	return (&url.URL{Path: rest}).EscapedPath()
}

// orgURL mounts the URL grammar OUTSIDE versioning and auth: the path
// seam must strip before either gates on the path shape, and stale hosts
// answer their 301 to every caller — browsers carry no token at all.
func (s *Server) orgURL(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.orgRoutes.on || s.orgs == nil {
			// SINGLE-ORG (and hand-built servers with no org store): no
			// org seam runs, but the project URL grammar still resolves —
			// against the default org (the no-op stamp's org; the same
			// law orgOrDefault applies to the operator's writes).
			if s.orgs == nil {
				h.ServeHTTP(w, r)
				return
			}
			s.serveProjectURL(w, r, h, model.DefaultOrgID, "", "")
			return
		}
		// HOST seam first — subdomain is canonical; on an org host the
		// path seam is not interpreted (one request names one org).
		if label, ok := s.orgRoutes.hostLabel(r.Host); ok {
			res, found, err := s.resolveOrgLabel(r.Context(), label)
			if err != nil {
				s.writeOrgResolveErr(w, err)
				return
			}
			if !found {
				s.writeOrgMiss(w)
				return
			}
			if res.Stale {
				w.Header().Set("Location", s.redirectScheme(r)+"://"+res.Slug+"."+s.orgRoutes.suffix+r.URL.RequestURI())
				w.WriteHeader(http.StatusMovedPermanently)
				return
			}
			s.serveProjectURL(w, r.WithContext(auth.WithOrg(withURLOrg(r.Context(), res.OrgID), res.OrgID)), h, res.OrgID, "", "")
			return
		}
		// PATH seam: resolve, strip, serve the remainder unchanged.
		if label, rest, escRest, ok := s.orgRoutes.pathLabelEsc(r.URL.Path, r.URL.EscapedPath()); ok {
			res, found, err := s.resolveOrgLabel(r.Context(), label)
			if err != nil {
				s.writeOrgResolveErr(w, err)
				return
			}
			if !found {
				s.writeOrgMiss(w)
				return
			}
			if res.Stale {
				// escRest: the 301 preserves the request's %XX path bytes
				// verbatim (a decoded rest would change their meaning).
				loc := s.orgRoutes.prefix + "/" + res.Slug + escRest
				if r.URL.RawQuery != "" {
					loc += "?" + r.URL.RawQuery
				}
				w.Header().Set("Location", loc)
				w.WriteHeader(http.StatusMovedPermanently)
				return
			}
			// Clone onto the stamped context: both derivations (the URL org
			// the sub-tree's org resolution reads, and the org stamp itself)
			// ride ONE context built from this request's own, and Clone
			// carries it: no re-parented second WithContext, whose context
			// the reader could no longer trace to the request
			// (fix-lint-context, R-LC-1).
			r2 := r.Clone(auth.WithOrg(withURLOrg(r.Context(), res.OrgID), res.OrgID))
			r2.URL.Path = rest
			r2.URL.RawPath = "" // rest derives from the decoded path; re-escape cleanly
			r2.RequestURI = r2.URL.RequestURI()
			// base re-includes the prefix AND the org's current slug in every
			// project-grammar 301 Location (the request was stripped; the
			// browser's URL still carries both).
			s.serveProjectURL(w, r2, h, res.OrgID, s.orgRoutes.prefix+"/"+res.Slug, escRest)
			return
		}
		// No seam matched (the platform host under an on-mode instance):
		// the single-org stamp's org answers the project grammar.
		s.serveProjectURL(w, r, h, model.DefaultOrgID, "", "")
	})
}

// serveProjectURL runs the project/space URL grammar (tasks 4.1/4.2)
// for one request whose URL org is resolved: shell-lane project paths
// resolve (serve / 301-heal / honest miss); everything else passes
// through byte-identical. base is the Location prefix org-addressed
// redirects re-include ("" when the seam carries no path shape — host
// mode's redirects are same-host relatives); escBase is the request's
// escaped path AFTER the org strip when the seam rewrote the request
// (the %XX fold law end-to-end), else "".
func (s *Server) serveProjectURL(w http.ResponseWriter, r *http.Request, h http.Handler, org, base, escBase string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.ServeHTTP(w, r)
		return
	}
	p, esc := r.URL.Path, r.URL.EscapedPath()
	if escBase != "" {
		esc = escBase
	}
	pp, ok := parseSPAProjectPath(p, esc)
	if !ok {
		h.ServeHTTP(w, r)
		return
	}
	loc, miss, serve, err := s.resolveProjectURL(r.Context(), org, pp)
	if err != nil {
		s.writeOrgResolveErr(w, err)
		return
	}
	switch {
	case serve:
		h.ServeHTTP(w, r)
	case miss:
		s.writeProjectMiss(w)
	default:
		if base != "" {
			loc = base + loc
		}
		if r.URL.RawQuery != "" {
			loc += "?" + r.URL.RawQuery
		}
		w.Header().Set("Location", loc)
		w.WriteHeader(http.StatusMovedPermanently)
	}
}

// resolveProjectURL decides one parsed project URL against the live
// rows: serve (canonical already), miss (a genuine 404 — bare landing,
// nothing resolves), or the 301 Location (relative path) that heals
// shape, space and stale-slug at once. err is a store failure (fails
// closed by the caller).
func (s *Server) resolveProjectURL(ctx context.Context, org string, pp spaProjectPath) (loc string, miss, serve bool, err error) {
	var scope *orgs.SpaceSegment
	if pp.spaced {
		seg, found, serr := s.orgs.ResolveSpaceSegment(ctx, org, pp.spaceSeg)
		if serr != nil {
			return "", false, false, serr
		}
		if !found {
			// The space names nothing (current or historical). An id
			// segment still resolves (ids are the truth wherever the URL
			// put them) and the canonical redirect heals; a slug segment
			// has no scope to resolve in.
			refs, lerr := s.orgs.LookupProjectSegment(ctx, org, nil, pp.seg)
			if lerr != nil {
				return "", false, false, lerr
			}
			if len(refs) != 1 {
				// Unresolvable (or ambiguous without a space to pick):
				// deep links stay id-stable (decorative segment), bare
				// landings answer the honest miss.
				return "", pp.rest == "", pp.rest != "", nil
			}
			loc, serve, err = s.canonicalProjectURL(ctx, org, refs[0], pp)
			return loc, false, serve, err
		}
		scope = &seg
	}
	refs, err := s.orgs.LookupProjectSegment(ctx, org, scope, pp.seg)
	if err != nil {
		return "", false, false, err
	}
	switch len(refs) {
	case 0:
		// Genuine miss: the bare landing 404s; deeper paths serve the
		// shell (the segment is decorative below the landing — the leaf
		// ids resolve live).
		return "", pp.rest == "", pp.rest != "", nil
	case 1:
		loc, serve, err := s.canonicalProjectURL(ctx, org, refs[0], pp)
		return loc, false, serve, err
	default:
		// Ambiguous flat slug in a spaces org: several current owners.
		// A URL never flips shape because a duplicate appeared — serve
		// the shell; the client picker decides.
		return "", false, true, nil
	}
}

// canonicalProjectURL computes the parsed URL's verdict for ONE
// resolved project: serve when the URL already is the canonical shape
// (and the segment is its id or CURRENT slug), else the healing 301
// Location. The canonical shape is org-level: flat for a no-spaces
// org, spaced (NULL space = "general") for a spaces org; the target
// segment keeps the request's when it is live (slug) or stable (id),
// and becomes the project's ID for stale-slug heals (immutable).
func (s *Server) canonicalProjectURL(ctx context.Context, org string, ref orgs.ProjectRef, pp spaProjectPath) (loc string, serve bool, err error) {
	usesSpaces, err := s.orgs.OrgUsesSpaces(ctx, org)
	if err != nil {
		return "", false, err
	}
	seg := pp.seg
	if ref.FromHistory {
		// Stale slug: heal to the ID url — immutable forever (the live
		// slug could be reclaimed by another rename later; the id rots
		// never). Id-style requests are already the id and never take
		// this branch (they resolve live).
		seg = ref.ProjectID
	}
	if !usesSpaces {
		if !pp.spaced && !ref.FromHistory {
			return "", true, nil // flat canonical, live segment
		}
		return "/projects/" + seg + pp.escRest, false, nil
	}
	spaceSeg, ok, err := s.orgs.SpaceSegmentFor(ctx, org, ref.SpaceID)
	if err != nil {
		return "", false, err
	}
	if !ok {
		// The space row vanished under the project (hand-edited table):
		// treat as ungrouped — the general segment heals the URL.
		spaceSeg = orgs.GeneralSegment
	}
	if pp.spaced && pp.spaceSeg == spaceSeg && !ref.FromHistory {
		return "", true, nil // spaced canonical, right space, live segment
	}
	return "/spaces/" + spaceSeg + "/projects/" + seg + pp.escRest, false, nil
}

// orgCheck runs INSIDE the auth middleware (sees its org stamp): the
// credential's org must match the URL's org. A foreign-org principal on
// an org-addressed request gets the byte-identical 404 of an unknown
// org host — no existence oracle, the same no-leak law the auth
// middleware enforces on project routes. The instance scope ("" — the
// operator token) and the instance_admin FLAG (the operations plane a
// session can carry) pass by design; unstamped lanes (the SPA, public
// routes) arrive with the URL org as their stamp already.
func (s *Server) orgCheck(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlOrg := urlOrgFromContext(r.Context())
		if urlOrg == "" {
			h.ServeHTTP(w, r)
			return
		}
		if p := auth.PrincipalFromContext(r.Context()); p != nil && p.InstanceAdmin {
			h.ServeHTTP(w, r)
			return
		}
		if stamped := auth.OrgFromContext(r.Context()); stamped != "" && stamped != urlOrg {
			s.writeOrgMiss(w)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// writeOrgMiss is the terminal miss for an org-addressed request:
// byte-identical everywhere it is used (host miss, path miss, foreign
// credential) — "no such org" answers all three, so the shapes cannot
// become an oracle. Envelope mirrors the auth middleware's error shape.
func (s *Server) writeOrgMiss(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": http.StatusNotFound, "error": "org-not-found", "message": "no such org"})
}

// writeProjectMiss is the bare-landing genuine miss of the project URL
// grammar: no current owner and no history row answers the segment.
// Deep links never see it (the segment is decorative below the landing).
func (s *Server) writeProjectMiss(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": http.StatusNotFound, "error": "project-not-found", "message": "no such project"})
}

// writeOrgResolveErr fails CLOSED on a store error (the auth
// middleware's org-resolution posture): the tenancy gate refuses rather
// than guessing; the real error is server-side only.
func (s *Server) writeOrgResolveErr(w http.ResponseWriter, err error) {
	s.log.Error("orgs: url resolution", "err", err.Error())
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": http.StatusServiceUnavailable, "error": "org-resolution-unavailable",
		"message": "the org for this request could not be resolved"})
}

// redirectScheme picks the 301 target's scheme: the forwarded proto
// when the direct peer is a TRUSTED proxy, else TLS state. TRUSTED-
// PROXY GATE (add-audit-fixes-4 finding 10): X-Forwarded-Proto was
// honored from ANY peer — a spoofed header picked the redirect scheme
// from outside the deployment's proxy contract. The header now follows
// the same gate as X-Forwarded-For (server.trusted_proxies): untrusted
// peer → the header is ignored, TLS state decides. When trusted, the
// LEFTMOST value is parsed and must be the whole header (single hop):
// a comma list names a chain whose proto cannot be attributed to this
// instance's proxy, so it falls back to TLS state like a missing or
// malformed value. The redirect host always derives from this
// instance's suffix and the resolved org row — never request input —
// so the scheme flip cannot turn the redirect into an open one.
func (s *Server) redirectScheme(r *http.Request) string {
	if s.trust != nil {
		if peer := net.ParseIP(auth.SourceIP(r.RemoteAddr)); peer != nil && s.trust.Trusted(peer) {
			if xfp := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); xfp != "" && !strings.Contains(xfp, ",") {
				if p := strings.ToLower(xfp); p == "http" || p == "https" {
					return p
				}
			}
		}
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}
