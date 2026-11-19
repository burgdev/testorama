# Filter structure: order, brackets, drag blocks — the design (task 8)

Task 8 of this change asks for three things the owner named in ask 10:
"How is order handled in the filter view? Could we handle grouping
(brackets) as well? With drag and drop I like to move 'blocks' around
in the filter."

Delivered in this change: the ORDER semantics are documented in the UI
(the expand dialog's footer line: "AND (;) binds tighter than OR (,);
parentheses group") and in the existing help dialog's operator table.
The brackets + drag-blocks builder is DESIGNED here and proposed as a
follow-up change; this task returns BLOCKED-with-design per tasks.md.

## The grammar (the parity oracle)

The server grammar is the oracle: `docs/reference/query-language.md`
today, `docs-site/docs/reference/query-language.md` once the docs
migration lane lands (same content, new home), implemented by
`internal/query`:

```
expr    := andExpr (',' andExpr)*     OR binds loosest
andExpr := pred (';' pred)*           AND binds tighter
pred    := field op value | '(' expr ')'   parens group
```

The client model (`web/src/lib/rsql.ts`) already mirrors the top two
levels: `fromRsqlChains` parses a filter into OR-chains of AND-terms,
where a term is a structured chip or a raw token. Parenthesized groups
survive today as RAW tokens (kept verbatim; the server is the parser of
record). Brackets as first-class UI objects require upgrading the model
one level: a term can be a GROUP `{ terms, children }` recursively.

> AMENDED (fix round 6): the body of a bracket must itself be
> OR-CHAINS, not one AND-chain — the only bracket the grammar ever
> needs is an OR inside an AND (`(a,b);c`); an AND-only bracket
> (`(a;b)`) is a no-op the serializer would unwrap. The model and
> every consequence below are corrected accordingly.

## 1. Order semantics (answered, shipped)

Left-to-right evaluation does not exist as such: precedence is fixed
(AND tighter than OR), order only matters for display and for the
drag-reorder. The UI states this in the expand dialog footer and in the
help dialog; no further work.

## 2. Bracket grouping (the model change)

**Model**: extend `FilterToken` with a recursive variant. THE BODY IS
OR-CHAINS (`FilterToken[][]`) — a bracket's purpose is to bind a
comma-OR under the surrounding AND precedence (`(a,b);c`); an AND-only
body would be redundant. "Chains stay flat" holds only at the TOP
level: inside a bracket, nesting recurses.

```ts
export interface GroupChip {
  group: FilterToken[][]  // OR-chains (the bracket's body): a,b inside (a,b);c
}
export type FilterToken = Chip | RawChip | GroupChip
```

- `splitTopLevel` already respects parens/quotes; parsing a
  parenthesized span recursively produces a GroupChip whose body is
  itself parsed with the same chains parser.
- `toRsqlChains` serializes a GroupChip back as
  `(chain1,chain2,…)` — its inner chains join with ',' exactly like
  the top level.

**EVERY CHAIN CONSUMER BECOMES RECURSIVE** (the consequence list the
original draft missed — matcher and wire above all, tying into fix 1
of this change's fix round):

- `toRsqlChains` / `fromRsqlChains` (`web/src/lib/rsql.ts`) — parse
  and serialize both directions.
- `chainWirePart` + `resultsWire` (`TestRunReportView.vue`): a
  GroupChip's wire part is the OR-join of its inner chains' wire
  parts, wrapped in parens — and the MIXED-CHAIN LAW applies
  recursively: any unexpressible inner chain makes the WHOLE wire
  drop to '' (the superset law).
- `chipMatches` + `matchesSearch` (`TestRunReportView.vue`): a
  GroupChip matches when ANY inner chain fully matches (a recursive
  `chains.some(chain.every(...))`).
- `searchTokens` (`TestRunReportView.vue`): word/tag/message buckets
  recurse into group bodies (an OR'd name inside a bracket still
  feeds the menu's active states).
- `editFilter` + `replaceChips` (`TestRunReportView.vue`): status
  writes must find/remove status chips INSIDE groups too (the
  quick-filter agreement law survives brackets).
- `statusSet` derivation (`TestRunReportView.vue`): reads chips at
  every nesting depth.
- The saved-filter collapse (`coverOf`/`filterContains`, TorFilter):
  normalize via `toRsqlChains` already; grouping round-trips through
  the same serializer, so named tokens keep working.
- TorFilter's `items`/`gaps` segmentation + the +N overflow: a
  GroupChip is ONE item; its inner lane renders the body.

**UI**: a GroupChip renders as its own bracketed BLOCK: a container chip
row with an inner token lane (the same token components, indented),
rounded border, and a drag handle. Selection/click semantics identical
to plain tokens. The +N overflow treats a GroupChip as one item.

**Edit operations** (all already exist for plain terms; each needs a
group-aware path): remove, toggle connector (and/or) before/after the
group, "wrap in brackets" on a multi-term selection, "ungroup"
(ungrouping a multi-chain body splits at the top level — the drag
preview shows the RSQL change before it lands).

**Validation guard**: `coverOf`/`filterContains` (saved-filter collapse)
normalize via `toRsqlChains` already; grouping round-trips through the
same serializer, so named tokens keep working.

## 3. Drag-to-move blocks (the interaction)

HTML5 drag-and-drop is keyboard-dead; the app's own lists use pointer
capture (SplitDivider, the dashboard grid). The filter is a single-line
bar at rest with an editing overlay while focused — drag happens in the
editing overlay (block layout) and in the expand dialog (block layout),
never in the one-line bar.

**Mechanics** (pointer events, matching SplitDivider's pattern):
- Every token/block renders a drag handle (visible on hover/focus,
  always in the a11y tree).
- Pointerdown on a handle: lift the term into a "ghost" (opacity 40%,
  the block keeps its slot), capture the pointer, compute drop targets
  from the token lane's DOM rects (gaps between terms + chain
  boundaries).
- Drop targets: BEFORE/AFTER any term (an AND move inside a chain) and
  BETWEEN CHAINS (an OR move — the drop zone between chain N's last
  term and chain N+1's first). Groups accept INTO (append into the
  bracket) and BESIDE (sibling).
- Keyboard twin (WCAG 2.5.7 drag movements law): focus a handle,
  Space/Enter arms it; ←/→ move before/after siblings; ↑/↓ cross chain
  boundaries (OR moves); Escape cancels; a roving announcement region
  reads "name <op> <value>, position k of n, inside/outside bracket".
- Motion: 120ms ease-out-quart translate for the re-slot (never layout
  properties: transform only), suppressed under reduced motion.

**Semantics note (honest)**: moving a term across a bracket boundary
changes the query's meaning; the drag preview shows the live RSQL
(small mono line under the bar) so the consequence is visible before
drop. `?filter=` in the URL stays the truth (the bar re-renders from
it on load).

## 4. Where it lands

- `web/src/lib/rsql.ts`: GroupChip parse/serialize (the only shared
  model change; spec: extend `tests/rsql.spec.ts` round-trips).
- `web/src/components/filter/TorFilter.vue`: the block rendering,
  drag/keyboard move, wrap/ungroup.
- `web/src/components/filter/TorFilterPicker.vue`: unchanged (a group
  is authored by wrapping, not by the picker).
- Server: NO change (the grammar already carries parens; the wire
  format is unchanged).

## 5. Why not in this change

This lane's budget went to the owner's priorities (the per-test defect
surface, tree loading/persistence, the filter bugs). The drag builder
is a self-contained follow-up: the model change is small, but the
interaction surface (drag + keyboard + the +N overflow + saved-filter
collapse + expert-mode sync) is a full lane of its own with its own
test battery (the torFilter spec family). Proposing it as
`fix-filter-blocks` after this change archives.
