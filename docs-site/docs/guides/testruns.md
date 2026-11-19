import Shot from '@site/src/components/Shot'

# Test runs

Selecting a test run opens **the report** directly: a two-panel,
Allure-grade surface at `/projects/{project}/testruns/{id}/report/`.
The results tree sits on the left, the selected test on the right.
Selecting a test writes its id into the URL hash, so every view of a
run is shareable and survives reloads.

<Shot name="testruns-list" alt="The test runs list: verdict chips, live badges, group by">
  The test runs list: verdict chips, live badges, group by.
</Shot>

## Group, view, and drill into the list

The **Test runs** list carries the query surfaces:

- **Group by** opens the dimension picker — the same two-pane browse
  as the filter menu, with typed autocomplete. Pick any categorical
  field: the built-in `verdict`, `lifecycle`, and run ref, or any
  env/build/executor property and label kind your project's
  registries declare (type `env.`, `build.`, `label.` to scope the
  search). The choice lands in the URL (`?group_by=`), so a grouped
  view is a shareable link.
- The grouped view is one aligned grid: the group summary rides the
  same columns as its runs, the run totals and pass rate reconcile
  with the rows you can see, and badges sit in their own column so
  they never shift the numbers. Expand a group to fetch its runs;
  **Latest per group** collapses every group to its newest run — the
  group's summary and the page header then describe those selected
  runs, including when each last ran.
- **Table or cards**: the toolbar toggle switches between the grid
  and the run summary tiles. The choice is saved per user and follows
  you across sessions.

## The two panels

<Shot name="report-summary" alt="The report: results tree on the left, the run overview on the right">
  The report: the results tree on the left, the selected test on the right.
</Shot>

**Left: run summary and tree**

- The section tabs — **Tests**, **Meta**, **Defects**,
  **Attachments** — each own the FULL height of the left pane: the
  active tab's content replaces the pane below the strip (the same
  section anatomy Allure's own report uses), never a panel squeezed
  beside the tree. The active tab rides the URL hash — `#tab=meta`
  is a shareable link to the Meta tab (and it composes with a selected
  test: `#<test-id>&tab=meta` keeps both facts in one URL). A run opened
  without a tab hash always starts on *Tests*; the browser Back
  button walks your tab history inside the report.
- **Tests** carries the whole browsing surface: the search bar (plain
  words match test names, `key:value` tokens match the run's labels),
  the quick filters — *Failures* (failed + broken in one click, flat
  per-case view on), *Retry*, *Flaky*, and a transition filter
  (New / Fixed / Regressed / Malfunctioned, from each case's prior
  run) — the status counts row (Total / Failed / Broken / Passed /
  Skipped: click a count to filter), and the tree with its hierarchy
  dropdown: Suites, Behaviors, Packages, or any label key (the
  project's report defaults decide which tabs exist; see
  [Projects and settings](projects-settings.md)). Changing the order
  re-sorts open branches live.
- **Meta** lists the run's metadata full height in three sections —
  *Executor* (executor and build context), *Environments* (env
  properties, prefix-stripped), *Other* — plus the run's rendered
  links; the run overview rides the right pane.
- **Defects** is the run-scoped triage picker: the structured filter
  (status, category, test case — always scoped to this run) sits over
  a dropdown of this run's defects. Picking a defect lists every test
  with that defect in this run below the picker (the newest defect is
  pre-picked when the feed lands); clicking a test opens its detail on
  the right pane — the test list is never covered, so switching
  defects always switches the list. An open test survives a defect
  switch only when it belongs to the new defect; otherwise it closes
  honestly and the overview returns. Each picker option keeps its ↗
  link to the defect's own page, and the merge suggestions into this
  run's defects ride below the test list.
- **Attachments** lists only the run's **global** attachments and
  captures (plus the global errors in their fold): click one to
  preview it in the right pane — the same viewer the test details
  use. Per-test attachments live on each test's detail.
- A run that has no results yet (an upload just started) opens on
  *Meta* first — the metadata is what an upload carries before
  results — and falls back to *Tests* once the first results land.

Search, a transition filter, the *Failures* quick filter, or **Flat**
in the hierarchy dropdown switch to the flat list: one row per test. A
retried test collapses to its last attempt with a retry badge and its
full ID as subtitle.

**Right: the selected test**

The test's details at full height, with prev/next buttons (`←`/`→`
work too). Tabs: *Overview* (properties, links, error, and the three
stage groups: Set up, Test body, Tear down), *History* (attempts
across runs, filterable with the same `key:value` grammar, columns
picker for labels and properties), *Retries* (the same-run chain),
*Metrics* (the case's series, when the project collects them), and
*Attachments* (every attachment of the result in one list).

While a run is **live**, everything true-ups as results stream in:
counters tick, rows slide into the open branches, and your selection
is never yanked.

In the runs list, a run an uploader is actively filling reads
**uploading** (the pulsing dot + the word): the uploader opened an
upload lease on it and keeps it warm — see
[How it works: the upload lease](../self-hosting/how-it-works.md#the-upload-lease-uploader-handshake).
The duration keeps ticking while uploading; a run that is live
*without* a lease and whose last recorded end time went stale carries
the quiet `ended?` flag instead (a genuine inconsistency, never a
guess about an in-flight upload).

<Shot name="report-large" alt="A real-world report at scale: a 758-test integration run">
  A real-world integration run at scale: 758 tests, the tree stays navigable.
</Shot>

## Beyond the two panels

- **Full size** opens the details alone in a dialog.
- **Open external** renders one test's details on a chrome-free page
  made to be sent to someone.
- **Open in Allure** opens the vendored Allure Awesome report for the
  same run: the same data, the upstream rendering. It is always
  available at `/testruns/{id}/report/awesome/`.
- Runs imported from a published report can carry a **report
  snapshot**: the run's report URL then serves the original report
  as-is (a zip download), never re-hosted HTML.
- **History deep-links** (the History tab, the dots beside a status)
  open the exact same test in the target run.

Keyboard: `↑`/`↓` walk tree rows, `→`/`←` expand and collapse,
`Enter` selects. Dialogs close with `Esc`.

## Hide and delete

Bad data happens. Every level has a reversible **hide**: the run
(3-dot menu), a single result (the run overview's results table), and
the test case. A hidden entity disappears from every list, statistic
and export; maintainers can still see it under `?show=hidden`.
Hiding a result re-derives the run's counters; hiding a run leaves
its stored snapshots untouched.

**Delete** is hide plus purge: the entity disappears now, and the
retention pass removes its raw data after a grace window (default
7 days). Unhide before the pass and nothing is lost; after it, the
data is gone for good. Hidden cases even resurrect themselves: when
a hidden case appears again in a new ingest, it auto-unhides.

The case list also flags **stale** cases ("not seen in 30d"), a facet
over the project's `stale_after_days` window.

## The run overview

With nothing selected, the right pane IS the run's overview: the
totals card (donut, pass rate, status chips and the flaky /
untriaged / known figures), the trend (every bar is a run link —
click one to open that run's report; the strip is keyboard-
reachable too), and the environment and executor cards. The
**Overview** button returns here from any selection, and the
`(< back)` button walks one level down: a test closes to the pane, a
picked defect unpicks on the Defects tab, and the entry posture
leaves to the runs list.

## Milestones

Runs group into named checkpoints — sprints, releases (the demo
ships "Sprint 43" open and "Release 1.3" frozen). The milestones
page carries each one's status, verdict, dates and the **readiness
census** (how many of its cases pass right now), an **Unassigned**
lane for runs no milestone claims, and the create / rename / merge
and release / archive transitions. Reach it from the runs list.

<Shot name="milestones" alt="Milestones: the open sprint and the frozen release with their runs">
  Milestones: the open sprint and the frozen release, each with its readiness census.
</Shot>

## Read runs from scripts

Everything above rides the public API: run lists, results, and the
server-side results tree (one lazy level per request, group by suites,
behaviors, packages, files, or any label key). See the
[API reference](/api/testorama-api); the query grammar is
[RSQL](../reference/query-language.md).
