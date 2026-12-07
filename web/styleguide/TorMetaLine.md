# TorMetaLine

The fact line — "·"-separated facts with a separator ONLY between two
present items. The dangling-"·" bug (a separator left next to a dropped
fact) is impossible through this component.

## When to use it

Every fact strip: row meta ("api · 12 · 2m ago"), card facts, header
subtitles. The separator is a mid-dot at `text-muted` with 6px of space
on each side.

## When NOT to use it

A typed "·" in a template is a violation of the copy law — if the
line is facts, it goes through here.

## The API

| Prop | Type | Meaning |
|---|---|---|
| `items` | `Array<string \| number \| null \| undefined \| false \| { key: string }>` | the facts, in order; `false`/`null`/`undefined`/`''` drop silently; `{ key }` is a RICH item |

| Slot | Props | Meaning |
|---|---|---|
| `item` | `{ item, index }` | what a `{ key }` item renders (a status pill, a strip of dots), inside the item's span, between the same separators |

An all-absent list renders nothing at all.

## The break law (openspec unify-defects-runs-look, design 7)

The separator rides INSIDE the item it FOLLOWS (`.tor-meta-fact` holds the
item, `.tor-meta-item`, and its dot) and the `wbr` comes AFTER that span. The
line wraps between facts, so a wrapped line NEVER STARTS with a separator (it
may END on one) and the last item carries none. This reverses anatomy lane
F's ruling (a `wbr` before every separator, a wrapped line starting with its
dot, which read as a stray bullet). A host that hides an item hides its
`.tor-meta-fact`, taking its separator with it (`.tor-meta-fact:has(.x)`):
never the content alone, which would leave two dots side by side.

## Do / don't

- **Do**: pass the raw facts with their holes — the component drops
  them; do not pre-filter with template `v-if`s.
- **Don't**: join with `join(' · ')` or type the separator in markup;
  numbers should be pre-formatted (counts via `toLocaleString`).

## `.tor-empty-note` (the T1 companion)

The muted one-line "nothing here" / "still loading" INSIDE a panel —
the rung BELOW a page state in the ladder
(`TorResourceState > TorErrorState > TorSkeleton > TorEmptyState >
.tor-empty-note`): it never carries an action and never centers itself
in a pane. Copy: "Loading…" with the ellipsis character; an empty note
says what is absent ("No links yet").
