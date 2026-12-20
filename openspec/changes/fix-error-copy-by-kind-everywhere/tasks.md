# Tasks: fix-error-copy-by-kind-everywhere

THE LAWS: a private clone on a lane branch from `main` (this spec was
written at `9c0f69d3`); the worktree READ-ONLY (`git --no-optional-locks`);
logs under `~/.tmp-ci/error-copy-logs/`; `TMPDIR=~/.tmp-ci`; vitest by hand
with `pnpm exec vitest run <file> --maxWorkers=2` in `web/` (never an
install through the symlinked `web/node_modules`); the journey by the
recipe or by hand with one worker on private ports, never 8670, 8694 or
8891; `dev lint` ONCE, at the very end; every server started in the
background, its pid recorded, stopped at the end (the exe-checked stop).
A4: the specs state what a test pins and which mutants red; the mechanics
are the implementer's. The design is `design.md` (seven sections). The
user's item 7 is in the proposal, verbatim.

## 1. The shape (design §2)

- [x] 1.1 `web/src/composables/useErrorCopy.ts`: `useErrorCopy(what)` —
  the holder for the thrown value (null = nothing failed), the derived
  copy (`loadFailureCopy(holder, what)`, null while nothing failed), a
  way to record and a way to clear; two calls share nothing; the header
  comment names the landed store's getter as the precedent and the law
  (the thrown value is kept, never a flattened message).
  EVIDENCE: `web/src/composables/useErrorCopy.ts` (the holder, the derived copy, `fail`, `clear`; two calls share nothing). vue-tsc green (`vue-tsc.final.log`), eslint rc 0 (`eslint-final.log`).
- [x] 1.2 P1 in a new `web/tests/useErrorCopy.spec.ts` (the four kinds
  under the `what`, the clear, the independence of two instances).

  EVIDENCE: `web/tests/useErrorCopy.spec.ts`: 6 passed (`vitest-pins.final.log`; first green `vitest-useErrorCopy.run1.log`).
## 2. The twelve states (design §3)

- [x] 2.1 The two hosts that keep the throw today — `TestRunsView.vue`,
  `MetricHistoryPanel.vue` — move their `error` ref onto the composable
  (`Test runs unavailable`, `Metrics unavailable`); their templates pass
  `message`, `guidance` and `correlation-id` from the copy.
  `TestRunsView`'s stale note keeps the server's message for `reason`
  (R5: `errorText(failure).message`).
  EVIDENCE: `TestRunsView.vue` (`Test runs unavailable`; `staleReason` = `errorText(failure).message` for the note), `MetricHistoryPanel.vue` (`Metrics unavailable`). P2 ×8 green in `refreshStates.spec.ts` and `metricsPanel.spec.ts` (`vitest-pins.final.log`: 14 files, 385 passed).
- [x] 2.2 The three flattened hosts — `CasesView.vue` (`Test cases
  unavailable`; its stale note as R5), `DefectsView.vue` (`Defects
  unavailable`; the filter-parse 400 stays inline, untouched),
  `DetectorsSection.vue` (`Detectors unavailable`) — stop flattening.
  EVIDENCE: `CasesView.vue`, `DefectsView.vue` (the filter 400 inline, untouched), `DetectorsSection.vue`. P2 green: `refreshStates.spec.ts` 29 passed (`vitest-refreshStates.run2.log`), `defectsListUx.spec.ts` 15 (`vitest-defectsListUx.run1.log`), `jsDetectorsSection.spec.ts` 23 (`vitest-jsDetectorsSection.run1.log`).
- [x] 2.3 The two string hosts — `MilestonesView.vue` (`Milestones
  unavailable`: the 404 claim and the developer note leave, R1 and R2),
  `UnassignedRunsLane.vue` (`Unassigned runs unavailable`: the template's
  prefix and the developer note leave, R1). NOT in this zone (the
  master's ruling on round 1: queued as one micro-change): the claim's
  three other homes, `MilestoneCombobox.vue`, `ReDerivePanel.vue` and
  `PropertyTypeRegistry.vue`.
  EVIDENCE: `MilestonesView.vue`, `UnassignedRunsLane.vue`: the notes and the claim gone (P4's grep over the zone: 0 hits, `gate-retired-grep.log`; the source leg in `milestones.spec.ts`). `milestones.spec.ts` 59 passed (`vitest-milestones.run1.log`).
- [x] 2.4 The three raw-message hosts — `CustomPatternsSection.vue`
  (`Custom patterns unavailable` for the list, `Plugin switches
  unavailable` for the opt-in read, its `.catch` keeping the thrown value
  and still answering `[]`), `ResultDefectLinks.vue` (`Defect links
  unavailable`), `DetectionPolicyForm.vue` (`Detection policy
  unavailable`) — keep the thrown value; the three inverted literals
  leave (R4).
  EVIDENCE: `CustomPatternsSection.vue` (two instances: the list, the switches; the `.catch` keeps the throw and answers `[]`), `ResultDefectLinks.vue`, `DetectionPolicyForm.vue` (its `<template v-else>` became `v-else-if="read"`: the rung above is `!read && loadCopy`, and the bare else no longer narrowed `read` — vue-tsc's one red, `vue-tsc.run1.log`). P2 green: `defectsCustomPatterns.spec.ts` 95 (`vitest-defectsCustomPatterns.run2.log`), `pluginRuleOptIn.spec.ts` 24 (`vitest-pluginRuleOptIn.run1.log`), `resultDefectLinksHost.spec.ts` 5 (`vitest-resultDefectLinksHost.run1.log`), `detectionPolicyForm.spec.ts` 38 (`vitest-detectionPolicyForm.run1.log`).
- [x] 2.5 `StorageView.vue` (`Storage analytics unavailable`): the auth
  kind keeps the admin-plane pair verbatim (R3, the kind tested first);
  every other kind follows the table; the local "retry is safe" fallback
  leaves.
  EVIDENCE: `StorageView.vue`: `adminPlane = computed(() => failureKind(loadFailure) === 'auth')` renders the pair verbatim; every other kind the table. P2 ×3 + P6 ×2 green: `storageView.spec.ts` 16 passed (`vitest-storageView.run1.log`).
- [x] 2.6 P2 in the ten standing spec files (table-driven per host: the
  500, the network failure, the 401, the 404; the opt-in leg over a
  plugin-origin row); P3 in `refreshStates.spec.ts`; P5 (`milestones.spec.ts`,
  the "not mounted" pin), P6 (`storageView.spec.ts`), P7
  (`detectionPolicyForm.spec.ts`, against the SERVER's unwired answer,
  `detection_policy_unavailable` and its guidance — never the stub's own
  fixture, which may name its 503 as it pleases) re-pinned as the proposal
  states.
  EVIDENCE: P2 table-driven in the ten files (the four kinds per state, an `expectByKind` helper inlined per file to stay in the zone); P3 ×2 in `refreshStates.spec.ts`; P5 re-pinned (`milestones.spec.ts`: "Milestones unavailable: no such project \"demo\"" + the server's guidance, no "not mounted"); P6 (`storageView.spec.ts`); P7 (`detectionPolicyForm.spec.ts`: 503 `detection_policy_unavailable`, the server's guidance verbatim). All green in `vitest-pins.final.log` (14 files, 385 passed).
- [x] 2.7 P4: the grep over the ZONE's files (the eleven hosts and
  `LoginView.vue`) logged (`gate-retired-grep.log`): zero hits for the
  two notes, the mounting claim, "retry is safe" and the three FULL
  sentences (the proposal's list), and "Ask an admin to create one" under
  `web/src`; `API key is valid` under `web/src` in `lib/errorText.ts`
  alone. The claim's three other homes are outside the grep (queued).

  EVIDENCE: P4 over the zone's files: 0 hits for the eight literals; `Ask an admin to create one` under `web/src`: 0; `API key is valid` under `web/src` in `lib/errorText.ts` alone (`gate-retired-grep.log`).
## 3. The login sentence (design §4)

- [x] 3.1 `web/src/views/LoginView.vue`: `SSO_REASONS['no-account']` =
  "No Testorama account is available for your single sign-on identity.
  Ask an admin." — the one string; nothing else in the map moves.
  EVIDENCE: `LoginView.vue`: the one string; nothing else in the map moved (`git diff` of the file: one line).
- [x] 3.2 P10 and P11 in `web/tests/auth.spec.ts`: the `no-account` test
  re-pinned (the new sentence; no "Ask an admin to create one"); a leg
  each for `state`, `exchange`, `email-unverified`, `idp` and the
  unknown-slug fallback; a leg over the map's keys (exactly the five).

  EVIDENCE: `auth.spec.ts`: P10's five legs (each sentence whole; `no-account` never the old text; `email-unverified` never the `no-account` sentence), P11's keys leg (the five keys read from the SFC's literal, cross-read against `routes_oidc.go`'s `fail` slugs) — 25 passed (`vitest-auth.run1.log`). M8 and M9 red (`mutants/web-M8.log`, `mutants/web-M9.log`).
## 4. The chapter

- [x] 4.1 `web/styleguide/TorErrorState.md`: the contract paragraph
  reads that EVERY host derives the copy by kind through
  `useErrorCopy` (the thrown value kept, the `what` named once); the
  sentence "The projects list is the surface that derives it; the other
  hosts owe the kind in their own change." leaves. The styleguide section
  is untouched (the id state is shown already).

  EVIDENCE: `web/styleguide/TorErrorState.md`: the contract paragraph (every host, one shape, the standing exception); the deferral sentence gone. The styleguide section untouched.
## 5. The journey cell (design §7)

- [x] 5.1 `web/tests/journey/error-copy-by-kind.e2e.ts` extended to the
  eight families (the landed two routes, the projects list, stay as they
  are): each family's request staged to the 500 with the sentence and
  the id `4895250ed57b`, the state read under the family's `what` by the
  landed `readTheState` law, the legs of a family inside its viewport
  cell, each leg retiring its staged entries after the read; thirty-two
  tests, forty-eight state reads (the shots to `test.info().outputPath(...)`
  are the pin's by-product, never the review's evidence: task 7.1).
  EVIDENCE: `error-copy-by-kind.e2e.ts`: the landed two routes + the eight families (twelve state reads) + the login door's four cells = 44 tests, green in a real browser against the clean build (`journey-p9.final.log`: 44 passed, 1.2m; the first whole run `journey-p9.run4-all.log`: 44 passed). The legs of a family share a viewport cell; each leg retires its staged entries. Two findings on the way (`journey-p9.run1.log`): the report's hash opens the RUN's Defects tab (the links are the TEST detail's own, one click further) and the flat project URLs redirect (the view loads twice: the capture waits past it).
- [x] 5.2 The journey grep for the OLD grammar over `web/tests/journey/`
  before the handoff: no cell names the retired literals (the two notes,
  the 404 claim, the three inverted guidances, "retry is safe",
  "Ask an admin to create one"); any that does is re-pinned.

  EVIDENCE: The journey grep for the OLD grammar (`gate-journey-old-grammar.log`): no cell names a retired literal; `Ask an admin to create one` appears in the new cell's own absence assertion alone (the landed cell's `API key` pattern).
## 6. The mutants, each alone and each red line recorded (tasks 6 of the landed change's shape)

- [x] 6.1 M1 (the kind test inverted), M2 (the hint restored on 5xx), M3
  (a host flattening again, one raw-message host and one flattened host
  in turn), M4 (a module-level holder), M5 (the stale note fed
  `copy.message`), M6 (the storage view through the table on 401/403),
  M7 (each retired literal back, in turn), M8 (the login sentence's old
  text), M9 (`email-unverified` reading the `no-account` sentence) —
  applied, read red, reverted before the handoff; never left in the tree.

  EVIDENCE: Unit (`mutants-web.run.log`, each alone, reverted byte for byte with a sha256 check per file): M1 red on 29 (every 500 and 404 leg), M2 red on 14 (every 500 leg), M3a red ×4 (`TestRunsView`), M3b red ×5 (`DetectionPolicyForm`), M4 red (the independence leg), M5 red (P3), M6 red ×2 (P6), M7a–M7g red (each literal back: P4's grep red and its hint legs), M8 red (P10's `no-account`), M9 red (P10's `email-unverified`) — `mutants/web-*.log`. Real browser: M2 built into the after build → the journey cell 40 failed / 4 passed (`journey-p9.mutant-M2.log`: the hint reads the reachability+API key hint); M1 → 40 failed / 4 passed (`journey-p9.mutant-M1.log`: the title reads the opaque sentence); `errorText.ts` reverted with sha256 equal before/after (`mutants/errorText.ts.M1.before.sha256` = `.after.sha256`, the same for M2); the clean build rebuilt (`build-after-postM2.log`, `build-after-postM1.log`) and the cell green again (`journey-p9.final.log`).
## 7. The evidence pairs (A18; design §7)

- [x] 7.1 THE PAIR IS ONE RECIPE, THE CAPTURE SCRIPT's ON BOTH BUILDS
  (design §7): the before build of `main` `9c0f69d3` by the web build's
  own steps with the install left out, under the compile slot; its
  server in the background, pid recorded; the capture script (the landed
  `capture-evidence.cjs` recipe, assertion-free) over the forty-eight
  cells and the login door's four on BOTH builds — the review's before
  and after; the journey's own shots are the pin's by-product.
  `evidence-manifest.md` under the logs dir listing every pair with its
  axe read of the alert, the id line's computed sizes and the copy as
  rendered before and after.

  EVIDENCE: The pair, ONE recipe: `capture-evidence.cjs` on both builds (before = `main` `9c0f69d3` in `/home/tobias/.tmp-ci/error-copy-before`, after = this clone), 56 cells each (the twelve states, the login door, its `email-unverified` control; 390 and 1440, light and dark): `evidence/before/`, `evidence/after/`, the manifest `evidence/evidence-manifest.md` (`manifest.py`): every pair by file with its sha256, its axe read (0 violations over the 112 reads), the id line's computed sizes, the copy as rendered before → after. Both servers stopped by their pids (`stop-before.log`, `stop-after.log`).
## 8. The landing line

- [ ] 8.1 The landing's title is the changelog line (no tag, imperative,
  pasteable verbatim): **Say "server error" with its correlation id on
  every error state, and word the single sign-on refusal honestly**.

## 9. The gates (this spec's own, evidence under the spec lane's logs)

- [x] 9.1 `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL lost words: 0` (`gate-deltas-build.log`, `gate-deltas-check.log`).
- [x] 9.2 `openspec validate fix-error-copy-by-kind-everywhere --strict`
  (`gate-validate.log`).
- [x] 9.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`) and the
  same grep over the change's own files, untracked until the landing
  (`gate-vocab-own-files.log`).
- [x] 9.4 `./devtool typos` (`gate-typos.log`).
- [x] 9.5 The design at 400 lines or fewer; no line-number citation in
  the change's files.
- [x] 9.6 At the implementation pass: the focused cells —
  `useErrorCopy.spec.ts`, the ten standing spec files, `auth.spec.ts`,
  `errorText.spec.ts`, `torErrorState.spec.ts` (unedited, green),
  `designSystemLaw.spec.ts`, `glyphLaw.spec.ts` by hand with
  `--maxWorkers=2`; `bash scripts/token-lint.sh`; the journey cell by
  hand with one worker; the evidence pairs and the manifest under the
  logs dir; `dev lint` ONCE at the end.
  EVIDENCE: The focused cells green by hand (`--maxWorkers=2`): 14 files, 385 passed (`vitest-pins.final.log`: the composable, the ten standing files, `auth.spec.ts`, `errorText.spec.ts` and `torErrorState.spec.ts` unedited); the law specs by file: `glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts` → 3 files, 128 passed, 1 skipped (`web-law-specs.log`); `bash scripts/token-lint.sh` OK (`token-lint.log`); vue-tsc green (`vue-tsc.final.log`); eslint rc 0 over every touched web file (`eslint-final.log`); the journey cell green (`journey-p9.final.log`); `dev lint` NOT run: no Go file changed (`git status`: web/ and openspec/ alone).
## 10. The fix round (R7 — the master's ruling; `main`'s full unit suite found the regression, PR #55's `ci` run `50532371704`, job `web`: 1 failed of 5,517)

  Logs under `~/.tmp-ci/error-copy-logs/fixround/` (F/ below). The zone widened by the master to ONE arm: `loadFailureCopy`'s `unknown`/`default` arm in `web/src/lib/errorText.ts`, nothing else in that file; `errorText.spec.ts` gains its pin beside the standing cells, unedited. `dev lint` never (no Go file).

- [x] 10.1 The spec says the ruling: design §3's `unknown` row and R7 (§1's row cross-read), §5's P12 with M-A and M-B, §6's widened zone; the design-system delta's scenario "A thrown value with no status"; the proposal's per-kind sentence, its "the helper untouched" bullet and its P12 / M-A / M-B rows; the table's code comment on `errorText.ts`.
  EVIDENCE: `design.md` (292 lines), `proposal.md`, `specs/design-system/spec.md`, `errorText.ts`'s table comment; `build-deltas.py --check --root` rc 0, `TOTAL lost words: 0` (F/`gate-deltas-check.run1.log`, the final tree: F/`cont-deltas-check.final.log`); `openspec validate --strict` valid (F/`cont-validate.final.log`).
- [x] 10.2 The arm: a thrown value with no status that carries a guidance reads `{ message: "<what>: <message>", guidance }` — the guidance verbatim, never re-cased; one with none reads `{ message }` alone, no invented hint.
  EVIDENCE: `web/src/lib/errorText.ts`, `loadFailureCopy`, the `unknown`/`default` arm (the one widened line of code; the file's sha256 `8ba7569f…` after, `b5b1b4e5…` at the tip).
- [x] 10.3 The pins: the standing pin green (`defectsWorkflows.spec.ts`, "an outage never reads as an empty registry": F/`vitest-standing-pin.green.log`); P12 table-driven in `errorText.spec.ts` (three carried shapes: the guidance verbatim, no reachability hint; five with none: the message alone, `guidance` undefined, none of the three invented literals) — 8 cells green (F/`vitest-errorText.verbose.log`). The mutants, each alone, red, reverted byte for byte (sha256 `8ba7569f…` equal before and after each): M-A (the arm drops the carried guidance again) → 4 failed / 75 passed: the standing pin and P12's three carried cells (F/`mutants/web-MA.log`); M-B (the arm wears an invented hint when none is carried) → 6 failed / 73 passed: P12's five no-guidance cells and the standing P6 "wears NO hint" cell (F/`mutants/web-MB.log`).
- [x] 10.5 The evidence pair (A18): the lane's earlier recipe (the capture script's cell shape, the web build's own steps under the compile slot, the servers by recorded pid) with this round's own staging — `page.route` stages HTTP answers alone and `api()` stamps each with a status, so the queue feed's parse rejects with the carried error; the state and its control (no guidance) at 390 and 1440, light and dark, BEFORE the tip `38072e2b`'s build and AFTER this round's; the manifest under F/`evidence/`.
  EVIDENCE: F/`evidence/evidence-manifest.md`: 8 cells each side; every BEFORE `carried` cell drops the guidance (4 of 4), every AFTER `carried` cell shows "Check the server is running and reload." verbatim (4 of 4); the control's alert crop byte for byte identical (4 of 4), its 1440 full page different in the sidenav's build-time stamp alone; axe violations over the 16 reads: 0. Both servers stopped by their pids (F/`stop-before.log`, F/`stop-after.log`).
- [x] 10.4 The gates at the end: `vue-tsc -b` green; eslint rc 0 on the touched files; `bash scripts/token-lint.sh` OK; the law specs by file green; the focused set (the lane's fourteen files, `defectsWorkflows.spec.ts`, the floor) green; THE WHOLE WEB UNIT SUITE, ONCE, through the devtool under the compile slot (`scripts/compile-slot.sh ./devtool web test`; the lane and the reviewers had run only the focused 385).
  EVIDENCE: vue-tsc rc 0 (F/`vue-tsc.log`); eslint rc 0 (F/`eslint-touched.log`); token-lint OK (F/`token-lint.log`); the law specs 3 files, 128 passed, 1 skipped (F/`web-law-specs.log`); the focused set 15 files, 433 passed (F/`vitest-focused-set.log`); THE WHOLE SUITE once through the compile slot (F/`cont-web-suite.log`): 330 files, 5,523 passed / 1 failed / 1 skipped of 5,525 — the 1 failed is PRE-EXISTING, not this change's: `storageView.spec.ts` "renders the as-of stamp" (untouched by this round: absent from `git status`), a midnight-window time-bomb — the fixture's `as_of: Date.now() - 5 * 60_000` lands on the previous calendar day while the mount is past 00:00, so `asOfLabel`'s `sameDay` check picks the date form (`as of Dec 19, 11:57 PM`) against the test's time-only regex; red for any run inside the 5 minutes after local midnight, green outside: the same file 16/16 at 18:50 (`vitest-storageView.run1.log`), red at 00:04:28 (F/`cont-flake-storageView.run2.log`), green at 00:05:01 (F/`cont-flake-storageView.run3-window-closed.log`). No `loadFailureCopy` path reaches the stamp; the mutants stand, not re-run. The test's own fix is NOT this round's zone — returned to the master. The end gates on the final tree: `openspec validate --strict` valid (F/`cont-validate.final.log`); the assembler `--check --root` 0 lost words (F/`cont-deltas-check.final.log`); `bash scripts/check-vocabulary.sh` OK (F/`cont-vocab.log`); `./devtool typos` OK, 2 findings at the dictionary's recorded count 2, both pre-existing outside the zone (F/`cont-typos.log`); `design.md` 292 lines, at 400 or fewer.
