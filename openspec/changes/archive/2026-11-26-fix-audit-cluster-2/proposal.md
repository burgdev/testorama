# The audit's second fix cluster: the ruled changes (S-C3 R0 family, S-C7, the non-escalated improvements)

## Why (the owner's harmonization directive + the designer's rulings)

The designer's rulings (add-frontend-audit/RULINGS.md) ruled every
remaining candidate; this cluster executes the change-verdicts that
need no owner escalation (E1-E3 wait on the owner's word).

## The cluster

- S-C3 / R0-a: THE MUTED-ON-FILL LAW — muted text only on the four
  surface colors; on any fill, text steps to secondary and quiet
  comes from weight. A gated test in designSystemLaw.spec.ts.
- S-C3 / R0-b: no opacity-on-text (the em{opacity:.7} hints die).
- S-C3 / R0-c: the muted nudge (light #596463, dark #a2afae) —
  clears the embedded viewer's item #1 (our brand.css, not upstream).
- S-C3 / R0-d: dark nav-item-text-active spring-500→spring-400
  (4.34→5.13, clears #9 + the compare matrix's base mark).
- S-C3 / #7 THE HEX-FALLBACK BUG: var(--color-status-failed, #c0392b)
  references a nonexistent token — three sites (ConnectionDataSection
  ×2, ProfilePasswordSection) render raw hex in both themes; the pin
  against hex fallbacks in var() lands.
- S-C7: the bars plot role=img→role=group (the focusable bar links
  hidden from screen readers was a real defect); the sparkline keeps
  role=img; E3's tab-stop model stays escalated.
- IMPROVEMENT 1: the control-fill hue rebinding (Allure's blue-grey
  on teal-grey panes → a brightness-matched neutral; Naive's theme
  overrides included; luminance held within 0.005 (no contrast tier moves)).
- IMPROVEMENT 2: the compact chart axes — labels never rotate ≤640;
  the plot keeps ≥60% of the widget height.
- IMPROVEMENT 3: the one inline-form component (the notification +
  milestone forms' duplicate styles merged; clears #11).
- The mechanical ride-alongs: the err-lane separator
  (TestRunReportView:3356), "back"→"Back" (:3169), the remaining
  copy nits from the rulings.

## Not in this cluster

E1 (the report toolbar fold), E2 (the board name tripling), E3 (the
plot tab stop) — escalated to the owner; the viewer's two unlabelled
layout toggles — BLOCKED upstream with the wording.

## The oracle

The axe contrast cells re-measured clean (ours; the viewer's #1
clears via R0-c); the R0 law gated; the before/after evidence at
both themes × three widths; the suite extends per the fix-candidates
rule.
