# Design — orgs tenancy

## THE FINAL PK DESIGN (consolidated ruling)

1. **One global ID grammar**: `<3-char prefix>_` + 26-char ULID-format
   Crockford base32 (48-bit ms timestamp + 80 bits) — 30 chars, TEXT,
   URL-safe. Prefix registry: `org_ spc_ pro_ run_ res_ usr_ grp_ dfc_
   dsh_`. One validation regex at the API boundary; type confusion
   caught at parse.
2. **Two minting modes** (slice-1 review ruling 1): RANDOM (standard
   ULID) for interactive entities; DETERMINISTIC = 48-bit ULID
   timestamp + 80-bit sha of identity inputs where time-sortable
   inserts are the point — `run_` = T(org, project, ref), `res_` =
   T(run, file, occurrence). The id is NOT itself the idempotency
   contract (the same identity at a different millisecond mints a
   different id): re-upload dedupe rides the natural-key unique
   indexes — uq_testruns_project_ref(project_id, external_ref), the
   upload-file version registry, labels (result_id, name, value) —
   and rebuild parity rides the deterministic 80-bit half.
3. **Storage**: TEXT(30) prefixed, both dialects, ONE DDL. REJECTED:
   uuid-on-PG and BLOB-on-SQLite (per-dialect native types) — the
   prefix cannot live in a uuid/blob (boundary-only prefix = lost
   greppability), migrations would fork per dialect (zero
   dialect-specific files today, by law), and a custom Scanner/type
   threads through every raw-SQL site. The ~14 bytes/entry saving
   lands only on the UNIQUE public-id indexes; the hot plane rides
   bigint internals (rule 4). Surgical escape hatch if UNIQUE(rid)
   ever measurably matters at 10^9+ rows: a PG-only column ALTER for
   that one column + one custom Scanner — contained, not wholesale.
4. **Hot-plane dual keys** (slice-1 review ruling 2): test_results,
   test_labels, attachments, metric_rows — the ONLY 4 — carry a
   hash-based bigint (storage-tier, NEVER exposed — no API/URL/event/
   export/log) inside the composite PK, derived app-side as a
   deterministic positive 63-bit sha (model.InternalRid). NOT
   `bigint GENERATED ALWAYS AS IDENTITY`: SQLite cannot express it in
   the ONE shared DDL (rule 3 bans dialect forks) — the Go-side hash
   IS the portable interpretation ("it should work for millions of
   entries. It is only 4 tables."). Public id / natural key stays a
   UNIQUE column (idempotent ON CONFLICT unchanged; offline parity
   unchanged). PG heap carries the PK inside every secondary index
   entry — int8 pointers are ~3x smaller than TEXT on the hottest
   indexes. The dual-key pattern lives in the BASE MIGRATION CHAIN
   only (00001); future cold tables use the TEXT(30) public PK alone.
   Cold/small tables keep the single public PK.
5. **Slugs as columns — NEVER as FKs (user-ruled uniqueness: per
   SPACE, not per org)**: "Slugs need only to be unique inside
   org/space, I can have the same slug in different spaces."
   project.slug UNIQUE within its space; ungrouped projects unique
   within the org — TWO partial unique indexes (space_id, slug WHERE
   grouped; org_id, slug WHERE ungrouped — SQL NULLs are distinct, a
   plain composite index would not enforce the ungrouped case). Slugs
   are display/lookup ONLY: all 25 existing REFERENCES projects(id)
   FKs become pro_-id FKs; nothing joins on slugs. URL disambiguation:
   deep links are id-stable (/projects/{any-slug}/testruns/{run_id}
   resolves by the unique run id; slug decorative, mismatch →
   canonical redirect); the project LANDING /projects/{slug} resolves
   in the requester's active space, ambiguous → space picker or
   /spaces/{spaceSlug}/projects/{slug}; machine API paths accept
   pro_ ids directly.
6. **Virtual projects join the slug namespace (user-ruled)**: "virtual
   project should probably also not have the same slug as a project" —
   YES, and the clean enforcement is structural: virtual projects
   become ROWS IN the projects table (kind='virtual'), with
   predicate + members staying in side tables keyed by the project id.
   One slug namespace per space automatically (the partial unique
   indexes cover both kinds — no cross-table registry, no app-level
   check), one URL space (/projects/{slug} resolves either kind; the
   picker visually distinguishes), and the vp_ reserved-id-prefix
   guard RETIRES (kind is explicit; ids are pro_ like everything
   else). Today's separate virtual_projects table (name UNIQUE
   globally) already allows real-vs-virtual slug collisions — this
   fixes that. Cross-org virtual projects stay forbidden (B3).
6b. **Slug SCOPE (user-ruled): ONLY orgs, spaces, projects carry
   slugs — NOTHING ELSE.** Users, groups, defects, dashboards, runs,
   results, cases, filters, PATs… are ID-ONLY in URLs and APIs (usr_,
   grp_, dfc_, dsh_, run_, res_…); they get NO slug columns at all
   (login/email are identity columns, not slugs — never URL-facing).
   Soft forwarding applies to exactly the three slug-bearing entities:
   project + space renames → slug_history last-resort 301 to the id
   URL; org renames change the HOST → the root-plane host redirect
   table (301). Current owner of a name always wins; aliases yield
   and prune; no permanent reservation anywhere.
7. **FK law**: org_id NOT NULL + FK everywhere, always stamped by the
   middleware; query functions take orgID as a required argument.
7b. **Blob ledger**: keys `{org}/blobs/{hash}`, ledger (org_id, hash);
   cross-org dedupe FORBIDDEN (existence oracle + refcount coupling).
8. **Scale ladder**: ~10^9 result rows → RANGE(created_at) monthly
   partitions on test_results (the composite PK from rule 11 makes this
   a metadata change, not a rebuild); retention = DETACH+DROP
   partitions (O(1), no vacuum storms; tombstones live apart, so
   no-resurrection composes); sharding = application-level cells
   (org→cell routing), not Citus.
9. **SECRETS ARE NEVER ULIDs (user ruling: "API token secrets must not
   be ULIDs. Their timestamp part is guessable. Use something like tst_
   followed by 32+ random bytes, store only a hash, and keep a separate
   ULID as the token's ID. Did we consider this?")**: considered and
   ALREADY the implementation — NewToken() mints tor_ + 43 base62 ≈ 32
   bytes crypto/rand (rejection-sampled, no timestamp); HashToken()
   stores only a peppered sha256 (plaintext returns exactly once); the
   key row carries its own id (the identifier), the secret is not one.
   The CLASS LAW now pinned: every bearer secret (PATs, session tokens,
   OIDC verifiers, CLI login codes) is prefix + 32+ random bytes,
   hash-only at rest, NEVER ULID-shaped — ULIDs identify, secrets
   authenticate; the two grammars must never converge.
10. **COLLATE "C" in Postgres (user ruling)**: byte-wise comparison on
   TEXT id columns — locale-aware collation is slower AND sorts
   ULID/base32 correctly only under C. Portable-DDL constraint:
   per-column `COLLATE "C"` is invalid SQLite syntax, so the collation
   lands at the DATABASE level — the PG database is created with
   LC_COLLATE='C' LC_CTYPE='C' TEMPLATE template0 (documented in the
   deploy how-to), and db.Open() WARNS at boot when SHOW lc_collate
   reports a non-C locale (byte-wise is then not guaranteed; ids still
   function, only ordering/compare cost degrades). SQLite is BINARY by
   default — nothing to do. CLARIFICATION (user: "I can still use any
   language in the database?"): YES — ENCODING (UTF8) governs storage
   and is untouched; LC_COLLATE only changes ORDER semantics (byte
   order: Z before a, ä after a — machine order, not dictionary order);
   the one real trade-off is LC_CTYPE='C' folding only ASCII
   (UPPER('straße'), ILIKE 'täst') — a non-issue for our workload
   (ASCII ids, exact-match RSQL, app-side search); if dictionary-order
   human text ever matters, per-column ICU collation
   (COLLATE "de-x-icu") opts JUST that column in, regardless of the
   database default, at zero cost to the ids.
   SEARCH under C (user: "text search over defects and maybe test
   names — does it still work? need a proper search index anyway?"):
   YES it works — the report search is client-side (search-index.json
   + JS toLowerCase = Unicode-aware, locale-independent); RSQL
   contains compiles to escaped LIKE (byte substring — correct for
   every language under any collation); case folding is ALREADY
   ASCII-only on both dialects (SQLite LIKE default ≡ PG under
   LC_CTYPE=C — parity by construction). The search tiering when a
   proper index is wanted: (1) a Go-maintained normalized search_text
   column (strings.ToLower at write — Unicode-correct, portable,
   fixes non-ASCII folding properly); (2) pg_trgm GIN on PG for
   contains-acceleration (invisible to queries); (3) true FTS
   (SQLite FTS5 / PG tsvector) ONLY when ranking/stemming is a real
   requirement — the one justified dialect fork in DDL.
11. **Partition-shaped PKs from day one (user ruling: "It's easier to
   plan for that now")**: the hot-plane tables are CREATED with the
   composite PK (created_at, bigint_id) instead of bare bigint — zero
   cost today, and the later ALTER never rebuilds the table. At
   partition day the UNIQUE(id) idempotency index yields to a
   lookup-then-insert upsert whose partition resolves FREE from the
   res_ id's embedded timestamp prefix (the deterministic minting pays
   off twice).

## Decisions

- **org_id discipline**: the auth/context middleware resolves the org
  (session membership, PAT org, or project chain) and stamps the
  request context; internal query functions take orgID as a required
  parameter — compiler-enforced tenancy, grep-verifiable in review.
- **Why cross-org dedupe is forbidden**: uploading a blob and observing
  "already exists, refcount+1 without storing" reveals another tenant
  possesses that content (an existence oracle); shared refcounts couple
  tenants' purge behavior.
- **Login without enumeration**: the login form never discloses whether
  an email belongs to an org; OIDC start URLs accept an org hint but
  respond uniformly on failure. Rate-limited per IP + per org.
- **Soft forwarding for renamed slugs (user round: "You would not do a
  forwarding?" — after seeing TestOps' numeric urls
  sandbox.testops.cloud/project/35/testplans)**: YES — GitHub-style,
  best-effort, zero permanent reservation. A project_slug_history
  table (org_id, project_id, old_slug) is the LAST-RESORT resolver:
  a stale landing segment that matches no current slug checks history
  → 301 to the project's ID url (pro_…, immutable forever). Priority
  rule: the CURRENT owner of a name always wins — creating a new
  project with a freed name claims it and the alias yields (shadowed,
  then pruned). Net: post-rename landing links forward instead of
  404; names are never locked; deep links were already immortal
  (live id resolution). TestOps' bare numeric urls are the
  zero-machinery extreme — our id urls (pro_01JD…, immutable,
  non-sequential — their sequential numbers are a volume oracle)
  already give that property first-class; slugs stay the DEFAULT for
  readability, with forwarding closing the last gap.
- **Slug-in-URL vs id-in-URL (user round: "do we even need it? Or just
  use a short id? …ClickUp urls …we can give a warning on renaming, or
  even add redirects (then it is still not possible to setup a new
  project with this name)")**: RULING — the project path segment
  accepts **id OR slug, interchangeably** (resolver: pro_ id first,
  then slug in scope). Deep links (/…/testruns/{run_id}) resolve
  LIVE by the run id — the project segment is decorative, and a stale
  slug heals via a live 301 to the canonical URL. This is NOT a
  redirect table: resolution is computed per request, so renamed
  slugs are NOT reserved — the name can be reused immediately (the
  trade: after reuse, stale LANDING links to the old name land on the
  new owner — GitHub-equivalent behavior, accepted). The only
  breakage class: links to the project LANDING page after a rename →
  404, with a rename-time warning in the UI. Id-style URLs work
  everywhere for ClickUp-preference users; slugs stay default for
  readability. No reservation machinery, no per-rename bookkeeping.
- **URL grammar details (user round)**: (1) SEGMENT VOCABULARY: full
  words — /spaces/{space}/projects/{project} — consistent with the
  shipped /projects/ vocabulary; the abbreviations were rejected:
  /s/../p/ is cryptic and /spa/../pro/ actively misreads ("spa",
  "professional"). (2) SPACE PRESENCE: org-LEVEL uniformity, not
  per-URL disambiguation — orgs with NO spaces never show a space
  segment (/projects/{slug}); orgs USING spaces always do, NULL
  space renders as the reserved segment "general"
  (/spaces/general/projects/{slug}). A URL never flips shape because
  a duplicate slug appeared elsewhere; the one-time org adoption of
  spaces flips all URLs once, deliberately, behind the 301 table.
  (3) ORG SHORT ID: rejected — org.slug is the URL identity (the
  subdomain label; enforce ≤20 chars at creation); a second short
  code adds which-one-is-mine confusion and squatting/impersonation
  surface (someone registers acme to phish Acme) with no functional
  win; renames already ride the redirect table. (4) ROUTING MODE
  (subdomain vs path): GLOBAL instance-level, never per-org — it is
  an infrastructure property (DNS/TLS/cookie scope), not a product
  preference; the SaaS control plane sets subdomain mode, self-host
  gets path/single-org. One instance mixing modes = mixed cookie
  scopes + CSP wildcard hosts for zero value.
- **Subdomain mode — honest disadvantages (kept in the spec so the
  choice stays informed)**: wildcard DNS + wildcard TLS (DNS-01 only —
  real ops work); per-host sessions mean org switching re-authenticates
  UNLESS a parent-domain cookie is added (which weakens the isolation
  win — isolation vs seamlessness is a per-cookie-type choice we make
  deliberately); per-origin localStorage/service workers (SPA cache per
  org; CDN mitigates); CSP/CORS become *.testorama.io-scoped; some
  corporate proxies mishandle wildcard DNS (the path-mode fallback
  exists for exactly those customers); org renames change every emitted
  link host (301 table absorbs).
- **Unauthenticated existence oracle (slice-4 review ledger, accepted
  2026-11-10)**: org-addressed requests resolve the org BEFORE auth
  runs, so an unauthenticated caller learns from the 404-vs-behavior
  answer whether an org host exists. This is DELIBERATE: host
  existence is public DNS knowledge (any resolver answers the same
  question), the alternative — resolving auth first — cannot answer at
  all without a credential to resolve, and a uniform 401 would make
  org hosts UNUSABLE for the login page itself. Revisit only if org
  labels ever become secret (e.g. unlisted preview orgs); the seam to
  change is middleware_orgurl.go's resolve-order, and the cost is that
  every unauthenticated org surface (login, SPA shell) breaks.
- **URLs & org resolution (user question: "space and groups should be
  in the url? orgs maybe or as subdomain? Can we support both? Org is
  a hard separation, subdomain would work")**: BOTH, with subdomain
  canonical for SaaS. Resolution order: **Host → path → single-org
  stamp**. (1) SUBDOMAIN: {org-slug}.testorama.io — wildcard DNS +
  wildcard TLS; the org resolver reads Host first. Cookie law: the
  session cookie is scoped to the resolving HOST — per-org subdomains
  give free cookie isolation (a session never leaks across orgs —
  the hard separation, made structural). Enterprise custom domains
  ride the same mechanism (Host → org map, saas-root plane). Org slug
  renames change the host: the root plane keeps a redirect table
  (old host → new host, 301). (2) PATH: /o/{org-slug}/... prefix —
  supported everywhere (self-host behind one host, dev, proxies,
  no-wildcard-DNS installs); cookies scoped by Path prefix. Routes
  stay org-free internally (/projects/...); an optional-prefix
  middleware mounts the /o/{org} group — no per-route churn.
  (3) SINGLE-ORG (self-host): neither appears — the no-op stamp.
  SPACES in URLs: only when disambiguating — canonical /projects/
  {slug} when unique in the org (auto-redirect once unique);
  /spaces/{spaceSlug}/projects/{slug} for ambiguous landings; deep
  links id-stable regardless. GROUPS: never URL-navigable (org-
  internal permission containers; admin UI only).
- **Settings tiers**: the KV settings plane's global scope becomes the
  org scope (explicit-beats-inherited law unchanged). Config-file
  settings that become DB-backed per org: OIDC (issuer/client), SMTP
  override, retention defaults, quota, storage backend. Boot config
  keeps ONLY instance-level: listen addr, DB DSN, storage default, TLS.
- **Migration policy (user-ruled, alpha)**: "We are still alpha, we do
  not need a migration, just drop all DBs and create new." Schema
  changes land as PLAIN DDL via goose (append bare migrations or edit
  the chain — no backfills, no down-migrations, no idempotent-boot
  gymnastics; dev + demo DBs regenerate, demo re-seeds). Default-org
  creation runs on boot for EMPTY installs only. Surviving from review
  B5: sqlite/pg parity tests + the NOT-NULL/FK stamp discipline.
  REFRESH (owner ruling, slice 1 refactor): "We dont need migration,
  just start fresh if needed. It is alpha and the app is not used by
  anyone." — the orgs schema is EDITED INTO THE BASE MIGRATIONS, not
  appended as a delta: the chain reads as if orgs existed from day one,
  every table is CREATED in its final shape, and the files that only
  existed to transform pre-orgs shapes (00013, 00018, 00026, 00027,
  00029, 00031 + the drafted 00033 delta) are deleted. Fresh `goose up`
  on an empty database produces the final schema in one pass; no
  ALTER chains, no backfills. The per-file Down sections stay as plain
  DROPs of exactly what each file creates (the up/down/up cycle gate
  pins them).
- **Ordering**: add-storage-analytics-retention lands FIRST
  (usage_snapshots carries org_id nullable); this change takes the next
  free migration number under the alpha policy.
- **Old l/r 24-hex ids**: replaced outright (alpha, drop-DBs); the
  awesome viewer treats ids as opaque (pinned by the conformance test),
  so parity is unaffected; one-time golden re-pin expected.

## Non-goals (v1)

- Copy-then-cutover storage migration (refuse config change with blobs)
- Cross-org virtual projects, cross-org PATs, per-org custom domains
- A first-run setup wizard (default org + rename in UI)
- Per-dialect native id column types (uuid/BLOB) — see FINAL rule 3

## Slice-1 review rulings (user, 2026-11-07)

1. **Rule 2 (deterministic ids)**: KEEP the ULID timestamp. Idempotency
   via natural-key indexes (UNIQUE(project_id, external_ref)), not via
   the id being a pure hash. Time-sortable ids for partition routing
   (rule 11). Re-upload dedupes correctly. Spec text updated.
2. **Rule 4 (hot-plane bigint)**: KEEP the hash-based bigint (option B).
   The user confirmed: "it should work for millions of entries. It is
   only 4 tables." NOT GENERATED ALWAYS AS IDENTITY - the Go-side
   63-bit hash is the portable interpretation (no dialect fork). The
   dual-key pattern lives in the base migration chain only (00001);
   future cold tables use TEXT(30) PK alone.
