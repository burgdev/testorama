# web-ui-shell Specification (delta)

## MODIFIED Requirements

### Requirement: Filterable test run list

The test run list SHALL support RSQL chip filtering (suggestions from /query/suggest),
group-by with top-N, sortable configured columns, saved/favorite filters, and URL-state
deep links. The filter SHALL render inside the page's `TorFilterBar` as its one
`TorFilter` (the first row under the page header), bound to `?filter=` and `?saved=` as
before; the app top bar SHALL render no filter, and the route meta key `filterable`
SHALL be retired (openspec add-ui-page-anatomy, R-U2).

#### Scenario: Shareable filtered view

- **WHEN** a user filters, groups, and copies the URL
- **THEN** opening that URL restores the same view

#### Scenario: The filter's home

- **WHEN** Test runs renders at any width after the change
- **THEN** the filter sits in the page's `TorFilterBar` under the
  header, the top bar carries no filter on any route, and a deep link
  with `?filter=` restores the same chips in the page

### Requirement: Cards and tables

The test runs list SHALL offer card and table views, persisted per
user; the dashboards SHALL support the same grouping dimension. The
choice SHALL apply from 1024 up; below 1024 the list's body renders as
`TorListRow` two-line rows whatever the choice (openspec
add-ui-page-anatomy, R-U6).

#### Scenario: Switching to cards

- **WHEN** the owner picks the card view on the test runs list
- **THEN** the runs render as summary tiles and the choice persists

#### Scenario: The choice below 1024

- **WHEN** the owner picked Cards and the viewport is 820 or 390
- **THEN** the runs render as `TorListRow` rows, and the Cards view
  returns at 1024

### Requirement: Scrolling tables show the edge that holds more

The scrolling list tables SHALL render a visible right-edge fade
while more columns wait past it, and no fade at rest; the fade SHALL
be visible over plain rows, not only over colored content (the
Block-0 round-2 must B0R2-02: the mask keyed the right edge but
revealed the pane's own background color under the rows). The law
SHALL hold from 1024 up, where a List table may still overflow; below
1024 no List table SHALL scroll sideways (the body renders as
`TorListRow` rows and a pinned identity column never renders), and
`useStickyColumns` and the edge fade SHALL be removed if no table
keeps them (openspec add-ui-page-anatomy, R-U6).

#### Scenario: A narrow table at scroll-0

- **WHEN** a scrolling table overflows at scroll-left 0
- **THEN** a right-edge fade renders over the scrolled content and
  no fade renders when nothing waits past an edge

#### Scenario: No sideways table on a phone

- **WHEN** Test runs or Milestones renders at 390 or 820 after the
  change
- **THEN** the body's container reports `scrollWidth` equal to its
  `clientWidth`, no column is clipped, and no edge fade renders

### Requirement: Design-system law gate with ratchet

`web/tests/designSystemLaw.spec.ts` SHALL enforce the laws in
DESIGN.md §4.3 (L1 to L20, and L21 to L25 as they landed: the audit's
second cluster and the icon laws). Each law has an allowlist of known
violators, kept per owning slice in `web/tests/designLaw/known/<slice>.json`:
one file per slice, the phase-E zones and the foundation slices
alike (`known/S3.json`, `known/S-N.json`, `known/S-L.json`), each
listed in its own slice's zone block in `zones.md`; there is no
shared foundation file.
The test SHALL fail when an unlisted file violates a law, and also when
a listed file no longer violates (the list only shrinks). A legitimate
match SHALL carry an inline `design-law-ok L<n>: <reason>` waiver, and
each zone's `known/<slice>.json` SHALL carry that zone's exact
per-law waiver counts (a `"waivers"` key), which the gate sums per law
and checks exactly; the gate SHALL fail on any difference, and
the spec file itself SHALL hold no waiver totals. Every law SHALL have a
fixture test that proves it flags a violation and passes a look-alike.
At closeout every list SHALL be empty.
The anatomy laws L26 to L36 (openspec add-ui-page-anatomy) SHALL be
scoped instead of listed: `laws.ts` exports them as `ANATOMY_LAW_IDS`
beside `LAW_IDS`, the ratchet run above iterates `LAW_IDS` only, and
SEED writes nothing for them; a separate block scans them over the
views in `web/tests/designLaw/migratedViews.ts` (`MIGRATED_VIEWS`, a
list that only grows, checked against the base (`@{u}` when set,
else the constant), plus
`ANATOMY_EXEMPT`, the deliberate non-pages with their reasons, plus
`KEPT_FILES`, the parity internals no law reads) and each migrated
view's zone components as `zones.md` names them, minus the kept files,
asserting zero violations and zero waivers; no `known/<slice>.json`
SHALL carry an entry for them; the closeout block SHALL assert that
`MIGRATED_VIEWS` plus the exempt paths equal the set of page views
(every `web/src/views/*.vue` file and every routed component outside
`views/`, derived from `routes.ts`), printing the missing views as
open tasks until then.

#### Scenario: A migrated file stays listed

- **WHEN** a zone lane removes the last raw clipboard call from a file still on the L3 allowlist
- **THEN** the gate fails until the entry is removed

#### Scenario: A look-alike is not a front cut

- **WHEN** a file contains `valid.slice(0, 3)` or `grid.slice(0, 2)`
- **THEN** L2 does not flag it, while `resultId.slice(0, 8)`, `row.caseId?.slice(0, 10)`, `caseId.value.slice(0, 10)`, `(suggestion.defectId || '').slice(0, 10)` and `s.defectId!.slice(0, 10)` are flagged

#### Scenario: An unannounced waiver

- **WHEN** a lane adds a `design-law-ok L2:` comment without changing the L2 waiver count
- **THEN** the gate fails, naming the law and the expected count

#### Scenario: An anatomy law has no list to land on

- **WHEN** a migrated view violates L28 and a lane tries to list it
  under a slice's `known` file
- **THEN** the closeout block fails on the L28 entry (no slice may
  carry one), the zero-waiver assertion fails on any `design-law-ok
  L28` comment, and the anatomy block fails naming the view

#### Scenario: The ratchet run does not iterate them

- **WHEN** the gate runs with every view still unmigrated and SEED
  mode is on
- **THEN** the L1 to L25 ratchet run and its known lists are
  unchanged, and no `known/<slice>.json` gains an L26 to L36 entry

#### Scenario: The scoped list is asserted at closeout

- **WHEN** every lane has landed and a routed view is missing from
  both `MIGRATED_VIEWS` and `ANATOMY_EXEMPT`
- **THEN** the gate fails printing that view; with the list complete
  it passes
