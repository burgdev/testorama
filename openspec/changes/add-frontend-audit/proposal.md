# The frontend audit harness: the full-matrix sweep, the sonnet review loop, the standing suite, the harmonization

## Why (the owner, 2026-11-23, verbatim)

"Can we find all this issue? Run a big frontend review, mobile,
desktop, light and dark. All pages, all dropdowns, settings and so
on. Create a testsuite just for this. Claude sonnet shoulr review the
screenshots (glm creates it).. opus should review test suite before
it runs.

Keep working on harmonize look and feel. Combine css style and
compints whener possible. As little custom as possible.

When you on it try also to improve design. If unsure ask ux designer.
Run it when other tasks are done .."

The four mobile reports (fix-mobile-parity-2) proved the class: a
73px dropdown, icon-only status pills, a summed-not-split badge, a
missing fold — none caught by any existing gate. The owner wants the
class found SYSTEMATICALLY (every page × viewport × theme, every
dropdown and overlay state), a STANDING suite so it stays fixed, and
the look-and-feel HARMONIZED (combined styles/components, minimal
custom) with design improvements arbitrated by the ux designer.

## What changes

### 1. THE SWEEP (glm creates)

The full-matrix screenshot sweep extends `scripts/screenshot-sweep.mjs`
+ the journey harness into a FIRST-CLASS recipe (`just audit-frontend`):
- THE MATRIX: every route in the inventory (routes.ts + the hidden
  surfaces: /_styleguide, /preferences, settings, storage, spaces,
  the org/admin pages) × {mobile 390px, desktop 1440px} × {light,
  dark} — and the INTERACTIVE STATES: every dropdown/popover/menu/
  combobox OPEN, the dialogs (confirm/create/import), the sheets,
  the filters expanded, hover+focus rings on the primaries.
- The DEMO dataset provides the content (demo + examples-huge for
  the scale cells).
- glm (the implementation model, zai) writes the sweep scripts and
  generates the screenshots into `_work/audit/<run>/`.

### 2. THE REVIEW LOOP (sonnet reviews the screenshots)

Per batch, claude-sonnet-5-5 reviews each screenshot against the
laws: DESIGN.md's tokens, the 12px floor, touch targets ≥ 44px,
status never color-alone, contrast pairs in BOTH themes, uniform
overflow (never mixed wrap/ellipsis), the count-never-drops rule,
dropdown min-widths, focus-visible everywhere, the parity grammar.
Findings land STRUCTURED (page, element, law violated, screenshot
evidence, file:line where traceable) in the run's FINDINGS.md —
routed through the pipeline (each cluster specced as its fix change,
never side-fixed).

### 3. THE STANDING SUITE (opus reviews it BEFORE it runs)

The suite that pins the found invariants so they stay fixed:
- The unit specs: the responsive-ladder figure law, the dropdown
  width laws, the badge grammar, the fold composable, the overflow
  uniformity — vitest, in `just check`.
- The e2e journeys: the matrix cells that regression-matter
  (dropdown open at 390px asserts ≥ 90vw panel; the pills at the
  compact rung; the dark-theme contrast pairs) — Playwright, in the
  journey tier.
- axe-core (already in S2) extended to the matrix cells.
- **THE GATE (the owner's rule): opus reviews the SUITE — its
  coverage vs the audit's findings, its strength (can each spec
  actually fail?), its runtime budget — BEFORE the suite's first
  run lands in the gates.**

### 4. THE HARMONIZATION

The consolidation directive made standing law: combine CSS styles
and components wherever possible, as little custom as possible —
- The audit's duplicate-style findings (same visual, two spellings)
  merge into tokens/shared classes; near-identical components merge
  (one primitive, variants by prop — never forks).
- The design-law ratchet gains the harmonization lens: a NEW custom
  style/component needs a recorded why (the waiver grammar), the
  default is the existing primitive.
- S7's relocation is the foundation (ui/ owns the primitives); this
  pass continues it into the views' local styles.

### 5. THE DESIGN IMPROVEMENTS

When on it, improve the design — the aggregated findings + the
improvement proposals go to the UX DESIGNER (claude-opus-5-5) who
rules each (keep/change/defer) with the impeccable skill +
DESIGN.md/PRODUCT.md as references; the rulings land recorded (the
parity precedent: deliberate improvements are rulings, never silent
drift).

## Sequencing (the owner's rule)

"Run it when other tasks are done" — opens AFTER custom-patterns,
S7, and fix-mobile-parity-2 land (the lanes currently running or
queued). The sweep + suite then run as the standing audit.

## Not changing

The product surfaces' behavior (this is look-and-feel + regression
harness); the parity grammar (the model); the owner's arbitration
(the designer rules, the owner owns the rulings that change product
truth).
