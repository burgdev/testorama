# Tasks

Every task names its ZONE (design.md's map) and its ORACLE (the
check that proves it). The spike (task 1) gates every engine task
after it; the pipeline law applies per task (spec reviewed, work,
fresh-context review, fix rounds — implementers never commit).

- [x] 1. THE SPIKE (ZONE H: internal/script/bench/ + justfile;
      go.mod UNTOUCHED until the decision). The reference detector
      script (parse, normalize, group-shape keying — the purity
      API's realistic middle) over the named corpus (the generator
      corpus derived from the frozen normalizer fixtures' shapes,
      50k failures): results/s/core, p99 per 500-result batch, the
      fresh-context cost per result, and the parse-vs-bytecode-vs-
      frozen-globalThis comparison. ORACLE: the numbers table +
      the recorded decision — the MASTER decides when the floor
      holds (p99 ≤250ms/500-batch AND ≥200 results/s/core
      provisional), the OWNER when it is missed (the goja child's
      numbers + the binary-size delta go with it); wazero (and
      goja+regexp2 on the fallback) enter go.mod only here; `just
      bench` runs the harness forever after; the sandbox-worker
      slot (main.go:79-85) reserved for the fallback only.
      [2026-11-25: DONE — the numbers, the verdict and the armed
      fallback live in design.md's THE SPIKE RECORD; the floor
      MISSED on wazero (best arm p99 1497ms), goja HOLDS both
      (5813/s, p99 98.6ms) — the go.mod fold rides the owner's
      call; the recipe landed as `just bench-js` (the spike's
      nested module at internal/script/bench/); the vendored
      engine + the import-section parse test also landed (task 2
      prep): internal/script/engine/ + internal/script/imports*.go]
- [x] 2. THE VENDORED ENGINE + STUB-WASI (ZONE A:
      internal/script/{engine,wasi}.go + vendor/). The pinned
      QuickJS-ng .wasm (revision ≥2024 — the regex engine calls the
      interrupt check), the checksum + reproducible recipe (-z
      stack-size=1MB), the stub set = the module's EXACT import
      section (clock constant, random fixed seed, fd_write
      discarded, proc_exit/args_*/environ_*/fd_close/fd_seek/
      fd_fdstat_get/fd_prestat_get, env.should_interrupt; extras
      EBADF/ENOSYS; proc_exit traps), WithMemoryLimitPages(1024) +
      JS_SetMemoryLimit(48MB) + JS_SetMaxStackSize(768KB), the
      compiler/interpreter mode split. ORACLE: the import-section
      parse test (imports ⊆ allowlist, ZERO path_*/sock_*/
      poll_oneoff, env.should_interrupt listed); the checksum
      reproduction fails the vendor step on drift; the adversarial
      list (infinite loop, deep recursion, repeat(1e9),
      catastrophic regex, oversized output, OOM-as-JS-exception)
      passes on the chosen engine.
- [x] 3. THE PURITY + INTERRUPT + POOL (ZONE A:
      internal/script/{purity,pool}.go). The JS-layer throws
      (Date/Math.random/performance/Intl/WeakRef/error-stacks), the
      host loops key(result) (the batch never shown), the
      env.should_interrupt budget (deterministic op count + the
      slot's wall deadline), per-result instantiation with
      WithCloseOnContextDone(true), the pool (min(4, GOMAXPROCS)
      default, consumer > seed > preview, one concurrent preview
      per org, ErrDetectorBudget wired). ORACLE: each determinism
      layer's own test; the shuffled determinism (a batch-position
      script rejected); the one-slow-result isolation (499 healthy
      results store facts while the spinner breaches once); the
      429 detector_preview_rate_limited + Retry-After shape.
- [x] 4. THE TABLE + MIGRATION (ZONE C: 00059 both dialects).
      js_detectors ((org_id, tier, owner_id, slug) partial-unique
      under soft delete; det_+ULID ids) + the immutable
      js_detector_generations (draft/active/retired, NO cascade
      from the row delete — the audit trail survives). ORACLE: up/
      down on sqlite AND postgres; the slug-reuse probe (a new row
      id → new hashes — HostHashKey's tag embeds the row id); the
      generations' immutability (no UPDATE path exists).
- [x] 5. THE REGISTRY ADAPTER + RESOLVER + GENERATION TAG (ZONE B:
      jsdetector.go NEW + detector.go (the prefix-owner slot: the four
      readers fall through to the family adapter) + fpolicy.go +
      service/park/matcher/facts/consumer/
      seed_job/detector_config/breaker).
      ORACLE adds: the four registry readers answer primary/high for a
      `js:` name with NO exact owner, without a project in hand; switch
      off + no live row → unregistered (distinct from kill_switch_off). The ONE js adapter owning
      the family; the project-aware resolver threaded through the
      classifier's ownership arm, the fact read, parkResultTx's
      detID, StorePluginFacts' producer, the breaker key — all the
      ROW's id; the composite fp_gen c&lt;codeGen&gt;.e&lt;engineVer&gt;.
      g&lt;marker&gt; with codeGen from the ACTIVE generation and
      engineVer the .wasm checksum; the consumer's (project,
      generation) split; the seed marker's activation invalidation
      + the per-chunk generation pin. ORACLE: the threading points
      assert the row id end-to-end (a same-slug second org hashes,
      parks and breaks independently); a mid-chunk activation never
      mixes tags; the existing types stay byte-identical (the
      equivalence corpus).
- [x] 6. THE AUTHORSHIP ACL (ZONES B+D: jsdetector.go +
      routes_detectors.go). Org tier OWNER ONLY (the content-blind
      intersection); space tier = space admin bypassing standing
      filters on EVERY member project (an explicit filtered
      project grant fails closed); project tier maintainer/admin;
      never developer/triage; the authoring-time check + the
      ACTIVATION re-check (recorded). ORACLE: the 403 body names
      who and the tier, reveals nothing about the slug's existence
      (the same 403 for a nonexistent slug); the stale-authorship
      draft refuses activation.
- [x] 7. THE POLICY-SAVE HOOK + PLANE GRAMMAR (ZONES B+D:
      routes_settings.go + fpolicy.go). The save-time hook
      resolving js:* against the table in the SAVING plane's org
      (works with the kill switch off); instance/boot reject js:*;
      org lists js:g. only, space +js:s., project +its own js.p.
      ORACLE: the cross-org 400 (org B naming org A's slug —
      nothing executes); the plane-grammar 400s; the off-switch
      save still resolves and 400s identically.
- [x] 8. THE KILL SWITCH (ZONES B+D+E: settings.go + serve.go +
      routes_detectors.go + config docs). triage.js_detectors *bool
      (nil = default OFF; the pointer pattern; wired at service
      construction); the metadata-only adapter when off (the dead
      cause assertable); create/draft/preview/activate → 409 with
      the reason, reads/listings → 200. ORACLE: with a live row +
      enabled[] and the switch off, the classification is
      kill_switch_off (not unregistered), immediate fallback,
      match_source='fallback', and the four writes 409 while the
      reads 200.
- [x] 9. THE CONTRACTS + NOTIFICATION (ZONE D+E: routes_detectors.go
      + openapi.go + notify). CRUD/draft/preview/activate shapes;
      the preview's N=200 over the author-readable window (merge/
      split counts, sample groups, the shuffled-second-pass
      mismatch report); the 429 code; OpenAPI table + components
      (drift + golden tests extend); MCP RULED OUT (the reason
      recorded in design.md); activation emits
      detector.generation.activated (SubscribableEvents extended;
      the org's admins the default audience). ORACLE: the drift/
      golden tests green; the preview contract test (counts,
      samples, mismatch verdict, the rate-limit shape); the
      activation's audit row + the admins' notification both land.
- [x] 10. THE AUTHORING GUI (ZONE F: web/). The tier-scoped list,
       the meta form, the CodeMirror 6 editor (stored code as
       UNTRUSTED TEXT — never evaluated in the browser, CSP
       unchanged), the preview diff view, the activate flow with
       the staleness re-check surfaced; DET-&lt;last7&gt; display ids;
       the testorama-design process + tokens; the ratchet lists
       stay empty. ORACLE: the designSystemLaw suite green; the
       visual verification (screenshots against the tokens, the
       opus UI review per the pipeline law); the editor's save
       path round-trips the stored bytes.
- [x] 11. THE DOCS (ZONE G). docs-site/docs/guides/js-detectors.md
       (the scripting how-to + the security model: authorship,
       purity, the sandbox, the kill switch) +
       self-hosting/configuration.md + docs/_docs-cli/config.md
       (the knobs' env spellings). ORACLE: the named files exist
       and render; the vocabulary gate stays green (the L-word:
       zero).
- [ ] 12. THE ORACLE SWEEP (all zones). The per-engine adversarial
       list end-to-end on the integrated tree; the substrate
       regression (park causes, breaker→fallback, the cap, the
       host-hash boundary — the sandbox never sees a hash input);
       `just check` green on the committed tree. ORACLE: every
       item of the spec's scenario list demonstrated by a test
       that fails when the ruling is violated.
