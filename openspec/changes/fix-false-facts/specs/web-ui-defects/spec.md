# web-ui-defects Specification (delta)

## ADDED Requirements

### Requirement: The defect Overview says none only after the answer
The defect's Overview tab SHALL say that a defect has no retained failure or no
retained occurrence only after the reads of the defect's first and last
occurrence have answered with none. Until they have answered once for the open defect, Latest failure and
Provenance SHALL each show a loading line; a later read of the same defect (a
saved rule, a changed state) SHALL leave what stands until it answers. The state of the run timeline SHALL
decide neither: it is another read. When a read fails and the defect's detail
holds no occurrence to fall back on, the section SHALL say that the occurrences
could not be loaded. On a change of defect the previous defect's occurrences
SHALL leave at once.

#### Scenario: The occurrences are slow
- **WHEN** a defect with occurrences is opened, its timeline has answered and
  its first and last occurrence are held back
- **THEN** Latest failure and Provenance show loading lines and no text says
  "No retained"; when the reads answer, both ends are named; testing the
  timeline's loading state instead reds the cell

#### Scenario: Provenance answers before the timeline
- **WHEN** the two occurrences have answered and the timeline has not
- **THEN** Provenance names both ends while Occurrences by run still loads

#### Scenario: Another defect
- **WHEN** the reader steps to the next defect while its occurrences are held
  back
- **THEN** no link of the previous defect stands under the new title (a guard:
  the tab is mounted anew for each defect today, so the cell is green on the
  base)

#### Scenario: The same defect is read again
- **WHEN** the close rule of the open defect is saved and the second read of its
  occurrences is held back
- **THEN** Latest failure and Provenance keep both ends and show no loading
  line; raising the loading state on every read reds the cell

### Requirement: The defect pager counts the whole list
The Defects page's pager SHALL read the open row's position and the number of
rows the active search, filter and chips select. While the registry still walks
its pages and nothing narrows the list in the browser, the total SHALL be the
walk's own total, the number the count line reads after "of". Where the page
cannot know the number yet (a chip or a quick filter narrows rows that are
still loading, the search's words narrow the suggestions and mutes, which the
server does not search, or the walk ended short), the total SHALL be the number loaded
followed by "+". The pager and the count line SHALL never name two different
totals for one unfiltered list.

#### Scenario: The registry is still loading
- **WHEN** 896 rows are being walked, 41 are on screen, nothing is filtered and
  the first is open
- **THEN** the pager reads "1 / 896" beside "896 defects"; counting the rows on
  screen reds the cell ("1 / 41")

#### Scenario: A chip during the walk
- **WHEN** the Open chip is pressed while the walk runs
- **THEN** the total ends in "+" until the walk settles, and is the number of
  open defects after it
