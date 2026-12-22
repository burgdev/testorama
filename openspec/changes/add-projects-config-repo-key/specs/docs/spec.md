# docs Specification (delta)

## MODIFIED Requirements

### Requirement: The configuration page documents projects.yaml

The self-hosting Configuration page SHALL carry a "Projects as
configuration" section: the file's example (two declarations, one
with a space and a repository, one without),
the law in prose — the declaration is whole and wins at each
application; a project absent from the file is untouched; removal is
not in the file; a refusal names the file, the line and the entry; a
space is created first and named by slug or id; a repository is the
`repo` pair the Links form takes, judged by the same law at the load,
and an entry without `repo` leaves the project's repository as it is
(the file sets a repository, it never removes one); the file is written
atomically (a temporary file renamed over it); several replicas
converge — the boot and reload behaviour with the status route's
`projects_error`, the mixed-version note (add the `repo` key once
every replica runs a version that reads it: an older replica refuses
the file and keeps its last-good snapshot), and no hostname, project
name or repository address of a real deployment. The page's "Restart to apply" rule SHALL name
`projects.yaml` among the hot-reloaded files, and the Projects and
settings guide SHALL point at the section in one sentence and, in its
repository section, name the file's `repo` key in one sentence. The
example block SHALL be a pin: a loader test extracts it from the page and
loads it.

#### Scenario: A reader declares two projects from the page
- **WHEN** a reader copies the section's example into the config dir and restarts the server
- **THEN** the boot creates the declared projects with their space, and a reader who then edits a name sees it applied without a restart

#### Scenario: The example never drifts from the loader
- **WHEN** the loader's grammar changes and the page's example is not updated
- **THEN** the pin that loads the page's example fails

#### Scenario: A reader declares a project's repository from the page
- **WHEN** a reader copies the section's example into the config dir and restarts the server
- **THEN** the declared project carries the example's repository (`https://git.example.com/team/checkout`, `gitlab`) on the project read and the Links form, and a reader who changes the address in the file sees the new pair applied without a restart
