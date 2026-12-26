# The touch floor cell measures with no closing panel over the control

The cure of a red
`main`, in the small class (A20): one lane writes the spec and the code, one
fresh-context review gives the two verdicts. One test cell of one file. Zero
`web/src`, zero Go, zero migrations, zero justfile. No pixel and no
interaction moves, so no UI review is owed (A18): the code review alone.

## Why

`main` is red at `4d5902d5`: the `journeys (1/4)` job fails the cell P6 of
`web/tests/journey/ds-defects-floors.e2e.ts`, "at 390 on a touch screen every
registry control's effective hit box is 44 by 44". The third status chip reads
80x29.

The probe's record is `~/.tmp-ci/probe-p6-logs/HANDOFF.md`. Its cause, in its
words: "P6 measures the status chips right after the ⋯ menu closes, while the
closing panel (`.tor-pop-closing`, opacity 0, still hit-testable until
TorPopover's EXIT_MS = 120 unmounts it) lies over the top 15px of the third
chip: 29 rows stay reachable, so 80x29." Its verdict: "A timing race in the
test cell, present at d3009cad too."

The reading of the CI run as that window is the probe's inference from the
identical figure. CI's screenshot and trace were not read.

## What Changes

The cell waits for the popover to be gone before it measures, in the house
idiom of `web/tests/journey/helpers.ts`: `.tor-pop` has a count of zero.

1. After the Custom patterns section closes and before the status chips are
   measured. This is the red seen on CI.
2. Before the group rows' toggles are measured, in place of the fixed 250 ms
   sleep. The same class of race, cured before it was seen: under the forced
   timer the row's hit box reads 0x0.

## The requirement

`web-ui-defects`, "Every registry control meets the floors on a touch
screen", MODIFIED and carried whole in `specs/web-ui-defects/spec.md`. Its
scenario "the floors at 390" gains one line, the cell's precondition: no
closing popover lies over a control when its box is measured. The floors do
not move.

## The pins and the mutants

The cell pins each listed control's effective hit box with no closing panel
over it.

The forcing variant is the cell with TorPopover's 120 ms exit timer stretched
to 1500 ms. It is a proof run only and is not part of the change.

- Both hunks in: green.
- The first wait dropped: red, the status chips [2] to [5] read 29 tall.
- The second wait dropped (the 250 ms sleep back in its place): red,
  `registry-group-row-` [0] reads 0x0.
- Both dropped: red, the two readings above, and also the level chip's pick
  (54x38) and its remove button (30x44), which either wait alone cures.

## The small class's entry list (A20)

- Files outside `openspec/`: one, `web/tests/journey/ds-defects-floors.e2e.ts`.
- No migration.
- No new or changed route, response field, permission or storage format.
- No security surface.
- No new screen or control.
- The acceptance fits one page: the section above.

## Not in this change

- The product side, older than this red: a closing popover still takes taps for
  its 120 ms while it fades. It is in the master's queue.
- The two later 250 ms sleeps of the same file.
