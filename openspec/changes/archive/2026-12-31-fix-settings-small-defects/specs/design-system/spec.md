## ADDED Requirements

### Requirement: An off row is quiet by its ink

A row of a Settings or Preferences table that is off, muted or hidden SHALL say so by a word and
by its ink: its name, its values and its column words SHALL wear `--color-text-muted`, and nothing
in the row SHALL be dimmed by opacity. Every text of the row SHALL read at least 4.5:1 in both
themes, under the pointer too. Its verbs, icons and chips SHALL keep the ink and the ground they
have in a live row. One shared rule SHALL carry this for My notifications, Requirement sources at
both scopes and Milestone sources; a hidden kind in Label kinds SHALL wear the same ink on its key
and its display name. A row that is being saved or dragged, and a disabled control, keep their
own rules.

#### Scenario: A muted subscription
- **WHEN** Preferences, Notifications shows a muted subscription at 1440, and at 390 with touch
  on, in either theme
- **THEN** each of its words reads at least 4.5:1 (the column's word read 2.04:1 in light), and
  "Unmute" has the ink and the ground of "Mute"; an opacity of 0.5 back on the row reds the cell

#### Scenario: A source or a rule that is off
- **WHEN** Requirement sources, at either scope, or Milestone sources holds an entry that is off
- **THEN** its name wears the muted ink, a live entry's does not, and "Off" and Delete are as live
  as in any other row

#### Scenario: A hidden kind under the pointer
- **WHEN** the pointer rests on the display name of a hidden kind in Label kinds
- **THEN** the name reads at least 4.5:1 on its hover fill; the muted ink kept there reads 4.09:1
  in light and reds the cell

### Requirement: A Settings table follows its own room

From 1024 up My notifications, My tokens, Label kinds and a project's Milestone sources SHALL be
drawn as rows while the box that holds them is narrower than 664 px, in the row layout they have at
640 and below, with its roles, words and floors; from 664 px of room they SHALL be tables.
From 1024 up no column and no verb of the four SHALL be cut, with a mouse or under a finger. A value
that cannot break (a project's id of 40 characters) MAY still widen a table; the page then scrolls to
its verb. In My tokens the dates of the Activity column SHALL wrap between each other, and a gap
SHALL part each from the next; a date SHALL break inside itself only where its lane is narrower than
the date (a phone of 320). The declarations of the row layout SHALL be the same in each place they stand.

#### Scenario: A laptop at 1024
- **WHEN** the four tables render at 1024
- **THEN** each is rows, no wider than its box, and every verb stands inside it (My tokens stood
  329 px past it, with both Revokes out of sight); the container's name dropped from a host reds
  the cell for that table

#### Scenario: The global Milestone sources at 1024
- **WHEN** the global Milestone sources renders at 1024 and at 1180, with a mouse and with touch on
- **THEN** it stays a table and is not cut; the container's name on both scopes reds the cell

#### Scenario: My tokens at 1280
- **WHEN** My tokens renders at 1280 with a token of three scopes, two projects and three dates
- **THEN** it is a table, Revoke answers at its centre, and no date is broken; the dates kept on one
  line red the cell

#### Scenario: My tokens on a phone
- **WHEN** My tokens renders at 390 with touch on, with the same token
- **THEN** each of its three dates stands whole on one line (the last stood on two)

#### Scenario: Under a finger at the line
- **WHEN** Label kinds renders with touch on and 663 px of room, and then with 664
- **THEN** it is rows, then a table, and is cut in neither

### Requirement: The confirm strip carries its own ground

`ConsequenceStrip` in its amber tone SHALL paint an opaque ground, mixed from the amber and
`--color-bg-primary`, so that its sentence, its own or one its host puts in the slot, reads at
least 4.5:1 in both themes on whatever surface the strip stands. The plain tone keeps its ground.

#### Scenario: A question on the page's ground
- **WHEN** Delete is pressed on a global requirement source, in the light theme
- **THEN** the sentence reads at least 4.5:1 (it read 4.38:1), as it does for a project's source,
  whose table stands on a card; the translucent wash back reds the cell
