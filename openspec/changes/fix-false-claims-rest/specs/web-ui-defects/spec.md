## ADDED Requirements

### Requirement: The Overview holds the lifecycle it names

The defect Overview SHALL name one lifecycle: closed under the Closed chip without Open, open under
every other set of chips, none included. Its latest list, its plot and the plot's caption SHALL hold
defects of that lifecycle alone. Its open, closed, suggested and mutes counts SHALL keep reading the
project's whole set.

#### Scenario: No chip, and a fixed defect seen last

- **WHEN** Defects opens with no chip on a project with 2 open defects and 1 fixed one that was seen
  last, at 1440, and at 390 in the Overview's sheet
- **THEN** "Latest open defects" lists the two open ones, the plot reads "across 2 open defects", and
  the facts still read "Open 2" and "Closed 1"; rows that follow the chips red the cell

#### Scenario: A term that matches a closed defect alone

- **WHEN** the filter matches the fixed defect and no other, with no chip
- **THEN** the Overview reads "No open defect matches." and shows no plot

#### Scenario: The Closed chip

- **WHEN** the Closed chip is on and Open is not
- **THEN** "Recently closed defects" lists the fixed one alone, as before

### Requirement: The Overview's plot names the set it counted

The plot's caption SHALL count the defects the shown bars were read for, among those of the
Overview's lifecycle, and SHALL change with the bars, never before them: "across 3 open defects" when that is all of them, "across 15 of 25 open
defects" when it is some. While the shown rows were read under a term the word "matching" SHALL stand
before the lifecycle: "across 1 matching open defect". The accessible label of the bars SHALL name
the same set in the same words, and SHALL claim no total.

#### Scenario: A term

- **WHEN** a term matches 1 of 2 open defects
- **THEN** the caption ends "across 1 matching open defect." and the bars' label with the same set; the
  narrowing ignored in either reds the test

#### Scenario: A term not yet read under

- **WHEN** a term is committed and the read under it has not answered
- **THEN** the caption and the bars' label keep the set without "matching", over the same bars; the
  word taken from the bar reds the test

#### Scenario: A category holds some of them

- **WHEN** the Category filter holds 1 of 3 open defects, and the Overview's own list still shows 3
- **THEN** the caption ends "across 1 of 3 open defects."; a count of the rows reds the test

#### Scenario: The category just taken off

- **WHEN** that Category filter is taken off and the new timeline read has not answered
- **THEN** the caption still ends "across 1 of 3 open defects.", over the same bars; the set taken when
  the read is asked reds the test

#### Scenario: More defects than one timeline read takes

- **WHEN** a project has 55 open defects and no filter
- **THEN** the caption ends "across 50 of 55 open defects."

## MODIFIED Requirements

### Requirement: The Overview never reads a narrowed list as the whole

While the bar of the Defects page holds a term, or the rows of the Overview were read under one, the Overview SHALL claim no
more of its list of latest defects than that they match: with none it SHALL
read "No open defect matches." ("No closed defect matches." for the closed
ones); it SHALL show no "most recent of" note, with a match or without; and
its "Oldest open" fact SHALL leave, as it does under a refused filter; and
its plot SHALL say "matching" of the defects it counts once rows read under a term are shown, never
before. The
open, closed, suggested and mutes counts SHALL keep reading the project's
whole set. With no term, and rows read without one, the Overview SHALL read as before.

#### Scenario: A filter that matches nothing

- **WHEN** Defects opens on a project with 4 open defects with a filter no
  title matches, at 1440, and at 390 in the Overview's sheet
- **THEN** the Overview reads "Open 4" and "No open defect matches.", and
  neither "No open defects", "most recent of" nor "Oldest open" renders; the
  narrowing ignored reds the cell

#### Scenario: A filter that matches one

- **WHEN** the filter matches one of the 4
- **THEN** the list shows that defect with no "most recent of" note, and the plot
  reads "across 1 matching open defect"; the note hidden at none alone reds the test

#### Scenario: The term just taken off

- **WHEN** the reader takes off the term of a filter that matched nothing, and the new read has not answered
- **THEN** the Overview still reads "No open defect matches.", with no "most recent of" note and no "Oldest open"; the narrowing
  read from the bar alone reds the test
