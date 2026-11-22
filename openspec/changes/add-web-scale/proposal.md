# Web scale: virtual lists, true totals, scroll loading, icons

## Why (the owner's report, 2026-11-22, verbatim)

"Load on scroll. Show actual numbers in the status, like on testrun.
Is it not possible to load it virtual, maybe even all?
Same for flat test runs. In hierarchy runs i can open all with 10000,
not an issue..
Also for the status quick filter and testrunsteps use the icons, not
capital letters."

Context: the case view against examples-huge's 10,000 cases (screenshot
analysis): 200-of-10,000 paged behind a Load-more button; the status
counts row sums the LOADED window (F20+B9+P160+S11=200) while the run
view shows server-true totals; the quick-filter/counts row and the
steps use T/F/B/P/S capital letters (the mobile report pass's law)
where the run view's own family uses icon shapes. The owner confirms the
hierarchy runs view opens 10,000 with ALL (or almost all) groups
UNCOLLAPSED without issue ("I uncollapsed all, or almost all") — the
DOM handles the full expanded tree, so the flat lists' 200-item
paging is pure conservatism; virtualized (or even fully rendered,
matching the tree's demonstrated envelope) load-all is the goal.

## What Changes

1. THE CASE LIST VIRTUALIZED: windowed rendering for the flat list (a
   virtual list util or the established pattern); with virtualization,
   FETCH ALL cases in one paginated walk at first load (the /resolve
   batch API) — no Load-more button, the scrollbar is the interface;
   infinite-scroll fetching during the walk if the walk must chunk.
2. THE FLAT RUNS LIST: the same treatment (windowed render + load-all
   walk). The hierarchy/grouped runs view already scales — untouched.
3. TRUE STATUS TOTALS: the case view's counts row reads SERVER-SIDE
   totals for the whole match set (like the run view's counters — a
   counts endpoint/facet), not the loaded-window sums; the "N of M"
   honesty moves to the meta line during the load walk only.
4. ICONS, NOT CAPITAL LETTERS: the status quick-filter row and the
   test-run steps wear the run view's icon shapes (the TreeItemIcon /
   status-icon vocabulary), not T/F/B/P/S letters. The mobile report
   pass's letter law is superseded ON THESE SURFACES by this ruling
   (the owner, 2026-11-22). The list rows keep the run view's row
   anatomy (shape + text, never color alone).
5. PERF PROOF: 10,000 rows on the demo data — the case list and the
   flat runs list render and scroll at 60fps (the journey perf probe
   at 4x throttle), first-meaningful-list under the existing budgets.

## The oracle

The demo's examples-huge project (10k cases): both lists open all
rows; the counts row shows the true totals (sum = 10,000 when
unfiltered); the perf probe green; screenshot pairs letters→icons.
