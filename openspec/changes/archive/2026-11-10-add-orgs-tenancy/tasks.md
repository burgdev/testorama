# Tasks — orgs tenancy (sliced; each slice = one lane + review + commit + battery)

SEQUENCING LAW: slices are strictly sequential (each builds on the
last); slice 1 dispatches ONLY on a quiet tree (the platform-fix and
audit-fixes-1 lanes landed + committed + battery green). The design
(openspec/changes/add-orgs-tenancy/design.md) is FINAL - every rule
number below cites it; nothing here relitigates.

## Slice 1 — Identity + schema foundation (FINAL PK DESIGN, rules 1-11)

- [x] 1.1 The ID grammar: prefix registry (org_ spc_ pro_ run_ res_
       usr_ grp_ dfc_ dsh_), 26-char Crockford base32 ULID-format,
       ONE validation regex at the API boundary; type confusion
       caught at parse (rule 1)
- [x] 1.2 Minting: RANDOM for interactive entities; DETERMINISTIC
       run_ = H(org, project, ref), res_ = H(run, file, occurrence) -
       idempotency + time-sortable inserts (rule 2)
- [x] 1.3 The migration (plain DDL, alpha drop-DB, next free number):
       orgs table; org_id NOT NULL + FK on EVERY table; PKs ->
       TEXT(30) prefixed; hot-plane dual keys (hash-based bigint PK,
       never exposed + public id UNIQUE - rule 4, slice-1 review
       ruling 2); partition-shaped composite PKs (created_at, bigint)
       from day one (rule 11); old l/r 24-hex ids replaced outright
       + golden re-pin
- [x] 1.4 Slugs: ONLY orgs/spaces/projects carry them (rule 6b);
       project.slug UNIQUE per space - the TWO partial unique
       indexes (space_id,slug WHERE grouped; org_id,slug WHERE
       ungrouped); nothing joins on slugs
- [x] 1.5 Virtual projects -> projects rows (kind='virtual',
       predicate+members side tables keyed by project id); the vp_
       guard RETIRES (rule 6)
- [x] 1.6 Blob ledger: {org}/blobs/{hash}, keyed (org_id, hash);
       cross-org dedupe FORBIDDEN (rule 7b) + the storage-config
       refusal with blobs present
- [x] 1.7 COLLATE C: db.Open() WARNs when PG lc_collate != C;
       SQLite BINARY default verified; deploy how-to note (rule 10)
- [x] 1.8 Parity + discipline gates: sqlite/pg parity tests, the
       NOT-NULL/FK stamp checks, usage_snapshots org_id goes real
- [x] 1.9 Secrets class law pinned as tests: every bearer secret
       prefix + 32+ random bytes, hash-only at rest, never
       ULID-shaped (rule 9 - already implemented, now test-pinned)

## Slice 2 — Tenancy plane (org_id discipline, Decisions)

- [x] 2.1 Org resolution middleware: session membership, PAT org, or
       project chain -> org stamped on the request context
- [x] 2.2 Query functions take orgID as a REQUIRED parameter -
       compiler-enforced tenancy, grep-verifiable; the full internal/
       query + ingest sweep
- [x] 2.3 Login without enumeration (uniform failures, org hints
       accepted but uninformative); rate-limited per IP + per org
- [x] 2.4 Default-org creation on boot for EMPTY installs only
- [x] 2.5 The adversarial tenancy test battery: cross-org 404-no-leak
       on every plane (the it_files_isolation_test pattern, scaled) -
       byte assertions, not just statuses

## Slice 3 — Org surface (API + settings tiers)

- [x] 3.1 Org/space CRUD + slug rules (org slug <= 20 chars, the
       URL identity); renames + slug_history soft forwarding (301,
       current-owner-wins, prune on yield)
- [x] 3.2 Settings tiers: KV global scope -> org scope
       (explicit-beats-inherited unchanged); per-org DB-backed:
       OIDC, SMTP override, retention defaults, quota, storage
       backend; boot config keeps instance-level only
- [x] 3.3 Org admin surface: members, groups (permission containers,
       never URL-navigable), per-org tokens; the admin API + web/TUI
       surfaces

## Slice 4 — URL grammar + resolution (the four user rounds)

- [x] 4.1 Project path segment: id OR slug interchangeably (pro_
       first, then slug-in-scope); deep links id-stable, project
       segment decorative, stale slug heals via live 301
       (internal/orgs/projecturl.go the resolution seam;
       middleware_orgurl.go the shell-lane grammar; pinned over the
       wire by TestOrgsURLProjectSegmentResolution + the matrix)
- [x] 4.2 Spaces in URLs: org-level uniformity (never per-URL
       disambiguation); /spaces/general/ for NULL space; one-time
       adoption flip behind the 301 table (OrgUsesSpaces is the live
       switch; TestOrgsURLSpacesShapes pins the flip AND the flip-back;
       NOTE: reserving "general" against space CREATION needs the auth
       spaces store seam — ValidateSpaceSegment landed in internal/orgs,
       the call-site is flagged to the orchestrator, out of this lane's
       zone)
- [x] 4.3 Routing modes (instance-level, never per-org): SUBDOMAIN
       canonical for SaaS (Host -> org, cookie scoped to the resolving
       host, wildcard DNS/TLS notes, rename redirect table); PATH
       /o/{org} optional-prefix middleware (routes stay org-free);
       SINGLE-ORG no-op stamp for self-host (the seam landed at
       46140a8; this slice adds the project grammar under every mode,
       the cookie-scope law pinned as the __Host- host-only contract —
       docs/how-to/org-url-routing.md the operator map incl. wildcard
       DNS/TLS + reverse-proxy notes)
- [x] 4.4 The URL conformance suite: every mode x every surface,
       cookie-scope assertions, the 301 behaviors (extended in
       it_orgs_url_test.go: TestOrgsURLModesSurfacesMatrix over
       none/host/path/both + the cookie law + cross-org id misses +
       path-seam 301 composition; internal/orgs/projecturl_test.go the
       storage-seam probes)

## Closing

- [ ] Per slice: review (sonnet-5-5), fix round, commit, battery.
       After slice 4: full battery + demo rebuild + archive; the
       queue (serverless, format-plugins-2, run-artifacts,
       space-scope, SG-2) rides the new schema.

## Slice-1 verify carries (battery reds on 0dc8206, fixture debt
from the wave): TestPlugins* family (~20, the platform fixture
mismatch), TestGatesFinishReportOnlyOverWire, TestZeroTelemetry +
TestAnalyticsInjectionAndCSP (cmd e2e), TestNotifyRunLessUserBoundary
- re-pin or fix as part of slice-1's tree-green verify.

### Slice 3 review verdict (claude-sonnet adversarial, FIX-FIRST 2026-11-10)

Musts (fix round dispatched): stale host redirect cross-org forward;
DeleteOrg 8-of-~100 tables (FK raw 400 not 409); non-atomic PUT settings
(partial writes + skipped audit on failure).

Owner-attention minors (ledgered, non-blocking):
- [x] OWNER DECIDED 2026-11-10: the listing stays (metadata-only discoverability;
      foreign mutations keep the ghost 404s) - "sounds okay"
- [x] OWNER DECIDED 2026-11-10: audit rows die with the org (documented behavior
      stands) - "sounds okay"
- [x] ui.* org settings lack theme/density validation — RESOLVED in the
      slice-3 fix round (ui.theme/ui.density vocab mirrored from the global
      tier in internal/orgs/settings.go + pinned by TestOrgSettingsTierLaws'
      good/bad value table); verified 2026-11-10, nothing further to do

### Slice 3 fix round (landed 2026-11-10)

All 3 review musts fixed with permanent tests: rename repoints ALL earlier
host redirects (never crosses orgs); DeleteOrg counts via live schema-catalog
walk (drift-proof, FK maps to 409); settings PUT atomic (validate-all then
one tx, audit only on committed batch). Minors folded: ghost-org 404 on
settings handlers, CreateOrg prune inside tx, sort.Strings, ui.theme/density
vocab. Owner-attention items stay ledgered (org listing scope, audit rows).

### Slice 4 review verdict (adversarial, FIX-FIRST 2026-11-10)

Musts (fix round dispatched): the cross-org redirect law was not PINNED at
the wire (the matrix walked store APIs, so a middleware reading the
redirect table's new_slug instead of the live org row passed it); trailing-
dot hosts skipped org resolution (ghost.testorama.io. answered a platform
200, not the org-not-found 404). Fold-worthy minor: the path-mode 301 was
built from the DECODED remainder (/o/old/a%3Fb redirected to /o/new/a?b —
a meaning change).

### Slice 4 fix round (landed 2026-11-10)

Both musts + the fold fixed with permanent tests: the poisoned-row wire
test (direct-SQL org_host_redirects row aaa→org1 with new_slug='bbb' where
bbb is org2's LIVE slug; both seams assert the 301 to org1's canonical ccc,
never bbb) stays RED under the table-reading mutation and GREEN restored —
mutation red/green tails recorded in the lane report; hostLabel sheds the
FQDN trailing dot after the port split (bare dot, dot+port, mixed-case
pinned; ghost-with-dot now answers the miss 404); the path-seam 301 is
built from the ESCAPED remainder (%XX bytes survive, /o/old/a%3Fb →
/o/new/a%3Fb). pathLabel's signature unchanged (middleware_headers.go
consumes it — out of the fix lane's zone).

Owner-attention ledger (design-doc follow-ups, deliberately NOT changed):
- [x] Unauthenticated existence oracle: an org-addressed request answers
      404 org-not-found BEFORE auth runs (resolve-before-auth), so a
      caller without any credential learns whether an org host exists
      (404 vs the 401 an unknown org to a no-token caller might other-
      wise answer). Accepted for now: host existence is public DNS
      knowledge; revisit in the design doc. — RESOLVED 2026-11-10: the
      resolve-before-auth paragraph landed in design.md (Decisions);
      no code change, as ruled.
- [x] X-Forwarded-Proto trust in redirectScheme: any direct peer (not
      just a configured proxy) can flip the 301's scheme; note for the
      reverse-proxy how-to (trusted-proxy seam when one lands). —
      RESOLVED 2026-11-10: the reverse-proxy notes section in
      docs/how-to/org-url-routing.md carries the X-Forwarded-Proto
      trust line (bind-behind-your-proxy guidance; the trusted-proxy
      seam stays a planned follow-up).
- [x] Unclean-path redirect note: a stale label requested on an unclean
      path (e.g. /o/aaa/../x) 301s the normalized remainder — acceptable,
      but worth a line in the URL-grammar docs. — RESOLVED 2026-11-10:
      the same reverse-proxy notes section carries the unclean-path
      normalization line.
