# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". This spec is reviewed by opus (two
rounds at most, A5) BEFORE any implementation; the code review (GLM,
by mutation, A9) and the UI review (opus, on the pairs, A10) run in
parallel on one commit; a fix-first verdict gets one fix round to the
same implementer (A7); implementers never commit: the master lands by
strict pathspec, then the committed tree is re-checked. Commands go
through the devtool (`just dev ...`), never raw `go test`, `npm` or
`pnpm`, save the one focused by-hand vitest run of task 4.2, which
passes its own `--maxWorkers` (the lane-worker law). The change is
self-contained: no order dependency.

## 1. The before, on the tip

- [x] 1.1 Serve the tip and shoot the ring at rest on the three cells
      of design 4 (6 / 2 / 1 / 1, 8 / 0 / 0 / 0, 7 / 0 / 0 / 1), 1440
      and 390 (`#summary`), both themes, both motion settings, a fresh
      context per shot, localStorage cleared; the DOM facts and the
      mid-band scan from the diagnosis's `repro.mjs`
      (`$HOME/.tmp-ci/donut-repro/`). ORACLE: the BEFORE log reads the
      defect (on 6 / 2 / 1 / 1 four paths in the DOM, their screen
      rects outside the 144 box, 4 of 72 samples painted, no broken or
      skipped colour; the mask at rest: offset 0px, dash 314.159px,
      circle 313.65) and the same on both motion settings.
- [x] 1.2 The pair: the Awesome header ring at
      `/testruns/<run>/report/awesome/` on the 6 / 2 / 1 / 1 run, at
      1440, both themes, with its four `d` strings and their group's
      `translate(50, 50)` logged. ORACLE: the oracle's strings equal
      ours; the oracle's ring complete.

## 2. The fix (ruling 1)

- [x] 2.1 In `StatusDonut.vue`, one inner `<g transform="translate(50 50)">`
      between the mask-referencing `<g>` and the `<path v-for>`, its
      comment citing the oracle's translated arc group and the mask
      trap (design 2); the head doc gains one line saying the slices
      are drawn about (50, 50). Nothing else changes: the geometry, the
      sort, the filter, the tokens, the sweep, the centre figure, the
      props. ORACLE: P1 red first on the tip, green after (P2 to P4 are regression pins: the tip's `d` strings, mask and motion are whole, so they are green on the tip and after); the
      mutants of design 3 red where the table says (the translate on
      the masked group among them: the UI reading of 4 then shows 19 of
      72, never 68).

## 3. The pins

- [x] 3.1 P1 and P2 of design 3 in `web/tests/statusDonut.spec.ts`:
      the mount pins over the mixes table, with the expected strings
      computed in the test over its own literal `parts` order (design
      3, P2) and the tiling read from the `d`.
      ORACLE: P1 red first against the tip's template, then green; P2 green
      on the tip and after; every mutant of design 3 red where the table says, each
      restored and the restore's checksum logged.
- [x] 3.2 P3 and P4 of design 3 in `web/tests/donutParity.spec.ts`: the
      sweep's dash against its circumference and the rest rule; the
      transition over the two tokens and no keyframes. ORACLE: the
      numeric and source lines red on their mutants, green restored.

## 4. The UI evidence and the lane's gates

- [x] 4.1 Shoot the AFTER on the cells of 1.1 and the pair of 1.2, and
      the case overview's ring once; the sweep read under reduce (the
      first painted frame complete) and with no preference (partial at
      about 150 ms, complete by 700 ms). ORACLE: design 4's readings
      (every path's rect inside the 144 box about the centre; at least
      68 of 72 samples with all four fills on 6 / 2 / 1 / 1; one
      unbroken ring on 8 / 0 / 0 / 0; ours reads as the Awesome ring on
      the same run); the triptychs and the logs ride with the report.
- [x] 4.2 The report's vitest slice (focused, by hand as the
      lane-worker law has it, a by-hand vitest run passing
      `--maxWorkers` itself: `cd web && pnpm run test tests/statusDonut.spec.ts tests/donutParity.spec.ts tests/reportTypeFloor.spec.ts tests/designSystemLaw.spec.ts --maxWorkers=2`,
      the `test` script being `vitest run`, so `pnpm exec vitest run`
      with the same arguments is the same call); `dev web test`, the
      whole gate, ONCE in the quiet window or at the master's call;
      `dev check` (the lane gate); `dev lint` ONCE, at the end. ORACLE:
      the logs under `$TMPDIR`; zero new law findings, the ratchet
      lists still empty; the type floor unchanged (the new group
      carries no text).
- [x] 4.3 Copy laws: no em dash in the UI copy; the vocabulary gate
      green (testrun, testcase; the forbidden word absent from the
      diff); sentence case. ORACLE: the greps in the report.
- [x] 4.4 `dev visual`: the two `report` cells red by the ring alone
      (about 0.57 percent of a cell against the 0.1 threshold), the
      diff images riding with the report; `dev visual update`, then the
      two `report-{light,dark}-linux.png` landed by strict pathspec (the
      master, task 5.2); the `cases-{light,dark}` pair lands refreshed too (the
      Case health card's ring: the code review's ruling, round 1); any other
      refreshed cell is left unlanded.
      ORACLE: `dev visual` green on the `report` cells after.

## 5. Reviews and landing (the master)

- [x] 5.1 Code review (GLM, by mutation) and UI review (opus, on the
      pairs at 1440 and 390 in both themes) on one commit; one fix
      round answers both; the verdict text filed under the change.
- [x] 5.2 Land by strict pathspec; the committed tree re-checked; the
      CHANGELOG line and the ledger entry written.
