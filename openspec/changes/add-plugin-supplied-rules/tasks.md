# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". The spec exists and is reviewed (opus)
BEFORE implementation; a fresh-context code review (OPUS, `review-high`:
a security-adjacent trust boundary, the advice's own tier) follows the
last implementation task; fix-first verdicts get a fix round; UX work
additionally gets the opus UI review. Implementers never commit; the
master lands by strict pathspec and re-checks the committed tree.
Commands go through `just` (`just testf <Focus> <pkg>` for a focused
run, `just check` for the lane gate); raw `go test`, `npm` and `pnpm`
are forbidden in a lane. Every task names its ZONE (design section 5)
and its ORACLE (design section 3, the guards' table). THE ORDER: zone P
with zone X (task 1), zone D (task 2), zone T (task 3), zone S (task 4),
zone A beside zone W (tasks 5 and 6), the reviews (tasks 7 and 8), the
landing (task 9): a zone consumes only what an earlier zone exposes.
SECURITY-CRITICAL SURFACES: the five guards (design section 3) are the
change's invariants; the named mutants are the review's re-read list.
Vocabulary law: `testrun`/`testcase` (the gate's grep stays 0); the word
that means "to start" with l-a-u-n-c-h exists nowhere in this change's
text or code. THE OWNER'S RULING (2026-12-02, verbatim: "5. Do all this")
on R9b IS spec content, carried with the advice verbatim in
`proposal.md`; the eight questions of design section 8 are confirmations,
none BLOCKED; a deferred item comes back BLOCKED with the owner's
wording. A FEATURE by the standing order: it queues AFTER the refactor
and bugfix phase. THE OPUS SPEC REVIEW OF RECORD (round 1, FIX-FIRST on
nine items, two of them proven by SQLite probes; the record
`_work/briefs/spec-review-plugin-supplied-rules.round1.md`) IS FOLDED
into this change, the items marked REVIEW ROUND 1 in the design, the
three deltas and these tasks: the partial identity index, the merge's
held-pair skip, the suggestion bound and its dismiss, the hand-written
paths' adoption, the no-reactivate merge, the one supersede law, the
test double's default answer, the project-role leg, the seams; the eight
rulings as the review ruled them. THE OPENING CONDITION (AGENTS.md rule
3, design 5): tasks 3, 4 and 6 (zones T, S, W) open only when the lanes
holding their files have landed, and the design's line citations are
re-read at opening.

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
      sections 2 (R-R1 to R-R14: the states, the wire and its refusals,
      standalone-only, the gated cell, the sort key, the switch and who
      flips it, the audit split, the fan-out, the acceptance law, the
      deprecation's removal riding the 1.3.0 bump) and 3 (the five
      guards' oracles and mutants), on the three delta specs (api-platform
      ADDED; plugins ADDED x4; web-ui-defects MODIFIED and ADDED), and on
      the zones' order. It re-reads the cited lines against the tree
      (`custom_matcher.go:185`, `:247` to `:253`; `custom_patterns.go:256`;
      `host.go:779` to `:807`; `routes.go:281` to `:293`, `:786` to
      `:795`; `scope.go:87`; `scripts/check-org-scope.sh`). It ruled Q-R1
      to Q-R8 (design 8), none BLOCKED, and its FIX-FIRST round 1 is
      folded (the header). ZONE: none, a
      reading. ORACLE: the review record;
      `npx --no-install openspec validate add-plugin-supplied-rules
      --strict` ends `Change 'add-plugin-supplied-rules' is valid`.
- [ ] 1. THE WIRE (zone P: `internal/plugin/protocol.go`,
      `resources.go` (`:101`'s sentence), `manifest.go` (`:132`'s
      comment, the exported `ValidPluginID`), `host.go`, `protodoc.go`,
      `audit.go`, `testplugin/main.go`, `internal/plugin/gendocs/main.go`
      (`:76`), `examples/plugins/hello/main.go` (`:14`, `:131`), the
      package's tests and the generated
      `schemas/plugin-protocol.v1.json` and
      `docs-site/docs/reference/plugins.md`; zone X:
      `docs-site/docs/how-to/write-a-plugin.md` and
      `docs/explanation/plugins.md`). R-R2: `PluginAPI = "1.3.0"`;
      `CapTriageRules = "provider:triage.rules"` in the registry (role
      provider, resource `triage`, qualifier `rules`, `Since: 1.3.0`,
      methods `[MethodDetectorRules]`) and the protocol document;
      `MethodDetectorRules = "detector.rules"`, the result shape
      (`DetectorRulesResult{Rules []RuleProposal}`, a proposal `key`,
      `name`, `description`, `messageRe`, `traceRe`), the refused-by-
      presence fields decoded raw; `registerRules` once per spawn after
      the detector block, gated by the capability and
      `NegotiatedAtLeast(api, "1.3.0")`, its validation (the caps, the
      text law, the compile check, structural versus content, the
      every-entry-dropped refusal) with `plugin.rules_rejected`
      (`AuditRulesRejected`, one row per refused spawn, the field named
      through `capDetail` and `echo`); the validated set on the plugin
      state; `Options.OnDetectorRules` (`DetectorRulesEvent{PluginID,
      Rules, Epoch}`) fired after the state transition through the
      describe's `notify` shape; `Host.IsPluginRunning(id)` (`find` +
      `curState`); THE DEPRECATION'S REMOVAL: the `importFormats.list`
      adapter (`host.go:779` to `:787`) replaced by a permanent spawn
      refusal naming the deprecation for a `provider:results.format`
      plugin negotiated below 1.1.0, the constant and its protocol row
      removed, `MethodDeprecationsRemovedIn`'s comment updated;
      `TESTPLUGIN_RULES` (`ok:N`, `garbage-structural`,
      `garbage-content`, `target-field`, `hang`) in the test double;
      `go generate ./internal/plugin` and the two artifacts; the author
      guide's section. Tests: `TestRulesCapabilityInProtocolReference`
      (the registry entry, the document row, `PluginAPI` 1.3.0),
      `TestRulesAskedOncePerSpawnAfterInitialized` (the real host, the
      test double, the hook's epoch), `TestRulesRefuseTargetField` (each
      of the six fields: the answer refused, the row names the field,
      nothing stored), `TestRulesStructuralVersusContent` (the table:
      structural refuses, content drops the entry, all-dropped refuses),
      `TestRulesBelow130NeverAsked`, `TestRulesHangIsBounded` (the call
      budget, no breaker count), `TestImportFormatsListRemovedAt130`
      (a 1.0.0 stub with `provider:results.format` is refused with the
      deprecation named; a 1.0.0 stub without it loads as before; the
      first-party shape through `format.describe` as before),
      `TestPluginRunningReportedToTriage`. The compat fixtures
      (`compat_test.go`) are rewritten to the 1.0.0-without-format
      shape and the refusal. THE TEST DOUBLE'S DEFAULT ANSWER MOVES
      (REVIEW ROUND 1, FIX 7): `testplugin/main.go:306-309` answers the
      host's CURRENT version unless `TESTPLUGIN_API` is set (1.0.0 only
      when explicit), so every test that declares `provider:results.format`
      over the double without the variable stays green UNEDITED:
      `internal/server/it_plugins_test.go`, `internal/ingest/plugin_activation_test.go`,
      `internal/importfmt/pluginadapt_test.go` (three foreign packages,
      not this zone's) and the package's own `host_test.go`,
      `events_test.go`, `host_admin_test.go`, `format_test.go`;
      `TestFormatRegistrationLegacyList` (`format_test.go:108`), which
      pins the adapter itself, is REPLACED by `TestImportFormatsListRemovedAt130`;
      `gendocs/main.go:76`'s sentence, `manifest.go:132`'s comment,
      `resources.go:101`'s description and the hello example's
      `importFormats.list` case and comment lose the method. THE
      VALIDATOR SEAM (FIX 9a): `plugin.ValidPluginID(id string) bool`
      exported over `idPattern` (`manifest.go:155`), consumed by task 4's
      PUT handler. ORACLE: `just testf
      '^Test(Rules|Plugin|Detector|ImportFormats|Compat|PreviousMinor|Handshake|WireTolerance|ProtocolDoc)'
      ./internal/plugin` green with the named mutants red (the
      standalone-branch mutant belongs to task 3; here: drop the
      refused-by-presence decode and `TestRulesRefuseTargetField` fails;
      drop the `NegotiatedAtLeast` gate and
      `TestRulesBelow130NeverAsked` fails; restore the adapter and
      `TestImportFormatsListRemovedAt130` fails; leave the double's
      default at 1.0.0 and `internal/importfmt`'s plugin tests fail);
      the three foreign packages' plugin tests green UNEDITED (`just
      testf '^Test(Plugin|Format|Import)' ./internal/importfmt`, the
      same for `./internal/ingest` and `./internal/server`); the drift test
      `TestProtocolDocsNotDrifted` green on the regenerated artifacts;
      the vocabulary gate 0 on the diff.
- [ ] 2. THE MIGRATION AND THE QUERIES (zone D:
      `internal/db/migrations/00060_plugin_rules.sql`,
      `internal/db/queries/plugin_rules.sql`, the regenerated
      `plugin_rules.sql.go` and `models.go`, the db package's tests).
      R-R1, R-R3, R-R6, section 4: the portable file as design 4.1
      spells it (the nine columns with their DEFAULTs, the two
      vocabulary CHECKs and the fence's cross-column CHECK on `lifecycle`
      (Q-R2, RULED: REVIEW ROUND 1), the identity's PARTIAL unique index
      (`WHERE proposed_by <> ''`: REVIEW ROUND 1, FIX 1), the live index,
      the opt-in table; the Down in `00056`'s form); the sqlc file
      (ASCII-only comments, every statement carrying `project_id`, the
      `js_detectors.sql` shape: reads, inserts and the NINE
      compare-and-set transitions, `:execrows`, among them
      `DismissPluginRuleSuggestions`, R-R6's suggestions' law); `sqlc
      generate` with the
      installed v1.30.0 and the generated code committed. Tests:
      `TestPluginRulesSurface` (each unlawful transition through the
      generated code reads 0 rows: a merge of an `accepted` row, an
      accept of a `revoked` row, a re-merge of a `human` or `superseded`
      row, a switch-OFF that would touch an `accepted` row; every
      `proposed` insert reads `active` 0 and `proposed_by` set; every
      merge reads the NULL target, `supplement`, flag 0; the ENGINE leg:
      a raw UPDATE giving an `auto_merged` row a target, a `replace`
      mode or the flag on is REFUSED by the CHECK),
      `TestPluginRuleOptinsDefaultsToOff` (no row, then the upsert, then
      the flip), and the up/down cycle on both dialects with
      `migrations_complete_test.go`, SEEDING TWO `00056`-era rows in ONE
      project before the Up (both reading `authored` with '' identity:
      REVIEW ROUND 1, FIX 1, the unpartial index's failure is this
      test's red). ORACLE: `just testf
      '^Test(PluginRule|Migrat|Migration|Goose|Down)' ./internal/db`
      green; the up/down cycle green on SQLite and Postgres; `bash
      scripts/check-org-scope.sh` clean (the lint `just _sec-orgscope`
      runs); the mutant (a merge statement that copies `auto_merge` from
      a parameter) red in `TestPluginRulesSurface`.
- [ ] 3. THE RULES MODEL (zone T: `internal/triage/plugin_rules.go`
      (NEW), `custom_matcher.go`, `custom_patterns.go`,
      `defect_merge.go` and `overrides.go` (the hand-written paths'
      adoption, R-R10 and R-R14: REVIEW ROUND 1, FIX 4),
      `plugindetector.go` (the interface line), `plugin_rules_test.go`
      (NEW), `custom_patterns_test.go`, `plugindetector_test.go` (its
      `fakePluginHost` at `:732-738`, the interface's only other
      implementer: REVIEW ROUND 1, FIX 9b)). R-R1, R-R3 to R-R5, R-R7,
      R-R9, R-R10, R-R14: `PluginHost` gains `IsPluginRunning(id)
      bool`; `loadCustomCandidatesTx`'s ORDER BY gains the leading
      `CASE WHEN lifecycle IN ('authored','accepted') THEN 0 ELSE 1
      END` and its WHERE names the acting lifecycles; after the load
      every `auto_merged` candidate whose plugin the attached host
      reports not running is dropped (no host: all dropped);
      `customPassTx`'s first case becomes `(c.target == "" && c.autoMerge)
      || (c.mode == ModeReplace && c.autoMerge)` so a standalone with the
      flag OFF falls to the `default` branch; `plugin_rules.go`:
      `ProposePluginRules(ctx, project, org, pluginID string, rules
      []plugin.RuleProposal) (PluginRuleBooking, error)` (one
      transaction: the identity probe, the cap, the insert `proposed`,
      the merge when the opt-in is on, behind its two gates (the pair
      probe through `dupActivePatternTx`: a pair an active row holds
      SKIPS the merge, the row stays `proposed`, the summary counts it,
      the project's booking commits: REVIEW ROUND 1, FIX 2; the void
      probe: a pattern-born defect reading `invalid` SKIPS the merge and
      counts, the writer never writing `defects.state`: REVIEW ROUND 1,
      FIX 5), the supersede after EVERY merge and re-merge as after an
      accept (REVIEW ROUND 1, FIX 6), the re-merge of an `optin_off`
      row, the tombstone skip, the supersede, the in-tx audit rows through
      `dbqueries`' `InsertAudit` on the tx with the project's org and
      the 4 KiB bound, the summary row when something changed OR was
      skipped; the pattern-born defect minted through `mintPatternBornTx`
      (the create path's mint, extracted from `custom_patterns.go:290-357`
      with an explicit reactivate flag: the human create passes true and
      keeps today's law, the auto-merge passes false; the proposal's
      `name` as its title)), `SetPluginRuleOptIn(ctx,
      actor, project, pluginID string, on bool)` (ON: the row and, per
      key, the NEWEST waiting proposal merged, the key's other contents
      superseded; OFF: the row and every merged rule revoked `optin_off`,
      each through `releaseCustomTx`, and every open suggestion the
      revoked rows put in the queue dismissed through
      `DismissPluginRuleSuggestions` in the same transaction (REVIEW
      ROUND 1, FIX 3); the `pattern.opt_in` row after commit, naming
      merged, superseded and skipped, the answer carrying the same),
      `AcceptPluginRule(ctx, actor,
      project, id string, in CustomPatternInput)` (the create path's law
      on the final shape, the mint, the supersede, the lifecycle write,
      `pattern.accept` after commit; 404, 409 `pattern-not-a-proposal`,
      the breadth 409), `RevokePluginRule(ctx, actor, project, id,
      note)` (the release pass for a live row and its open suggestions
      dismissed, `human`, `pattern.revoke`;
      400 `pattern-not-plugin-authored`); the hand-written paths
      (`repointCustomsTx` in `defect_merge.go`, `upsertDefectCustomTx` in
      `overrides.go`) adopt an `auto_merged` row through `AcceptPluginRule`
      on the same transaction BEFORE the human's write lands, and
      `ClearPatternOverride` deletes as today (REVIEW ROUND 1, FIX 4;
      R-R10); `CustomPattern` gains the nine
      fields and `ListCustomPatterns` selects them (the column list and
      the join read extended); `UpdateCustomPattern` adopts an
      `auto_merged` row (the accept with the edits) and answers 409
      `pattern-not-a-proposal` on `proposed` and `revoked`; `DELETE`
      unchanged; the human create's standalone law (the flag forced on,
      `custom_patterns.go:256`) re-pinned. Tests: the guards' table in
      design 3 by name (`TestPluginRuleProposedMatchesNothing`,
      `TestPluginRuleAcceptRecordsTheAuthor`, `TestPluginRuleFenceHumanFirst`,
      `TestPluginRuleAutoMergeIsStandalone`, `TestPluginRuleAutoMergedSuggestsNeverAttaches`,
      `TestPluginRuleOptInOffRevokesEveryMergedRule`,
      `TestPluginRuleOptInOnMergesTheWaiting`,
      `TestPluginRuleSilentWhenPluginNotRunning`,
      `TestPluginRuleAutoMergeWritesItsAuditRow`, plus
      `TestPluginRuleMergeSkipsAHeldPair` (REVIEW ROUND 1, FIX 2: the
      booking commits for the whole project, the row stays `proposed`,
      counted; the reverse, a human create over an active plugin row,
      409), `TestPluginRuleAutoMergeNeverReactivatesAVoidedDefect` (FIX
      5), `TestPluginRuleSuggestionsBoundByShape` (FIX 3: N shapes, N
      open; OFF, 0 open), `TestPluginRuleMergeSupersedesTheKeysOtherContents`
      (FIX 6), `TestPluginRuleOptInOnMergesTheNewestContentPerKey` (FIX
      6), `TestPluginRuleMergeRepointAdopts`, `TestPluginRuleOverrideUpsertAdopts`,
      `TestPluginRuleOverrideClearDeletesAPluginRow` (FIX 4), plus
      `TestPluginRuleReproposalIsIdempotent`, `TestPluginRuleSupersededOnAccept`,
      `TestPluginRuleTombstoneStaysRevoked`, `TestPluginRuleCapHolds`,
      `TestPluginRuleEditAdopts`, `TestPluginRuleHumanStandaloneStillAttaches`),
      the stub host answering running or not per plugin id. The archived
      suites (`custom_patterns_test.go`, `customs_kind_test.go`,
      `TestCustomsOrderLawWithARealPluginPrimary`) stay green untouched.
      ORACLE: `just testf '^Test(PluginRule|Customs|CustomPattern|Oracle|Supplement|PluginSupplement|Adversarial)'
      ./internal/triage` green with the named mutants red (the old
      ORDER BY: `TestPluginRuleFenceHumanFirst`; the standalone branch
      without the flag: `TestPluginRuleAutoMergedSuggestsNeverAttaches`;
      the lifecycle arm dropped from the WHERE:
      `TestPluginRuleProposedMatchesNothing`; the audit insert moved
      after commit: `TestPluginRuleAutoMergeWritesItsAuditRow`; the
      running filter dropped: `TestPluginRuleSilentWhenPluginNotRunning`;
      the pair probe dropped: `TestPluginRuleMergeSkipsAHeldPair` (the
      index fails the booking); the reactivate flag ignored:
      `TestPluginRuleAutoMergeNeverReactivatesAVoidedDefect`; the dismiss
      dropped from OFF: `TestPluginRuleSuggestionsBoundByShape` reads open
      rows after OFF; the adoption dropped from `repointCustomsTx`:
      `TestPluginRuleMergeRepointAdopts` (the CHECK fails the merge); the
      supersede after a merge dropped:
      `TestPluginRuleMergeSupersedesTheKeysOtherContents`; ON merging
      every content of a key: `TestPluginRuleOptInOnMergesTheNewestContentPerKey`;
      `TestCustomsKindAllowList` green: `customs_kind.go` is untouched).
- [ ] 4. THE WIRING AND THE ROUTES (zone S:
      `internal/server/routes_plugin.go`, `routes_custom.go`,
      `openapi.go` and its golden, `it_plugin_rules_test.go` (NEW)).
      R-R6, R-R8, R-R13: the plugin plane's `rulesCh` and `rulesDone`
      with their drainer (the generation drainer's shape: the retry
      ladder, the bounded attempt, the last attempt at teardown, a
      teardown that wins over buffered work), `rulesObserved` as the
      host's `OnDetectorRules`, `bookDetectorRules` (the projects walk
      `SELECT id, org_id FROM projects WHERE kind <> 'virtual' ORDER BY
      id`, one `ProposePluginRules` per project, the errors joined), the
      teardown rows before the database closes (the env-planes law); the
      handlers `handleCustomPatternAccept`, `handleCustomPatternRevoke`,
      `handlePluginRuleOptInsList`, `handlePluginRuleOptInPut` (the
      plugin id read from the `{id}` segment, the route table's `pID`
      token: REVIEW ROUND 1, FIX 9c, and checked through
      `plugin.ValidPluginID`, zone P's seam: FIX 9a, 400 otherwise; the
      answer carries merged, superseded and skipped); the OpenAPI
      table's four rows, the custom-patterns
      schema's new fields, the golden regenerated (no dated version cut).
      Tests: `it_plugin_rules_test.go` (the test plugin with
      `TESTPLUGIN_RULES=ok:3` through the real host; the booking lands
      three `proposed` rows in each real project and none in a virtual
      one; the verbs answer the spec's codes: accept 200 and the author,
      accept on an authored row 409 `pattern-not-a-proposal`, revoke 200
      and the tombstone, revoke on an authored row 400, the opt-in PUT
      200 with its merged, superseded and skipped counts (a held pair
      skipped and counted), a malformed id 400; the switch OFF revokes
      every merged row and the list shows them `revoked`; the
      PROJECT-ROLE LEG, REVIEW ROUND 1, FIX 8: an org developer with a
      project `admin` override answers 200 and the row is written, the
      same developer with a project `maintainer` override answers 403
      before any handler runs), and the
      teardown pin (a booking in flight at `Close`: the rows land before
      the database closes or not at all; the plane settles). ORACLE:
      `just testf '^Test(PluginRule|PluginRules|ServerClose|Close)'
      ./internal/server` green; `TestOpenAPIGolden` green on the
      regenerated document; `TestAPIVersionFixtureGate` green untouched
      (no version cut); the vocabulary gate 0 on the diff; a mutant
      that makes the PUT an instance-plane lane again turns the
      project-admin leg red (200 becomes 403).
- [ ] 5. THE ROUTE TABLE (zone A: `internal/auth/routes.go`, the RBAC
      battery's body table in `internal/server/it_rbac_test.go`). R-R6:
      four lines beside the custom-patterns block (`routes.go:281` to
      `:293`): `POST .../custom-patterns/{id}/accept` and
      `.../{id}/revoke` under `defects:write`; `GET
      .../custom-patterns/plugin-opt-ins` under `defects:read`, listed
      BEFORE `GET .../custom-patterns/{id}` (the `defects/timeline`
      precedent, `routes.go:239-243`); `PUT
      .../custom-patterns/plugin-opt-ins/{id}` under
      `plugins:write`, all `KindProject`; the plugin-id segment is the
      `pID` token (`{id}`), because `ResolveRoute` (`routes.go:839-849`)
      treats only its listed tokens as params and `{pluginId}` is not
      one (REVIEW ROUND 1, FIX 9c); the battery's PUT body entry.
      `internal/auth/audit.go` is NOT edited. ORACLE:
      `just testf '^TestRBACRouteTableRoleColumns' ./internal/server` green
      with the PUT's ORG columns (the org owner granted and reaching the
      handler; viewer, developer, maintainer and the content-blind org
      admin refused 403 before any handler runs; the PROJECT-role column
      is task 4's leg in `it_plugin_rules_test.go`, zone S's file: FIX 8),
      the battery's body
table carrying the PUT's body;
      `just testf '^Test(ResolveRoute|PATScope|Scope)' ./internal/auth`
      green; a mutant that moves the PUT to `project-settings:write`
      turns the maintainer's column red.
- [ ] 6. THE WEB (zone W: `web/src/components/defects/CustomPatternsSection.vue`,
      `customPatterns.ts`, `CustomPatternEditor.vue`,
      `CustomRuleControls.vue`, `web/src/api/types.ts`, the specs and one
      journey). The lane loads `testorama-design` first (AGENTS.md rule
      8: tokens and product truth from `DESIGN.md` and `PRODUCT.md`, the
      `ui/` primitives and laws, the design-system ratchet lists EMPTY):
      the proposals group (rows with `lifecycle` `proposed` or
      `auto_merged`: a provenance badge naming the plugin id and the
      key, the author line "plugin" or "accepted by", `CPT-` ids under
      the ULID display law), the verbs (Accept opens the editor
      prefilled with the proposal's pair and name; its save is the
      accept; Revoke with its confirm dialog and the consequence in
      words; Delete absent on plugin-origin rows), the switch block per
      plugin inside a `TorSection` (the boolean control the settings
      archetype already uses, `web/src/components/settings/LabelKindRegistry.vue`'s
      grammar; no new primitive unless the skill demands one), the
      waiting count and "N proposals waiting, about to be merged" before
      the flip (the count at the last read; the answer's true merged,
      superseded and skipped counts after it: REVIEW ROUND 1, A1),
      disabled with its reason for a reader who cannot flip it,
      the activity feed's labels for the six new audit actions in
      `customPatterns.ts`, the types. Tests: `defectsCustomPatterns.spec.ts`
      extended (the group, the badges, the verbs' calls and codes, the
      409 on a second accept), `pluginRuleOptIn.spec.ts` (NEW: the
      switch's states, the consequence line, the disabled reason, the
      flip's call), one journey through the real API (`pluginRules.e2e.ts`:
      a proposal accepted, a switch flipped, the list re-read); the
      design-system law spec green with empty ratchets. Visual
      verification per rule 8: screenshots at 390, 820 and 1440 in both
      themes of the proposals group, a proposal's editor and the switch
      on and off, read by glm-5.3-flash or sonnet, the evidence under
      `.review/screens/add-plugin-supplied-rules/`. ORACLE: `just
      _web-test` green (the specs and the journey), the law spec green,
      the screenshots as evidence; the mutant (a Delete verb rendered on
      a plugin-origin row) red in the spec.
- [ ] 7. THE CODE REVIEW (opus, `review-high`, fresh context, against
      the diff of tasks 1 to 6 and this spec; the advice's own tier for
      a security-adjacent trust boundary). It reads: every refused-by-
      presence field and the structural-versus-content split
      (`host.go`), that the 1.3.0 refusal of a 1.0.x format plugin is
      permanent and named, the gated cell's one line and that the human
      standalone create still forces the flag on, the sort key's CASE
      and the WHERE's lifecycles, the running filter's cost (one host
      read per batch), every compare-and-set's from-state and its
      literal fenced columns, the in-tx audit rows' tenant stamp and
      bound, the switch's two transactions and that `accepted` rows are
      untouched by OFF, the supersede and the tombstone semantics, the
      drainer's teardown order (rows before the database closes), the
      accept path's reuse of the create law (no second copy of the
      2x2), the scopes of the four routes (`plugins:write` at the
      project plane: the RBAC's org columns AND the project-role leg,
      FIX 8), the zones (no file outside P, X,
      D, T, S, A, W), the named mutants red-then-green, and the fold of
      the spec review's round 1 (REVIEW ROUND 1): the partial identity
      index and the two-row up/down seed (FIX 1), the merge's pair probe
      and void probe (FIX 2, FIX 5), the suggestions' dismiss in OFF,
      revoke and supersede (FIX 3), the adoption in `repointCustomsTx`
      and `upsertDefectCustomTx` (FIX 4), the one supersede law (FIX 6),
      the test double's default answer with the three foreign packages
      green unedited (FIX 7), the seams `ValidPluginID`, `fakePluginHost`,
      the `pID` token and the literal's order (FIX 9). Fix-first
      verdicts get a fix round, then a short re-read. ORACLE: the review
      record and, if fixes, the re-read's note.
- [ ] 8. THE UI REVIEW (opus, `lane-ui-reviewer`, fresh context; the
      advice's "UI review for the switch"). It reads the screenshots
      beside the tokens and the design laws: the proposals group's
      anatomy against the List archetype, the provenance badge's
      legibility at the 12px floor, the switch's consequence line
      before the flip, the disabled reason, the ids under the display
      law, motion (if any) under reduced motion. Fix-first verdicts get
      a fix round. ORACLE: the review record and its screenshot
      evidence.
- [ ] 9. THE MASTER LANDS (zone: strict pathspec, the files of tasks 1
      to 6 and this change's directory, nothing else). `just check` on
      the working tree; commit; the committed tree re-checked (the
      pipeline's check, commit, review, check, commit); the sqlc code
      and the two protocol artifacts verified regenerated on the
      committed tree; the change archived by the master after the
      owner's word, its delta folded into `api-platform`, `plugins` and
      `web-ui-defects`. ORACLE: the committed tree green; the DONE note
      carrying the guards' table with each oracle's result;
      `npx --no-install openspec validate add-plugin-supplied-rules
      --strict` valid until the archive.
