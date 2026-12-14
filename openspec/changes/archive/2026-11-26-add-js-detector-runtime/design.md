# Design — add-js-detector-runtime (the opus review's fourteen items, folded)

The canonical statement lives in add-detector-platform's "THE JS
RUNTIME: CURRENT DESIGN"; this file is the IMPLEMENTABLE fold — every
review item answered with a ruling, a zone, and an oracle. Where this
file and the canonical disagree, this file is the correction (the
review's items supersede); where the review offered a choice, the
decision is recorded here with the why.

## The decision records (the review's open PICKs, ruled)

1. **The dead cause (item 7): the metadata-only adapter.** When the
   kill switch is off, a metadata-only js adapter (Types/ID/Placement,
   no Detect, no engine) owns the js: family in the registry so
   classifyAsyncSelection's existing arm (park.go:106-112) answers
   kill_switch_off for names with live rows. REJECTED the alternative
   (oracle accepts unregistered): kill_switch_off and unregistered
   are different audit stories — an operator flipped a switch vs the
   slug never existed — and the classifier's arm exists already; the
   never-instantiate law holds because the adapter is not the runtime.
2. **The interrupt (item 9): the named env.should_interrupt host
   import.** The WASI clock is a constant (determinism law), so any
   time-based interrupt inside the module is impossible by
   construction; the host import answers from the deterministic
   op-count budget and the pool slot's wall deadline, and QuickJS-ng's
   interpreter AND regex engine call it between operations (the
   revision pin exists for exactly this). REJECTED the bare op-count
   budget: it needs a host callback anyway — the import IS the
   callback, listed explicitly in the allowlist and pinned by the
   import-section parse test.
3. **The plane grammar (item 6): tier names list at-or-inside their
   owner plane.** Instance + boot planes reject js:* outright (the
   operator planes can never name tenant-authored executable content);
   the ORG plane lists js:g.* ONLY (not js:p.*: a project-tier row is
   one project's — enabling it org-wide would either silently
   no-op as unregistered on the other projects or force cross-project
   execution nobody authored); space lists js:g.+js:s.; project lists
   js:g.+js:s.+its own js.p.
4. **The spike gate (item 11): the MASTER decides on the numbers; the
   OWNER only if the floor is missed.** Floor: p99 ≤ 250ms per
   500-result batch (the budget law, firm) and 200 results/s/core
   (provisional — the master may re-pin with the measured numbers;
   the consumer's 500-batches at a 1s poll make 200/s/core one
   comfortable lane). A miss goes to the owner with the goja child's
   own numbers and the binary-size delta.
5. **The GUI (item 14): ruled IN.** The owner's literal ask is the
   slice's centerpiece; CodeMirror 6 (CSP-compatible, no eval), the
   testorama-design process, the opus UI review per the pipeline law.
   NOT carried as BLOCKED — the ask is explicit and the surface is
   bounded.
6. **The MCP surface (item 14): ruled OUT for this slice.** Authoring
   executable content stays on the human-in-the-loop GUI/HTTP lanes;
   the MCP lane is agent-credential-shaped (PAT ceilings), and the
   authorship ACL's whole point is a deliberate human author. The
   preview needs the GUI's shuffled second pass — a human reading the
   diff — not a tool verb. Read-only listing may join with the plugin
   protocol's MCP exposure (S4b); the reason is recorded, not silent
   drift.
7. **The purity choice (item 12 / the spike's comparison): settled by
   measurement, not preference.** The spike's parse-vs-bytecode-vs-
   frozen comparison decides fresh-context-per-result vs a frozen
   globalThis; both remain lawful shapes of the same law (no state
   survives a result), and the chosen one is recorded with its
   numbers in the spike's decision note.

## THE SPIKE RECORD (task 1 — the numbers, the decision; 2026-11-25)

**Provenance (the floor's number source).** 12th Gen Intel Core
i7-1280P (20 cores, laptop-class sustained clocks), linux/amd64,
go1.27.4; wazero v1.12.0 (compiler AND interpreter modes measured);
goja v0.0.0-20261124180248-00ef7861e082; the vendored quickjs-ng
v0.18.0 @ d7215b0a (`quickjs-ng.wasm` 1,041,813 B, sha256
b1e3c3b961082f0f56ecbfd0b2ea67f84d2b43799fc3ffe092440fe1f2e41db3).
The corpus: the generator corpus derived from the frozen normalizer
fixtures' shapes (internal/triage/testdata/fingerprints.json), 50,000
failures, seed 20261125, avg 687 B/result, ~1% heavy tail toward the
16 KB input cap. The reference detector script (parse, normalize,
group-shape keying — the purity API's realistic middle, 4,326 B) plus
its deterministic 65,430 B padded variant (the code cap). Harness:
`just bench-js` (internal/script/bench/ — the spike's ISOLATED nested
module: wazero + goja live there; the main go.mod untouched). One
worker lane = one core's lane; the slow arms (64 KB re-parse)
measured on a 1,000-result corpus prefix — their per-result costs are
stable — and marked N=1k.

**The numbers.**

| arm | N | results/s/core | µs/res | p99 per 500-batch |
| --- | --- | --- | --- | --- |
| A wazero fresh-ctx, re-parse 64 KB | 1k | 4 | 264,643 | 132,266 ms |
| B wazero fresh-ctx, cached bytecode | 50k | 134 | 7,436 | 4,623 ms |
| C wazero frozen globalThis | 50k | 394 | 2,539 | 1,497 ms |
| D wazero fresh-instance, bytecode | 50k | 117 | 8,582 | 5,988 ms |
| E wazero fresh-instance, re-parse | 1k | 4 | 250,753 | 122,644 ms |
| R wazero fresh-ctx, bytecode, realistic 4.3 KB script | 50k | 252 | 3,961 | 2,470 ms |
| wazero interpreter (B/C/D, 1k prefix) | 1k | 39–11 | 25,329–91,290 | 12.7–46.0 s |
| **G goja fresh-runtime per result** | 50k | **5,813** | **172** | **98.6 ms** |
| **H goja one-runtime (frozen shape)** | 50k | **8,000** | **125** | **71.3 ms** |

Determinism: source == bytecode == frozen-globalThis on the first
1,000 results (the wazero arms) — PASS; goja == quickjs on the first
1,000 (the cross-engine check, same script, same corpus) — PASS.

**The floor (item 4: p99 ≤ 250 ms/500-batch AND ≥ 200 results/s/core).**

- wazero: **MISS on every arm.** The best lawful arm (C, frozen
globalThis — the weakest purity shape) misses the firm p99 budget
6.0x (1,497 ms); the honest purity shapes (B/R/D) miss 9.9–24x; the
64 KB re-parse arms are catastrophic (~132 s/batch: parse alone
~265 ms/result — bytecode caching would be mandatory for any wasm
engine). The provisional 200 results/s/core holds only on C (394/s)
— but the budget law is firm, and C is the shape the purity law
permits only as the weaker alternative. The interpreter (the
non-compiler-arch story) is 11–36x off; wazero's compiler is 10x its
interpreter here yet still 12–20x slower than in-process goja on
this workload class (branchy string/regex over ~700 B inputs).
- goja (in-process — the fallback's engine): **HOLD on both.**
Fresh-runtime-per-result (the STRICTEST purity law) at 5,813
results/s/core, p99 98.6 ms — 29x the throughput floor, 2.5x inside
the budget.

**THE DECISION (item 4's gate): wazero MISSED the floor — the
goja-child fallback is ARMED; the goja child's numbers and the
binary-size deltas go to the OWNER.** wazero never entered go.mod
(the spike's nested module carried it; the fold is moot on a miss).
The fallback's shape per the canonical: goja in the RE-EXEC'D CHILD
of the same binary (the sandbox-worker slot, main.go:79–85, stays
RESERVED — never wired in the spike) under rlimits + parent SIGKILL;
regexp2's MatchTimeout joins with goja+regexp2 in go.mod only at the
master's landing IF the owner confirms the fallback. The child's
per-batch process cost (a long-lived worker child, ~ms amortized
over 500 results ≈ µs/result) does not threaten the 29x headroom.
Binary-size deltas (the honest linked-engine measurement — the
engine exercised at init so dead-code elimination cannot prune it;
dev = `go build`, release = `-trimpath -ldflags="-s -w"` on
cmd/testorama): wazero **+3.75 MB dev / +2.52 MB release**; goja
**+8.43 MB dev / +6.55 MB release** (goja's tree pulls go-sourcemap,
goccy/go-yaml, pprof, x/text — ~2.6x wazero's footprint). The
owner's trade: ~5 MB more binary for 12–20x the throughput inside
the budget law.

**The purity-settling comparison (item 7 — settled by measurement).**
Parse-vs-bytecode-vs-frozen: re-parsing the 64 KB cap per result
costs ~265 ms/result — bytecode caching is mandatory for any wasm
engine; the fresh-context machinery itself costs B−C ≈ 4.9 ms at the
cap (~1.4 ms at the realistic 4.3 KB size); the frozen-globalThis
escape saves ~2.5 ms but weakens the law (closure state survives a
call — only the shuffled preview would catch it). **On the armed
goja fallback the choice collapses: fresh-runtime-per-result costs
47 µs over the frozen shape (172 vs 125 µs) while holding the floor
29x over — the STRICTEST purity law (one fresh context per
key(result)) ships with the fallback at negligible cost. The
frozen-globalThis escape stays lawful but unnecessary.**

**The import-section verdict (the parse-test contract, run EARLY).**
The vendored module's exact import section:
env.should_interrupt + wasi_snapshot_preview1.{clock_time_get,
fd_close, fd_fdstat_get, fd_seek, fd_write, proc_exit} — a SUBSET of
the stub set, ZERO path_*/sock_*/poll_oneoff. The parse test
(internal/script/imports_test.go) pins the checksum AND the
allowlist on every `just check` run. The stub-WASI ruling is
validated before the engine work — and survives the miss: the
vendored artifact, recipe and parse test stay pinned for the day the
wasm engine question reopens (an engine bump is a deliberate
regrouping either way).

**The spike's technical findings (for task 2, whichever engine ships).**

- quickjs's parser contract: input[input_len] must be NUL — the
  host's (ptr,len) protocol carries len+1 bytes with the sentinel at
  [len] (quickjs.c:38213; without it the parser reads one byte past
  the buffer and fails layout-dependently — found the hard way).
- The interrupt import's always-on cost is negligible: quickjs-ng
  polls env.should_interrupt every 10,000 interpreter/regex ops.
  The regex engine's poll (libregexp.c's interrupt counter) is
  confirmed present in v0.18.0 — the revision pin's rationale
  verified in source, not just in the release notes.
- The stub-WASI import set is the allowlist's minimal core: no
  args_*/environ_*/random_get (gc-sections dropped the unreferenced
  crt paths); proc_exit is reachable only from crt's exit(0) after
  the empty _start — the task-2 stub turns it into the design's
  trap, with _start's benign exit treated specially.
- wazero's per-op wasm dispatch is the throughput killer on
  branchy interpreter code; goja's in-process interpreter does not
  pay it. The 10x compiler/interpreter gap confirms the compiler
  WAS engaging — the miss is the engine class, not a config error.

## The zone map (one owner per file; the master lands by pathspec)

### Zone A — the engine (NEW package `internal/script/`)

- `internal/script/engine.go` — the wazero host: module lifecycle,
  per-result instantiation, WithCloseOnContextDone(true),
  WithMemoryLimitPages(1024), the compiler/interpreter mode split
  (compiler amd64/arm64 via build tags, interpreter elsewhere).
- `internal/script/wasi.go` — the stub-WASI host module: the EXACT
  import-section stubs (clock constant, random fixed seed, fd_write
  discarded, proc_exit/args_*/environ_*/fd_close/fd_seek/
  fd_fdstat_get/fd_prestat_get, env.should_interrupt), extras
  EBADF/ENOSYS.
- `internal/script/purity.go` — the JS determinism layer (the throws)
  and the per-result API surface (the host loops key(result)).
- `internal/script/pool.go` — the CPU pool: worker bound
  (triage.detector_cpu_slots, default min(4, GOMAXPROCS)), queue
  priority consumer > seed > preview, the preview rate limit (one
  concurrent per org; 429 detector_preview_rate_limited +
  Retry-After), ErrDetectorBudget wiring (breaker.go's signal).
- `internal/script/vendor/` — the vendored .wasm, its checksum file,
  the build recipe (QuickJS-ng revision ≥2024 pinned by tag+commit,
  flags incl. -z stack-size=1MB, toolchain), the import allowlist.
- `internal/script/*_test.go` — the import-section parse test, the
  adversarial list (infinite loop, deep recursion, repeat(1e9),
  catastrophic regex, oversized output, OOM), the two-layer
  determinism oracles, the one-slow-result isolation, the budget
  breach.
- `go.mod`/`go.sum` — the wazero pin lands ONLY with the spike's
  decision (goja+regexp2 additionally, only on the fallback path).

### Zone B — the triage integration (`internal/triage/`)

- - `internal/triage/detector.go` (the prefix-owner slot: DetectorOfType/IsSyncType/TypeRole/DeclaredConfidence fall through to the `js:` family adapter when no exact owner holds the name)
`internal/triage/jsdetector.go` (NEW) — the ONE registry adapter +
  the project-aware resolver ((project → org, space, project) via
  projectScopeTx, name → detectors row, the active generation) + the
  composite fp_gen renderer.
- `internal/triage/service.go` — asyncProducerOf's js arm threads the
  resolver (the row id as producer); jsDetectorsOn wiring
  (jsRuntimeEnabled).
- `internal/triage/park.go` — parkResultTx's detID = the row id;
  classifyAsyncSelection's kill-switch arm reaches the metadata
  adapter's answer.
- `internal/triage/matcher.go` — storedFactOfTx probes the full
  identity (type, row id, composite gen).
- `internal/triage/facts.go` — StorePluginFacts' producer and gen
  resolve through the resolver (row id, composite tag).
- `internal/triage/consumer.go` — typedPrePass's hookBatch gains the
  (project, generation) split for the js family (the plugin-hook
  batch shape unchanged); breakerRecord folds per (org, row id).
- `internal/triage/seed_job.go` — the seed marker carries its
  completed-under fp_gen (activation invalidates); each chunk pins
  its generation at start.
- `internal/triage/detector_config.go` — asyncFactGen composes
  c&lt;codeGen&gt;.e&lt;engineVer&gt;.g&lt;marker&gt;; the x-identity marker keys by
  the row id.
- `internal/triage/settings.go` — the triage.js_detectors *bool knob
  (env TESTORAMA_TRIAGE_JS_DETECTORS + triage.yaml js_detectors; nil
  = default OFF) and triage.detector_cpu_slots.
- `internal/triage/breaker.go` — the key's producer is the row id
  (the (org, producer) shape already fits; the js path feeds it).
- `internal/triage/fpolicy.go` — the resolution chain consults the
  resolver for js names (the read side of item 6's grammar).
- `internal/triage/events.go` — the activation's
  detector.generation.activated emission.

### Zone C — the table

- `internal/db/migrations/00059_js_detectors.sqlite.sql` +
  `.postgres.sql` (NEW): js_detectors (id det_+ULID, org_id, tier
  CHECK org|space|project, owner_id, slug, name, description,
  config_schema, created_by/at, updated_at, deleted_at; the UNIQUE
  (org_id, tier, owner_id, slug) as a PARTIAL unique index WHERE
  deleted_at IS NULL — soft delete frees the key while generations
  survive) and js_detector_generations (id, detector_id NO cascade,
  code ≤64KB, code_hash, state draft|active|retired, created_by/at,
  activated_at/by, the ACL re-check record). Down: both tables drop
  whole, both dialects, tested.

### Zone D — the HTTP surface

- `internal/server/routes_detectors.go` (NEW) — CRUD/draft/preview/
  activate + the tier-scoped listings; the ACL gates and their 403
  oracle bodies; the kill-switch 409s (writes) with reads 200.
- `internal/server/routes_settings.go` — the SAVE-TIME HOOK (item 6):
  the org/space/project/global KV set handlers resolve js:* entries
  against the table in the SAVING plane's org before the write lands
  (internal/query/settings.go stays shape-only by design — the hook
  is mounted at the server layer where the registry and the org are
  both visible).
- `internal/server/openapi.go` — the new routes' table entries +
  component schemas; the drift and golden tests extend.
- `cmd/testorama-srv/serve.go` — jsDetectorsOn wiring, the runtime
  construction behind the switch.
- `cmd/testorama-srv/main.go` — the sandbox-worker subcommand slot
  (main.go:79-85's switch): RESERVED for the goja fallback's re-
  exec'd child; wired only if the spike forces goja.

### Zone E — the activation notification

- `internal/notify/model.go` + router surfaces —
  detector.generation.activated joins SubscribableEvents; the default
  audience is the org's admins (the recompute precedent's "admins
  notified"); emitted from triage's events seam (Zone B's events.go).

### Zone F — the GUI (`web/`)

- `web/package.json` — the CodeMirror 6 dependencies (codemirror,
  @codemirror/lang-javascript — no Monaco, CSP unchanged).
- `web/src/api/detectors.ts` (NEW) + `web/src/api/types.ts` (the
  shared type additions).
- `web/src/components/detectors/` (NEW) — the list lane, the meta
  form, the editor (untrusted text), the preview diff view, the
  activate flow.
- `web/src/views/SettingsView.vue` or a dedicated route (the surface's
  home per the testorama-design pass) + `web/src/router/routes.ts`.
- `web/src/lib/entityId.ts` — the detector kind joins the registry
  (wire det_, display DET-, the eighth citable kind).
- `web/tests/designSystemLaw.spec.ts` — the ratchet's inventory
  entries for the new components (the lists stay EMPTY of debt).

### Zone G — the docs

- `docs-site/docs/guides/js-detectors.md` (NEW) — the scripting
  how-to + the security model (authorship, purity, the sandbox, the
  kill switch).
- `docs-site/docs/self-hosting/configuration.md` +
  `docs/_docs-cli/config.md` — triage.js_detectors,
  triage.detector_cpu_slots, the env spellings.

### Zone H — the spike and its afterlife

- `internal/script/bench/` (NEW) — the reference script, the corpus
  generator (50k synthetic failures derived from the frozen
  normalizer fixtures' shapes), the measurement harness, the decision
  note template.
- `justfile` — the `just bench` target (the spike's afterlife; the
  owner's numbers on demand).

### Shared files (exactly one owner per file — this change)

service.go, park.go, matcher.go, facts.go, consumer.go, seed_job.go,
detector_config.go, settings.go, breaker.go, fpolicy.go (Zone B);
routes_settings.go, openapi.go, serve.go, main.go (Zone D);
entityId.ts, api/types.ts, routes.ts, package.json (Zone F). No other
lane touches these while this slice is in flight; conflicts flag to
the master, never edit silently.

## The deltas from the canonical (recorded, with the why)

- **Org-tier authorship narrows to OWNER ONLY** (the review's
  content-blind catch): the canonical said "org owner/admin"; the
  ruling intersects edits-fingerprint_policy with
  bypasses-standing-filters (scope.go:363/:381) and the org admin
  fails the second — OrgContentScopes' empty bundle is the ruling,
  not a bug. Deliberate improvement over the canonical, recorded
  here per AGENTS.md rule 6.
- **The generation tag's exact spelling** c&lt;codeGen&gt;.e&lt;engineVer&gt;.
  g&lt;marker&gt; — the canonical's domainTag(type, codeGen,
  engineVersion, xIdentityConfigHash) tuple rendered as one TEXT
  fp_gen; the domain tag itself (host_hash.go's asyncDomainTag)
  already carries type + producer + gen, so the composite rides the
  existing fp_gen column unchanged (migration 00059 touches no
  fingerprint table — 00058's columns already answer).
- **The seed marker's staleness** extends beyond seedPlanesHash: the
  marker records its completed-under fp_gen and activation bumps
  codeGen — the review's "invalidated by ACTIVATION (not only
  config-hash)".
- **The kill-switch 409 surface** enumerates: create, draft, preview,
  activate answer 409; reads and listings stay 200 (a switched-off
  deployment stays inspectable — the canonical's "authoring and
  preview answer 409" read narrow).
- **The preview's N pins at 200** (the canonical left N unnamed):
  enough signal for merge/split counts, one pool slot's worth of
  work, the author's readable window.

## The vocabulary

testrun/testcase everywhere; the detector vocabulary adds det_
(row ids), DET- (display), js:g.|js:s.|js:p. (type names), draft/
preview/activate (the lifecycle verbs). The L-word does not appear;
the gate (scripts/check-vocabulary.sh) stays green.

## Zone D + E — the HTTP contract record (task 9, the contracts lane)

THE SURFACE (every route hangs off the VANTAGE project — the project
resolves the org through the middleware's stamp and is the authorship
FLOOR, project-settings:read|write on KindProject; the tier narrows
inside the domain through the port's Authorship):

    GET    /api/v1/projects/{project}/detectors                 list (+ capabilities)
    POST   /api/v1/projects/{project}/detectors                 create: meta + first draft (201)
    GET    /api/v1/projects/{project}/detectors/{id}            the row + the trail
    PATCH  /api/v1/projects/{project}/detectors/{id}            meta update
    DELETE /api/v1/projects/{project}/detectors/{id}            soft delete (204)
    POST   /api/v1/projects/{project}/detectors/{id}/drafts     a new generation (201)
    POST   /api/v1/projects/{project}/detectors/{id}/preview    200 | 422 | 429
    POST   /api/v1/projects/{project}/detectors/{id}/activate   200 (re-check, audit, notify)

THE PORT: `internal/jsdetector` (NEW) is the contract — the wire
shapes (they ARE the response bodies), the error classes (each maps
to one status) and the `Service` interface. The HTTP layer owns the
routes, the shapes, the error → status mapping, the DET- display law
(`displayId` = DET- + the LAST 7 chars, stamped by the handler), the
OpenAPI entries, the audit rows and the TENANCY boundary (the vantage
probe: an id outside the project's tiers answers the one 404). Zone B
implements `Service` on *triage.Service (or an adapter) and
serve.go wires it with `Server.SetJSDetectorService` — THE HANDOFF'S
ONE LINE (not yet written: the lane's zone). Until then the unwired
fallback keeps the shape: the probe's 404 everywhere else, the
switched-off 409 on in-vantage writes, 503 on in-vantage reads.

THE RULINGS THE SPEC WAS SILENT ON (recorded for review):

- **The vantage project.** The org and space tiers have no URL of
  their own here: one surface lists every tier the caller may author
  from a project (org + the project's current space + the project),
  `?tier=` narrows, create's `tier` picks the owner from the project's
  chain (`ownerId` overrides inside the org), and a project-tier row is
  addressed through its OWN project's URL. The preview's window is the
  vantage project's last 200 failing results the author can read.
- **The scope floor.** Writes ride project-settings:write (the
  maintainer+ bundle; the content-blind org admin is refused at the
  middleware); reads ride project-settings:read (viewer-reachable) and
  the handler scopes them to what the caller could author — a read
  never 403s at the handler, an unauthorable row is simply not found.
- **The 403 ordering (CORRECTED — the opus review's fix lane, item
  2).** The authorship FLOOR (no tier authorable) answers before the
  probe, so a write against a nonexistent id and against a live row
  reads the same. ON THE {id} ROUTES THE TIER'S LACK IS THE ONE 404 —
  not the tier's 403: an actor holding SOME tiers (a space admin
  filtered on one member project who still holds the project tier
  elsewhere) writing a live row of a tier they lack must read the same
  bytes as the same call on a nonexistent id and as the reads of that
  row. The first cut's tier 403 FOLLOWED the probe — and so revealed
  that the row existed while its reads answered 404, against the spec's
  "nothing may reveal whether the slug or row exists". The tier's 403
  (WHO + the tier's requirement, never the slug) survives on CREATE
  alone, where the tier check runs BEFORE the key lookup and leaks
  nothing. The domain's belt (jsWriteGate) keeps its tier 403 for a
  hand-built caller — unreachable on the wire, and it audits the
  refusal. ORACLE: it_detectors_test.go's blind-403 battery — all six
  {id} verbs, the org row by a project-tier author against a
  nonexistent id, byte-identical.
- **The {id} grammar.** The full det_ id or the DET- badge (the
  suffix probe; an ambiguous badge answers the 404 — the chip never
  guesses). A malformed id answers the same 404 (the no-oracle law;
  the sweeps' miss legs depend on it).
- **The 422.** A preview whose shuffled pass disagrees answers 422
  `detector_preview_nondeterministic` carrying the report (counts,
  samples, the two differing keys). The rate limit answers 429
  `detector_preview_rate_limited` + Retry-After. Only previews that
  RAN are audited (the refused one executed nothing).
- **The kill-switch order.** ACL, then the probe, then the switch: a
  non-author learns nothing from an OFF deployment; an author's write
  on a nonexistent id answers 404, on a live row 409.
- **The org-admin notification.** `detector.generation.activated` is
  the FIRST ORG-SCOPED event of the subscribable set (project "" — the
  re-seed spans every project the tier reaches). Both closed sets carry
  it (notify/model.go + plugin/manifest.go). `notify.Event` gains the
  org stamp (tailed, and carried through the digest rows so a buffered
  org event stays answerable at flush). The visibility gate's new
  GOVERNANCE branch answers the default audience: an active owner/admin
  member of the event's org and the instance plane see it; a content
  role (maintainer/developer/viewer) and every other org's member do
  not — the content-blind ruling inverted for governance. The me-plane
  lets an org member subscribe to an org-scoped event without naming a
  project (the project authorization is moot for it). The outbox row
  itself is Zone B's emission (the activation's transaction); the
  handler's audit row carries the re-seed obligation ("JS detector
  DET-… activated — N projects under this org re-seed").
- **The audit actions.** detector.create | update | delete | draft |
  preview | activate — the handler's rows (the authoring actions);
  the domain may add its own with a different action name.
- **The draft breaker key is the ROW's — (org, `draft:<row id>`),
  AGAINST the spec's `draft:<slug>` (the fix lane, item 3).** The
  spec's premise ("before the first activation there is no row id")
  does not hold: Create mints the row AND its first draft in one
  transaction, so every preview has a row id. Keyed by the slug,
  js:p.flaky in two projects and js:s.flaky beside them shared ONE
  (org, draft:flaky) circuit — one author's breaching previews opened
  another project's. The `draft:` prefix keeps the preview's circuit
  apart from the consumer's (org, row id) circuit of the same row (a
  breaching preview never opens the activated row's). ORACLE:
  TestJSDetectorServicePreviewBreakerKeyIsTheRow.
- **A seed pass that ran nothing writes NO marker (the fix lane, item 1
  — the review's MEDIUM).** The marker records the tag the pass
  completed under, and discovery skips a marker whose tag is current —
  so a pass whose chunk ran NOTHING must never reach it. The first
  cut's jsRunPinned never errored: the circuit open, the CPU pool down
  or the job failing whole all answered 0 facts, the cursor moved on,
  and the marker landed under the current tag — the 30-day window was
  never backfilled until another activation. THE RULING: a table-owned
  js: chunk reports DID NOT RUN (errJSDidNotRun) when its circuit is
  open, the pool is down, the job failed whole, or it answered NOTHING
  lawfully (every result a script error or a budget breach — the
  generalization of jsBatchOutcome's producer-failure rule); the pass
  returns the error WITHOUT the marker, as the registered-detector
  path's Detect error always did. A per-result breach or script error in
  an otherwise healthy chunk still completes the pass, and an
  all-decline script completes with zero facts. THE RETRY: the failing
  unit is RE-QUEUED at the sweep's tail (the documented "a failing
  unit stays pending" — the first cut popped it and went idle until
  the planes moved); the breaker's cooldown bounds the retry and the
  circuit gates the chunk's SCAN too (a refused chunk costs a point
  read). ORACLE: TestJSSeedPassThatRanNothingLeavesNoMarker (the
  circuit open → no marker, no run, the unit pending; it closes → the
  next pass stores; the pool down → the same) and
  TestJSSeedChunkDidNotRunBoundary (the table).
- **The re-seed count is the ROW's reach (the fix lane, item 4).** The
  org tier: every project of the org whose effective list names the
  type. The space tier: the owner space's MEMBERS alone. The project
  tier: the owner project ALONE — the first cut counted every project
  spelling the name, including siblings resolving it to their OWN
  different row (and ungrouped projects resolving it to none), none of
  which the seed job re-derives under the activated row. The owner
  narrows the candidates in the same read; the planes resolve per
  candidate as the seed job will. ORACLE:
  TestJSDetectorServiceReseedCountIsTheRowsReach.

THE ORACLES (it_detectors_test.go — the contract against a port
double; it_detectors_notify_internal_test.go — the governance rule;
notify/detector_event_test.go — the routing; the seeds of the
foreign-id matrix and the isolation sweeps — the probe's 404 on the
real batteries).
