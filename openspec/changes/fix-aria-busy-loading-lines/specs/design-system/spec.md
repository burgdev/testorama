## MODIFIED Requirements

### Requirement: A loading line reads as one sentence

Where a part is too small for a shape it SHALL show one line that names what is being
read: a verb and its object in sentence case, ended by the ellipsis character, in
`--color-text-muted`, on an element with `aria-busy`. A loading line SHALL draw no live dot:
the dot says live, and a part that waits is not live. The progress of a list's walk, in its
count line or under its rows ("loading 25 of 60"), keeps its words.

The `aria-busy` SHALL be on the line's own element or on a region above it, and SHALL hold
only while the part waits: an element that outlives the wait, to show an answer or a
failure, SHALL NOT stay busy. A line in a popover, a sheet or a dialog is a loading line
like any other. A button's word while its own action runs, a `title` or `placeholder`
attribute, and a redirect that reads nothing are not loading lines.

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
- **WHEN** a detection policy's candidates read fails after its rows read "Checking…"
- **THEN** the element that now states the failure is not busy
