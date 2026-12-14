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

## The model (spec-review amendments B1–B11 baked in)

1. **org** = tenancy root. `spaces.org_id` + spaceless projects get
   org directly; **virtual projects may only join projects within
   their own org** (cross-org virtual projects are refused — B3).
   Settings plane `org > space > project > user`: today's global tier
   BECOMES the org tier (MODIFIED requirement on the settings spec;
   the config-file settings that become DB-backed per org are
   enumerated in design.md).
2. **org_id is NOT NULL + FK everywhere, always stamped** (B4): never
   NULL and never 0 as "default" — a NULL/0 becomes "all orgs" in a
   WHERE clause. The middleware ALWAYS resolves and stamps a real org
   id; query functions take org_id as a REQUIRED argument (compile-time
   presence, not a filter bolted on). The single-org "no-op" is ONLY
   the missing switcher — the stamping is real. Retroactive test:
   create a second org AFTER data exists, run the full cross-org
   matrix on pre-existing data.
3. **user_org memberships** (user, org, role). Today's global-admin
   maps to org-admin of the default org; `saas-root` is a separate
   role that is NOT an org member (org CRUD, plan/quota, storage
   config, usage across orgs). **PATs are org-scoped — a PAT never
   works across orgs** (B6).
4. **Storage per org — the ledger model changes** (B1): blobs are
   content-addressed `blobs/{sha256}` with a GLOBAL refcount today.
   Under orgs: key `{org}/blobs/{hash}`, ledger keyed **(org_id,
   hash)**, refcount per org. **Cross-org dedupe is FORBIDDEN** — a
   shared hash across tenants is an existence oracle (a tenant could
   probe whether another tenant has a blob by uploading it) and shares
   refcounts across tenants.
5. **Mid-life storage moves — v1 refuses** (B2): a storage config
   change is refused while the org has blobs (copy-then-cutover is a
   listed NON-GOAL for v1). The config live probe is a
   write/read/delete round-trip; credentials are redacted in every
   read/audit surface; custom S3 endpoints pass the SSRF guard (the
   remote-import one).
6. **The plane matrix** (B3 — one adversarial test per plane): query
   API + ids · SSE · report viewers + blob download by hash · MCP ·
   TUI · dashboards + notifications · `/metrics` (project-name labels
   leak across tenants → org label or per-org metrics) · snapshots ·
   ingest paths (org derived from the PROJECT, never a client header)
   · virtual projects (cross-org refused) · project-name uniqueness
   per org + URL ambiguity rules.
7. **OIDC per org** (enumerated, B6–B9): per-org issuer/client config;
   org-keyed login routing WITHOUT an enumeration oracle (login
   attempts answer uniformly); email uniqueness defined per org;
   **no auto-linking across IdPs without verified email**. Global
   SMTP From is provider-fixed (org override SMTP = an SSRF risk,
   guarded + audited).
8. **Plans + quotas + rate limits per org** (B10): a plans table
   (saas-root plane), per-org quota scope (reuses the quota job),
   per-org rate limits on the API.
9. **Migration** (B5): 00031+ (after add-storage-analytics-retention
   takes 00030): `orgs` + NOT NULL `org_id` columns with FK +
   backfills (spaces, spaceless projects, sessions, PATs, groups,
   users→memberships) + idempotent default-org creation under
   concurrent boot + a DOWN migration + sqlite/pg parity tests.
10. **Setup flow** (B11): self-host boot creates a default org (name
    "default", renamable in the UI) — no first-run wizard in v1.
    "Existing routes/CLI/API unchanged" is a TESTABLE scenario: the
    golden API + journey suites must pass byte-identical on a
    single-org migration.

## Tasks

- [x] 1. Schema: orgs + NOT NULL org_id FKs + the unified ID law (alpha policy: plain DDL, drop-DBs; sqlite/pg parity)
- [ ] 2. The org stamp: middleware always resolves/stamps; query funcs take org_id (compile-time); retroactive second-org matrix
- [ ] 3. Root plane: org CRUD + saas-root role (audited; GUI minimal)
- [ ] 4. Memberships: user_org, PAT org-scoping, multi-org switcher (only when >1 org)
- [ ] 5. Settings plane global→org (MODIFIED spec; DB-backed per-org config enumerated)
- [ ] 6. Storage per org: {org}/blobs/{hash} ledger, cross-org dedupe forbidden, refuse-with-blobs, probe, SSRF guard, redaction
- [ ] 7. OIDC per org + login routing without enumeration + identity rules
- [ ] 8. Plans/quota/rate-limits per org
- [ ] 9. The plane matrix: 11 adversarial tests (one per plane)
- [ ] 10. Docs how-to + zensical nav + specs deltas
- [ ] 11. Review (sonnet-5.5), fix round, commit, archive
