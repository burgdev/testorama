# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". This spec is reviewed by opus (two
rounds at most, A5) BEFORE any implementation; the code review (GLM, by
mutation, A9) and the UI reading (opus, on the pair) run in parallel on
one commit (A10); a fix-first verdict gets one fix round to the same
implementer (A7); implementers never commit: the master lands by strict
pathspec, then the committed tree is re-checked. Commands go through
the devtool (`just dev ...`), never raw `go test`, `npm` or `pnpm`, save
the focused by-hand vitest run of task 3.3, which passes its own
`--maxWorkers` (the lane-worker law). Self-contained: no order
dependency.

## 1. The before, on the tip

- [x] 1.1 The pins first (design 3): P5's row and literal line and P2's
      literal moved to `statusesList` in `statusDonut.spec.ts`; P6 in
      `donutParity.spec.ts`; P7 in `caseShellParity.spec.ts`. Run on the
      tip. ORACLE: P5, P6 and P7 red; P2's strings and order lines red
      on the four tied rows and green on the rest; the demo run's four
      literal prefixes green. The log under `$TMPDIR`.
- [x] 1.2 The pair's BEFORE: serve the tip; seed ONE crossing-tie
      testrun (passed 3, failed 3, broken 1) into the demo project
      through the public wire (create, results, finish); shoot ours (the
      report overview) and the Awesome report's header ring on the same
      run at 1440, both themes, a fresh context per shot; log each DOM's
      slice order by fill token and the three `d` strings (the server the demo
      serves, never the journey server `dev visual` seeds:
      `.journey/testorama.db`). The cases window's five counts, logged from the pane.
      ORACLE: ours
      reads broken, passed, failed; the oracle broken, failed, passed;
      the failed and passed strings are swapped between the two. Hide
      the run through the product's own hide once shot.

## 2. The fix

- [x] 2.1 `StatusDonut.vue`: `parts`' raw list in `statusesList`
      order; the head doc's sort sentence gains the tie law and its
      citation. Nothing else moves. ORACLE: 1.1's reds green, its greens
      stay green; the mutants of design 3 red where the table says,
      each restored and the restore's checksum logged.
- [x] 2.2 `CaseOverview.vue`: `donutAria` carries the exact patch of
      design 2. ORACLE: P7 green; its two mutants red.
- [x] 2.3 The record: no file under `openspec/changes/archive/` is touched (the ledger's ruling of 2026-12-07); the CHANGELOG line of 4.2 names the tie-break's retirement. ORACLE: `git diff --stat` shows no archive path.
- [ ] 3.1 `dev visual` on the aligned build, BEFORE the pair's testrun
      exists again: every cell green, no refresh. ORACLE: the green log;
      a red cell stops the lane and is reported.
      LANE (2026-12-07, the implementer): NOT green as written, and no
      cell of this change's. The tip itself (0742973f, the change stashed)
      reds the same four cells with the same numbers: `runs (light)`
      45063 px (rows shifted: seed drift), the 60fps probe's dropped
      frame (a busy box), the styleguide's missing `TorEntityIdCard`
      baseline and its 390 cell. The serial group stops at the first
      red, so the twelve key cells ran one by one on BOTH builds:
      `report` and `cases` pass against the committed baselines on both;
      no cell differs between the builds but time-ago text and chart
      ticks. No refresh. Record: `~/.tmp-ci/donut-tie-logs/3-1-visual-SUMMARY.txt`.
- [x] 3.2 The pair's AFTER: unhide (or re-seed) the crossing-tie run;
      shoot the cells of 1.2 at 1440 and 390, both themes, the DOM facts
      logged; hide the run again. ORACLE: ours reads as the oracle's
      ring on the same run: broken, failed, passed; the strings equal.
- [x] 3.3 The report's vitest slice focused, by hand with
      `--maxWorkers`
      (`cd web && pnpm run test tests/statusDonut.spec.ts tests/donutParity.spec.ts tests/caseShellParity.spec.ts tests/designSystemLaw.spec.ts --maxWorkers=2`);
      `dev check` (the lane gate); `dev lint` ONCE, at the end.
      ORACLE: zero new law findings; the ratchet lists still empty.
      LANE (2026-12-07): `dev check` was not run whole (it is `_ci`: the
      whole web vitest suite, the Go tier 2, two builds and the docs:
      the dispatch's "never the whole web suite" and THE BOX keep those
      for the quiet window). Its legs in this lane's scope ran: the
      slice above (191 passed, 1 by-design skip), `dev web lint` (0
      errors), the token lint, the vocabulary gate, the quarantine gate.
- [x] 3.4 Copy laws: no em dash in the UI copy (the sentence); the
      vocabulary gate (`bash scripts/check-vocabulary.sh`); sentence
      case. ORACLE: the greps in the report.

## 4. Reviews and landing (the master)

- [x] 4. Code review (GLM, by mutation) and the UI reading (opus, on
      the pair at 1440 and 390 in both themes) on one commit; one fix
      round answers both; the verdict text filed under the change.
- [x] 4. Land by strict pathspec; the committed tree re-checked; the
      CHANGELOG line and the ledger entry written (the tie-break's retirement named). ARCHIVE ORDER (design 4): after the micro's archive; this delta folded onto the main spec as it stands then, the micro's two clauses kept, never over the pre-micro block.
