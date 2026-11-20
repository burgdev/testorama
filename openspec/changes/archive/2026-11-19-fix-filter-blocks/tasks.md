# Tasks

- [x] 1. THE MODEL: FilterToken gains the group variant (body
      FilterToken[][]); fromRsqlChains parses brackets; toRsqlChains
      emits them; the round-trip is identity-pinned (landed a5c9200a)
- [x] 2. THE CONSUMERS: every isChip(t) site recursive (the list in
      the design doc) — the matcher (nested OR), the wire (the
      mixed-chain law recursive), searchTokens, editFilter/
      replaceChips, statusSet, the saved-filter collapse (landed a5c9200a)
- [x] 3. THE UI: the group chip renders (bracket affordance, depth
      cap), pointer-drag moves blocks, keyboard-move (WCAG 2.5.7),
      the drop targets honest, reduced motion (landed a5c9200a)
- [x] 4. THE AGREEMENT: quick filters + typed search still compose
      with groups (the agreement law); the dialog footer's order
      line stays true (landed a5c9200a)
- [x] 5. Gates: vitest red-first (the round-trip, the recursive
      matcher, the recursive wire, drag/keyboard behavior), typecheck,
      lint, the copy laws, the demo DOM-verified (landed a5c9200a)
