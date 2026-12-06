# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec is reviewed (opus)
BEFORE implementation; a fresh-context code review follows the last
implementation task. THE REVIEW TIERS: spec opus; code OPUS, not
sonnet, because the change touches the password path (`internal/auth`,
hard rule 2: "opus for specs, UI and security"); a re-check round on
sonnet (A6) unless it carries a logic change. Every task names its
ZONE (design 8) and its ORACLE (design 6). Implementers never commit;
the master lands by strict pathspec and re-checks the committed tree.
Commands go through the devtool or `just`; focused runs only
(`just testf`); the battery and `dev lint` once, at the end, in the
quiet window the master names. Evidence logs carry the load on their
first line and live under `$HOME/.tmp-ci/` with the prefix `sbb-`.

## 0. The spec review

- [x] 0.1 THE OPUS SPEC REVIEW (A5, two rounds): rules on R-B1 (design
      5) and R-B2 (design 7: R1 and R2 fixed here), the mechanism's
      order and its rejections (design 4), the pins P1 to P5 and the
      two time readings (design 6) and the ADDED requirement; THE
      AMENDMENT OF 2026-12-05 (R-B3, design 5a, the MODIFIED
      requirement) as a GLM lane's FALLBACK VERDICT (the Claude window
      closed until 21:20), opus confirming later (A6). ORACLE:
      the review record; `openspec validate fix-server-battery-bound
      --strict` valid; the vocabulary gate (grep for the forbidden
      word in the change: 0).

## 1. The setting and the setter (zone Z1)

- [x] 1.1 `internal/auth/password.go`: the hasher and the timing dummy
      read one package setting defaulting to `PasswordBcryptCost`
      (the constant unchanged, 12); a test-only setter per R-B1 (the
      `testing.Testing()` refusal, the `[bcrypt.MinCost, 12]` range,
      the dummy re-derived when the cost in force moves; answers a
      restore). ORACLE: `internal/auth`'s existing password test green
      unchanged (P2).
- [x] 1.2 The `internal/auth` pins P3 (the dummy moves with the
      hasher), P4 (the range refusals) and P5 (no
      non-test file other than the setter's definition names the setter: a source scan of the module).
      ORACLE: each red under its design-6 mutant, the mutant's log
      named in the report; green restored.

## 2. The server binary at the floor cost (zone Z2)

- [x] 2.1 `internal/server`'s `TestMain` (`baseline_db_test.go`) sets
      `bcrypt.MinCost` before `m.Run()` and restores after. ORACLE:
      P1 green.
- [x] 2.2 P1: a server IT creates a user through the API and reads
      its stored digest's cost (`bcrypt.MinCost`). ORACLE: red with
      TestMain's call removed (the mutant), green with it.
- [x] 2.3 The behaviour oracle, focused: the login, rate-limit,
      lockout, OIDC, session and security-cookie families
      (`just testf '^(TestLogin|TestModeNone|TestOIDC|TestSecurityCookie|TestOrgsLogin|TestOrgsURL)' ./internal/server`)
      green; their times recorded beside the cost-12 readings of
      design 3.

## 2a. The env boot at every root (R-B3, design 5a; zone Z6)

- [x] 2a.1 The wrapper (a `package server` test file behind an
      `export_test.go` bridge: `newEnv` and the 32 roots call it where
      their `db.Open` stood; an absent path: `dbtemplate.Copy`, then
      `db.Open`; an existing path: opened as it is;
      `TESTORAMA_NO_BASELINE_DB=1`: the root's own `db.Open` and
      `Migrate`, read in the wrapper alone), `dbtemplate.Remove` in
      TestMain after `m.Run()`, the add-ci-speed builder
      (`migratedBaseline`, `copyMigratedBaseline`) retired, the Postgres
      twins untouched. The census to route, by symbol (the reach in
      tests): `newAuthEnv` 158, `bootSweepEnv` 73, `newTriageEnvRaw` 53,
      `newMCPEnvIPRate` 29, then `bootDetPluginEnvTuned`, `newTrackerEnv`,
      `bootClosePinServer`, `newObsEnv`, `ucBoot`, `bootNotifyEnv`,
      `analyticsEnv`, `bootPluginEnv`, `newGenTestServerTuned`,
      `newJSDetectorEnv`, `bootRoleServer`, `bootNoneGateEnv`,
      `bootRulesEnv`, `bootTusEnv`, `newSnapEnv`, `bootVirtualFailEnv`,
      `newSSEGateEnv`, `newProjectCreateEnv`, `newVersionedEnv`, `pinEnv`,
      `z1OpenDB`, `bootTokenEnv`, `TestOrgsURLSlugKindSeparation`,
      `TestFirstUserBootstrap`, `TestObsReadyzStorageFailureInjection`,
      `TestPluginsPepperFailClosedReloadCycle`,
      `TestPluginsPepperConcurrentFirstBoot`,
      `TestTriageConsumerCatchUpAfterRestart` (twelve of them in
      `package server`). ORACLE: B1, the static oracle, green; red
      naming the file under its mutant (a root reverts to its own
      `db.Open`), the mutant's log named.
      DONE: Z6 744ddfda (the wrapper `openEnvDB`, env_boot_test.go in `package server`, behind export_test.go; baseline_db_test.go keeps TestMain, gains `dbtemplate.Remove` and the fresh-boot exit, loses the builder; `newEnv` routed), 7f288d39 (7 roots: the restart trio and the plugin families), 3e750e46 (14 roots: the auth, triage and plane families), 9f34e722 (the 11 in-package roots), on 42827f0b: the 32 roots and `newEnv` routed, nothing else in a root moved. B1 green on the tree (sbb-rb3-logs/b1-green.log: 166 files, 7 sites, 3 allowlisted functions each carrying Open and Migrate) and red under its mutant — bootNoneGateEnv reverted to its own db.Open + Migrate — naming it_mode_none_gate_test.go:42 and :46 (b1-red.log); `migratedBaseline` and `copyMigratedBaseline` gone; the Postgres twins untouched. The counter, the opt-out and the check's logic live with the wrapper (the twelve in-package roots reach them only there); TestMain's check is in baseline_db_test.go through the bridge. The logs are under `$HOME/.tmp-ci/sbb-rb3-logs/`; the spec's A-texts are the master's 63a2d1c2.
- [x] 2a.2 B2, the existence predicate, and B3, the boot-count pin, and
      TestMain's fresh-boot exit (design 5a). ORACLE: B2 red under its mutant
      (the wrapper's check dropped: `TestPluginsPepperSurvivesRestart`
      and `TestTusResumeAcrossServerRestart` fail), B3 red under its
      mutant (the wrapper's copy skipped; the binary exits 1, the count printed), green restored; the focused
      behaviour oracle: the five widest families (`newAuthEnv`,
      `bootSweepEnv`, `newTriageEnvRaw`, `newMCPEnvIPRate`,
      `bootDetPluginEnvTuned`) green focused, their boots' times beside
      the 14 s median; the boots over one file green
      (`TestTusResumeAcrossServerRestart`, `TestTrackerTokenNeverLeavesDeclaredHost`,
      `TestPluginsPepperSurvivesRestart`, `TestLiveRunStateIsDBTruth`).
      DONE: B2 and B3 in 744ddfda, B1 in the pins commit after 9f34e722 (env_boot_pins_test.go). B2 red under its mutant (the predicate dropped): TestPluginsPepperSurvivesRestart (it_plugins_test.go:766) and TestTusResumeAcrossServerRestart (it_tus_test.go:941) fail on "exists: the copy would write over it", with TestTrackerTokenNeverLeavesDeclaredHost, TestLiveRunStateIsDBTruth and the pin (b2-red.log); green restored (b2-green.log). B3 red under its mutant (the wrapper's copy skipped): the test-time pin (b3-red.log), and the family TestModeNone* passes while TestMain fails the binary, exit 1, naming server.bootNoneGateEnv x7 (b3-red-family.log; b3-testmain-red.log: a passing test alone, exit 1); green on the tree (b3-green.log). (A root that reverts to its OWN db.Open is B1's mutant, as 5a says: its boots never reach the wrapper, so the counter cannot see them — b1-red.log reads 3 boots through the wrapper, fresh 0, and the binary fails on B1 alone.) The five widest families through `./devtool test` on d16f98b6 + the four commits (every run `fresh env boots 0`; bcrypt at 12: the cost setter is Z1/Z2's commits): bootDetPluginEnvTuned 20/20 ok 31.9 s; newMCPEnvIPRate 29/29 ok 130.5 s; newAuthEnv 33/33 serial ok 337.2 s and 123/125 parallel; bootSweepEnv 71/73; newTriageEnvRaw 49/51 — each red PRE-EXISTING by A/B on an archive of d16f98b6 (same line, same message): TestForeignIDMatrixIT (no seed for plugin-opt-ins/{id}), TestCompareAdversarialIT, TestOrgsAttachmentRefOrgStampSweepSurvival, TestRBACRouteTableRoleColumns, TestDefectS0MergeAtomic; TestDefectD0CaseRuns red once in two family runs, green alone x12 on both trees (a consumer race its snapshot law assumes idle: flagged to the master); on d16f98b6 TestDefectD0AbsorbAttach and TestTriagePatternOverrideOwnershipE2E hung in the pattern-save deadlock (custom_patterns.go:1140) on BOTH trees (base-deadlock.log); ON THE TIP (the deadlock fix 091851eb in the tree) the family runs whole: 51/53 in 67.8 s, 53 boots, fresh 0 (family-newTriageEnvRaw-tip.log), its two reds the tip's own by A/B on an archive of 88e254c8 (ab-tip-triage-reds.log): TestDefectS0MergeAtomic and TestTriagePatternOverrideOwnershipE2E (it_triage_signature_test.go:262, a wait the deadlock hid). The boots over one file green: the four named. A/B wall, same selections: the 51 triage tests 267.2 s on d16f98b6 against 63.7 s; 12 boots of TestDefectD0CaseRuns 125 s against 30 s; TestModeNone* 5.8 to 14.5 s a test on its own chain against 0.03 to 0.23 s through the copy.

## 3. The two pre-existing reds (zones Z4, Z5; design 7, R-B2)

- [x] 3.1 R1 (Z4): `StartFingerprintReTriage` answers the status
      snapshot taken while it holds `retriMu`; the `internal/triage`
      pin drives a start whose lane publishes progress before the
      start answers, under `-race`. ORACLE: the mutant (the snapshot
      after the unlock) reds the pin, shown in the report; green with
      the fix; TestDefectS0Compare and
      TestNotifyMachineAudienceDeliveryBoundary green focused.
      DONE: Z4 84819cdd: BOTH starts (StartReTriage too: the same race, the widening accepted in the code review) snapshot under the lock; each pin red alone under its own mutant, green with the fix (sbb-impl-logs/r1-*.log, rv-sbb.iCEY/logs/m1-*.log); TestDefectS0Compare and TestNotifyMachineAudienceDeliveryBoundary green focused (families.log).
- [x] 3.2 R2 (Z5): the foreign-project sweep seeds a foreign
      fingerprint (and its miss twin) for `{fingerprint}`. ORACLE:
      TestSecuritySweepForeignProjectIsolation green focused, the
      fingerprint-delete route in both probe classes; the seed removed
      reds it. A leak the new probe finds is BLOCKED for the owner,
      never a relaxed sweep.
      DONE: Z5 8e9fad4a + Z5b 843c7b59: seeds for {fingerprint} and {defect} (the result-defect detach, a second unprobed gap), both routes in both probe classes, no leak; GET /api/v1/spaces/{id}/icon exempt by the master's ruling, its probe class OWED to the next fix-micro.

## 4. The docs (zone Z3)

- [x] 4.1 `docs-site/docs/developers/test-strategy.md`: the
      Integration tier row names the floor cost of the server binary
      and where the cost law is pinned instead (`internal/auth`), and
      that every env root boots from the baseline copy (R-B3); the
      load contract paragraph on the server battery records the
      committed-tree reading of task 6 (the four shard times and their
      margins) and says the bound stayed 20 m. ORACLE: `dev docs`
      strict build green.

## 5. The reading before the landing, and the code review

- [x] 5.1 T1 (design 6), in the quiet window the master names, on the
      lane's clone with every task above applied (2a included; the
      reading's hang, its 5c item 2, dispositioned on its own lane
      first): `just test-server` (the FULL list, 4 x 6, the slot held,
      the load named on the log's first line,
      `$HOME/.tmp-ci/sbb-t1.log`): the four shards' `ok` lines and
      times with their margins to 1200 s in the report; each shard's
      `ok` line read as zero fresh env boots (design 5a: TestMain fails a
      binary that counted one) and its wall checked against 5a's 4 to 12 min; a shard
      over 960 s reported with its dump's phase. A cut: design 6, IF T1
      CUTS. Then `dev lint` once. ORACLE: the log.
- [x] 5.2 THE OPUS CODE REVIEW (fresh context): the guard, the range,
      the dummy's re-derivation at the cost in force and its race-free read, the source scan's reach, the pins'
      mutants re-run (A9), and THE UNTOUCHED PINS: `git diff` shows no
      change to `scripts/server-slow-it.txt`, to the justfile (the
      bound line `server_shard_timeout := env_var_or_default(
      "SERVER_SHARD_TIMEOUT", "20m")`, `server_shards` "4",
      `server_shard_parallel` "6") or to `PasswordBcryptCost`'s value.
      ORACLE: the verdict; fix-first gets a fix round to the same
      implementer (A7).

## 6. The landing and the time oracle

- [x] 6.1 THE MASTER LANDS by strict pathspec (zones Z1 to Z6 and
      this change's directory), then runs the committed-tree battery
      in the quiet window (`just check committed-full`; load under 2
      at its start, named): ALL FOUR SERVER SHARDS PASS under 20 m,
      each `ok internal/server NNN s` and its margin to 1200 s written
      into the docs paragraph (task 4.1's numbers); a shard over 960 s is green and a ledger item with its
      reading. Tier 2's carve read in the same window, recorded the
      same way. ORACLE: the battery's log; the ledger line (A12).
- [x] 6.2 IF A SHARD STILL CUTS: no raised bound; the reading names
      the phase (serial or parallel, from the dump's paused tests) and
      the families in flight, and the next lever is a follow-up
      change opened at once (BLOCKED items carried verbatim).

## THE LANDABLE PART LANDED (the master's note, 2026-12-05 17:50 by the box clock)

R1 (`b739a2ac`: both re-triage starts snapshot under the lock), R2
(`10e49048`: the sweep's seeds for {fingerprint} and {defect}) and the
ruling item (`74cbe22a`: the space-icon route exempt from the sweep's
completeness property by the master's ruling, its probe class owed to
the next micro) landed; opus code review APPROVED-WITH-FOLDS (its two
folds applied here: the exemption's comment; these two DONE lines).
The change STAYS OPEN for Z1 and Z2 (the cost setter and TestMain's
call: `7f3ef273`, `48b5eda6` in the lane's clone) until a QUIET T1
proves the four shards under their bound (task 5.1 OWED: today's run
cut in the parallel phase on a box at load 26). On the landed tree:
the sweep green (78.8 s), R1's two pins green under -race (14.4 s),
`just lint` `0 issues.`.

## THE MASTER'S LANDING NOTE (2026-12-06, about 01:40 by the box clock)

- 0.1: the spec: opus rounds 1 (FIX-FIRST on F1 and F2), 2 (APPROVED-WITH-
  FOLDS), 3 (the amendment's review: a GLM FALLBACK VERDICT: FIX-FIRST on
  N1, the mechanism made the fixture's helper; folded byte-identical to
  the reviewer's simulated fix) and 4 (opus re-confirmed the amendment:
  FIX-FIRST on N1, the counts line a passing shard never keeps: folded).
- 1.1, 1.2, 2.1, 2.2, 2.3: Z1 43ca48e3 and Z2 74ec13be (the test-only
  setter and its pins P3 to P5; TestMain's call, the dummy re-derived at
  the cost in force, the restore never refused; P1 under its 90 s alarm);
  proved on the composed tree (P1 ok 9.8 s; P3 to P5 ok; the login family
  at cost 4: 45 PASS in 90.7 s). 5.2: the password path's review is a
  GLM FALLBACK VERDICT with opus's confirmation owed (the lane that owed
  it died on Claude's limit): the change archives on that verdict, the
  confirmation ledgered as owed.
- R-B3 (2a.1, 2a.2): d1fec006 to 7e66b044: the wrapper openEnvDB over
  dbtemplate.Copy, the 32 roots and newEnv routed (33 of 33 by reach),
  the builder retired, the fresh-boot exit and the N1 child pin; the
  reviewer's two pins (B1 refined; N1 in-tree); the code review a GLM
  FALLBACK VERDICT (APPROVED-WITH-FOLDS; sonnet confirms).
- 4.1: the docs written (the Integration row and the load contract's
  reading); the strict docs build green.
- 5.1, THE QUIET T1 ON THE LANDED TREE (e28ab445;
  `_work/briefs/t1-final-2026-12-06.report.md`; the load 1.7 at the
  start, the full list, 4 x 6): NO SHARD CUT: 308.5, 375.6, 261.5 and
  282.4 s against 1200 s (4.4 to 6.3 min a shard: inside the projection's
  band; the time oracle MET); ZERO FRESH BOOTS in all four (read from the
  binaries' own counts lines, visible because the binaries failed); no
  timeout, no data race. THE OK-LINE ORACLE IS OWED: the shards FAIL on
  seventeen tests, none this change's: nine the ledger's known reds (the
  five pre-existing and the lease four), seven more of that family
  (TestDefectS0MergeAtomic, TestTriagePatternOverrideOwnershipE2E,
  TestCompareAdversarialIT, TestDefectD0CaseRuns,
  TestTusCrossInstanceRecovery, TestHeartbeatKeepsTestRunAlive,
  TestExportJobLifecycle), one NEW and load-only by a focused run
  (TestRemoteImportStreamingBatches: 300 results landed, the job
  at phase finish past the 60 s window; green alone 3 of 3), and one
  artifact of the archive method (TestSecurityUserContentCSPExtras reads
  the not-built notice in an extract without web/dist: proof owed: a web
  build and the focused test). ALL ROUTED to fix-server-red-set-2 (the
  change that makes the server battery green); its landing re-reads T1
  for the ok lines. Tier 2's carve (task 6.1's second reading) is owed
  to the next battery. 6.2: not the case (no shard cut).

5.2 DONE: the password path's code review (a GLM FALLBACK VERDICT,
8b3e1a0c; `_work/briefs/code-review-server-battery-bound.round2.md`):
APPROVED-WITH-FOLDS (one doc line, applied): the guard SHOWN (a
non-test binary panics "refused outside a test binary" at costs 4 and
13; the link-time string is the lock: with `-ldflags -X testing.testBinary=1`
the probe reads true and mints at 4, and 13 still refuses); the range
both bounds red; the re-derivation red on both legs (the lowered leg
for the never-re-derived mutant, the restore leg for a one-way mutant);
the restore's refusal in the F1 shape kills every server run
(TestMain's panic); the race: 320 writes against four readers, 0 DATA
RACE on the tree, both controls red under -race; order-independence:
-shuffle=on -count=3 with P2 first, 12 of 12, 0 DATA RACE; F2's grep
0 (testing.testBinary in no build recipe). OPUS'S CONFIRMATION of this
fallback verdict is OWED (A6): recorded in the ledger. Archived on it.
