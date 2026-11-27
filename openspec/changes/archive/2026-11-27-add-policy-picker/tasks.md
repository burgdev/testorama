# Tasks

Ordered: the reads first (the web depends on them), then the web, then
the zones and the docs, then the gates. Every task names its ZONE (the
files it may touch — `design.md` §8) and its ORACLE (the command and
what must be true). Commands go through `just` only. Nobody commits.

## S — the two server reads (design.md §3, §8 Zone S)

- [x] 1. The candidates port: add the `PolicyCandidate` wire shape
  (metadata only: id, displayId, type, slug, name, description, tier,
  ownerId, activeGenerationId, draftGenerationId, nameable, reason) and
  the `Service.Candidates(ctx, v, plane)` method to the jsdetector
  port; the unwired fallback answers 503.
  - ZONE: `internal/jsdetector/port.go`; the fallback in
    `internal/server/routes_detectors.go`.
  - ORACLE: `just testf 'TestGrammar|TestDisplayIDLaw|TestTypeNameAndTier' ./internal/jsdetector`
    stays green, and the compile-time assertion
    `var _ jsdetector.Service = (*Service)(nil)`
    (`internal/triage/jsdetector_service.go:129`) fails to build until
    task 2 lands.
- [x] 2. The candidates read in the triage service: every live row in
  the PLANE's vantage (the `List` query, ordering and batched
  generation handles), WITHOUT the authorship filter; `nameable` and
  `reason` per the plane grammar; `plane=project` served, any other
  plane the `InvalidError`.
  - ZONE: `internal/triage/jsdetector_service.go`;
    `internal/triage/jsdetector_service_test.go`.
  - ORACLE: `just testf 'TestJSDetectorPolicyCandidates|TestJSDetectorServiceListing' ./internal/triage` —
    a caller holding the project tier alone receives the org row and
    the space row; another org's row and another project's `js:p` row
    are absent; a row with no active generation carries an empty
    handle; `plane=space` is refused; the existing listing test is
    unchanged (GET /detectors still filters by authorship).
- [x] 3. The effective walk: `EffectiveFingerprintPolicy(ctx, project)`
  answering the contract of design.md §3.1 (`stored` with dialect,
  `fields` with effective/source/inherited/inheritedSource and the
  `enabled` halves, `layers` outermost-first, `ignored`, `vocabulary`,
  `limits`). `fpCfgFor` is not edited.
  - ZONE: `internal/triage/fpolicy_read.go` (NEW);
    `internal/triage/fpolicy_read_test.go` (NEW).
  - ORACLE: `just testf 'TestEffectiveFingerprintPolicy' ./internal/triage` —
    (a) EQUIVALENCE: over the plane matrix of `dpolicy_test.go` (every
    plane set, legacy and detection spellings, an empty `enabled`, a
    corrupt org row) each `fields.*.effective` equals `fpCfgFor`'s cfg
    field for field; (b) PROVENANCE: every `source` is the innermost
    plane that spelled the field, and `inherited` equals the walk with
    the project layer removed; (c) HONESTY: the corrupt plane is in
    `ignored` with the parse error and the answer is complete; (d) the
    vocabulary carries `triage.AssertionStrictWarning` verbatim and the
    js family's declared role and confidence; (e) `limits` is
    `{16, DetectorMaxTypes, 4096}`.
- [x] 4. The rewrite recipe: for a legacy project layer with a
  mappable field, the detection-dialect layer that preserves today's
  behavior, offered only when it passes the project plane's whole save
  path (`ValidateFingerprintPolicy`, `CheckJSPolicy` with the project
  vantage, the detector cap), plus the `drops` list.
  - ZONE: `internal/triage/fpolicy_read.go`;
    `internal/triage/fpolicy_read_test.go`.
  - ORACLE: `just testf 'TestLegacyRewriteRecipe' ./internal/triage` —
    for every legacy fixture: the recipe passes both validators;
    applied as the project layer it resolves to the same matching type
    and the same async names as before, and its active sync types are
    a superset of today's; a layer with only formula knobs offers no
    recipe; a recipe the save path refuses is `blocked` with the
    server's reason.
- [x] 5. The routes, the scopes, the OpenAPI:
  `GET /api/v1/projects/{project}/detection-policy` and
  `GET …/detection-policy/candidates` behind
  `project-settings:read`; unknown project 404 `project-not-found`;
  `plane` other than `project` 400 `bad-plane`; the mount line; the
  table entries and component schemas; the golden regenerated.
  - ZONE: `internal/server/routes_detection_policy.go` (NEW);
    `internal/server/server.go` (ONE line in `routes()`);
    `internal/auth/routes.go` (two rows); `internal/server/openapi.go`;
    `api/openapi-v1.json` (generated).
  - ORACLE: `just openapi` then `just testf 'TestAuthSpecsMatchMountedMux|TestOpenAPITableMatchesMountedRoutes|TestOpenAPIGolden' ./internal/server`
    green, and a second `just openapi` leaves `api/openapi-v1.json`
    byte-identical.
- [x] 6. The server IT over the two-org `jsHookWorld`.
  - ZONE: `internal/server/it_detection_policy_reads_test.go` (NEW).
  - ORACLE: `just testf 'TestDetectionPolicyReadsIT' ./internal/server` —
    (a) the candidates of the ungrouped `p_hook` are `js:g.shared` and
    `js:p.pone`, never `js:p.pzone` nor org B's `js:g.foreign`; after
    moving `p_hook` into `spc_hook` the read also answers
    `js:s.sone`; (b) a read-scoped token reads 200 on both routes, a
    token without `project-settings:read` is refused, an unknown
    project answers 404 on both, `?plane=space` answers 400
    `bad-plane`; (c) after `PUT /settings` with the form's body
    (primary and enabled naming `js:p.pone`) the effective read reports
    `source: project` for both fields and `inherited` equals the
    pre-save effective; (d) a hand-corrupted org row lands in
    `ignored` and the answer is still 200; (e) a legacy project layer
    reads `dialect: legacy`, and its `rewrite.layer` PUTs with 200.

## W — the web (design.md §4–§7, §8 Zone W)

- [x] 7. The typed client and the wire types: the two reads, the
  `plane` parameter, the wire interfaces.
  - ZONE: `web/src/api/detectionPolicy.ts` (NEW);
    `web/src/api/types.ts`.
  - ORACLE: `just dev web vitest` with the NEW
    `web/tests/detectionPolicyApi.spec.ts` pinning the exact paths
    (`/api/v1/projects/<id>/detection-policy` and `…/candidates` with
    `plane=project`) and the error normalization.
- [x] 8. The pure model: parsing a stored layer of either dialect into
  the draft; composing the PUT body (unset fields omitted, no
  null-valued key, the `detectors` value carried unchanged); the
  guard of design.md §4.4; the sentence of §4.3; every UI string in
  one module.
  - ZONE: `web/src/components/settings/detectionPolicy.ts` (NEW).
  - ORACLE: `just dev web vitest` with the NEW
    `web/tests/detectionPolicyModel.spec.ts` — the body for a draft
    with one field set has exactly that key; a stored `detectors` map
    is deep-equal after an unrelated edit; no composed body contains a
    null-valued key; each guard violation names its entry; the
    sentences for `top`, `auto`, an async primary with and without a
    fallback, and both suggest clauses are pinned; every string passes
    the product-words law (no em dash, no "generation", no tier
    jargon).
- [x] 9. The primitive's org plane: `InheritLayer['plane']` gains
  `'org'`, `PLANE_WORD` gains the word, and the Inherit title's `via`
  clause enumerates the layers present.
  - ZONE: `web/src/components/settings/inheritable.ts`;
    `web/src/components/settings/InheritableSetting.vue`;
    `web/tests/inheritableSetting.spec.ts`.
  - ORACLE: `just dev web vitest` — the new case (a chain with an org
    layer names "the org" and the title reads "the space, then the
    org, then global, then") passes and every existing case is
    unchanged; `just web` (vue-tsc) green.
- [x] 10. The Active types row: the windows, the candidates, the typed
  plugin entries, the stored-but-forbidden rows; the states S1–S3, F1,
  E1, E2, N1, K1 of design.md §5; the `assertion_strict` warning.
  - ZONE: `web/src/components/settings/DetectionPolicyActiveTypes.vue`
    (NEW).
  - ORACLE: `just dev web vitest` with the NEW
    `web/tests/detectionPolicyActiveTypes.spec.ts` — each state
    renders its note; a disabled row cannot be ticked and emits
    nothing; `message` and custom patterns never render; the plugin
    field refuses a malformed and a duplicate id; the warning shows
    only while `assertion_strict` is ticked.
- [x] 11. The chain: the Matching type select, the Fallback select, the
  ordered Suggestions list, the sentence.
  - ZONE: `web/src/components/settings/DetectionPolicyChain.vue` (NEW).
  - ORACLE: `just dev web vitest` with the NEW
    `web/tests/detectionPolicyChain.spec.ts` — the exact option sets
    per role (D3); Move up / Move down reorder and are keyboard
    reachable; each suggest row shows its confidence; the sentence
    changes with the draft, not with the stored layer.
- [x] 12. The form: the load of both reads, the four
  `InheritableSetting` rows (`pinnable` never passed, `can-edit` by
  `canMaintainProject`), Manual seeding from the effective value, the
  carried line, the read-only facts, Save / Stop overriding / Discard,
  the inline refusal, the legacy panel and the rewrite confirmation,
  the invalid-row state.
  - ZONE: `web/src/components/settings/DetectionPolicyForm.vue` (NEW).
  - ORACLE: `just dev web vitest` with the NEW
    `web/tests/detectionPolicyForm.spec.ts` — the PUT body of the
    loop scenario; the DELETE when the draft sets nothing; the hook's
    400 rendered as the alert with focus moved; a legacy layer is
    read-only until the dialog's confirm PUTs the server's recipe; a
    viewer gets disabled selectors and no actions.
- [x] 13. The shell: the `TOPICS` entry after `detectors`, the mount at
  the project scope, the two `ScopeEmptyState`s (design.md §7), the
  `focus` passthrough and the malformed-`focus` cleanup.
  - ZONE: `web/src/views/SettingsView.vue`.
  - ORACLE: `just dev web vitest` with the NEW
    `web/tests/settingsDetectionPolicyMount.spec.ts` — the nav entry
    `settings-nav-detection-policy` exists; project scope mounts the
    form; global and space render the empty state with the exact
    titles and the "Open a project" action; a malformed `focus` is
    removed by a replace, a well-formed one reaches the form.
- [x] 14. The handoff: the activation result's in-app link (new tab,
  `withFlags` + `router.resolve`, `focus` = the activated row's type),
  the reworded lead-ins, the link texts.
  - ZONE: `web/src/components/detectors/DetectorActivateDialog.vue`;
    `web/src/components/detectors/detectorCopy.ts`;
    `web/tests/jsDetectorsCopy.spec.ts`;
    `web/tests/jsDetectorsEditor.spec.ts` (the dialog's link case).
  - ORACLE: `just dev web vitest` — the result's href resolves to the
    Detection policy topic of the same project with
    `focus=js:p.checkout-shapes` and carries `target="_blank"`; the
    two link texts by `reseedProjects`; the guide-anchor test still
    passes (the anchor survives).

## Z — the zones and the docs (design.md §8 Zones G, D9)

- [x] 15. The orphan-rule fix: the `JS-DETECTORS` bucket (the design-law test's existing name) in the archived
  design-system zone map placing `web/src/components/detectors/**`.
  - ZONE: `openspec/changes/archive/2026-11-24-add-design-system/zones.md`.
  - ORACLE: `just check-design-zones` exits 0 (at HEAD 72bcbaeb it
    exits 1 with the 7 detector files as orphans); no new orphan from
    this change's files.
- [x] 16. The docs: the guide's "Add the detector to a policy" section
  leads with the editor (Settings → Project → Detection policy) and
  keeps the API example; the heading is byte-unchanged; the settings
  guide gains the topic bullet.
  - ZONE: `docs-site/docs/guides/js-detectors.md`;
    `docs-site/docs/guides/projects-settings.md`.
  - ORACLE: `just docs build` green; `rg -n '^## Add the detector to a policy' docs-site/docs/guides/js-detectors.md`
    answers exactly one line whose text is byte-identical to HEAD
    72bcbaeb's (the section moves no heading and keeps its anchor);
    `just dev web vitest` keeps `web/tests/docsLinks.spec.ts` and the
    anchor test green.

## G — the gates

- [x] 17. The journey: on the real scratch server, the builtin loop —
  the deep link with `focus=case_top` focuses the window's row, the
  tick and a matching type save, a reload shows the project as the
  source, Stop overriding returns every row to Inherit. The JS-row
  states stay in the component specs and the server ITs (the journey
  server runs with the runtime off, so no detector can be created
  there).
  - ZONE: `web/tests/journey/settings-detection-policy.e2e.ts` (NEW).
  - ORACLE: `just journey` green with the new journey.
- [x] 18. The lane gates and the reviews: `just check`; `just web`
  (vue-tsc on BOTH projects — the release truth); the law suite
  (`web/tests/designSystemLaw.spec.ts`, the ratchet lists stay
  empty); the vocabulary gate; screenshot evidence at 390 and 1440 in
  both themes for the states of design.md §5 and the empty states of
  §7; the opus UI review live.
  - ZONE: none beyond the above (evidence goes in the report).
  - ORACLE: `just check` and `just web` exit 0; the screenshot set
    named in the handoff report; the UI review's verdict recorded.
- [x] 19. SERVER HALF, FIX ROUND 1. (the round was interrupted by the provider's five-hour usage cap at 19:40 on 2026-11-26; it continues on sonnet from the tree's state; the sonnet continuation was interrupted by the Claude usage cap at 20:38 and resumes at 22:00) The fresh-context code review returned
  FIX-FIRST: two P1 and five P2. ZONE: Zone S (the thirteen files of the
  server half's pathspec). ORACLE: each strengthened pin red against the
  break it guards, then green.
  - P1: the rewrite recipe is the minimal rewrite (design §3.1, §3.3
    item 1): `enabled` omitted unless it must be spelled; `pins` named.
  - P1: the equivalence oracle cannot catch a dropped attribution. Add
    the converse (the innermost applied layer that spells the knob is
    the source) and assert every seeded `ignored` entry appears and no
    unseeded one does.
  - P2: "REPEATABLE READ, read-only" holds only on Postgres. The comment
    says what SQLite gives; a test mutates the row between the runs.
  - P2: the existence probe binds `org_id`; org A on org B's project is
    the unknown-project 404, on both routes.
  - P2: the 4096 cap is pinned behaviourally through `PUT /settings`.
  - P2 (ruled: intended): the raw per-plane layers are the policy key's
    own rows; a pin asserts no other key is read.
  - P2: the seam matches the key argument, not a substring.
  - Not blocking: the oracle's cost (§3.3 item 12).
- [x] 20. The re-review of the server half after fix round 1: APPROVED. Landed at `4ec488d7` (thirteen files; `beforeSource`'s description no longer lists the project plane). Non-blocking notes for a later round: the common omitted-enabled recipe is only unit-tested, never PUT through the HTTP validator; no fixture combines case_scoped and auto with an inherited async list; the oracle's matrix could run its worlds in parallel (each has its own database).
- [x] 21. WEB HALF, FIX ROUND 1. (the round was interrupted by the provider's five-hour usage cap at 19:40 on 2026-11-26; it continues on sonnet from the tree's state; the sonnet continuation was interrupted by the Claude usage cap at 20:38 and resumes at 22:00) The fresh-context code review returned
  FIX-FIRST: two P1, five P2. ZONE: the web half's pathspec (tasks 7
  to 15); the two files shared with the icon lane by minimal in-place
  edits only. ORACLE: each fix pinned red, then green.
  - P1: the handoff lands on nothing while Active types is on Inherit
    (design §10 item 1).
  - P1: a stored JS entry is called deleted while the candidates are
    pending or failed; Save is blocked meanwhile (item 2).
  - P2: "Stop overriding" silently drops the carried detectors map
    (item 3).
  - P2: a viewer with a legacy recipe is told that nothing maps
    (item 4).
  - P2: the rewrite dialog does not name the pin's before and source,
    and the "on on" copy; the pin at `detectionPolicyForm.spec.ts:354`
    asserts the wrong copy (item 5).
  - P2: a stored JS matching type that is not a candidate is not
    guarded (item 6).
  - P2: the chain's winner is picked by a client walk (item 7; needs
    `inheritedSource` from the server half).
  - Also: the typed plugin entry on Suggestions (item 10); the
    `POLICY_GUIDE_ANCHOR` literal (a nit).
- [x] 22. The web re-review after fix round 1 (APPROVED with three P3 nits, kept for the polish round: `planeWord(undefined)` reads as the built-in default for an older server; one Retry, not two, in the failed-candidates state; the two specs' load flakiness, most likely real timers beside `flushPromises`; one site is confirmed: `detectionPolicyForm.spec.ts:662` asserts right after `await setProfile(VIEWER)` without awaiting the render, and failed once under load on the committed tree while passing three times alone). The editor landed at `af48d8a8` (22 files). Then the opus UI review
  on a real server, then the journey (task 17).
- [x] 23. POLISH ROUND (after the live review on the real server, opus, FIX-FIRST with two P1): P1 the journey spec still expects a tick box on Inherit and is red at HEAD (ruling 10.1 changed that); P1 two of the three guard notes from design section 4.4 are computed but never rendered (a fallback window inherited from the org shows unticked with no note). P2: an unset matching type previews a made-up phrase in the code font instead of the inherited answer; JS rows show the description, not the name; two Retry buttons, one jammed against "save."; "from space" beside "from the org"; the Suggestions add form reuses "Add a plugin type" and its row buttons sit apart from their row; at 390 the checklist descriptions wrap under the checkbox, the DET- id drops to its own line and "all layers" breaks; Save and Add are 28px without tor-hit and Move/Remove shrink to 31px at 390; "Signature window" where section 4.2 says "Signature anchor". Plus the three P3 nits from the code re-review (`planeWord(undefined)`, one Retry, the specs' real-timer flakiness with its confirmed site at `detectionPolicyForm.spec.ts:662`). ORACLE: each item pinned or shown in a screenshot; the journey green on a real server. STATE at 22:55 on 2026-11-26: the polish lane was interrupted by the Claude usage cap at 22:50 (it resets at 03:00) after its source edits (twelve files in its zone, +277/-97) and before its gates. The master gated those edits on an isolated copy: zones 1/1, build 0/1, eslint 1/1, tests 0/1 green (the log: /tmp/pp-partial-gates.log; the patch: _work/policy-picker/polish-partial.patch). The lane resumes at 03:00: verify the edits item by item, finish what is missing, run the journey on a scratch server, then the evidence.
- [x] 24. The re-check of the polish round (code, and opus live), then archive.

## Landing record (2026-11-26 to 2026-11-27)

- Tasks 1 to 6, the server half: `4ec488d7`. Reviewed fix-first (two P1, five P2), fixed, re-reviewed approving. Rulings in design.md sections 3.3 and 10.
- Tasks 7 to 14 and 16, the editor: `af48d8a8`. Reviewed fix-first (two P1, five P2), fixed, re-reviewed approving.
- Task 15, the zone map: `4a041d42`, landed ahead of the rest because the gate it fixes was red at HEAD.
- Task 17, the journey: red at the first landing because its step 1 predated ruling 10.1; fixed in the polish round and green on a real scratch server.
- Tasks 18, 22, 23 and 24: the live review on a real scratch server (opus, fix-first with two P1), the polish round, its code re-check and opus re-shoot (both approving), all landed at `857735d3`. The specs' load flake had a real cause, found and fixed there (the profile written into the wrong Pinia store under load).
- Not done, ledgered: a three-line hardening of that Pinia capture; a column gap on the suggestions' longest row; the detector-registry fallback message that begins mid-sentence (the server).
