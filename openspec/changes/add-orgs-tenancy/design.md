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
- **PG native uuid — considered, rejected (user question: "why not
  uuid on postgres and text on sqlite?")**: a prefixed id (`run_01JD…`)
  is not a valid uuid, so native uuid forces prefix-at-boundary +
  payload-only storage; dialect-branched migrations (we have ZERO
  dialect-specific migration files today — the portable-SQL law); and
  a custom sql.Scanner/type or ::text casts across the whole raw-SQL
  surface. The win is ~14 bytes/entry on id-bearing indexes — but the
  hot plane routes through bigint internals, so the only real
  beneficiary is the UNIQUE(rid) idempotency index at 10^9+ rows.
  Ruling: TEXT(30) prefixed everywhere; IF that one index ever
  measurably matters, the surgical fix is a PG-only column ALTER for
  rid + one custom Scanner — not a wholesale switch.
- **Partitioning (the scale-time lever — makes DELETES cheap)**:
  test_results partitions by RANGE(created_at) (monthly), PK gains
  the partition key (org_id, created_at, bigint_id). Retention sweeps
  then DETACH+DROP whole partitions — O(1), no DELETE storms, no
  vacuum bloat — tombstones live in their own table so partition
  drops compose with no-resurrection. Hot queries prune via
  run→created_at resolution first. Sharding: application-level cells
  (org→cell routing we already own) over Citus — no sharded-SQL
  middleware. Trigger: ~10^8-10^9 result rows. — user-ruled concern:
  "not concerned about smaller sqlite stuff, but large multi orgs
  postgres setups")**: the HOT data-plane tables (test_results,
  result_labels, attachment refs, metrics rows) get a DB-native
  `bigint GENERATED ALWAYS AS IDENTITY` PK — storage-tier only, NEVER
  serialized/exposed (no API, URL, event, export, or log carries it) —
  with the public app-level id as a UNIQUE indexed column (idempotent
  ON CONFLICT upserts unchanged; offline parity unchanged — public
  ids stay content-derived). Rationale: PG heap tables carry the PK
  value inside every secondary index entry; 25-byte TEXT pointers are
  ~3x bigint on the hottest indexes at billions of rows. Cold/small
  tables (orgs, projects, users, runs, cases) keep the single app-
  level PK. When test_results passes ~10^9 rows: partition by
  (org_id, time) — the PK gains the partition key (composite), a
  scale-time change, not now.: "We are still alpha, we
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
- **ID derivation (the unified ID law — user-ruled: prefix + ULID,
  one global grammar)**: every entity id is `<3-char prefix>` + 26-char
  ULID-format base32 (48-bit ms timestamp + 80 bits). Two minting
  modes share the envelope: RANDOM (standard ULID) for interactive
  entities — org, spc (spaces), pro, usr, grp, dfc (defects), dsh
  (dashboards); DETERMINISTIC (same shape, hash payload: timestamp +
  80-bit sha of the identity inputs) where idempotency is the point —
  run = hash(org_id, project_id, externalRef), res = hash(run, file,
  occurrence) — ingest idempotency preserved AND time-sortable
  inserts. Storage: TEXT(30) both dialects, prefix stored (Stripe
  pattern — greppable DB); PG native uuid deliberately NOT used
  (breaks shared DDL portability; hot-plane bigint internals already
  own index size where it matters). One validation regex + prefix
  registry at the API boundary (type confusion caught at parse).
  Slugs stay as human/URL COLUMNS: org.slug, project.slug UNIQUE per
  org; URLs keep /projects/demo, resolved (org, slug) -> id. Project
  PKs decouple from slugs (rename never breaks FKs/storage/history);
  storage paths dissolve under the per-org blob ledger
  ({org}/blobs/{hash}). Users: usr PK + login/email unique identity
  columns; PATs already key user:<id>. Old l/r 24-hex ids: replaced
  (alpha, drop-DBs).

## Non-goals (v1)

- Copy-then-cutover storage migration (refuse config change with blobs)
- Cross-org virtual projects, cross-org PATs, per-org custom domains
- A first-run setup wizard (default org + rename in UI)
