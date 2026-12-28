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
`TorDetailHeader`. The compare pair header is a kept parity site, never
swapped (design 9). The report's overview has no title of its own: its
head is a level-2 header reading "Overview" (openspec improve-run-view),
with an empty title in the sheet, whose bar already says it.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `title` | `string` | required | the pane's title (sentence case); an EMPTY title renders no title element and the count line and the top row stand alone (the report's Defects tab, whose tab IS the title) |
| `level` | `1 \| 2` | required | 1: the page h1, two rows from 1024 and one wrapping row below it; 2: an h2 at the same size, the one title row |
| `size` | `'md' \| 'xl'` | `'md'` | the title's size (openspec unify-defects-runs-look, Q1 (a), RULED by the owner's word of 2026-12-07): `md` is the pane's own rule and every host but one reads it; `xl` at LEVEL 1 reads TorPageHeader's own rule (`--tor-text-xl` / 600 / tight, one line, an ellipsis), so a Workspace member's head reads beside the List's h1 (Defects). Level 2 ignores it: an h2 is never larger than the level-1 title |
| `count` | `{ n: number; noun: string }` | none | the total through `pluralize`; level 2 never repeats level 1's count |
| `counting` | `boolean` | `false` | the count is not read yet: one block holds the count line's height, the meta waits with it. The host passes no `count` until its read has answered (a passed one is drawn) |
| `unread` | `boolean` | `false` | no count because the first read FAILED: the line's place stays held at its height, empty (no block, no meta), so the error state lands where the rows go and nothing above it moves |
| `meta` | `MetaLineItem[]` | none | the facts after the count ("2 open", "2 suggested"), a `TorMetaLine` pass-through |
| `back` | `{ label: string; to: RouteLocationRaw }` | none | "‹ Run report": a `RouterLink` leading the top row (the compare modes) |
| `live` | `boolean` | `false` | the one `TorLiveDot` (spring pulse) before the actions |
| `inset` | `'pane' \| 'edge' \| 'none'` | `'pane'` | the inset the rows carry: `pane`, the masters' 4 above, 12 at the sides, 8 below (meets the list rows' inset in a flush pane); `edge`, none at the sides, the block rhythm kept (a pane with a gutter of its own); `none`, no inset at all (a container that supplies the gutter and the spacing itself: a card's topic head) |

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

The title's size is the `size` prop's (openspec
unify-defects-runs-look, Q1 (a), RULED by the owner's word of
2026-12-07): `md`, the default, is the pane's own md/600 rule on both
levels; `xl` at level 1 reads TorPageHeader's own rule
(`--tor-text-xl` / 600 / `--tor-tracking-tight`, ONE line, an
ellipsis), so a Workspace member's head reads beside the List's h1 at
the same size — Defects', today the only host. Level 2 ignores it: an
h2 is never larger than the level-1 title. An EMPTY `title` renders no
title element at all: the count line and the top row stand alone (the
report's Defects tab, whose tab IS the title).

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
- **Below 1024, one wrapping row (level 1)** (openspec
  unify-defects-runs-anatomy, Q3): the h1 first, then the top row's
  parts at its right in their order (the back link, `nav`, the live
  dot, `actions`). The top row is one cluster there: when it does not
  fit beside the title it wraps under it, right-aligned (as
  `TorPageHeader`'s actions do), and the count line renders under that
  row, spanning its width. No separate icon-only row renders above the
  title on a phone. The DOM is one for both tiers (the rule is CSS), so
  the report, Cases, Defects and the three compare views move together;
  level 2 is unchanged.

## The actions are never cut

From 1024 up, a level-1 head's `actions` cluster keeps its full width
and ends inside the header's box, whatever `nav` holds (openspec
improve-run-view). When the top row has too little room, the `nav` side
gives way: a menu that cannot be clicked has no second door. Below 1024
the wrapping row is as above.

## The inset (`inset`)

The three postures the tree holds, each on the prop and never through a
host rule reaching into the primitive (the anatomy's closeout, from the
opus UI review of lane F: three hosts compensated the title row's 12px,
the extraction threshold):

- **`pane`** (the default): the masters' 4/12/8. The head of a flush
  pane whose list rows carry the same 12px (the report, Cases, the
  Case overview with its facts).
- **`edge`**: no inset at the sides, the 4 above and the 8 below kept.
  A pane with a gutter of its own, so the h2's first glyph and the body
  under it share one x (the Defects overview, which used to hang its
  head into the pane's gutter by that padding).
- **`none`**: no inset at all. A container that supplies the gutter and
  the spacing itself (a card's topic head: every Settings topic, the
  Preferences topic head, which used to zero the title row through
  `:deep`).

Both rules follow the compact block and are one class heavier, so they
hold at 640 and below too.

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
- **Don't**: cancel the head's inset with a `:deep` rule on
  `.tor-pane-header-titlerow` (or a negative margin on the header):
  pass `inset`.
