# ci-release Specification (delta)

## ADDED Requirements

### Requirement: Every `just` download in the workflows retries
Every workflow step that downloads `just` from its GitHub release SHALL
make three attempts a short sleep apart and fail loudly after the last:
the failure's one error line names the URL and the attempts, and the
step exits non-zero, so a job that goes red for the download says so by
name. A failed download SHALL NOT pass silently: the pipeline's status
is read with `pipefail`, so an attempt fails whenever `curl` fails,
whatever `tar` makes of the stream. Nothing else of the step changes:
the pinned version, the install path, the step's name and its condition
stay as they were. The pin is a grep, since no gate in the tree parses
the workflows beyond their YAML: the retry's marker, its loop and its
loud-failure line are present at every download site, the counts equal
(at the change, thirteen sites in the CI and release workflows); the
YAML parses. A site without the retry reds the pin; so does a download
step added to a workflow without it. The same step in three more
workflows (`docs.yml`, `docs-screenshots.yml`, `security.yml`, one site
each) is outside the micro's named zone: the micro returns it to the
master as a finding, and the gap it names is closed by the master's
next word, never by a worker's own call.

#### Scenario: A release asset is not served for a moment
- **WHEN** the `just` tarball's download fails on the first or the
  second attempt of a step
- **THEN** the step waits five seconds, tries again, and the job proceeds
  as before once an attempt succeeds

#### Scenario: The download fails every time
- **WHEN** all three attempts of a step fail
- **THEN** the step exits non-zero after one error line naming the URL
  and the three attempts, and the job's red names the download
