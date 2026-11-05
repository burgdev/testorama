# Orgs: the SaaS tenancy root (self-host stays one invisible org)

## Why

The user: "So for SaaS the only structural thing really needed would be
Orgs? This would basically replace 'global'. No-one should see global,
we would just have a global per org. each org can have spaces, projects
and virtual projects. OIDC setup and so on. Maybe email woudl be global
(from the SaaS provider)..." and "Of course it needs a root which
manages the orgs. For self hosted there is usually just one org (create
a default one or ask during setup). For selfhosting it should not be
bothered by orgs, it should 'just work'."

## The model

1. **org** = the tenancy root. `spaces` gain `org_id`; standalone
   projects resolve their org through the space (or org_id directly for
   spaceless). Settings plane: `org > space > project > user` — today's
   "global" tier BECOMES the org tier (the user's law: no-one sees
   global; there is a global per org).
2. **users → memberships**: `user_org` join table (user, org, role).
   A user can belong to several orgs (SaaS); self-host = one row per
   user. PATs scope to an org. Groups live inside an org.
3. **The root plane** (SaaS operator): a `saas-root` role that is NOT
   an org member. Org CRUD, plan/quota assignment, per-org storage
   config, feature flags, usage overview. Audited like everything.
   Self-host: the first-run admin may hold it, but the plane renders
   nothing beyond the single org (or stays hidden behind a flag).
4. **OIDC per org**: the issuer/client config becomes an org setting
   (today: one per deployment). Email/notifications: the SaaS provider
   configures ONE global SMTP (the user: "email would be global (from
   the SaaS provider)"); an org MAY override with its own SMTP
   (enterprise).
5. **Storage per org**: an org-level storage setting
   (`s3://bucket/prefix` or `fs://`) — the S3 backend already exists
   (internal/storage/s3.go: AWS, R2, MinIO, B2; any S3-compatible).
   The user: "Ideally we could set this per org or even project? (I
   think org would be fine?) Project is just a bucket inside it." →
   ORG-level config; each project's blobs land under
   `{org-prefix}/projects/{id}/`. A project never spans buckets.
6. **Auth middleware**: org resolution + `KindOrg` scope checks mirror
   the existing project-scope gate; audit log gains `org_id`. Every
   org-scoped read is adversarially tested (the cross-org matrix: the
   same battery the project plane has).
7. **Self-host just works**: boot creates ONE org (default name from
   setup, else "default") and backfills every space/user into it. No
   org switcher in the UI when `len(orgs)==1`; org resolution in the
   middleware is a no-op stamp. All existing routes/CLI/API unchanged.

## Migration

00030: `orgs` table + `org_id` on spaces (backfill default org) +
`user_org` + OIDC config moves org-scoped + audit `org_id` column.
Single migration, no data loss; sqlite + pg both.

## Tasks

- [ ] 1. Migration 00030 + org resolution middleware (single-org no-op stamp)
- [ ] 2. Root plane: org CRUD API + audited + saas-root role (GUI minimal)
- [ ] 3. Memberships: user_org, multi-org login/switcher (only when >1 org)
- [ ] 4. Settings plane: global tier → org tier (inheritance law preserved)
- [ ] 5. OIDC per org + email global-with-org-override
- [ ] 6. Storage per org (s3/fs setting; project prefixes; live probe)
- [ ] 7. Cross-org adversarial matrix + spec deltas + docs
- [ ] 8. Review (sonnet-5.5), fix round, commit, archive
