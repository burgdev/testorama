# ui-shell Specification

## Purpose
TBD - created by archiving change fix-mobile-parity-2. Update Purpose after archive.
## Requirements
### Requirement: Mobile parity for the switcher, the status numbers, the defect counts, and the scroll hide

On narrow viewports the surfaces SHALL behave per their measured laws: the project switcher panel (App.vue's NSelect)
SHALL size to `min(90vw, max-content)` (`consistent-menu-width`
false) with uniform row overflow (ellipsis, never mixed wrapping —
the "All projects" row styles restore with the closed comment) and
touch targets of at least 44px; the shared status components SHALL
keep a numeric figure at every rung of the responsive ladder (the
compact figure renders whenever the full figure is hidden); the run
page's Defects tab SHALL show both the defect and the suggestion
counts from the feeds' `page.total` (the navigation-badge grammar,
never capped row lengths); the defects list's mobile header SHALL
fold by position past 32px and unfold under 8px with the range
guard — the same composable the tests list uses; a run's suggestion
count SHALL be measurable against its distinct failing signatures
(one suggestion per signature, `kind=fingerprint` in vs out of the
open queue).

#### Scenario: The switcher opens full-width on a phone

- **WHEN** the project switcher opens on a 390px viewport with
  projects named longer than two characters
- **THEN** the panel spans up to 90vw and every project name renders
  fully or clips at the panel edge — never at two characters

#### Scenario: The status pills keep their numbers

- **WHEN** the cases page renders on a narrow viewport with counted
  statuses
- **THEN** every status pill shows its count (labels may drop, the
  number never)

#### Scenario: The run's Defects tab shows both numbers

- **WHEN** a run page's Defects tab renders with attached defects and
  open suggestions
- **THEN** the tab label carries both counts in the nav-badge grammar

#### Scenario: The defects header folds by position

- **WHEN** the defects list scrolls past 32px on mobile
- **THEN** the header block folds (snap, never animate) through the
  same composable the tests list uses; scrolling back under 8px
  unfolds it; the never-shift law holds

#### Scenario: The suggestion count is measurable against signatures

- **WHEN** a run's failing results are measured for distinct
  signatures and the open queue's rows
- **THEN** the unattached signatures correspond to open suggestions
  (with `kind=fingerprint` in and out of the filter reconciled); a
  server-side gap is handed to the triage lane, never fixed here

#### Scenario: The "All projects" row styles restore

- **WHEN** the switcher renders on any viewport
- **THEN** the "All projects" row carries its `.switcher-all` styles
  (the unclosed CSS comment closed) and ellipsizes like its siblings

