# Tasks: add-rbac-model

## 1. Schema (fresh-schema law: base migrations, no deltas)

- [ ] 1.1 org_members(user_id, org_id, role, created_at) table in the
      base chain; UNIQUE(user_id, org_id); role CHECK in (owner, admin,
      maintainer, developer, viewer); users.org_id stays as the
      default-org pointer (FK to orgs)
- [ ] 1.2 users.is_admin renamed instance_admin (same behavior, honest
      name; every reference updated)
- [ ] 1.3 org settings: sharing.public (default off) rides the org
      settings surface
- [ ] 1.4 The seed/boot path: the first user of an EMPTY install =
      instance_admin + org_members(owner) of the default org; the
      stamp/bootstrap test pins it
- [ ] 1.5 Migration-stamp gates extended: every membership row's role
      is valid; no user without a membership row in its home org

## 2. Role model + resolution (internal/auth)

- [ ] 2.1 OrgRole type + the five roles; ProjectRole mapping
      (viewer→Viewer, editor→Developer, maintainer→Maintainer, admin
      folds to org governance, service stays scope-based)
- [ ] 2.2 Effective role = max(org role, project override); scope-set
      derivation per effective role (today's RoleScopes tables
      reconciled: editor renamed developer)
- [ ] 2.3 BypassesStandingFilters: maintainer/owner (admin folds per
      the content-blind ruling); a content-blind org admin NEVER
      bypasses
- [ ] 2.4 The governance/content split enforced: org-admin scope set
      covers members/groups/org-settings ONLY (no project routes, no
      test content reads)

## 3. Middleware + login (internal/server)

- [ ] 3.1 The org resolution middleware resolves the principal's
      membership role and stamps it on the context before any handler
- [ ] 3.2 Login: a wrong-org or disabled membership fails
      byte-identically to no-such-user (timing + body)
- [ ] 3.3 The route-table-driven isolation sweep gains role columns:
      per role, which routes answer 200 (viewer read-set, developer
      write-set, maintainer settings-set, admin governance-set,
      owner everything)
- [ ] 3.4 instance_admin plane: org CRUD + instance config gates on
      the flag; org CONTENT routes refuse it without membership
      (byte-identical 404s); audited when a membership is added

## 4. Adversarial battery

- [ ] 4.1 Cross-org role probes: org A's developer cannot touch org
      B even with a same-name project; PATs bound to org A reject org
      B targets
- [ ] 4.2 Governance-blind probes: org admin CANNOT read runs/
      results/dashboards of their own org (403/404 per the route
      table), CAN manage members/groups/settings
- [ ] 4.3 Escalation probes: a developer cannot self-promote;
      maintainers cannot write org settings; only owners assign
      admins/owners; instance_admin cannot mint itself an org role
      silently (the membership write is audited)
- [ ] 4.4 The public-dashboard tier rides dashboard slice E (noted
      there; this change only ships the setting)

## 5. Docs + review

- [ ] 5.1 docs/how-to: roles and permissions page (the three planes,
      the GitLab-style table, the self-hosted first-user story)
- [ ] 5.2 Review (sonnet-5-5), fix round, commit, archive
