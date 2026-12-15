# Proposal: fix-micro-2026-12-15-c

<change type="fix_micro" scope="journey-battery, test-strategy">The micro of 2026-12-15 (c): two test-mechanics items in the journey suite, found on `main`'s push CI after PR #8 — a journey's setup chooses its anchor testrun by what it needs instead of by position, and the live-stream reset journey removes the testruns it creates (hygiene)</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation and config fixes of the day; test
mechanics ride it by the master's dispatch (A4: the spec states what a
test pins and which mutant reds). Zero `web/src`; zero product code.

THE OWNER'S WORDS (Dec 15), the standing ruling of today's micros,
verbatim:

> "Do what you recommend .."

The master's recommendation the owner thereby endorsed: close the red
below inside its own class — the journeys' own mechanics — and never in
product code.

### The red (main `8d772194`, the push CI run 49609719309 attempt 2, the Tier-3 tail)

493 journeys passed, 1 failed, 6 did not run.
`web/tests/journey/product-follow-ups-batch-3.e2e.ts` failed INSIDE its
`beforeAll`, attributed by Playwright to its first cell (J1):
`expect(results.length).toBeGreaterThan(0)` received 0 (the file's line
239 at that commit); J2 to J7 (six cells) did not run. The setup lists
`GET /api/v1/projects/demo/testruns?limit=20`, takes the first run whose
title includes "nightly", ELSE `runs[0]` (the newest), then lists that
run's results.

### The measure (the trigger is the fixture's fallback, not one file)

- **Alone, the file is green; the pair with `live-resume-reset.e2e.ts`
  is green** (the master, on fresh seeds, one worker: the file alone
  repeated 6: 42/42; `live-resume-reset` then the file in file order,
  each repeated 3: 27/27). The hypothesis that PR #8's
  `live-resume-reset.e2e.ts` — whose two cells each create an empty run
  and, before this change, never removed it — caused the red is NOT
  established and is not claimed. Its runs are candidates for the empty
  newest run of CI's window; the window's state, not their origin, is
  the trigger.
- **Why a short run cannot reproduce it** (this lane, one fresh seed,
  `00-baseline-titles.txt`): `demo` lists sixteen seeded testruns; the
  newest is already one with 0 results (`journey-xss#2`, "Journey XSS
  compare counterpart"), and three listed titles contain "nightly" —
  "Nightly regression #3" at index 13, `ci-nightly#2` at 14 (seeded
  untitled: the listing shows its ref) and "Nightly regression #1" at
  15 (the "Device farm nightly" lanes live in `mobile`). The "nightly"
  preference is what keeps the file green on a clean seed; five
  journey-made, non-hidden testruns above the seed push the last of the
  three out of the twenty-newest window (the first falls out after
  seven), and a battery of ~494 journeys on one seed leaves many more.
- **The condition, reproduced deterministically** (the master's steer;
  `make-condition.sh` and `fill-condition.py`, in the logs folder, not
  committed — the public API alone): twenty testruns in `demo` titled
  without "nightly" (`Micro 1215c condition #1` … `#20`, distinct
  `external_ref`s `micro-1215c-cond#k`); #1 to #19 each carry ONE passed
  result of the same case (`micro cond case`, so the case's cross-run
  history feeds J7) and are finished; #20 — the newest — is EMPTY.
  Right before the fixture the twenty newest read, newest first,
  `Micro 1215c condition #20 | #19 | #18 | … | #1` (`02-condition-titles.txt`
  and the diagnostic the measure logged in the fixture, removed before
  the commit).
- **The red under the condition, the OLD setup**: `1 failed, 6 did not
  run` (1 s) — `expect(results.length).toBeGreaterThan(0)` received 0,
  the fallback having chosen `Micro 1215c condition #20`
  (`journey-B-old-setup-under-condition.log`).
- **Green with the fix**: `7 passed (30.3s)` on the same seed, the
  anchor now `Micro 1215c condition #19` (`journey-C-fix-b-under-condition.log`).

## Spec deltas (the ruling)

- **`journey-battery`, `A journey states its own preconditions`: the body
  keeps its letter; ONE scenario is added.** The sentences read: "Every
  journey SHALL state the world it needs in its own setup (the project,
  the rail's state, the tree's grouping) and set it, or walk in by URL.
  A journey SHALL NOT depend on what a previous journey left in a
  remembered preference on the shared scratch server. The same law binds
  a grown scratch seed …" and the scenario `Each journey file runs
  alone`: "WHEN any journey file runs alone against a freshly seeded
  scratch server THEN it passes, and so does the whole suite in one
  serial run." The red is that scenario's second leg; item 1 brings one
  journey under the law as it stands (it states the world it needs — a
  testrun WITH results — and finds it), so no sentence changes. The
  acceptance is stated as the requirement's last scenario, `The newest
  testruns are journey-made` (OpenSpec refuses a change without a
  delta). Assembled by the rooted assembler
  `~/.tmp-ci/micro-1215c-logs/build-deltas.py` (kept in the logs folder,
  not committed) from the main spec's own bytes: `--check --root` exit
  0, zero `CHECK FAILED`, `TOTAL lost words: 0` (369 words in, 474 out).
  No other open change touches `journey-battery`.
- **Cells cleaning what they create: no sentence demands it, and none is
  added.** `journey-battery` and `test-strategy` were read: the
  grown-seed sentence names three hazards (a fixture result's case
  identity, the dashboards landing, a plugin's teardown), and
  `test-strategy`'s `A cell restores what it stubs` binds stubs of a
  global and mounted wrappers in vitest, not a journey's testruns.
  `live-merge.e2e.ts`'s cleanup comment ("the created run must not
  linger") is the suite's practice, not the spec's letter; and a new
  SHALL on every journey would be false on `main` today (`nav.e2e.ts`
  and `listbox-hosts-kind.e2e.ts` leave runs behind) — a ruling for the
  owner, returned to the queue below, never widened into this micro.

## What Changes

THE LIST. Two items, one zone (`web/tests/`), one lane.

### Item 1: the fixture's anchor choice — by need, never by position

1. `web/tests/journey/helpers.ts`: the pure helper `firstRunWithResults`
   and its named error `NoRunWithResultsError` (beside `enterProject`).
   Given the listed runs and a `listResults(run)` callback, it walks the
   runs `prefer` names first, then the rest, each group in listing order
   (the default preference keeps the setup's own: a title matching
   `nightly`, any case); the first run whose results are non-empty wins
   and is returned with the results it was read by (`listResults` runs
   once per run whatever the walk asks); every run empty throws
   `NoRunWithResultsError`, whose `tried` carries the walk's order. It
   never reaches past the window it is given and never reorders inside a
   group.
2. `web/tests/journey/product-follow-ups-batch-3.e2e.ts`: the setup
   lists the same twenty runs and chooses through the helper
   (`listResults` carries the results listing with its `ok` assertion
   and the `?limit=50` the setup read before); `world.runId` and
   `world.resultId` come from the chosen run; J7's "prefer a result
   whose case has ≥ 2 historical attempts" loop is untouched. The
   `expect(results.length).toBeGreaterThan(0)` line is gone: the helper
   guarantees a non-empty results array or throws.
3. `web/tests/journeyAnchorRun.spec.ts` (vitest owns `*.spec.ts` under
   `web/tests`; the journey directory carries none by its own law): the
   table — an empty newest run is skipped; a "nightly" run with results
   wins over an earlier run with results; "nightly" matches in any case;
   the listing order is kept inside each group; a run is listed once;
   a caller's preference is honoured; all empty throws the named error
   naming the walk order; an empty listing throws it; the error's name.

### Item 2: `live-resume-reset.e2e.ts` removes the runs it creates (hygiene)

4. Each cell hands the created run's id to its cleanup the moment the
   run exists (`createUnannouncedRun` reads the id off the 201 answer;
   `tabConnectedAndQuiet` takes an `onRunCreated` callback, so a red
   after the creation still removes the run) and removes it in a
   `finally` through the public API — `DELETE
   /api/v1/projects/{p}/testruns/{id}`, the delete the sibling journeys
   use for their own runs (`live-merge`, `milestone-picker-keyboard-model`;
   `internal/server/routes_hiding.go`: hide with purge intent, 202 — the
   run leaves the default listing at once, the retention GC frees it
   later). The cleanup logs the DELETE's status and never asserts: a
   cleanup must not cover the cell's own verdict. The cell's LAST step
   (`expectNoOwnRunLeft`) reads `GET …/testruns?limit=50` and asserts no
   run titled "W2 reset journey" remains. A `beforeAll` sweep removes the
   runs a kept scratch server may carry from a battery run before this
   cleanup existed (the recipe reuses a live server by design; the spec's
   `A journey runs on a grown scratch server` promises every cell passes
   on a grown one), so each cell's last step reads ITS OWN cleanup. This
   item is hygiene: it keeps two empty runs off the top of the window
   every later journey reads; it is not the cause of the red and is not
   claimed as its fix.

## The pins and the mutants (each red, then restored)

- **The pair of measures**: the OLD setup under the condition reds at
  the fixture (`1 failed, 6 did not run`); the fix greens it
  (`7 passed`).
- **M1 — the OLD setup under the condition** (HEAD's file swapped in):
  `1 failed, 6 did not run`, line 239, received 0
  (`journey-M1-old-setup-under-condition.log`); restored.
- **M2 — the helper returns the first run regardless of its results**:
  the vitest spec reds (`7 failed | 2 passed`; the two greens are the
  rows where position 0 is the answer and the error-class row) AND the
  journey reds under the condition (`1 failed, 6 did not run`: the
  empty pick reaches `results[0].id`, `mutant-M2-vitest.log`,
  `journey-M2-helper-first-regardless.log`); restored.
- **M3 — W2's cleanup dropped**: each cell's last step reds on its own
  leftover (`2 failed`: "no run titled "W2 reset journey" remains in the
  fifty newest", `journey-M3-w2-cleanup-dropped.log`); restored, then
  green (`2 passed`), the mutant's leftover swept by the `beforeAll`,
  none left after.

## Returned to the queue (named, never dropped)

- **The spec's silence on runs a journey leaves in the shared project.**
  Whether "a journey that creates testruns in the shared `demo` project
  SHALL remove them before it ends" becomes a letter is the owner's
  ruling: it binds every journey, and `nav.e2e.ts` (two bare runs),
  `listbox-hosts-kind.e2e.ts` (one) and others do not meet it today.
- **The cleanup of those journeys' runs** follows that ruling; until then
  item 1 holds on its own (a listing with no run that has results names
  the error instead of failing on an empty pick).
- **The seed's newest run has no results** (`journey-xss#2`, the compare
  counterpart): harmless since the fixture no longer reads position 0,
  noted for whoever seeds next.
