## ADDED Requirements

### Requirement: The part that ends a dialog wears its corners

The last part of a `TorDialog`'s panel SHALL take its lower corners from the panel where it paints a ground (the
body of a reading dialog, the "Discard changes?" strip), so nothing is painted over the panel's rounded border.
The panel's radius token SHALL be the one source: at 640 and below, where the panel is square, its parts
SHALL be square. The panel SHALL NOT clip its content: the footer's verbs SHALL keep their 44 px under a finger.

#### Scenario: Filter help and the discard strip

- **WHEN** filter help is open, and then the filter's dialog with its "Discard changes?" strip, at 820 with touch
  on, in both themes
- **THEN** the last part's two lower corners have the panel's radius; a square body or a square strip reds the
  cell

#### Scenario: The footer under a finger

- **WHEN** the filter's dialog is open at 820 with touch on
- **THEN** Help, Cancel and Apply each answer 44 px tall; a panel that clips leaves 42 and reds the cell

#### Scenario: A phone

- **WHEN** the same dialogs are open at 390
- **THEN** the panel and its parts have square corners

## MODIFIED Requirements

### Requirement: TorListRow

`ui/TorListRow.vue` SHALL be a slot container (`status`, `id`,
`title`, `meta`, `counts`, `actions`) with no fixed order and no fixed
line form: the host decides the order AND assigns each slot to a line
(one line or two, at every tier; the chapter names the binding). It
SHALL take props `selected` (the shared `.tor-row-on` band and the 2px
inset accent in `--tor-row-accent`), `href` (the row is the link; ids
inside are `action="none"`), `dense`, and `as` (`li` by default; `tr`
renders the slots as `td` cells). A List table's `as="tr"` row SHALL
read `--tor-row-height` on one line at 1024 and up, and below 1024 the
List table's body SHALL render as the two-line form (status, title and
meta on the first line; counts and chips on the second; hairline
separators; no horizontal scroll): this tier switch is the List
tables' only. One List row departs from that order: at 640 and below
a milestone's meta, its lifecycle word, leads the second line, which wraps where it does not fit
(`web-ui-shell`, "A milestone's name keeps its room on a phone"). A Workspace row (`as="li"`, the default) SHALL keep its
host's line form at every tier and SHALL NOT switch. No host file
SHALL set its rows' height by a rule of its own: L30's CSS arm
forbids redeclaring `--tor-row-height` and declaring `.tor-row-on`
outside `ui/`, anywhere in the reach (the arm is reach-wide; only the
structural arm reads the row files), and the two-line height is the primitive's, carried
as the chapter names (a floor of 36px, the Cases row's; a taller
two-line row through a primitive-owned variant named in the chapter,
the defect row's 52px and its 44px at 640 and below, the owner's ask
9, `RegistryRow.vue:577`, `:880`, never a `min-height` in the host
file, task 2.B's grep its gate). Its `meta` and `id` slots SHALL read
`--tor-text-min`. It SHALL state BOTH heights in its chapter so a
virtualized host passes the tier's value as `useVirtualList`'s
`estimate`: the one-line height (`--tor-row-height`: 34px at the root,
32px inside `.tor-type-v1`) and the two-line heights read from the
Workspace rows today (the Cases row, `min-height` 36px with a measured
pitch of 38px; the defect row, 52px above 640 and 44px at 640
and below).
The line mark SHALL be the `lines` recipe, one or two arrays of slot names in visual order, a slot left out following on line 1; the row SHALL carry `variant="tall"` (the defect row's 52px and its 44px at 640 and below, the chapter's variant), `separated` (the narrow List hairline), and under `as="tr"` a default slot for a table whose columns exceed the six names (ruled at the first landing).

#### Scenario: A defect row keeps its order

- **WHEN** `RegistryRow.vue` renders on `TorListRow` at 1440 and again
  at 390
- **THEN** the row reads the id chip first, then the state word, count
  and age, with the title on the second line, as its recorded ruling,
  on two lines at both widths (its line form is its host's)

#### Scenario: The narrow form

- **WHEN** a List body renders at 820 after its lane
- **THEN** the table has become two-line rows: each reads status, title
  and meta on the first line and the counts on the next, with a
  hairline between rows and no horizontal scrollbar on the table's
  container; the same table at 1440 reads one line at `--tor-row-height`

#### Scenario: A Workspace row never switches

- **WHEN** the Cases list and the registry render at 1440, 820 and 390
  after their lanes
- **THEN** their rows read two lines at every width (the name over the
  `fn:` line; the id line over the title), and no tier changes their
  line form

#### Scenario: A table keeps its rows

- **WHEN** a List renders its table at 1440 with `TorListRow as="tr"`
- **THEN** the table keeps its `<tr>` semantics (arrow-key
  navigation, the sortable headers) and its cells are the slot
  components

#### Scenario: A virtualized table keeps its window

- **WHEN** Test runs' virtualized table renders below 1024 after its
  lane
- **THEN** the same `useVirtualList` window drives a `<ul>` of
  two-line `TorListRow` rows at the narrow tier's `estimate`, the tier's
  body mounted alone, and the mounted row count stays near the
  viewport's (the list is never un-virtualized)
