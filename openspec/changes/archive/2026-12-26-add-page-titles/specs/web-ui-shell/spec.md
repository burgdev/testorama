# web-ui-shell Specification (delta)

## ADDED Requirements

### Requirement: Every route has its own browser title

The web UI SHALL set the document's title for every route a reader can
settle on. The title SHALL read the page's own name first, then the
project's name on a project-scoped route, then "Testorama", joined by
" · ", in sentence case and without an em dash.

The page's own name SHALL be the name of the thing the address names: the
test run on its report, the test followed by its run when a test is
selected or opened on its own, the test case, the defect, the dashboard,
the space, or the open section of Settings and Preferences. A list page
SHALL carry its own name, and a selection held only in a list's query
SHALL NOT change it.

The title SHALL follow the navigation and the data: when a name arrives
after the navigation, the title SHALL take it. Until then, and when the
load fails, it SHALL show the entity's short id (the display prefix plus
the last 7 characters) or the page's noun. A title SHALL NEVER contain a
full id that the web UI put there, and a name loaded for one id SHALL
NEVER appear under another id's address. A project SHALL be named by its
listed name or left out.

One table SHALL hold the titles, one entry per named route that is not a
redirect, and one place in the web UI SHALL write the document's title.

#### Scenario: A walk through three routes

- **WHEN** a reader opens the Test runs list of the project "demo", then
  the run "Nightly #141", then the test "api/login" in it, at 1440 or at
  390
- **THEN** the title reads "Test runs · demo · Testorama", then "Nightly
  #141 · demo · Testorama", then "api/login · Nightly #141 · demo ·
  Testorama", and Back restores the run's title

#### Scenario: The run's name arrives late

- **WHEN** a report opens and the run's detail has not answered yet
- **THEN** the title starts with the run's short id, `RUN-` and 7
  characters, and starts with the run's title once the detail lands; when
  the detail fails, the short id stays

#### Scenario: No name crosses over

- **WHEN** a reader switches from one run to another whose detail is held
  back
- **THEN** the title shows the second run's short id, never the first
  run's name

#### Scenario: The project listing is not loaded

- **WHEN** a project-scoped page opens and the project listing has not
  answered, or does not hold the project
- **THEN** the title has no project part, and no full id appears in it

#### Scenario: A route without a title

- **WHEN** a named route that is not a redirect is added to the route
  table without an entry in the title table, or an entry names no route
- **THEN** the unit gate fails and names it

### Requirement: Preferences ends the breadcrumb

On every Preferences address the shell's breadcrumb SHALL end in the plain
leaf "Preferences", marked as the current page, as it does for Settings
and Storage.

#### Scenario: The Preferences trail

- **WHEN** a reader opens any section of Preferences, at 1440 or at 390
- **THEN** the breadcrumb's last segment reads "Preferences" with
  `aria-current="page"`

### Requirement: An unknown address offers a way home

An address that matches no page SHALL answer with a page that says what
happened and what to do next: the heading "Nothing at this address", the
sentence "The link may be old or mistyped. Check the address, or go to
your projects.", and a link "Go to projects" to the projects overview. The
copy SHALL NOT explain the server or the router.

Inside the web app the page SHALL also link to the last project this
browser visited, as "Go to" and the project's name, only while the loaded
project listing holds that project.

The server's own page SHALL also link to `/` as "Go to your start page",
SHALL carry the title "Nothing at this address · Testorama", and SHALL run
no script. It SHALL keep the 404 status, the security headers, the escaped
path and the JSON payload in its source, the payload behind a closed
disclosure. The reserved planes (`/api/`, `/files/`, `/testruns/`) SHALL
keep their JSON answer.

#### Scenario: An unknown address at the server

- **WHEN** a browser opens an address that no plane owns, at 1440 or at
  390
- **THEN** the answer is a 404 page with the heading, the sentence and the
  two links, nothing scrolls sideways, and "Go to projects" opens the
  projects overview

#### Scenario: An unknown address inside the app

- **WHEN** a reader who last visited the project "demo" opens an unknown
  address under a project
- **THEN** the app's page shows the heading, the sentence, "Go to
  projects" and "Go to demo", and the second link opens that project's
  dashboards

#### Scenario: The last project is gone

- **WHEN** the last visited project is no longer in the listing, or this
  browser has visited none
- **THEN** only "Go to projects" shows

#### Scenario: An API client keeps its JSON

- **WHEN** a client requests an unknown path under `/api/`, `/files/` or
  `/testruns/`
- **THEN** the answer is the JSON 404 as before
