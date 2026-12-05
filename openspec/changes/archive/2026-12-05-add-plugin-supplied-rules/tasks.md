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
held-pair skip, the suggestion bound, the hand-written path's adoption,
the no-reactivate merge, the one supersede law, the test double's
default answer, the project-role leg, the seams; the eight rulings as
the review ruled them. THE OPUS RE-REVIEW OF RECORD (round 2,
FIX-FIRST on three items; the record
`_work/briefs/spec-review-plugin-supplied-rules.round2.md`) IS FOLDED
too, the items marked REVIEW ROUND 2: the suggestions' RELEASE at OFF,
revoke and supersede (never a sticky dismiss), `overrides.go` never
edited (its adoption could not run), and the summary row written only
when a booking changed a row. THE OPUS THIRD REVIEW OF RECORD (round
3, FIX-FIRST on two text-only items, item 3 found sound; the record
`_work/briefs/spec-review-plugin-supplied-rules.round3.md`) IS FOLDED
too, the items marked REVIEW ROUND 3: the release's next-failure claim
split into the MISS and the ATTACHED case (`TestPluginRuleSuggestionsBoundByShape`,
task 3), and the three legs' setups of
`TestPluginRuleOverrideVerbsNeverReachAMergedRow` (task 3), with its
advisory A9 (design R-R6). THE OPENING CONDITION (AGENTS.md rule
3, design 5): tasks 3, 4 and 6 (zones T, S, W) open only when the lanes
holding their files have landed, and the design's line citations are
re-read at opening.

- [x] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
      sections 2 (R-R1 to R-R14: the states, the wire and its refusals,
      standalone-only, the gated cell, the sort key, the switch and who
      flips it, the audit split, the fan-out, the acceptance law, the
      deprecation's removal riding the 1.3.0 bump) and 3 (the five
      guards' oracles and mutants), on the three delta specs (api-platform
      ADDED; plugins ADDED x4; web-ui-defects MODIFIED and ADDED), and on
      the zones' order. It re-reads the cited lines against the tree
      (`custom_matcher.go:201`, `:290` to `:296`; `custom_patterns.go:313`;
      `host.go:779` to `:807` (the adapter, since removed, and the block,
      now `:822` to `:839`); `routes.go:281` to `:306`, `:799` to
      `:808`; `scope.go:87`; `scripts/check-org-scope.sh`). It ruled Q-R1
      to Q-R8 (design 8), none BLOCKED, and its FIX-FIRST round 1 is
      folded (the header), as is its re-review's round 2 (the header;
      advisory A8 at design 4.2). ZONE: none, a reading. ORACLE: the review record; `npx --no-install openspec validate add-plugin-supplied-rules --strict` ends `Change 'add-plugin-supplied-rules' is valid`.
      DONE (2026-12-02 and 2026-12-03): FIVE opus rounds, the records
      `_work/briefs/spec-review-plugin-supplied-rules.round1.md` through
      `.round5.md`; round 1 FIX-FIRST nine (two proven by SQLite probes),
      round 2 three (two opened by the round-1 wording: the OFF cleanup
      as a RELEASE, never a dismiss; the adoption's single path), round
      3 two (the MISS and ATTACHED split; the override legs' setups),
      round 4 one (leg 2's mutant), round 5 APPROVED with A10 (every
      `overrides.go` citation one line low since 30c9c974: corrected at
      the opening re-read by whoever opens zone T, and `overrides.go`
      added to that re-read list). Q-R9, Q-R10 and A1 to A10 sound.
      THE LANES: zone P with X and zone D first (2026-12-03, the
      master), zone T after the context class's Z5 lane leaves
      `internal/triage` (the one-owner law), then S, then A beside W.
- [x] 1. THE WIRE (zone P: `internal/plugin/protocol.go`,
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
      `messageRe`, `traceRe`; no `name`, no `description` — CODE
      REVIEW ROUND 1, item 6, RULED: refused by presence, below), the refused-by-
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
      exported over `idPattern` (`manifest.go:156`), consumed by task 4's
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
      DONE (2026-12-03, the lane; the clone
      `$HOME/.tmp-ci/r9p-clone` at 05a2790b, the logs under
      `$HOME/.tmp-ci/r9p-logs/`; the report
      `_work/briefs/impl-r9b-p.report.md`). THE LAW: `PluginAPI =
      "1.3.0"`; `CapTriageRules = "provider:triage.rules"` in the
      registry (provider, `triage`, `rules`, `Since: 1.3.0`, methods
      `[detector.rules]`, its sentence) and the protocol document;
      `MethodDetectorRules`, `DetectorRulesResult{Rules
      []RuleProposal}`, the six refused-by-presence fields decoded raw
      (`wireRule`); `registerRules` once per spawn after the detector
      block, gated by the capability and `NegotiatedAtLeast(api,
      "1.3.0")`, never failing the spawn (one `plugin.rules_rejected`
      row per refused spawn through `capDetail`/`echo`, no breaker
      count); the set on the plugin state; `Options.OnDetectorRules`
      (`DetectorRulesEvent{PluginID, Rules, Epoch}`) after the
      transition through the describe's notify shape; `Host.IsPluginRunning`
      (`find` + `curState`); the adapter replaced by the permanent
      `DeprecatedMethodRemovedError` (errors.go), the constant and its
      row gone; `TESTPLUGIN_RULES` (`ok:N`, `garbage-structural`,
      `garbage-content`, `target-field`, `hang`) and
      `TESTPLUGIN_RULES_REQUEST_LOG` in the double; `go generate
      ./internal/plugin` (the recipe: no `just` recipe exists for the
      protocol artifacts) regenerated both artifacts; the author guide's
      section. RED FIRST: `redfirst-before.log` — `capabilities:
      "provider:triage.rules" is grammar-shaped but not in the capability
      registry` (the probe green after: `redfirst-after.log`), and the
      oracle file does not compile against the old source
      (`redfirst-oracle-file-before.log`: undefined `CapTriageRules`,
      `DetectorRulesEvent`, `RuleProposal`, `AuditRulesRejected`,
      `p.rules`). ORACLE: `just testf '^Test(Rules|Plugin|Detector|
      ImportFormats|Compat|PreviousMinor|Handshake|WireTolerance|
      ProtocolDoc)' ./internal/plugin` ok (`oracle-plugin-focused.log`);
      `just testf '.' ./internal/plugin/...` ok
      (`gate-testf-plugin-all.log`); the three foreign packages' plugin
      tests green UNEDITED (`gate-testf-foreign-{importfmt,ingest,server}.log`).
      MUTANTS (each planted, red, restored byte-identical by sha256 —
      the `.verdict` files): m1 the refused-by-presence decode dropped —
      `TestRulesRefuseTargetField` red on all six fields
      (`mutant-m1-refused-by-presence-dropped.log`); m2 the
      `NegotiatedAtLeast` gate dropped — `TestRulesBelow130NeverAsked`
      red (`mutant-m2-negotiated-gate-dropped.log`); m3 the adapter
      restored — `TestImportFormatsListRemovedAt130` red
      (`mutant-m3-adapter-restored.log`); m4 the double's default left at
      1.0.0 — `./internal/ingest` red
      (`TestPluginSlowTransformDoesNotBlockIngest`,
      `TestPluginFailClosedRejectsBatch`;
      `mutant-m4-double-default-100-ingest.log`) and the package's own
      `TestHostStalledStdinTimesOut` red; `./internal/importfmt` stays
      GREEN under m4 (`mutant-m4-double-default-100-importfmt.log`): its
      plugin tests run the REAL junit/otr plugins, never the double, so
      the design's importfmt citation (`pluginadapt_test.go:78`, `:88`,
      `:98`, `:330`) is corrected to ingest and server. GATES: `just
      build`, `just vet`, gofmt clean, `just lint` at the baseline,
      `just docs build` SUCCESS (a real node_modules: `pnpm install
      --offline`; the symlinked one fails identically on the PRISTINE
      tree, `ab-docs-build-head.log` — environmental),
      `bash scripts/check-vocabulary.sh` OK (`gate-vocabulary.log`),
      `npx --no-install openspec validate
      add-plugin-supplied-rules --strict` valid. DECISIONS RECORDED FOR
      THE REVIEW (the spec silent, or a citation shifted): (a) zone X's
      paths are stale — `docs-site/docs/how-to/write-a-plugin.md` lives
      at `docs-site/docs/developers/write-a-plugin.md` (edited) and
      `docs/explanation/plugins.md` was deleted in 6119e924 (redo-docs):
      its lifecycle content lives in the author guide's "The lifecycle
      and the version rule" (edited); the operator page
      `docs-site/docs/self-hosting/plugins.md` was NOT edited (outside
      the named files; the master's call); (b) a refused rules answer
      is an EVENT row at refusal time, From and To `starting` (the
      `plugin.format_rejected` precedent of a non-transition row in the
      current state), and never a spawn failure; (c) the double's
      `format.describe` now answers one descriptor per format id ITS OWN
      manifest declares (`describedFormats()`, reading the `formats:` line
      from `TESTORAMA_PLUGIN_DIR`'s plugin.yaml): the foreign
      `it_plugins_test.go:676` declares `formats: [hello.fmt]` over the
      double, which the removed adapter never checked and
      `format.describe` refuses — FIX 7's "green unedited" needed it;
      (d) the rules manifest gate mirrors the detectors' precedent
      literally: the range must INCLUDE 1.3.0 (a `>=1.4.0` range is
      refused, as `>=1.3.0` is for detectors); (e) `cleanDetectorText`
      delegates to the extracted `detectorTextDefect` (one text law,
      byte-identical messages, the G13 rows green); (f) the branch moved
      by one commit (1c0d5385) outside the zones while the lane ran.
- [x] 2. THE MIGRATION AND THE QUERIES (zone D:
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
      `ReleasePluginRuleSuggestions`, R-R6's release law: the matched
      rows stay `open` with `defect_id` NULL, `proposed_by` and
      `confidence` empty, and a `dismissed` row is never matched;
      REVIEW ROUND 2, item 1); `sqlc
      generate` with the
      installed v1.30.0 and the generated code committed. Tests:
      `TestPluginRulesSurface` (each unlawful transition through the
      generated code reads 0 rows: a merge of an `accepted` row, an
      accept of a `revoked` row, a re-merge of a `human` or `superseded`
      row, a switch-OFF that would touch an `accepted` row; every
      `proposed` insert reads `active` 0 and `proposed_by` set; every
      merge reads the NULL target, `supplement`, flag 0; the release
      over a seeded `open` and a seeded `dismissed` suggestion of one
      defect: the open row stays `open` with `defect_id` NULL and
      `proposed_by` and `confidence` empty, the dismissed row is
      byte-identical (REVIEW ROUND 2, item 1); the ENGINE leg:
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
      DONE (2026-12-03, zone D, in the clone `$HOME/.tmp-ci/r9d-clone`):
      `00060_plugin_rules.sql` as design 4.1 spells it (the nine columns
      with their DEFAULTs, the two vocabulary CHECKs, the fence's
      cross-column CHECK on `lifecycle`, the PARTIAL identity index
      `WHERE proposed_by <> ''`, the live index, `plugin_rule_optins`;
      one portable file; the Down in `00056`'s form, each column taking
      its CHECK with it). `plugin_rules.sql`: the fifteen statements of
      4.2 by name (ASCII-only comments, every statement carrying
      `project_id`; the seven lifecycle transitions each a `:execrows`
      compare-and-set naming its from-state and spelling the fenced
      columns literally; `ReleasePluginRuleSuggestions` is a RELEASE:
      the row stays `open`, `defect_id` NULL, `proposed_by` and
      `confidence` empty, `state = 'open'` in the WHERE; its slice
      reads `[]*string` because the pilot config emits pointers for
      nullable columns). The generated `plugin_rules.sql.go` and
      `models.go` through the installed sqlc v1.30.0, never by hand:
      THE FINDING -- the committed `sqlc.yaml` cannot generate at all
      (its schema dir feeds the `.postgres.sql` twins to the sqlite
      engine, fatal; `keys.sql`/`settings.sql` carry em dashes that
      corrupt the `SELECT *` rewrite; exit 1, nothing written, on the
      untouched tree), and `models.go` was stale since 3aa018ad (no
      `CustomPattern`, no `link_kind`, pre-00057 `Defect` columns);
      the lane's narrowed recipe (`$HOME/.tmp-ci/r9d-sqlc/sqlc-r9d.yaml`:
      the schema as the shared files plus the SQLite twins, exactly
      what `dialectFS` shows the engine, and the two ASCII query files)
      reproduces `js_detectors.sql.go` byte-identically, so its
      `plugin_rules.sql.go` and `models.go` are the generated truth
      (the structs other packages use -- `ApiKey`, `AuditLog`,
      `JsDetector*` -- unchanged). ORACLES, each RED before the
      migration and GREEN after: `TestPluginRuleIdentityIndexIsPartial`
      (FIX 1's probe: two ''-identity rows admitted, the plugin's second
      same-identity row refused), `TestPluginRulePairIndexHeldPair`
      (FIX 2's probe: the proposed row of a held pair admitted, its
      activation REFUSED by `uq_custom_patterns_pair`),
      `TestPluginRulesSurface` (every unlawful transition 0 rows; every
      merge the NULL target, supplement, flag 0; the release over a
      seeded open and dismissed suggestion: the open row open and
      candidate-less, the dismissed byte-identical; the ENGINE leg:
      a raw UPDATE giving an `auto_merged` row a target, `replace` or
      the flag REFUSED by the CHECK, and A8's same-statement accept
      accepted), `TestPluginRuleOptinsDefaultsToOff` (no row, the
      upsert, the flip), `TestUpgrade00060PluginRules` (SQLite: two
      00056-era rows seeded in ONE project before the Up, both
      `authored` with '' identity after; the Down reverses to 15
      columns with the rows intact; the re-Up converges) and
      `TestUpgrade00060PluginRulesPostgres` (the same cycle on embedded
      Postgres 17, the CHECK on ADD COLUMN applied and enforced, its
      constraint pinned by definition -- Postgres names it
      `custom_patterns_check1`, a multi-column CHECK is the table's).
      RED lines (`$HOME/.tmp-ci/r9d-logs/10-red-before-migration.log`,
      `10b-red-before-migration-updown.log`): "no column named
      proposed_by", "no such table: plugin_rule_optins", "after the
      Up: version=59 err=<nil>, want 60" on both engines. GREEN
      (`11-green-oracle.log`, `12-green-six-verbose.log`, Postgres PASS
      4.74s, not skipped; `38-green-oracle-final.log` after the lint
      fix): `just testf '^Test(PluginRule|Migrat|Migration|Goose|Down)'
      ./internal/db` ok. THE MUTANTS RED: the merge copying the flag
      on (`20-mutant-merge-flag.log`: the merge reads 0 rows -- the
      ENGINE's CHECK refuses it before the writer can land it); the
      unpartial identity index (`21-mutant-unpartial-index.log`:
      "UNIQUE constraint failed: custom_patterns.project_id,
      proposed_by, rule_key, content_hash" on SQLite, "could not create
      unique index" SQLSTATE 23505 on Postgres, three tests red); the
      release written as the sticky dismiss (`22-mutant-sticky-dismiss.log`:
      the released row reads `dismissed`). Each restored, the
      generated file re-diffed identical. GATES through `just`, logs
      under `$HOME/.tmp-ci/r9d-logs/`: `just build` (30), `just vet`
      (31), `just fmt` no file changed (32), `just testf '.'
      ./internal/db/... 30m` ok 1497s (33), `just lint` green "1132
      findings in 109 keys, none above the baseline" (34; the lane's
      own first run was red by three keys in the test file's
      foreign_key_check block -- fixed in the file, the baseline
      untouched), `just _sec-orgscope` PASS with 110 tenant-owned
      tables (36b), `bash scripts/check-vocabulary.sh` OK, 0 in the
      zone (35), `npx --no-install openspec validate
      add-plugin-supplied-rules --strict` valid (37). OUTSIDE THE ZONE,
      NAMED NOT FIXED: `sqlc.yaml` (a schema list without the
      `.postgres.sql` twins, and the ASCII-ifying of `keys.sql` /
      `settings.sql`'s comment lines, would make `sqlc generate` run
      again for every lane); inside the zone, `upgrade_00059_test.go`'s
      top-version pin after its crash re-run moved from `Up(ctx)` to
      `UpTo(ctx, 59)` (00060 made the bare `Up` land at 60).
- [x] 3. THE RULES MODEL (zone T: `internal/triage/plugin_rules.go`
      (NEW), `custom_matcher.go`, `custom_patterns.go`,
      `defect_merge.go` (the hand-written path's adoption, R-R10 and
      R-R14: REVIEW ROUND 1, FIX 4; `overrides.go` is NOT in the zone,
      its verbs cannot reach a plugin row: REVIEW ROUND 2, item 2),
      `plugindetector.go` (the interface line), `plugin_rules_test.go`
      (NEW), `custom_patterns_test.go`, `plugindetector_test.go` (its
      `fakePluginHost` at `:735-746`, the interface's only other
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
      SKIPS the merge, the row stays `proposed`, the ON answer counts
      it and the summary row counts it when the booking changed a row,
      the project's booking commits: REVIEW ROUND 1, FIX 2; the void
      probe: a pattern-born defect reading `invalid` SKIPS the merge and
      counts the same way, the writer never writing `defects.state`:
      REVIEW ROUND 1, FIX 5), the supersede after EVERY merge and
      re-merge as after an
      accept (REVIEW ROUND 1, FIX 6), the re-merge of an `optin_off`
      row, the tombstone skip, the supersede, the in-tx audit rows through
      `dbqueries`' `InsertAudit` on the tx with the project's org and
      the 4 KiB bound, the summary row ONLY when the booking changed a
      row (an insert, merge, re-merge or supersede), counting the skips
      it met when it is written; a booking that only re-skips (a held
      pair, a voided pattern-born defect, a tombstone, a cap refusal)
      writes nothing (REVIEW ROUND 2, item 3; R-R7); the pattern-born
      defect minted through `mintPatternBornTx`
      (the create path's mint, extracted from `custom_patterns.go:382-390` into `mintPatternBornTx` (`:536-596`)
      with an explicit reactivate flag: the human create passes true and
      keeps today's law, the auto-merge passes false; the title the
      pattern's first regex line — CODE REVIEW ROUND 1, item 6, RULED:
      a proposal carries no name)), `SetPluginRuleOptIn(ctx,
      actor, project, pluginID string, on bool)` (ON: the row and, per
      key, the NEWEST waiting proposal merged, the key's other contents
      superseded; OFF: the row and every merged rule revoked `optin_off`,
      each through `releaseCustomTx`, and every open suggestion the
      revoked rows put in the queue released through
      `ReleasePluginRuleSuggestions` in the same transaction: the rows
      stay `open`, `defect_id` NULL, `proposed_by` and `confidence`
      empty, a `dismissed` row never touched (REVIEW ROUND 1, FIX 3;
      REVIEW ROUND 2, item 1); the `pattern.opt_in` row after commit,
      naming merged, superseded and skipped (always counted, whatever
      the booking's rule), the answer carrying the same),
      `AcceptPluginRule(ctx, actor,
      project, id string, in CustomPatternInput)` (the create path's law
      on the final shape, the mint, the supersede, the lifecycle write,
      `pattern.accept` after commit; 404, 409 `pattern-not-a-proposal`,
      the breadth 409), `RevokePluginRule(ctx, actor, project, id,
      note)` (the release pass for a live row and its open suggestions
      released the same way, `human`, `pattern.revoke`;
      400 `pattern-not-plugin-authored`); the hand-written path
      (`repointCustomsTx`'s standalone walk in `defect_merge.go`) adopts
      an `auto_merged` row through `AcceptPluginRule` on the same
      transaction BEFORE the re-point lands; `overrides.go` is NOT
      edited: `upsertDefectCustomTx` and `ClearPatternOverride` find
      their rows only through `defectCustomIDsTx`
      (`target_defect_id = ? AND active = 1`), which an `auto_merged`
      row can never match (REVIEW ROUND 1, FIX 4; REVIEW ROUND 2, item
      2; R-R10); `CustomPattern` gains the nine
      fields and `ListCustomPatterns` selects them (the column list and
      the join read extended); `UpdateCustomPattern` adopts an
      `auto_merged` row (the accept with the edits) and answers 409
      `pattern-not-a-proposal` on `proposed` and `revoked`; `DELETE`
      unchanged; the human create's standalone law (the flag forced on,
      `custom_patterns.go:313`) re-pinned. Tests: the guards' table in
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
      5), `TestPluginRuleSuggestionsBoundByShape` (FIX 3; REVIEW ROUND
      2, item 1: N shapes, N open; OFF, 0 open naming the pattern-born
      defect and the N shapes' rows still open with `defect_id` NULL,
      `proposed_by` and `confidence` empty; REVIEW ROUND 3, item 1: a
      later failure of a released MISS shape (no defect claims it, no
      suggest-tier candidate) leaves its row OPEN and candidate-less, and
      a human rule's confirm gate created after OFF on a released miss
      shape refills its candidate; a later failure of a released
      ATTACHED shape resolves its row (`confirmed`, `defect_id` the
      attached defect, `defects.go:574-581`); red under a sticky dismiss
      on both legs (the row reads `dismissed`)),
      `TestPluginRuleMergeSupersedesTheKeysOtherContents`
      (FIX 6), `TestPluginRuleOptInOnMergesTheNewestContentPerKey` (FIX
      6), `TestPluginRuleMergeRepointAdopts`,
      `TestPluginRuleOverrideVerbsNeverReachAMergedRow` (FIX 4; REVIEW
      ROUND 2, item 2; REVIEW ROUND 3, the setups named. Leg 1: the
      per-defect PUT on a merged rule's pattern-born defect X (minted
      `computed`, `custom_patterns.go:580`) drives two pairs in turn: the
      merged row's own pair answers 409 through the duplicate probe
      (`dupActivePatternTx`), then a different pair answers 200 with a
      NEW human replace custom targeting X and X's gate set; the
      `auto_merged` row is byte-identical after each. Leg 2, run AFTER
      leg 1's landing so X carries the gate (`ClearPatternOverride`
      refuses a gate-less defect with 409 at `overrides.go:237-239`,
      before `defectCustomIDsTx` runs, which would make the leg
      vacuous): the per-defect DELETE on X deletes exactly leg 1's human
      custom and clears the gate; the `auto_merged` row is
      byte-identical. Leg 3, the chain, with a SIGNATURE-LESS survivor (a
      defect created by hand, so the merge's broaden skips as
      `target-patternless`, `defect_merge.go:193-196`; a survivor with a
      signature receives a NEW human replace custom from the broaden at
      `defect_merge.go:450-464`, which runs before the re-point at
      `:535`, and the PUT would answer 409 on two customs,
      `overrides.go:116-119`): merge X into that survivor, the re-point
      adopts the row, and the per-defect PUT on the survivor rewrites
      that `accepted` row (the new pair, `mode = replace`) whose
      `created_by` is the human. Red: a `defectCustomIDsTx` widened to
      the pattern-born standalone turns leg 1 red on both pairs (the own
      pair finds the merged row as X's one custom and the no-op gate,
      `overrides.go:129-130`, answers 200 instead of 409; the different
      pair's UPDATE to `replace` at `overrides.go:138` is refused by the
      CHECK and the PUT fails); that widening leaves leg 2 vacuous (leg 1
      never lands, so X stays gate-less and the DELETE answers 409 at
      `overrides.go:237-239`), so leg 2's mutant is the widening at the
      DELETE's call alone (`overrides.go:240`, the PUT's call at `:112`
      left narrow): leg 1 lands, and the DELETE finds both rows and
      removes the merged one; an adoption that leaves `created_by` the
      plugin turns leg 3 red), plus
      `TestPluginRuleReproposalIsIdempotent` (the second booking writes
      nothing over a persistent skip either: REVIEW ROUND 2, item 3),
      `TestPluginRuleSupersededOnAccept`,
      `TestPluginRuleTombstoneStaysRevoked` (changes nothing and writes
      no row: REVIEW ROUND 2, item 3), `TestPluginRuleCapHolds`,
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
      `TestPluginRuleAutoMergeNeverReactivatesAVoidedDefect`; the
      release dropped from OFF: `TestPluginRuleSuggestionsBoundByShape`
      reads N suggestions naming the pattern-born defect after OFF; the
      release written as the sticky dismiss instead (the mutant REVIEW
      ROUND 2, item 1 asks for): a later failure of a released shape
      leaves its row `dismissed`, and the test reads it red; the
      summary row written on a re-skip alone:
      `TestPluginRuleReproposalIsIdempotent` reads a second summary row;
      the adoption dropped from `repointCustomsTx`:
      `TestPluginRuleMergeRepointAdopts` (the CHECK fails the merge); the
      supersede after a merge dropped:
      `TestPluginRuleMergeSupersedesTheKeysOtherContents`; ON merging
      every content of a key: `TestPluginRuleOptInOnMergesTheNewestContentPerKey`;
      `TestCustomsKindAllowList` green: `customs_kind.go` is untouched).
      DONE (2026-12-03, zone T, in the clone `$HOME/.tmp-ci/r9t-clone`,
      the commit this note rides in; the logs under
      `$HOME/.tmp-ci/r9t-logs/`; the report
      `_work/briefs/impl-r9b-t.report.md`). THE OPENING: lane D's
      85a82e0a merged over lane P's b788ccf0 (b497740c) under the
      master's ruling on the one conflict, this file's two DONE notes
      kept in task order; the re-read found 30c9c974 had shifted
      `custom_matcher.go` (+1) and `defect_merge.go` (-2 to -4) beside
      A10's `overrides.go` (+1), and `plugindetector_test.go` +3: every
      citation corrected above in the commit that uses it, and
      `overrides.go` added to design 5's re-read list.
      WHAT LANDED: `plugin_rules.go` (NEW): `ProposePluginRules` (one
      transaction per project: the identity probe, the cap, the insert
      `proposed`, the merge behind its two gates when the switch is on,
      the re-merge of an `optin_off` row, the tombstone skip, the
      supersede after every merge with the superseded rows' suggestions
      released, `pattern.auto_merge` and `pattern.propose` through
      `dbqueries.InsertAudit` ON THE BOOKING'S TX with the project's
      org, the summary row only when `Changed`), `SetPluginRuleOptIn`
      (ON: per key the newest waiting proposal merged, the key's other
      contents superseded after the merge; OFF: every `auto_merged` row
      revoked `optin_off`, one `pattern.revoke` row each IN the
      transaction, every open suggestion released through
      `ReleasePluginRuleSuggestions` -- the rows stay open,
      candidate-less; `pattern.opt_in` after commit naming the counts),
      `AcceptPluginRule` (the create path's whole law on the final
      shape, the mint with reactivate true, the CAS then the body's
      columns (A8), the supersede, `pattern.accept` after commit; an
      `accepted` row's accept is the edit), `RevokePluginRule`
      (`human`, the release pass for a live row, the suggestions
      released, 400 on `authored`, a second revoke a no-op);
      `custom_matcher.go`: the load predicate names the acting
      lifecycles, the ORDER BY leads with the fence's CASE, the
      not-running filter read once per load through
      `PluginHost.IsPluginRunning` (no host: every plugin row silent),
      the switch's first case `(c.target == "" && c.autoMerge) || ...`;
      `custom_patterns.go`: the nine fields on `CustomPattern`, the
      column list and `ListCustomPatterns` extended, `mintPatternBornTx`
      extracted with the explicit reactivate flag (the create passes
      true), `UpdateCustomPattern` adopts an `auto_merged` row through
      the accept and answers 409 `pattern-not-a-proposal` on `proposed`
      and `revoked` (its transaction is rolled back first: the write
      pool is the single serialized writer); `defect_merge.go`:
      `repointCustomsTx` adopts an `auto_merged` standalone through the
      accept's CAS before the re-point, a `pattern.accept` row naming
      `merge-repoint` IN the merge's transaction; `plugindetector.go`:
      the interface line; `plugindetector_test.go`: the double answers
      running. `overrides.go` untouched (byte-identical to HEAD).
      THE LAW: the four pass-level oracles RED FIRST against the
      pre-change pass (`01-red-first-pass-oracles.log`: the proposal
      attached, the human rule lost, the computed link did not land,
      the not-running plugin attached) and GREEN after; every oracle of
      design 3 naming zone T green (`03-plugin-rule-family-green.log`,
      22 tests; `13-oracle-pattern.log`, the archived suites beside);
      the sixteen named mutants each RED under its planting and the
      file restored byte-identical (`m01` to `m16`): the old ORDER BY,
      the standalone branch without the flag, the lifecycle arm
      dropped, the audit moved after commit (0 rows with the hook
      nil), the running filter dropped, the pair probe dropped (the
      pair index fails the whole booking), the reactivate flag
      ignored, the release dropped from OFF (3 naming after OFF), the
      sticky dismiss (the released rows read `dismissed`), the
      summary row on a re-skip (a second `pattern.propose`), the
      adoption dropped (the CHECK fails the merge), the supersede
      dropped, ON merging every content, and the three leg mutants
      (the widened `defectCustomIDsTx` turns leg 1 red on the own
      pair: 200 instead of 409; the widening at the DELETE's call
      alone removes the merged row in leg 2; the adoption leaving
      `created_by` the plugin turns leg 3 red).
      RULINGS THE SPEC LEFT TO THE ZONE (recorded for the review): (a)
      ONE hand-written read, `pluginRuleRowsTx` (the ON flip's per-key
      walk and the OFF flip's release and per-row rows need the rows;
      the surface's `:execrows` statements answer a count, never the
      ids) -- the seam zone D owes is `ListPluginRuleRowsByLifecycle
      :many`, NAMED in the report; (b) a superseded sibling's open
      suggestions are released and one `pattern.revoke` row (system,
      `superseded`) is written per sibling; (c) a skipped newest
      content leaves its key's older contents proposed (the supersede
      follows a merge, as after an accept); (d) the cap holds a
      re-merge too (a row that would become live beyond it stays
      revoked, counted); (e) the re-point's adoption is the CAS and its
      row, no supersede; (f) the booking validates each rule's pair
      and key inside the loop (a direct caller's bad rule fails its
      project's booking whole -- the oracle's abort leg); (g) a
      duplicate identity within one answer is a no-op (the wire
      refuses it). NAMED, NOT FIXED (CORRECTED BY THE CODE REVIEW OF
      RECORD: `ReleasePluginRuleSuggestions`'s `sqlc.slice` expands
      BEFORE the rebind, which `jsTxQ` and `RebindDB` run on the final
      string at exec, so it binds on Postgres:
      `TestUpgrade00060PluginRulesPostgres`'s release leg);
      `auth.boundJSON` is unexported and its file
      is zone A's read-only, so the in-tx rows carry a twin
      (`boundAuditJSON`, the same 4 KiB and marker).
- [x] 4. THE WIRING AND THE ROUTES (zone S:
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
      DONE (2026-12-03, zone S, in the clone `$HOME/.tmp-ci/r9s-clone`,
      the commit this note rides in; the logs under
      `$HOME/.tmp-ci/r9s-logs/`; the report
      `_work/briefs/impl-r9b-s.report.md`). THE OPENING: the design's
      `routes_plugin.go` citations were re-read at opening — `auditInsertTx`
      `:1503`, `describeObserved` `:1546`, `runGenerationDrainer` `:1586`,
      `bookPluginGeneration` `:1718` (each seven lines below the design's,
      after the server's Close landings) — and `internal/server` was
      otherwise as the design describes. WHAT LANDED: `routes_plugin.go`:
      the plane's `rulesCh` (256 slots), `rulesDone` and `rulesBook`
      (substitutable, the describe's `book`), `rulesObserved` as the
      host's `OnDetectorRules` (wired in `startPluginRuntime` beside the
      describe seam), `runRulesDrainer` with `drainBufferedRules` (the
      generation drainer's shape: the stop looked at without blocking
      before the wait, so a teardown wins over buffered work), the
      ladder's three cores made generic (`retryUntilLanded`,
      `bookAttemptWith`, `bookLastAttemptWith`: the describe-shaped
      `bookWithRetry` and `bookLastAttempt` keep their names and
      signatures — the generation oracles' calls — and delegate;
      `bookAttempt`, whose only caller was the old `bookWithRetry`, is
      gone, its body `bookAttemptWith`), ONE
      tuning for both drainers (the `pluginGen*` constants), the
      planeDone closer waiting `<-p.rulesDone` too, and
      `bookDetectorRules` (the projects walk `SELECT id, org_id FROM
      projects WHERE kind <> 'virtual' ORDER BY id`, read whole and
      closed before the first booking; one `ProposePluginRules` per
      project; the errors joined per project; an empty set books nothing
      and walks nothing). `routes_custom.go`: the four handlers mounted
      (the literal `plugin-opt-ins` before `{id}`), `handleCustomPatternAccept`
      (an absent body accepts as proposed; a present one is the edits,
      `writeBreadthOrErr`'s 409 with the preview payload),
      `handleCustomPatternRevoke` (200 answering the row's view after the
      verb, the second revoke a 200 no-op), `handlePluginRuleOptInsList`
      (`ListPluginRuleOptins`, zone D's sqlc, UNION the plugin-origin rows
      of `ListCustomPatterns`, zone T: `pluginId`, `autoMerge`, `setBy`,
      `setAt`, `waiting` = `proposed`, `merged` = `auto_merged`; plugin id
      first; a plugin without an opt-in row reads off),
      `handlePluginRuleOptInPut` (`plugin.ValidPluginID` at the edge BEFORE
      the body is read, 400 `malformed-plugin-id`; the body's `autoMerge`
      REQUIRED, 400 `auto-merge-required`; the 1 MiB authoring cap; the
      answer the model's own `PluginRuleOptInOut`). `openapi.go`: the four
      rows, the nine lifecycle fields on both custom-pattern views, the
      `PluginRuleOptInList`/`PluginRuleOptInBody` (`autoMerge` required)/
      `PluginRuleOptInOut`/`PluginRuleRevokeBody` schemas; the golden
      regenerated through `just openapi`. `it_plugin_rules_test.go` (NEW,
      internal): `TestPluginRulesBookingLandsInEveryRealProject`,
      `TestPluginRulesVerbsAnswerTheCodes`,
      `TestPluginRulesOptInOnCountsAHeldPairAndOffRevokes`,
      `TestPluginRulesOptInProjectRoleLeg`,
      `TestPluginRulesCloseSettlesABookingInFlight`,
      `TestPluginRulesCloseSettlesWhenTheBookingNeverLands`.
      THE LAW, EACH ORACLE RED FIRST (the mechanism's absence, each
      compile-able) AND GREEN: the wiring — `opts.OnDetectorRules` dropped
      (`10-red-first-unwired.log`): "the booking did not land 3 proposed
      rows ... rules-proj-a=0 rules-proj-b=0 ... state running"; the auth
      — the PUT in its class today, an instance-plane lane
      (`11-red-first-instance-plane.log`): "the project admin override:
      403, want 200 ... a project-scoped wildcard never opens this
      surface"; the teardown — the closer without `<-p.rulesDone`
      (`12-red-first-closer.log`): "want 2 attempts, got 1" (Close
      returned before the last attempt). GREEN
      (`20-oracle-family.log`): `just testf '^Test(PluginRule|PluginRules|
      ServerClose|Close)' ./internal/server` ok, 190.6 s. THE MUTANTS,
      each RED under its planting and restored byte-identical (the
      `.verdict` files carry the sha256 before, planted and restored):
      m1 the PUT an instance-plane lane again (`11-...`, the design's
      named mutant: 200 becomes 403), m2 the closer skipping `rulesDone`
      (`12-...`), m3 the hook unwired (`10-...`), m4 the handler's
      `ValidPluginID` dropped (`30-mutant-m4-validator-dropped.log`: the
      code reads `bad-request`, the model's backstop, where the edge says
      `malformed-plugin-id`), m5 the body's required field read as a
      silent OFF (`31-mutant-m5-silent-off.log`: `{}`, a null and a typo'd
      field answer 200 with `autoMerge:false`), m6 the walk's virtual
      filter dropped (`32-mutant-m6-virtual-filter-dropped.log`: "the
      virtual project received 3 proposals"). THE CROSS-CHECKS: the
      plugin-plane family green on the refactored ladder and the
      three-channel closer (`40-plugin-plane-family.log`: `^Test(Plugin|
      Plugins|DetectionPolicy)` ok, 337.9 s — the generation oracles, the
      plane's IT suite, the detector and seed-trigger suites beside
      zone S's); the mux/table parity and the golden
      (`04-parity-and-golden-with-zone-a-staged.log`); the drift test and
      the RBAC battery (`41-table-golden-fixture-rbac.log`). GATES
      through `just`: `just build` (50), `just vet` (51), `just fmt` no
      file changed (52), `just lint` (53), `bash
      scripts/check-vocabulary.sh` OK, 3039 files (54), `just
      _sec-orgscope` PASS (55), `npx --no-install openspec validate
      add-plugin-supplied-rules --strict` (56). THE SEAM, OUTSIDE THE
      ZONE, STAGED AND NAMED (the one file): `internal/auth/routes.go`
      carries task 5's four lines VERBATIM as the design spells them
      (`defects:write` accept and revoke; `defects:read` on the literal
      opt-ins read, listed BEFORE the `{id}` read; `plugins:write` on the
      PUT, all `KindProject`, the `pID` token) — in a SEPARATE commit,
      because the middleware 404s a mounted route the table lacks
      (`03-seam-parity-before-zone-a.log`: `TestAuthSpecsMatchMountedMux`
      red by exactly the four routes) and no HTTP oracle of this task can
      run otherwise; the master lands task 5 by pathspec over that file
      and takes or replaces the lines. `it_rbac_test.go` is NOT touched
      (zone A's: the battery's PUT body entry is task 5's). RULINGS THE
      SPEC LEFT TO THE ZONE (recorded for the review): (a) the PUT's
      body must SAY which way (`autoMerge` required): the spec's body is
      `{autoMerge: boolean}`, and a missing field would flip a trust
      switch OFF by omission; (b) the edge's validator answers its own
      code so the edge's check is an oracle (m4); (c) the opt-ins list is
      a composition of the two earlier zones' reads, no new SQL; (d) the
      revoke answers the row's view; (e) the accept's body is optional;
      (f) Go's decoder matches JSON names case-insensitively, so
      `automerge` still says which way — the test's typo leg is the
      snake_case `auto_merge`; (g) the harness seeds its projects BEFORE
      the boot: the double's first spawn books at once, and a project
      created after a spawn waits for the next (R-R8) — the first run
      lost that race (0 rows) and the seed moved. PRE-EXISTING AT THE
      TIP, PROVEN BY THE A/B ON THE PRISTINE TREE
      (`42-ab-pristine-tree.log`, the clone's `65795448` with this zone
      stashed): `TestAPIVersionFixtureGate` red on `case-history` (a
      `defects: []` field and a `build.url` in the golden's twin) at both
      dated versions, and `TestRBACRouteTableRoleColumns` red by SIX
      lines, all `/detectors/...` ("authorship requires the org owner"),
      the same six with and without this zone — the four routes add none;
      "the fixture gate green untouched" is therefore not this tip's to
      give, and no dated version was cut (R-R13). NOT RUN (the package is
      heavy): the whole of `./internal/server` — the named families
      above, the close pins (`ServerClose*`, in the oracle family) and
      the auth package's table tests (`05-auth-table-tests-with-zone-a-
      staged.log`, `^Test(ResolveRoute|PATScope|Scope|Specs|Routes)`,
      zone A's lines staged) are what ran.
- [x] 5. THE ROUTE TABLE (zone A: `internal/auth/routes.go`, the RBAC
      battery's body table in `internal/server/it_rbac_test.go`). R-R6:
      four lines beside the custom-patterns block (`routes.go:281` to
      `:306`): `POST .../custom-patterns/{id}/accept` and
      `.../{id}/revoke` under `defects:write`; `GET
      .../custom-patterns/plugin-opt-ins` under `defects:read`, listed
      BEFORE `GET .../custom-patterns/{id}` (the `defects/timeline`
      precedent, `routes.go:239-243`); `PUT
      .../custom-patterns/plugin-opt-ins/{id}` under
      `plugins:write`, all `KindProject`; the plugin-id segment is the
      `pID` token (`{id}`), because `ResolveRoute` (`routes.go:852-862`)
      treats only its listed tokens as params and `{pluginId}` is not
      one (REVIEW ROUND 1, FIX 9c); the battery's PUT body entry.
      `internal/auth/audit.go` is NOT edited. ORACLE:
      `just testf '^TestRBACRouteTableRoleColumns' ./internal/server` green
      with the PUT's ORG columns (the org owner granted and reaching the
      handler; viewer, developer, maintainer and the content-blind org
      admin refused 403 before any handler runs; the PROJECT-role column
      is task 4's leg in `it_plugin_rules_test.go`, zone S's file: FIX 8),
      the battery's body table carrying the PUT's body;
      `just testf '^Test(ResolveRoute|PATScope|Scope)' ./internal/auth`
      green; a mutant that moves the PUT to `project-settings:write`
      turns the maintainer's column red.
      DONE (2026-12-03, zone A, in the clone `$HOME/.tmp-ci/r9a-clone`
      on the seam ad55f89a — the zone's files in `841f31dd`, this note
      in the commit after it; the logs under `$HOME/.tmp-ci/r9a-logs/`;
      the report `_work/briefs/impl-r9b-a.report.md`; a CONTINUATION
      lane: the first lane's tree, uncommitted when the ~11:36 and
      15:40 reboots closed it, was verified by sha256 against its own
      saved `routes.go.final` and finished — nothing redone). THE LAW:
      the four lines stand as the seam staged them, verbatim; the six
      `custom-patterns/{id}` lines the seam had placed ABOVE them now
      sit BELOW the literal — a pure move, byte-identical lines (FIX
      9c: the literal opt-ins read is listed BEFORE the `{id}` read;
      the seam contradicted its own comment and R-R6); the battery's
      body entry `{"autoMerge":false}` (OFF arms nothing; the sweep's
      seed id is a plugin the host does not know — the no-op switch's
      real 200, not the edge's 400). THE ORACLES (NEW
      `internal/auth/routes_plugin_rules_test.go`, three tests):
      `TestResolveRoutePluginRuleLines` — the verb, scope, KindProject
      and captured project of each line, each spelled once, the `pID`
      token matching four real plugin ids, the literal before the
      `{id}` read; `TestResolveRoutePluginRuleUnlawfulVerbsRefused` —
      fourteen unlawful verb/shape pairs resolve to no rule and the
      middleware answers the 404 "no such route", to the project-scoped
      star key and to no credential alike;
      `TestScopePluginRuleOptInIsTheProjectAdmins` — the project
      ladder (viewer, developer, maintainer, admin) and the org ladder
      (viewer, developer, maintainer, the content-blind admin, owner)
      against the real middleware on the four lines, every refusal
      naming the missing scope; `read:*` reads the opt-ins and never
      writes one; the plane — the project admin's star reaches the
      write at the PROJECT plane and the star gate refuses it on
      `POST /api/v1/plugins`. RED FIRST (m0: the staged block removed,
      restored byte-identical, sha256 `b7402868…`):
      `10-red-first-m0-lines-absent.log` (the scope oracle's fifteen
      middleware legs all 404; the lines' oracle "resolves to no
      rule", "spelled 0 times") and `11-red-first-m0-parity.log`
      (`TestAuthSpecsMatchMountedMux`: the four mux routes missing from
      the table); green restored, `12-green-m0-restored.log`; planted
      again on the committed oracle file after the lint fix (below):
      `70-m0-committed-auth.log`, `71-m0-committed-parity.log`, the same
      red lines. ORACLES:
      `TestAuthSpecsMatchMountedMux` ok on the final tree
      (`55-gate-parity.log`); `just testf '^Test(ResolveRoute|PATScope|
      Scope)' ./internal/auth` ok (`54-gate-auth-family.log`, 380 s on
      the committed file; 896 s on the pre-fix file,
      `54-gate-auth-family.pre-fix.log`);
      the battery `^TestRBACRouteTableRoleColumns$ ./internal/server`
      is RED on this branch for PRE-EXISTING lines only, by A/B
      (`42b-battery-ab.verdict`): the clean seam (A,
      `01-battery-baseline-ad55f89a.log`) and the final tree (B,
      `41-battery-with-body-entry.log`) carry the SAME eight lines —
      six ROLE COLUMN on `/detectors` ("authorship requires the org
      owner (org tier)", the maintainer column) and two "sweep
      incomplete" (no seed for `{fingerprint}`, `{defect}`) — none
      naming custom-patterns: the PUT row's five columns behaved (the
      four routes' columns probed directly,
      `40-probe-four-route-columns.log`: the PUT viewer, developer,
      maintainer and the org admin 403, the owner 200; accept and
      revoke viewer 403, org admin 403, developer, maintainer and owner
      at the handler; the opt-ins read 200 for every content role).
      MUTANTS (each planted, red, restored byte-identical by sha256 —
      the `.verdict` files): m1 the PUT under
      `project-settings:write` — the scope oracle red (`maintainer:
      opt-in write = 200, want 403`; `20-m1-auth-family.log`) and
      zone S's project-role leg red (`21-m1-s-project-role-leg.log`),
      the same red on the committed oracle file
      (`72-m1-committed-auth.log`);
      AGAINST THE BATTERY ITSELF m1 is NOT red
      (`m1-put-project-settings.battery.verdict`, `60-m1-battery.log`:
      the same eight pre-existing lines, none naming the PUT) — the
      battery's oracle reads the scope FROM the table
      (`rbacRoleGrants(role, route.Scope.Resource, …)`), and the
      maintainer carries `project-settings:write`, so a same-role
      scope swap moves the oracle with the line; m2 the `{pluginId}`
      token — red, the PUT resolves to no rule (`22-m2-auth-family.log`),
      zone S's leg red (`24-m2-s-project-role-leg.log`), the parity
      test BLIND (green, `23-m2-parity-blind.log`: it normalizes every
      `{…}` to `{}`); m3 the literal after the `{id}` read — red
      (`25-m3-auth-family.log`), the parity test blind
      (`26-m3-parity-blind.log`); m4 the PUT at the instance plane
      (`KindGlobal`) — red (`27-m4-auth-family.log`,
      `28-m4-s-project-role-leg.log`); m5 the read under
      `plugins:read` — red (`29-m5-auth-family.log`); m6 a widened
      verb (GET accept) — the verbs oracle red (`30-m6-auth-family.log`)
      and the parity test red on the dead entry
      (`31-m6-parity-dead-entry.log`); m7 accept under `defects:read`
      — red (`32-m7-auth-family.log`). GATES on the final tree: `just
      build` (`52-gate-build.log`), `just vet` (`53-gate-vet.log`),
      gofmt clean (`50-gate-gofmt.log`, re-checked at the commit,
      `59-gate-gofmt-committed.log`),
      the vocabulary gate 0 (`57-gate-vocabulary.log`), `just lint`
      at the baseline (`56-gate-lint.log`; its first run was RED on the
      oracle file alone — `internal/auth bodyclose: counted 29, recorded
      26`, `56-gate-lint.red-bodyclose.log`: the package's `c.do` closes
      bodies through `t.Cleanup`, which bodyclose cannot see, so the
      three new call sites now close theirs at the site —
      `62-fix-bodyclose-focused.log` green, the family re-run on the
      fixed file), `npx --no-install openspec
      validate add-plugin-supplied-rules --strict` valid
      (`58-openspec-validate.log`). DECISIONS RECORDED FOR THE REVIEW
      (the spec silent, or the seam off its own text): (a) the seam's
      placement — zone S staged the four lines BELOW the `{id}` family
      with a comment saying "BEFORE"; the move of the six lines is the
      task's "listed BEFORE" made true, nothing else in the table
      changed (the only resolution that moves is
      `GET …/custom-patterns/plugin-opt-ins`, from the `{id}` rule to
      its own — the same scope, the honest rule); (b) the oracle file
      is NEW in zone A's package — the zone map names `routes.go` and
      `it_rbac_test.go` alone; the task's oracles (the lines, the
      verbs, the scopes) had no home in an existing file; (c) the
      battery's blind spot (m1) above — the task's "turns the
      maintainer's column red" is met by the auth family's matrix and
      zone S's leg, never by the battery; (d) the battery's eight red
      lines are outside zone A (`/detectors` authorship is org-tier
      only — the maintainer column; two missing sweep seeds) and are
      NOT fixed here: flagged for the master.
- [x] 6. THE WEB (zone W: `web/src/components/defects/CustomPatternsSection.vue`,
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
      DONE (2026-12-03, zone W; the first lane closed by the box's
      first reset with seven files uncommitted in its clone and its
      journey never run; finished by its continuation after the second
      reset. In the clone `$HOME/.tmp-ci/r9w-clone`, the bot's commits:
      `ee483bc9` (the predecessor's seven files, verified byte-identical
      to its gold copies, plus the journey's two type errors), then
      `12117842` and `4d940aae` (the journey: a goto before its first
      readiness wait, each row's own key and pair read from the API, a
      sweep of earlier runs' leftovers after the landing), `169d2bc6`
      (the byline), `503cea92` (the row's two lines), `236d3140` (the
      vocabulary gate), `a290c0ca` and `5782cee1` (the badge),
      `7cf68681` (the indentation), this note. The logs
      `$HOME/.tmp-ci/r9w-logs/`, the predecessor's
      `$HOME/.tmp-ci/r9w-w/`; the report
      `_work/briefs/impl-r9b-w.report.md`; the evidence
      `_work/shots/r9w-5782cee1/` (96 shots: before/after pairs at
      1440, 820 and 390, light and dark, and the surfaces after). THE
      DESIGN BASIS (rule 8): the List archetype (`TorSection` over
      `TorListRow`, the heading's count), the plugin state chip's
      grammar for the badge (STYLEGUIDE.md, on the control fill at the
      content floor), the settings archetype's boolean control
      (`LabelKindRegistry.vue`'s `.offer`: a button `role="switch"` with
      the word inside, `.on` the accent fill), the Settings autosave
      model (add-ui-page-anatomy design 10: one write on the change,
      no success toast, the answer read in place, a refusal at the
      control), `ConsequenceStrip` for the revoke, `patternShortId`
      under the ULID display law. WHAT LANDED: the proposals group (the
      rows of lifecycle `proposed` or `auto_merged`, their badge
      (`plugin <id> · <key>`, the id giving way before the key), their
      author line, their `CPT-` id, the group's note stating the
      guards); Accept (the editor prefilled, `Accept pattern`, POST
      `/accept`, the 409 `pattern-not-a-proposal` in product words and
      the list re-read; Delete absent on every plugin-origin row) and
      Revoke (the strip's consequence, then POST `/revoke`); the main
      list keeping accepted and revoked plugin rows with their badge
      and author line, no verb at all on a revoked row; the switch
      block (one switch per plugin, the facts, the consequence before
      the flip, the disabled reason, the answer's true counts in a
      status region, a refusal in an alert at the switch, the list
      re-read after every flip); the byline counting patterns apart
      from proposals; the model's types, verbs, refusal predicates,
      copy, `canFlipPluginRules`, and the six audit labels. EACH
      ORACLE, RED FIRST THEN GREEN: `pluginRuleOptIn.spec.ts` NEW, 15
      failed | 1 passed on the base (`RED-pluginRuleOptIn.base.log`),
      16 passed after; the proposals group's ten in
      `defectsCustomPatterns.spec.ts`, 10 failed | 31 passed on the
      base (`RED-defectsCustomPatterns.base.log`), 42 passed after
      (the group, the badges, the verbs' calls and codes, the 409 on a
      second accept, the mutant, the row's two lines, the byline, the
      titles); the M7 ledger red (`g-zone-slice.log`), green after its
      one line; the byline red (`50-byline-red.log`), the row's recipe
      red (`90-recipe-red.log`), the titles red (`100-title-red.log`),
      the vocabulary gate red on the predecessor's own spelled-out
      assertion (`15-vocabulary.log`, first run), then "vocab: OK:
      3042 files walked"; the journey red three times on a re-used
      scratch (no goto; the order assumption; the held pair; the
      re-proposal on reload), green on the final binary
      (`21-journey-pluginRules.log`). THE MUTANTS (the predecessor's,
      each red on its oracle, each planting restored byte-identical to
      the gold copies, `cmp`): A, a Delete verb on a plugin-origin row
      (the task's named mutant: `mutant-A.log`); B, the switch not
      disabled for a reader who cannot flip it (`mutant-B.log`); C, a
      success toast on the flip (`mutant-C.log`); D, Edit, the toggle
      and the backfill on a proposal row (`mutant-D.log`); E, the
      result line reading the count at the last read (`mutant-E.log`).
      THE GATES, SEQUENCED UNDER THE OWNER'S CPU RULE (2026-12-03):
      vue-tsc EXIT 0 (`10-vue-tsc.log`, `80-vue-tsc-final.log`, and in
      `130-web-build.log`); eslint 523 warnings, 0 errors, the base's
      own count, none in the zone's files (`152-eslint-final.log`);
      the law spec 94 passed | 2 skipped, 0 pending licences
      (`102-law-spec-after-title.log`); the zone slice (the Defects
      family and the opt-in spec, 34 files) 557 passed | 1 expected
      fail on `12117842` (`30-zone-slice.log`; on the final tree the
      same files ride the full check below); the journey through the
      real API
      against the recipe's scratch server, one worker
      (`21-journey-pluginRules.log`); THE FULL `just check web` ONCE
      (`141-check-web.log`, 539 s): token-lint OK, the vocabulary gate
      OK, the quarantine gate OK, vue-tsc OK, vitest 2 failed | 3947
      passed | 132 expected fail | 2 skipped over 283 files, no load
      flake; its lint leg was skipped by the red, so eslint ran alone
      (above). THE TWO REDS ARE THE BASE'S OWN, neither reading a zone
      W file: `mobileReportCompact` (a `RegistryRow.vue` media rule)
      and `reportBackNavigation` (jsdom's "navigation to another
      Document"); the A/B on the pristine base `ad55f89a` reads the
      same two lines, 2 failed | 45 passed (`150-ab-base-two-reds.log`).
      THE SHARED FILE: `web/tests/defectsFloorsFx.spec.ts` carries lane
      D's M6 quarantine lift (`e44d7b5b` on the branch) and this zone's
      one ledger line in disjoint hunks (the trial merge reads no
      conflict marker: `160-merge-tree.txt`). NOT EDITED, BY RULING:
      `CustomRuleControls.vue` (it is the 2x2 block and holds no
      activity label; no audit feed exists in the SPA, so the six
      labels are a vocabulary in `customPatterns.ts`, as this task
      words it) and `web/src/api/types.ts` (the wire types live beside
      `CustomPattern`; `MeProfile` is consumed as is); `collab.ts`
      (outside the zone: the switch's client predicate lives in the
      model and mirrors its `canTriageDefects`). RULINGS THE SPEC LEFT
      TO THE ZONE (for the reviews): (a) accepted and revoked plugin
      rows stay in the MAIN list, the group holds the proposed and the
      auto-merged only, and a revoked row offers no verb (a PATCH would
      409, a DELETE would hand the content back as a fresh proposal at
      the plugin's next spawn, R-R8, the reason no plugin-origin row
      offers Delete); (b) the switch rides the archetype's control at
      its size (36x20 at every width): a 390 tap target for the UI
      review to rule on; (c) the client predicate grants the flip to
      the admin's and the org owner's wildcards and to the
      anonymous-admin, the server final on every click; (d) the count
      before the flip is the opt-in read's at the last read, read
      beside the patterns list in one `Promise.all`; a failed opt-in
      read leaves the rules whole and the switches in an error state
      with a retry; (e) the proposal row reads `[id, title]` then
      `[meta, actions]`: the pair alone on the first line (the
      evidence showed "msg ^tim..." beside two verbs at every width in
      the section's 350px pane), the provenance giving way in the order
      fact, author, badge, each ellipsizing on its own, the whole text
      on the title; (f) the byline: "1 pattern · they match before
      generated signatures · 3 plugin proposals", and only proposals
      read "3 plugin proposals · none matches until accepted"; (g) the
      journey's fixture: a new plugin per run registered by appending
      to the scratch config (the recipe's hot reload spawns it), its
      own leftovers swept through the product's verbs, never the
      seed's data, AFTER the landing (the reload re-books every running
      rules plugin). FOR THE CODE REVIEW, A PRODUCTION COROLLARY OF
      (g): the API keeps DELETE on an accepted plugin row, and a
      running plugin re-proposes the deleted content at its next spawn
      as a fresh `proposed` row; the UI never offers that verb on a
      plugin-origin row. NOT RUN: the whole `just journey` suite (this
      journey alone) and the Go gates (not this zone's).
- [x] 7. THE CODE REVIEW (opus, `review-high`, fresh context, against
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
      and void probe (FIX 2, FIX 5), the suggestions' RELEASE in OFF,
      revoke and supersede (FIX 3; REVIEW ROUND 2, item 1: the sticky
      dismiss is the mutant), the adoption in `repointCustomsTx` alone
      and `overrides.go` untouched (FIX 4; REVIEW ROUND 2, item 2), the
      summary row written only on a change (REVIEW ROUND 2, item 3), the
      accept's CHECK note (A8), the one supersede law (FIX 6),
      the test double's default answer with the three foreign packages
      green unedited (FIX 7), the seams `ValidPluginID`, `fakePluginHost`,
      the `pID` token and the literal's order (FIX 9). Fix-first
      verdicts get a fix round, then a short re-read. ORACLE: the review
      record and, if fixes, the re-read's note.
      FIX ROUND 1 (2026-12-03, zone T, the record
      `_work/briefs/code-review-plugin-supplied-rules.round1.md`, opus
      review-high: FIX-FIRST on items 1, 2 and 3; 4, 5 and 7 riding;
      6 the master's ruling; V1 to V8 verbatim-trivial, applied here in
      one commit). WHERE EACH LANDED: (1) the adoption honours the
      body's `active` — `acceptPluginRuleTx` resolves it and the
      compare-and-set writes it (`AcceptPluginRuleShaped`); a
      `{"active": false}` PATCH on an `auto_merged` row leaves it
      inactive, its confirm-gate suggestions released, nothing
      attaching; pinned by `TestPluginRuleEditAdoptsHonoursActive`.
      (2) ONE final-shape law — `resolveCustomPatternShape`
      (`custom_patterns.go`), called by the create and the accept: the
      defaults, the 2x2, the dedup on the FINAL pair ALWAYS, the
      preview; the compare-and-set carries the whole final shape in one
      statement (`AcceptPluginRuleShaped`, zone D's statement; the
      re-point keeps the bare `AcceptPluginRule`); a `proposed` row
      gets no `rehashPatternBornTx`; pinned by
      `TestPluginRuleAcceptRunsTheFinalShapeLaw` (the held pair's 409,
      the edited pair's rescue, the foreign defect untouched). (3) the
      booking's FIRST statement locks the opt-in row
      (`LockPluginRuleOptin`, zone D's statement, a portable no-op
      UPDATE): on Postgres the flip's upsert waits for a booking in
      flight; pinned on Postgres by
      `TestPluginRuleOffWaitsForABookingOnPostgres` (the booking waits
      for the held row lock, the OFF queues behind it, the merged row
      is revoked). (4) the revoke's refusal answers the CODE
      `pattern-not-plugin-authored` (zone S's single assertion in
      `TestPluginRulesVerbsAnswerTheCodes` reads `errCode`; the triage
      pin `TestPluginRuleRevokeRefusesAnAuthoredRowByCode`). (5) the
      per-plugin isolation leg in `TestPluginRuleOptInOffRevokesEveryMergedRule`
      (plugin B books under plugin A's ON alone: B stays `proposed`;
      red under the T9 mutant). (6) RULED by the master: the proposal's
      `name` is accepted as metadata only if stored and shown, else
      REFUSED at the edge with the other unknown fields — `name` and
      `description` join the refused-by-presence list (`host.go`), the
      wire is `{"key", "messageRe", "traceRe"}`, `RuleProposal` loses
      both fields, the double and the tests follow, the protocol
      artifacts regenerated; R-R1's sentence, task 3's clause, the
      guide and `mintPatternBornTx`'s doc promise amended per the
      record's recommendation (the description refused by the same
      principle: the ruling names `name`; the record's item 6 logic
      applies to it verbatim — RECORDED FOR THE MASTER). (7a) the
      `pattern.opt_in` row audits the switch as it was, read in the
      flip's transaction (`TestPluginRuleOptInAuditReadsTheSwitchBeforeTheFlip`);
      (7b) a superseded sibling's `pattern.revoke` actor is the row's
      `revokedBy` (`TestPluginRuleSupersededOnAccept`'s actor leg).
      THE MUTANTS, red on their oracle and restored byte-identical
      (sha256): item 1 the body's `active` ignored; item 2a the dedup
      conditioned on a moved pair; item 2b the rehash restored for a
      `proposed` row; item 3 the lock dropped from the booking; item 5
      the T9 switch read. The report:
      `_work/briefs/impl-r9b-fix1.report.md`; the logs under
      `$HOME/.tmp-ci/r9b-fix1-logs/`.
      FIX ROUND 2 (2026-12-03, zone T, A7 — the same implementer; the
      record `_work/briefs/code-review-plugin-supplied-rules.round2.md`,
      a FALLBACK verdict (FIX-FIRST on 1, 2, 3; opus re-confirms): the
      reviewer's tested diff applied byte-identical (`$HOME/.tmp-ci/
      rv-r9b2-logs/fold/applied.diff`, shas `10e97879…` and `d9d3da97…`)
      plus V9. (1) A NEW LOGIC DEFECT in round 1's own code, named as
      such: the switched-off adoption's release looked its defect up by
      the OLD pair's hash after the rehash had moved it onto the final
      pair — `PATCH {active:false, messageRe}` released nothing; the
      release now takes the mint's own `born.ID` (`acceptPluginRuleTx`,
      block (3)), the probe kept for a final shape with a target; pinned
      by `TestPluginRuleEditAndOffReleasesTheRehashedDefectsSuggestions`
      (red at `:1740` on b91d1f61, green on the fold, red again under the
      old-hash lookup). (2) The Postgres pin was one-order-only: the lock
      below the switch read stayed green; `TestPluginRuleOffFirstTheBookingReadsItOffOnPostgres`
      pins "the booking's FIRST statement" (the OFF queues first, the
      booking reads OFF and merges nothing; red under M3b). (3) The
      inactive ref'd replace's "no gate, no narrowing" had no oracle:
      `TestPluginRuleAdoptAnInactiveRefdReplaceSetsNoGate` (red under
      M1c). The advisory pin D added with the round
      (`TestPluginRuleAcceptWithEditRehashesAnOwnedDefect`, the rehash
      law's other half; red under M2d). V9 `host.go:2696` (the "every
      entry dropped" message no longer names text item 6 removed). The
      round-1 decisions RULED sound by the re-review (description with
      name; the release; the unreachable retarget refusal gone; the
      re-point's bare CAS; zone D's two statements; RULING 6 not
      applied; the web untouched; the direct lint/sqlc). Report:
      `_work/briefs/impl-r9b-fix1.report.md`, FIX ROUND 2; the logs
      under `$HOME/.tmp-ci/r9b-fix2-logs/`.
      FIX ROUND 3 (2026-12-04, zones P and T; the record
      `_work/briefs/code-review-plugin-supplied-rules.round3.md`,
      APPROVED — the change lands). V10 `protocol.go:656-658`, the wire
      comment ruling 6 left stale (an entry carries a stable key and a
      regex pair; a name and a description are refused by presence) —
      its own commit. A-R3-1, the residual corner of round 2's item 1:
      an edit switched off onto a pair whose hash ALREADY owns a
      pattern-born defect (a deleted human rule's survivor) released
      the survivor — the mint's answer on the final pair — and left the
      rule's own open suggestion. The reviewer's tested fold applied
      (`$HOME/.tmp-ci/rv-r9b3-logs/fold/A3.applied.diff`, +14/−19):
      `acceptPluginRuleTx` resolves the released defect BEFORE block
      (2), the rehash, by the old pair's probe. Pinned by
      `TestPluginRuleEditAndOffOntoAnOwnedHashReleasesItsOwnDefect`
      (RED alone on the tree — `:2013`, one open suggestion stays on
      the rule's own defect — GREEN with the fold, the release, rehash
      and final-shape pins green beside it). Report:
      `_work/briefs/impl-r9b-fix1.report.md`, FIX ROUND 3; the logs
      under `$HOME/.tmp-ci/r9b-landing-logs/`.
- [x] 8. THE UI REVIEW (opus, `lane-ui-reviewer`, fresh context; the
      advice's "UI review for the switch"). It reads the screenshots
      beside the tokens and the design laws: the proposals group's
      anatomy against the List archetype, the provenance badge's
      legibility at the 12px floor, the switch's consequence line
      before the flip, the disabled reason, the ids under the display
      law, motion (if any) under reduced motion. Fix-first verdicts get
      a fix round. ORACLE: the review record and its screenshot
      evidence.
      FIX ROUND 4 (2026-12-04, zone W; the record
      `_work/briefs/ui-review-plugin-supplied-rules.round3.md`, opus on
      the landed tree fb8e1391: FIX-FIRST on four P1 and five P2; the
      master's ruling for P1-1 stands in design 9 with its why). WHERE
      EACH LANDED (`CustomPatternsSection.vue`, `CustomPatternEditor.vue`,
      `customPatterns.ts`): (P1-1) the proposals GROUPED BY PLUGIN
      (`groupProposals`): one sub-row per plugin carries the id ONCE,
      whole (a plugin id is not a ULID: no cut) and its count in the
      switch block's words; a row's badge is the KEY alone; its author
      line and its lifecycle fact left the row (the sub-row names the
      author; `proposalTitle` carries the author on the row's title, the
      state chip's title the fact); task 6's zone ruling (e) stands
      amended. (P1-2) line 2 WRAPS and never clips: whole members
      (`flex: none`), the meta line `flex-wrap`; at the 350px pane a
      merged row reads [auto-merged] [key] over Matched N, on one line
      at 820 and 390. (P1-3) the switch is never `disabled` in flight
      (`aria-disabled`, `aria-busy`; the flip refuses the re-entry) and
      a re-read never swaps the body for the loading paragraph after the
      first read (`primed`: over an empty list that swap unmounted the
      switch and its focus with it, found by P1-3's own pin).
      (P1-4) `startAccept` focuses the editor's message field;
      `cancelAccept` (the Cancel verb, and Escape in the ACCEPT editor
      alone) returns to the row's Accept; `focusAfterLeave` lands a
      landed accept, a row that moved on and a confirmed revoke (P2-8)
      on the proposal that followed it, else the accepted rule's Edit,
      else the section's toggle: never the body. (P2-5) the byline
      counts before it explains (ruling (f) stands amended, collapsed).
      (P2-6) "Accept the broad pattern" in accept mode. (P2-7) a
      disabled switch's title is its reason, and `aria-describedby`
      links the consequence and the reason. (P2-9) tombstones follow
      the live rows in the main list. ALSO, BY THE GATE: the dated
      OpenAPI copy re-cut (`docs-site/static/openapi-specs/2026-11-09.json`
      is `api/openapi-v1.json` again: zone S's regeneration at ad14ee5b
      missed it; the owner's alpha ruling of 2026-12-03, the micro
      change's lineage A the precedent), its own commit;
      `listCustomPatterns` reads a non-list answer as no patterns (the
      switches' reader's own law: a blanket `{data: {}}` mock in two
      foreign specs threw in this section's computeds, PRE-EXISTING at
      the tip by A/B on the base `web/src`, its lines 151 and 152); the
      floors ledger's line for this file classifies the sub-row's count
      (content at `--tor-text-min`: [1, 3]). THE ORACLES: 13 new pins
      in `defectsCustomPatterns.spec.ts` and `pluginRuleOptIn.spec.ts`
      (80 passed beside the 67 before), the journey in a real browser
      (`pluginRules.e2e.ts`: the grouping, line 2 whole at 1440, the
      switch focused through a Space-key flip, Accept's three moves, the
      revoke's landing), 15 mutants each red on its oracle and restored
      byte-identical (sha256), and the real-browser mutant of P1-3 (the
      focused element BODY mid-flight and after it). Screenshots at
      1440, 820 and 390, light and dark, under
      `$HOME/.tmp-ci/ui-r9b4/shots/` (the clone's embedded binary on
      :8671 over a fresh copy of the demo's database). The gates'
      result lines, the logs and the screenshot pairs:
      `_work/briefs/impl-r9b-fix1.report.md`, FIX ROUND 4.
      FIX ROUND 5 (2026-12-04, zones C and W): the owner's ruling of
      A-R3-2 (design 10, entry 5): the accept reactivates a voided
      pattern-born defect only when the adopted rule is active in its
      final shape (`internal/triage/plugin_rules.go`, the mint's flag);
      its three pins and the Postgres twin. Beside it the three UI items
      the opus reviews queued (design 10, entry 6): the editor's confirm
      strips return focus to their verb, the human Edit verb keeps focus,
      the byline counts live rows only (`CustomPatternEditor.vue`,
      `CustomPatternsSection.vue`, five pins in
      `defectsCustomPatterns.spec.ts`). The gates and the screenshot pairs:
      `_work/briefs/impl-r9b-fix1.report.md`, FIX ROUND 5.
- [x] 9. THE MASTER LANDS (zone: strict pathspec, the files of tasks 1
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

## FIX ROUND 4 LANDED (the master's note, 2026-12-04 08:05 by the box clock)

- Task 7, the code: opus round 3 APPROVED on the landing tree
  (`_work/briefs/code-review-plugin-supplied-rules.round3.md`: eleven
  mutants red on their pins; V10 and A-R3-1 folded by fix round 3);
  fix round 4's code re-checked by sonnet round 5, APPROVED, no folds
  (`code-review-plugin-supplied-rules.round5.md`).
- Task 8, the UI: opus round 3 on the landed tree FIX-FIRST (four P1,
  five P2: `ui-review-plugin-supplied-rules.round3.md`); fix round 4
  (the nine items, the master's grouping ruling in design 10, 13 pins,
  15 mutants); opus round 5 APPROVED on its own 70 shots in six
  contexts, two mutants red and restored (`ui-review-plugin-supplied-rules.round5.md`).
- Landed: `beb3fa88` (the dated OpenAPI copy re-cut; the versions
  check reads in lockstep) and `5f4dccac` (fix round 4); the demo
  rebuilt. OWED: fix round 5 (A-R3-2's ruling by the owner: reactivate
  only when the adopted rule is active in its final shape; plus three
  of the page's own defects opus found on the way: focus lost in the
  editor's confirm steps, the byline counting revoked rules, the human
  Edit verb losing focus), then the committed-tree battery, then the
  archive.

## THE MASTER'S LANDING NOTE (2026-12-05)

Task 9 DONE: landed at fb8e1391 (the merge of the landing tree: zones
P, D, T, S, A and W; fix rounds 1 to 3; the micro lineage B and its
citations), fix round 4 at beb3fa88 and 5f4dccac (the dated OpenAPI
copy; the nine UI items by opus's round 3; both tiers approved), fix
round 5 at b60d234c to 9c41165a with the folds 52a6bcdb (the owner's
ruling on a switched-off adoption; three page defects; opus UI round 6
and sonnet round 6 approved). The committed-tree check on 2026-12-05:
the quiet web leg with its two allowed reds, `just lint` `0 issues.`,
the builds and docs; the server battery's cut at its alarm is a ledger
item (fix-server-battery-bound: the bcrypt cost; R1 and R2 landed).
ROUTED: A-R3-3 (every writer of a plugin's rows takes the plugin's
opt-in row lock first), A-R3-4, A-R3-5, A-R3-6, the micro's UI items.
Archived.
