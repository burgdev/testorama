# Tasks: fix-micro-2026-12-05 (the UI half)

THE PIPELINE LAW (AGENTS.md rule 2): this spec is reviewed by opus
BEFORE any implementation is reviewed; the code review (sonnet, by
mutation) and the UI review (opus, on the pairs) run in parallel on
one commit (A10). The lane works in its clone, commits AS THE BOT on
the branch copy and never pushes; the master lands by pathspec.
Commands go through the devtool; `GOFLAGS=-p=4 GOMAXPROCS=4`; one
spec file at a time at two workers; `just lint` once at the end; the
full `just check web` last (the allowed reds: `mobileReportCompact`,
`reportBackNavigation`); the vocabulary gate.

## 1. The spec

- [x] 1.1 The four artifacts: proposal, design (under 120 lines), this
      list, the three deltas (design-system: L37 and the masks;
      web-ui-defects: the focus laws; web-ui-reports: the legend).
      ORACLE: `openspec validate fix-micro-2026-12-05`.
      DONE (`51f4ccd6`, the lane, 2026-12-05 14:53): valid; design 88
      lines. Corrected once by the measured recipe of item 5 (the
      twelve baselines, not two: design 5 and the design-system delta).

## 2. The implementation, each item red first

- [x] 2.1 ITEM 1, the ring: the class off the eight verbs; L37 in
      `designLaw/laws.ts` and `designLaw/scan.ts`; the two registry
      pins read L1 to L25 and L37; the fixtures pair for L37 (it
      flags the pairing in any order and on a multi-line attribute,
      passes the ghost, the danger and the verb without the ring); the
      law's line in `DESIGN.md` and `web/STYLEGUIDE.md`. ORACLE: the
      gate RED on the tree with the law and without the eight edits
(the six files named: eight sites), GREEN after; the fixtures
      green.
      DONE (`9e587a80`): RED `spec-red1-law.log` (L37 ratchet mismatch,
      the six files named; 1 failed | 97 passed), GREEN `spec-green1-law.log`
      (142 passed over the gate and the fixtures).
- [x] 2.2 ITEM 2, the create editor: `startCreate` focuses the
      message field, `cancelCreate` returns to New, a landed create
      lands on the created rule's Edit else New
      (`CustomPatternsSection.vue`). ORACLE: `defectsCustomPatterns.spec.ts`
      pins RED first (focus on the body on each path), GREEN after.
      DONE (`9e587a80`): RED `spec-red23-customs.log` (3 failed: Q2,
      the third path, N2; 65 passed), GREEN `spec-green23-customs.log`
      (68 passed). In the browser at 390, 820 and 1440: the before
      reads BODY after Enter on New and after Cancel; the after reads
      the message field and New.
      FIX ROUND 1 (the opus UI review of round 1, U1; with S1, S2, S3,
      S4 and sonnet's indent fold): the two focus returns revealed
      (`focusIn(selector, reveal)`: `scrollIntoView({ block: 'nearest' })`
      after the focus). The pin RED under the mutant (the reveal
      dropped: `fix1-pin-red.log`, 1 failed | 68 passed), GREEN
      (`fix1-pin-green.log`, 113 passed over the customs and the
      fixtures specs). The 390 keyboard shots: the focused verb inside
      the scroller with its ring (`fix1-cancelled-{light,dark}-390.png`,
      `fix1-landed-{light,dark}-390.png`).
      FIX ROUND 2 (the re-check of round 2: the confirmed delete's return
      landed off-screen, a logic defect against S1's own sentence; the
      master's ruling: the whole class closes): `focusIn` reveals by
      default, the three opens pass `false`. The pins: the N1 pin gains
      the toggle's reveal; a class pin covers the row editor's Cancel
      and a landed edit, Cancel in the accept editor and a confirmed
      revoke. GREEN `fix2-pin-green.log` (70 passed); the mutants of
      round 2 (`mutants/`): the toggle's reveal dropped reds N1 alone,
      the reveal line dropped reds the U1, N1 and class pins, the
      Cancel-in-edit reveal dropped reds the class pin, the round's
      earlier mutants still red. The shots of the delete's return:
      `fix2-delete-returned-{390,1440}.png`.
- [x] 2.3 ITEM 3, the delete strip: the pins for Cancel, Escape and a
      confirmed delete; `cancelStrip`'s fallback to the message field
      (`CustomPatternEditor.vue`). ORACLE: the pins RED under the
      mutants (the delete return dropped; `onDeleted`'s focus dropped;
      the fallback dropped), GREEN on the tree.
      DONE (`9e587a80`): GREEN 68/68; the mutants red on their own
      pins (`mutants/`): the delete return dropped and the toggle's
      focus dropped each red the N1 pin; the fallback dropped reds N2;
      open focus, the Cancel return and the landed create each red
      their Q2 pin.
- [x] 2.4 ITEM 4, the legend: `RunOverviewView.vue` passes the
      builder's `display.legend = 'hide'` at the compact tier and keys
      the chart by the tier. ORACLE: a pin RED first (the compact tier
      hands the builder no hide mode; a tier flip keeps the chart),
      GREEN after; the pairs at 390.
      DONE (`9e587a80`): RED `spec-red4-trend.log` (2 failed: the
      compact cell, the flip; the narrow and wide cell passed, as it
      must), GREEN `spec-green4-trend.log` (12 passed over three
      files); the mutants (the hide mode dropped reds both; the tier
      key dropped reds the flip). The pair at 390: "unknown" over the
      "10" before; no legend and a clear "10" after; 820 and 1440
      unchanged.
- [x] 2.5 ITEM 5, the masks: the two selectors in `SHARED_MASKS`; the
      visual suite before and with the masks; the baselines refreshed.
      ORACLE: the masks pin; the suite's logs (each cell alone: the
      suite is `describe.serial`); the suite green after the refresh.
      DONE: the pin RED without the selectors (`spec-red5-masks.log`),
      GREEN with (`spec-green5-masks.log`). The cells, each alone
      (`vis-*.cells`): without the masks on the before tree, 8 of 12
      red (projects-overview 6489/4971, runs 1857/1863, report
      40197/31576, defects 11094/10838; cases and board green); with
      the masks on the before tree and on the tree with this change,
      the SAME counts, each cell +7,441 to +7,524 (the box: about
      7,500 pixels): 13984/12465, 9378/9383, 47638/39025, 18614/18358,
      8078/8052, 8087/8085. All twelve refreshed; `vis-final.cells`:
      12 passed. The brief named the two report cells: they were among
      the eight already red, and the mask's box turns every cell that
      shows the rail, so the twelve refresh together (design 5).

## 3. The evidence and the gates

- [x] 3.1 The pairs: the before binary and the after binary on one
      journey seed (:8681), 1440, 820 and 390, both themes, the clock
      frozen, reduced motion; item 1 with each verb focused by the
      keyboard. ORACLE: `$HOME/.tmp-ci/micro-ui-shots/`.
      DONE: 243 PNGs, `<scene>-<theme>-<width>-{before,after}.png`;
      the evidence log per phase (`before-evidence.log`,
      `after-evidence.log`). The three detector verbs and the two
      "Add plugin" verbs were not reachable on an auth=none demo copy
      (no authorable tier without an org; no second plugin to add):
      their ring is the mechanism sheet (`item1-mechanism-*`: the exact
      class lists, the app's own base.css), and their diff is the one
      token.
- [x] 3.2 The gates: each touched spec file alone at two workers;
      `vue-tsc`; the vocabulary gate; `openspec validate`; `just lint`
      once; the full `just check web` last. ORACLE: the logs under
      `$HOME/.tmp-ci/micro-ui-logs/`.
      DONE: `02-vue-tsc-1.log` (one error in the new trend pin, fixed;
      the after build's `vue-tsc -b` green in `20-after-web-build.log`),
      `specs.log`, `mutants.log`, `50-lint.log`, `60-check-web.log`;
      the numbers in the report.
- [x] 3.3 The report: `_work/briefs/impl-fix-micro-2026-12-05-ui.report.md`
      (the commits, each item with its file:line, test and screenshot
      pair, the web check's line). STOP before the reviews.

## 4. The reviews and the landing (the master's)

- [x] 4.1 The spec review (opus, two rounds at most, A5): round 1
      APPROVED-WITH-FOLDS (S1 to S4), folded in fix round 1.
- [x] 4.1b The UI review, round 1: FIX-FIRST on one P1 (U1: the focus
      returns off-screen), fixed in fix round 1 with its pin; the code
      review, round 1 (sonnet): APPROVED-WITH-FOLDS (one indent fold),
      folded. The re-check (A6: a sonnet spot check of U1's call sites
      and pin, one 390 keyboard shot) is the master's.
- [x] 4.2 The code review (sonnet) and the UI review (opus) in
      parallel on one commit (A10).
- [x] 4.3 The master lands by pathspec; the committed tree re-checked.

## THE REVIEWS OF RECORD (the master's note, 2026-12-05)

4.2: the spec APPROVED-WITH-FOLDS by opus (round 1: S1 to S4, folded);
the code APPROVED-WITH-FOLDS by sonnet (round 1: one indent fold, one
survivor queued); the UI FIX-FIRST by opus (round 1: U1 the off-screen
focus returns, the approval PRE-COMMITTED on the fix with its pin);
fix round 1 (e3bf58d9) re-checked on the fallback profile (round 2:
FIX-FIRST on the confirmed delete's return; the master's ruling: the
whole class closes), fix round 2 (4aee9ac6) re-checked (round 3:
APPROVED, FALLBACK VERDICT: fourteen mutants red on their named pins;
four survivors of the class pin queued for the next micro). OWED at
21:20: sonnet's re-confirmation of the two fallback verdicts.

4.3: landed at adfc8560; the committed tree re-checked on 2026-12-05
(`_work/briefs/final-web-check-2026-12-05.report.md` on 74c52201):
`just check web` 290 files passed, 4191 tests, 0 failed beyond the one
expected fail under its owner, no Errors line, EXIT=0 with the web lint
leg (0 errors); `just lint` `0 issues.`; the vocabulary gate; `dev
typos` 2 at the recorded count; the quarantine check OK; L37 present in
the law specs, the ratchet lists empty beyond the recorded shrink-only
debt. Archived.
