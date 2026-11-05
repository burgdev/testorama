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
- **Migration policy (user-ruled, alpha)**: "We are still alpha, we
  do not need a migration, just drop all DBs and create new." Schema
  changes land as PLAIN DDL (append bare migrations or edit the chain
  — no backfills, no down-migrations, no idempotent-boot gymnastics;
  dev + demo DBs regenerate, demo re-seeds). Default-org creation runs
  on boot for EMPTY installs only. What survives from the review's
  B5: sqlite/pg parity tests + the NOT-NULL/FK stamp discipline
  (correctness, not ceremony).
- **Ordering**: add-storage-analytics-retention lands FIRST (00030,
  usage_snapshots carries org_id nullable); this change takes the next
  free migration number under the alpha policy above.
- **ID derivation (the unified ID law — user-ruled)**: every entity
  id is `<type-prefix>` + 24 hex chars (96 bits). Two minting modes:
  DETERMINISTIC where idempotency is the point — testruns `l` =
  hash(org_id, project_id, externalRef) (the collision rule), results
  `r` = hash(run, file, occurrence) — and RANDOM (crypto/rand) for
  interactive entities: orgs `o`, projects `p`, spaces `s`, users `u`,
  groups `g`, defects `d`, dashboards `b`. If time-ordering is ever
  needed, mint the first bytes from a timestamp (v7-style) inside the
  same envelope — no format change. NO UUIDs. Slugs stay human and
  URL-grade as COLUMNS: org.slug, project.slug UNIQUE per org;
  URLs keep using slugs (/projects/demo), resolved (org, slug) → id.
  Project PKs decouple from slugs (rename never breaks FKs, storage,
  or history); the storage-path concern dissolves under the per-org
  blob ledger ({org}/blobs/{hash}). Users: u-id PK + login/email as
  unique identity columns; PATs already key user:<id>.

## Non-goals (v1)

- Copy-then-cutover storage migration (refuse config change with blobs)
- Cross-org virtual projects, cross-org PATs, per-org custom domains
- A first-run setup wizard (default org + rename in UI)
