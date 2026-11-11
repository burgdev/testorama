# Proposal: add-audit-fixes-4 (run-8 orgs-audit wave)

## Why

Run-8 closure audit (snapshot 77aa735e+delta, content-hash censused vs run-7,
run_status complete, validator PASS 18 records). It closed add-audit-fixes-3's
task-9 residuals: both Phase-5-pending MEDs fully verified with fresh
reproduction, the final-clean critic ran clean (round 2 stop:true), and all 6
run-7 findings reconfirmed. It confirmed 7 NEW findings — a coherent family:
org-stamp enforcement inconsistently applied across lanes. Read-only
artifacts: `/home/tobias/git/burgdev/audit-runner/out/run-8/`.

## The 7 new confirmed

1. **HIGH global-settings-lanes-ignore-key-org-stamp** —
   `internal/server/routes_admin.go:185/:204` (handleSettingsSet →
   SetAdminToken), `internal/config/settings.go:171`. An org-stamped
   `settings:write` key rotated the instance `auth.admin_token` and the NEW
   token authenticated as instance admin. Fix: instance-plane mutations
   require an instance-plane principal (bootstrap token / instance_admin /
   unstamped operator key); reject org-stamped callers at handleSettingsSet
   AND the export/import lanes. Regression: org-stamped key cannot rotate or
   read instance settings.
2. **HIGH user-group-project-role-lanes-org-blind** —
   `internal/server/routes_users.go:991/:1016` (UserRoleSet/Clear),
   `:1191/:1216` (GroupRoleSet/Clear); store `internal/auth/users.go:1103/
   :1128/:1152/:1178`. Org-B credential granted/revoked org-A users'/groups'
   project roles (200/204 verified; control lanes 404). Fix: resolve the
   target user/group inside the caller's org first (GetUserInOrg/
   GetGroup(s.org(r), id)), foreign = no-leak 404; add the caller-org
   predicate to the four store methods.
3. **MED admin-audit-list-ignores-key-org-stamp** —
   `routes_admin.go:275/:287`, `internal/auth/audit.go:144`,
   `internal/db/queries/settings.sql.go:76` (ListAudit has no WHERE). The
   audit WRITE path is org-blind too (AuditEntry carries no org). Fix: thread
   the actor's org into AuditEntry at write time; filter ListAudit by
   caller org for org-bound principals (instance plane keeps the whole
   stream).
4. **MED admin-key-revoke-ignores-key-org-stamp** — `routes_admin.go:146/
   :151`, `internal/auth/store.go:223` — RevokeAPIKey by id alone; org-A
   `keys:write` revoked org-B's key (verified; victim 401 after). Fix:
   resolve within caller's org (Get already returns the row), or
   `AND org_id = ?` in the revoke.
5. **MED tus-collab-attachment-ref-insert-omits-org-id** —
   `internal/server/tus.go:858-864`, `internal/query/collab.go:195-199`:
   both INSERTTs omit org_id while holding the correct org → default-org
   stamp → GC mark scan never marks the owning-org pair → sweep DELETES the
   LIVE foreign-org blob (silent data loss, reproduced); quota joins find
   no ledger row (unmetered). Fix: add org_id to both INSERTTs (org already
   in scope); regression: non-default-org attachment survives the sweep and
   is metered.
6. **MED tui-sparkline-last-title-unsanitized-escape-injection** —
   `internal/tui/render.go:448-451` (sparkline `last: %s` caption),
   `internal/tui/view.go:1986-1991`; producer `internal/query/dashboards.
   go:1309` (TrendPoint.Title from uploader-controlled testruns.title).
   OSC/CSI payload reached the bubbletea output buffer raw (verified); the
   run-5 sanitize law covers every OTHER render path. Fix: wrap last.Title
   in sanitizeText (+ truncate gates); regression: OSC/CSI payload in the
   newest run's title never reaches the buffer raw.
7. **LOW per-key-rate-caps-key-kind-only** — `internal/auth/middleware.go`:
   per-key rate caps apply to key-kind principals only; user-session lanes
   uncapped. Fix: apply the same caps to user principals on the lanes that
   are key-equivalent.

## The 4 needs-validation — ORCHESTRATOR-ADJUDICATED (all four converted to
confirmed; the auditor's blockers resolve under the repo's own laws)

8. **login-limiter-per-ip-bucket-refuses-correct-password** —
   `routes_users.go:90/:97`: the per-IP bucket consumes pre-credential on
   every attempt (1 correct + 9 failures → correct password 429, verified).
   ADJUDICATION: confirmed — the account lane's fail-only law is the stated
   code intent and run-7's org-hint fix (finding 5, in flight) is the same
   class. Fix: failure-only consumption + reset-on-success for the per-IP
   bucket (brute-force bound preserved: failures still consume).
9. **serveFileBytes-missing-cache-control** — `internal/server/handlers.
   go:271` + the stale comment at `middleware_headers.go:82`: no
   Cache-Control/ETag on authenticated `/files/{ref}`. ADJUDICATION:
   confirmed as hardening — `Cache-Control: private, no-store` is correct
   under every deployment shape (the serveAttachmentRow class); fix the
   stale comment too.
10. **redirectScheme-untrusted-x-forwarded-proto** —
    `middleware_orgurl.go:346-348/:598-605`: scheme honored from ANY peer.
    ADJUDICATION: confirmed — the codebase's own TRUSTED_PROXIES law gates
    X-Forwarded-For; the scheme header must follow the same gate (parse
    leftmost, multi-value falls back to r.TLS).
11. **delete-org-census-unrebound-placeholder** — `internal/orgs/orgs.
    go:362-363`: census query executed WITHOUT s.d.Rebind → Postgres 42601
    → DeleteOrg entirely unavailable on PG (fail-closed). ADJUDICATION:
    confirmed — the AST probe flags exactly this site; the in-repo rebind
    sweep law (it_postgres_rebind_sweep_test.go) covers internal/triage
    only. Fix: wrap with Rebind + EXTEND THE SWEEP to internal/orgs (+
    repo-wide if cheap) so the class stays closed.

## Systemic: the ORG-STAMP ENFORCEMENT SWEEP (auditor recommendation)

The family (ignore-key-org-stamp x4, org-blind lanes x2, omitted-org-id
inserts x2) is the same class shape as the project-isolation family the
sweeps already cover. Add a sweep: for every lane carrying a key/org stamp
(admin planes, global settings, user/group roles, spaces, audit, key
revoke, tus/import inserts), assert the stamp is enforced — the route-table
inventory + a cross-org probe battery, wired into the tenancy sweep.

## Impact

Security-critical: tenancy boundaries, credential integrity, availability,
terminal injection. Adversarial regressions per finding (the run-8
reproductions are the templates). Zones overlap the live audit-fixes-3 lane
(routes_users, middleware, spaces) — this change dispatches ONLY after that
lane hands off; the TUI escape (finding 6) may land in a parallel micro-lane
(internal/tui is free).

## Fix-round continuation (review MUST-1): the DECLARED-OPEN wave closed

Task 12 shipped the route-table inventory with the config-family lanes
DECLARED OPEN ("next wave"). The review's MUST-1 closes that gap in this
change — no new finding numbers, one law extended to the whole class:

- **Instance-plane gates** (`instancePlaneGate`, the finding-1 helper):
  `admin/config/status` + `admin/config/reload`, the global
  `admin/triage/resolution-policy` pair, the whole `config/vars` +
  `config/links` families (incl. preview), the global
  `config/requirements-sources` + `config/milestone-sources` planes, the
  notifications ADMIN plane (5 lanes — every org's subscription rows),
  the plugin registry + credential lanes (10 — register/verify/token
  mint+revoke included), and `GET /api/v1/status`. Every org-stamped
  narrow delegation gets the uniform `instance-plane-only` 403 before
  any body parse or wiring check; the battery probes every lane
  (byte-shape identity against the settings gate, DB honesty, operator
  + instance_admin controls).
- **/status SHAPE DECISION**: the payload is instance observability
  (config drift, plugin health, the INSTANCE-WIDE storage-usage ledger
  view — every org's bytes mixed); no org-scoped carve-out exists that
  does not leak cross-tenant usage, so the lane is instance-plane.
  Org-bound principals keep their own view on the org-stamped usage
  surface (`admin/usage?scope=org`); the SPA hides the version line
  silently on refusal.
- **Tracker family**: the CRUD lanes were already org-store scoped
  (the store predicates the caller org); the fix closes the preview's
  by-name lookup — `Def(name)` walked the whole instance's merged
  layer, making a foreign org's tracker config (base URL, templates,
  labels) previewable by name. The lookup now resolves
  `Effective(caller org)`; the file layer stays visible exactly as the
  list lane shows it.
- **Analytics lanes are PROVEN NON-TENANT** (deliberately NOT gated): the
  TUI plane rides `results:read` — the same session/PAT the TUI holds,
  org-bound in every org-mode deployment (the add-pluggable-analytics
  ruling: no new scope). The enforcement is the payload law: the active
  check answers exactly `{active, provider, errors}` (no org dimension,
  byte-identical per principal — probed), and the event lane forwards
  the closed grammar only (the DATA-CONTENT BAN).
- **Inventory law hardened**: `TestOrgStampLaneInventory` now REFUSES the
  `open` disposition outright — a lane whose scope a narrow key can
  hold must be gated, org-scoped, or proven non-tenant with a payload
  law the battery pins; every disposition must name its enforcement.
- **Known interaction**: `handleKeyCreate` clamps operator mints to the
  DEFAULT org ("until the root plane, slice 3") — so NO operator-minted
  key reaches the instance planes above; only the operator token and
  instance_admin principals do. The scope-posture tests that pinned
  "explicit narrow key unlocks the admin plane" (obs /status, notify
  admin, plugins, requirement-sources global) were flipped to the new
  law with operator controls.
