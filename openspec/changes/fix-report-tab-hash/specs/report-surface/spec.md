# report-surface Specification Delta

## MODIFIED Requirements

### Requirement: The report's tab sections own the full height

The report's left pane SHALL carry the strip **Tests** / **Meta** /
**Defects** / **Attachments**; the ACTIVE tab's content SHALL take the
full height below the strip (its own scroll), and the filter cluster
and the results tree SHALL render ONLY under Tests (the oracle's own
section anatomy: Results, Metadata, Global Attachments, Global Errors
each own the pane).

#### Scenario: The tree only under Tests

- **WHEN** the viewer picks Meta, Defects or Attachments
- **THEN** the results tree and the filter cluster are not rendered;
  the tab's content fills the pane's height below the strip

#### Scenario: The Tests rename

- **WHEN** the report renders
- **THEN** the first tab reads Tests (not Summary)

## ADDED Requirements

### Requirement: The report's tab rides the URL hash

The active run-summary tab SHALL live in the URL hash, never in
session storage; the per-project `tor.report.paneTab` pick SHALL NOT
be read or written. The hash grammar SHALL extend the existing
`#<resultId>` selection law with `&`-joined segments (result ids are
`encodeURIComponent`-escaped, so `&` and `=` never collide):

- `#<rid>` — that result selected, Tests active (the legacy deep
  link, unchanged: every existing share link keeps its meaning)
- `#tab=<key>` — that tab active, nothing selected
- `#<rid>&tab=<key>` — both facts (a test opened from a non-Tests
  tab keeps the tab beside the selection)

An unknown `tab` value SHALL fall back to the no-param default. A tab
interaction (click or the strip's arrow keys) SHALL push a history
entry carrying the explicit `tab=` segment (even for Tests — an
explicit pick must outrank the fresh-run default); with a result open
the rid SHALL ride beside the tab segment. Dismissing a selection
SHALL keep the hash's own tab segment (or none) — a dismissal never
pins the fresh-run default into the URL.

#### Scenario: Opening a run with no tab hash

- **WHEN** the report opens on a run with results and the URL carries
  no `tab=` segment
- **THEN** Tests is the active tab, regardless of any tab an earlier
  visit may have left in the session store

#### Scenario: A shareable tab link

- **WHEN** the report is opened at `#tab=defects`
- **THEN** the Defects tab is active and the hash stays in the URL

#### Scenario: The tab back law

- **WHEN** the viewer clicks a second tab and presses browser Back
- **THEN** the previous tab is active again inside the report — the
  tab click pushed a history entry, Back popped it

#### Scenario: Both facts in one hash

- **WHEN** a test is opened from the Defects tab's test list and the
  URL is shared and re-opened
- **THEN** the report restores the Defects tab AND the selected test

#### Scenario: The fresh-run Meta law under the hash

- **WHEN** a run with zero results opens and the URL carries no
  `tab=` segment
- **THEN** Meta is the active tab and the hash is NOT written (the
  auto-pick is the no-param default, never a navigation); when
  results land, the default returns to Tests exactly once — unless
  the viewer picked a tab (the `tab=` segment outranks the law, so
  an explicit Tests pick stays Tests)
