# The report's Defects tab: the picker composition, honest loading, the test-open timing

## Why (the owner, 2026-11-18, verbatim)

1. "Defect view in a test does not work as expected, once I open a
   test run it does not change anymore when I click on another defect.
   I see the issue, a test opens over the defect test list, which is
   not really clear that I need to close it again. Maybe open test in
   a dialog, or maybe better a dropdown on the left page with the
   defect where the tests are shown, a click opens then the test on
   the right .."
2. "It always takes some time until I see the defects, show proper
   loading/progress during this time (at other places probably as
   well)"
3. "Test loading can also take long, can this be improved, maybe
   faster or at least show better loading .. (improve design)"

The 9f2219d Defects tab put the defect rows left and the picked
defect's tests RIGHT; a test click then replaced the right pane with
the detail, so the test list vanished under it — switching defects
looked dead until the test was closed (report 1). The tab's feeds
render blank pauses (plain text or nothing) while they land (report
2), and the test detail's fetch shows a lone text line (report 3).

## What Changes

1. THE PICKER COMPOSITION (the owner's own second option): the left
   pane becomes a defect PICKER (a combobox listing the run's defects)
   with the picked defect's tests listed below it; a test click opens
   the detail on the RIGHT pane (the master-detail is never covered —
   switching defects always switches the test list). The #rid push law
   and the back contract stay exactly as pinned. A selected test
   survives a defect switch only when it belongs to the new defect's
   tests, else it is cleared honestly (a dismissal, never a
   navigation). The suggestions stay below the picker.
2. THE HONEST LOADING: shape-matched skeletons (never spinners-only,
   never blank) for the defects feed and the occurrence walk, swept
   across the report's other blank-pause surfaces: the tests tree's
   first load, the Meta tab, the Attachments tab, and the test
   detail's document fetch.
3. THE TIMING: the test document endpoint measured on the demo (the
   numbers below); the one designed-in pause the numbers name — the
   250ms trailing debounce delaying the defects feed behind an
   already-loaded run — is flushed on Defects tab open. The rest is
   carried by the loading design.

## The timing numbers (demo loopback, 2026-11-18)

| Fetch | Warm p50 | Cold | Payload |
|---|---|---|---|
| `GET …/results/{rid}/document` (failed, trace) | ~8ms | 70ms | 4.9KB |
| `GET …/results?limit=500` (the SPA boot cap) | ~8ms | 8ms | 206KB |
| `GET …/results/tree` root | <1ms | <1ms | 147B |
| `GET …/defects?filter=testrun==…` (the tab feed) | ~2ms | 2ms | 1.2KB |
| `GET …/defects/{id}/occurrences?limit=200` | ~2ms | 2ms | 6.1KB |
| `GET …/triage/queue` (suggestions) | ~6ms | 6ms | 5.6KB |

No endpoint is slow and no payload is fat: the document fetch is NOT
the bottleneck. The pauses the owner feels are (a) the 250ms
trailing tab-data debounce behind run+results, now flushed on Defects
tab open, and (b) blank or text-only loading states, now skeletons.
