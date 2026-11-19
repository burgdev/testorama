# Report, defects, and filter UX: the owner's batch

## Why (the owner, 2026-11-19, on the live report pages; the six
## screenshots in _work/report-defects-ux/)

1. TREE LOADING: "It takes some time to load the tests list (left),
   which is okay, but then it also needs some time to render it and it
   'moves' around when already shown. I would prefer to show it when
   fully loaded, and then next to the Hierarchy selector buttons to
   Open the different levels: [Suites][Parent][Suite][Package]. When I
   click e.g. Suites it opens up to this level and marks Parent and
   Suite active."
2. TAB PERSISTENCE: "When I switch tabs (e.g. go to Meta and back) it
   rerenders the tree, it should stay as it is (there is something in
   vue for this). Same for Meta, when I collapse something it should
   stay (at least as long I have this test open)."
3. DEFECTS IN THE TEST VIEW: "Under Defects I see 2 suggestions... but
   I cannot click it to see the tests below or more details... I would
   like to see the same defect info as in the defect tab. I want
   without leaving the test confirm or add issue or so. But also on
   the left I want to see all test runs for this selected test. I also
   want to see a defect tab when I open a test, I would most time
   expect a defect for each test. If it is muted, confirmed or
   suggestion should be quickly visible as icon in the test view (like
   flaky). Should be a quick filter access."
4. DEFECT CONSISTENCY: "The defect color scheme does not match the
   other defects (suggestions are blue). Also use the same icons (make
   sure the defect selection is very similar)." "Defect is a very
   important feature but it needs to be easy to navigate and handle.
   Self intuitive. Not too overloaded or with 'more' menus for
   advanced users."
5. THE TWO LINKS: "Improve styling of the two links: All suggestions
   in Defects / This run in Defects (maybe as footer in the defect
   view)."
6. QUICK FILTERS -> REAL FILTERS: "When I select Failure or Failed,
   flaky and so on (quick filters) add them as proper filter into the
   filter input."
7. THE FILTER EDITOR: "When I in the filter click e.g. name it opens
   the name selector, but the current selected input should be
   prefilled... And in the filter I also want to be able to click the
   name itself which should make it editable (other filters might open
   e.g. the listview or date selection)."
8. THE +1 PILL AND THE OR BUG: "When I go out of the input filter it
   shows +1, but as you see it should have space to show all. And the
   filter I showed you does not match, but when I delete the first and
   have only name ~ is_ready then it shows something. Clearly the
   first should show something as well since it is ORed."
9. THE EXPORT DIALOG: "The export input field is not full width. When
   I open the help text in dialog view it is below the input box (only
   the help button dialog; the question mark button works). In dialog
   mode don't show the 'fullscreen' icon and question mark."
10. FILTER STRUCTURE: "How is order handled in the filter view? Could
    we handle grouping (brackets) as well? With drag and drop I like
    to move 'blocks' around in the filter."

## What Changes

The report view's tree loading (show-when-ready + the open-to-level
hierarchy rail), tab state persistence (KeepAlive + collapse memory),
the per-test defect surface (the same master-detail as the defects
tab, run history on the left, inline confirm/issue, the status icon in
the tree/test rows, quick filter), defect color/icon parity across
surfaces, the two defects links as a proper footer, quick-filter chips
as real filter tokens, the filter editor prefill + inline-editable
tokens, the +1 overflow fix + the OR-group matching bug, the export
dialog geometry, and the filter order/brackets/drag-blocks design
(item 10 may land as a spec'd follow-up if it outruns this change).
