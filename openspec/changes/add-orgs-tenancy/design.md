# Design — orgs tenancy

## Decisions

- **org_id discipline**: NOT NULL + FK on every tenant table; the
  auth/context middleware resolves the org (from the session's active
  membership, the PAT's org, or the project's chain) and stamps the
  request context. Internal query functions take `orgID` as a required
  parameter — the compiler enforces tenancy, grep-verifiable in review.
- **Blob ledger migration**: new key `{org}/blobs/{hash}`; the
  existing global `blobs` table gains `org_id` (backfill: default org).
  Content addressing stays (hash-named files); DEDUPE scope narrows to
  the org — an upload checks existence within the org's ledger only.
- **Why cross-org dedupe is forbidden**: uploading a blob and observing
  "already exists, refcount +1 without storing" reveals another tenant
  possesses that content (an existence oracle); shared refcounts also
  couple tenants' purge behavior. Storage savings across tenants are
  not worth either.
- **Login without enumeration**: the login form does not disclose
  whether an email belongs to an org; OIDC start URLs accept an org
  hint but respond uniformly on failure. Rate-limited per IP + per org.
- **Settings tiers**: the KV settings plane's global scope becomes the
  org scope (same explicit-beats-inherited law). Config-file settings
  that become DB-backed per org: OIDC (issuer/client), SMTP override,
  retention defaults, quota, storage backend — the boot config keeps
  ONLY the instance-level: listen addr, DB DSN, storage default, TLS.
- **Ordering**: add-storage-analytics-retention lands FIRST (00030,
  usage_snapshots carries org_id nullable); this change takes 00031+
  and backfills org_id NOT NULL.
- **ID derivation (the collision rule)**: existing ids stay as they
  are — deterministic content-derived hashes (l + sha24(project,
  externalRef); r + sha24(run, file, occurrence)) — BECAUSE ingest
  idempotency and content addressing depend on them; no UUID churn
  (v4 random PKs fragment indexes; nothing in tenancy needs opacity —
  cross-tenant safety is the NOT-NULL stamp + no-oracle 404s). But
  project slugs become unique PER ORG, so the run-id hash input WIDENS:
  l-id = hash(org_id, project_id, externalRef); r-id unchanged (its
  run id is already org-unique through the l-id). Same-batch-reupload
  determinism preserved WITHIN an org; cross-org collisions become
  impossible by construction. Org ids are SLUGS (URL/subdomain/
  billing-grade), like projects. A collision test (two orgs, same
  project slug, same ref) pins this.

## Non-goals (v1)

- Copy-then-cutover storage migration (refuse config change with blobs)
- Cross-org virtual projects, cross-org PATs, per-org custom domains
- A first-run setup wizard (default org + rename in UI)
