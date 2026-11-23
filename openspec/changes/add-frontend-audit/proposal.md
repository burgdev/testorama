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
  the org/admin pages) × {mobile 390px, tablet 820px, desktop
  1440px} × {light, dark} — THREE widths (DESIGN.md's three bands;
  the middle 641-1023 band is where panes become TorSheets and the
  compact-rung bugs live) — and the INTERACTIVE STATES: every
  dropdown/popover/menu/combobox OPEN (the INVENTORY CHECK: the
  sweep builds the trigger inventory from the source — every
  TorPopover/NSelect/TorToolbarMore/menu/TorSheet/dialog trigger
  keyed by data-testid — and the manifest FAILS when a found trigger
  is neither captured nor listed skipped-with-reason), the dialogs,
  the sheets (open at the middle width), the filters expanded, the
  toasts + tooltips, the mobile nav + bottom bar, the page states
  (empty/error/not-found/loading), the examples-huge scale cells
  (named per route), long-text/overflow fixtures (the
  uniform-overflow rule needs them), a ROLE dimension (admin vs
  non-admin for settings/org/admin), and focus-visible at 390px
  (hover is meaningless on touch — never captured there).
- The DEMO dataset provides the content (demo + examples-huge for
  the scale cells).
- glm (the implementation model, zai) writes the sweep scripts and
  generates the screenshots into `_work/audit/<run>/`.

### 2. THE REVIEW LOOP (sonnet reviews the screenshots)

THE MEASUREMENTS ARE THE SWEEP'S, NOT THE REVIEWER'S: the manifest
carries per-cell DOM measurements — smallest computed font-size,
interactive boxes under 44px at coarse pointer, axe color-contrast
in both themes, scrollWidth, dropdown panel width ÷ viewport — so
claude-sonnet-5-5 reviews MEASUREMENTS + screenshot for gestalt,
parity, overflow and the L1-L20 law ids (each cited explicitly),
never pixel-counts by eye. Findings land STRUCTURED (page, element,
law violated, measurement + screenshot evidence, file:line where
traceable) in the run's FINDINGS.md — routed through the pipeline
(each cluster specced as its fix change, never side-fixed).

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
- **HARMONIZATION SHIPS AS PER-CLUSTER FIX CHANGES** (never one
  cross-cutting pass): each cluster gets its own spec, zone map,
  code review, and the opus UI review; each merge carries
  before/after screenshot evidence at both themes and all three
  widths. THE LAW FILES (designSystemLaw.spec.ts + known/*.json)
  are owned by ONE audit lane at a time — the cluster specs extend
  them, never fork them.
- **THE FAIL-ABLE WAIVER (L21)**: a new law id in the design-system
  ratchet. THE DETECTOR (r3's ruling): a NEW scoped `<style>` block
  or a NEW scoped class OUTSIDE ui/ and the tokens (a per-file diff
  against the seeded empty list — the shrink-only ratchet catches
  additions), or a new .vue file outside ui/ whose name shadows an
  existing primitive. A new custom style/component without a
  recorded `design-law-ok L21: <why>` fails; the waiver count is
  exact in both directions (the existing mechanism,
  designSystemLaw.spec.ts:237-283); the list seeds empty. **Each L21
  waiver is a RULING that also updates the S7 closeout test's pinned
  waiver list (designSystemLaw.spec.ts:237-246 asserts exactly
  ['S6b L4=1'] today) — the pinned list and the ratchet stay owned
  by one lane at a time.**

### 5. THE DESIGN IMPROVEMENTS

When on it, improve the design — the aggregated findings + the
improvement proposals go to the UX DESIGNER (claude-opus-5-5) who
rules each (keep/change/defer) loading the lane-designer +
testorama-design + impeccable skills with DESIGN.md/PRODUCT.md as
references. THE RULINGS land in the run's RULINGS.md, each record:
finding id, the verdict, the why, the DESIGN.md/PRODUCT.md section
relied on. change → a spec'd fix change; defer → BLOCKED with the
wording; **escalate to the owner the rulings that change PRODUCT
TRUTH — the test: the ruling moves behavior, information
architecture, or vocabulary (anything a user does or reads
differently), not just how it looks).**

## Sequencing (the owner's rule)

"Run it when other tasks are done" — opens AFTER custom-patterns
lands (its task-9 UI follow-up + the shim deletions ride that
landing) and fix-mobile-parity-2 lands (S7 already landed at
36208baf + the shim repairs 48419a66/378bfce0; **the audit opens
only after the shims are deleted by the defects-zone landing** — the
inventory scan would otherwise count the shim files as triggers).
The unit specs EXTEND fix-mobile-parity-2's named spec files (the
fold composable, the badge grammar, TorStatusCount) after it lands —
never duplicate them. The sweep + suite then run as the standing
audit.

## Not changing

The product surfaces' behavior (this is look-and-feel + regression
harness); the parity grammar (the model); the owner's arbitration
(the designer rules, the owner owns the rulings that change product
truth).
