# Block 4 evidence digest — Security (adversarial)

Orchestrator lane, read-only over internal/ + docs/ + archive/. Fable
judges THIS document; every claim cites file:line (HEAD-of-lane
accurate). Verbatim excerpts are the guards themselves.

---

## 1. AUTH

### 1.1 Credential kinds and resolution order

Four lanes, fixed order in `resolvePrincipal`
(internal/auth/middleware.go:377-470): admin token (constant-time
digest compare) → session bearer → API key → OIDC RS bearer. Modes:
`none` (loopback only) / `single-admin` / `keys` default
(middleware.go:14-18).

```go
// middleware.go:407-410 — admin lane
if len(m.cfg.AdminHash) > 0 && ConstantTimeEqual(DigestToken(token), m.cfg.AdminHash) {
    return adminPrincipal(KindAdmin)
}
```

- Tokens: `tor_` + 43 base62 ≈ 256 bits, unbiased rejection sampling
  (key.go:27-46); at rest `sha256(pepper||token)` for keys/sessions/
  PATs (key.go:78-84), `sha256(token)` for admin (key.go:88-91);
  pepper unset → ephemeral random + loud warning (middleware_auth.go:113-122).
  Keys never in query strings — pre-auth 400 (principal.go:246-258).
- Cookie lane resolves through the SESSION store only; the principal
  is COPIED — a sticky `ViaCookie` would leak through the user
  store's shared `*Principal` cache (middleware.go:391-411).
- Unknown bearer + OIDC on → RFC 6750 `invalid_token`; failure detail
  in the log, never the 401 (middleware.go:446-461).

### 1.2 Principal kinds and the scope model

Kinds admin/key/user/anonymous (principal.go:15-20). Post-RBAC NO
user principal is unrestricted: `AllProjects` (principal.go:91-98) is
`p.Kind != KindUser && len(p.Projects) == 0` — "a role-less USER has
an empty project list that means NO projects … the instance flag
opens the operations plane, never content".

```go
// scope.go:120-128 — Grants (held scope covers required)
func (s Scope) Grants(required Scope) bool {
	resOK := s.Resource == "*" || s.Resource == required.Resource
	if !resOK && required.Action == "read" && s.Resource == "read" && !adminResources[required.Resource] {
		resOK = true // read:* grants X:read for non-admin X
	}
	actOK := s.Action == "*" || s.Action == required.Action
	return resOK && actOK
}
```

- `adminResources` (scope.go:87-99): keys/settings/audit/config/
  plugins/users/groups/notify/virtual-projects/spaces/usage/orgs/
  org-settings — `read:*` never unlocks these.
- `globalOnlyScopes` (scope.go:110-114): e.g. `projects:write` — a
  PAT self-mint beyond the minter is refused.
- Content ladder viewer<developer<maintainer<admin/owner; org admin
  CONTENT-BLIND by user ruling (scope.go:259-388). `GrantsIn(project,
  scope)` (principal.go:137-155): org bundle UNION per-project
  override, member-access check embedded. `GovGrants`
  (principal.go:163-183): plane-pure for users — content stars never
  open member/group management. Star gate (middleware.go:335-370): a
  `*` without plane reach 403s on KindGlobal routes.

### 1.3 The middleware chain — one enforcement point

Chain: `securityHeaders → contentDomain → cors → errors → orgURL →
versioning → authed → orgCheck → mux` (server.go:550). The auth
middleware is "the ONLY scope-check point (handlers stay
scope-free)" (middleware.go:127-129), wrapping INSIDE versioning.

`Wrap` order (middleware.go:150-375): route-table match — unknown API
path = uniform 404, no tree leak (:166-171) → public routes →
pre-auth per-IP bucket (:177-190; 64K-bucket cap + shared overflow +
amortized sweep, ratelimit.go:118-180) → principal → Origin gate on
cookie-authenticated writes (:203-220) → org resolution (:221-266)
→ per-key/USER rate caps (:268-287) → virtual-project resolution,
fail-closed (:289-312) → project isolation (:314-321) → scope check
(:323-362) → `WithPrincipal(WithOrg(...))` stamp (:373).

The no-leak 404 grammar — "no access" and "does not exist"
byte-identical:

```go
// middleware.go:776-783
func writeNoLeakProject(w http.ResponseWriter, project string) {
	// Byte-identical to the ingest service's genuine unknown-project 404 -
	// "no access" and "does not exist" are indistinguishable (spec 08).
	writeAuthErr(w, http.StatusNotFound, "project-not-found",
		"project "+strconv.Quote(project)+" does not exist", ...)
```

Cross-org naming a foreign-org project gets this same 404
(middleware.go:248-255), as do upload batches, SSE topics and suggest
params via `orgGate` (:562-580). SSE admission (:537-648): scoped
keys may subscribe explicit `project.<id>` topics ONLY — `*` alone,
mixed, blank, and absent topics-parameter all 403; `testRun.<id>`
topics denied to scoped keys entirely, no existence oracle
(:596-615). Every 403 audited with principal + tenant, method+path
ONLY — never the query string (`denyAudit` :745-775).

### 1.4 Login limiter + SSO/OIDC

- Three limiters, all 10/min, FAILURE-only + RESET-on-success
  (routes_users.go:90-262): per-IP (trusted-proxy-aware),
  per-ACCOUNT (lowercased login, length-capped 128 — no
  account-existence oracle), per-ORG (hinted slug). Audit-fixes-4
  finding 8: "the correct password is never refused".
- Login failure uniformity: unknown login, wrong org, disabled user,
  unset password, suspended membership — all `(nil,nil)` with one
  bcrypt-cost timing dummy each (sessions.go:160-206); no
  enumeration oracle. Sessions: 30d TTL, hashed like keys; revoke =
  row delete; bearer-delivery idles out after 30min (sessions.go:23-49).
- OIDC RP (oidc.go): PKCE + state; pending-flow caps (:133-151);
  discovery issuer-mismatch refusal (:250-273); outbound redirects
  same-host, no downgrade, ≤3 hops (:212-228); strict email_verified
  default, opt-in only for a MISSING claim (:96-107). RS lane
  (oidc_rs.go): asymmetric algs only — `none` and crit refused
  (:90-96); explicit clock leeway.
- Session cookie `__Host-session`; the ONE strict Origin law shared
  by middleware, login delivery, SSO and MCP fallbacks
  (`CookieOriginAllowed` middleware.go:691-722) — "SameSite alone is
  never the answer (all subdomains of one registrable domain are one
  site)". `ProxyTrust` (proxy.go:21-70): X-Forwarded-For NEVER
  honored unless the peer matches an operator CIDR; fail-closed reload.

---

## 2. ORGS / SPACES

### 2.1 The org stamping law

Org resolved BEFORE any handler query, in the middleware, never
per-handler (middleware.go:221-266; `s.org(r)` middleware_auth.go:214-221).
Store failure fails CLOSED (503, never a guess, :256-262). `""` =
instance scope (operator principals only). Every org-scoped query
composes:

```go
// internal/query/service.go:3047-3054
func orgEq(org, alias string) string {
	if org == "" { return "" }
	return " AND " + alias + ".org_id = ?"
}
```

The orgs package takes org ids as REQUIRED arguments — "no function
defaults to the schema's default-org literal"; `EnsureDefaultOrg` is
the only literal writer (orgs.go:17-24).

### 2.2 Space scoping

Spaces are org-owned containers (org-stamped at create,
`model.IDKind(org) != model.PrefixOrg` → refusal, spaces.go:85-102).
Effective roles: explicit project grant beats inherited space grant,
resolved in users.go `EffectiveAccess` (spaces.go:13-19). The org
pre-check (`s.users.GetSpace(s.org(r), id)`) rides every lane — the
7 sink lanes missing it were audit-fixes-3 finding 1.

### 2.3 Cross-org 404 grammar + virtual projects

- Foreign-org probe → `ErrOrgNotFound` "same shape as an unknown id:
  no existence oracle" (orgs.go:37-39).
- Virtual projects: access = ≥1 member, else the same no-leak 404
  (`virtualAccess` middleware.go:894-899); read-only surface
  allowlist (`VirtualSurfaceAllowed` middleware.go:857-871); every
  write or real-owned surface → 400 `virtual-project-readonly`.
- Fail-closed on store errors (audit-fixes-3 finding 6): resolver
  error → 503, "the unresolved id is NEVER treated as a real
  project" (middleware.go:296-297, 882-892).
- Org deletion: refuse-don't-migrate census walking the LIVE schema
  catalog for every org_id FK table (orgs.go:331-446) + FK backstop
  → honest 409; last org undeletable; reserved subdomain labels
  unclaimable (orgs.go:70-105); slug/host rename = current-owner-
  wins redirect pruning, in-transaction (orgs.go:253-296).

---

## 3. SSRF

### 3.1 netguard (internal/netguard/netguard.go)

Default-deny private destinations: deny4/deny6 CIDR sets (:142-181)
covering loopback, RFC1918, CGNAT 100.64/10, link-local
(169.254.169.254 metadata), ULA, multicast/reserved, 0.0.0.0/8;
IPv4-in-IPv6 embeddings (mapped/6to4/Teredo/NAT64) decoded and
payload-checked (:183-235).

The TOCTOU closer — resolve → check EVERY address → dial the CHECKED
literal:

```go
// netguard.go:282-319 (excerpt)
ips, rerr := g.opts.Resolver.LookupNetIP(ctx, host)
if rerr != nil || len(ips) == 0 {
    return nil, &RefusedError{Kind: KindUnresolvable, Host: host}
}
for _, ip := range ips {
    if cerr := g.CheckIP(ip); cerr != nil { return nil, cerr }
}
for _, ip := range ips {   // dial by literal — no resolver between
    conn, derr := g.dialer().DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
```

Redirects: same host AND port (default ports normalized), no
https→http downgrade, ≤5 hops (:327-363). Transport pins `Proxy: nil`
— env proxies would bypass the per-address checks (:365-374).
Adversarial tests script rebinding sequences via the injectable
Resolver (:35-50).

### 3.2 Consumers

- **Remote import** (routes_remoteimport.go): guard with
  `AllowPrivate: view.AllowPrivateHosts` (:481, :766); guarded client
  = netguard transport + same-host redirect policy + timeout
  (`guardedImportClient` :294-308). Credentials ride a tripper safe
  cross-redirect because netguard guarantees same-host (:276-292).
- **Schedules** (routes_schedules.go:585-597): absolute http(s) parse
  + `guard.CheckHost` pre-check at arm/fire time; "the job's guarded
  client re-checks at dial time".
- **Tracker egress** (tracker/client.go:54-71): netguard is OPT-IN
  (`trackers.netguard`, plane.go:97) — default UNGUARDED to keep
  on-prem Jira Data Center reachable. ⚠ §8.1.
- **Snapshot import** (snapshot/import.go): guarded (audit-fixes-2
  HIGH closed the unguarded lane). OIDC issuer calls: own redirect
  policy (oidc.go:212-228). CLI `full/urlsource.go:78` uses
  `AllowPrivate: true` — local tool, not a server surface.
### 3.3 Webhook surfaces (inbound)

- **Tracker webhook** (tracker/webhook.go): public mount, HMAC-SHA256
  over the RAW body, `X-Hub-Signature-256`, `hmac.Equal`
  constant-time (:41-61); per-source-IP flood limiter BEFORE the body
  read (plane.go:106-108). "signature IS the auth".
- **Notify**: no HTTP egress today — channels are plugin ids (email
  today); recipients carry a write-time injection gate refusing
  C0/C1, NEL, U+2028/9 and ALL whitespace, "whatever the channel"
  (validate.go:104-130).

---

## 4. CSP + USER CONTENT

### 4.1 Header assembly

Global headers middleware (middleware_headers.go): HSTS/nosniff;
"the per-route documents keep CSP ownership" (:11). Shell baseline
(routes_ui.go:171-175):

```go
const uiBaseCSP = "default-src 'self'; img-src 'self' data: blob:; font-src 'self' data:; " +
	"style-src 'self' 'unsafe-inline'; script-src 'self'; " +
	"connect-src 'self'; frame-src 'self' blob:; frame-ancestors 'self'; " +
	"base-uri 'none'; form-action 'self'"
```

Parameterized re-render for analytics + content-domain extras, with a
drift test pinning `uiBaseCSPWith("'self'","'self'") == uiBaseCSP`
(:178-210). Report shell: per-request 128-bit nonce for script-src
(routes_reports.go:786-803). Comments, synthesized files, artifacts:
`default-src 'none'` (routes_comments.go:260;
routes_reports.go:562/893/964; routes_artifacts.go:265). Content
types from a strict suffix allowlist (routes_ui.go:284-312;
unknown → octet-stream download).

### 4.2 Attachment serving (two-class law)

Text artifacts ALWAYS served `text/plain` — stored mime forced at
write too; "both layers, one law" — stored XSS
(routes_artifacts.go:214-254). Attachments: allowlisted inline types
with the SVG pin — "SVG is the one inline-allowed type that can carry
script … the response carries a script-blocking CSP"
(`attachmentInlineCSP` routes_reports.go:962-969); everything else
`Content-Disposition: attachment` + `default-src 'none'`. /files
`serveType`: `.svg` NEVER inline (handlers.go:317-336); the `?type=`
hint only unlocks the strict image/video/zip allowlist —
`image/svg+xml` is NOT in it (`inlineAllowed` handlers.go:350-358).

Namespace allowlist (handlers.go:255-266): only `p/{project}/…`
(auth-isolated via `FilesRoute`, routes.go:745-756) and
content-addressed `blobs/{sha256}` (unguessable capability URLs);
`meta/` and `tus-staging/` refused byte-identically to a storage
miss. Authenticated user content NEVER cached: `private, no-store`
on /files, `private, no-cache` + ETag on mutable rows
(handlers.go:299-310, routes_artifacts.go:240-256).

### 4.3 User-content domain + offline export

User-content host (SaaS mode): separate domain for DOCUMENT-CAPABLE
bytes only. Signed URLs: HMAC over method+path+exp, `hmac.Equal`,
TTL enforced, fail-closed on every anomaly shape
(`verifyContentSignature` usercontent.go:346-368). GET/HEAD only;
generic 404s, no route oracle (:235-286); CORS only for the app's own
canonical origins — exact echo, never `*` (:307-331). "The SANDBOX,
not the origin, stays the render boundary" (routes_ui.go:183-189).

Offline export: static export served WITHOUT our CSP header — inline
boot script VALUES must be script-context-safe BY CONSTRUCTION:
uploader-controlled `build.name`/`executor.name`/`build.url`
marshaled with encoding/json HTML escaping; "Never relax that back
to fmt %q interpolation" (offline/export.go:88-101).

---

## 5. PLUGIN ISOLATION + MCP

### 5.1 Plugin contract

- Entrypoint: `./`-relative, clean, INSIDE the plugin dir, no `..`
  (manifest.go:234-246); symlinked entrypoints refused at EVERY
  spawn — "a re-pointable symlink is the cheap TOCTOU vector between
  digest read and exec" (host.go:302-310); optional sha256
  supply-chain pin (host.go:57, :268).
- Process isolation: own process group (`setpgid`, SIGKILL to the
  whole group — "children a plugin spawned must never outlive it",
  process_unix.go:6-29); clean-env subprocess (host.go:542).
- Scratch output = trust boundary, validated adversarially
  (scratch.go:1-33): flat regular files ONLY, no subdirectories, no
  symlinks ("a re-pointable path can escape the scratch root between
  validation and ingest"), size/count/total caps, schema check,
  checksum match; host-created scratch dir. Analytics plugin origins
  go through an ALLOWLIST before joining the CSP (plugin/analytics.go:9).

### 5.2 MCP tool authorization

Hosted `/mcp` executes tool calls through `selfClient` — an
in-process client replaying the call against the server's OWN root
handler with the /mcp caller's Bearer (bound AFTER the mount's auth
gate resolved the principal; clientapi.go:33-46):

```go
// internal/mcp/clientapi.go:56-64 (comment)
// ... no socket, no second service, and the /mcp caller's Bearer rides
// the request so the auth middleware resolves scopes per call — the
// exact REST enforcement, in-process. This keeps the slice-1 law: the
// MCP layer re-implements no scope logic and duplicates no business
// logic; the public API stays the single tool backend.
```

stdio transport pins one apiclient with one key at process start.
Response size capped (`apiclient.MaxResponseBytes`), APIError
envelope mapped verbatim (:104-121).

---

## 6. THE THREAT MODEL

There is NO standalone threat-model doc in docs/, DESIGN.md or
PRODUCT.md (grep for threat/attacker: nothing). The threat model
lives in the archived **add-security-gates** proposal
(archive/2026-11-11-add-security-gates/proposal.md) and was to ship
as a `security-audit` SKILL holding "the threat model and the
auth/web/dependency checklists" (proposal.md:111, :143-147).
**That skill does NOT exist in `.agents/skills/` today** (only
allure-parity + testorama-lane). ⚠ §8.2. Operative model:

- Attacker-controllable surface: "Most of what it renders is ingested
  test data (names, logs, traces, attachments, links)" (:24).
- Highest-impact risk: "a missing `org_id` predicate is valid code" —
  cross-tenant leakage scanners cannot find (:19).
- Token theft: localStorage sessions unfit for multi-org →
  `__Host-` httpOnly cookie + exact-Origin write check (:80-90);
  "{org}.testorama.io subdomains are one site" (:82).
- Supply chain: CVE/secret/SAST gates + pnpm 48h cooldown (USER
  RULING "48h is good") + onlyBuiltDependencies allowlist (:41-77).
- Third-party plugins = untrusted code; scratch output "validated
  like untrusted upload data" (scratch.go:8-9). SSRF: default-deny
  private destinations (netguard.go:5-15). SECURITY.md exists (root);
  scanners pinned (`just setup`).

---

## 7. PRIOR AUDITS — closure state

All waves archived; each proposal carries findings + regression tests.

- **add-audit-fixes-1** (runs 3/4): PAT mint ceiling flattening a
  project-admin wildcard into global-plane scopes (HIGH — closed:
  `globalOnlyScopes`); notify self-subscription unbounded audience
  (HIGH); cross-project prefill (MED) + tracker-preview defect
  disclosure (LOW).
- **add-audit-fixes-2** (run 5, first full-repo): tracker egress
  unguarded lane credentialed exfil via snapshot def (HIGH — closed);
  snapshot global-config scope bypass + id-upsert cross-project
  overwrite (HIGH/MED); reports-shell inline `</script>` breakout
  (MED — closed: json marshaling, export.go); standing-resolver
  boundary drop + triage prefill marker (MED).
- **add-audit-fixes-3** (run 7, orgs-era): spaces settings/role lanes
  missing org scoping (HIGH — 7 sinks closed); org-stamped usage:read
  whole-instance (MED); remote-import blobs under default org (MED);
  org root-plane org-blind (LOW); per-org login bucket never
  resetting (LOW — closed: reset-on-success); virtual resolve
  degraded to real-project (LOW — closed: fail-closed 503).
- **add-audit-fixes-4** (run 8): org-stamped settings:write key
  rotating the ADMIN TOKEN (HIGH — closed: instance-plane mutations
  need an instance-plane principal); user/group/project-role lanes
  org-blind (HIGH); audit list + key revoke org-blind (MED); tus
  collab attachment missing org_id (MED); TUI sparkline escape (MED);
  user principals uncapped (closed: middleware.go:268-287);
  serveFileBytes Cache-Control, X-Forwarded-Proto trust, Postgres
  rebind in DeleteOrg census (all closed).
- **add-security-gates** (SG-1): scanners (govulncheck, osv-scanner,
  gitleaks, semgrep, zizmor), tenancy matrix from mounted mux ∪
  openapi (`it_*_matrix_test.go`) + sensitivity guard proving the
  matrix can fail (tenancyguard.go), web hardening (cookie sessions,
  Origin check, safe URLs, user-content domain), link-template scheme
  allowlist, fuzz targets, SECURITY.md.
- **add-security-gates-sg2**: safeHref migration — every data-driven
  href/src through ONE helper (tab/CR/LF stripped BEFORE judging);
  eslint exceptions deleted. **add-security-invariants**: isolation
  + standing-filter sweeps, scope monotonicity property (PAT
  minting), ref-grammar property tests, hostile-snapshot corpus,
  browser security regressions. **add-audit-followups**: audit
  noise, finisher claim race, `Def(name)` lookups, Postgres rebind
  sweep.
- Runs 2-8 backlog fully closed per run-7/8 revalidation ("REJECTED
  all 19 prior confirmed records").

---

## 8. OPEN QUESTIONS — probe hardest (my pre-review)

1. **Tracker egress default UNGUARDED** (tracker/client.go:54-71).
   Netguard is opt-in (`trackers.netguard`); the default client has
   NO SSRF guard and only Go-default redirect following. Tracker defs
   need `tracker:write` (maintainer+ project role) — an org with
   self-serve projects hands a maintainer `BaseURL:
   http://169.254.169.254/…`; CallError excerpts echo 300 chars of
   response body (client.go:36-46). Was audit-fixes-2's "unguarded
   lane" fully closed, or only the snapshot-def-referenced lanes — and should the default flip?
2. **The threat-model skill never shipped** (§6). security-gates'
   `security-audit-skill` capability is archived but no such skill
   exists — the review law ("the existing fresh-context review loads
   the skill whenever a diff touches security-relevant paths")
   silently doesn't run. And `docs/how-to/` does not exist in the
   current tree though the proposal names `docs/how-to/
   security-scanning.md` — docs drift or dropped scope?
3. **`orgEq("")` = no predicate; background jobs have no request
   context.** Every path stamping `""` for a non-operator principal
   is a tenancy hole (the test-only bypass seam, tenancyguard.go,
   exists because this is THE sensitive seam). Audits 3/4 were both
   "org stamp inconsistently applied" classes — extinct, or just the
   found instances? The matrix covers ROUTES; schedules, tracker
   sync loops and notify digests run without a request — how is
   THEIR org stamped?
4. **`blobs/{sha256}` capability URLs: `files:read` with NO project
   isolation** (routes.go:745-756, handlers.go:255-266). Any
   principal with files:read on ANY project can fetch ANY blob whose
   hash it learns. Where do blob hashes appear outside authorized
   surfaces (logs, audit rows, error messages, report exports)?
5. **The offline export guarantee is one json-marshal call site**
   (export.go:88-101): uploader-controlled properties marshaled with
   HTML escaping into an un-CSP'd static shell — "no nonce CSP to
   fall back on". Any future ShellOptions field interpolated
   differently breaks it with no backstop. Also verify
   `documentCapableFile` (ref+hint) cannot be mismatched into serving
   a document-capable ref same-origin when the content plane is on.

Smaller, half-verified: (a) the three login limiters each ride their
own 64K-capped bucket map — a junk-login flood fills the ACCOUNT
limiter's keyspace; the shared-overflow bucket then pools ALL
unknown logins into one budget. Abuse shape? (b)
`validIssuerEndpoint` (oidc.go:314-322) checks scheme+host only —
discovery-supplied endpoints may carry query/userinfo shapes the
check tolerates; `wellKnownURL` (:234-247) drops query/userinfo
itself, but discovery-doc endpoint URLs are used verbatim.

---

*Sources: internal/auth, internal/orgs, internal/netguard,
internal/query/service.go, internal/server (files cited above),
internal/tracker, internal/notify/validate.go, internal/plugin,
internal/mcp, internal/offline/export.go, docs/, §7's proposals.*
