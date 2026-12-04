# TorSection

The Detail's section blocks and the Settings family's sub-sections
(add-ui-page-anatomy, design 1 and 2): ONE heading case, an h3 at
`--tor-text-sm` / 600, sentence case, never uppercased in the source
(D7 retires the uppercase eyebrow cards; L32 reads the reach for
`text-transform: uppercase`).

## When to use it

A detail body's blocks (case detail: Description, Last 3 runs,
History; the defect overview: Lifecycle, Latest failure, Links), a
Settings topic's sub-sections (Settings' h3s as they are;
Preferences' row groups by a heading swap only: the rows keep their
grammar), a plot's title where a panel renders a heading
(`MetricHistoryPanel.vue`'s `.plot-title`).

## When NOT to use it

A pane's title is `TorPaneHeader`; a page's name is `TorPageHeader`.
A tab is not a section (the strip is the host's). The four compare
label files' uppercase labels are the pair anatomy's own (L32's
licensed set).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `title` | `string` | required | the heading, sentence case |
| `count` | `number \| { n: number; noun: string }` | none | a muted `.tor-nums` badge after the label: a bare figure, or "n noun" through `pluralize`; `0`, in either form, renders nothing |
| `card` | `boolean` | `false` | a card frame only where the section is a unit |

| Slot | Meaning |
|---|---|
| `aside` | the action, at the heading's right; the head wraps, so at a narrow width the aside drops under the heading, right-aligned, and the heading keeps its line |
| default | the body |

The root is a `<section>` named for assistive tech by its heading
(`aria-labelledby`); the host's attributes land on it.

## What it owns

- **The one heading case**: sm/600, sentence case, ellipsized on one
  line; no `text-transform` in the file.
- **The count badge**: the tabs' grammar (muted, a 1px chip border in
  `--tor-chip-border`, the control radius, no fill). `0` renders
  nothing: the stray "0" of "Last run, 0 with this defect" retires
  here (D14).
- **The head wraps**: the title takes its line first (it ellipsizes
  only when the line alone is too narrow) and the aside drops under it
  at a narrow width, right-aligned, a `--tor-space-1` row gap between
  them (the wrap rule `TorPageHeader` uses for its actions): a long
  heading never loses to its own badge and button.
- **The head's 28px floor is the aside's**: with an aside the head
  holds the control's height beside the heading (a 28px ghost button);
  a heading with no aside is its line alone, so a hint under a plain
  heading sits a line under it, not a control's height (the anatomy's
  closeout, from the opus UI review of lane F: the Preferences cards'
  hints sat about 16px under their headings).
- **The rule between sections**: a plain section after a plain one
  wears a 1px `--color-border-subtle` rule with `--tor-space-4` on
  both sides of it: every section that follows another carries
  `--tor-space-4` above it (the margin) and the ruled section the same
  again under the rule (the padding), so the rule sits centred. A
  card's frame is its own, and cards stack at the same `--tor-space-4`.
  A host stacks sections without a gap of its own.
- **The card frame** (`card`): the house frame, a 1px
  `--color-border-subtle` border, `--tor-radius-card`, the primary
  surface (`--tor-surface-card`), a `--tor-space-4` inset; only where
  the section is a unit (DESIGN.md: cards only when the grouping is
  the point).

## Do / don't

- **Do**: pass `count` and let `0` vanish; write the heading in
  sentence case in the source ("Description", "Last 3 runs").
- **Do**: keep Preferences' row grammar under a `TorSection` heading
  swap (the rows are the host's).
- **Don't**: uppercase the heading in the source or in a rule, type a
  count by hand after the label, or reach for `card` because a block
  looks plain.
