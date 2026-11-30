# TorPaneHeader

The Workspace's pane head, and the Settings family's topic heading at
level 2 (add-ui-page-anatomy, design 1 and 2). The title rule is
`--tor-text-md` / 600 / 1.3 on both levels (the fix-one-shell D3
ruling): level 1 is the page h1, level 2 an h2 of the same size, never
larger. Cut from the two masters (the report's `rp-headrow` over
`rp-titleblock`, Cases' `headrow` over its `titleblock`).

## When to use it

A Workspace's left pane (the report, Cases, Defects, the compare
modes): level 1, the two rows. A list-selection Workspace's right pane
(the Cases and Defects overviews): level 2, one row, never repeating
the h1's title or count. A Settings topic (Preferences' Appearance,
Connection data, Defaults): level 2 above its `TorSection` row groups.

## When NOT to use it

A full page's title is `TorPageHeader`; an entity's own page is
`TorDetailHeader`. The report's overview title (`RunOverviewView.vue`'s
`.ov-title`) and the compare pair header are kept parity sites, never
swapped (design 9).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `title` | `string` | required | the pane's title (sentence case) |
| `level` | `1 \| 2` | required | 1: the page h1, two rows; 2: an h2 at the same size, the one title row |
| `count` | `{ n: number; noun: string }` | none | the total through `pluralize`; level 2 never repeats level 1's count |
| `meta` | `MetaLineItem[]` | none | the facts after the count ("2 open", "2 suggested"), a `TorMetaLine` pass-through |
| `back` | `{ label: string; to: RouteLocationRaw }` | none | "‹ Run report": a `RouterLink` leading the top row (the compare modes) |
| `live` | `boolean` | `false` | the one `TorLiveDot` (spring pulse) before the actions |

| Slot | Meaning |
|---|---|
| `nav` | the top row's LEFT, after the back link: the surface's own verb, a button (the report's and Cases' Overview). An empty `nav` renders nothing. |
| `actions` | the top row's RIGHT, after the live dot: the expand, the help trigger, the mode tabs, the base trigger, Swap, the presentation switch, the "Show hidden" toggle, then at most one `TorToolbarMore` (L33) |

## The two rows (level 1)

```
[‹ back] [verb]                     [live] [controls] [⋯]
The title
42 test cases · 12 muted
```

- **The top row**: 44px minimum, 4/8 padding, an 8px gap (both masters'
  `headrow`); at 640 and below 40px with a 2/4 padding (Cases' compact
  block). It renders only when it holds something: a pane with no back
  link and no verb leads with nothing (Defects: its live dot, expand,
  help and one `TorToolbarMore`, over the title row).
- **The title row**: 4/12/8 padding (the masters' `titleblock`); the
  title clamps at two lines (`overflow-wrap: anywhere`), its full text
  in `title`; the count line sits four pixels under it and carries the
  master's three pixels below (`rp-sub`).
- **Level 2**: the one title row. A top row renders only for a back
  link, a verb or actions; a live dot at level 2 sits in the title row,
  so the header stays one row.

## The verb

The back link is the primitive's own element: "‹ label" (the single
left angle of the copy ruling, a glyph and never a typed arrow), its
accessible name "Back to label". A nav verb wears the same rule when
the host adds `class="tor-pane-header-verb"` to its button (the
report's `.rp-back`: secondary, `--tor-text-sm` / 500, a 28px minimum,
the hover wash).

## What the host owns

The surface's chrome: the raised background and the rule under the
head that the report paints because its list scrolls under it. The
primitive owns the type rule and the two rows' geometry.

## Do / don't

- **Do**: pass `level` on every use (a pane header has no natural
  level: the semantic choice is the host's).
- **Do**: keep the Group by control in the `TorFilterBar`'s `quick`
  slot ("Group by: Flat"), never in the pane head (design 2); keep
  "Show hidden" on the top row in `actions`, the one item of the top
  row's `TorToolbarMore` at the compact tier.
- **Don't**: put a second `TorToolbarMore` in `actions`, repeat the
  left pane's title or count at level 2, or write a `.title` rule of
  your own (L27).
