# Proposal: fix-late-answers-and-order

## Why

One class, eight defects: a late or wrong answer landing in a reader's place. Each was
found by a review of a landed change and queued; none was cured there.

The owner's words, verbatim:

- 2026-12-25, the order behind `fix-loading-states`: "Do complete ux review, mobile and
  desktop. Try to simplify if possible, more modern." Its first ruling, "A page states
  nothing it has not read" (`web-ui-shell`), is the law four of these defects still
  escape.
- 2026-11-13, on the report's History (`fix-history-matrix`): "it should be possible to
  collapse out the retries, they might be sometimes from interest". The collapse shows
  one entry per testrun, its LATEST attempt; which attempt is the latest is not ruled
  today, and three readers guess.
- The case view's second-defect verb (`fix-caseview-verb`): the attach targets "the
  LATEST FAILURE", the result a triager is looking at when they say "this is also
  DFC-X".
- 2026-12-25, the batch law (A16): like items "combine into ONE proposal and ONE spec
  with a section per item".

The queue's words (`QUEUE.md`, each the record of a review):

- Dec 27, the case page's UI review: "a run's attempts that share one createdAt come in
  no fixed order, and three readers take the first row as the latest (historyRunRows in
  the result view's History; latestFailure and the statusKey fallback on the case page):
  a run whose two attempts both failed, with a defect on the newest, reads 'No defect
  linked yet' and would attach to the older".
- Dec 28: "switching Milestones away and back can still let the first project's old
  answer land (main too)".
- Dec 28: "a project switch on Defects carries over the search, filter and chips (seen,
  not changed)".
- Dec 29, the list-keys J7 cure: "the registry lists ignore letter keys for 160 ms after
  focus leaves the filter bar (the bar stays 'editing'): a reader's quick j, k or x right
  after leaving the filter is dropped".
- The `fix-loading-states` lot 2 reviews: the head on a run switch keeps the former run;
  "The report's defect pager counts the rows before both feeds are read"; "`fetchDefects`'
  catch turns a failed defects read into 'none'".
- The `fix-loading-states` lot 3 re-check: "'Set as base' in defect mode asks for no new
  walk, so old rows and a late page stay under the new address".

## What changes

The standing rule, RULED here: **every read is keyed to its ask.** An answer lands only
in the place that asked for it, for the project, the run, the page and the moment it was
asked. A late answer from another project, run or page never lands; and where the reader
returned to the first place, only the LAST ask's answer lands. A page states only what
its own reads said.

1. **A run's latest attempt.** The server lists a run's attempts newest first, by the
   attempt's own time and sequence, never by its id; and ONE rule, the start-time rule of
   `runAttempts`, picks the latest attempt in the three readers that took the wire's
   first row.
2. **Milestones, away and back.** Each read carries a sequence taken at its ask; the
   first visit's late answer no longer lands over the second's.
3. **The report's head on a run switch.** The head, its verdict and the Meta tab name the
   run of the address alone: from the switch until the answer, the first load's state.
4. **The report's defect pager.** It waits for both feeds: no count, no Previous or Next,
   until the defects and the queue have answered for this run.
5. **A failed defects feed.** The error state with Retry, or the landed rows with one
   note; never "none".
6. **Defects across a project switch.** The search, the filter, the chips and the other
   list keys follow the address: the switcher drops the query, so they reset with it.
7. **"Set as base" in defect mode.** The walk is keyed by the base: a new base asks a new
   walk, the former rows go and its late page dies.
8. **The registry's letter keys.** They yield to the focus, not to the filter bar's grace
   window: a `j`, `k` or `x` pressed the moment the focus leaves the bar acts.

## Price

A reader who switches run sees the report's head wait for the new run as at a first load
(the short id, no verdict, for the read's length). A reader who switches project on
Defects loses the search, filter and chips with the address, as every other list does.

## Not in this change

- The compare address with `result=` and no `run=` (its disabled Defect segment's
  tooltip): no link in the app builds it.
- A live run's first failure showing "None of its failures is linked to a defect." for
  the moment before the feeds are asked: the same sentence, another trigger; returned
  with its shape (`design.md`, "Returned to the queue").

## Impact

- Specs: `api-query` (1 added), `web-ui-reports` (2 modified, 1 added), `web-ui-cases`
  (a new capability, 1 added), `web-ui-shell` (1 modified), `web-ui-defects` (1
  modified), `web-ui-compare` (1 modified), `journey-battery` (1 removed).
- Code: one Go file; ten web files over five lots, two more only where a prop is
  wanted (`design.md`, "The lots").
- Not the small class (A20): Go moves, and the change is over ten files.
