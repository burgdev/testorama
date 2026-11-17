# The report's meta tab: first on a fresh upload, renamed Meta, the Allure metadata anatomy

## Why (the owner, 2026-11-17, verbatim)

"I still dont see the info first when I start an upload (also change
infor to Meta (same as allure). And improve design."

The diagnosis (the empty-live-run probe): a run created by `testo` at
upload start carries its executor/environment properties immediately
(the never-blank-mid-flight law, internal/ingest), but the report view
opens its run-summary panel on **Summary** — a panel about RESULTS —
for a run that has none: "No run totals yet." over an empty tree. The
properties the owner wants to watch sit one tab away behind *Infos*,
and a session-scoped tab pick from an earlier run hides them further.
*Infos* is also the wrong name: Allure calls this surface *Metadata*.

## Oracle facts (studied on the vendored awesome, same data)

- **The empty run**: `/testruns/{id}/report/awesome/` answers 404 when
  the run has zero results — the oracle has NO results-oriented
  surface for an empty run. Our report view renders (ours beyond
  parity), so the panel must open on the one thing the run already
  has: its metadata.
- **The metadata anatomy** (the result detail's Labels section, the
  measured per-section sweep): quiet header (bold title + Counter
  island + right-edge chevron) over a two-column `name → values` grid,
  keys ~12-13px muted, values quiet chips (240px ellipsis, full value
  via title + Copy), 32px row rhythm, show-more at 8 rows. We already
  ship this exact anatomy as `MetadataSection.vue` (the per-result
  Labels/Parameters/Environment sections) — the run's Meta tab adopts
  it instead of the hand-rolled `dl`.

## What Changes

- **The fresh-run tab law**: a run with zero results opens its
  run-summary panel on **Meta** — the law overrides the
  session-persisted tab pick (the owner's exact complaint) and does
  NOT persist itself (an auto-pick is not a preference). Once results
  land the normal default returns: one guarded return to Summary when
  the first results arrive, cancelled by any user interaction with the
  strip. A user click always wins from then on (and persists per
  project, session-scoped, as today).
- **The rename**: *Infos* → *Meta* everywhere the section appears (the
  tab label, the panel's section title, testids, docs). Allure parity
  per the owner's word.
- **The design pass**: the panel renders through `MetadataSection`
  (env.* keys first, prefix-stripped, then the rest alphabetically),
  with the honest empty state that names what lands here for live
  runs.

## Capabilities

### ui-shell

- The report's run-summary tab opens on Meta for a resultless run,
  returns to Summary when results land, and keeps the user's explicit
  pick sovereign; the metadata panel follows the Allure metadata
  anatomy via the shared MetadataSection component.
