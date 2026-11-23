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
| `items` | `Array<string \| number \| null \| undefined \| false>` | the facts, in order; `false`/`null`/`undefined`/`''` drop silently |

An all-absent list renders nothing at all.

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
