# Result compare — diff two test results side by side

## Why

The sharpest debugging questions are comparative: why does this case
fail now but passed yesterday? Why does the matrix pass on chromium and
fail on firefox? Why does only serial-42 flake? Today the answers
require two browser tabs and human memory. A first-class compare — two
result documents, diffed section by section, in the composed Testorama
style — turns that into one view. Like "compare" in online stores: pick
two, see the differences.

## What Changes

- **Compare view** (composed from `@allurereport/web-components`, same
  islands as the detail pane): two results side by side —
  - header diff (status, duration, environment, run ref + date)
  - properties/parameters diff: aligned keys, changed values flagged
    (Tag chips with a changed state)
  - **steps diff**: both stage groups (setup/run/teardown) aligned by
    step name+depth — added/removed steps and status changes marked
    inline; unchanged subtrees collapsible
  - error/trace side by side (CodeViewer), with identical-text detection
  - attachments diff (present on one side only, flagged)
  - metrics delta when both results carry series (same metric name)
- **Selection sources** ("Compare with…" from the detail pane):
  - the case's history runs (latest vs any previous — the default pair
    is latest vs last-passed)
  - same-run param siblings (matrix: same case, different parameters)
  - arbitrary: a `/projects/{p}/compare?left=<rid>&right=<rid>` SPA
    route accepting any two result ids (deep-linkable)
- **Two-result selection affordance** in the runs results list:
  select two rows -> "Compare" action (the online-store pattern)
- v1 diffing is client-side over the two synthesized per-result docs
  (the pane's existing fetch); a server diff API is a later option if
  scale demands it.

## Capabilities

| Capability | Effect |
|---|---|
| Side-by-side result diff | statuses, params, steps trees, errors, attachments |
| Smart pairings | latest vs last-passed; matrix siblings |
| Deep links | /compare?left&right URLs shareable |

Blocked-by: web/** (report-styles lane active; compare builds on its
StepRows/Tag/CodeViewer composition).
