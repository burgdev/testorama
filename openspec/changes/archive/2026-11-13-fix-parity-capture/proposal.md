# Proposal: fix-parity-capture (the awesome-selected pair must prove selection)

## Why (recorded debt + owner mandate)

> "Anything else u can do? Work on it. Self improve the app"

The parity harness's recorded gap: the awesome-tree selections rely on
a best-effort `getByText` click with silent catches — when it misses,
the awesome-selected pair captures an UNSELECTED tree and the evidence
silently weakens.

## The work

web/tests/journey/parity-capture.mjs:

1. Make the awesome selection deterministic: locate the tree row by
   the awesome report's own component semantics (not a blind text
   match — scope to the tree pane's row elements)
2. PROVE the selection happened before the screenshot: wait for the
   detail pane to render for the chosen node (the awesome detail
   surface), and FAIL LOUDLY (throw, not catch) when it does not — a
   silent unselected pair is worse than a red chore
3. Apply the same prove-or-fail law to OUR selected views (the
   tree-node testid path already works; add the detail-rendered wait)
4. The expandSuite fallback stays (the v3 history leaf) but its clicks
   must verify the row actually expanded

## Gates

- `just parity-capture` runs end-to-end; every *-selected pair shows
  the selected state; no silent skips
- No vitest suite changes (this is a journey script)

## Zone

web/tests/journey/parity-capture.mjs only (justfile only if a knob is
genuinely needed).
