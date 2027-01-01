# Proposal: fix-false-claims-rest

## Why

One class: a page that says something untrue, or asks for something it knows is not there. The
six items were found by the reviews of `fix-reader-visible-defects` and `fix-ci-red-shards-2`, are
older than both, and were queued by them. A16 combines like items into one proposal with a section
per item. Each was measured on `main` `5b66828c` before its cure was written; all six stand.

| Item | What the reader meets | Found by (`_work/briefs/`) |
|---|---|---|
| 1 | With 25 open and 35 fixed defects and no chip, "Latest open defects" lists eight fixed ones | `ui-review-fix-reader-visible-defects-lot2.claudework.md`, Q-b |
| 2 | Under a term the plot says "across 1 open defect" on a project with 2: it counts the matches | `code-review-fix-reader-visible-defects-lot2.claudework.md`, "Rulings" |
| 3 | A test run with no result asks its report mount for a file that cannot exist: a 404 in the console | `code-review-fix-reader-visible-defects-lot1.claudework.md`, "Outside the lot" |
| 4 | A hidden test run opened from the list reads "Test run not found" | `spec-review-fix-reader-visible-defects.round1-claudework.md`, F3 |
| 5 | The pair header says "failed" of a base that is broken, and "Still failing" of a pair that reads "Content changed" a moment later | `recheck-fix-ci-red-shards-2.claudework.md`, Q1 |
| 6 | A base on no page: "a side could not be loaded", and "Select a test" in Side by side | `review-fix-ci-red-shards-2.claudework.md`, Q1 |

## What changes

- **The Overview holds the lifecycle it names** (item 1): open defects, or closed ones under the
  Closed chip alone.
- **The plot names the set it counted** (item 2): "across 1 matching open defect", and "across 15 of
  25 open defects" where the timeline was read for some of them. The bars' label says the same.
- **The report's small read of its mount waits for a first result** (item 3).
- **Every press on a run opens the address its link carries** (item 4): Enter, Space, the row and the
  card, in every form of the list. The record named two keys; the click loses the flag too.
- **The walk's answer names its base in full** (items 5 and 6): its test run, test, status and time,
  beside the id. The header, the trigger, the menu and Side by side read it there, and nothing is
  guessed.

Two findings in the same lines are absorbed: the base trigger drops the word "default" when page 2
of the walk lands, and the route's description gives its run window as 20 where the route answers 30.

## Impact

- Specs: `web-ui-defects` (one ADDED, one MODIFIED), `web-ui-reports` (one MODIFIED), `web-ui-shell`
  (one ADDED), `web-ui-compare` (one ADDED, three MODIFIED), `api-query` (one ADDED).
- **One contract change, additive**: `base` of `GET …/defects/{id}/case-runs` gains six fields
  (item 6). No new route, permission, migration, control or token. It waits for the owner's answer
  to Q-O1, below.
- One request fewer: the compare no longer asks the defect's oldest occurrence for a test run.
- Three lots of 7, 5 and 10 files, no file in two of them: they may run side by side.

## The owner's question

**Q-O1 (item 6). May `GET …/defects/{id}/case-runs` describe its base in full, with six more fields
inside `base`: `testrunId`, `runTitle`, `at`, `status`, `caseId`, `caseName`?** Today it gives an id
alone, so the compare page guesses or fails when that result is not in the list it has read. It adds
to the public API and removes nothing. Recommended: yes. No screen reads `runTitle` today, and a
public field is hard to take back, so "yes, without `runTitle`" is also a good answer.

## Not in this change

Five defects met while measuring or in review go back to the queue (`design.md`, "Returned"): a hidden test run's
tree answers 404 at its right address; page 2 of a walk answers 400 when the default base's test run
was retried; the Overview's plot reads fewer defects than it could; Swap loses a base that is on no
page; the tag menu of an empty run says its tags did not load.
