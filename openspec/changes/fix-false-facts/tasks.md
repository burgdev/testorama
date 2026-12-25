# fix-false-facts tasks

Each cell is written FIRST and reds on the base (a guard, named as one in its
scenario, is green there); then the code. The rulings are
in `design.md`, the behaviour in the deltas. Focused cells through the devtool;
`dev lint` once, at the end. Never commit. Test mechanics are the implementer's.

The evidence logs named below are under
`~/.tmp-ci/falsefacts-impl-logs/`; the evidence pair and its manifest are
untracked under `_work/shots/fix-false-facts/`.

## 1. Dashboards landing (R1)

- [x] 1.1 Cells: the board page held back; a failed first read, then Retry; the
      empty project. Mutants: the landing on a bare else; the resolution at the
      mount only.
      Evidence: `unit-landing-red.log`, `unit-landing-green.log`, `journey-base-red.log`, `journey-tip-green.log`; mutants `mutant-landing-bare-else.log`, `mutant-landing-resolved-at-mount-only.log` (red).
- [x] 1.2 `DashboardsLanding`: the states from the settled read, the resolution
      at the settle, one navigation per act.
      Evidence: `unit-landing-green.log`, `journey-tip-green.log`.

## 2. The report (R2, R3, R8, R9)

- [x] 2.1 Cells: start and upload differ; no start; the switch through a trend
      bar and through the run switcher; the live run that starts to fail.
      Mutants: the upload time in the overview; the run read at the mount only.
      Evidence: `unit-overview-red.log`, `unit-overview-green.log`, `journey-base-red.log`, `journey-base-red-390.log` (the run-switcher cell at 390 is a guard on the base), `journey-tip-green.log`; mutants `mutant-overview-upload-time.log`, `mutant-overview-run-read-at-mount-only.log` (red).
- [x] 2.2 The overview takes the host's run through `ReportDetailBody`; the
      trend is read again on a new run; the one start helper in `lib/format`.
      Evidence: `unit-overview-green.log`, `gate-typecheck.log`.
- [x] 2.3 Cells: ten rows and eleven attempts; an earlier attempt open; a partly
      loaded run with and without a filter. Mutants: attempts walked; the loaded
      number printed as the total.
      Evidence: `unit-pager-red.log`, `unit-pager-green.log`, `journey-base-red.log`, `journey-tip-green.log`; mutants `mutant-pager-attempts-walked.log`, `mutant-pager-loaded-number-as-total.log` (red).
- [x] 2.4 `pagerContext`, both readers (the wide pane and the sheet), and its
      wrong comment.
      Evidence: `unit-pager-green.log`.

## 3. Cards and compare (R4 to R6)

- [x] 3.1 Cells: a failing live run in cards and table; added and removed pairs;
      a pairing with nothing changed, with and without a `#caseId`; a refresh
      that brings a changed pair does not move the press. Mutants: "unknown" for
      live; the sentences swapped; the default fixed to "Changed".
      Evidence: `unit-card-compare-red.log`, `unit-card-compare-green.log`, `journey-base-red.log`, `journey-base-red-compare.log`, `journey-tip-green.log`; mutants `mutant-card-unknown-for-live.log`, `mutant-compare-sentences-swapped.log`, `mutant-compare-default-fixed-changed.log` (red).
- [x] 3.2 `TestRunCard`, `PairDiffPane`, `TestRunCompareView`.
      Evidence: `unit-card-compare-green.log`.
- [x] 3.3 `docs-site/docs/guides/compare.md`: "click again to return to Changed,
      the default" becomes "click again to return to the default: Changed, or All
      when nothing changed".
      Evidence: the docs build, `gate-docs.log`.

## 4. Defects (R7, R9)

- [x] 4.1 Cells: the occurrences held with the timeline answered, and the other
      way round; the step to another defect; a failed read with no fallback; the
      pager during the walk, under a chip, under a search, after a walk that ended
      short.
      Mutants: the timeline's flag; the painted rows as the total.
      Evidence: `unit-defect-overview-red.log`, `unit-defect-overview-green.log`, `unit-defect-pager-red.log`, `unit-defect-pager-green.log`; mutants `mutant-defect-timeline-flag.log`, `mutant-defect-loading-on-every-read.log`, `mutant-defects-painted-rows-as-total.log` (red).
- [x] 4.2 `OverviewTab`, `DefectsView`.
      Evidence: `unit-defect-overview-green.log`, `unit-defect-pager-green.log`.

## 5. Health wording (R10, R11)

- [x] 5.1 Cells: the card, the phone row, the table's header, the space's line
      and row; one test; no results; the newest run held back and failed; no
      runs; a virtual project with runs and without; a project whose runs are all
      hidden; a space with one member unread. At 390 nothing scrolls sideways. Mutants: the label dropped; "no
      runs" from a missing answer; "no runs" from a virtual project's 0; the
      space's rate over the members read so far.
      Evidence: `unit-health-red.log`, `unit-health-green.log`, `journey-base-red.log`, `journey-space-narrow-red.log` (a member name cut at 390, fixed), `journey-tip-green.log`; mutants `mutant-health-*.log` (six, red).
- [x] 5.2 The helper in `lib/format`; `DashboardView`, `SpaceView`.
      Evidence: `unit-health-green.log`.

## 6. Pins, evidence, gates

- [x] 6.1 Re-pin what names the old words or numbers: `projectsListAnatomy`,
      `spaceLanding`, `projectOverviewOwnerRound`, `defectsDetailTabs`,
      `reportV3List`, `reportV3ComparePage`, `runOverviewTrend`,
      `runOverviewCompactTrend`, `runTotals`, `runsViewOptions`,
      `uploadingState`, `oneShell` (it mounts the overview without a host's
      run), `reportBackgroundLoading` (its boot waits for the overview's own
      read of the run); read `web/tests/journey/` for the old grammar.
      Evidence: `unit-repins.log`, `gate-vitest.log` (187 spec files), `journey-all.log`.
- [x] 6.2 The evidence of `design.md`, section 4, both sides by one recipe.
      Evidence: `_work/shots/fix-false-facts/manifest.md`.
- [x] 6.3 `bash scripts/token-lint.sh`, the law specs (`glyphLaw`,
      `designSystemLaw`, `reportTypeFloor`), typecheck, `dev lint` once.
      Evidence: `gate-token.log`, `gate-vitest.log` (the three law specs), `gate-typecheck.log`, `gate-lint.log`.

## 7. The default board: ONLY ON THE OWNER'S YES (R12)

- [x] 7.1 Cells: runs and no board (and nothing written by the visit); save; a
      refused save; no runs; the count of runs unread; no such template.
      Mutant: the picker for a project with runs.
      Evidence: `unit-landing-red.log`, `unit-landing-green.log`, `journey-base-red-r12.log`, `journey-tip-green.log`; mutant `mutant-landing-picker-for-runs.log` (red).
- [x] 7.2 `DashboardsLanding`: the read-only board.
      Evidence: `unit-landing-green.log`, `journey-tip-green.log`.
- [x] 7.3 Re-pin `dashboards.e2e.ts` (its first cell expects the picker on
      `demo`, which has runs), `nav.e2e.ts`'s Dashboards cell, and the unit specs
      that mount the landing (`dashboards`, `dashboardShellRoutes`,
      `dashboardsListsAnatomy`).
      Evidence: `journey-base-nav.log` (the re-pinned nav cell red on the base), `journey-tip-green.log`, `gate-vitest.log`.
- [x] 7.4 `DESIGN.md` (Page anatomy, List), the dashboards guide.
      Evidence: the docs build, `gate-docs.log`.
