// it_orgs_url_test.go — THE ORG URL GRAMMAR CONFORMANCE SUITE (openspec
// add-orgs-tenancy slice 4, task 4.3/4.4): the middleware_orgurl.go seam
// that consumes slice 3's storage laws.
//
//  1. HOST MODE — resolution order (Host → path → single-org): a
//     {label}.{suffix} host resolves its org; DNS case + ports fold;
//     reserved labels / the bare suffix / deeper hosts stay PLATFORM
//     surfaces; the host seam wins over the path seam.
//  2. MISS LAW — an unknown org host is a TERMINAL byte-stable 404
//     (never a fall-through to the default org — that would serve one
//     tenant's data under another tenant's host); the foreign-ORG
//     credential 404 is byte-IDENTICAL to it (no existence oracle).
//  3. THE RENAME-CLAIM-REDIRECT MATRIX — org1 aaa→bbb→ccc, org2 then
//     claims bbb: host aaa 301s to org1's ccc (the CURRENT owner's
//     canonical host — NEVER a cross-org forward into org2), host bbb
//     serves org2 (current owner of a name always wins), host ccc
//     serves org1. The path seam answers the same matrix.
//  4. PATH MODE — /o/{slug}/… strips before auth (auth still applies
//     underneath: 401 without a token, 200 with), stale slugs 301
//     relatively, misses 404.
//  5. SLUG GRAMMAR + RESERVED LABELS over the wire; SPACE/PROJECT slug
//     kind separation (the namespaces ResolveSlug keeps apart).
//  6. THE CONFIG SEAM — TESTORAMA_ORG_HOST_SUFFIX / _PATH_PREFIX
//     validation (boot-loud, lowercase DNS laws).
package server

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/orgs"
)

const urlSuffix = "testorama.io"

// bootOrgURLEnv boots the sweep server with the org URL grammar on:
// "host" = subdomain mode only; "path" = /o prefix only; "both" =
// the two coexisting (host canonical — the precedence probes need
// them together).
func bootOrgURLEnv(t *testing.T, mode string) *sweepEnv {
	t.Helper()
	return bootSweepEnv(t, func(cfg *config.Config) {
		if mode == "host" || mode == "both" {
			cfg.OrgHostSuffix = urlSuffix
		}
		if mode == "path" || mode == "both" {
			cfg.OrgPathPrefix = "/o"
		}
	})
}

// urlReq issues a request with an explicit Host (the client's req.Host
// replaces the Host header the wire carries) and does NOT follow
// redirects — 301 Location assertions need the raw response.
func (e *sweepEnv) urlReq(t *testing.T, method, host, path, token string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, e.ts.URL+path, nil)
	if err != nil {
		t.Fatalf("%s %s%s: %v", method, host, path, err)
	}
	if host != "" {
		req.Host = host
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s%s: %v", method, host, path, err)
	}
	body, readErr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if readErr != nil {
		t.Fatalf("%s %s%s: read body: %v", method, host, path, readErr)
	}
	return resp, string(body)
}

// urlOrgCreate mints an org through the root plane and returns its id.
func (e *sweepEnv) urlOrgCreate(t *testing.T, slug string) string {
	t.Helper()
	status, body := e.admin("POST", "/api/v1/admin/orgs", map[string]any{"slug": slug, "name": "Org " + slug})
	if status != http.StatusCreated {
		t.Fatalf("create org %s: %d %v", slug, status, body)
	}
	id, _ := body["data"].(map[string]any)["id"].(string)
	return id
}

func (e *sweepEnv) urlOrgRename(t *testing.T, id, slug string) {
	t.Helper()
	if status, body := e.admin("PUT", "/api/v1/admin/orgs/"+id, map[string]any{"slug": slug}); status != http.StatusOK {
		t.Fatalf("rename org %s → %s: %d %v", id, slug, status, body)
	}
}

// urlMoveUser re-homes a user into org (the tenancy battery's pattern:
// the membership row moves with the org pointer; login then resolves
// org-bound) and returns a session for the moved user.
func (e *sweepEnv) urlMoveUser(t *testing.T, login, org string) string {
	t.Helper()
	uid := e.createUser(t, login, false)
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`UPDATE users SET org_id = ? WHERE id = ?`), org, uid); err != nil {
		t.Fatalf("move user %s: %v", login, err)
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`UPDATE org_members SET org_id = ?, role = 'owner', disabled = 0 WHERE user_id = ?`), org, uid); err != nil {
		t.Fatalf("move membership %s: %v", login, err)
	}
	return e.login(t, login)
}

// --- 1 + 2: host mode, platform labels, the miss law, the cross-check ----------------

// TestOrgsURLHostModeConformance pins the host seam: resolution, case and
// port folding, platform pass-throughs, host-over-path precedence, the
// terminal miss and the byte-identical foreign-credential 404.
func TestOrgsURLHostModeConformance(t *testing.T) {
	e := bootOrgURLEnv(t, "both") // BOTH modes: precedence probes need them coexisting
	acme := e.urlOrgCreate(t, "acme")
	acmeSess := e.urlMoveUser(t, "url.acme.user", acme)
	defSess := e.login(t, "sweep.installer") // the default org's instance admin

	get := func(host, path, tok string) (*http.Response, string) {
		return e.urlReq(t, http.MethodGet, host, path, tok)
	}

	// RESOLUTION: the org host serves; DNS case and ports fold (Host
	// grammar is DNS law, not path law); the FQDN TRAILING DOT folds too
	// (acme.testorama.io. is the same host — the dot must never demote an
	// org host to a platform pass-through).
	for _, host := range []string{
		"acme.testorama.io", "ACME.TESTORAMA.IO", "acme.testorama.io:8443",
		"acme.testorama.io.", "acme.testorama.io.:8080", "Acme.Testorama.IO.",
	} {
		resp, _ := get(host, "/api/v1/me", acmeSess)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("host %q /me: got %d want 200", host, resp.StatusCode)
		}
	}

	// PLATFORM SURFACES pass through untouched (reserved labels, the bare
	// suffix, deeper hosts): health answers 200 with NO org resolution.
	for _, host := range []string{
		"www.testorama.io", "api.testorama.io", "admin.testorama.io", "mcp.testorama.io",
		"testorama.io", "a.b.testorama.io", "not-testorama.example.com", "127.0.0.1",
	} {
		resp, _ := get(host, "/api/v1/health", "")
		if resp.StatusCode != http.StatusOK {
			t.Errorf("platform host %q health: got %d want 200", host, resp.StatusCode)
		}
	}

	// THE MISS LAW: an unknown org host is a TERMINAL 404 — never a
	// fall-through to the default org's surfaces. The trailing-dot forms
	// too (ghost.testorama.io. was the review's hole: the unshed dot
	// failed HasSuffix and answered a platform 200).
	missResp, missBody := get("ghost.testorama.io", "/api/v1/health", "")
	if missResp.StatusCode != http.StatusNotFound {
		t.Fatalf("ghost host health: got %d want 404", missResp.StatusCode)
	}
	if !strings.Contains(missBody, `"org-not-found"`) {
		t.Fatalf("ghost host body: %s", missBody)
	}
	if missResp.Header.Get("Location") != "" {
		t.Fatalf("ghost host must not redirect, got Location %q", missResp.Header.Get("Location"))
	}
	for _, host := range []string{"ghost.testorama.io.", "Ghost.Testorama.IO.:8443"} {
		resp, body := get(host, "/api/v1/health", "")
		if resp.StatusCode != http.StatusNotFound || !strings.Contains(body, `"org-not-found"`) {
			t.Fatalf("ghost host %q: got %d %q want the miss 404", host, resp.StatusCode, body)
		}
		if resp.Header.Get("Location") != "" {
			t.Fatalf("ghost host %q must not redirect, got Location %q", host, resp.Header.Get("Location"))
		}
	}
	// …on the SPA lane too (no token, no API path).
	if resp, _ := get("ghost.testorama.io", "/", ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("ghost host SPA lane: got %d want 404", resp.StatusCode)
	}

	// THE CROSS-CHECK: the URL names the tenant, the credential decides
	// the data — a default-org session on acme's host gets the
	// byte-IDENTICAL 404 of the unknown host (no existence oracle), the
	// instance-scope admin token and the instance-admin session pass (the
	// operations plane reaches every org's host), the matching org passes.
	e.createUser(t, "url.foreign.user", false) // a plain default-org member
	foreignSess := e.login(t, "url.foreign.user")
	foreignResp, foreignBody := get("acme.testorama.io", "/api/v1/me", foreignSess)
	if foreignResp.StatusCode != http.StatusNotFound {
		t.Fatalf("foreign-org credential on acme host: got %d want 404", foreignResp.StatusCode)
	}
	if foreignBody != missBody {
		t.Fatalf("foreign-credential 404 (%q) must be byte-identical to the host miss (%q)", foreignBody, missBody)
	}
	if resp, _ := get("acme.testorama.io", "/api/v1/me", sweepAdminToken); resp.StatusCode != http.StatusOK {
		t.Errorf("instance-scope token on acme host: got %d want 200", resp.StatusCode)
	}
	if resp, _ := get("acme.testorama.io", "/api/v1/me", defSess); resp.StatusCode != http.StatusOK {
		t.Errorf("instance-admin session on acme host: got %d want 200 (the operations plane)", resp.StatusCode)
	}

	// HOST WINS OVER PATH: on an org host the path seam is not
	// interpreted — /o/{ghost}/… would 404 org-not-found under path
	// mode; the host seam passes it through untouched and the SHELL's
	// own unknown-path 404 answers (a different, org-blind error —
	// proof the path seam never ran).
	resp, body := get("acme.testorama.io", "/o/ghost/api/v1/health", "")
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(body, "no such path") || strings.Contains(body, "org-not-found") {
		t.Fatalf("host-over-path precedence: got %d %q", resp.StatusCode, body)
	}
}

// --- 3: the rename-claim-redirect matrix ---------------------------------------------

// TestOrgsURLRenameClaimRedirectMatrix is THE slice-4 law: org1 renames
// aaa→bbb→ccc, org2 then claims bbb — stale hosts forward to the CURRENT
// OWNER's canonical host (org1's ccc), NEVER a cross-org forward into
// org2; the current owner of a name always wins its live host.
func TestOrgsURLRenameClaimRedirectMatrix(t *testing.T) {
	e := bootOrgURLEnv(t, "both")
	org1 := e.urlOrgCreate(t, "aaa")
	e.urlOrgRename(t, org1, "bbb")
	e.urlOrgRename(t, org1, "ccc")
	org2 := e.urlOrgCreate(t, "bbb") // org2 claims the freed label
	org2Sess := e.urlMoveUser(t, "url.matrix.org2", org2)
	org1Sess := e.urlMoveUser(t, "url.matrix.org1", org1)

	// HOST SEAM: aaa (org1's oldest stale host) forwards to org1's CURRENT
	// canonical host ccc — path and query preserved; never bbb (org2).
	resp, _ := e.urlReq(t, http.MethodGet, "aaa.testorama.io", "/api/v1/health?probe=1", "")
	if resp.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("stale host aaa: got %d want 301", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "http://ccc.testorama.io/api/v1/health?probe=1" {
		t.Fatalf("stale host aaa Location: got %q want http://ccc.testorama.io/api/v1/health?probe=1", loc)
	}
	// The storage seam underneath: the redirect row answers org1 + the
	// CURRENT slug (the middleware re-derives the target from the live
	// org row — belt to the repoint law).
	store := orgs.NewStore(e.dbh)
	if _, newSlug, ok, err := store.ResolveHostRedirect(t.Context(), "aaa"); err != nil || !ok ||
		newSlug != "ccc" || strings.Contains(newSlug, "bbb") {
		t.Fatalf("resolve aaa: newSlug=%q ok=%v err=%v (want ccc)", newSlug, ok, err)
	}

	// CURRENT OWNER WINS: host bbb serves org2 — org2's session passes,
	// org1's session gets the miss-404 bytes (byte-identical, no oracle).
	if resp, _ := e.urlReq(t, http.MethodGet, "bbb.testorama.io", "/api/v1/me", org2Sess); resp.StatusCode != http.StatusOK {
		t.Fatalf("bbb host with org2 credential: got %d want 200", resp.StatusCode)
	}
	missResp, missBody := e.urlReq(t, http.MethodGet, "ghost.testorama.io", "/api/v1/me", "")
	if missResp.StatusCode != http.StatusNotFound {
		t.Fatalf("ghost probe: %d", missResp.StatusCode)
	}
	if resp, body := e.urlReq(t, http.MethodGet, "bbb.testorama.io", "/api/v1/me", org1Sess); resp.StatusCode != http.StatusNotFound || body != missBody {
		t.Fatalf("bbb host with org1 credential: got %d %q want the byte-identical miss 404", resp.StatusCode, body)
	}
	// ccc (org1's live host) serves org1.
	if resp, _ := e.urlReq(t, http.MethodGet, "ccc.testorama.io", "/api/v1/me", org1Sess); resp.StatusCode != http.StatusOK {
		t.Fatalf("ccc host with org1 credential: got %d want 200", resp.StatusCode)
	}

	// PATH SEAM: the same matrix under /o/{slug} — relative 301s, the
	// same ownership answers.
	resp, _ = e.urlReq(t, http.MethodGet, "", "/o/aaa/projects/x?probe=2", "")
	if resp.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("stale path /o/aaa: got %d want 301", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/o/ccc/projects/x?probe=2" {
		t.Fatalf("stale path /o/aaa Location: got %q want /o/ccc/projects/x?probe=2", loc)
	}
	if resp, _ := e.urlReq(t, http.MethodGet, "", "/o/bbb/api/v1/me", org2Sess); resp.StatusCode != http.StatusOK {
		t.Fatalf("/o/bbb with org2 credential: got %d want 200", resp.StatusCode)
	}
	if resp, _ := e.urlReq(t, http.MethodGet, "", "/o/ccc/api/v1/me", org1Sess); resp.StatusCode != http.StatusOK {
		t.Fatalf("/o/ccc with org1 credential: got %d want 200", resp.StatusCode)
	}
	// %-PRESERVATION on the path seam's 301 (the fold): the Location is
	// built from the request's ESCAPED remainder — /o/aaa/x%3Fy forwards
	// with the %3F intact, never the decoded x?y (a query separator born
	// from a path byte is a meaning change).
	resp, _ = e.urlReq(t, http.MethodGet, "", "/o/aaa/x%3Fy", "")
	if resp.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("escaped stale path /o/aaa/x%%3Fy: got %d want 301", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/o/ccc/x%3Fy" {
		t.Fatalf("escaped stale path Location: got %q want /o/ccc/x%%3Fy (%%-preserved)", loc)
	}
	// POST on a stale host forwards too (method-agnostic seam — the 301
	// is the URL law, not a GET convenience).
	if resp, _ := e.urlReq(t, http.MethodPost, "aaa.testorama.io", "/api/v1/uploads", ""); resp.StatusCode != http.StatusMovedPermanently {
		t.Errorf("POST on stale host aaa: got %d want 301", resp.StatusCode)
	}
}

// --- 3b: the poisoned redirect row — the cross-org law AT THE WIRE -----------------

// TestOrgsURLPoisonedRedirectRowNeverCrossesOrgs is the slice-4 review's
// MUST 1: the cross-org law pinned at the WIRE, not just at the store.
// The matrix above only walks store APIs (UpdateOrg's repoint keeps
// new_slug == the live slug), so a middleware that builds its 301 from
// the redirect TABLE's new_slug instead of the live org row would still
// pass it. This test POISONS the table by direct SQL — a row the repoint
// law can never produce: aaa forwards to org1 but new_slug = 'bbb',
// org2's LIVE slug. Both seams must still answer org1's canonical
// (ccc) — NEVER bbb — because the 301 target derives from the LIVE org
// row, and org ownership (org_id) is the table's only truth.
func TestOrgsURLPoisonedRedirectRowNeverCrossesOrgs(t *testing.T) {
	e := bootOrgURLEnv(t, "both")
	org1 := e.urlOrgCreate(t, "aaa")
	e.urlOrgRename(t, org1, "ccc") // aaa is now a stale label for org1
	_ = e.urlOrgCreate(t, "bbb")   // org2's LIVE slug: the poison target

	// POISON: hand-write the cross-org row slice 3's repoint law never
	// produces (its new_slug is always the org's live slug). The store
	// seam stays internally legal — org_id keeps naming org1 — but a
	// middleware that trusts new_slug for the Location forwards aaa
	// straight INTO org2's live host.
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`UPDATE org_host_redirects SET new_slug = 'bbb' WHERE old_slug = 'aaa' AND org_id = ?`), org1); err != nil {
		t.Fatalf("poison org_host_redirects: %v", err)
	}
	// Belt — the poison really is in the table: a table-reading
	// middleware would genuinely answer bbb, so RED under that mutation
	// is the pin working, not a fixture accident.
	store := orgs.NewStore(e.dbh)
	if org, newSlug, ok, err := store.ResolveHostRedirect(t.Context(), "aaa"); err != nil || !ok ||
		org != org1 || newSlug != "bbb" {
		t.Fatalf("poisoned row not in place: org=%q newSlug=%q ok=%v err=%v (want %q, bbb)", org, newSlug, ok, err, org1)
	}

	// HOST SEAM: aaa forwards to org1's LIVE canonical host ccc — path
	// and query preserved — never bbb, whatever the table says.
	resp, _ := e.urlReq(t, http.MethodGet, "aaa."+urlSuffix, "/api/v1/health?probe=1", "")
	if resp.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("poisoned stale host aaa: got %d want 301", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "http://ccc."+urlSuffix+"/api/v1/health?probe=1" || strings.Contains(loc, "bbb") {
		t.Fatalf("poisoned stale host aaa Location: got %q want http://ccc.%s/… (NEVER bbb)", loc, urlSuffix)
	}
	// PATH SEAM: the same poison under /o/{slug} — ccc, never bbb.
	resp, _ = e.urlReq(t, http.MethodGet, "", "/o/aaa/projects/x?probe=2", "")
	if resp.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("poisoned stale path /o/aaa: got %d want 301", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/o/ccc/projects/x?probe=2" || strings.Contains(loc, "bbb") {
		t.Fatalf("poisoned stale path /o/aaa Location: got %q want /o/ccc/… (NEVER bbb)", loc)
	}
}

// --- 4: path mode alone ---------------------------------------------------------------

// TestOrgsURLPathModeConformance pins /o/{org} with subdomain mode OFF:
// the strip precedes auth (auth applies UNDER the prefix), stale slugs
// 301, misses 404, and non-prefixed paths keep today's behavior.
func TestOrgsURLPathModeConformance(t *testing.T) {
	e := bootOrgURLEnv(t, "path")
	orgID := e.urlOrgCreate(t, "acme")
	orgSess := e.urlMoveUser(t, "url.path.user", orgID)

	// The strip feeds auth: 200 with the credential, 401 without (the
	// auth middleware saw /api/v1/admin/orgs, not /o/acme/api/v1/…).
	if resp, _ := e.urlReq(t, http.MethodGet, "", "/o/acme/api/v1/admin/orgs", sweepAdminToken); resp.StatusCode != http.StatusOK {
		t.Fatalf("prefixed admin list with token: got %d want 200", resp.StatusCode)
	}
	if resp, _ := e.urlReq(t, http.MethodGet, "", "/o/acme/api/v1/admin/orgs", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("prefixed admin list without token: got %d want 401", resp.StatusCode)
	}
	// Public + self surfaces under the prefix, org-bound.
	if resp, _ := e.urlReq(t, http.MethodGet, "", "/o/acme/api/v1/health", ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("prefixed health: got %d want 200", resp.StatusCode)
	}
	if resp, _ := e.urlReq(t, http.MethodGet, "", "/o/acme/api/v1/me", orgSess); resp.StatusCode != http.StatusOK {
		t.Fatalf("prefixed /me with own-org credential: got %d want 200", resp.StatusCode)
	}
	// The SPA lane under the prefix: the org-addressed root serves the
	// shell, stamped with the URL org (the org-host browsing surface).
	if resp, body := e.urlReq(t, http.MethodGet, "", "/o/acme", ""); resp.StatusCode != http.StatusOK ||
		!strings.Contains(resp.Header.Get("Content-Type"), "text/html") || strings.Contains(body, "org-not-found") {
		t.Fatalf("/o/acme shell: got %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	// Misses stay terminal; the bare prefix and unprefixed paths pass.
	if resp, body := e.urlReq(t, http.MethodGet, "", "/o/ghost/api/v1/health", ""); resp.StatusCode != http.StatusNotFound ||
		!strings.Contains(body, `"org-not-found"`) {
		t.Fatalf("/o/ghost: got %d %s want the miss 404", resp.StatusCode, body)
	}
	if resp, _ := e.urlReq(t, http.MethodGet, "", "/api/v1/health", ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("unprefixed health: got %d want 200", resp.StatusCode)
	}
	// Case is NOT folded on the path (path segments are exact; hosts fold
	// because DNS does — /o/Acme is a miss, not acme).
	if resp, _ := e.urlReq(t, http.MethodGet, "", "/o/Acme/api/v1/health", ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("/o/Acme: got %d want 404 (exact path law)", resp.StatusCode)
	}
}

// --- 5: slug grammar + the space/project kind separation ------------------------------

// TestOrgsURLSlugGrammarAndReservedLabels pins the wire grammar the host
// seam consumes: the DNS-label laws and the reserved infra labels (an
// org can never own www/api/…, so a reserved host can never resolve).
func TestOrgsURLSlugGrammarAndReservedLabels(t *testing.T) {
	e := bootOrgURLEnv(t, "host")
	for slug, want := range map[string]int{
		"good-one":                   http.StatusCreated,
		"a":                          http.StatusCreated,
		"z9":                         http.StatusCreated,
		"acme--double":               http.StatusCreated,    // inner hyphens fold legally (DNS label law)
		"Acme":                       http.StatusBadRequest, // uppercase is not a DNS label
		"-acme":                      http.StatusBadRequest,
		"acme-":                      http.StatusBadRequest,
		"way-too-long-slug-for-orgs": http.StatusBadRequest, // > 20 chars
		"under_score":                http.StatusBadRequest,
		"api":                        http.StatusBadRequest, // reserved
		"www":                        http.StatusBadRequest, // reserved
		"status":                     http.StatusBadRequest, // reserved
	} {
		status, body := e.admin("POST", "/api/v1/admin/orgs", map[string]any{"slug": slug, "name": "G " + slug})
		if status != want {
			t.Errorf("create %q: got %d want %d (%v)", slug, status, want, body)
		}
	}
	// The reserved refusal is what keeps platform hosts platform: a
	// www.testorama.io request can never hit an org (no row can exist).
	if resp, _ := e.urlReq(t, http.MethodGet, "www."+urlSuffix, "/api/v1/health", ""); resp.StatusCode != http.StatusOK {
		t.Errorf("www host stays platform: got %d want 200", resp.StatusCode)
	}
}

// TestOrgsURLSlugKindSeparation pins the storage seam this URL layer
// consumes: space and project slug namespaces are SEPARATE — the same
// label can live in both, and ResolveSlug answers only its own kind.
func TestOrgsURLSlugKindSeparation(t *testing.T) {
	dir := t.TempDir()
	d, err := db.Open(t.Context(), "sqlite://"+filepath.Join(dir, "kind.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := d.EnsureDefaultOrg(t.Context()); err != nil {
		t.Fatal(err)
	}
	org := model.DefaultOrgID
	must := func(q string, args ...any) {
		if _, err := d.Write.ExecContext(t.Context(), d.Rebind(q), args...); err != nil {
			t.Fatalf("kind seed: %v", err)
		}
	}
	now := time.Now().UnixMilli()
	must(`INSERT INTO spaces (id, org_id, slug, name, created_at) VALUES ('spc_kind_space', ?, 'alpha', 'Alpha Space', ?)`, org, now)
	must(`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('pro_kind_proj', ?, 'beta', 'Beta Project', ?)`, org, now)

	store := orgs.NewStore(d)
	resolve := func(kind, slug string) (string, bool) {
		t.Helper()
		res, ok, err := store.ResolveSlug(t.Context(), org, kind, slug)
		if err != nil {
			t.Fatalf("resolve %s/%s: %v", kind, slug, err)
		}
		return res.EntityID, ok
	}
	if id, ok := resolve(orgs.KindSpace, "alpha"); !ok || id != "spc_kind_space" {
		t.Errorf("space alpha: got %q %v want spc_kind_space", id, ok)
	}
	if id, ok := resolve(orgs.KindProject, "beta"); !ok || id != "pro_kind_proj" {
		t.Errorf("project beta: got %q %v want pro_kind_proj", id, ok)
	}
	// The separation: each label misses in the OTHER kind's namespace.
	if _, ok := resolve(orgs.KindProject, "alpha"); ok {
		t.Error("project/alpha must not resolve — the space slug is a different namespace")
	}
	if _, ok := resolve(orgs.KindSpace, "beta"); ok {
		t.Error("space/beta must not resolve — the project slug is a different namespace")
	}
	// The unknown kind stays an error (the closed table), misses are misses.
	if _, _, err := store.ResolveSlug(t.Context(), org, "defect", "alpha"); err == nil {
		t.Error("unknown kind must error (the slug-bearing table set is closed)")
	}
	if _, ok := resolve(orgs.KindSpace, "ghost"); ok {
		t.Error("space ghost must miss")
	}
}

// --- 6: the config seam ---------------------------------------------------------------

// TestOrgsURLConfigKnobValidation pins the boot-loud config seam: the
// suffix must be a lowercase DNS host, the prefix a /-rooted single
// lowercase segment; the good shapes pass through normalized.
func TestOrgsURLConfigKnobValidation(t *testing.T) {
	t.Setenv("TESTORAMA_AUTH", "none")
	for _, suffix := range []string{"http://testorama.io", ".testorama.io", "testorama.io.", "a..b", "a b", "testorama.io:8443", "-lead.testorama.io"} {
		t.Setenv("TESTORAMA_ORG_HOST_SUFFIX", suffix)
		if _, err := config.FromEnv(); err == nil || !strings.Contains(err.Error(), "TESTORAMA_ORG_HOST_SUFFIX") {
			t.Errorf("suffix %q: got err=%v want the ORG_HOST_SUFFIX boot error", suffix, err)
		}
	}
	t.Setenv("TESTORAMA_ORG_HOST_SUFFIX", "") // isolate the prefix knob
	for _, prefix := range []string{"o", "/o/", "//o", "/", "/O", "/a/b", "/o x"} {
		t.Setenv("TESTORAMA_ORG_PATH_PREFIX", prefix)
		if _, err := config.FromEnv(); err == nil || !strings.Contains(err.Error(), "TESTORAMA_ORG_PATH_PREFIX") {
			t.Errorf("prefix %q: got err=%v want the ORG_PATH_PREFIX boot error", prefix, err)
		}
	}
	t.Setenv("TESTORAMA_ORG_HOST_SUFFIX", "Testorama.IO")
	t.Setenv("TESTORAMA_ORG_PATH_PREFIX", "/o")
	c, err := config.FromEnv()
	if err != nil {
		t.Fatalf("good knobs: %v", err)
	}
	if c.OrgHostSuffix != "testorama.io" {
		t.Errorf("suffix fold: got %q want testorama.io", c.OrgHostSuffix)
	}
	if c.OrgPathPrefix != "/o" {
		t.Errorf("prefix: got %q want /o", c.OrgPathPrefix)
	}
}
