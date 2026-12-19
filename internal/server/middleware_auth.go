// Auth wiring (spec 08): builds the enforcement middleware, the key store,
// the settings-backed admin bootstrap, and mounts the chain so auth wraps
// INSIDE versioning (the version middleware consults the key pin before
// the scope check runs - resolution order: header > key pin > project
// default > latest, spec 10).
package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/query"
	"github.com/burgdev/testorama/internal/triage"
)

// Options tunes server construction (tests / cmd serve). Zero value = the
// plain New() behavior.
type Options struct {
	// Manager owns config precedence + hot reload; nil = static config
	// (limited() falls back to s.cfg).
	Manager *config.Manager
	// Triage overrides the triage settings (nil = LoadSettings from the
	// config dir + env; tests use this for fast poll intervals).
	Triage *triage.Settings
	// TriageCtx runs the triage outbox-consumer loop on this context
	// (nil = Background; tests cancel it to stop the loop deterministically).
	// The loop rides a context DERIVED from this one and the server's own
	// lifecycle (Server.lifecycleCtx): the caller's cancel ends the loop, and
	// so does Server.Close — which never cancels this context itself.
	TriageCtx context.Context
	// TrackerCtx runs the tracker plane loops (outbox tailer + job
	// worker) on this context (nil = Background; the same derivation and
	// the same rationale as TriageCtx).
	TrackerCtx context.Context
	// TrackerPoll overrides the tracker plane's pass interval (0 = 500ms;
	// tests shrink it for fast, deterministic queue drains).
	TrackerPoll time.Duration
	// JobsCtx runs the job registry loops (and the plugin plane and the
	// analytics forward loop) on this context (nil = Background; the same
	// derivation and the same test-lifecycle rationale as TriageCtx).
	JobsCtx context.Context
	// IPRatePerMin overrides the pre-auth per-IP rate cap for the auth
	// middleware (0 = default auth.DefaultIPPerMin; negative = off - tests
	// with busy poll loops).
	IPRatePerMin int
	// MCPSessionRatePerMin overrides the hosted /mcp plane's per-session
	// rate cap (<= 0 = default mcpPerMin, 240/min, fail-safe so no caller
	// can accidentally disable the protocol backstop; > 0 = custom cap for
	// deterministic rate-limit integration tests).
	MCPSessionRatePerMin int
	// MCPIdleTTL overrides the hosted /mcp plane's session idle TTL for the
	// session store AND the transport's own memory sweep alike (one TTL,
	// both sweepers; <= 0 = mcpserver.DefaultIdleTTL, 30m; > 0 = custom TTL
	// for deterministic sweep and expiry integration tests).
	MCPIdleTTL time.Duration
	// RemoteImportBatchFiles overrides the streaming batch file cap for
	// remote imports (<= 0 = default importfmt.DefaultStreamBatchFiles,
	// 256, fail-safe so a negative value can never activate
	// importfmt.StreamConfig.unbounded; > 0 = custom batch file count for
	// deterministic multi-batch failure integration tests).
	RemoteImportBatchFiles int
}

// initAuth resolves the auth mode, bootstraps the admin token, builds the
// key store + limiter and the single enforcement middleware.
func (s *Server) initAuth() {
	mode := s.cfg.AuthMode
	if mode == "" {
		// Hand-built Config (tests/dev); config.FromEnv fills the
		// production default "keys".
		mode = config.AuthNone
	}
	// Default org for EMPTY installs only (add-orgs-tenancy task 2.4):
	// the boot stamp before anything can write. The migration seeds the
	// row on fresh databases; this covers the empty-table edge. A
	// multi-org table is never re-defaulted.
	if err := s.db.EnsureDefaultOrg(context.Background()); err != nil {
		s.log.Error("orgs: default-org boot check failed", "err", err.Error())
	}
	s.settings = config.NewSettings(s.db, s.settingsAuditHook)
	s.initUserManagement()
	if mode == config.AuthNone {
		s.authmw = auth.NewMiddleware(auth.MiddlewareConfig{
			Mode: mode, Log: s.log, IPRatePerMin: s.opt.IPRatePerMin,
			TrustedProxies: s.trust,
			// Org resolution runs in EVERY mode (slice 2): the anonymous
			// principal is the operator, and project-bound routes still
			// resolve their org through the project chain.
			ResolveProjectOrg: s.db.ProjectOrg,
			// Run topics org-gate in every mode too (run-9 LOW): the
			// anonymous principal carries no org, so the gate is a no-op
			// there — wired for the same uniformity as the project chain.
			ResolveTestRunOrg: s.resolveTestRunOrg,
		})
		// HOST/ORIGIN GATE (fix-b4-musts B4-04): mode none's anonymous
		// admin answers everything, so the gate — not auth — carries the
		// network boundary: loopback hosts always; private IP literals
		// only under the insecure-bind opt-in (the demo's LAN shape,
		// TESTORAMA_ADDR=0.0.0.0 + TESTORAMA_AUTH_INSECURE_BIND); foreign
		// names never (DNS rebinding); forwarded headers refuse outright.
		s.originGate = auth.NewOriginGate(auth.OriginGateConfig{
			AllowPrivateHosts: s.cfg.InsecureBind,
			AllowedHosts:      s.cfg.AuthAllowedHosts,
			Log:               s.log,
		})
		return
	}

	digest, err := auth.BootstrapAdmin(context.Background(), s.cfg.AdminToken, s.settings,
		func(token string) {
			// Printed exactly once, at first boot (spec 08).
			fmt.Fprintf(os.Stderr, "testorama: bootstrap admin token (shown ONCE - store it now): %s\n", token)
			s.audit.Record(context.Background(), auth.AuditEntry{
				Actor: "system", Action: auth.AuditAdminBootstrap, Target: "auth.admin_token",
			})
		})
	if err != nil {
		// A failed bootstrap keeps auth strict: no admin principal, keys
		// still work. Loud, not fatal.
		s.log.Error("auth: admin bootstrap failed", "err", err.Error())
	}

	pepper := []byte(s.cfg.KeyPepper)
	if len(pepper) == 0 {
		// Ephemeral pepper: keys stop validating after a restart. Loud.
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err == nil {
			pepper = buf
			s.log.Warn("auth: ephemeral key pepper generated (keys will not survive a restart); set TESTORAMA_KEY_PEPPER or auth.key_pepper")
		}
	}
	s.keys = auth.NewKeyStore(s.db, pepper)
	s.sessions = auth.NewSessionStore(s.db, pepper, s.users, 0)
	// OIDC resource server (add-mcp-remote slice 2): ON only when the
	// operator configured issuer + audience (validated loudly at boot;
	// OFF is the default) — the middleware's LAST credential lane:
	// foreign-issuer access tokens validate against the issuer's JWKS
	// (or RFC 7662 introspection when a client id is set) and map onto
	// existing users. Boot-time knobs: restart applies. Constructed
	// AFTER the user store; discovery/JWKS fetch lazily on first use
	// (the login-plane provider's posture — a down issuer delays the
	// first token, never the boot).
	var mcprs *auth.OIDCResourceServer
	if s.cfg.MCPOIDCConfigured() {
		mcprs = auth.NewOIDCResourceServer(auth.OIDCRSConfig{
			IssuerURL: s.cfg.MCPOIDCIssuerURL,
			Audience:  s.cfg.MCPOIDCAudience,
			ClientID:  s.cfg.MCPOIDCClientID,
			Log:       s.log,
		}, s.users)
		s.log.Info("mcp oidc bearer auth active",
			"issuer", s.cfg.MCPOIDCIssuerURL, "audience", s.cfg.MCPOIDCAudience,
			"introspection_fallback", s.cfg.MCPOIDCClientID != "",
			"leeway", auth.OIDCRSDefaultLeeway.String())
	}
	// OIDC single sign-on (add-mcp-oidc): ON only when the operator
	// configured an issuer+client (validated loudly at boot; OFF is the
	// default) - the login door grows the SSO option and the /mcp mount
	// grows the session-cookie lane. Boot-time knobs: restart applies.
	if s.cfg.OIDCConfigured() {
		// The just-in-time provisioning policy (add-oidc-jit-provisioning,
		// design §2): compiled once here from the six keys — the map is
		// never parsed on the sign-in path — and carried on the provider
		// the callback already reaches through s.oidc. The boot validation
		// (config.validateOIDCProvisioning) refuses a malformed map before
		// any server is built; an embedder that skipped it gets PROVISIONING
		// off, loudly — never a half-read map — and the required-claim gate's
		// own verdict beside it (fix-oidc-gate-keeps-on: a restriction is
		// never switched off by another key's fault).
		prov, perr := auth.BuildOIDCProvisioning(s.cfg.OIDCAutoCreateUsers, s.cfg.OIDCRolesClaim,
			s.cfg.OIDCOrgRoleMap, s.cfg.OIDCDefaultRole, s.cfg.OIDCRequireClaim, s.cfg.OIDCTakeoverExisting)
		if perr != nil {
			// The builder's FALLBACK is mounted as returned: provisioning is
			// off, and the gate keeps its own verdict (on, closed or off).
			s.log.Error("oidc provisioning: the configuration did not validate — provisioning is OFF",
				"gate", prov.GateState(), "require_claim", prov.RequireClaim, "err", perr.Error())
		}
		// The flow state lives in the database (openspec
		// add-oidc-state-store): the store is built over the same pepper
		// the session and key hashes use — the verifier is sealed under
		// it — so every replica shares it (an unset pepper is ephemeral
		// and per process: a flow minted on one replica is refused on
		// another, the sessions' own law).
		s.oidc = auth.NewOIDCProvider(auth.OIDCConfig{
			IssuerURL: s.cfg.OIDCIssuerURL,
			ClientID:  s.cfg.OIDCClientID,
			Scopes:    s.cfg.OIDCScopes,
			// Fix round finding 2: the verified-email default is strict -
			// the opt-in only relaxes a MISSING claim, never an explicit
			// false, and the boot line records that it is on.
			AllowMissingEmailVerified: s.cfg.OIDCAllowMissingEmailVerified,
			Provisioning:              prov,
			Log:                       s.log,
		}, auth.NewOIDCStateStore(s.db, pepper))
		// The gate's state rides the boot line at EVERY boot
		// (fix-oidc-gate-keeps-on): under a well-formed map no error line
		// fires, so a CLOSED gate — a value or claim name past its shape at
		// a policy built without the validation — is named nowhere else.
		s.log.Info("oidc login active",
			"issuer", s.cfg.OIDCIssuerURL, "client", s.cfg.OIDCClientID,
			"state_store", "database", "verifier", "sealed",
			"allow_missing_email_verified", s.cfg.OIDCAllowMissingEmailVerified,
			"auto_create_users", prov.AutoCreate, "roles_claim", prov.RolesClaim,
			"role_map_entries", len(prov.Roles), "default_role", prov.EffectiveDefaultRole(),
			"require_claim", prov.RequireClaim, "require_claim_gate", prov.GateState(), "takeover_existing", prov.TakeoverExisting)
		if prov.SyncOn() {
			// The operator's one warning, at every boot (design §6): the
			// map's reach — the accounts the creation made at once, every
			// other account only under the take-over key.
			s.log.Warn("oidc role sync on: it applies at every sign-in to the accounts just-in-time creation made, and to every other account only under oidc_takeover_existing (named in the audit, not changed, without it)",
				"claim", prov.RolesClaim, "patterns", strings.Join(prov.Roles.Patterns(), ","),
				"takeover_existing", prov.TakeoverExisting)
		}
	}
	s.authmw = auth.NewMiddleware(auth.MiddlewareConfig{
		Mode:                  mode,
		AdminHash:             digest,
		Store:                 s.keys,
		Sessions:              s.sessions,             // login lane (add-user-management)
		OIDCBearer:            mcprs,                  // resource-server lane (add-mcp-remote slice 2)
		SessionCookie:         auth.HostSessionCookie, // browser cookie lane (add-security-gates 8.8)
		UIOrigins:             s.browser.list,         // strict Origin-check allowlist (8.9/8.10)
		Limiter:               auth.NewRateLimiter(s.cfg.RateIngestPerMin, s.cfg.RateReadPerMin),
		AnonymousRead:         s.cfg.AnonymousRead,
		ResolveUploadProject:  s.resolveUploadProject,
		ResolveVirtualProject: s.resolveVirtualMembers, // virtual ids (add-virtual-projects)
		ResolveProjectOrg:     s.db.ProjectOrg,         // org resolution: the project chain (add-orgs-tenancy slice 2)
		ResolveTestRunOrg:     s.resolveTestRunOrg,     // run topics: testRun→org (run-9, fix-audit-run9)
		IPRatePerMin:          s.opt.IPRatePerMin,
		TrustedProxies:        s.trust,
		Log:                   s.log,
		DenyAudit:             s.audit, // authz-deny rows (add-security-gates 6.5)
	})
}

// initUserManagement builds the user-management stores (add-user-
// management). The USER store exists in every mode (the admin surface
// works even in none mode); the SESSION store - the login lane - only
// outside none mode (a minted token would be inert there: the none-mode
// middleware short-circuits to the anonymous admin principal before any
// token work, so refusing login is the honest behavior).
func (s *Server) initUserManagement() {
	s.users = auth.NewUserStore(s.db)
	// Standing predicates validate as RSQL at write time - a malformed
	// boundary must fail HERE, never as a 500 on every read once the
	// visibility slice enforces it.
	s.users.ValidateFilter = func(f string) error {
		if _, err := query.ParseFilter(f); err != nil {
			return err
		}
		return nil
	}
	s.loginLimiter = auth.NewIPRateLimiter(loginPerMin)
	// Per-ACCOUNT cap (run-3 fix): the per-IP limiter alone lets IPv6
	// address rotation mint a fresh 10/min guessing budget per address;
	// the account-side bucket keeps the brute-force bound attached to the
	// LOGIN being guessed (the same object semantics - keyed by the
	// lowercased login string, bounded by the limiter's cardinality cap).
	// FAIL-OPEN at the map cap (fix-b4-musts B4-01, fable design item 4):
	// the shared overflow bucket that bounds address floods must never
	// pool every untracked account into one budget 64K junk logins can
	// drain — unseen keys at the cap neither block nor consume.
	s.accountLimiter = auth.NewIPRateLimiterFailOpen(loginPerMin)
	// Per-ORG login cap (slice 2 no-enumeration): the org hint's failure
	// budget — keyed by the hinted slug, existing or not.
	s.orgLimiter = auth.NewIPRateLimiter(loginPerMin)
	// The proven-(account, ip-prefix) pair memory (B4-01 item 4): written
	// on every successful login, read by the pre-credential block check.
	s.knownGood = map[string]time.Time{}
}

// clientIP resolves the request's client IP: the peer address, or the
// X-Forwarded-For client when the peer is a trusted proxy (add-tls).
// Nil trust (the default) keeps the peer exactly as before the knob.
func (s *Server) clientIP(r *http.Request) string {
	return s.trust.ClientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For"))
}

// org resolves the request's TENANT from the auth middleware's stamp
// (add-orgs-tenancy slice 2): the principal's org (session membership /
// PAT org) or the project's org on project-bound routes — resolved
// BEFORE any query runs, never per-handler. "" is the instance scope
// (the operator principal on a non-project surface). Every org-scoped
// service call takes this value as its required org argument.
func (s *Server) org(r *http.Request) string {
	return auth.OrgFromContext(r.Context())
}

// settingsAuditHook bridges settings changes into the audit writer.
func (s *Server) settingsAuditHook(actor, action, target, ip string, before, after any) {
	s.audit.Record(context.Background(), auth.AuditEntry{
		Actor: actor, Action: action, Target: target, Before: before, After: after, SourceIP: ip,
	})
}

// resolveUploadProject maps a batch id to its project for the middleware's
// project isolation on GET /api/v1/uploads/{id} (hand SQL - core data-plane
// table, not part of the sqlc keys/settings pilot).
func (s *Server) resolveUploadProject(ctx context.Context, id string) (string, bool) {
	var project string
	err := s.db.Read.QueryRowContext(ctx,
		s.db.Rebind("SELECT project_id FROM upload_batches WHERE id = ?"), id).Scan(&project)
	if err != nil {
		return "", false
	}
	return project, true
}

// authed wraps the mux with the enforcement middleware.
func (s *Server) authed(h http.Handler) http.Handler {
	if s.authmw == nil {
		return h
	}
	return s.authmw.Wrap(h)
}

// keyPin resolves the request key's pinned API version for the versioning
// middleware ("" = no usable key / no pin). Revocation is immediate: the
// store cache drops revoked keys, so the pin vanishes with them.
func (s *Server) keyPin(r *http.Request) string {
	if s.keys == nil {
		return ""
	}
	return s.keys.PinnedVersion(auth.TokenFromRequest(r))
}

// limits reads the hot-reloadable upload limits through the manager when
// one is wired (config reload applies limits live; spec 09 hot reload).
func (s *Server) limits() config.Limits {
	if s.cfgMgr != nil {
		return s.cfgMgr.Effective().Limits
	}
	return s.cfg.Limits
}

// orgOrDefault normalizes the operator's instance scope for org-owning
// writes (groups, spaces): until the root plane (slice 3) grows explicit
// org addressing, the operator keys the default org — the same law as
// user/key/project create.
func orgOrDefault(org string) string {
	if org == "" {
		return model.DefaultOrgID
	}
	return org
}

// resolveTestRunOrg resolves a testRun id to its owning org for the
// SSE testRun.<id> topic gate (run-9 LOW, fix-audit-run9 — the
// db.ProjectOrg contract for runs): ok=false with a nil error = the
// run does not exist; a non-nil error is a store failure the
// middleware fails CLOSED on (503, never a guessed open).
func (s *Server) resolveTestRunOrg(ctx context.Context, run string) (string, bool, error) {
	var org string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT org_id FROM testruns WHERE id = ?`), run).Scan(&org)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return org, true, nil
}
