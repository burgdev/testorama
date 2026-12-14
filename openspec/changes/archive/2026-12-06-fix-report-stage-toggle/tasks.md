# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". This spec is reviewed by opus (two
rounds at most, A5) BEFORE any implementation; the code review (sonnet,
by mutation, A9) and the UI review (opus, on the pairs, A10) run in
parallel on one commit; a fix-first verdict gets one fix round to the
same implementer (A7); implementers never commit: the master lands by
strict pathspec, then the committed tree is re-checked. Commands go
through the devtool (`just dev ...`), never raw `go test`, `npm` or
`pnpm`. ORDER (ruled at the spec review): `fix-web-followups` lands
FIRST; this change's implementation opens on the tree that carries that
landing (one owner per file, rule 3: it edits two style rules in this
component and in `StepRows.vue`), and lands after it (design 6).

## 1. The before, on the tip

- [x] 1.1 Serve the tip in a clone (the BEFORE) and shoot the cells of
      design 5 at 1440 and 390 in both themes: shape A on the named
      result, shape B on the named broken result, shape C on the wire
      (the document endpoint patched), each through the states fresh,
      Set up opened, closed, reopened, Tear down the same, the Test body
      closed and reopened; a fresh context per shot, localStorage
      cleared, reduced motion. ORACLE: the BEFORE log reads the defect
      (Set up and Tear down stay open on the second click; the body
      never closes on shape A) and records each header's box height.
- [x] 1.2 The pairs on the same cells against the vendored report
      (`/testruns/<run>/report/awesome/#<res>`), both themes, from the
      diagnosis's `repro.mjs`. ORACLE: the oracle's log reads the
      toggle alternating with every click on the three shapes.

## 2. The header is a boolean toggle (ruling 1)

- [x] 2.1 In `ComposedResultDetail.vue`, the header's handler flips the
      section flag (`!sectionOpen`) and nothing else; the open no longer
      applies the first-level state to the subtree; `setupTouched`,
      `testTouched`, `teardownTouched`, the three open computeds,
      `firstFailureStage` and the selection watcher stay as they are
      (design 1). ORACLE: P1, P3's first line and P6 red first on the
      tip, green after; the three mutants of P1 red where design 3 says
      (each run on one handler alone too).
- [x] 2.2 The Test body's header gains the `.steps-head-row` wrapper.
      ORACLE: the header's box height equal to the BEFORE on every cell
      (the UI review's reading).

## 3. The ghost (ruling 2, the parity fold)

- [x] 3.1 The sibling ghost: one `PreactIsland` of Allure's `IconButton`
      (`style: 'ghost'`) in `.steps-head-row`, after the header and
      before the shared-fixture toggle, rendered for a stage with an
      expandable node (`collectExpandable(steps).length > 0`), open or
      closed, `data-testid="stage-subtree-toggle"` with the stage's
      suffix;
      its click calls `nextStageState` then `applyStage` and touches no
      section flag; its glyph names the next act through the registry
      (`torAllureId`: `chevron-up-double`, `chevron-down-double`,
      `chevron-up`, `chevron-down`); `title` and `aria-label` name the
      act and the stage, sentence case, no em dash; the size meets the
      24 px hit floor (`size: 's'` with `iconSize: 's'`, a 24 px box, the
      report's island precedent; the package's `xs` is 22 px, and
      `iconSize: 'xs'` on an icon button is 32 by 20). ORACLE: P2, P3's
      second line, P5 and P7 red
      first, green after; the mutants red where design 3 says (the
      guard to `true`, and to the draft's nested predicate; the ghost touching a flag; the ghost nested in
      the header; a static glyph).
- [x] 3.2 `stepExpansion.ts`: the head comment names the subtree
      control as the cycle's driver; `nextStageState`, `applyStage` and
      `lastStageToggle` unchanged. ORACLE: the diff is comments only.

## 4. The pins

- [x] 4.1 P1 to P7 of design 3 in `web/tests/composedResultDetail.spec.ts`
      (the mechanics are the implementer's); the pin "the stage header
      cycles the awesome tri-state" is re-homed: its header clicks
      become P3's first line, the cycle moves to the ghost. ORACLE: each
      pin red first against the tip's behaviour, then green; every
      mutant of design 3 red where the table says, each restored and
      the restore's checksum logged.
- [x] 4.2 P4's local-storage reading: nothing written under any key by
      a toggle or the ghost. ORACLE: the storage is empty after the
      clicks in the pin.
- [x] 4.3 The fix round (both reviews' one defect, F1): the two guards
      read the visible lists, the act keeps the full ones; P2b beside P2
      with its two mutants (design 3); the design's line and the delta's
      sentence. ORACLE: P2b red first on `46a37827`, green after; the
      mutants red, each restored.

## 5. The UI evidence and the lane's gates

- [x] 5.1 Shoot the AFTER on the cells of 1.1 and the pairs of 1.2;
      the ghost's states on B (none, then all) and on C (all, first level).
      ORACLE: ours reads as the oracle on the toggle (the expanded state
      and the body alternating with each click, both widths, both
      themes, the three shapes); the ghost at the header's right edge,
      titled; its hit area 24 px or more at 1440, 44 px or more at 390 (coarse); the header's height
      equal to the BEFORE on every cell; the triptychs and the logs ride
      with the report.
- [x] 5.2 The report's vitest slice (`composedResultDetail.spec.ts` and
      the zone's report specs), the design law and the glyph law specs
      (`designSystemLaw.spec.ts`, `glyphLaw.spec.ts`), `reportTypeFloor.spec.ts`;
      `dev check` (the lane gate); `dev lint` ONCE, at the end. ORACLE:
      the logs under `$TMPDIR`; zero new law findings, the ratchet lists
      still empty.
- [x] 5.3 Copy laws: no em dash in the ghost's copy; the vocabulary gate
      green (testrun, testcase; the forbidden word absent from the
      diff); sentence case. ORACLE: the greps in the report.

## 6. Reviews and landing (the master)

- [x] 6.1 Code review (sonnet, by mutation) and UI review (opus, on
      the pairs at 1440 and 390 in both themes) on one commit; one fix
      round answers both; the verdict text filed under the change.
- [x] 6.2 Land by strict pathspec after `fix-web-followups`; the
      committed tree re-checked; the CHANGELOG line and the ledger entry
      written; the guard's ruling (`length > 0`) carried in the ledger line.
