# testorama-design

The web UI design law + process. Goal: the UI is never "wrong" —
every change starts from a cited basis and ends verified by eyes.

## The law sources (in order)

1. DESIGN.md — tokens + visual truth; PRODUCT.md — product truth.
2. web/STYLEGUIDE.md (+ the /styleguide route) — the components +
   patterns inventory (as it lands).
3. The Allure parity skill — report/tree/icon surfaces (rule 8).
4. The design-system change's DESIGN.md — the rulings (the ladder,
   the motion system, the focus ring...).

## The process (every UI change, no exceptions)

1. **The design basis**: which ruling/token/pattern/component
   applies — CITED (DESIGN.md section, STYLEGUIDE heading, or the
   ruling doc). No basis = inventing = rejected at review.
2. **The reference oracles**: the run view for shells/master-detail/
   filters/rows; the vendored Allure report for report surfaces —
   match them by default; deliberate improvements are rulings
   (record the delta + why in the change's spec), never silent
   drift.
3. **Build on the tokens/components**: the .tor-* laws, the ui/
   primitives, the motion tokens. No raw values, no per-component
   focus rings/shadows/keyframes.
4. **Visual verification — mandatory, tiered** (the owner's ruling):
   glm-5.3-flash for did-it-render checks; sonnet for component
   layout/state checks; opus for surface audits (the glance test,
   both themes, desktop + 390). Screenshot evidence in the report —
   a UI lane without screenshots is not done.
5. **The pair evidence**: ours vs the oracle (same data where
   possible), before/after, both themes + 390 for mobile-affecting
   work; localStorage cleared; fresh timestamps checked.

## The copy laws (the short list)

No em-dash in UI copy (EMPTY_VALUE excepted); testrun/testcase
vocabulary; sentence case; status never color-alone; the 12px floor;
@media 640/1023 only; purposeful motion, reduced-motion respected.
