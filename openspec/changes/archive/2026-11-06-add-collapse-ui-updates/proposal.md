# Add collapse UI updates

## Why

Two ledgered collapse-surface follow-ups (openspec/FOLLOWUPS.md, Web
plane) are real UX/a11y gaps the user has now asked for directly:

1. **CollapsibleSection fold-a11y** — C2 (report-v3 restyle) fixed the
   closed-fold focusability flaw in CompareSection's own folds:
   closed folds get `visibility: hidden` + `inert` (keep geometry, kill
   focusability + AT reachability). CollapsibleSection — the generic
   fold component used for the report left pane and run-summary
   surfaces (via CompareSection) — has NEITHER. Keyboard users can tab
   into closed folds' contents and screen readers announce them.
2. **Nav-collapse placement** — the collapse toggle sits at the bottom
   of the nav, below the items + separator. User ruling: it goes
   NEXT-TO-LOGO, before the Projects link (top of nav), the standard
   sidebar-collapse position.

## What changes

### 1. CollapsibleSection fold-a11y (parity with C2)

- Closed fold content: `visibility: hidden` + `inert` attribute —
  exactly the pattern CompareSection's own folds already use. NOT
  `display: none` (the C2 disclosure grammar keeps geometry so the
  page doesn't jump on open).
- The toggle button keeps `aria-expanded`; the content region keeps
  its region semantics and labelling.
- Any consumer relying on closed-fold content being reachable (none
  known) is updated.

### 2. Nav-collapse placement (user ruling: next-to-logo)

- The collapse-toggle moves from the bottom of the nav to the top
  region, next-to-logo, BEFORE the Projects link.
- Keeps everything that already works: `nav_collapsed` user-pref
  persistence, `aria-expanded`, `data-testid="nav-collapse-toggle"`,
  the `mini-nav` shell class, mini-mode icon flip
  (chevron-down ↔ chevron-right), tooltips.
- The bottom slot is removed (one toggle, one place).

## User requirements (verbatim ledger lines)

- "CollapsibleSection fold-a11y: the same closed-fold focusability
  flaw C2 fixed in CompareSection (visibility:hidden + inert) —
  CollapsibleSection has neither (the report left pane + run summary
  surfaces)"
- "Nav-collapse placement: user prefers next-to-logo before Projects"

## Out of scope

- The em-dash sweep (separate ruling, still awaiting the user's
  glyph decision)
- Any change to CompareSection's own (already-correct) folds
- Nav item ordering beyond inserting the toggle at the top

## Zone

web/src/components/report/CollapsibleSection.vue,
web/src/App.vue, web/src/components/report/CompareSection.vue (only if
consumer adjustments are needed), web/tests/. NOT: FilterBuilder,
caseFields, rsql, analytics, settings components.
