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

- [ ] 1.1 `settings-defects.e2e.ts` with its own stage and its `@pair` cells; C1, C2, C4 and C5 red,
      C3 red by its ink.
- [ ] 1.2 `base.css`: the shared off row (R1, R2); the four tables wear it and lose their opacity.
- [ ] 1.3 Label kinds: the hidden kind's two inks and the name's hover (R1, R3); the draft chip (R11).
- [ ] 1.4 `FilterGroupsEditor`: the chip's remove (R8).
- [ ] 1.5 `ConsequenceStrip`: the opaque ground (R7), read on a defect page too.
- [ ] 1.6 `STYLEGUIDE.md`: an off row is quiet by its ink, never by opacity.
- [ ] 1.7 M1 to M7.

## 2. Lot 2: the room (items 2, 5)

- [ ] 2.1 C6, C7 and C9 red. Read on the page before any code: J1 and J2 with touch on the four
      tables' rows at 1024 and 1180, at rest and with the confirm strip open; the bands of Defaults'
      segments with touch at 916, 1023 and 1096; the four tables at 1024 with the rail closed; the
      global Requirement sources at 1024 with touch. A project's Milestone sources is read at 641 and
      744 with touch (511 px of room at 641 against 518 needed); if it is cut, it comes back as a
      finding with its numbers, never a silent widening of R4.
- [ ] 2.2 `base.css`: the third block, under the container's name (R4, R6); C8.
- [ ] 2.3 The four hosts name their container (Milestone sources in the project scope alone); the tier rules of `MyTokens` and
      `LabelKindRegistry` repeat inside it.
- [ ] 2.4 `MyTokens`: the dates wrap between each other, with a gap (R5).
- [ ] 2.5 `DefaultsSection`: the row follows its section's room (R10), its head comment too.
- [ ] 2.6 K14 at 1024 re-pinned as the design says; `touch-floors-settings.e2e.ts` whole.
- [ ] 2.7 `STYLEGUIDE.md`, "A settings table that does not fit becomes rows": the four tables and
      their room.
- [ ] 2.8 M8 to M13 and M16. The handoff asks the master for the fold in "The coarse-pointer floor reaches
      the named sites".

## 3. Lot 3: the expiry (item 4)

- [x] 3.1 C10 and C11 written; C11 red.
- [x] 3.2 `relTimeUntil` in `lib/format.ts`; `MySessions` reads it under Expires (R9).
      `MySessions` binds the strip's `:verb-testid` (the page held the template string as its test
      id).
- [x] 3.3 M14, M15, M17.

## 4. The gates of each lot

- [ ] 4.1 The token lint; `designSystemLaw`, `glyphLaw`, `reportTypeFloor`, `statusContrast` and
      `touchFloors`; the unit specs that mount the lot's components.
- [ ] 4.2 The lot's journey file; `settings-sections.e2e.ts` whole for lots 1 and 2.
- [ ] 4.3 The after side of the evidence; what is equal by its sum is named.
- [ ] 4.4 The code review and the full UI review on the same commit.
- [ ] 4.5 At the last lot: the deltas applied, the change archived.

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
