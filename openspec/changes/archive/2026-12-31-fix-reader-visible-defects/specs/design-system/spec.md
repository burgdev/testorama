## MODIFIED Requirements

### Requirement: A Settings table follows its own room

From 1024 up My notifications, My tokens, Label kinds, the property keys and a project's Milestone sources SHALL be
drawn as rows while the box that holds them is narrower than 664 px, in the row layout they have at
640 and below, with its roles, words and floors; from 664 px of room they SHALL be tables.
From 1024 up no column and no verb of the five SHALL be cut, with a mouse or under a finger. A value
that cannot break (a project's id of 40 characters) MAY still widen a table; the page then scrolls to
its verb. In My tokens the dates of the Activity column SHALL wrap between each other, and a gap
SHALL part each from the next; a date SHALL break inside itself only where its lane is narrower than
the date (a phone of 320). The declarations of the row layout SHALL be the same in each place they stand.

#### Scenario: A laptop at 1024
- **WHEN** the five tables render at 1024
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

#### Scenario: The property keys at 1024
- **WHEN** the property keys render at 1024, and then with 663 and 664 px of room, with a mouse and
  with touch on, each with keys whose table needs 580 px with a mouse and 651 with touch
- **THEN** they are rows at 1024 and at 663 and a table at 664, every verb stands inside the card (8
  stood outside it at 1024) and the page does not scroll sideways
