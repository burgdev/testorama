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
the workflows beyond their YAML: the retry's block stands whole at every
download site — its marker, its loop, its `pipefail`, its `sleep 5` and
its loud-failure line — the counts equal (sixteen sites over five
workflows at the change: the CI and release workflows' thirteen, the
docs, docs-screenshots and security workflows' one each); the YAML
parses, which the CI's own `actionlint` step reads. A site without the
retry reds the pin; so does a download step added to a workflow without
it.

#### Scenario: A release asset is not served for a moment
- **WHEN** the `just` tarball's download fails on the first or the
  second attempt of a step
- **THEN** the step waits five seconds, tries again, and the job proceeds
  as before once an attempt succeeds

#### Scenario: The download fails every time
- **WHEN** all three attempts of a step fail
- **THEN** the step exits non-zero after one error line naming the URL
  and the three attempts, and the job's red names the download
