import Shot from '@site/src/components/Shot'

# Compare runs

Three surfaces answer different questions:

- **The unified compare shell** diffs one anchor result against a
  rail of related results in three modes: **history** (the test's own
  attempts across runs), **matrix** (the test's parameter variants in
  one run) and **defect** (a defect's occurrences). One layout, one
  grammar; the mode is a path segment.
- **The run compare page** pairs two runs case by case and shows what
  changed: the delta strip, the change list, the per-case diff, and a
  side-by-side of both reports. Open it from a run's compare tab or
  `?base={run}` link.
- **The direct result diff** stays as the fallback for links the shell
  cannot host (one-sided or context-free `?left=&right=` links).

Every view is shareable by URL.

<Shot name="compare-diff" alt="Run compare in diff mode: the change list and the content diff">
  Run compare in diff mode: the change list left, the content diff right.
</Shot>

## The unified compare shell

```text
/projects/{project}/compare/{history|matrix|defect}?run={run}&result={rid}&base={rid}&group={param}&mode=dual#{targetRid}
```

One grammar across the modes: the **base is pinned** in the toolbar
(click it to pick another); the **target is the rail selection** (the
`#rid` hash). Every rail row offers *Set as base* (a push: Back
restores the previous base), and the swap button trades the two. The
rail, the filters and the header's second line change with the mode;
the diff and side-by-side presentations stay the same.

- **History** lists the test's own attempts, one row per run, with
  the label columns you picked for the history tab. The base defaults
  to the attempt you came from. *Compare whole runs* links to the run
  compare page below.
- **Matrix** lists the test's parameter variants as a table: only the
  parameters that vary are columns (constants collapse into a
  `Shared:` line), cells that differ from the base are marked, and
  the variant you came from is included and marked `base`. With two
  or more varying parameters a **Group by** control groups the table
  by any of them (`?group=` persists). The variant values ride the
  results list's opt-in `?fields=parameters`.
- **Defect** lists the defect's occurrences (case by run), keeps the
  endpoint's oldest-occurrence base by default, and carries the bulk
  actions (compare, split off, mute, link) from the defect registry.

The mode switch shows all three modes with their counts; a mode the
anchor cannot host stays visible but disabled, with the reason as its
tooltip. Switching keeps the anchor result.

Keyboard: `j`/`k` (or the arrows) walk the rail, `b` sets the base on
the focused row, `d`/`s` switch diff and side by side, `/` focuses
the filter, and the header's pager takes `←`/`→`.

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

<Shot name="compare-dual" alt="Side by side mode: both runs as full, case-linked report panes">
  Side by side: both runs as full, case-linked report panes.
</Shot>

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

A `?left=&right=` link with its run context routes into the matching
shell mode: cross-run pairs become history mode, same-run pairs
(matrix siblings, the two-row pick) become matrix mode. The legacy
`/defects/{id}/compare` URL redirects into defect mode. One-sided and
context-free links stay on the direct diff; it is their home. A
redirect whose case no longer
resolves falls back to the direct diff, never a dead end.
