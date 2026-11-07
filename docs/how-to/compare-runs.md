# Compare runs and results

Testorama has two compare surfaces, and they answer different
questions:

- **The run compare page** — `/projects/{project}/testruns/{run}/compare/`
  — pairs **two runs** case by case and shows what changed between
  them: the delta strip, the change list, the per-case content diff,
  and a side-by-side of both runs' full reports.
- **The direct result diff** — `/projects/{project}/compare?left=&right=`
  — diffs **two individual results** (any two, same run or not): the
  item-1 disclosure anatomy over properties, steps, error and
  attachments.

Every view is shareable by URL. This guide covers the run page (both
modes, the base contract, the delta strip), the attachment comparison,
and which old links land where.

## The run compare page

Open it by URL:

```
/projects/{project}/testruns/{run}/compare/?base={baseRun}&mode=diff|dual#{caseId}
```

- `?base=` — the run to compare **against**. Absent means the
  **default base**: the previous *finished* run under the project's
  history policy, resolved branch-first (a newer foreign-branch prior
  never hides an older same-branch one).
- `?mode=` — `diff` (default) or `dual` (side by side).
- `#caseId` — the selected pair; the hash is the page's selection
  channel, so a selected case survives mode switches, reloads and
  back/forward.

The header carries both run selectors (status + history labels + a
quick filter — the same dropdown the report uses), a **swap** button,
the **delta strip**, and the mode switch.

**The base contract** (what the API guarantees):

- The default base is *resolved*, not guessed: the response reports
  which run it picked and under which policy — the header shows a
  `default base · {policy}` mark exactly then. An explicit `?base=`
  never carries the mark (it was your choice).
- A base in **another project** 404s — a foreign run is never a
  compare base.
- **Hidden** runs and results are excluded unless the request carries
  `?show=hidden` **and** you are a maintainer.
- `base == current` is refused: pick a different run on either
  selector (the page tells you and offers the picker).
- Long pairings are cursor-paged; the next-page link **pins the
  resolved base** as `?base=`, so a run landing mid-walk cannot drift
  the pairing or strand the cursor.

## Diff mode (the default)

A resizable split — drag the divider, or focus it and use
`←`/`→` (`Home`/`End` jump, `Enter` resets):

- **Left: the change list.** Grouped rows in signal order — *Newly
  failing → Fixed → Still failing → Content changed → Added → Removed →
  Unchanged* (Unchanged collapsed). Each row carries the two-status
  cell (base → current), the test name with its full-ID subtitle, and
  the signed duration delta. Arrows step the visible list; `j`/`k`
  (or ↑/↓) walk it from the keyboard.
- **Right: the selected pair's content diff.** Properties, Steps and
  Error render as diffed sections; identical sections collapse to a
  one-line *identical* row that expands to both sides. Attachments
  compose the by-kind comparison below.

Selection is the hash: clicking a pair (or following a `#caseId`
link) writes it, and a deep link past the loaded pages walks forward
automatically — bounded, with an honest *load more* if the walk cap
hits first. A deep link may also carry the case's **stable key** —
hand-written and copied links resolve through the alias, and the URL
settles on the canonical case id.

## Side by side mode (`?mode=dual`)

Both runs as **full report panes** — the standard report layout twice:
tree, flat list, grouping, filters. The two sides are
**caseId-linked**: picking a case on either side selects its pair on
both (the chain toggle, on by default). Unchain to inspect two cases
independently; re-chain snaps back to the pair. While chained,
grouping, filter and sort stay shared — change one side, both follow.

A case that exists on only one side shows the counterpart **empty
state** on the other. Below 1280px the two panes become **Base /
Current** tabs. The delta strip still works here: clicking a count
switches to Diff mode with that class applied (in dual mode there is
no change list to filter).

## The delta strip (the one filter)

The strip under the header is the pairing's summary **and its one
filter** — there are no separate list tabs; every view of the change
list comes from the strip:

`Changed · Newly failing · Fixed · Still failing · Content changed · Added · Removed · Unchanged · All`

- **Changed** (the union of the four transition classes) is pressed
  by default; **All** resets to every pair.
- Counts cover the **whole pairing**, never just the loaded page — a
  class's count can exceed the rows currently on screen (the list
  walks pages as you scroll into a class).
- `page.total` counts **pairs**, not raw rows: retries and matrix
  siblings are one pair (the final attempt represents them), so 100
  results can pair into 40 rows.
- Clicking a class chip filters the change list to that class;
  clicking it again returns to Changed. Zero counts are disabled
  (nothing to show).
- A deep link to a pair outside the Changed union switches the strip
  to All so the row lands visible; a stale link that matches no pair
  says so and offers **Show all pairs** — never a dead end.

## Attachment comparison by kind

On both compare surfaces, attachments pair by `name#sequence` and
default to **next to each other**:

- **Text** — a synced side-by-side of both versions, or a real diff
  (unified or side-by-side; character, word or line granularity).
- **Images** — side by side, an **overlay with a slider curtain**, a
  **pixel diff**, or **onion skin** (one photo fading into the other).
- **Other kinds** — side by side through each kind's own renderer.

The chosen mode **persists per kind** — your last text granularity and
image mode are remembered for the next pair. Identical attachments are
marked; a one-sided attachment is flagged on its side.

## Which old links land where

The compare view predates the run page; its links all still work:

- **Cross-run links** — `/projects/{p}/compare?left={rid}&right={rid}&leftRun=A&rightRun=B`
  — **redirect into the run page**: current run `A` (the run being
  viewed — the link generator's `left`), base `B`, the
  case selected. These are what the history tab's *vs* links emit.
- **Same-run links** — `?left={rid}&right={rid}&run=X` — stay on the
  direct result diff. A single run cannot be its own base (the pairing
  refuses `base == current`), so parameter-sibling pairs (the matrix
  tab) and the results list's **two-row pick** keep the direct view —
  it is their home, not a fallback.
- **`?case=` links** — the default pair (latest attempt vs the most
  recent *passed* attempt before it) — also stay on the direct view.

If a redirect's case lookup fails (a pruned or stale result), the link
falls back to the direct diff rather than a dead error page.
