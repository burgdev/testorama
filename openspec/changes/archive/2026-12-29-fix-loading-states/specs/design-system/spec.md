## ADDED Requirements

### Requirement: A placeholder has the shape of what it stands for

`TorSkeleton` SHALL draw one of six shapes, chosen by its host: `table` (columns under a
head row), `rows` (two-line list rows), `detail` (a title, a line of facts, sections),
`lines` (text), `board` (a title and cards) and `cards` (a grid of cards in the columns of
the cards to come: Projects from 1024 up). A host SHALL choose the shape of the
content that follows. Below 1024, where a List shows two-line rows, the `table` shape
SHALL draw the `rows` form by itself. How many rows a placeholder draws SHALL be its host's
constant, eight by default, and SHALL NOT follow or suggest the length of the list to come.
One place draws a number it has read: "The failed tests hold their place on a phone".

The blocks SHALL be hidden from assistive technology. Beside them SHALL stand the word
"Loading…", for assistive technology only, in a region that carries `aria-busy`; the
region SHALL NOT be a live region.

One shared class SHALL give every placeholder block its fill, `--color-border-default`
(on `--color-bg-primary` 1.40:1 in light and 1.93:1 in dark), and its one motion, a
change of opacity. Under reduced motion the blocks SHALL stand still. When the content
arrives it SHALL take the placeholder's place without an entrance of its own.

#### Scenario: A list on a phone
- **WHEN** Test runs opens at 390 and its first read has not answered
- **THEN** the placeholder shows rows and no columns; at 1440 it shows columns; the
  columns at 390 red the cell

#### Scenario: A list of 37 rows
- **WHEN** Test cases opens, its first read has not answered, and the project holds 37
- **THEN** eight rows stand, as they do for a project of 2; a row count taken from a read reds
  the cell

#### Scenario: A page that is no table
- **WHEN** the test case page opens and its reads have not answered
- **THEN** the placeholder shows a title, facts and sections, and no columns

#### Scenario: Reduced motion
- **WHEN** reduced motion is on and a placeholder stands
- **THEN** no animation runs on it, and "Loading…" can be read by assistive technology

### Requirement: A loading line reads as one sentence

Where a part is too small for a shape it SHALL show one line that names what is being
read: a verb and its object in sentence case, ended by the ellipsis character, in
`--color-text-muted`, on an element with `aria-busy`. A loading line SHALL draw no live dot:
the dot says live, and a part that waits is not live. The progress of a list's walk, in its
count line or under its rows ("loading 25 of 60"), keeps its words.

#### Scenario: A small part of a page
- **WHEN** the defect's run timeline has not answered
- **THEN** its section reads "Loading the run timeline…"; the same words in lower case red
  the scan

#### Scenario: The notes of the defect comparison
- **WHEN** a defect's compare view opens and its case runs have not arrived
- **THEN** the note reads "Gathering the case runs…" and no live dot stands before it; the dot
  back reds the scan
