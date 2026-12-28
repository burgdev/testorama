# Proposal: fix-small-2026-12-28-test-infra

## Why

The owner's words of Dec 28, verbatim: "One more improvements, do smaller fixes
and maybe even features in a combined lane. I would expect a bugfixe to take max
1h, new feature 1 to 4h max .."

Four small defects of the test infrastructure, in one lane. No product file
changes.

## What changes

### 1. The axe cell's time limit

`test-view-results-first.e2e.ts`, "History, Retries, Defects and the external
page read zero serious". The time is real work: six full-page axe reads (1.0 to
1.9 s each at 1440, 8.5 s together), seven 800 ms settles and three page loads,
16.4 to 18.3 s here and 27 to 29 s on a loaded box, against 30 s. No read is
dropped. The cell states 60 s, with the measurement.

### 2. Timers that outlive their spec file

`testRunReport.spec.ts`: a view left mounted kept the live store's 3 s poll and
the finished run's 45 s cadence running, to fire after jsdom was gone
(`document is not defined` in `onLiveResume`). The file now unmounts every view
after its cell.

`compareResultsView.spec.ts` (`cancelAnimationFrame is not defined`): **no
change**. The frame was preact's, held by an island's first paint. At the base
of this change the island runs those effects at once (`renderThenEffects`,
improve-web-performance) and the file schedules no preact frame. With the
island of before that change the frames are pending again after the cells.

### 3. The hanging-refetch cell of `refreshStates.spec.ts`

Not order dependence: it failed alone, as the only cell run. The Defects list is
a late part, whose first import the fake clock cannot advance. The file
preloads it, as its sibling specs do.

Behind that red the cell proved nothing: its new row was pushed into the array
already loaded, so nothing moved and the defects read it says is hanging was
never asked. The loading guard could be removed with the cell green once it
passed. A loaded row now changes, and the cell asserts the read was asked.

### 4. "ready" from another server

`_journey-serve` took any healthz on its port as its own, then seeded it.
`scripts/wait-own-server.sh` now asks that the recorded pid holds the port and
runs this checkout's binary. The check reads `ss` and `/proc`, so the recipe
needs Linux.
