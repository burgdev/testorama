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
and bugfix phase.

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
      `:795`; `scope.go:87`; `scripts/check-org-scope.sh`). It rules or
      forwards Q-R1 to Q-R8 (design 8), none gating. ZONE: none, a
      reading. ORACLE: the review record;
      `npx --no-install openspec validate add-plugin-supplied-rules
      --strict` ends `Change 'add-plugin-supplied-rules' is valid`.
- [ ] 1. THE WIRE (zone P: `internal/plugin/protocol.go`,
      `resources.go`, `host.go`, `protodoc.go`, `audit.go`,
      `testplugin/main.go`, the package's tests and the generated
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
      shape and the refusal. ORACLE: `just testf
      '^Test(Rules|Plugin|Detector|ImportFormats|Compat|PreviousMinor|Handshake|WireTolerance|ProtocolDoc)'
      ./internal/plugin` green with the named mutants red (the
      standalone-branch mutant belongs to task 3; here: drop the
      refused-by-presence decode and `TestRulesRefuseTargetField` fails;
      drop the `NegotiatedAtLeast` gate and
      `TestRulesBelow130NeverAsked` fails; restore the adapter and
      `TestImportFormatsListRemovedAt130` fails); the drift test
      `TestProtocolDocsNotDrifted` green on the regenerated artifacts;
      the vocabulary gate 0 on the diff.
- [ ] 2. THE MIGRATION AND THE QUERIES (zone D:
      `internal/db/migrations/00060_plugin_rules.sql`,
      `internal/db/queries/plugin_rules.sql`, the regenerated
      `plugin_rules.sql.go` and `models.go`, the db package's tests).
      R-R1, R-R3, R-R6, section 4: the portable file as design 4.1
      spells it (the nine columns with their DEFAULTs and the two
      vocabulary CHECKs, the identity's unique index, the live index,
      the opt-in table; the Down in `00056`'s form); the sqlc file
      (ASCII-only comments, every statement carrying `project_id`, the
      `js_detectors.sql` shape: reads, inserts and the eight
      compare-and-set transitions, `:execrows`); `sqlc generate` with the
      installed v1.30.0 and the generated code committed. Tests:
      `TestPluginRulesSurface` (each unlawful transition through the
      generated code reads 0 rows: a merge of an `accepted` row, an
      accept of a `revoked` row, a re-merge of a `human` or `superseded`
      row, a switch-OFF that would touch an `accepted` row; every
      `proposed` insert reads `active` 0 and `proposed_by` set; every
      merge reads the NULL target, `supplement`, flag 0),
      `TestPluginRuleOptinsDefaultsToOff` (no row, then the upsert, then
      the flip), and the up/down cycle on both dialects with
      `migrations_complete_test.go` and the `00056`-era rows reading
      `authored`. ORACLE: `just testf
      '^Test(PluginRule|Migrat|Migration|Goose|Down)' ./internal/db`
      green; the up/down cycle green on SQLite and Postgres; `bash
      scripts/check-org-scope.sh` clean (the lint `just _sec-orgscope`
      runs); the mutant (a merge statement that copies `auto_merge` from
      a parameter) red in `TestPluginRulesSurface`.
- [ ] 3. THE RULES MODEL (zone T: `internal/triage/plugin_rules.go`
      (NEW), `custom_matcher.go`, `custom_patterns.go`,
      `plugindetector.go` (the interface line), `plugin_rules_test.go`
      (NEW), `custom_patterns_test.go`). R-R1, R-R3 to R-R5, R-R7,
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
      the merge when the opt-in is on, the re-merge of an `optin_off`
      row, the tombstone skip, the supersede, the in-tx audit rows through
      `dbqueries`' `InsertAudit` on the tx with the project's org and
      the 4 KiB bound, the summary row only when something changed; the
      pattern-born defect minted through the existing standalone path at
      merge time with the proposal's `name` as its title), `SetPluginRuleOptIn(ctx,
      actor, project, pluginID string, on bool)` (ON: the row and every
      waiting proposal merged; OFF: the row and every merged rule
      revoked `optin_off`, each through `releaseCustomTx`; the
      `pattern.opt_in` row after commit), `AcceptPluginRule(ctx, actor,
      project, id string, in CustomPatternInput)` (the create path's law
      on the final shape, the mint, the supersede, the lifecycle write,
      `pattern.accept` after commit; 404, 409 `pattern-not-a-proposal`,
      the breadth 409), `RevokePluginRule(ctx, actor, project, id,
      note)` (the release pass for a live row, `human`, `pattern.revoke`;
      400 `pattern-not-plugin-authored`); `CustomPattern` gains the nine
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
      plugin id checked against the manifest id grammar `idPattern`, 400
      otherwise); the OpenAPI table's four rows, the custom-patterns
      schema's new fields, the golden regenerated (no dated version cut).
      Tests: `it_plugin_rules_test.go` (the test plugin with
      `TESTPLUGIN_RULES=ok:3` through the real host; the booking lands
      three `proposed` rows in each real project and none in a virtual
      one; the verbs answer the spec's codes: accept 200 and the author,
      accept on an authored row 409 `pattern-not-a-proposal`, revoke 200
      and the tombstone, revoke on an authored row 400, the opt-in PUT
      200 with its counts, a malformed id 400; the switch OFF revokes
      every merged row and the list shows them `revoked`), and the
      teardown pin (a booking in flight at `Close`: the rows land before
      the database closes or not at all; the plane settles). ORACLE:
      `just testf '^Test(PluginRule|PluginRules|ServerClose|Close)'
      ./internal/server` green; `TestOpenAPIGolden` green on the
      regenerated document; `TestAPIVersionFixtureGate` green untouched
      (no version cut); the vocabulary gate 0 on the diff.
- [ ] 5. THE ROUTE TABLE (zone A: `internal/auth/routes.go`, the RBAC
      battery's body table in `internal/server/it_rbac_test.go`). R-R6:
      four lines beside the custom-patterns block (`routes.go:281` to
      `:293`): `POST .../custom-patterns/{id}/accept` and
      `.../{id}/revoke` under `defects:write`; `GET
      .../custom-patterns/plugin-opt-ins` under `defects:read`; `PUT
      .../custom-patterns/plugin-opt-ins/{pluginId}` under
      `plugins:write`, all `KindProject`; the battery's PUT body entry.
      `internal/auth/audit.go` is NOT edited. ORACLE:
      `just testf '^TestRBACRouteTableRoleColumns' ./internal/server` green
      with the PUT's columns (the org owner granted and reaching the
      handler; viewer, developer, maintainer and the content-blind org
      admin refused 403 before any handler runs), the battery's body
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
      waiting count and "N proposals waiting will be merged" before the
      flip, disabled with its reason for a reader who cannot flip it,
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
      project plane: the RBAC columns), the zones (no file outside P, X,
      D, T, S, A, W), and the named mutants red-then-green. Fix-first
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
