## ADDED Requirements

### Requirement: The journey recipe is ready only when its own server answers

The journey server recipe SHALL report ready only when the pid it recorded
holds the listening socket that a connection to its port reaches, that pid runs
the checkout's own journey binary, and `/healthz` answers. Otherwise it SHALL
fail before any seed runs, name the port's holder where the system tells it,
and signal no process. A build stamp SHALL NOT stand for this: two clones at
one commit carry the same one.

#### Scenario: A stranger holds the port
- **WHEN** another server answers `/healthz` on the recipe's port and the
  recipe runs
- **THEN** it fails naming that process, no request of a seed reaches it, and
  it is still running

#### Scenario: A free port
- **WHEN** the recipe runs on a free port
- **THEN** its own server holds the port and the recipe reports ready, and a
  second run finds that server and reports ready again

#### Scenario: The pidfile names another process
- **WHEN** the recorded pid is alive and the port is held by a different one
- **THEN** the recipe refuses

### Requirement: A vitest spec stops what its mounted views started

The report's spec (`web/tests/testRunReport.spec.ts`) SHALL unmount every view
it mounted in its own teardown (`enableAutoUnmount`), so that a cell which
returns or fails early leaves no timer to fire after its environment is gone. A
new spec whose views start intervals or live subscriptions, and an existing one
changed to cure a leaked timer, SHALL do the same (`enableAutoUnmount`,
`onTestFinished` or `afterEach`); the other existing specs, many of which
unmount only at the end of each cell, are not swept here. The teardown SHALL NOT
replace a timer or swallow an error.

#### Scenario: A cell returns without unmounting
- **WHEN** a cell of the report's spec ends with its view mounted
- **THEN** the view is unmounted after it, and at the file's end neither the
  live poll nor the finished run's cadence is pending

### Requirement: A vitest cell reads the same alone and in a whole run

A spec on a fake clock SHALL preload every late part its cells read, because a
first import is real I/O that the clock cannot advance. A cell that claims what
the reader sees while a read hangs SHALL assert that the read was asked.

#### Scenario: The cell runs alone
- **WHEN** the hanging-refetch cell runs as the only cell of its file
- **THEN** it passes as it does in the whole run

#### Scenario: The loading guard is removed
- **WHEN** a mutant shows the Defects placeholder on every read, rows or not
- **THEN** the cell fails

### Requirement: The result view's audit cell states its own time limit

The cell SHALL state its own limit, with the measurement in its comment: the
result view's History, Retries, Defects and external page audit is several
full-page reads in one, and it keeps every one of them.

#### Scenario: Beside another journey file
- **WHEN** the cell runs while a second journey file runs against the same
  server
- **THEN** it passes under its stated limit
