# Compare runs

Two compare surfaces answer different questions:

- **The run compare page** pairs two runs case by case and shows what
  changed: the delta strip, the change list, the per-case diff, and a
  side-by-side of both reports. Open it from a run's compare tab or
  `?base={run}` link.
- **The direct result diff** diffs two individual results (any two,
  same run or not): properties, steps, error and attachments. Pick two
  rows in a run's results table, or follow a `?left=&right=` link.

Every view is shareable by URL.

## The run compare page

```text
/projects/{project}/testruns/{run}/compare/?base={baseRun}&mode=diff|dual#{caseId}
```

- `?base=` is the run to compare against. Without it the **default
  base** applies: the previous finished run under the project's
  history policy, resolved branch-first. The header marks a resolved
  base (`default base · policy`); an explicit base carries no mark.
- `#caseId` selects a pair; the hash survives mode switches, reloads
  and back/forward.
- A base in another project is refused, and a run cannot be its own
  base: pick a different run on either selector.

## Diff mode (the default)

A resizable split (drag the divider, or focus it and use `←`/`→`):

- **Left: the change list**, grouped in signal order: Newly failing,
  Fixed, Still failing, Content changed, Added, Removed, Unchanged
  (collapsed). Each row carries the base→current status pair, the test
  name, and the signed duration delta. `j`/`k` or the arrows walk it.
- **Right: the selected pair's content diff.** Properties, steps and
  error render as diffed sections; identical sections collapse to a
  one-line *identical* row that expands to both sides.

## The delta strip

The strip under the header is the pairing's summary and its one
filter; there are no separate tabs. Clicking a class (Changed, Newly
failing, Fixed, ...) filters the list to it; clicking again returns to
Changed, the default.

Counts cover the whole pairing, not the loaded page, and they count
**pairs**: retries and matrix siblings collapse into one pair
represented by the final attempt.

## Side by side mode (`?mode=dual`)

Both runs as full report panes, **case-linked**: picking a case on
either side selects its pair on both. Unchain to inspect two cases
independently; re-chain snaps back. Grouping, filters and sort stay
shared while chained. Below 1280px the panes become Base/Current
tabs, and clicking a delta count jumps to Diff mode with that class
applied.

## Attachment comparison

Attachments pair by name and default to **next to each other**:

- **Text**: a synced side-by-side, or a real diff (unified or
  side-by-side; character, word or line granularity).
- **Images**: side by side, an overlay with a slider curtain, a pixel
  diff, or onion skin.
- **Other kinds**: side by side through each kind's own renderer.

The chosen mode persists per kind. Identical attachments are marked;
a one-sided attachment is flagged on its side.

## Old links still land

Links the history tab's *vs* entries emit redirect into the run page
with the case selected. Same-run result pairs and default pairs
(latest attempt vs the most recent passed attempt before it) stay on
the direct diff; it is their home. A redirect whose case no longer
resolves falls back to the direct diff, never a dead end.
