// User-content domain plane (openspec add-security-gates task 8.14,
// web-hardening spec "User content on a separate site"): in hosted/SaaS
// deployments the ingested DOCUMENT bytes — HTML/SVG attachments and raw
// report files — are served from a separate REGISTRABLE domain, the
// githubusercontent.com model. On the app's own site that content would
// be same-site with the app: it could plant cookies on the parent domain
// ("cookie tossing") and slip past SameSite. Self-hosting keeps
// same-origin delivery with the sandbox-CSP + Content-Disposition rules
// (tasks 8.5/6.4, landed) — the knob is OFF by default and OFF is
// byte-for-byte today's behavior.
//
// THE KNOB (internal/config): [server] user_content_domain /
// TESTORAMA_USER_CONTENT_DOMAIN — a bare lowercase registrable host that
// shares no registrable domain with the app (validated at boot). The
// operator points that DNS name at the SAME server (a proxy vhost is the
// norm); this middleware recognizes it by the Host header.
//
// THE SIGNATURE (design D11, SECURITY-CRITICAL): signed URLs carry
//
//	https://{domain}{path}?exp={unix-seconds}&sig={hex}
//
// where sig = HMAC-SHA256(serverKey, domain + "\n" + "GET" + "\n" +
// path + "\n" + exp), exp is at most contentSignTTL (5 minutes) past the
// mint, and serverKey is a subkey derived from the deployment's key
// pepper (auth.key_pepper — never the raw pepper bytes). The signature
// is DOMAIN-BOUND (the configured host is in the MAC input: a token
// minted for the content domain never authorizes any other host, and
// the app plane NEVER consults sig/exp — its routes keep requiring the
// session/PAT they always did), METHOD-BOUND (GET; the plane also
// answers HEAD, the bodyless twin — every other method is 405 before
// verification) and PATH-BOUND (the exact path is in the MAC; the query
// is not — the vendored viewer's ?attachment variant survives).
//
// THE PLANE SERVES NO API: only the two non-API byte mounts —
// /files/{ref…} and the report-viewer attachment mounts — resolve here,
// and only under a valid signature. The API-shaped byte routes (run
// artifacts, comment attachments) stay app-plane: their disposition
// laws already never inline document types, and the content host
// serving no API is the spec law. No cookie is ever set or read on this
// host — the signature is the only authorization (a forged Cookie
// header authenticates nothing).
//
// The mint's authorization is INHERITED: every place a signed URL is
// produced sits behind the app plane's normal auth (the redirect seam
// runs after the auth middleware; the API listing runs behind scope
// checks), so a signed URL is a short-lived capability for exactly one
// path, granted only to principals who could read that path anyway.
package server

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// contentSignTTL bounds a signed content URL's life. Short by design
// (the spec's "short-lived"): a leaked URL dies on its own; the mint
// cost is one HMAC, so every app-plane hit re-mints a fresh one.
const contentSignTTL = 5 * time.Minute

// contentKeyInfo is the HKDF-style info string that derives the
// user-content signing subkey from the deployment key pepper — a
// domain-separated subkey, so the pepper never appears as a MAC key
// anywhere and rotating one surface never silently rotates another.
const contentKeyInfo = "testorama/usercontent/v1"

// contentPlane is the boot-time state of the user-content domain.
// domain == "" (the default) means the whole plane is inert: no
// interception, no redirects, CSPs byte-identical to before.
type contentPlane struct {
	domain string
	// key is the derived signing key (32 bytes).
	key []byte
	// appOrigins are the origins the CORS handshake answers — the
	// deployment's own UI surfaces (base_url origin + the UI-origin
	// allowlist), so the SPA's credentialed fetch can follow the
	// app-plane redirect and read the bytes cross-origin. Exact origins
	// only, never "*": the fetch runs credentials:'include'.
	appOrigins map[string]bool
}

// newContentPlane derives the plane state. An unset key pepper means an
// EPHEMERAL random signing key: signatures stop validating at restart
// (a 5-minute worst-case window — loud warning, same posture as the
// auth key store's ephemeral pepper).
func newContentPlane(cfg *config.Config, uiOrigins []string, log *slog.Logger) contentPlane {
	p := contentPlane{domain: strings.ToLower(strings.TrimSpace(cfg.UserContentDomain)), appOrigins: map[string]bool{}}
	for _, o := range uiOrigins {
		p.appOrigins[o] = true
	}
	if p.domain == "" {
		return p
	}
	if base := strings.TrimSpace(cfg.BaseURL); base != "" {
		if u, err := url.Parse(base); err == nil && u.Host != "" {
			p.appOrigins[strings.ToLower(u.Scheme)+"://"+strings.ToLower(u.Host)] = true
		}
	}
	if pepper := cfg.KeyPepper; len(pepper) > 0 {
		mac := hmac.New(sha256.New, []byte(pepper))
		_, _ = mac.Write([]byte(contentKeyInfo))
		p.key = mac.Sum(nil)
		return p
	}
	if log != nil {
		log.Warn("usercontent: TESTORAMA_KEY_PEPPER unset — signed content URLs use an ephemeral key and stop validating at restart; set auth.key_pepper (env TESTORAMA_KEY_PEPPER) for stable signatures",
			"domain", p.domain, "ttl", contentSignTTL.String())
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		// Fail-closed, deliberately (the parseBrowserAuth boot-panic
		// style — a constructor, not a library call): an empty or
		// half-random signing key would make signatures FORGEABLE (an
		// HMAC anyone can compute), which is worse than not booting.
		// crypto/rand.Read failing means the platform entropy source is
		// broken — nothing sane continues past that anyway.
		panic("usercontent: cannot derive ephemeral signing key (platform entropy source broken): " + err.Error())
	}
	p.key = key
	return p
}

// contentActive reports whether the user-content domain is configured.
func (s *Server) contentActive() bool { return s.content.domain != "" }

// contentCSPExtra is the CSP source-list suffix the shell policies
// carry when the plane is on: document-capable bytes redirect to this
// origin, so img-src (the vendored viewer's SVG <img>), connect-src
// (the SPA's credentialed fetch following the redirect) and frame-src
// (any surface embedding the attachment directly) must admit it. The
// SANDBOX, not the origin, stays the render boundary (task 8.5 law).
func (s *Server) contentCSPExtra() string {
	if !s.contentActive() {
		return ""
	}
	return " https://" + s.content.domain
}

// contentSignMAC computes the signature MAC over the domain-bound,
// method-bound, path-bound message: four newline-separated fields
// (domain, method, path, exp). Direct hash Writes — the message is
// fixed-shape server data, never interpolated text. Exported surface:
// none (tests mint through contentURL).
func (p *contentPlane) signMAC(method, path, exp string) []byte {
	mac := hmac.New(sha256.New, p.key)
	mac.Write([]byte(p.domain))
	mac.Write([]byte{'\n'})
	mac.Write([]byte(method))
	mac.Write([]byte{'\n'})
	mac.Write([]byte(path))
	mac.Write([]byte{'\n'})
	mac.Write([]byte(exp))
	return mac.Sum(nil)
}

// contentURL mints one signed URL for an app-plane path (the canonical
// server path, never the org-prefixed spelling). Callers sit behind
// the app plane's auth — the mint IS the capability grant.
func (s *Server) contentURL(path string) string {
	exp := strconv.FormatInt(time.Now().Add(contentSignTTL).Unix(), 10)
	sig := hex.EncodeToString(s.content.signMAC(http.MethodGet, path, exp))
	// the MAC stays over the DECODED path (what the verifier's r.URL.Path
	// sees); the URL must carry the ESCAPED path or a ref containing ?, #,
	// % or a space would parse truncated on the content host (the review
	// must: 'report #2.html' minted a path ending at 'report' with the sig
	// lost in the fragment - fails closed, but real files broke)
	return "https://" + s.content.domain + (&url.URL{Path: path}).EscapedPath() + "?exp=" + exp + "&sig=" + sig
}

// contentRedirect answers an app-plane byte request with a 302 to the
// freshly minted signed URL. Temporary and no-store by construction:
// every visit re-mints (a cached 302 would serve an expired signature).
func (s *Server) contentRedirect(w http.ResponseWriter, r *http.Request, path string) {
	w.Header().Set("Location", s.contentURL(path))
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusFound)
}

// contentDomain wraps the handler tree with the plane. Mounted OUTSIDE
// CORS and auth (Handler() chain): the content host gets this plane's
// own CORS handshake, never the app's, and NEVER the auth middleware —
// the signature is the authorization here. The security-header baseline
// (nosniff etc.) still wraps outside of this.
func (s *Server) contentDomain(h http.Handler) http.Handler {
	if !s.contentActive() {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.isContentHost(r.Host) {
			h.ServeHTTP(w, r)
			return
		}
		s.serveUserContent(w, r)
	})
}

// isContentHost matches the request host (port-stripped, case-folded —
// both are DNS-law folds, not normalization of operator input) against
// the configured domain.
func (s *Server) isContentHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if h, _, err := splitHostPort(host); err == nil {
		host = h
	}
	return host == s.content.domain
}

// splitHostPort is net.SplitHostPort with a plain fallback for
// portless hosts (its "missing port" error is the common case here).
func splitHostPort(hostport string) (string, string, error) {
	if i := strings.LastIndexByte(hostport, ':'); i >= 0 {
		if hostport[0] == '[' { // [::1]:443 — IPv6 literal with port
			if j := strings.LastIndexByte(hostport, ']'); j >= 0 && j+1 < len(hostport) {
				return hostport[:j+1], hostport[j+2:], nil
			}
		} else if !strings.Contains(hostport[i+1:], "]") {
			return hostport[:i], hostport[i+1:], nil
		}
	}
	return hostport, "", nil
}

// serveUserContent is the content host's whole surface.
func (s *Server) serveUserContent(w http.ResponseWriter, r *http.Request) {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	allowedOrigin := s.contentAllowedOrigin(origin)

	// CORS handshake first: a preflight carries no credentials and no
	// data — answering it (for the app's own origins only) is plumbing
	// for the SPA's fetch-follows-redirect flow, not an API. The
	// signature still gates every byte below.
	if len(s.content.appOrigins) > 0 && origin != "" {
		w.Header().Add("Vary", "Origin")
	}
	if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
		if allowedOrigin == "" {
			// Not one of ours: no CORS emission (fail-closed like the
			// app-plane CORS; the browser refuses).
			w.WriteHeader(http.StatusNoContent)
			return
		}
		s.contentCORS(w, allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Max-Age", "600")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// No API on this host: GET/HEAD only, everything else 405.
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		s.contentErr(w, http.StatusMethodNotAllowed, "method-not-allowed",
			"the user-content host serves content bytes only (GET/HEAD); the API lives on the application host")
		return
	}

	fam, path, testRun, hash, ok := parseContentPath(r.URL.Path)
	if !ok {
		// Generic 404 — no route oracle on this host (an /api/… probe
		// gets exactly what a random path gets).
		s.contentErr(w, http.StatusNotFound, "not-found", "no such content")
		return
	}

	if !s.verifyContentSignature(r) {
		s.contentErr(w, http.StatusForbidden, "invalid-signature",
			"the signed URL is missing, expired or invalid — re-open the attachment from the application to get a fresh one")
		return
	}

	if allowedOrigin != "" {
		s.contentCORS(w, allowedOrigin)
	}

	switch fam {
	case contentFiles:
		ref := path[len("/files/"):]
		if err := validateFileRef(ref); err != nil || !filesRefAllowed(ref) {
			// Byte-identical storage-miss 404 (the app plane's law).
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "not-found", Message: "no such object"})
			return
		}
		s.serveFileBytes(w, r, ref)
	case contentAttachment:
		s.serveAttachmentRow(w, r, testRun, hash)
	}
}

// contentCORS emits the read-only CORS grant for one of the app's own
// origins: exact origin echo, never "*" (the SPA's fetch runs with
// credentials:'include', which browsers refuse under a wildcard). No
// cookie ever exists on this host for Allow-Credentials to expose —
// the signature is the authorization, and only the app's own UI
// origins are answered.
func (s *Server) contentCORS(w http.ResponseWriter, origin string) {
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Access-Control-Allow-Credentials", "true")
}

// contentAllowedOrigin canonicalizes and membership-tests an Origin
// against the app-origin set ("" when not allowlisted / unparseable).
func (s *Server) contentAllowedOrigin(origin string) string {
	if origin == "" {
		return ""
	}
	canon, err := canonicalOrigin(origin)
	if err != nil {
		return ""
	}
	if s.content.appOrigins[canon] {
		return canon
	}
	return ""
}

// contentErr is the plane's error shape: JSON, no-store (errors are
// per-request facts), and deliberately terse — no signature details,
// no host configuration, nothing to oracle against. Encoded (never
// string-concatenated): code/message are call-site constants today,
// and the encoder keeps them honest if that ever changes.
func (s *Server) contentErr(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": status, "error": code, "message": message,
	})
}

// verifyContentSignature checks exp + sig over the domain/method/path
// message. Fail-closed on ANY anomaly (missing params, non-decimal exp,
// expired, hex-length-wrong, MAC mismatch — the last through
// hmac.Equal, constant time).
func (s *Server) verifyContentSignature(r *http.Request) bool {
	q := r.URL.Query()
	exp, sig := q.Get("exp"), q.Get("sig")
	if exp == "" || sig == "" || len(exp) > 12 || len(sig) != 64 {
		return false
	}
	for _, c := range exp {
		if c < '0' || c > '9' {
			return false
		}
	}
	got, err := hex.DecodeString(sig)
	if err != nil {
		return false
	}
	if time.Now().Unix() > mustParseInt64(exp) {
		return false // expired — TTL enforcement
	}
	// HEAD rides the GET mint (the bodyless twin); every other method
	// already answered 405 above.
	want := s.content.signMAC(http.MethodGet, r.URL.Path, exp)
	return hmac.Equal(want, got)
}

func mustParseInt64(s string) int64 {
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

// contentPathFamily is one allowlisted byte mount.
type contentPathFamily int

const (
	contentFiles contentPathFamily = iota
	contentAttachment
)

// parseContentPath validates the path against the two allowlisted
// families and extracts the serving parameters. Everything else —
// /api/… included — is not-ok (the caller 404s; no API on this host).
//
//	/files/{ref…}                                     contentFiles
//	/testruns/{run}/report/{style}data/attachments/{hash}
//	/testruns/{run}/results/{result}/report/{style}data/attachments/{hash}
//	                                                  contentAttachment
//
// where {style} is "" or "awesome/" (both mounts serve the same bytes)
// and {hash} may carry ONE trailing ".ext" (the vendored build's
// mime-suffixed opens — handleReportViewer strips the same way).
func parseContentPath(p string) (fam contentPathFamily, path, testRun, hash string, ok bool) {
	if strings.HasPrefix(p, "/files/") && len(p) > len("/files/") {
		return contentFiles, p, "", "", true
	}
	rest, found := strings.CutPrefix(p, "/testruns/")
	if !found {
		return 0, "", "", "", false
	}
	run, rest, found := strings.Cut(rest, "/")
	if !found || validTestRunID(run) != nil {
		return 0, "", "", "", false
	}
	// Optional per-result scope: results/{result}/ — the bytes resolve
	// by hash; the result id only scopes the mount.
	if r2, f2 := strings.CutPrefix(rest, "results/"); f2 {
		_, rest, found = strings.Cut(r2, "/report/")
		if !found {
			return 0, "", "", "", false
		}
		rest = "report/" + rest
	}
	rest, found = strings.CutPrefix(rest, "report/")
	if !found {
		return 0, "", "", "", false
	}
	// The style segment is part of the mount grammar (testorama | awesome
	// — the two styles that serve data files; the takeover base and the
	// dev compare style carry none, so a styleless or unknown style never
	// resolves bytes here).
	switch {
	case strings.HasPrefix(rest, "testorama/data/attachments/"):
		rest = strings.TrimPrefix(rest, "testorama/data/attachments/")
	case strings.HasPrefix(rest, "awesome/data/attachments/"):
		rest = strings.TrimPrefix(rest, "awesome/data/attachments/")
	default:
		return 0, "", "", "", false
	}
	if rest == "" || strings.Contains(rest, "/") {
		return 0, "", "", "", false
	}
	hash = rest
	if dot := strings.LastIndexByte(hash, '.'); dot > 0 {
		hash = hash[:dot] // strip ONE trailing extension (the vendored open)
	}
	if hash == "" {
		return 0, "", "", "", false
	}
	return contentAttachment, p, run, hash, true
}

// --- document-capability (what moves to the content domain) ------------------
//
// The SCOPE LAW (proposal, add-security-gates): only ATTACKER-
// CONTROLLABLE DOCUMENT BYTES move — the kinds a browser could execute
// as markup or script (HTML, XHTML, SVG). Images, video, archives and
// synthesized report data stay same-origin; moving those would break
// the viewer's fetch contract for no security gain.

// documentMimes are the declared mimes that make an attachment or raw
// file "document-capable". Case-insensitive (the serving helpers trim
// and lower before comparing).
var documentMimes = map[string]bool{
	"text/html":             true,
	"application/xhtml+xml": true,
	"image/svg+xml":         true,
}

// documentExtensions are the filename extensions that make a stored
// byte object document-capable regardless of its declared mime.
var documentExtensions = []string{".html", ".htm", ".xhtml", ".svg"}

// documentCapableFile decides the /files redirect: the ?type= hint (the
// attachment's declared mime) or the ref's extension.
func documentCapableFile(ref, hint string) bool {
	if documentMimes[strings.ToLower(strings.TrimSpace(hint))] {
		return true
	}
	lower := strings.ToLower(ref)
	for _, ext := range documentExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

// documentCapableAttachment decides the viewer-attachment redirect: the
// attachment's declared mime or its name extension.
func documentCapableAttachment(name, declared string) bool {
	if documentMimes[strings.ToLower(strings.TrimSpace(declared))] {
		return true
	}
	lower := strings.ToLower(name)
	for _, ext := range documentExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}
