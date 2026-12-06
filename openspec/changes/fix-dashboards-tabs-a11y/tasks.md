# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". This spec is reviewed by opus (two
rounds at most, A5) BEFORE any implementation; the code review (sonnet, by
mutation, A9: product code) and the UI review (opus, on the pairs, A10) run in
parallel on one commit; the component check runs on sonnet; a fix-first
verdict gets one fix round to the same implementer (A7); implementers
never commit: the master lands by strict pathspec, then the committed
tree is re-checked. Commands go through the devtool (`just dev ...`),
never raw `npm` or `pnpm`. The reproduction scripts of the diagnosis
(`$HOME/.tmp-ci/tabs-a11y/`) are transient, like `.parity/`; their log
is `evidence.md`.

## 1. The before, on the tip

- [x] 1.1 Run the scoped axe scan of the strip on the tip's served
      build at 1440, 800 and 390 light on the demo's board (GETs only, a
      fresh context per cell). ORACLE: the log reads the three
      violations at 1440 and 800 (aria-required-children on `.dtabs`,
      aria-required-parent on the active tab, list on `.dtabs-list`)
      and label-content-name-mismatch on the compact More trigger at
      390, as `evidence.md` does.
- [x] 1.2 Shoot the cells of design 5 BEFORE (1440 light and dark, 800
      light, 390 light; fresh, the More popover open, the ⋯'s menu open,
      a tab focused, the More sheet open at 390). ORACLE: the log
      records the active tab's box, the ⋯'s box and the active
      underline's width on each cell (the tip: 25 px wider than the
      tab).

## 2. The tablist owns tabs only (ruling 1)

- [x] 2.1 `DashboardTabs.vue`, the wide and narrow strip: the scroller
      `.dtabs-list` becomes a `div` (every rule kept, `ref="listEl"`
      kept); the tablist `ul.dtabs-tablist` with `role="tablist"` and
      `aria-label="Project dashboards"` inside it, `display: contents`;
      the `li.dtab-slot role="presentation"` slots inside the tablist
      with `order: 2i`; the strip row loses `role` and `aria-label`,
      keeps `data-testid="dashboard-tabs"` (design 2). ORACLE: P1, P2
      and P3 red first on the tip, green after; the three mutants of P1
      red where design 3 says, each restored.
- [x] 2.2 The head comment's a11y contract line names the structure
      (the tablist owns tabs only; the scroller and the right cluster
      are outside it). ORACLE: the diff is comments only.

## 3. The ⋯ stays on the active tab (ruling 2)

- [x] 3.1 The ⋯ renders once, the tablist's next sibling inside the
      scroller, `v-if` the active tab and a board route as today, with
      `order: 2·i(active)+1` over the visible index and `margin-left:
      -3px`. ORACLE: P4 red first on the tip's DOM (the ⋯ under the
      tablist), green after; the geometry pin (the journey tier) green;
      the two mutants red (no `order`: the ⋯ after the first tab, red on the order pin
      and on the geometry pin with the active tab second; the ⋯
      inside the tablist: P1).
- [x] 3.2 The ruled delta: the active underline ends at the tab's
      right edge (the anchor's `::after` in the slot's box, the ⋯ gone
      from it). ORACLE: the UI pairs read the bar 25 px shorter on the
      active tab and nothing else moved (design 5).

## 4. The compact More trigger's name (ruling 3)

- [x] 4.1 The trigger's `aria-label`: `More N: open the dashboard tools
      (boards, auto-refresh, fullscreen)` closed, `More N: close the
      dashboard tools` open, N `everyRow.length`. ORACLE: P5 red on the
      former label, green after; the 390 cell of the scoped scan reads
      zero serious or critical.

## 5. The pins

- [x] 5.1 P1, P2, P3, P5 and P7 of design 3 in `web/tests/dashboardTabs.spec.ts`
      (a compact mount for P5); the moved pin ("renders role=tablist >
      role=tab …") reads the inner tablist. ORACLE: each pin red first
      against the tip's behaviour, then green; every mutant red where
      design 3 says, each restored and the restore's checksum logged.
- [x] 5.2 P4's geometry (a two-tab strip, the active tab second:
      Duplicate through the ⋯ opens the copy) and P6's scoped axe scan in
      `web/tests/journey/dashboards.e2e.ts` (the strip's row and the
      compact row; 1440, 800 and 390 light). ORACLE: the scan reads zero
      serious or critical on the fix; red on each mutant of design 3
      (the lane runs them on the journey server; the visual tier's
      `key-board-light` is the quiet-window confirmation, with no known
      entry added).

## 6. The UI evidence and the lane's gates

- [x] 6.1 Shoot the AFTER on the cells of 1.2; the pairs ride with the
      report. ORACLE: AFTER equals BEFORE on every cell but the ruled
      delta; the ⋯ at the same box; the hit areas unchanged; the 390
      label change invisible.
- [x] 6.2 The vitest slice of the strip (`dashboardTabs.spec.ts`,
      `dashboardNarrowMode.spec.ts`, `dashboardShellRoutes.spec.ts`,
      `boardAnatomy.spec.ts`, `boardFullscreen.spec.ts`,
      `dashboardsUxOverhaul.spec.ts`) and the design law
      (`designSystemLaw.spec.ts`); `dev check` (the lane gate); `dev
      lint` ONCE, at the end. ORACLE: the logs under `$TMPDIR`; zero
      new law findings, the ratchet lists still empty.
- [x] 6.3 The visual baselines that show the active bar: regenerated
      once on the fix's tree, the ruled delta named in the report.
      ORACLE: the visual tier's board cells green with no mask added.
- [x] 6.4 Copy laws: no em dash in the trigger's copy; the vocabulary
      gate green (`bash scripts/check-vocabulary.sh`: the forbidden
      word absent from the diff); sentence case. ORACLE: the greps in
      the report.

## 7. Reviews and landing (the master)

- [x] 7.1 Code review (sonnet, by mutation) and UI review (opus, on the
      pairs at 1440, 800 and 390) on one commit; one fix round answers
      both; the verdict text filed under the change.
- [x] 7.2 Land by strict pathspec; the committed tree re-checked (the
      scoped scan on the committed build); the CHANGELOG line and the
      ledger entry written.
