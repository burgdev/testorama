# Case view parity: the run experience's shell, not a cousin

## Why (the owner's verdict, 2026-11-21, verbatim)

"Did opus review the test case redesign? It is not good. Should
have same style as test run view. Overview when nothing is
selected, exact the same splitter (use component or at least same
css). Tests only on the left (more or less exact the same). Also
filters and stuff (maybe different ones?)"

PROCESS FINDING (honest): the case view got the CODE review (seven
fixes) but NOT the opus UX pass — a pipeline-law violation for UX
work (the law: UX work additionally gets the opus UX review). The
shell divergence the owner caught is exactly what that review
existed to catch. This change ships WITH the opus UX review, no
exceptions.

## What Changes

1. THE SHELL = THE RUN SHELL: CasesView's master-detail reuses the
   report view's structure — the SAME SplitDivider component
   (web/src/components/report/SplitDivider.vue), the same pane
   proportions/collapse behavior/CSS classes; not a lookalike.
2. OVERVIEW WHEN NOTHING SELECTED: an empty-selection state in the
   run view's style (the summary cards/layout language), not a
   blank pane.
3. TESTS ON THE LEFT, EXACTLY: the left pane is the case's
   occurrences/results list in the run view's row anatomy (status
   icon, name, the two-line law, the row-on selection law).
4. FILTERS: the report view's filter bar patterns (the same
   components/behaviour — touch-scroll law, saved filters where it
   makes sense) with CASE-appropriate fields (status, testrun,
   branch/space, time window, flaky) — "maybe different ones",
   same style.
5. THE OPUS UX REVIEW of the delivered surface (screenshots vs the
   run view side-by-side) — fix-first, then land.

## Not changing

The six right-pane tabs' CONTENT (description/comments/etc. —
landed law), the resolver, the API. The mobile-fixes lane owns the
comment-thread row layout + TorMarkdownEditor — that zone stays
theirs (coordinate, don't collide).

## The oracle

Side-by-side screenshots (case view vs run view, desktop + 390dp):
the splitter, the overview state, the left rows, the filter bar —
indistinguishable at a glance; vitest + the parity gates.
