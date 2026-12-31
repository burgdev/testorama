import Shot from '@site/src/components/Shot'

# Test runs

What this is for: opening a test run and understanding it fast. The
runs list answers "which run, how bad"; the report answers "what
failed, why, and since when".

<Shot name="testruns-list" alt="The test runs list: verdict chips, live badges, group by">
  The test runs list: verdict chips, live badges, group by.
</Shot>

## The runs list

- **Group by** opens the dimension picker (typed autocomplete): the
  built-in `verdict`, `lifecycle`, and run ref, or any env/build/
  executor property and label kind your project declares (type
  `env.`, `build.`, `label.` to scope the search). The choice lands
  in the URL (`?group_by=`), so a grouped view is a shareable link.
- The grouped view is one aligned grid: the group summary uses the
  same columns as its runs, and badges sit in their own column so
  they never shift the numbers. Expand a group to fetch its runs;
  **Latest per group** collapses every group to its newest run.
- **Table or cards**: the toolbar toggle switches between the grid
  and the run summary tiles. The choice is saved per user and follows
  you across sessions.

## The report

Selecting a run opens **the report** at
`/projects/{project}/testruns/{id}/report/`: the results tree on the
left, the selected test on the right. Selecting a test writes its id
into the URL hash, so every view of a run is shareable and survives
reloads.

<Shot name="report-summary" alt="The report: results tree on the left, the run overview on the right">
  The report: results tree on the left, the selected test on the right.
</Shot>

**The Tests tab** carries the browsing surface:

- On a narrow screen (below 1024 px), a run with failures names them
  first: *Needs attention* stands above the search bar with three rows.
  Searching or filtering puts it away.
- The search bar (plain words match test names, `key:value` tokens
  match the run's labels) and the quick filters: *Failures* (failed
  + broken in one click), *Retry*, *Flaky*, and a transition filter
  (New / Fixed / Regressed / Malfunctioned, from each case's prior
  run).
- The status counts row (Total / Failed / Broken / Passed / Skipped:
  click a count to filter).
- The tree with its hierarchy dropdown: Suites, Behaviors, Packages,
  or any label key (the project's report defaults decide which tabs
  exist; see [Projects and settings](projects-settings.md)). Changing
  the order re-sorts open branches live. Search, a transition filter,
  the *Failures* quick filter, or **Flat** switch to a flat list, one
  row per test; a retried test collapses to its last attempt with a
  retry badge.

A long tree or list keeps only the rows in view in the page. The scrollbar
and the arrow keys still walk every open row, but the browser's own find
sees only the rows on screen: use the report's search to find a test.

**The other left tabs**: *Meta* (executor, environments, other
metadata, rendered links), *Defects* (this run's defects and pending
suggestions, each picking a defect lists its failing tests below),
and *Attachments* (the run's global attachments and captures).
Each tab owns the full height of the left pane, and the active tab
lives in the URL hash (`#tab=meta` composes with a selected test:
`#<test-id>&tab=meta`).

**The right pane** is the selected test at full height, with
prev/next buttons (`←`/`→` work too). Its header names the test
(status, full name, duration); the tabs below it show one thing each:

- **Results** opens first: the error, then the three stage groups (Set
  up, Test body, Tear down) with their steps and attachments, then the
  parameters.
- **Metadata** holds everything that describes the test, whole and in a
  fixed order: tags, description, labels, links, identity (the full
  name with a copy button, the suite, and the ids of the result, the
  test case and the test run) and environment. A part with nothing to
  show is left out. A result without a description of its own shows the
  test case's, marked *From the test case*.
- **Defects**: the test's defects.
- **History** (the strip of the test's last runs, then its attempts
  across runs, filterable, with a columns picker), **Matrix** (the
  parameter variants of this run), **Retries** (the same-run chain),
  **Metrics** (the case's series, when collected) and **Attachments**
  (every attachment of the result, in run order, under *Set up*, *Test
  body*, *Test result* and *Tear down* when there is more than one).

A tab with nothing to show is dimmed. With the tab strip focused,
`←`/`→` move between the tabs instead of the tests. The open tab is
kept in the URL (`?tab=history`; *Results* is the default and is not
written), so a shared link opens where you were. Selecting another test
starts on *Results* again; a history link to the same test in another
run keeps the open tab. In the compare view each of the two tests keeps
its own tab, and neither is written to the URL.

With nothing selected, the right pane is the **run overview**: on a
failed run the *Needs attention* card first, then the totals card
(donut, pass rate, status chips, flaky / untriaged / known figures),
the trend (every bar is a run link), and the environment and executor
cards. The left head's back button leads here, or one step towards
it; from a picked defect or attachment an **Overview** button skips
straight to it. On a narrow screen the overview is a sheet behind the
**Overview** button.

*Needs attention* lists the tests that ended failed or broken, in the
order they ran (a retried test that passed is not listed). Each row
shows the status, the name and the first line of the error, and opens
that test. Five rows show at first; *Show all* reveals up to fifty,
and beyond that the *Failures* quick filter is the full list.

A pass rate is always rounded down, so 100% means every test passed:
996 of 1,000 reads 99% in the lists and 99.6% on the report's donut.
The whole-number form reads 0% when fewer than one test in a hundred
passed.

### Steps

A step starts closed, unless it failed or broke or a step below it did:
the way to a failure is open on arrival. A step opens when it has
something inside: child steps, attachments or an error of its own.
Parameters alone stand on the row. A closed row says what it hides: how
many steps below did not pass (by status), how many steps and
attachments there are, and how long they took. Each section counts and
numbers its own rows. The chevron button beside a section header opens or
closes its steps together.

On a computer, hovering a step (or reaching it with the keyboard) shows
**Copy link to this step**. The link (`?step=<id>`) opens *Results* with
the step's section and every step above it open, and the row marked. It
belongs to its test: selecting another test or tab drops it. It works in
the report and on the external page, on phones too; a comparison has
none.

### Attachments

An attachment stands where it was taken: in its step, or at the end of
the test body when it belongs to the test itself. A row opens its
preview, and nothing is downloaded before that. Images, videos, text,
XML, CSV and TSV, HTML, Markdown, JSON, charts and image comparisons
(`application/vnd.allure.image.diff`: expected, actual and difference)
preview; every other kind downloads. Text past 512 KiB is a download,
and an empty file says that it is empty. Two attachments of one name each
open their own file. On a test run uploaded before Testorama recorded
which file each attachment names, there is a known limit: where one test
holds a name twice, a step can open another file of that name, and the
test's own file is not listed if a fixture has a file of the same name.

Where a file has a second side, one switch turns to it: Markdown and HTML
render and show their source, CSV and TSV are tables and show their text,
a chart shows its file. JSON opens formatted; **Source code** shows the
file as it was written. The formatting adds and removes white space only,
so every number, string and key reads as the test wrote it (the Allure
report shows the file as it is). A file that is not valid JSON, is
formatted already, or would pass 2 MiB formatted shows its own text.

**Open fullscreen** on a row shows the same view with more room: in a
window 1024 px wide or wider as a dialog over the report, below that on
the whole screen. The dialog's header has **Open in a new tab**, the
download and **Maximize**. It opens over the tab you are on, and closing
it (`Esc`, the close button, a click outside the dialog or the browser's
Back) leaves you where you were, in the full-size view too; a shared link
to it opens over *Attachments*.

**Open in a new tab** shows one attachment on a page of its own: image,
video or text, with every script in an HTML document blocked. A read
that fails says why and offers **Retry**; a file that retention or a
deletion has removed says so.

While a run is **live**, everything updates as results stream in:
counters tick, rows slide into open branches, and your selection is
never yanked away.

<Shot name="report-large" alt="A generated suite at scale: a 360+-test integration run">
  A generated suite at scale (the large example suite, seed 42: 360+ tests
  over six hierarchy levels) — the tree stays navigable.
</Shot>

## Beyond the two panels

- **Compare with previous run** (the 3-dot menu) compares this run
  with the previous finished run under the project's history policy (by
  default on its branch); see [Compare runs](compare.md).
- **External report** (the 3-dot menu) opens the executor's own report,
  when the upload named one.
- **Full size** opens the details alone in a dialog.
- **Open external** renders one test's details on a chrome-free page
  made to be sent to someone.
- **Open in Allure** opens the vendored Allure Awesome report for the
  same run: the same data, the upstream rendering. It is always
  available at `/testruns/{id}/report/awesome/`. In Testorama's report
  view the Awesome report's trace action never opens the hosted trace
  viewer: Testorama keeps attachments on the instance, and the refused
  action shows Testorama's own notice in place of the viewer's "Allow popups
  and retry" dialog (allowing popups would change nothing). The notice
  offers the trace's *Download trace* button (the attachment row has the
  same download); open the downloaded file locally with
  `npx playwright show-trace trace.zip`. A trace attachment pruned by
  retention gets the notice's own wording: there is no file to download.
  The same notice answers a download the storage cannot serve: an
  attachment's file that was removed while the report still lists it, or
  a storage that did not answer, saves no file (the viewer's own download
  would save the error's body as the file) and shows the notice — *This
  attachment is not available right now* — with the way out: reload the
  page, upload the attachment again, or ask the test run's owner to upload
  it.
- Runs imported from a published report can carry a **report
  snapshot**: the run's report URL then serves the original report
  as-is (a zip download), never re-hosted HTML.
- **History deep-links** (the History tab, the dots beside a status)
  open the exact same test in the target run, on the tab you have
  open.

Keyboard: `↑`/`↓` walk tree rows, `→`/`←` expand and collapse,
`Enter` selects. Dialogs close with `Esc`.

## Milestones

Runs group into named checkpoints: sprints, releases (the demo ships
"Sprint 43" open and "Release 1.3" frozen). The milestones page
carries each one's status, verdict, dates and the **readiness
census** (how many of its cases pass right now), an **Unassigned**
group for runs no milestone claims, and the create / rename / merge
and release / archive transitions. Reach it from the runs list.

<Shot name="milestones" alt="Milestones: the open sprint and the frozen release with their runs">
  Milestones: the open sprint and the frozen release, each with its readiness census.
</Shot>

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

The case list also flags **stale** cases ("not seen in 30d"), over
the project's `stale_after_days` window.

## Read runs from scripts

Everything above is available through the public API: run lists,
results, and the server-side results tree (one lazy level per
request, group by suites, behaviors, packages, files, or any label
key). See the [API reference](/api/testorama-api); the query grammar
is [RSQL](../reference/query-language.md).

## Advanced

- **A run with no results yet** (an upload just started) opens on
  *Meta* first, because metadata is what an upload carries before
  results; it falls back to *Tests* once the first results land.
- **Uploading** in the runs list: a run an uploader is actively
  filling reads *uploading* (the pulsing dot and the word): the
  uploader opened an upload lease on it and keeps it warm (see
  [How it works: the upload lease](../self-hosting/how-it-works.md#the-upload-lease-uploader-handshake)).
  The duration keeps ticking while uploading. A run that is live
  *without* a lease and whose last recorded end time went stale
  carries the quiet `ended?` flag instead: a genuine inconsistency,
  never a guess about an in-flight upload.
- **The Defects tab picker**: picking a defect lists every test with
  that defect in this run below the picker (the newest defect is
  pre-picked when the feed lands); clicking a test opens its detail
  on the right pane, and the test list is never covered, so switching
  defects always switches the list. An open test survives a defect
  switch only when it belongs to the new defect; otherwise it closes
  and the overview returns. Each picker option keeps its ↗ link to
  the defect's own page, and merge suggestions ride below the test
  list.
- **The browser Back button** walks your tab history inside the
  report; a run opened without a tab hash always starts on *Tests*.
