# Tasks: add-rbac-model

## 1. Schema (fresh-schema law: base migrations, no deltas)

- [x] 1.1 org_members(user_id, org_id, role, created_at) table in the
      base chain; UNIQUE(user_id, org_id); role CHECK in (owner, admin,
      maintainer, developer, viewer); users.org_id stays as the
      default-org pointer (FK to orgs)
- [x] 1.2 users.is_admin renamed instance_admin (same behavior, honest
      name; every reference updated — wire mirrors `is_admin`/
      `global_admin` stay deprecated until the web lane migrates)
- [x] 1.3 org settings: sharing.public (default off) rides the org
      settings surface (org_settings KV in the base chain; the route
      surface ships with orgs slice 3 — absence IS off, pinned)
- [x] 1.4 The seed/boot path: the first user of an EMPTY install =
      instance_admin + org_members(owner) of the default org; the
      stamp/bootstrap test pins it (auth installFirstUser helper +
      server TestFirstUserBootstrap)
- [x] 1.5 Migration-stamp gates extended: every membership row's role
      is valid (CHECK probes incl. the editor refusal); no user without
      a membership row in its home org (the uncovered-users invariant
      query)

## 2. Role model + resolution (internal/auth)

- [x] 2.1 OrgRole type + the five roles; ProjectRole mapping
      (viewer→Viewer, editor→Developer, maintainer→Maintainer, admin
      folds to org governance, service stays scope-based)
- [x] 2.2 Effective role = max(org role, project override); scope-set
      derivation per effective role (today's RoleScopes tables
      reconciled: editor renamed developer)
- [x] 2.3 BypassesStandingFilters: maintainer/owner (admin folds per
      the content-blind ruling); a content-blind org admin NEVER
      bypasses
- [x] 2.4 The governance/content split enforced: org-admin scope set
      covers members/groups/org-settings ONLY (no project routes, no
      test content reads)

## 3. Middleware + login (internal/server)

- [x] 3.1 The org resolution middleware resolves the principal's
      membership role and stamps it on the context before any handler
      (Principal.OrgRole via the session resolution + its TTL cache)
- [x] 3.2 Login: a wrong-org or disabled membership fails
      byte-identically to no-such-user (timing + body)
- [x] 3.3 The route-table-driven isolation sweep gains role columns:
      per role, which routes answer 200 (viewer read-set, developer
      write-set, maintainer settings-set, admin governance-set,
      owner everything) — it_rbac_test.go walks the real mux table
- [x] 3.4 instance_admin plane: org CRUD + instance config gates on
      the flag (org CRUD routes are slice 3; the instance config plane
      is gated); org CONTENT routes refuse it without membership
      (byte-identical 404s at the middleware, pinned store-side for the
      suspended shape); audited when a membership is added

## 4. Adversarial battery

- [x] 4.1 Cross-org role probes: org A's developer cannot touch org
      B even with a same-name project; PATs bound to org A reject org
      B targets (the orgs-slice-2 battery, fixture carried to the
      membership door)
- [x] 4.2 Governance-blind probes: org admin CANNOT read runs/
      results/dashboards of their own org (403 per the route table),
      CAN manage members/groups/settings
- [x] 4.3 Escalation probes: a developer cannot self-promote;
      maintainers cannot write org settings; only owners assign
      admins/owners; instance_admin cannot mint itself an org role
      silently (the membership write is audited)
- [x] 4.4 The public-dashboard tier rides dashboard slice E (noted
      there; this change only ships the setting)

## 5. Docs + review

- [x] 5.1 docs/how-to: roles and permissions page (the three planes,
      the GitLab-style table, the self-hosted first-user story) +
      zensical nav + users.md reconciliation
- [ ] 5.2 Review (sonnet-5-5), fix round, commit, archive
