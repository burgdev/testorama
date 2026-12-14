# Report v3: detail anatomy, history power, nav context, the compare view

## Why

The user's third hands-on round (6 screenshots attached; wording is law
per rule 7). Includes a major compare-view investment the user calls
"a new, unique feature I haven't seen in others".

## The items (verbatim requirements)

1. DETAIL META: Summary/Parameters/Links/Labels/Environment return as
   COLLAPSIBLE sections in the main test detail (Allure-style), open
   per default, "show more" when too many, SHOWN ONLY WHEN NON-EMPTY.
   The tab strip keeps ONLY icons+disable-state for the data tabs
   (History/Matrix/Retries/Metrics/Attachments) — the user "did not
   mean to change this tabs" beyond icons+disable.
2. LIST-VIEW TABS: the report's left pane (test list) gets tabs:
   Summary, Infos, Defects, Attachments (DROP the result tab — it is
   the header). Icons + counts. (The collapsible run-summary sections
   of v2 become these tabs.)
3. TRACEBACKS: clip long ones with "..."; the fullscreen/dialog and
   download buttons move to the MAIN title (not the traceback); when
   open, a "wrap lines" toggle indicating current wrap state.
4. LABEL CLICK POPUP: still not showing filter+copy — fix (v2's popup
   not wired for labels in the detail view, or the click target).
5. HISTORY MODE: drop the per-attempt labels; ADD a filter input using
   the SAME query/filter syntax as elsewhere; show DATES not just
   "n times ago". PROPERTIES/LABELS ARE USER-CHOSABLE (user round 2:
   "I want to chose which env/properties and/or labels I see.
   Different test runs can have different properties, but of course
   labels as well"): a PICKER over the UNION of labels+properties
   across the history's runs (different runs carry different keys —
   the union, not one run's set); the chosen subset renders per
   attempt; the chosen LABELS also become QUICK FILTER CHIPS (click
   platform=Elara → only Elara runs); the choice persists per user.
6. NAV CONTEXT: inside a report the breadcrumb shows it; a RUN
   DROPDOWN (like the project switcher) for quick run switching —
   showing status + history labels, with a quick filter.
7. LIVE ORDERING: changing test order does not update live (needs
   parent close/open) — fix the tree/list to re-sort on order change.
8. FLAT VIEW: show the full test ID/name as a small subtitle; retries
   collapse to the LAST attempt with a retry icon+count (check how
   Allure does this — mirror).
9. COMPARE VIEW (the big one — user: "I really like the compare view"):
   - Restyle to match the new report design
   - TWO MODES: the current direct-compare AND a one-to-one report
     view (left: the compare base, right: the current run — the
     standard report layout twice)
   - Quick access to select a different run (the same dropdown as the
     nav) + navbar updated accordingly
   - ATTACHMENT COMPARISON by kind: text → next-to-each-other OR diff
     (inline or side-by-side); images → next-to-each-other OR
     diff-with-slider OR overlap. Allure's viewer already supports
     some of this natively (image diff) — reuse; else custom compare
     components. Default = next-to-each-other.
   - DISCUSS WITH UX DESIGNER (Opus) for the design + research: does
     any other devops platform have a comparable feature?

## Tasks

- [ ] 1.1 Items 1+2: the detail-meta collapsibles + the list tabs (sweep of v2's tab work)
- [ ] 2.1 Item 3: traceback clip + title actions + wrap toggle
- [ ] 3.1 Item 4: the label popup fix
- [ ] 4.1 Item 5: history filter + dates + the properties-driven label chips
- [ ] 5.1 Item 6: breadcrumb + the run dropdown w/ labels+filter
- [ ] 6.1 Items 7+8: live ordering + flat subtitle/retry collapse (Allure-mirror)
- [ ] 7.1 Item 9: the compare view redesign (designer round FIRST, then implement)
- [ ] 8.1 Review (sonnet-5.5), fix round, commit, demo rebuild, archive
