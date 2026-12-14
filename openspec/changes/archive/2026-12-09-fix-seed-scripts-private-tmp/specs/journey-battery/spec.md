# journey-battery Specification (delta)

## ADDED Requirements

### Requirement: The seed scripts keep their scratch private to the run

A seed script SHALL write every file a run creates — the response
capture an id is read from, the id, a request body, a fixture's upload
files — under ONE directory the run owns, made with `mktemp -d` under
`${TMPDIR:-$HOME/.tmp-ci}` (the parent created when absent), and SHALL
remove it on every exit path: a normal end, a failed command, an
explicit `exit`, and an interrupt (INT, TERM or HUP; SIGKILL excepted).
The scripts this binds — `web/scripts/demo-seed.sh`,
`web/tests/journey/seed-journey.sh` and `scripts/demo-triage-repair.sh`
— SHALL name no path under `/tmp`. Nothing else SHALL change: the same
requests in the same order, the same lines said, the same exit codes.

#### Scenario: Two seeds run at once
- **WHEN** two runs of one seed script run at once under ONE shared
  `TMPDIR` (every lane's, under the justfile's one `export TMPDIR`),
  each against its own fresh server, and each create is answered to
  both runs together
- **THEN** each run ends with exit 0, and the ids it read from its
  response capture are its own server's: every testrun id a run
  addresses on its server is one that server minted, none is empty, no
  server is addressed with another's id, and no directory of either run
  remains under the `TMPDIR` they share

#### Scenario: The run is interrupted, or fails
- **WHEN** a run is sent TERM to its process group while a request is
  in flight, ends on a failed command, or exits explicitly before its
  work is done
- **THEN** no directory of the run remains under the `TMPDIR` the run
  was given

#### Scenario: A fixed path is written back
- **WHEN** a `/tmp/` literal is written back into one of the three
  scripts
- **THEN** the source pin reds, naming the file and the line
