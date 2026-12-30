# Proposal: fix-tables-rest

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern." Its UX24 gave one form to a column
head (`refine-shell-and-tables`, lots 2a and 2b, landed). The two lots' reviews returned
four table items to the queue. Their words, verbatim:

- **The wide Defects table** (lot 2a's UI review, "Seen on both sides, not this lot's"):
  "The wide Defects table's Status cells sit about 6 px above their row's line, and
  their bottom border breaks away from the row's (y 356 against 368 on the first row).
  Same in the before. The same table's Count and Cases heads start at the column's left
  while their values end at its right. Same in the before."
- **The table widget** (lot 2a's code review, Q1): "`WidgetRenderer.vue`, `.wtable th` at
  600: UX24's census missed it, and the delta says 'a table's column heads SHALL'. Put it
  with compare's column heads, or name it in the delta as outside before the archive."
- **Test runs grouped** (lot 2b's UI review, Q1): "the `th` has no `class="num"`, so it
  is left aligned over right-aligned values. The flat list's Duration head
  (`TestRunTable.vue`) has the class." And, seen on both sides: "a group head's Duration
  dash is left aligned while the run rows' values are right aligned."
- **The flat table's `groups` branch** (lot 2a's code review, Q4): "`TestRunTable.vue`'s
  `groups` branch looks unreachable: `TestRunsView`, its one caller, renders
  `TestRunGroupedList` first whenever `groups` is set. Its heads print raw keys. Remove
  it with lot 2b or 4, or in a micro." The master's rule for it: "dead code removed, or
  kept with a reason".

Read on `main` `05ae312c`, on one build of it over a seeded world, with a browser at 390,
820, 1024 and 1440, a fine and a coarse pointer (`design.md`, "The measured table").

## What changes

Four items of one class, the tables the two lots left (A16). No new screen, no new
control, no word, colour, token, address, API or migration. One lot.

### 1. The wide Defects table: its Status cells sit on the line, its number heads end with their values

- **What it absorbs:** the Status cell's placing and the Count and Cases heads' side.
- **The cause:** `RegistryRow.vue`'s `.reg .dstate` sets `display: flex` on a `td`. A
  `td` styled flex is no table cell (`TestRunGroupedList.vue`'s own note, P1-A): the
  cell keeps 25 of the row's 37 px, ends 12 px above the row's line and draws its border
  there; its glyph stands 6 px above the title's line. The `.reg th` rule aligns every
  head left, and no rule gives a number head the cells' side.
- **The cure:** the flex layout moves to a wrapper inside the cell (the house method);
  the Count and Cases heads take `class="num"` and a `.reg th.num` rule.
- **What it returns:** nothing. A law that no `td` declares a flex display is returned
  to the queue: `.reg .dstate` is its one wide-table host today, and the Settings rows
  (`fix-touch-floors-settings` R1) set `display: block` on cells by ruling.

### 2. The dashboards' table widget joins the one form

- **What it absorbs:** `.wtable th` at weight 600, the head the spec's list of tables
  and UX24's census missed.
- **The cure:** one declaration, `font-weight: 500`. The widget's heads already read
  `--tor-text-xs` in `--color-text-muted`, sentence case, untracked, and its number
  heads already end with their values.
- **What it returns:** compare's column heads (`.pvt-h`, `.cmv-pdelta-table th`), UX24's
  returned item: under the report's type scale, a form of their own to rule, their own
  small change.

### 3. Test runs grouped: the Duration column stands on one side

- **What it absorbs:** the Duration head's missing `num` class, and the group head's
  Duration dash in the same column (lot 2b's UI review saw it at the same place).
- **The cure:** `<th scope="col" class="num">` on Duration (the file's own `th.num`
  rule); the group head's Duration cell takes `num` with its run rows'.
- **What it returns:** nothing.

### 4. The flat table's `groups` branch is removed

- **What it absorbs:** `TestRunTable.vue`'s unreachable branch, whole: two props, three
  helpers, five computed arms, the head row that prints raw keys, the group rows at both
  tiers, three style rules and four imports; `TestRunsView.vue`'s two passed props; the
  unit test that mounts the dead branch.
- **The ruling: removed, not kept.** It has been unreachable since `overhaul-grouping`
  (`b4a617ca`, 2026-12-06) made `TestRunsView` render `TestRunGroupedList` whenever
  `groups` is set. No standing spec names it; its heads print raw keys (`{{ k }}`)
  where the copy laws want sentence case; a reason to keep a second grouped surface that
  no route reaches would be a plan, and there is none.
- **What it returns:** nothing.

## Impact

- Specs: `design-system` (one requirement modified: the form reaches the widget; one
  added: a head stands on its cells' side), `web-ui-defects` (one added: the registry's
  table row keeps every cell on its line), `web-ui-shell` (one modified: the grouped
  list is the one grouped surface).
- Size: ten files, tests and documents counted (the tenth, `web/tests/listsScrollTables.spec.ts`, a source read of the removed branch the code review found, folded at the landing). Not the small road: the spec is
  reviewed before the code (Opus round 1), the code review at its tier.
- Pixels move in three tables (items 1, 2 and 3): the UI review is owed in its full form
  over an evidence pair (A18). Item 4 moves none. No committed baseline moves: the
  `defects` baseline shows the list anatomy, `runs` the flat table, `board` a board
  without a table-form widget.
- One lot, one lane, one code review and one UI review.
