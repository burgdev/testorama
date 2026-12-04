# TorDetailHeader

The Detail archetype's header (add-ui-page-anatomy, design 1 and 2):
the back link "‹ Parent page", the title, the entity id chip, the
status chip inline, the meta line, the actions and the tabs. Master:
case detail (`CaseDetailView.vue`), once D6 and D7 are paid.

## When to use it

Case detail (a full page, level 1), the defect detail in the
registry's right pane (level 2: the R10 law), case metrics (level 1
with the back "‹ Test case").

## When NOT to use it

A pane's title is `TorPaneHeader` (the right pane's overview heading
is a level-2 pane header, never a detail header); a page's own name is
`TorPageHeader`.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `title` | `string` | required | the entity's name (a case's name, a defect's title); it wraps whole |
| `id` | `string` | none | the FULL wire id; renders the chip only together with `kind` |
| `kind` | `EntityKind` | none | the id's kind (`case`, `defect`, ...): `TorEntityId variant="chip"`, the display prefix plus the last 7 characters, the full id in `title` (AGENTS.md rule 7) |
| `status` | `{ key: TorStatusKey }` | none | a compact `TorStatusChip` inline after the title: the lowercase palette word (L36) |
| `back` | `{ label: string; to: RouteLocationRaw }` | none | "‹ Test cases", "‹ Defects": the plural for an entity list, the page's own name otherwise |
| `level` | `1 \| 2` | `1` | 1: the page's h1 at xl/600/tight; 2: in a pane, an h2 at md/600, never larger. At level 2 without `back`, the actions join the title row (below) |

| Slot | Meaning |
|---|---|
| `meta` | a `TorMetaLine` (the host passes the facts; the separator law is the line's) |
| `actions` | one primary, then `TorToolbarMore` (the slot brings the menu); a `role="toolbar"` named "<title> actions" |
| `tabs` | the tab strip, the count badge after the label |

## What it owns

- **The title**: level 1 at the page-title rule (`--tor-text-xl` / 600
  / `--tor-tracking-tight`), level 2 at the pane rule
  (`--tor-text-md` / 600 / 1.3). Inline: the chips flow after the
  title's last line.
- **The inline chip's gap**: `--tor-space-2` between the text and the
  id chip and between the chips (the contract's one gap).
- **The spacing below the header**: `--tor-space-4`, as
  `TorPageHeader`'s; the tabs sit `--tor-space-3` under the title row.
- **The rows**: at level 1, and at level 2 WITH a back link, the top
  row (the back link at the left, the actions at the right, a 44px
  minimum, 40px at 640 and below) stands over the title row. At level
  2 WITHOUT a back link the actions JOIN THE TITLE ROW: at the right
  of the title's line and over the meta's, their top at the title
  line's top, so a split's right pane carries no row of chrome for the
  menu alone (the anatomy's closeout, from the opus UI review of lane
  A2: the embedded case detail read about 25px of chrome between the
  pane's pager row and the h2, where the hand head had the menu at the
  end of the title row).
- **The id**: `TorEntityId` owns the display law. When `id` is absent
  the header renders no id, and L31 decides whether that is lawful (a
  detail whose subject has an entity id passes it). In dev, an `id`
  without `kind` warns: the chip needs both.

## Do / don't

- **Do**: pass the full id and the kind; never a cut id, never the
  `fn:` hash as the id line (D13: the `fn:` line is a fact on the meta
  line).
- **Do**: let the status word stay lowercase (the chip's own); never a
  capitalized status here (L36).
- **Don't**: put the back link anywhere but `back` (the crumb row of
  the old detail head is this link now), or clamp the title: a case's
  name is read whole.
- **Don't**: reach into the header with a `:deep` rule to move the
  actions at level 2: a detail embedded in a split's right pane passes
  no `back`, and the row arrangement is the primitive's.
