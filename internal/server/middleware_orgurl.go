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
	"strings"

	"github.com/burgdev/testorama/internal/auth"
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
// sheds stray dots; the prefix gains its leading slash and sheds trailing
// ones. A bare "/" prefix would address EVERY first path segment as an
// org — degenerate, refused back to off.
func newOrgRouting(suffix, prefix string) orgRouting {
	rt := orgRouting{
		suffix: strings.ToLower(strings.Trim(strings.TrimSpace(suffix), ".")),
		prefix: strings.TrimSpace(prefix),
	}
	if rt.prefix != "" {
		if !strings.HasPrefix(rt.prefix, "/") {
			rt.prefix = "/" + rt.prefix
		}
		rt.prefix = strings.TrimRight(rt.prefix, "/")
		if rt.prefix == "" || rt.prefix == "/" {
			rt.prefix = ""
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

// orgURL mounts the URL grammar OUTSIDE versioning and auth: the path
// seam must strip before either gates on the path shape, and stale hosts
// answer their 301 to every caller — browsers carry no token at all.
func (s *Server) orgURL(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.orgRoutes.on || s.orgs == nil {
			h.ServeHTTP(w, r)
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
				w.Header().Set("Location", redirectScheme(r)+"://"+res.Slug+"."+s.orgRoutes.suffix+r.URL.RequestURI())
				w.WriteHeader(http.StatusMovedPermanently)
				return
			}
			h.ServeHTTP(w, r.WithContext(auth.WithOrg(withURLOrg(r.Context(), res.OrgID), res.OrgID)))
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
			// Clone onto the stamped context (Clone carries the ctx — one
			// derivation, no re-parented second WithContext).
			r2 := r.Clone(withURLOrg(r.Context(), res.OrgID))
			r2 = r2.WithContext(auth.WithOrg(r2.Context(), res.OrgID))
			r2.URL.Path = rest
			r2.URL.RawPath = "" // rest derives from the decoded path; re-escape cleanly
			r2.RequestURI = r2.URL.RequestURI()
			h.ServeHTTP(w, r2)
			return
		}
		h.ServeHTTP(w, r)
	})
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

// redirectScheme picks the 301 target's scheme: the forwarded proto when
// the direct peer speaks it (a reverse proxy set it), else TLS state.
// The redirect host always derives from this instance's suffix and the
// resolved org row — never request input — so the scheme flip cannot
// turn the redirect into an open one.
func redirectScheme(r *http.Request) string {
	if p := strings.TrimSpace(strings.ToLower(r.Header.Get("X-Forwarded-Proto"))); p == "http" || p == "https" {
		return p
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}
