## MODIFIED Requirements

### Requirement: A loading line reads as one sentence

Where a part is too small for a shape it SHALL show one line that names what is being
read: a verb and its object in sentence case, ended by the ellipsis character, in
`--color-text-muted`, on an element with `aria-busy`. A loading line SHALL draw no live dot:
the dot says live, and a part that waits is not live. The progress of a list's walk, in its
count line or under its rows ("loading 25 of 60"), keeps its words.

The `aria-busy` SHALL be on the line's own element or on a region above it that waits for
the same part, and SHALL hold only while that part waits: an element that outlives the
wait, to show an answer or a failure, SHALL NOT stay busy. A line in a popover, a sheet or
a dialog is a loading line like any other, and so is a button's word while it loads more
of a list ("Loading more…"). These are not loading lines: a button's word for any other
action of its own ("Saving…", "Refreshing…"), a verb that opens a further step ("Merge…"),
the mark of a shortened text, a `title` or `placeholder` attribute, an option's label in a
select, a line hidden from assistive technology, and a redirect that reads nothing.

#### Scenario: A small part of a page
- **WHEN** the defect's run timeline has not answered
- **THEN** its section reads "Loading the run timeline…"; the same words in lower case red
  the scan

#### Scenario: The notes of the defect comparison
- **WHEN** a defect's compare view opens and its case runs have not arrived
- **THEN** the note reads "Gathering the case runs…" and no live dot stands before it; the dot
  back reds the scan

#### Scenario: A line anywhere in the app
- **WHEN** a settings section, a preferences section or a popover has not had its answer
- **THEN** its loading line is on or under a busy element; the attribute dropped reds the
  scan, which names the file

#### Scenario: A note that outlives the wait
- **WHEN** a detection policy's candidates read is pending, and then fails
- **THEN** the row that says it is being checked is busy and a built-in window's row is
  not; after the failure neither is; a static attribute reds the cell

#### Scenario: The projects list fails under Virtual projects
- **WHEN** the projects read fails while the section's "Loading projects" line stands
- **THEN** the line is not busy; a static attribute reds the cell
