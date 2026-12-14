// Browser authentication modes (openspec add-security-gates tasks
// 8.9/8.10/8.11, web-hardening spec "Deployment modes for browser
// auth"): the UI-origin allowlist and the cross-site bearer-mode opt-in
// that decide how the browser's session credential is delivered, which
// Origins may drive cookie-authenticated writes, and which Origins the
// server answers with credentialed CORS.
//
// Both knobs are INSTANCE-level and boot-time (env seams here, the
// orgURL grammar's precedent — internal/config adoption is the config
// owner's follow-up):
//
//	TESTORAMA_UI_ORIGINS   comma-separated exact origins (scheme + host
//	                       [:port]) the SPA is served from when it is
//	                       NOT same-origin with the API. Drives BOTH the
//	                       strict Origin check (via internal/auth) and
//	                       the CORS emission below — one list, one law.
//	                       "*" is refused at startup (credentialed CORS
//	                       must never be wildcard).
//	TESTORAMA_BEARER_MODE  "1"/"true" opts into cross-site bearer mode:
//	                       the SPA keeps the session token in memory
//	                       only (never storage) and the session carries
//	                       a short idle timeout. The weaker option — a
//	                       startup warning says so.
//
// Same-origin deployments (the default and the recommendation) set
// neither: cookies work with no CORS at all.
package server

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// browserAuth is the parsed boot-time browser-auth mode set.
type browserAuth struct {
	// uiOrigins is the canonical UI-origin allowlist (lowercased
	// scheme://host[:port]); membership is the CORS/Origin-check answer.
	uiOrigins map[string]bool
	// list preserves the canonical entries for internal/auth's
	// MiddlewareConfig (slice copy of the map's keys, stable order).
	list []string
	// bearerMode is the cross-site opt-in (task 8.11).
	bearerMode bool
}

// parseBrowserAuth reads the env seams. A wildcard or malformed entry
// PANICS — the spec's "the server refuses to start, naming the
// setting": a credentialed-CORS allowlist must never degrade silently
// to "half configured" (fail-closed-with-a-log would boot a locked-out
// UI and look like an outage instead of a misconfiguration).
func parseBrowserAuth(getenv func(string) string) browserAuth {
	b := browserAuth{uiOrigins: map[string]bool{}}
	raw := strings.TrimSpace(getenv("TESTORAMA_UI_ORIGINS"))
	if raw != "" {
		for _, entry := range strings.Split(raw, ",") {
			o := strings.TrimSpace(entry)
			if o == "" {
				continue
			}
			if o == "*" {
				panic(fmt.Sprintf(
					"config: TESTORAMA_UI_ORIGINS must list exact origins (scheme://host[:port]); %q is refused — credentialed CORS and the cookie-Origin check are never wildcard", entry))
			}
			canon, err := canonicalOrigin(o)
			if err != nil {
				panic(fmt.Sprintf("config: TESTORAMA_UI_ORIGINS entry %q invalid: %v", entry, err))
			}
			if !b.uiOrigins[canon] {
				b.uiOrigins[canon] = true
				b.list = append(b.list, canon)
			}
		}
	}
	switch strings.ToLower(strings.TrimSpace(getenv("TESTORAMA_BEARER_MODE"))) {
	case "1", "true", "yes", "on":
		b.bearerMode = true
	}
	return b
}

// canonicalOrigin validates one allowlist entry as an origin grammar
// value (http/https scheme, host present, no path/query/fragment) and
// returns its canonical lowercase serialization.
func canonicalOrigin(o string) (string, error) {
	u, err := url.Parse(o)
	if err != nil {
		return "", fmt.Errorf("not a URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("scheme must be http or https (got %q)", u.Scheme)
	}
	if u.Host == "" {
		return "", fmt.Errorf("host is required")
	}
	if u.Path != "" && u.Path != "/" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return "", fmt.Errorf("an origin is scheme://host[:port] only — no path, query, fragment or userinfo")
	}
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host), nil
}

// originAllowed answers whether the request's Origin header is an
// allowlisted UI origin (exact, canonical compare). The same-host half
// of the strict law lives in auth.CookieOriginAllowed — this helper is
// the CORS-emission and login-delivery membership test only.
func (s *Server) originAllowed(r *http.Request) bool {
	o := strings.TrimSpace(r.Header.Get("Origin"))
	if o == "" {
		return false
	}
	canon, err := canonicalOrigin(o)
	if err != nil {
		return false
	}
	return s.browser.uiOrigins[canon]
}

// cors emits credentialed CORS from the SAME allowlist the Origin check
// uses (design D11 "same site, different hosts": the server itself
// replaces the nginx edge block — one setting covers both). Rules:
//   - the allowlist is empty → the middleware is a no-op (CORS off by
//     default; same-origin deployments need none);
//   - Vary: Origin rides EVERY response while the allowlist is on (the
//     emission is Origin-keyed; a cached response must not leak to
//     another origin);
//   - an allowlisted Origin gets the EXACT origin echoed (never "*",
//     never an unchecked echo) plus Allow-Credentials: true;
//   - a preflight (OPTIONS + Access-Control-Request-Method) from an
//     allowlisted Origin is answered 204 here — it carries no
//     credentials and must never reach the auth middleware's 404;
//   - every other Origin gets no CORS headers at all (fail-closed: the
//     browser refuses the credentialed read).
//
// Bearer mode (review fix, must 3) rides the SAME emission unchanged:
// under TESTORAMA_BEARER_MODE=1 an allowlisted origin's login returns
// the token in the body, and this ACAO echo is what lets the SPA read
// it — the token then authenticates via Authorization, so the
// credentialed half is not required for that lane (it stays on for
// the cookie split mode, and a same-host browser keeps the cookie).
//
// pi-lens-ignore: cors-wildcard — the emitted origin is always the EXACT
// allowlist entry that passed canonicalOrigin + map membership below;
// "*" can never enter the allowlist (parseBrowserAuth refuses to start
// on it, per the spec's Wildcard-refused scenario).
func (s *Server) cors(h http.Handler) http.Handler {
	if len(s.browser.uiOrigins) == 0 {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		allowed := false
		if origin != "" {
			if canon, err := canonicalOrigin(origin); err == nil && s.browser.uiOrigins[canon] {
				allowed = true
				origin = canon
			}
		}
		hdr := w.Header()
		hdr.Add("Vary", "Origin")
		if !allowed {
			h.ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			// pi-lens-ignore: cors-wildcard — exact allowlisted origin only.
			hdr.Set("Access-Control-Allow-Origin", origin)
			hdr.Set("Access-Control-Allow-Credentials", "true")
			// The SPA's surface (mirrors the retired api-edge block: the
			// client's methods, the Authorization bearer + JSON content
			// type, the fetch-SSE resume header — no more).
			hdr.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			hdr.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Last-Event-ID")
			hdr.Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		// pi-lens-ignore: cors-wildcard — exact allowlisted origin only.
		hdr.Set("Access-Control-Allow-Origin", origin)
		hdr.Set("Access-Control-Allow-Credentials", "true")
		h.ServeHTTP(w, r)
	})
}
