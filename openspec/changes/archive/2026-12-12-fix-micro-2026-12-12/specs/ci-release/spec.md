# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: Three-tier verify ladder

The repository SHALL expose exactly three verify tiers through `just`:

- `just test` (Tier 1, target <5 minutes on a quiet box): all pure unit
  tests + web vitest + the curated smoke IT manifest, with NO race
  detector, the serial manifest's packages running one at a time after
  the parallel sweep and not in it;
- `just check` (Tier 2, target ~15-20 minutes on a quiet box): Tier 1's
  coverage at -race across every package, the full
  ingest/query/db/auth packages, the security sweeps, with the slowest
  wall-clock server IT families carved out through the slow-family
  manifest, plus a merged coverage profile and its printed total, plus
  the strict docs build;
- `just release` (Tier 3): everything: the full IT battery with no
  carve-outs, e2e, journeys, dogfood, the full web gates, and the docs
  build.

The version-cut flow SHALL be `just release cut [major|minor|patch]
[--pre rc|beta|alpha]` (it tags a release and never runs tests).

Every `justfile` recipe that runs `pnpm install` in the working tree
(`_web-install`, `_web-build`, `_web-build-steps`, `journey`, `scale`,
`visual` and `security-browser` over `web/node_modules`, and
`_docs-install` over `docs-site/node_modules`) SHALL refuse with exit
2 before starting a scratch server, taking a compile slot or invoking
`pnpm` whenever its `node_modules` path is a symlink (live or
dangling), naming the law that a clone running an installing gate
carries a real, private install (`fix-micro-2026-12-12`).

#### Scenario: PR and merge gates
- **WHEN** CI runs on a pull request
- **THEN** it runs Tier 2 (`just check`), the strict docs build
  included (the PR job installs pnpm, node and the docs-site
  dependencies, as the push job does), and uploads the merged coverage
  profile as an artifact
- **WHEN** CI runs on a push to main
- **THEN** it runs Tier 3 (`just release`)

#### Scenario: No test is deleted by the ladder
- **WHEN** any test exists in the server package
- **THEN** it runs in Tier 3; Tier 2 excludes at most the manifest-listed
  slow families; Tier 1 includes at least the smoke manifest

#### Scenario: The docs cannot build
- **WHEN** a docs page does not compile as MDX, a link is broken, or a
  dated API spec is out of step with the committed OpenAPI document
- **THEN** `just check` fails naming the page or the check, before the
  change can land

#### Scenario: A package is in the serial manifest
- **WHEN** Tier 1 runs with a package named in `scripts/test-serial.txt`
- **THEN** that package's tests run in full, once, alone (no other
  package at the same time), after the parallel sweep, which does not
  include it; Tier 2 does not read the manifest

#### Scenario: The journey recipe refuses a symlinked node_modules before installing
- **WHEN** `web/node_modules` is a symlink (live or dangling) and
  `just journey` — or any other working-tree installing recipe
  (`_web-install`, `_web-build`, `_web-build-steps`, `scale`, `visual`,
  `security-browser`) — runs
- **THEN** the recipe refuses with exit 2 before starting
  `_journey-serve`, before taking a compile slot and before invoking
  `pnpm`, naming `web/node_modules` as a symlink and stating the law
  that a clone running the gate carries a real, private install;
  `_docs-install` refuses a symlinked `docs-site/node_modules` the same
  way before invoking `pnpm`
