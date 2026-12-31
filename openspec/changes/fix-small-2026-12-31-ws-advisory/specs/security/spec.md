## ADDED Requirements

### Requirement: A blocking web lockfile advisory is cured by the in-range bump

A HIGH or CRITICAL npm advisory in `web/pnpm-lock.yaml` SHALL be cured
by the bump alone: the lockfile names the fixed version, made by pnpm in
a real install (`pnpm update <package>`), with `web/package.json`
unchanged whenever the range admits the fix — for an overridden package
the override IS the range. Medium and Low advisories
SHALL ride the same bump when the bump stays within the declared range;
never a major bump of a direct dependency. The install cooldown
(`minimumReleaseAge`) SHALL hold for the cure: a fix version newer than
the cooldown takes an exclusion by ruling in the spec, never silently.
An advisory whose fix lies outside the range SHALL be returned as a queue
line naming its fix version, neither forced nor baselined. The leg
SHALL also be read through `pnpm audit --audit-level=high` (`_sec-web`),
which passes with Medium and Low findings alone.

#### Scenario: The gate at the base
- **WHEN** `just _sec-deps` runs on a tree whose `web/pnpm-lock.yaml`
  names `ws@8.23.2`
- **THEN** it exits 1 and prints the two blocking lines,
  `ws@8.23.2 GHSA-25qv-j4h4-x525 HIGH` and
  `ws@8.23.2 GHSA-8862-65x6-997w HIGH`

#### Scenario: The cure at the tip
- **WHEN** the lockfile names `ws@8.23.4` and `web/package.json` is
  unchanged
- **THEN** `just _sec-deps` exits 0 with `security: no npm HIGH+
  advisories`, `just _sec-web` exits 0 with `1 low | 1 moderate`,
  `pnpm install --frozen-lockfile` answers `Already up to date`, and the
  diff outside `openspec/` names `web/pnpm-lock.yaml` alone

#### Scenario: `ws` alone reverted
- **WHEN** `ws` alone is reverted: the cured lockfile names `ws@8.23.2`
  again (it names `ws`'s version on three lines — the `packages:` key,
  jsdom's dependency line, the `snapshots:` key) and every other package
  stays at the tip
- **THEN** the gate exits 1 naming exactly the two `ws@8.23.2` HIGH
  lines, and no other

#### Scenario: The cooldown holds for the cure
- **WHEN** a package's newest in-range version is younger than
  `minimumReleaseAge` and an older in-range version is past the fix
- **THEN** the lockfile names the older version and the change carries no
  `minimumReleaseAgeExclude` entry

#### Scenario: A fix outside the range
- **WHEN** the lockfile's `glob@14.0.9` carries a Medium and a Low
  advisory whose fixes lie in 15.x and the override reads `^14.0.6`
- **THEN** the gate passes (the findings are below HIGH), the override is
  unchanged, and the advisory is returned as a queue line naming the
  override's target range
