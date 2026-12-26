# simplify-ui-words tasks

The words are in `design.md`, section 2, and are copied exactly. Each cell is
written FIRST and reds on the base; then the words. Each cell asserts the new
text and the absence of the old. Focused cells through the devtool; `dev lint`
once per lot, at its end. Never commit. Test mechanics are the implementer's.

## 1. Lot 1: Storage, sign in, keyboard help, cards

- [x] 1.1 `storageView.spec.ts`: the figures, notes, tooltips, rungs (the access
      grace at 14 and at 0), the cleanup line ahead, past and without a
      fixed time, the quota's three
      states, the note, the heads, the phone rows. Mutants: the method back in a
      note; the note's "do not add up" dropped; a rung without its number.
      Evidence: red `lot1-red-at-base.log`, green `focused-specs2.log`; mutants `mutants/1.1-*.log`.
- [x] 1.2 `StorageView.vue`: the words and the tooltips; its header comment.
      Evidence: `focused-specs2.log`; the narrow-pane rule pinned by `journey/storage-width.e2e.ts`: `journey-layout-green.log`, `mutants/journey-layout-mutant.log`.
- [x] 1.3 `auth.spec.ts`: a 401 shows the pair, whatever its message; a 429 with guidance shows the
      server's words; the removed sentence is gone; the named session is still
      posted. Mutants: the pair shown for every failure; the pair chosen by the
      message "login failed" instead of the status.
      Evidence: red `lot1-red-at-base.log`, green `focused-specs2.log`; mutants `mutants/1.3-*.log`.
- [x] 1.4 `LoginView.vue`.
      Evidence: `focused-specs2.log`.
- [x] 1.5 `nav/keys.spec.ts`: the sheet has no Ctrl+k entry and no "reserved";
      the binding is registered and does not run. Mutant: the filter dropped.
      Evidence: red `lot1-red-at-base.log`, green `focused-specs2.log`; mutant `mutants/1.5-help-filter-dropped.log`.
- [x] 1.6 `keys.ts`: `keyHelp` leaves reserved bindings out; the dead label
      suffix and the comments that promise the entry go.
      Evidence: `focused-specs2.log`.
- [x] 1.7 `uploadingState.spec.ts`: a card finished "explicit" shows no reason, a
      card finished by a timeout does. Mutant: every reason hidden.
      Evidence: red `mutants/1.7-card-at-base.log`, green `focused-specs2.log`; mutant `mutants/1.7-every-reason-hidden.log`.
- [x] 1.8 `TestRunCard.vue`.
      Evidence: `focused-specs2.log`.
- [x] 1.9 The evidence: Storage and Sign in full, the help sheet and the cards
      cheap.
      Evidence: `_work/shots/simplify-ui-words/{before,after}.json`.

## 2. Lot 2: Settings and Milestones

- [x] 2.1 `inheritableSetting.spec.ts`: the key is the name's `title` and no
      visible text. `settingsShell.spec.ts`: the description, the one
      text without a project, in General, Detectors, Detection policy and
      Milestones. `settingsProjectPlane.spec.ts`: the Reports
      and Metrics lines, the column field by its new words. Mutant: the key
      printed again.
      Evidence: red `lot2-red-at-base.log`, green `focused-specs2.log`; mutant `mutants/2.1-key-printed-again.log`.
- [x] 2.2 `InheritableSetting.vue` (and its dead style), `SettingsView.vue` (and its three
      unreachable "No projects yet" branches),
      `ReportDefaultsForm.vue`, `MetricsSettingsForm.vue` (and its header
      comment, which repeats the false claim).
      Evidence: `focused-specs2.log`; the Use menu pinned by `journey/metrics-use-menu.e2e.ts`: `journey-layout-green.log`, `mutants/journey-layout-mutant.log`.
- [x] 2.3 `milestones.spec.ts`: the form's sentence with its property as code,
      the empty state, "no case data" once in a row without data and the
      spoken "none" in Readiness. Mutant: the words back in both cells.
      Evidence: red `lot2-red-at-base.log`, green `focused-specs2.log`; mutant `mutants/2.3-words-back-in-cells.log`.
- [x] 2.4 `MilestonesView.vue`, `MilestonesTable.vue`.
      Evidence: `focused-specs2.log`.
- [x] 2.5 The evidence: Settings full (General, and one inheritable row on
      Defects), Milestones cheap.
      Evidence: `_work/shots/simplify-ui-words/{before,after}.json`.

## 3. Lot 3: Keep forever and the test case (after improve-run-view)

- [x] 3.1 `testRunReportPin.spec.ts`, `runsPinnedBadge.spec.ts`, `pin.e2e.ts`: the
      two toasts, the dialog, the tooltip in both places, one text. Mutants: the
      dialog without the deletion; the quota half dropped from the tooltip.
      Evidence: red `lot3/unit-red-at-base.log`, `lot3/journey-red-at-base.log`; green `lot3/unit-green.log`, `lot3/journey-tip.log`; mutants `lot3/mutants/m1-*.log`, `m2a-*.log`, `m2b-*.log`.
- [x] 3.2 `TestRunReportView.vue`, `RunTriage.vue`.
      Evidence: `lot3/unit-green.log`, `lot3/journey-tip.log`.
- [x] 3.3 `caseCollab.spec.ts`: "User id" as placeholder and name, the toast,
      "Comment", "Posting…", "Attach (0/5)"; the message in
      `mobileDefectsComments.e2e.ts` that quotes the old word.
      Evidence: red `lot3/unit-red-at-base.log`, green `lot3/unit-green.log`, `lot3/journey-tip.log`.
- [x] 3.4 `CaseMembersPanel.vue`, `CaseCommentsPanel.vue`,
      `TorMarkdownEditor.vue`.
      Evidence: `lot3/unit-green.log`, `lot3/journey-near.log`.
- [x] 3.5 The evidence: all cheap, the toast and the dialog shot inside their
      moment.
      Evidence: `_work/shots/simplify-ui-words/lot3/{before,after}.json` (recipe beside them; `lot3/capture-before.log`, `lot3/capture-after.log`).

## 4. Each lot's gates

- [x] 4.1 `bash scripts/token-lint.sh`, the law specs (`glyphLaw`,
      `designSystemLaw`, `reportTypeFloor`), `scripts/check-vocabulary.sh`,
      typecheck, `dev lint` once.
      Evidence: lots 1 and 2: `token-lint.log`, `focused-specs2.log`, `vocabulary.log`, `typecheck2.log`, `dev-lint.log`, `land-check.log`.
      Lot 3: `lot3/token-lint.log`, `lot3/specs-and-laws.log`, `lot3/vocabulary.log`, `lot3/typecheck.log`, `lot3/dev-lint.log`.
- [x] 4.2 Read `web/tests/journey/` for the lot's old words; none is left.
      Evidence: lots 1 and 2: one journey leaned on the old description, `popover-engine.e2e.ts`: `journey-tip.log`, `journey-popover-tip.log`, `journey-touched.log`.
      Lot 3: `pin.e2e.ts` re-pinned, the message in `mobileDefectsComments.e2e.ts`: `lot3/journey-tip.log`.
- [x] 4.3 At the last landing: the docs' `settings-general` picture retaken.
      `docs-screenshots` runs on the push and opens its pictures on `docs/screenshots-refresh` as a pull request: the `settings-general` picture arrives when that pull request lands: not a lane's build (the owner's word of Dec 25).
      Evidence: the workflow's run on the landing commit, and its pull request.
