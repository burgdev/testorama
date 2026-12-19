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

- [ ] 1.1 `web/src/composables/useErrorCopy.ts`: `useErrorCopy(what)` —
  the holder for the thrown value (null = nothing failed), the derived
  copy (`loadFailureCopy(holder, what)`, null while nothing failed), a
  way to record and a way to clear; two calls share nothing; the header
  comment names the landed store's getter as the precedent and the law
  (the thrown value is kept, never a flattened message).
- [ ] 1.2 P1 in a new `web/tests/useErrorCopy.spec.ts` (the four kinds
  under the `what`, the clear, the independence of two instances).

## 2. The twelve states (design §3)

- [ ] 2.1 The two hosts that keep the throw today — `TestRunsView.vue`,
  `MetricHistoryPanel.vue` — move their `error` ref onto the composable
  (`Test runs unavailable`, `Metrics unavailable`); their templates pass
  `message`, `guidance` and `correlation-id` from the copy.
  `TestRunsView`'s stale note keeps the server's message for `reason`
  (R5: `errorText(failure).message`).
- [ ] 2.2 The three flattened hosts — `CasesView.vue` (`Test cases
  unavailable`; its stale note as R5), `DefectsView.vue` (`Defects
  unavailable`; the filter-parse 400 stays inline, untouched),
  `DetectorsSection.vue` (`Detectors unavailable`) — stop flattening.
- [ ] 2.3 The two string hosts — `MilestonesView.vue` (`Milestones
  unavailable`: the 404 claim and the developer note leave, R1 and R2),
  `UnassignedRunsLane.vue` (`Unassigned runs unavailable`: the template's
  prefix and the developer note leave, R1). NOT in this zone (the
  master's ruling on round 1: queued as one micro-change): the claim's
  three other homes, `MilestoneCombobox.vue`, `ReDerivePanel.vue` and
  `PropertyTypeRegistry.vue`.
- [ ] 2.4 The three raw-message hosts — `CustomPatternsSection.vue`
  (`Custom patterns unavailable` for the list, `Plugin switches
  unavailable` for the opt-in read, its `.catch` keeping the thrown value
  and still answering `[]`), `ResultDefectLinks.vue` (`Defect links
  unavailable`), `DetectionPolicyForm.vue` (`Detection policy
  unavailable`) — keep the thrown value; the three inverted literals
  leave (R4).
- [ ] 2.5 `StorageView.vue` (`Storage analytics unavailable`): the auth
  kind keeps the admin-plane pair verbatim (R3, the kind tested first);
  every other kind follows the table; the local "retry is safe" fallback
  leaves.
- [ ] 2.6 P2 in the ten standing spec files (table-driven per host: the
  500, the network failure, the 401, the 404; the opt-in leg over a
  plugin-origin row); P3 in `refreshStates.spec.ts`; P5 (`milestones.spec.ts`,
  the "not mounted" pin), P6 (`storageView.spec.ts`), P7
  (`detectionPolicyForm.spec.ts`, against the SERVER's unwired answer,
  `detection_policy_unavailable` and its guidance — never the stub's own
  fixture, which may name its 503 as it pleases) re-pinned as the proposal
  states.
- [ ] 2.7 P4: the grep over the ZONE's files (the eleven hosts and
  `LoginView.vue`) logged (`gate-retired-grep.log`): zero hits for the
  two notes, the mounting claim, "retry is safe" and the three FULL
  sentences (the proposal's list), and "Ask an admin to create one" under
  `web/src`; `API key is valid` under `web/src` in `lib/errorText.ts`
  alone. The claim's three other homes are outside the grep (queued).

## 3. The login sentence (design §4)

- [ ] 3.1 `web/src/views/LoginView.vue`: `SSO_REASONS['no-account']` =
  "No Testorama account is available for your single sign-on identity.
  Ask an admin." — the one string; nothing else in the map moves.
- [ ] 3.2 P10 and P11 in `web/tests/auth.spec.ts`: the `no-account` test
  re-pinned (the new sentence; no "Ask an admin to create one"); a leg
  each for `state`, `exchange`, `email-unverified`, `idp` and the
  unknown-slug fallback; a leg over the map's keys (exactly the five).

## 4. The chapter

- [ ] 4.1 `web/styleguide/TorErrorState.md`: the contract paragraph
  reads that EVERY host derives the copy by kind through
  `useErrorCopy` (the thrown value kept, the `what` named once); the
  sentence "The projects list is the surface that derives it; the other
  hosts owe the kind in their own change." leaves. The styleguide section
  is untouched (the id state is shown already).

## 5. The journey cell (design §7)

- [ ] 5.1 `web/tests/journey/error-copy-by-kind.e2e.ts` extended to the
  eight families (the landed two routes, the projects list, stay as they
  are): each family's request staged to the 500 with the sentence and
  the id `4895250ed57b`, the state read under the family's `what` by the
  landed `readTheState` law, the legs of a family inside its viewport
  cell, each leg retiring its staged entries after the read; thirty-two
  tests, forty-eight state reads (the shots to `test.info().outputPath(...)`
  are the pin's by-product, never the review's evidence: task 7.1).
- [ ] 5.2 The journey grep for the OLD grammar over `web/tests/journey/`
  before the handoff: no cell names the retired literals (the two notes,
  the 404 claim, the three inverted guidances, "retry is safe",
  "Ask an admin to create one"); any that does is re-pinned.

## 6. The mutants, each alone and each red line recorded (tasks 6 of the landed change's shape)

- [ ] 6.1 M1 (the kind test inverted), M2 (the hint restored on 5xx), M3
  (a host flattening again, one raw-message host and one flattened host
  in turn), M4 (a module-level holder), M5 (the stale note fed
  `copy.message`), M6 (the storage view through the table on 401/403),
  M7 (each retired literal back, in turn), M8 (the login sentence's old
  text), M9 (`email-unverified` reading the `no-account` sentence) —
  applied, read red, reverted before the handoff; never left in the tree.

## 7. The evidence pairs (A18; design §7)

- [ ] 7.1 THE PAIR IS ONE RECIPE, THE CAPTURE SCRIPT's ON BOTH BUILDS
  (design §7): the before build of `main` `9c0f69d3` by the web build's
  own steps with the install left out, under the compile slot; its
  server in the background, pid recorded; the capture script (the landed
  `capture-evidence.cjs` recipe, assertion-free) over the forty-eight
  cells and the login door's four on BOTH builds — the review's before
  and after; the journey's own shots are the pin's by-product.
  `evidence-manifest.md` under the logs dir listing every pair with its
  axe read of the alert, the id line's computed sizes and the copy as
  rendered before and after.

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
- [ ] 9.6 At the implementation pass: the focused cells —
  `useErrorCopy.spec.ts`, the ten standing spec files, `auth.spec.ts`,
  `errorText.spec.ts`, `torErrorState.spec.ts` (unedited, green),
  `designSystemLaw.spec.ts`, `glyphLaw.spec.ts` by hand with
  `--maxWorkers=2`; `bash scripts/token-lint.sh`; the journey cell by
  hand with one worker; the evidence pairs and the manifest under the
  logs dir; `dev lint` ONCE at the end.
