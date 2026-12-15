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

1. `web/tests/journey/helpers.ts`: the pure helper `firstRunWithResults`,
   its `AnchorNeed` and its named error `NoRunWithResultsError` (beside
   `enterProject`). Given the listed runs, a `listResults(run)` callback
   and a `need`, it walks the runs `prefer` names first, then the rest,
   each group in listing order (the default preference keeps the setup's
   own: a title matching `nightly`, any case); within a run its results
   in listing order; the first result that serves `need.serves` wins
   (absent: any result — "has results"), returned with its run, that
   result and the results it was read by (`listResults` runs once per
   run whatever the walk asks). No run serving: `need.state` — the
   setup's stated precondition — answers, or absent,
   `NoRunWithResultsError` whose `tried` carries the walk's order. It
   never reaches past the window it is given and never reorders inside a
   group.
2. `web/tests/journey/product-follow-ups-batch-3.e2e.ts`: the setup
   lists the same twenty runs and chooses through the helper with J7's
   need: `serves` reads the result's case timeline through the route
   the compare view itself reads — `GET …/testcases/{caseId}/results`
   (`limit=100`, `order=created:desc`), registered at
   `internal/server/routes_query.go` (`handleCaseHistory`, the list
   envelope: one item per result across runs) — once per case however
   many runs list it; a result serves when the timeline holds at least
   two rows. `state` is `makeOwnAnchor`: when no listed run serves, the
   setup STATES THE PRECONDITION ITSELF — two finished testruns of ONE
   case through the public API (the case's name scoped to the file's
   stamp, the grown-seed law), J7 anchoring on the newer's result; each
   id reaches `world.ownRunIds` as its run exists. `afterAll` removes
   both through the delete the W2 cell uses, sweeps, and the file's LAST
   step asserts no run titled with the file's prefix remains in the
   fifty newest; the `sweep` (start and end) removes such runs too, so
   a kept scratch server's pre-fix leftovers go first. The old loop
   over `/testcases/{caseId}/history` — a route the server never
   registered (404 on every result, so J7 always got `results[0]`) —
   is gone. The `expect(results.length).toBeGreaterThan(0)` line is
   gone: the helper answers a serving result, a stated one, or throws.
3. `web/tests/journeyAnchorRun.spec.ts` (vitest owns `*.spec.ts` under
   `web/tests`; the journey directory carries none by its own law): two
   tables. The first — an empty newest run is skipped; a "nightly" run
   with results wins over an earlier run with results; "nightly" matches
   in any case; the listing order is kept inside each group; a run is
   listed once; a caller's preference is honoured; all empty throws the
   named error naming the walk order; an empty listing throws it; the
   error's name. The second (the need) — a run whose results are all
   first attempts is passed over and the serving RESULT is the answer;
   a "nightly" run with a serving result wins, one without is passed
   over; no run serving throws the named error unless the setup states
   its precondition; the stated precondition is taken once, after every
   run was read, and untaken when a listed run serves.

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
   the vitest spec reds (on the fourteen cells, `11 failed | 3 passed`:
   the greens are the case-matching row, whose position 0 is the
   nightly answer, the error-class row, and the untaken-precondition
   row, whose position 0 is the serving answer) AND the journey reds
   under the condition (`1 failed, 6 did not run`: the empty pick
   reaches `results[0].id`, `mutant-M2-vitest.log`,
   `journey-M2-helper-first-regardless.log`); restored.
- **M3 — W2's cleanup dropped**: each cell's last step reds on its own
   leftover (`2 failed`: "no run titled "W2 reset journey" remains in the
   fifty newest", `journey-M3-w2-cleanup-dropped.log`); restored, then
   green (`2 passed`), the mutant's leftover swept by the `beforeAll`,
   none left after.

### Review fix round (GLM-5.4, FIX-FIRST: defect 1) — the need, the stated precondition, the fold

The review (`_work/briefs/review-fix-micro-2026-12-15-c.prereview-glm54.md`)
confirmed the condition reproduction, the helper and the W2 cleanup
(sound; M2 and M3 replayed) and found ONE defect: item 1's acceptance
served "has results", not J7's need — a result whose case shows a
second result across runs. The setup's own "≥ 2 attempts" loop called
`GET …/testcases/{caseId}/history`, a route the server does not register
(404 on every result; pre-existing on `main`, carried untouched by the
first commit), so J7 always received `results[0]`; the first commit's
condition gave every run the SAME case, a one-way proof. Measured by
the reviewer on the first tip: the condition with DISTINCT case names
per run reds J7 (`1 failed`, Received 1), and so does a real leftover
of `ds-runs-live`'s shape (per-run `fullName`). The delta scenario's
"and its cells pass" was false under its own WHEN.

The fix (this round, test mechanics only, the same zone):

5. The acceptance is J7's need through the route that EXISTS:
   `GET /api/v1/projects/{p}/testcases/{case}/results`, registered at
   `internal/server/routes_query.go` (`m.HandleFunc("GET
   /api/v1/projects/{project}/testcases/{case}/results",
   s.handleCaseHistory)`; `query.Service.CaseHistory`, "the full
   cross-testRun history", the list envelope), the very request
   `CompareModeView.loadHistory` makes (`limit=100`, `order=created:desc`;
   the view renders one `.cmv-hist-row` per answer, its filter empty by
   default) — so "the timeline holds at least two rows" is exactly what
   J7 counts. The anchor is the first run in preference order holding
   such a result, and J7 anchors on THAT result.
6. When the window cannot serve the need, the setup STATES THE
   PRECONDITION ITSELF (the requirement's own law: "state the world it
   needs in its own setup … and set it"): `makeOwnAnchor` creates two
   finished testruns of one stamp-scoped case through the public API,
   anchors J7 on the newer's result, and `afterAll` removes both through
   the delete the W2 cell uses; the file's last step asserts none
   remains in the fifty newest.
7. The helper keeps its name and gains `AnchorNeed` (`serves`, `state`)
   and a third field on its answer (`result`); the spec grows from nine
   cells to fourteen (the need's table above). The fold applied: the
   header's M2 sentence now states the true count.
8. The delta scenario's THEN is amended through the assembler (its WHEN
   unchanged, to the letter the reviewer tested): the need, the
   preference under it, and the stated precondition when no listed
   testrun holds one. `--check --root` exit 0, zero `CHECK FAILED`,
   `TOTAL lost words: 0` (369 words in, 505 out); independently, main's
   block stands byte for byte above the one added scenario.

The measures of the round (one seed, one worker, file order; the
round's logs under `~/.tmp-ci/micro-1215c-logs/round2/`), before on the
first tip's files and after on the fix's, both swapped by `swap.sh`:

- **(i) the condition with DISTINCT case names per run, the newest
  empty** (the delta's WHEN to the letter: twenty API-made runs, none
  nightly, #1–#19 one passed result each of its own case, finished;
  #20 empty; every non-empty run's timeline one row): before — `1 failed
  (J7, "history has >= 2 rows", Received 1), 6 passed`; after — `7 passed
  (29.5s)`, the stated-precondition road taken, both own runs gone (0 of
  the fifty newest; two under `show=hidden`).
- **(ii) a real leftover of a distinct case** (`ds-runs-live.e2e.ts` then
  the file, in file order; its two runs each carry one result of a
  per-run `fullName`): before — `ds-runs-live` 3 passed, then `1 failed
  (J7, Received 1), 6 passed`, the anchor the newest `S5 live journey`;
  after — `10 passed (37.6s)`.
- **(ii′) the same leftover passed over to a serving run** (the round's
  own condition runs removed through the API's delete, the S5 leftovers
  kept, a temporary diagnostic naming the anchor, removed before the
  commit): the anchor `Nightly regression #3`, 0 own runs made, J7 and
  every cell green — the preference under the need, on a real leftover.
  (`ds-runs-live`'s own third cell reds on its THIRD run on this one seed
  and reds identically alone with the first tip's `helpers.ts`; the
  re-check measured the cause: the condition's runs, once hidden, leave
  their cases "no status yet", which the cases list's health sort puts
  ahead of every passed case, so the arrival's row leaves the virtual
  window — its 2nd and 3rd runs on a fresh seed pass; 0 diff lines in
  this change — attributed, not this change's.)
- **(iii) the window empty of any usable run** (twenty bare runs on top):
  before — the setup throws `NoRunWithResultsError`, `1 failed, 6 did not
  run`; after — `7 passed (28.9s)`, the stated-precondition road taken,
  both own runs listed and asserted gone (0 of the 44 newest).
- **M4 — the acceptance back to "has results"**: the vitest spec `4 failed
  | 10 passed` (the four need cells) AND the journey under (i) `1 failed
  (J7, Received 1), 6 passed` (`mutant-M4-vitest.log`,
  `journey-M4-has-results-distinct-window.log`); restored.
- **M5 — the stated precondition removed**: the vitest spec `1 failed |
  13 passed` (the stated-precondition cell) AND the file under (iii)
  reds in its setup (`NoRunWithResultsError`, `1 failed, 6 did not run`;
  `mutant-M5-vitest.log`, `journey-M5-no-stated-precondition-bare-window.log`);
  restored, `14 passed` again.

## Returned to the queue (named, never dropped)

- **The spec's silence on runs a journey leaves in the shared project.**
  Whether "a journey that creates testruns in the shared `demo` project
  SHALL remove them before it ends" becomes a letter is the owner's
  ruling: it binds every journey, and it is false on `main` today — by
  the review's reading seven journeys post results and carry no hide or
  delete line (`audit-cells`, `compare-matrix-contrast`, `ds-runs-live`,
  `entityIdPrefixOnFill`, `listbox-hosts-kind`,
  `run-switcher-cursor-after-filter`, `run-switcher-row-semantics`), and
  by running `nav` leaves two bare runs and `ds-runs-live` its two.
- **The cleanup of those journeys' runs** follows that ruling; until then
  item 1 holds on its own (a window with no run that serves the need
  gets the setup's own stated precondition, never a silent pick).
- **`ds-runs-live`'s cases cell on a grown seed**: its first_seen pill
  reds on a third run over one seed (attributed above); the file's
  contract is a fresh seed ("Each journey file runs alone"), noted for
  its owner.
- **The seed's newest run has no results** (`journey-xss#2`, the compare
  counterpart): harmless since the fixture no longer reads position 0,
  noted for whoever seeds next.
