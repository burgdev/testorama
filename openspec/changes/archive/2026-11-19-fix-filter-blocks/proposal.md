# Filter blocks: bracket groups + drag-to-reorder

## Why (the owner, 2026-11-19, verbatim)

"How is order handled in the filter view? Could we handle grouping
(brackets) as well? With drag and drop I like to move 'blocks' around
in the filter."

The owner's closing word (2026-11-19): "Finish the open tasks" — this
designed follow-up goes.

## The design (already written, reviewed, amended)

openspec/changes/archive/2026-11-19-fix-report-defects-ux/
design-filter-structure.md — the reviewed+amended shape:

- The GroupChip body is FilterToken[][] (RECURSIVE chains): the only
  useful bracket is an OR inside an AND, (a,b);c; an AND-only body is
  a serialization no-op; "chains stay flat" holds at the top level
  only.
- The full consumer contract: toRsqlChains/fromRsqlChains,
  chainWirePart/resultsWire (the MIXED-CHAIN LAW applies recursively
  inside brackets), chipMatches/matchesSearch (recursive, nested OR
  evaluated), searchTokens, editFilter/replaceChips (the quick-filter
  agreement law survives brackets), statusSet, the saved-filter
  collapse.
- Pointer-drag + keyboard-move (WCAG 2.5.7), zero server change —
  the RSQL grammar is the oracle (internal/query + the query-language
  reference page).
- The order semantics line ships in the expand dialog footer.

## Capabilities

ui-shell: the filter expresses grouping (brackets) with
drag-and-drop block reordering, wired through every FilterToken
consumer recursively.
