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
| `variant` | `'default' \| 'tall'` | `'default'` | `tall` is the defect row's two-line variant (the chapter's heights) |
| `separated` | `boolean` | `false` | the narrow List form's hairline between rows (`--color-border-subtle`) |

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

- **the case row** (A2): `[['status', 'id', 'title'], ['meta', 'counts']]`,
  the status letter, the index and the name on line 1, the `fn:` line
  with the counts on line 2;
- **the defect row** (B, `variant="tall"`): `[['id', 'status', 'meta'],
  ['title']]`, the id chip first, the state word and the age on the id
  line, the title on line 2 (the owner's id-first order,
  `RegistryRow.vue`'s "OWNER RULING 2");
- **the List table's narrow form** (A1, A1b, F): `[['status', 'title',
  'meta'], ['counts']]` with `separated`.

## The heights (stated so a virtualized host passes the tier's value as `useVirtualList`'s `estimate`)

| Form | Height | Where |
|---|---|---|
| one line, `as="tr"` | `--tor-row-height`: 34px at the root, 32px inside `.tor-type-v1` | a List table at 1024 and up (Test runs passes 35 today: the token plus the hairline) |
| one line, `as="li"` | `--tor-row-height` (34px) | the canonical row, the Projects cards |
| two lines, `default` | a floor of 36px; the pitch measures 37px in the styleguide (the master's own reading is 38: `CasesView.vue:402`) | the Cases row's geometry (`CasesView.vue:1910`, `:402`, `:406`), the lines at the table's leading (`--tor-lh-table`): Test runs' and Milestones' narrow tier read "the same two-line rows Test cases uses"; with `separated` each row after the first is 1px taller (the hairline) |
| two lines, `variant="tall"` | 52px; 44px at 640 and below | the defect row (`RegistryRow.vue:577`, `:880`; the 44px is the owner's ask 9) |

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

- **Both heights**, in the table above; a host never sets its rows'
  height by a rule of its own (L30's CSS arm: no `--tor-row-height`
  redeclared, no `.tor-row-on` declared, outside `ui/`).
- **Hover is background only, no zebra** (`--color-row-bg-hover`);
  the selected band and its hover are base.css's `.tor-row-on`.
- **The accessible name separates its parts**: each part is its own
  element, and the root is labelled by the parts in VISUAL order (the
  registry's treeitem law, made structural); `actions` stays out of
  the name (a verb is not a fact). The host may pass its own
  `aria-label`.
- **Focus**: the li form wears `tor-ring-inset`, the inset ring of
  rows inside a scroller (L14: no ring of its own); a link row draws
  the global outline around the row.

## Do / don't

- **Do**: pass the tier's height as the estimate (38 for the two-line
  form, the token for the one-line table row) and let the measured
  rows replace it.
- **Do**: set `--tor-row-accent` inline per selected row, in the row's
  status colour, as Cases does.
- **Don't**: a hand row root (`<li v-for>`, `<tr v-for>`) in a file a
  view's `rows` names, a `min-height` on a row, a `.tor-row-on` rule,
  or a `--tor-row-height` of your own (L30).
- **Don't**: switch a Workspace row's line form by tier: its form is
  its host's.
