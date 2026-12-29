## MODIFIED Requirements

### Requirement: The dashboards landing says none only when there are none
The dashboards landing SHALL state that a project has no dashboards ("No
dashboards yet", the count "0 dashboards", the template picker) only after the
project's board list has been read and holds no board. Until the list is read,
and from the moment boards are known until the board's page has taken the
landing's place, it SHALL show a board-shaped placeholder and nothing about the number of
boards. The same placeholder SHALL stand while the board and its first widgets are read: when
the board has answered, its own head and filter bar take the place of the placeholder's title,
and the placeholder's cards stand until the widgets land. When the read fails it SHALL show
the failure in the house error state, as an alert, with Retry; a Retry that
finds boards SHALL open the landing board exactly as a first read does, with
the incoming query and hash. A board created from the landing SHALL be opened
once, by the verb that created it.

#### Scenario: Boards exist and the board's page is slow
- **WHEN** a project holds one board, the section opens, and the board page's
  code is held back
- **THEN** the landing shows the placeholder for the whole wait, neither "No
  dashboards yet" nor a template card is painted at any moment, and the board
  opens when the code arrives; rendering the landing whenever the list is not
  loading reds the cell

#### Scenario: Retry after a failed read
- **WHEN** the first read of the board list fails, the reader presses Retry and
  the second read answers one board
- **THEN** the board opens; resolving the landing only when the page mounts
  reds the cell (the landing would stand over an existing board)

#### Scenario: A project without boards
- **WHEN** the list is read and holds no board, on a project without test runs
- **THEN** the page reads "Dashboards", "0 dashboards" and "No dashboards yet"
  with the template picker

#### Scenario: From the address to the widgets
- **WHEN** the dashboards section opens on a project with a board, and each read is held
  back in turn
- **THEN** the placeholder's cards are on the page at every step until the widgets land; a
  sentence between them ("Opening…", "Loading dashboard…", "Loading widgets…") reds the cell

### Requirement: A project with test runs and no board opens on a read-only default board
The dashboards landing SHALL, for a project with at least one test run and no
visible board, render the shipped template "Last test runs" as a read-only board
from the project's own data: the template's name as the page's title, a fact
line that says the view is the default one and is not saved, the template's
widgets with their links to test runs, and no widget menu and no edit verb. The
page's one primary action SHALL be "Save as my dashboard", which creates the
reader's personal copy of the template and opens it; "New dashboard" SHALL
stand beside it as the plain verb, so the other templates stay in reach.
Showing the default board SHALL create nothing: the board list, the tabs and
the reader's preferences do not change until the reader saves. A project
without test runs, a project whose number of runs could not be read or is not
carried by the listing (a virtual project) and a server that serves no such
template SHALL keep the template picker. While the number of runs is being read
the landing SHALL show its placeholder.

#### Scenario: Runs and no board
- **WHEN** a reader opens the dashboards section of a project that has test
  runs and no visible board
- **THEN** the "Last test runs" widgets show the project's data under the
  title, the fact line says the view is not saved, "No dashboards yet" is not
  on the page, and the project's board list is still empty; keeping the picker
  for such a project reds the cell

#### Scenario: Save as my dashboard
- **WHEN** the reader presses "Save as my dashboard"
- **THEN** one personal board with the template's document exists and is open;
  a refused save says so in a toast and the read-only board stays

#### Scenario: No runs
- **WHEN** the project has no test run and no board
- **THEN** the landing shows "No dashboards yet" and the template picker
