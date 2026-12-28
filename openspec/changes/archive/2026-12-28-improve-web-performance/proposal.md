# Make the web interface fast where it is slow, and keep it so

## Why

The owner's order of December 26: "During you development make also make sure
web performance is good and feels snappy". Measured at `main` `acc352f3`
(design, "The measured state"):

- On a run with 10,000 results the report mounts all 2,703 open rows. Opening a
  test takes half a second at full speed and 2.3 s on a processor four times
  slower. On a phone the detail sheet takes 4.3 s to open and 2.6 s to close.
- While a run of 600 results is live, every wave of 20 more costs over a second
  of work on a processor four times slower.
- A report asks for 1,036 KB of script, two and a half times the median view.
  Half of it is a chart engine and a markdown renderer that most tests never
  use.
- Every report fetches a search index on arrival, 1.1 MB on the large run,
  that only the tag menu and label filters read.
- On a phone the report's tabs jump down by 69 px while it loads.
- Nothing guards any of this. The one motion probe is red on a quiet box.

## What Changes

In three lots, each whole without the next.

1. **The report tree mounts only the rows near the screen**, as the test cases
   tree does. The house windowing helper stops mounting everything when a list
   is hidden or not yet placed. The live dot stops repainting the page.
2. **The report and the test case load what the arrival shows.** Charts,
   markdown, the Defects tab and the search index come when something needs
   them. The phone heads hold their height.
3. **A view's own files are asked for with the document**, not after the shell
   has run. This lot has a condition: it may not delay the first paint on a
   fast line.
4. **Budgets, with cells that pin them**: script per view, mounted rows and
   early requests in the journey gate, on a new run of 600 results; the answer
   to an input, the scroll and the largest paint in the scale family. A timed
   cell first times a fixed piece of work: on a busy box it says "not measured"
   and never fails for the box, and the quiet-box run before a release fails on
   any cell left unmeasured.

## What does not change

- How the report looks: the same rows, order, heights, markers and words. The
  labels stay.
- The server, the API, the routes and the addresses.
- What live updates do to a list, and the design-system laws.
- `TestRunReportView.vue` is not split; its size costs the reader 26 KB.

## Capabilities

- `web-ui-shell`: MODIFIED "Motion system" (an ambient animation repaints
  nothing); seven ADDED requirements: the script budget, the early request, the
  input, scroll and largest paint budgets, the phone head, the windowed list.
- `web-ui-reports`: MODIFIED "The report tree's styles stay live" (the reveal
  belongs to the reader's own expand); four ADDED requirements.
- `journey-battery`: three ADDED requirements (where a budget is counted and
  where it is timed; the box measured before the page; the motion probe's
  windows); MODIFIED "The scale family states its precondition" (the reference
  in place of the idle floor; the quiet-box run).
- Untouched and named: `web-ui-shell`, "A refused session shows the state, never
  a second redirect" (design, R8).

## Impact

About fourteen product files, one build script and their pins; no new
dependency, route or migration. `TestRunReportView.vue` is shared, so
lot 1 starts after lot 3 of `simplify-ui-words` and part B of the test view land. No screen a
reader settles on changes: a report whose mount refuses a live session still
shows the refused state, by one small read (design, R8). A second change, `improve-web-arrival`,
takes the shell's own size, the test runs list's scroll and the doubled reads.
