# ui-shell Specification

## ADDED Requirements

### Requirement: The empty testruns state shows the ready-to-run upload command

The no-filter empty state of a project's testruns page (a project with
zero testruns) SHALL render the exact first-upload CLI command for THIS
project in a copyable code block: the `testorama` binary name, the
`--api-url` flag carrying the server URL the web client itself uses,
the `--project` flag carrying the project's URL segment from the
current route, a `--testrun-ref` value, and a `--results-dir` value —
mirroring the command shape the quick start and the CLI reference
teach.

#### Scenario: A project with no testruns

- **WHEN** the visitor opens a project's testruns page and the project
  has zero testruns and no filter is active
- **THEN** the empty state shows the upload command containing the
  project's URL segment, next to a copy affordance, plus a link to the
  CLI how-to documentation

#### Scenario: A filter that matches nothing

- **WHEN** a filter is active and matches no testruns
- **THEN** the empty state keeps its filter-clearing shape and SHALL
  NOT show the upload command (the project may hold runs)

#### Scenario: Copying the command

- **WHEN** the visitor activates the copy affordance
- **THEN** the exact rendered command text is written to the clipboard
  and the affordance confirms the copy

#### Scenario: A server with a login

- **WHEN** the server's auth mode is not none
- **THEN** the empty state adds one line naming the login step
  (`testorama login`, or CI's `TESTORAMA_API_KEY`), because the bare
  command would be rejected there
- **AND WHEN** the server runs auth=none
- **THEN** no login note is shown
