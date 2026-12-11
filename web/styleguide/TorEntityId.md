# TorEntityId

One component for every entity id a reader sees — the flagship of the
design system (AGENTS.md rule 9: display prefix + the LAST 7 body
chars, uppercased, the full id in `title`). An id with an ellipsis is
a broken id: never truncated, never ellipsized, never front-cut.

## When to use it

Every DOM context that renders an entity id — rows, headers, meta
lines, cards, dialogs. Text-only contexts (toasts, aria-labels, chart
axes, `<option>` labels) call `shortId(kind, id)` from `lib/entityId.ts`
directly.

## When NOT to use it

Sessions and tokens are not entities (they are credentials — S6b
removes their ids from MySessions/MyTokens entirely). Do not hand-build
short forms, do not slice ids (L2 makes front cuts impossible to land).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `kind` | `EntityKind` | required | `run` `result` `defect` `suggestion` `case` `caseRevision` `link` |
| `id` | `string` | required | the FULL wire id |
| `action` | `'none' \| 'link' \| 'copy' \| 'card'` | `'none'` | exactly ONE action — never booleans |
| `to` | `RouteLocationRaw` | — | required for `action="link"` (a named route) |
| `state` | `string` | — | wire state hint that tones the glyph (defect states, run verdicts) |
| `glyph` | `boolean` | `false` | the leading entity icon (bug for defect, play for run…) |
| `variant` | `'text' \| 'chip'` | `'text'` | inline in sentences · the 18px badge for rows/headers |

`action="card"` opens the entity card (S3) — hover preview on mouse
pointers only (per EVENT, never a `(hover: hover)` query), click/tap
pins. Without the `ENTITY_CARDS` provider the card degrades to copy.

## Rendering law

- `.tor-mono .tor-nums`, nowrap, `--tor-text-min` (ids are content —
  readers cite them); the root `.tor-eid` reads `--color-text-muted`.
- **Two-tone**: the prefix (`RUN-`) muted, the 7-char tail in primary
  ink — the tail is the only part that distinguishes one id from
  another. THE ROOT CARRIES THE PREFIX'S INK: the prefix span declares
  no colour of its own (it inherits the root's), so a fill that reaches
  an id steps the prefix THROUGH ITS ROOT, to `--color-text-secondary`,
  in the fill's OWN file — `.the-fill .tor-eid`, the G5 step-up shape
  (`fix-entity-id-prefix-on-fill`; design-system, "An entity id's prefix
  steps on every fill that reaches it"). Never a colour on the root from
  a host (the root's tier is the primitive's alone), never `:deep()`,
  never a host's class in the primitive. The interactive chip's own two
  fills pair their ink in the same rule and keep the chip's opaque
  ground under the tint (a `background-image` layer), so their pair is
  the same on every surface. On those two fills the chip's TAIL keeps
  the primary tier (the link-coloured tail is the hover affordance of
  the ids that paint no fill of their own: the text and link modes;
  `fix-contrast-sites-3`), and the interactive chip computes the same
  `padding: 0 5px` as the plain one (the interactive reset's zero is
  outranked by the chip's rest rule: the same change). The interactive
  reset declares no `font` shorthand (`font-weight: inherit` alone): the
  face is the grammar's on every mode — the family by `.tor-mono`, the
  size and the line by the root, JetBrains Mono 12 / 12
  (`fix-narrow-tier-overflow`).
- `title` is always the FULL id; interactive ids title
  `${noun} ${id}` plus the action hint.
- The chip: 18px height, control radius, 1px subtle border, padding
  0 5px, gap 3px; interactive chips get a 24px hit area via a -3px
  `::before` inset (**44px on coarse pointers**), without growing the
  row.
- Passthrough: a foreign or malformed id renders the raw string as
  plain mono text — no chip, no card, no copy-as-badge, a dev warning.
  **Never a fake badge.**

## Do / don't

- **Do**: `<TorEntityId kind="run" :id="row.testrunId" />` — delete the
  local `.-id` class when you adopt it.
- **Do**: in a row that navigates, `action="none"` — the row is the
  link; the component warns in dev if a copy/card id sits inside an
  `<a>`.
- **Don't**: two actions on one id ("link and card") — the card
  CONTAINS the other actions; touch has no hover to tell them apart.
- **Don't**: `name || id.slice(0, 10)` fallbacks — `name || shortId(kind, id)`.
- **Don't**: write `RUN-${...}` by hand (L1) or format ids outside
  `lib/entityId.ts`.

The testid scheme is `entity-id-<kind>-<id>` (the defect testid
aliases ride S3).
