## MODIFIED Requirements

### Requirement: The docs build is serialized across lanes

The `_docs-build` recipe SHALL take an exclusive, descriptor-held lock
on `$TMPDIR/testorama-docs-build.lock` before its first step, whichever
recipe or lane invoked it, and SHALL release it on every exit path, so
that a second build started while the first runs waits for it, and
prints that it waits, instead of writing the same files at the same
time. The build regenerates tracked
reference files and writes `docs-site/.docusaurus` and
`docs-site/build`, and the lanes share the working tree.

#### Scenario: A build started by hand

- **WHEN** a lane runs `just docs build` by hand while another build holds the lock
- **THEN** the by-hand build waits for the lock and runs after it, and writes nothing while it waits

#### Scenario: Two lanes run the gate at once
- **WHEN** a second `just check` reaches the docs build while the
  first holds it
- **THEN** the second waits, prints that it waits, and builds after the
  first finishes; neither run fails from the other's writes

#### Scenario: The lock is released
- **WHEN** the holder of the lock and its children have ended by any
  exit path
- **THEN** the lock is released and a waiting run proceeds

#### Scenario: A config key deprecated by the docs framework
- **WHEN** the docs framework deprecates a site config key the site uses
- **THEN** the config moves it to the successor key the framework names,
  before the major version that removes it

