# TorListRow

The row of the List and the Workspace (add-ui-page-anatomy, design 1
and 2): a SLOT CONTAINER with no fixed order and no fixed line form.
Six named slots; the host decides which render, in what order, and on
which of the row's two lines. Cut from the two row masters: the Cases
row (two lines, 36px) and the registry's defect row (two lines, 52px).

## When to use it

Every list row and every table row of a List or a Workspace: the Test
runs table's window and group rows, Milestones' rows, the Projects
table and cards, Dashboards-manage's rows, Storage's per-project
table, Space's member list, Cases' flat and tree windows, the
registry's rows.

## When NOT to use it

A combobox option, a tab of the strip, a palette tile, a chip, a form
row, a sub-nav item, a settings member: none is a row (L30 reads only
the files a view's `rows` names). A counter roll-up is a `<dl>` or
`TorStatusCounts`, not a `<ul>` of rows.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `selected` | `boolean` | `false` | the shared `.tor-row-on` band and the 2px inset accent in `--tor-row-accent` (the host sets the accent per row, in its status colour) |
| `href` | `RouteLocationRaw` | none | the row is the link: a stretched `RouterLink` over the row; ids inside are `action="none"` |
| `dense` | `boolean` | `false` | the compact height when the ladder grows one; today the same height (the contract's own else) |
| `as` | `'li' \| 'tr'` | `'li'` | `tr` renders the named slots as `td` cells, or the host's own cells verbatim through the default slot |
| `lines` | `readonly (readonly Slot[])[]` | none | the recipe: one or two arrays of slot names in VISUAL order (the binding, below) |
| `variant` | `'default' \| 'tall'` | `'default'` | `tall` is the defect row's two-line variant (the chapter's heights); with `hang` the tall floor wins (below) |
| `separated` | `boolean` | `false` | the narrow List form's hairline between rows (`--color-border-subtle`) |
| `hang` | `boolean` | `false` | two-line rows: the parts line 1 places BEFORE the title (the case row's status and index) hang in a lead column spanning both lines, so line 2 starts at the title's x; the hanging row wears the chapter's two-line geometry with its air between rows (the heights, below). A recipe whose title leads line 1, or has no title there, has nothing to hang and renders the plain form. A lead slot the host does not provide hangs nothing (no empty part, no gap in the lead column), and a lead of no provided part is no lead: the plain form |

| Slot | Reads |
|---|---|
| `status` | the status glyph or word |
| `id` | an index, or a `TorEntityId` chip; `--tor-text-min` (the content floor) |
| `title` | the name; takes the rest of its line and ellipsizes (the host may clip the front in its own slot, the registry's rtl pair) |
| `meta` | the facts line (`fn:`, the age); `--tor-text-min`, ellipsized |
| `counts` | the figures and chips |
| `actions` | the verb; ends the line, above the stretched link |

`Slot` is `'status' | 'id' | 'title' | 'meta' | 'counts' | 'actions'`.

## The binding: `lines`

The host assigns each slot to a line through the recipe, an array of
one or two arrays of slot names in the order the reader sees them:

```
no recipe             one line, the canonical order (status, id, title, meta, counts, actions)
[[a, b], [c]]         two lines: a then b on line 1, c on line 2
a slot left out       follows the named ones on line 1 (nothing silently drops)
as="tr"               one row of cells: the recipe flattened, the provided slots in order
                      (or the host's own <td> cells through the default slot when the
                      table's columns exceed the six names)
```

The two hosts' bindings, as the styleguide shows them:

- **the case row** (A2): `[['status', 'id', 'title'], ['meta', 'counts']]`
  with `hang`, the status letter, the index and the name on line 1,
  the `fn:` line with the counts on line 2, the fn: line starting
  under the name (the status and the index are the lead over both
  lines, one status column down the list);
- **the defect row** (B, `variant="tall"`): `[['id', 'status', 'meta'],
  ['title']]`, the id chip first, the state word and the age on the id
  line, the title on line 2 (the owner's id-first order,
  `RegistryRow.vue`'s "OWNER RULING 2");
- **the List table's narrow form** (A1, A1b, F): `[['status', 'title',
  'meta'], ['counts']]` with `separated`. Milestones leads with the
  name, `[['title', 'status', 'meta'], ['counts']]`, and on a phone
  (640 and below) binds `[['title', 'status'], ['meta', 'counts']]`:
  the lifecycle word, and while renaming the hint, take line 2 before
  the counts, and that line wraps where both do not fit, the word
  first. A recipe may change with the tier where line 1 cannot hold its
  parts; the host owns the wrap.

## The heights (stated so a virtualized host passes the tier's value as `useVirtualList`'s `estimate`)

| Form | Height | Where |
|---|---|---|
| one line, `as="tr"` | `--tor-row-height`: 34px at the root, 32px inside `.tor-type-v1` | a List table at 1024 and up (Test runs passes 35 today: the token plus the hairline) |
| one line, `as="li"` | `--tor-row-height` (34px) | the canonical row, the Projects cards |
| one line, `as="tr"`, under a coarse pointer from 1024 up | a floor of 45px, the same as the `li` forms (44 for the finger and the hairline the token counts in), and a head that sorts 46: the row is the control where its stretched link is its whole (openspec fix-touch-floors-rest, R8) | the wide tables: Test runs, Projects, Storage, Defects |
| two lines, `default` | a floor of 36px; the pitch measures 37px in the styleguide and 36.25px in a host (the lines at the table's leading, `--tor-lh-table`); with `separated` each row after the first is 1px taller (the hairline): Test runs' narrow rows read 41.7px with it (the review's measurement, 20 gaps of 41 to 42) | the List tables' narrow `as="li"` forms, all with `separated`: Test runs (`TestRunTable.vue:758`, `RunListRow.vue:118`, `TestRunGroupedList.vue:431`) and Milestones (`MilestonesTable.vue:746`). The case row wore this form in the anatomy lane's round 0 and moved to `hang` (the row below): its second line read nearer the next row's title than its own |
| two lines, `hang` | a floor of 38px and a `--tor-space-1` inset above and below the lines: the pitch measures 43.73px at 390, 820 and 1440 (two lines at the table's leading, 17.55 and 16.19, the 2px between them, the 8px of inset), with 8px of air between two rows against the 2px inside one | the case row since the anatomy lane A2's fix round (the hand row measured 39.5 with its boxes touching; the plain two-line form measured 36.25 and read as a log, its second line nearer the next row's title than its own). The List tables' narrow rows keep `default` + `separated` |
| two lines, `variant="tall"` | 52px; 44px at 640 and below; the defect row also passes `separated` and its HOST reads a `--tor-space-1` block inset (`.tor-list-row.reg-row`, the group row's the same: the air `hang` carries, for a recipe whose title is line 2; a second tall host moves it into the primitive) | the defect row (`RegistryRow.vue:577`, `:880`; the 44px is the owner's ask 9) |
| two lines, `hang` + `variant="tall"` | the tall floor wins: 52px; 44px at 640 and below, with the hang's lead column and its `--tor-space-1` inset (the tall rules follow the hang's, at equal specificity; the compact tall rule touches the inline inset only) | no host today (the anatomy's closeout, from lane A2's code review: the combination was unspecified and silently read 38); the styleguide shows it |
| any `as="li"` form but `tall`, under a coarse pointer | a floor of 45px: 44 for the finger and 1 for the hairline a row wears (`separated`, or the host's own), inside which the stretched link starts. An extension of the heights above for touch alone: the row is the control (openspec fix-touch-floors R7). The virtualized hosts' estimates stay; measured rows replace them | every host: Projects and a space's projects, Manage dashboards' boards, Test cases, Test runs' narrow rows, Milestones' narrow rows, the storage list |

`dense` reads the compact height token when the ladder grows one; the
ladder has none today, so a dense row reads the same height.

## The tier switch is the List tables' only

Below 1024 a List table's body renders as the two-line `as="li"` form
(status, title and meta on the first line; counts and chips on the
second; hairline separators through `separated`; no horizontal
scroll), and a virtualized table keeps its window: the same
`useVirtualList` drives a `<ul>` of two-line rows at the narrow
tier's estimate, the tier's body mounted alone. A Workspace row
(`as="li"`) keeps its host's line form at every tier and never
switches.

## What it owns

- **Both heights**, in the table above, and under a coarse pointer the
  `tr` form's 45 from 1024 up; a host never sets its rows' height by a
  rule of its own (L30's CSS arm: no `--tor-row-height` redeclared, no
  `.tor-row-on` declared, outside `ui/`).
- **A link is exempt by its row only while that row stands 44 or more**
  (openspec fix-touch-floors-rest, R8): the stretched link of a row whose
  whole opens the same page owes no floor of its own because the row is
  the target; a row shorter than 44px tall leaves its link the floor's
  own debt, and a link that opens another page than its row is never
  exempt.
- **Hover is background only, no zebra** (`--color-row-bg-hover`);
  the selected band and its hover are base.css's `.tor-row-on`.
- **The accessible name separates its parts**: each part is its own
  element, and the root is labelled by the parts in VISUAL order (the
  registry's treeitem law, made structural); `actions` stays out of
  the name (a verb is not a fact). The host that names the row itself
  passes its own `aria-labelledby`; it replaces the parts list. An
  `aria-label` cannot: the parts list outranks it. A host whose parts
  hold a control names the row itself, and keeps the visible text
  tokenizing as the name reads.
- **Focus**: the li form wears `tor-ring-inset`, the inset ring of
  rows inside a scroller (L14: no ring of its own); a link row draws
  the global outline around the row.

## Do / don't

- **Do**: pass the tier's height as the estimate (44 for the hanging
  two-line form, 38 for the plain one, the token for the one-line table
  row) and let the measured rows replace it.
- **Do**: set `--tor-row-accent` inline per selected row, in the row's
  status colour, as Cases does.
- **Don't**: a hand row root (`<li v-for>`, `<tr v-for>`) in a file a
  view's `rows` names, a `min-height` on a row, a `.tor-row-on` rule,
  or a `--tor-row-height` of your own (L30).
- **Don't**: switch a Workspace row's line form by tier: its form is
  its host's.
