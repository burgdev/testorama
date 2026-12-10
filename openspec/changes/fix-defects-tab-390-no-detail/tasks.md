# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(sonnet: product code; by mutation, A9) and the UI review (opus: a new
sheet surface; the pairs at 1440, 820 and 390 in both themes, A10) run in
parallel on one commit; a fix-first verdict gets one fix round to the same
implementer (A7); implementers never commit: the master lands by strict
pathspec, then the committed tree is re-checked. Commands go through the
devtool (`just dev ...`), never raw `npm` or `pnpm`; the web unit slice
runs by hand in the lane-worker law's form; `dev lint` ONCE, at the end.
Symbols, not line numbers (A4); the test mechanics are the implementer's.
Five zones (design 6). The pins are written FIRST and run RED on the tip.

## 0. The spec lane (d39-spec; done before this spec's review)

- [x] 0.1 Reproduced on the tip `d048ecb4` (binary sha256
      `a06a190d7f2ba889`, port 8963, a clean seed with the journey seed;
      the record `~/.tmp-ci/d39-spec-logs/`, its `README.md`): 1440 8 of
      8 inputs open the right plane; 820 12 of 12 and 390 12 of 12 open
      NOTHING, both themes, a defect row and a queue row, a real tap, a
      click and Enter; the input lands on the open verb and the row
      bands; 0 console lines, 0 requests after the input.
- [x] 0.2 Since when: `git log -S` on the view: the plane wide-only
      since `c1ead7b4` (2026-11-14), the detail born on it in `67f66bd7`
      (2026-11-19).
- [x] 0.3 The law read and the ruling written (design 2, design 3); the
      five MODIFIED blocks cut by `build-deltas.py` (each edit asserts
      one occurrence in the main spec).
- [x] 0.4 Ruled out and returned with a measurement: the test detail's
      own Defects tab (works at 390); the Attachments tab's preview (the
      same class); the wide pane's ← → and Esc; the hand-off's jump on a
      picked suggestion.

## 1. The before, on the tip (the implementer; pins first)

- [ ] 1.1 The journey cell (design 5, pin 1), written first and run on
      the tip. ORACLE: RED at 390: the tap bands the row, no
      `detail-sheet` exists, the hash stays `#tab=defects`.
- [ ] 1.2 The unit file (design 5, pins 5 to 9), written first and run
      on the tip. ORACLE: RED: no sheet at compact or narrow for a pick;
      `parseReportHash` returns no pick for `#tab=defects&pick=x`; the
      picked suggestion is handed off on the defect feed's re-landing.

## 2. Z2: the grammar (`web/src/lib/reportHash.ts`)

- [ ] 2.1 The `pick` segment: parsed (the first valid value wins),
      `ReportHashState.pick`; the writers' signatures carry it
      (`selectionReportHash` and `tabReportHash` keep the base's pick;
      `summaryReportHash` never carries the pick: over a shown pick the
      summary push never fires, over an unshown one it drops the pick —
      design 3's table; a pick writer and a drop writer, the
      implementer's naming); the canonical order rid, tab,
      pick, summary; an
      undecodable value reads absent; the module's doc gains the
      segment. ORACLE: pin 7 green; `reportHashRid` and the two standing
      readers (`attachmentBack.spec.ts`, `reportDetailSheet.spec.ts`)
      green, unedited.

## 3. Z1: the view (`web/src/views/TestRunReportView.vue`)

- [ ] 3.1 The pick's write and read (design 3): `onPickDefectRow` writes
      the hash (a push with no test open, a replace under one), the route
      watcher applies it to the two refs by the row's kind once the rows
      name it; the step, the picked row's own change, every dismissal
      and the hand-off write as the table says; the fold and the
      selection and tab writes keep the pick. ORACLE: pin 6 green, row by
      row; `dev build` (vue-tsc) green.
- [ ] 3.2 The sheet's defect payload and header (design 2): the pick
      owns the detail location when its tab is active, a pick stands and
      no test is open (one condition for both hosts); below wide the
      existing `TorSheet` carries `run-defect-detail` with
      `back-name="Defects"`, no title, `label="Defect details"`, the
      pager cluster in `#actions`; `DefectView` gets `sheet` there; the
      test sheet's Back reads "Defects" under a pick. ORACLE: pins 1, 2,
      4 and 5 green; no `.rp-right` below wide; the L19 tag line kept
      (`route-bound` on the tag line).
- [ ] 3.3 The keyboard in the sheet: ← and → step the pick (replacing)
      with the registry's guard; Escape, the Back row and the backdrop
      close through the URL; focus returns to the opener. ORACLE: pin 2
      green; the test sheet's own arrow law green, unedited.
- [ ] 3.4 The auto-pick and the band (design 4): the auto-pick fires
      when the rows land at the WIDE tier with no pick in the URL, writes
      nothing, and is dropped leaving wide; the band is the URL's pick
      below wide. ORACLE: pins 3 and 9 green; `report.e2e.ts`'s ladder
      cell unchanged in meaning (its run is the master's battery).
- [ ] 3.5 The hand-off over both feeds (design 4), by a replace, to the
      first row of the unified list, or a clearing replace. ORACLE: pin 8
      green both ways, the picked suggestion surviving the re-landing, a
      deep-linked suggestion surviving the defect feed's landing first.
- [ ] 3.6 The header back's ladder reads the pick the Defects tab shows
      (design 3): the URL pick of either kind, the wide auto-pick as
      today; an unshown pick is no rung. ORACLE: a unit cell: with a
      URL-picked suggestion the title reads "Back to the defects list"
      and one click clears the pick by a replace; the same pick kept
      under another tab reads "Back to test runs".

## 4. Z3: the unit pins (`web/tests/reportDefectsSheet.spec.ts`, new)

- [ ] 4.1 Pins 5 to 9 green whole, by the stubbed-MediaQueryList pattern
      of `reportDetailSheet.spec.ts` (compact, narrow, wide; a live
      flip each way).
- [ ] 4.2 The mutants (A9), each applied, run, restored, the checksum
      logged: the payload unmounted below wide (pins 1, 5); the pick
      written to the refs alone (1, 4, 5, 6); a push for the step's
      replace and for the pick under a test (6); the selection and tab
      writes dropping the pick (4, 6); the Overview push keeping an
      unshown pick, the tab gate dropped (6); the auto-pick kept below
      wide (3, 9);
      the hand-off reading the defect feed alone (8); the segment
      unparsed (7); the tier branch dropped either side (5).

## 5. Z4: the journey (`web/tests/journey/report-defects-sheet.e2e.ts`, new)

- [ ] 5.1 The cell and its siblings (design 5, pins 1 to 4) on a
      journey-owned run (two failed results of distinct messages no
      seeded failure's shape, through the public API; one suggestion
      confirmed: a defect row beside a queue row; the run hidden at the
      end), both themes by the H1 recipe, 390 with touch; the fetch guard
      (`clean`) at each step.
      ORACLE: green on the fix; the seeded runs untouched.
- [ ] 5.2 The mutants (A9): the payload unmounted below wide; the pick
      as view state; the selection write dropping the pick. ORACLE: red
      at pins 1, 4 and 1/4 respectively; restored, the checksum logged.
- [ ] 5.3 The standing journeys that read the tab or the sheet green and
      unedited: `report.e2e.ts` (the honest-back ladder),
      `mobileDefectsComments.e2e.ts`, `attachmentBack.e2e.ts`. The whole
      battery is the master's quiet window.

## 6. Z5: the standing unit pins

- [ ] 6.1 `reportBackNavigation.spec.ts`'s drill-down: its three hash
      strings carry the pick (`#rd&tab=defects&pick=dfx1`, Back to
      `#tab=defects&pick=dfx1`); its law (Back returns to the defect's
      test list) unchanged. ORACLE: green; the diff is the three strings
      and their comment.
- [ ] 6.2 `reportDefectsPicker.spec.ts`, `reportDefectsTabLink.spec.ts`,
      `reportDefectsUx.spec.ts`, `reportRunSuggestions.spec.ts`,
      `testRunReport.spec.ts`, `reportDetailSheet.spec.ts`: green, and
      re-pinned ONLY where an assertion names the old view-state law
      (each re-pin listed in the handoff with its before and after).
      ORACLE: every file green whole.

## 7. The lane's gates

- [ ] 7.1 The unit slice by file, by hand (`node_modules/.bin/vitest run
      <spec> --maxWorkers=2` from `web/`): Z3, Z5's files,
      `reportDetailSheet.spec.ts`, `attachmentBack.spec.ts` green whole.
- [ ] 7.2 `dev build` green (vue-tsc included); `dev check` per the box.
- [ ] 7.3 `openspec validate fix-defects-tab-390-no-detail --strict`
      green; the five blocks re-cut by `build-deltas.py` against the main
      specs as the landing finds them (a drifted block fails the
      assembler loudly).
- [ ] 7.4 `bash scripts/check-vocabulary.sh` and `./devtool typos` green
      over the tree, the change's own files included.
- [ ] 7.5 `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`): the landing's web gates; the ratchet
      lists stay empty.
- [ ] 7.6 `dev lint`, once, at the end.

## 8. The evidence (design 8; rule 8)

- [ ] 8.1 The pairs on the lane's own server, both themes, 1440, 820
      and 390: the entry state (unbanded below wide), a picked defect
      row, a picked suggestion row, a test of the list and Back; the
      cluster's and the tests list's floors measured with
      `elementFromPoint` at the edges; reduced motion off for the sheet's
      slide, on for the stills. ORACLE: the sheet whole inside the
      viewport, no clipped control, every hit at least 44px at 390.
- [ ] 8.2 The before shots of record: `~/.tmp-ci/d39-spec-logs/repro-*/
      (the tip's nothing, the banded row).

## 9. Reviews and landing (the master)

- [ ] 9.1 The reviews at design 8's tiers on one commit; one fix round
      answers both.
- [ ] 9.2 The web gates at the landing, on the committed tree (7.5); the
      battery in the quiet window (5.3).
- [ ] 9.3 The returns of design 7 before the master: the Attachments
      sibling (its own change, this design's shape), the wide pane's
      arrows and Escape, the retired picker's law.
- [ ] 9.4 Archive the change.
