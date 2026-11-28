# Tasks

SECURITY-CRITICAL (an out-of-process producer receives failure text and
returns identity): opus spec review before task 1, opus code review
after the last implementation task, fix-first verdicts get a fix round.
Every task names its ZONE (design.md section 10) and its ORACLE.
Implementers never commit; the master lands by strict pathspec and
re-checks the committed tree. Commands go through `just`.

- [x] 0. THE OPUS SPEC REVIEW (FIX-FIRST verdict, folded twice; the spot
      re-review APPROVED, with one optional amendment the master applied:
      the generation change's settings row, audit row and outbox row in
      one write transaction). The review rules on R1 to R12 (design section
      12) and on the adversarial list's completeness; its verdict is
      folded into design.md (section 14 maps each item). ORACLE: the
      review record; `npx --no-install openspec validate
      add-detector-plugin-protocol --strict` passes.
- [x] 1. THE ORACLE FIRST (ZONE P test only:
      `internal/plugin/testplugin/main.go` and a new
      `internal/plugin/detector_adversary_test.go`; ZONE T test only for
      the rows that need the consumer or the park). Extend the test
      plugin with a detector mode switch (test-only env) covering H1 to
      H6, F1, F3, G1 to G11, G13 to G16 as scripted behaviors, plus a
      request recorder for G12. The RED tests MUST COMPILE: the wire
      types and entry points they call land as STUB types and stub
      functions (returning "not implemented") in the same task, so the
      tests fail by assertion, never by a build error, and no test is
      `t.Skip`ped. Rows that need the consumer or the park (H7, H8, H9,
      F2, G8, G12) live in `internal/triage` against the REAL test
      plugin binary, not in the plugin package. ORACLE: the adversarial
      table in design section 5 exists as failing tests, one per row id,
      named by it, and `just check`'s build passes with them present.
- [x] 2. THE WIRE (ZONE P). `provider:triage.detector` in
      `resources.go` (new `triage` resource, `Since 1.2.0`);
      `PluginAPI` 1.2.0; the `detectors:` manifest key (types as
      `{name, role}`) and its load validation (shape, registry-global
      uniqueness among the loaded manifests, required with the
      capability, the owner-removed recompute and its audit row);
      `detector.describe` at handshake with the full validation of
      design 2.2 (role equals the manifest's, the name, description and
      warning caps, control and bidi refusal); the describe snapshot,
      the derived config key table and `DetectorProviders()`;
      `detector.detect` through `pr.call` (never `longCall`); the
      response parse with the raw-byte key check (design 2.3); the
      per-plugin rate limit on `log` notifications (G14); the host accessor
      `SpawnEpoch(pluginID) int64`, monotonic per spawn; the snapshot
      keeps the LAST VALID describe's name, description, warning and
      confidence while the plugin is down, restarting, disabled or
      stopped (cleared when the plugin is removed or its manifest
      changes); THE SENT CONTRACT (design 2.1: ErrNotSent for every
      refusal before the write, ErrPluginDead only for an unplanned death
      after it, ErrStopped for a written call a deliberate stop abandons,
      the `stopping` mark set before the shutdown notice, the answer read
      before the death channel). ORACLE:
      manifest tests (declared, missing, undeclared type, duplicate
      id-sorted `conflict`, owner removed, `refines` refused); H5 (the
      restarting-then-disabled arc), G13 to G15 (G15: the HERMETIC schema
      compile, found by the master's probe: a `file://` `$ref` was read;
      G16: an exponential schema refused at describe, found by the
      review of record); THE CONFLICT AUDIT (`detector.plugin.conflict`,
      one row per conflicted type when the winner or the loser set
      differs from the previous load's declarers, including the first
      sight: design 2.2's ruling); the generated reference as valid MDX
      (angle brackets AND braces escaped outside code, the scanner and
      the docs site's own compiler on the real page, the compiler row
      skipping only when the toolchain is absent) and the describe rows
      green; an old 1.0.0 plugin loads unchanged.
- [x] 3. THE ADAPTER AND THE BRIDGE (LANDED a12bc8ce and cebace9d; the wire's review of record in four rounds) (ZONE T). `plugindetector.go`: the
      `plugin:` family adapter (`FamilyDetector`, atomic snapshot), the
      bridge `FingerprintHook` (one per detector of every plugin that
      declares detectors, whatever its state; `Types()` and `ID()` from
      the manifest; per-call liveness), the request builder (needs only,
      caps, `i`), the answer validation (design 2.3 and 5.3, the one Key
      law through `ValidProducerKey`), the `<pluginId>/<detectorId>`
      and `p<gen>.g<marker>` identities, the save-time config
      validation through the derived key (`detector_config.go`).
      `service.go` registers the family. ORACLE: the registry answers
      async for every plugin name, `unregistered` for an unowned one;
      G2 to G11 green; the Keys-only wire pin (`host_hash` untouched,
      the request has no identity); the two-plugins-one-detector-id
      config test.
- [x] 4. THE GROUPING, THE SEED PATH, CONCURRENCY AND PROBE (LANDED 5936d651, 14c2da59, f0030540; the final review, its addendum and the third pass) (ZONE T:
      `fingerprint_hook.go`, `consumer.go`, `seed_job.go`). Replace the
      all-hooks-get-everything batch with `(org, detector, generation,
      config hash)` groups of enabling projects only, in the consumer
      AND in `seedChunkPinned` (the seed's plugin path calls the
      per-detector group method, never `runFingerprintHooks` over every
      hook); the bounded concurrent worker set; the one-in-flight lock
      at the bridge per plugin process, shared by the consumer and the
      seed job (a seed chunk defers non-blocking); skipped groups record
      NO outcome and leave breakers alone, with the rotating start
      order; the 3-budget per-batch cap with the probe counted in it; the seed
      deferral as the sentinel `errSeedDeferred` (stops `seedPass`
      without the completion marker, no outcome, not logged as a
      failure); the `SpawnEpoch(pluginID)` accessor consumed from
      `host.go` (task 2 adds it);
      the determinism probe (first batch after spawn, every 16th, its
      timeout recorded, its rejection scoped to the probed group); the
      health record keyed per `(org, producer)` with the new accessors;
      `AttachFingerprintHooks` keeping outcomes it does not replace; the
      explicit per-producer reset an operator's enable calls (a crash
      respawn resets nothing: ORACLE: a respawn keeps each org's
      consecutive-failure count, an enable zeroes it); the DEAD plugin
      branch in `BumpGenerationOnIdentityChange` removed (design 2.2's
      ruling: a config change on a plugin detector never bumps a
      generation and never writes a marker; ORACLE: a config change on
      a plugin detector leaves the generation and the marker untouched);
      the
      seed marker's generation leg on the plugin path (design section
      9). ORACLE: the cross-org isolation test as a DISTINCT oracle (org A's
      failures present in the store, the plugin enabled for org B only,
      and the recorder asserting zero of A's bytes; the triage review
      found this missing: the request recorder covered the consumer's
      own-org bytes only); the seed-job
      isolation test (a project's seed reaches only its enabled
      detector's plugin); H7, H8, H9, F2, F3; the one-in-flight
      no-pile-up test; the per-org breaker and health independence
      test; the attach-keeps-JS-outcomes test; the marker-goes-stale
      test; the deferred-chunk test (the consumer holds the lock during
      chunk 2: the marker stays absent, the next tick completes the
      unit); the retry set's liveness (an id absent from the batch or
      outside every built group leaves it; one org cannot fill the
      producer's cap; a partly served group notes its unsent chunks as
      skipped); the stored-config oracle (a value that fails a later
      describe: the group refused unsent, health `config-invalid`, no
      breaker count, nothing at the recorder); the substrate's own suites green UNCHANGED
      (`jsbreaker_key_test`, `park_test`, `dpolicy_test`).
- [x] 5. THE CLASSIFICATION (LANDED 5936d651, with its rulings folded: a crash respawn keeps the per-org counts) (ZONE T: `park.go`). The arm order of
      design 5.4: the `plugin_disabled` deterministic cause and the
      transient not-running arm BEFORE the breaker arm, read from the
      plugin state through the bridge; arm 5 reading the per-org
      plugin health. ORACLE: the classifier table test over the host's
      six states, the conflict and unregistered rows of design 2.1's
      table (each to its cause and determinism); a down plugin reads
      owned, never `unregistered`; H1's end state (three hangs to
      `plugin_disabled` to an immediate fallback, no park hour);
      kill-switch and breaker arms unchanged.
- [x] 6. THE PRODUCTION WIRING (LANDED b3bab22b, d1d1465c, de30de5a, 36888dd4) (ZONE S:
      `internal/server/routes_plugin.go`, `cmd/testorama-srv/serve.go`).
      `AttachFingerprintHooks` at every host load and reload, and
      unwired when a reload turns plugins off or a rebuild fails (no
      attach at an enable or a disable: the live host pointer makes it
      a no-op); an explicit reset of the producer's per-org triage
      records when an operator enables it (design 3's two reset
      moments), synchronous in the enable path so an oracle can read
      the record right after; the generation-change audit row, the
      `detector.generation.activated` event to each org whose projects
      enable the plugin's type (design section 9; the marker's generation
      leg is task 4's). ORACLE: an end-to-end integration test with the
      REAL test plugin process (ingest to a plugin-typed defect, and the
      disable and enable round trip); F4, F5, F6; a reload that REBUILDS the host when the discovered plugin
      directory's contents changed (not only when the plugins settings
      changed), so the owner-removed scenario holds on a plain reload:
      the oracle removes the plugin directory and reloads with no
      settings edit; the persisted last-described generation (a settings row compared on
      every describe including the first after boot; the audit row and
      the event fire once on a restart with a bumped generation and not
      at all on a restart with the same one); `displayId` of the event
      is the producer id; the admins-are-told test (two enabling orgs
      notified, a third not); the
      org-stamped-key-with-`plugins:write` refusal
      (`instancePlaneGate`).
- [x] 7. THE SURFACING (LANDED 5936d651, 14c2da59; the candidates read's fourteen fields agree across its five surfaces) (ZONE T: the `PluginCandidate` builder in
      `plugindetector.go`; ZONE S:
      `internal/server/routes_detection_policy.go` and `openapi.go`;
      `jsdetector.PolicyCandidate` is NOT edited). The candidates read's
      `plugins[]` and `tier0`, `configKey` on each entry, metadata only, under
      `project-settings:read`, additive. ORACLE: the OpenAPI drift and
      golden tests extend; a previous-shape client test; a leak test
      (no directory, digest, environment, stderr, schema text); the
      three-active-patterns scenario; THE ENABLING-ORGS QUERY OF THE
      ACTIVATION EVENT honours the deploy plane (the final seam review's
      finding 1: with the type enabled only through the boot active set,
      the bump writes the audit row and ONE event per enabling org); the
      event's project count covers only the types the producer owns
      (finding 4: a conflict loser's describe misleads no admin); THE CONFLICT LOSER IS LISTED (the
      docs lane found the read skipped a type's non-owner entries, so the
      editor showed one row and the Conflict chip and the ownership note
      could never render; design 2.1's table is the law): each loser a row
      with `state` `conflict`; the wire stays at its fourteen fields (the
      editor derives the other declarers from the rows; RULING: no
      `alsoDeclaredBy` or `conflictsWith` on the wire); the OpenAPI's
      `pluginId` is 'the declaring plugin's id'; the pins in
      it_plugin_detectors_test.go and the candidates helper (by type
      alone: a loser silently overwrote the owner) are amended.
- [x] 8. THE CUSTOMS KIND (LANDED 5936d651; the kind read-only behind the allow-list AST) (ZONE T: NEW `customs_kind.go` only). The
      kind vocabulary `DetectorKindOf` and the descriptor, with the
      active count and highest priority taken from the existing
      `ListCustomPatterns`. NO `Resolve` (design section 7: nothing
      would call it, the gate would be a tautology). READ-ONLY zone
      (design section 10). ORACLE: see task 9.
- [x] 9. THE CUSTOMS COMPOSITION GATE (LANDED 5936d651) (ZONE T tests). (a) A
      `DetectorKindOf` table over every real `match_source`, `link_kind`
      and `proposed_by` value the tree can write, plus the unknown
      default, and the descriptor's `active` count against a mixed
      active and inactive fixture; (b) an ALLOW-LIST AST test: the
      `customs_kind.go` file may call only the named functions (so
      `customCandidatesTx`, `attachCustomLinkTx`, `regexp`, any
      `overrideMatcher` construction and any SQL fail it); (c) the order
      law through `resolveMatchTx` with a REAL plugin primary (the real
      test plugin): a replace or standalone custom beats it, a
      supplement composes with its match; (d) `custom_patterns_test`,
      `custom_patterns_fix_test` and `confirm_pattern_test` green
      UNTOUCHED; (e) `git diff` over the read-only list is empty.
      ORACLE: those five, run in `just check`.
- [x] 10. THE POLICY EDITOR (LANDED b771383c, 3adb3b00; the opus UI review on live screenshots, two rounds) (one item added from the real-data
      screenshots: the JS-off note is worded to speak only of JS types,
      requirement 'The JS-off note speaks only of JS types'; component half LANDED at `b771383c`, opus UI
      review approving; the journey step follows the server side; ZONE W; the `testorama-design` skill and
      DESIGN.md first). SEQUENCED AFTER `fix-ledger-sweep-1` HAS
      LANDED (it holds `DetectionPolicyChain.vue` and
      `routes_detectors.go` until then; this task touches the former
      only after, and never the latter). Plugin types in the three
      per-role chains with their states and warnings (escaped text),
      the unregistered typed entry kept, the tier-0 note, 390 and 1440
      layouts, reduced motion respected, the design-system laws (L1 to
      L20) green with the ratchet lists still EMPTY; a
      `web/STYLEGUIDE.md` entry for the new state chips
      (`running | starting | down | disabled | conflict | unavailable`);
      the JOURNEY (the policy picker's precedent): enable a plugin type
      from the picker, see its state, disable the plugin, see the honest
      note. ORACLE: component specs for every web scenario; the journey
      spec; visual verification with screenshot evidence; the opus UI
      review.
- [x] 11. THE DOCS (LANDED fb857d59, d1a1465c; twenty-one numeric claims cited to source lines) (ZONE G). `write-a-plugin.md` gains the detector
      provider section (manifest, describe, detect, the Key law, the
      adversarial contract in plain terms, generation discipline); the
      regenerated plugin reference and `schemas/plugin-protocol.v1.json`;
      `guides/defects.md` (the chain's plugin rows, the tier-0 note).
      ORACLE: `docs_drift_test.go` and the docs build green (the docs
      build is a real gate: it was red at HEAD from a bare `<slug>` in the
      generated reference, committed at a12bc8ce, and no test saw it);
      vocabulary gate (grep for the banned word is zero); every numeric
      claim cited to a source line.
- [x] 12. THE GATES AND THE REVIEW (DONE: every gate green on the committed tree; the final review in five passes and three fix rounds after it, the last two by the fallback reviewer while the opus reviewer's quota was out, that reviewer's own gates on disk all green; APPROVED to archive on 2026-11-28; CONFIRMED by the opus reviewer the same evening, on its own evidence: its gates green at `977f37d4`, the seven legs of `cbaeb5d2` and `a9f855af` each killed 3 of 3 re-run by itself, the reap probe clean, and the six rulings seconded with their reasons, design section 14). `just check`, then a fresh-context
      OPUS code review (security-critical), then a fix round, then
      the master lands by pathspec, the committed tree re-checked,
      archive with the three archive notes: the rulings as finally
      ruled, the deferrals ledgered with their reasons, the umbrella
      ticked (S4b delivered).

Tasks 1 and 2 LANDED at `a12bc8ce` (the wire, zone P). Review of record: opus, four rounds (ten spec items and three spots before any code; then five wire items, the dynamic-reference hole and one correction), APPROVED on a twenty-seven-position probe. Row G16 and the hermetic compile (G15) were added by that review and by the master's probe, not by the first spec.
