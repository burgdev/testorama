## MODIFIED Requirements

### Requirement: TorPageHeader

`ui/TorPageHeader.vue` SHALL render a page header with exactly one h1
at `--tor-text-xl`/600/`--tor-tracking-tight`. It SHALL take props
`title`, `count` (`{ n, noun }`, rendered "n noun" through one
pluralize helper), `meta` (a `TorMetaLine` pass-through), `level`
(1 by default) and `oneRow` (false by default), and slots `nav` (above the title), `actions` (the
primary action first, then `TorToolbarMore`; right-aligned; wrapping
under the title below 1024) and `description` (one line). With `oneRow`,
which Test runs alone passes (openspec simplify-phone-lists), the header
SHALL below 1024 be ONE wrapping row in `TorPaneHeader`'s compact form: the h1
first, the actions at its right, the count line under both at the header's
width, then the description. Actions that do not fit beside the title SHALL
wrap under it, right-aligned, and the count line SHALL NOT decide whether
they fit. It SHALL own
the page-title rule and the spacing below the header; no other file
SHALL copy the rule. The count SHALL read `--tor-text-sm` on the
secondary text color with `.tor-nums`.

#### Scenario: The count pluralizes

- **WHEN** a List renders `count="{ n: 7, noun: 'test run' }"` and
  another `count="{ n: 0, noun: 'test run' }"`
- **THEN** the headers read "7 test runs" and "0 test runs" in the
  count line under the title

#### Scenario: The actions wrap on a phone

- **WHEN** the header renders at 390 without `oneRow`, with a primary action
  and a `TorToolbarMore`
- **THEN** the actions sit under the title, right-aligned, and the
  title stays on one line or ellipsizes, never beside them

#### Scenario: The actions stand beside the title on Test runs

- **WHEN** Test runs renders at 390 and at 360
- **THEN** the actions share the title's row, right-aligned, the title reads
  whole and the count line stands under both; with the column form back the
  actions sit under the title and red the cell

#### Scenario: Actions that do not fit wrap

- **WHEN** the header renders with `oneRow` at 390 and its actions are wider
  than the room beside the title
- **THEN** they sit under the title, right-aligned, the title stays on one
  line and nothing passes the page's edge

#### Scenario: A count that changes moves nothing

- **WHEN** the count line at 390 changes from "18 test runs" to "18 test runs"
  with "loading 1,000 of 4,000" while the list loads
- **THEN** the title and the actions keep their places

#### Scenario: The wide header is unchanged

- **WHEN** the header renders at 1024 and at 1440
- **THEN** the actions hang from the count line's row as before

#### Scenario: The styleguide shows it

- **WHEN** `/_styleguide?s=TorPageHeader` opens in either theme
- **THEN** the section renders the header with a count, a primary
  action, a description and a more menu, and L9 finds its chapter
