# Tasks: fix-settings-small-defects

Rulings (R), cells (C) and mutants (M) are in `design.md`. Each cell is written first and seen red
at the lot's base (C3 by its ink alone; C8 and C10 are new), then the code. Lot 3 may run beside
lot 1; lot 2 waits for lot 1. The change stays open, its deltas unapplied, until the last lot
lands. The implementer never commits. `dev lint` and `dev web types` once, at the end of each lot.

## 0. The start of each lot

- [x] 0.1 The lane names its base on `main` and reads what moved there in the lot's files; it asks
      the master who holds `base.css` and `STYLEGUIDE.md`.
- [x] 0.2 The lot's figures are read again at the base. One that differs from the design by more
      than 0.1 in a ratio or 2 px in a width goes to the master before any code.
- [x] 0.3 The before side of the evidence pair, its sums and commit in its log.
- [x] 0.4 The file count is taken again. More than ten stops the lot and goes to the master.

## 1. Lot 1: the inks (items 1, 3, 6)

- [x] 1.1 `settings-defects.e2e.ts` with its own stage and its `@pair` cells; C1, C2, C4 and C5 red,
      C3 red by its ink.
- [x] 1.2 `base.css`: the shared off row (R1, R2); the four tables wear it and lose their opacity.
- [x] 1.3 Label kinds: the hidden kind's two inks and the name's hover (R1, R3); the draft chip (R11).
- [x] 1.4 `FilterGroupsEditor`: the chip's remove (R8).
- [x] 1.5 `ConsequenceStrip`: the opaque ground (R7), read on a defect page too.
- [x] 1.6 `STYLEGUIDE.md`: an off row is quiet by its ink, never by opacity.
- [x] 1.7 M1 to M7.

## 2. Lot 2: the room (items 2, 5)

- [x] 2.1 C6, C7 and C9 red. Read on the page before any code: J1 and J2 with touch on the four
      tables' rows at 1024 and 1180, at rest and with the confirm strip open; the bands of Defaults'
      segments with touch at 916, 1023 and 1096; the four tables at 1024 with the rail closed; the
      global Requirement sources at 1024 with touch. A project's Milestone sources is read at 641 and
      744 with touch (511 px of room at 641 against 518 needed); if it is cut, it comes back as a
      finding with its numbers, never a silent widening of R4.
- [x] 2.2 `base.css`: the third block, under the container's name (R4, R6); C8.
- [x] 2.3 The four hosts name their container (Milestone sources in the project scope alone); the tier rules of `MyTokens` and
      `LabelKindRegistry` repeat inside it.
- [x] 2.4 `MyTokens`: the dates wrap between each other, with a gap (R5).
- [x] 2.5 `DefaultsSection`: the row follows its section's room (R10), its head comment too.
- [x] 2.6 K14 at 1024 re-pinned as the design says; `touch-floors-settings.e2e.ts` whole.
- [x] 2.7 `STYLEGUIDE.md`, "A settings table that does not fit becomes rows": the four tables and
      their room.
- [x] 2.8 M8 to M13 and M16. The handoff asks the master for the fold in "The coarse-pointer floor reaches
      the named sites".

## 3. Lot 3: the expiry (item 4)

- [x] 3.1 C10 and C11 written; C11 red.
- [x] 3.2 `relTimeUntil` in `lib/format.ts`; `MySessions` reads it under Expires (R9).
      `MySessions` binds the strip's `:verb-testid` (the page held the template string as its test
      id).
- [x] 3.3 M14, M15, M17.

## 4. The gates of each lot

- [x] 4.1 The token lint; `designSystemLaw`, `glyphLaw`, `reportTypeFloor`, `statusContrast` and
      `touchFloors`; the unit specs that mount the lot's components. Evidence, on the merged tree of
      lots 2 and 3 at their landing (lot 1's gates ran at its own): `token-lint` ok in the land check;
      the five law specs by name, 341 passed, 1 skipped; `vitest related`, 220 files, 5365 passed,
      1 skipped; the source readers, 105 of 105 files; the type check green on a reused cache.
- [x] 4.2 The lot's journey file; `settings-sections.e2e.ts` whole for lots 1 and 2. Evidence, on the
      merged tree: `settings-defects.e2e.ts` 34 passed with one red (C5 dark 390, an element not found
      within 15 s), then 35 passed on the same tree and server, the red cell 20 of 20;
      `settings-sections.e2e.ts` whole 81 passed, 20 skipped (without `SETTINGS_SHOTS`, so its axe
      asserts pass empty); `settings-sessions.e2e.ts` 9 passed; `touch-floors-settings.e2e.ts` by the
      filters `pref-sessions` 12, `set-labels` 37 and `D1` 8 passed on a fresh world (on the used world
      one `set-labels` cell, K13 at 390, met a blank page; then 10 of 10 on the fresh one). The whole
      `touch-floors-settings.e2e.ts` was not run at this landing: lot 2's lane ran it (325 passed).
- [x] 4.3 The after side of the evidence; what is equal by its sum is named. Evidence: the lanes'
      pairs, as the three lots' notes below say; not shot again at the landing.
- [x] 4.4 The code review and the full UI review on the same commit. Evidence: lot 1 both at
      `bff3d5bc`, lot 2 both at `cc739a6d`, lot 3 both at `ef57abe2`, all approved (the code reviews
      with verbatim folds); the records are under `_work/briefs/`.
- [x] 4.5 At the last lot: the deltas applied, the change archived. Evidence: this commit, with the
      design's one sentence folded by hand into "The coarse-pointer floor reaches the named sites".

## Lot 1's note (2026-12-30, the implementer; the change stays open)

Lot 1 was implemented on `main` `21994cb3` (the spec's `05ae312c` is in it; merged clean:
no file of the lot moved there but `STYLEGUIDE.md`, elsewhere in it). The figures were read
again at the base with the design's own tool and equal the design's, ratio by ratio and axe
node by axe node (`~/.tmp-ci/settings-small-impl-lot1-logs/base/ink-before.log`). The file
count is ten (task 0.4). C1 to C5 are red at the base (C3 by its ink alone: its ratios pass;
C5 in light alone: its dark chip already read 7.84) and green at the tip; M1 to M7 are red in
their cells, each restored by sum. The pair: 40 shots a side, one recipe, one database, at
1440 and 390, light and dark, under the clone's `_work/shots/fix-settings-small-defects/lot1/`
with a manifest a side; every shot differs by its inks and nothing else moves. Where the spec
was silent: the marker `tor-row-off` sits on the row, beside the class its table reads (the
shared rule reads the cells' markers alone: Milestone sources' order number is muted by its
own `.ord` rule, as R2 names it); the strip
"in a dialog" of the Evidence is the detector editor's delete ask, the one strip that stands
in a dialog. Reported, not fixed: the detector editor's code tokens (its CodeMirror lines)
read under 4.5:1 by axe in light (seven nodes, before and after alike).

## Lot 2's note (2026-12-31, the implementer; the change stays open)

Lot 2 was implemented on `main` `0d280b7e` (lot 1's landing; merged clean: of the
lot's files only `base.css` and `STYLEGUIDE.md` had moved there, by lot 1). The
figures were read again at the base and equal the design's, width by width
(`~/.tmp-ci/settings-small-impl-lot2-logs/base/`): the four tables need 613 and
633, 781 and 801, 600 and 660, 498 and 518, in rooms of 631, 452, 708 and 868;
Defaults' column beside the label is 204, 228, 294, 302 and 506. The file count
is ten (task 0.4). C6, C7 and C9 are red at the base and green at the tip; C8 is
new and green at the tip; M8 to M13 and M16 are red in their cells, each restored
by sum. K14 at 1024 is re-pinned: rows, the four offers on one line, each 22 tall
and inside its row, J1 and J2 as before; 1180 and 1366 are unedited. The pair:
98 shots a side, one recipe, one database, light and dark, under the clone's
`_work/shots/fix-settings-small-defects/lot2/` with a manifest a side: 37 equal
by sum (the global Milestone sources at 1024 and 1180, and each of the others
where its table already fitted or its rows already stood right), 7 more that
differ in antialiasing alone, 54 that moved, each a table's rows, a date's
line or a row of Defaults; at 1440 with a mouse My tokens' columns part again
(the Activity cell's least width is one date now), its third date stands on a
line of its own and the rows keep 40 and 84.

Where the spec was silent: the container stands on the box that holds the table
(a `TorSection`'s body for My notifications and My tokens, Label kinds' card,
Milestone sources' card by a bound class in the project scope alone) and on
Defaults' own section for its rows (an unnamed container, no pointer rule left);
what `MyTokens` and `LabelKindRegistry` add to the early tier repeats under the
room with the same selectors; My tokens' flow is a wrapping flex box at every
width, its gap `--tor-space-1`, so at 1023 the gap alone moves (the rows keep
their heights) and a wrapped line begins with its dot.

Reported, not fixed: the property keys table (the labels page's third table,
`pt-registry`) is cut at 1024 under a finger, 650 wide in 512 with K14's staged
keys, before and after alike (the registry's own cut hid it in K14's `over`); a
project's Milestone sources with a finger from 641 to 647 stands 518 wide in 511
to 517 (7 px past its box at 641, no verb cut, its first rule 522 tall), whole
from 648 (Q5).

## Evidence of lot 3 (the lane's logs, under `~/.tmp-ci/settings-small-impl-lot3-logs/`)

The lane (GLM, A19) built the base (`testorama-base`, main `5eeac491`), read the lot's figures there, shot the
pair's before side and C11's red, wrote the cure, built the tip (`testorama-tip-1`), shot the after side, ran the
three mutants and every gate. Each log is named; a mutant's log names its edit (`mutants/<m>/<m>.diff`) and the
source restored to its sha256 (`mutants/<m>/restored.sha256`, `zone-tip.sha256`).

- 0.1: the base is main `5eeac491` (merged again before any edit: 22 commits, none in the lot's files). Lot 3 holds
  neither `base.css` nor `STYLEGUIDE.md`.
- 0.2: `base-read/base-read.log`: every row equal to the design's `sess-before.log` at 1440, 390 and 320 ("just now"
  under Expires for the 44-hour session, "4h ago" for the ended one); the table 264 in 264 at 320; in the cell's
  own font the widest new word ("in 11mo") is 47 px against "just now" 48 and "11mo ago" 58.
- 0.3: `before/manifest.json` (12 shots, their sha256, axe and the expiry readings), `pair-before.log` 12 passed;
  `pair-before-stab.log` is the same build shot again (the flicker the handoff names).
- 0.4: five files with this tasks file; ten or fewer.
- 3.1: C10 `tests/relTimeUntil.spec.ts` (new); C11 `tests/journey/settings-sessions.e2e.ts` (new, its own stage),
  red at the base in `base-c11.log` (6 failed, 3 passed: the Expires word at three widths and the verb's test id at
  three; the width pin green on both sides).
- 3.2: `relTimeUntil` beside `relTime` in `lib/format.ts`; `MySessions` reads it under Expires and binds
  `:verb-testid`. Green at the tip: `tip-c10.log` 6 passed, `tip-c11.log` 9 passed.
- 3.3: M14 `mutant-m14.log` (3 failed: the word), M15 `mutant-m15.log` (2 failed: "in 2d" for "in 1d", "in 1mo" for
  "in 29d"), M17 `mutant-m17.log` (3 failed: the verb); each restored by sum.
- The lot's gates (4.1 to 4.3): `gate-vitest-named.log` (the bare-name list and the law specs: 109 files, 2565
  passed), `gate-vitest-related.log` (211 files, 5172 passed), `gate-eslint-tokenlint.log`, `gate-types.log`
  (green), `gate-journey-sessions-whole.log` (9 passed), `gate-tfs-sessions.log` and `gate-tfs-d1.log` (the
  surface's own cells in `touch-floors-settings.e2e.ts`), `gate-typos.log`, `gate-vocabulary.log`, `gate-lint.log`;
  the pair's after side `after/manifest.json` and `pair-read.log`. No visual baseline names the surface.
