# Tasks: fix-reader-visible-defects

Rulings (R), cells (C) and mutants (M) are in `design.md`. Each cell is written first and seen red at
the lot's base on its own assertion, then the code. Lots 1 and 2 run at once; then 3; then 4, never
beside 3. The change stays open, its deltas unapplied, until the last lot lands. The implementer never
commits. `dev lint` and `dev web types` once, at the end of each lot.

## 0. The start of each lot

- [ ] 0.1 The lane names its base on `main` and reads what moved there in the lot's files. Lot 3 starts
      after lot 3 of `fix-touch-floors-rest` has landed, lot 4 after its lot 4; it asks the master who
      holds `STYLEGUIDE.md` and `touch-floors.e2e.ts`.
- [ ] 0.2 The lot's figures are read again at the base. One that differs from the design in kind, or by
      more than 2 px, goes to the master before any code.
- [ ] 0.3 The before side of the evidence, on arrival, its sums and commit in its log.
- [ ] 0.4 The file count is taken again. More than ten stops the lot and goes to the master; the one exception is lot 1 at eleven: the second OpenAPI file is a generated copy of the first (the master's ruling of 2026-12-31, in the spec review's record).

## 1. Lot 1: the empty tree and the base menu (items 1, 2)

- [x] 1.1 C1 red; the root exempt from both checks (R1); the three pins on a named node untouched.
- [x] 1.2 C2, C3 and C4 red; the note's two words (R2); the open groups kept (R3).
- [x] 1.3 C5 and C6 red; the union (R4), nothing from memory while the walk is unread (R5), the memory
      keyed by project and defect (R6); J1 to J3 of `compare-base.e2e.ts` green.
- [x] 1.4 M1 to M10 and M24. The TUI is opened once on a run with no result and its words named in the handoff.
- [x] 1.5 The root's route description in `internal/server/openapi.go` (R1); `api/openapi-v1.json`
      regenerated (`dev openapi`) and `docs-site/static/openapi-specs/2026-11-09.json` recut from it.

## 2. Lot 2: the Overview and the link's word (items 3, 4)

- [x] 2.1 C7 and C8 red; `narrowed` (R7), the note (R8), the oldest fact (R9), in the pane and the sheet.
- [x] 2.2 C9, C10 and C11 red; the fold at the read (R10), `q` dropped at the first write (R11).
- [x] 2.3 `q`, `setQ` and the `search` pass retired (R12); `switch-answers.e2e.ts` D1 re-pinned.
- [x] 2.4 M11 to M16, M25 and M26.

## 3. Lot 3: the two keys (items 7, 9)

- [x] 3.1 C12 red; Space through the row's own link (R15); the guide's row (R16).
- [x] 3.2 C13 and C14 red; the close's start told by the engine (R17), read by `hasKeys` (R18);
      `styleguide/TorPopover.md` names the event.
- [x] 3.3 M17 to M21. `popover-engine.e2e.ts` and `ds-runs-live.e2e.ts` whole: `editing` has not moved.

## 4. Lot 4: the two rooms (items 5, 6)

- [x] 4.1 C15 red; the key's own line for every pointer from 1024 (R13); `touch-floors.e2e.ts` D1's
      mouse list re-pinned, the touch list equal.
- [x] 4.2 C16 red; the container's name on the card (R14); "four" to "five" in the guide and in both comments of
      `base.css` (the rule's head and the third block's); `PropertyTypeRegistry`'s own comment no longer
      says that the property keys stay a table above the tiers;
      K14 at 1024 read again and re-pinned if it moved. The guide's "five" is the lander's edit (lot 3 holds
      `STYLEGUIDE.md`); K14 did not move.
- [x] 4.3 M22, M23 and M27.

## 5. The gates of each lot

- [ ] 5.1 The token lint; `designSystemLaw`, `glyphLaw`, `reportTypeFloor`; the unit specs that mount
      the lot's components. Lot 1 besides: the focused Go run (the tree's tests in `internal/query`, the OpenAPI tests in `internal/server`) and `dev build`.
- [x] 5.2 The lot's journey files, whole.
- [ ] 5.3 The after side of the evidence; what is equal by its sum is named.
- [ ] 5.4 The code review and the UI review of the lot's form on the same commit.
- [ ] 5.5 At the last lot: the deltas applied, the change archived.
