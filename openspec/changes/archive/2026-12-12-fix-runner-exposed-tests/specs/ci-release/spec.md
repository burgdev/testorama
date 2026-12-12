# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: CI pipeline
GitHub Actions SHALL run build, lint, and tests on every PR (integration tests included),
per docs/specs/09 tiers (single job is enough at this size).

Every CI test leg SHALL reach the same pass/fail verdict regardless of
the runner's ambient CI provider environment variables and host
timezone (`openspec fix-runner-exposed-tests`):
- **CI environment isolation**: upload, watch, and e2e tests SHALL
  isolate their process and child-process environments through the
  single stdlib-only test helper `internal/testutil/cienv` (`Scrub` for
  in-process tests, `CleanEnviron` for child processes) before setting
  any test-specific overrides; the helper's canonical variable list
  SHALL be pinned by a bidirectional exact-set guard over the product
  CI detectors' source (with a non-zero floor per detector symbol so
  neither an unregistered read, a stale list entry, nor an emptied
  detector symbol can pass silently), leaving every product CI detector
  untouched by construction. Every child spawn of the binary under test
  and `scripts/testo.sh` in `cmd/testorama` SHALL route through the
  scrubbed base environment (except caller-supplied explicit
  environments), enforced by a package-wide static guard over
  `exec.Command` and `os.Environ`.
- **Timezone independence**: neither `justfile` nor CI workflows fix
  `TZ`; every test's verdict SHALL be independent of the host's local
  timezone and DST transitions (explicit `time.Location` for wall-clock
  arithmetic and timezone-independent fixture IDs; never local
  wall-clock formatting as a database primary key). Before a release
  cut, the master SHALL run one quiet-window full-battery sweep under
  `TZ=UTC` (Go battery with embedded web bundle plus the web unit
  suite) at the train's committed-tree check and return any exposed
  UTC-only failure under the same per-test law.
- **Zero silent weakenings**: a runner-exposed failure SHALL NOT be
  skipped, muted, or masked with a blindly widened deadline; a
  runner-exposed load-class failure or a missing runner prerequisite
  (such as an absent embedded web bundle under `CI=true` for
  `requireWebBundle`) SHALL be returned by name to its owning lane
  rather than weakening the assertion.

#### Scenario: PR triggers CI
- **WHEN** a PR is opened
- **THEN** CI runs `just check` and blocks merge on failure

#### Scenario: Upload and e2e tests isolate ambient CI provider variables
- **WHEN** `cmd/testorama` e2e tests or `internal/commands` upload and
  watch tests run under ambient GitHub Actions, GitLab CI, Jenkins,
  CircleCI, Buildkite, Azure Pipelines, Bitbucket Pipelines,
  Woodpecker, Drone, TeamCity, Cirrus CI, or AWS CodeBuild variables
- **THEN** `internal/testutil/cienv` scrubs every CI-detector variable
  from the test and child environments (with every `cmd/testorama`
  child spawn routed through the scrubbed base environment, guarded
  statically against un-routed `exec.Command` or raw `os.Environ`
  uses) so tests pass identically with or without runner CI variables,
  while dropping the scrub turns the affected upload and e2e tests red
  under those variables and product CI detectors stay untouched

#### Scenario: Bidirectional scrubber guard catches drift, stale entries, or emptied detectors
- **WHEN** a product CI detector (`internal/vcs`, `internal/commands`,
  `internal/cli`, or `internal/dogfood`) reads a CI environment
  variable absent from `internal/testutil/cienv.Vars`, or `Vars`
  carries a stale variable no detector reads, or a guarded detector
  symbol disappears or yields zero variables
- **THEN** `internal/testutil/cienv`'s exact-set guard fails naming
  the missing variable, stale entry, or missing symbol

#### Scenario: Test verdicts hold identically in UTC and DST timezones
- **WHEN** `internal/ops` (`TestPruneAudit`) and any other test fixed
  under this law run with `TZ=UTC` and with a DST-observing timezone
- **THEN** every fixture primary key and wall-clock assertion uses
  timezone-independent IDs and an explicit `time.Location`,
  `TestPruneAudit` verifies which row survived (fresh ID and
  timestamp, not merely row count), passing in every timezone while
  reverting to local `150405.000` wall-clock IDs or inverting the
  prune predicate fails in `TZ=UTC`

#### Scenario: Missing runner prerequisites and load-class failures are returned, never muted
- **WHEN** a CI runner exposes a test failing on a missing gate
  prerequisite (such as `requireWebBundle` under `CI=true` without an
  embedded web bundle) or on runner CPU saturation
- **THEN** the assertion is neither skipped nor weakened and no
  deadline is blindly widened; the gate-config or load-class defect is
  returned by name to its owning lane
