# Proposal: fix-report-tab-hash — the report's tab rides the URL hash

## Why (the owner's report, verbatim)

> "When I got e.g. into a testrun ... it opens the last tab which was
> active, which i dont want. Usually I want to start in Tests, except I
> was in another tab, moved somewhere else with a link and use the back
> button (or browser back) .. Maybe use #hash for tabs? (so I can send
> it also to someone)"

## What is broken

The run-summary tab pick (Tests / Meta / Defects / Attachments) is a
per-project sessionStorage value (`tor.report.paneTab:<project>`).
Opening a run therefore lands on whatever tab an EARLIER run visit left
behind — exactly what the owner does not want. The owner's exception
("I was in another tab, moved somewhere else with a link and use the
back button") is impossible to honor with view state: only the URL
remembers what the viewer left.

## The change (hash as the single truth)

The tab moves into the URL HASH — the same precedent the report
already uses for test selection (the `#<resultId>` law):

1. **THE HASH CARRIES THE TAB.** Grammar (a `&`-joined extension of
   the existing `#<rid>` grammar; `encodeURIComponent` keeps `&`/`=`
   out of every result id, so the two compose):
   - `#<rid>` — that result selected, Tests tab (the legacy deep
     link, unchanged — every existing share link keeps its meaning)
   - `#tab=<key>` — that tab active, nothing selected
   - `#<rid>&tab=<key>` — both facts (a test opened from the Defects
     tab keeps the tab beside the selection)
2. **THE DEFAULT.** No tab hash → **Tests, always** (the owner's exact
   complaint: no session restore). The session-scoped paneTab pick is
   RETIRED (the key is never read again).
3. **THE BACK LAW.** A tab click (or the ARIA strip's arrow keys)
   PUSHES a history entry; browser Back pops to the previous tab;
   navigating away with a link and returning restores the URL
   as-pushed — the owner's exception handled naturally by the hash
   being part of the URL.
4. **SHAREABLE.** Sending someone `#tab=defects` opens that tab; the
   composed `#<rid>&tab=<key>` re-opens the exact posture (test
   selected under a tab) after a reload.
5. **THE FRESH-RUN META LAW STAYS** (fix-meta-tab): a zero-results run
   still auto-opens Meta — as the NO-hash default, never a hash write
   (an automatic default is not a navigation). Results landing flip
   the default back to Tests once, exactly as before; a tab param in
   the URL outranks the law from then on (the explicit pick wins, so
   clicking Tests on a fresh run pins Tests as `#tab=tests`).
6. **THE COMPACT SHEET PATH** shares the same strip (`paneTab`), so
   the tab law holds at every tier — a `#tab=` hash never opens the
   detail sheet (only a `#<rid>` does).

The legacy `?layout=single#…` redirect (ReportRedirectView) learns the
grammar too: it maps onto the chrome-free external view only when the
hash carries a real rid, else it keeps the hash on the report route.
