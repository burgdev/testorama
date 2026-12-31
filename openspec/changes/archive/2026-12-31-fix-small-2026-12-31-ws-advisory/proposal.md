# Proposal: fix-small-2026-12-31-ws-advisory

The SMALL class (A20): one lane, the spec and the code in one record, the
code review alone. The diff is `web/pnpm-lock.yaml` alone: no source, no
route, no behaviour. `git diff -- web/src` is empty and none of the moved
packages sits in the production tree (`pnpm list --prod --depth Infinity`
names none of them), so no pixel moves, the third-party notices are
unchanged, and no UI review is owed (A18).

## Why

Main's SECURITY gate is red on `73d988f2`. `just security`'s `_sec-deps`
leg (`justfile`, `_sec-deps`) runs `osv-scanner scan source -L
web/pnpm-lock.yaml` and FAILS CLOSED on every npm advisory whose
`database_specific.severity` is HIGH or CRITICAL; Medium and Low print
and pass. At the base: 13 advisories across 6 package names (0 Critical,
2 High, 10 Medium, 1 Low). The two that block, both fixed in 8.23.4:

- `ws@8.23.2 GHSA-25qv-j4h4-x525 HIGH` — DoS via event loop blocking when
  parsing WebSocket frames (CVSS 7.5)
- `ws@8.23.2 GHSA-8862-65x6-997w HIGH` — DoS via unaborted decompression
  after payload limit exceeded (CVSS 7.5)

Time-based, nothing landed: the gate passed on `0d280b7e` (the last commit
on `main`'s first-parent line before the advisories, 2026-12-30T23:58Z);
the two advisories were published 2026-12-31T00:19Z and 00:23Z (two
Medium riders, GHSA-p9q2 on `minimatch` and GHSA-ph72 on `glob`, the day
before — 2026-12-30T00:40Z, 21:25Z; the other minimatch, glob and
nonrecursive ones between 00:18Z and 00:30Z), and `web/pnpm-lock.yaml` is
untouched since 2026-12-28 (`aac99c96`). `ws` is imported by one chain
only — `jsdom@27.4.0` (declares `^8.18.3`), vitest's environment — a
development chain. The standing spec rules that such a HIGH blocks all
the same, until the lockfile names the fixed version, by the lockfile
alone (`openspec/specs/security/spec.md`, "Mechanical dependency gates").

## What Changes

1. THE CURE IS THE BUMP, MADE BY PNPM: in the clone's own install,
   `pnpm update ws minimatch @isaacs/nonrecursive-glob-match
   postcss-selector-parser semver`, then `pnpm install --frozen-lockfile`
   (`Already up to date`). `web/package.json` is UNCHANGED: its ranges
   and its six `pnpm.overrides` admit every fix. Two of the bumped
   packages are governed by an override, and the override IS their range:
   `ws` (`^8.23.0`) and `minimatch` (`^11.0.8`).

   | package | base | tip | advisories | the range that admits the fix |
   |---|---|---|---|---|
   | ws | 8.23.2 | 8.23.4 | 2 HIGH | override `^8.23.0` (jsdom declares `^8.18.3`) |
   | minimatch | 11.0.12 and 11.0.13 | 11.0.30 (one version) | 3 MODERATE, on both versions | override `^11.0.8` |
   | @isaacs/nonrecursive-glob-match | 1.1.0 | 1.1.14 | 1 MODERATE | minimatch declares `^1.1.14` |
   | postcss-selector-parser | 7.1.7 | 7.2.1 | 1 MODERATE | eslint-plugin-vue declares `^7.1.7` |
   | semver | 7.8.5 and 7.8.6 | 7.8.6 (one version) | 1 MODERATE | eslint-plugin-vue declares `^7.8.5` |

   The master's rule for the Medium and Low advisories, carried verbatim
   from the brief: "bump them too when the bump stays within the declared
   ranges (`pnpm update <pkg>` without touching `package.json`'s ranges);
   never a major bump of a direct dependency."

   Consequences of those packages' OWN manifests, not bumps of their
   own: `brace-expansion` 5.0.12 and 5.1.4 become 5.1.6 (minimatch@11.0.30
   declares `^5.1.6`); `cssesc@3.0.0` leaves the lockfile
   (postcss-selector-parser@7.2.1 depends on `util-deprecate` alone).

2. THE COOLDOWN HOLDS, NO EXCLUSION: `web/pnpm-workspace.yaml`'s
   `minimumReleaseAge: 2880` (48 h) is not bypassed. Every fix version is
   older than the cooldown (`ws@8.23.4`: 2026-12-18; `minimatch@11.0.30`:
   2026-12-28T23:01Z, 51 h at the bump). The newer `minimatch@11.0.31`
   (2026-12-29T16:50Z, 34 h) was correctly NOT resolved to; 11.0.30 is
   past all three fixes (11.0.14, 11.0.23, 11.0.25). No
   `minimumReleaseAgeExclude` entry.

3. NOTHING ELSE MOVES: no source, no gate, no recipe, no range.

### Considered and declined

- A baseline (`osv-scanner.toml` `[[IgnoredVulns]]`): the standing
  scenario names the cure — the fixed version in the lockfile. A HIGH on
  a package whose range admits the fix is bumped, never baselined.
- A hand-edited lockfile: the lockfile is pnpm's artifact (integrity
  hashes, the snapshots section); the house's way is a real install and
  `pnpm update`, so the artifact is what pnpm itself writes.
- The `glob` fix (15.x) in this change: it is an override change, which
  is a `package.json` range change — a ruling with its own review — and
  it is below HIGH, so the gate passes without it. RETURNED (below).

## The cell and the mutants (A4)

- THE CELL: `just _sec-deps` in the clone — the gate's own leg, with its
  JSON-parsed blocking rule. RED at the base `73d988f2` (exit 1; the two
  `ws@8.23.2` HIGH lines). GREEN at the tip (exit 0, `security: no npm
  HIGH+ advisories`; the table prints `glob@14.0.9`'s Medium and Low
  alone). `just _sec-web` (`pnpm audit --audit-level=high`) is green too:
  `2 vulnerabilities found`, `Severity: 1 low | 1 moderate`, exit 0.
- THE MUTANT, the cure reverted: the base lockfile — the base red (the
  cell's first half).
- THE MUTANT, `ws` alone reverted (`ws` back at 8.23.2 in the tip lockfile,
  every other package at the tip): the gate reds naming exactly the two
  `ws@8.23.2` HIGH lines and nothing else — the red is `ws`'s, not the
  Medium riders'.
- The lockfile's consistency: `pnpm install --frozen-lockfile` at the tip
  — `Already up to date`, exit 0, the lockfile untouched by it.
- Not owed, run as insurance: `dev web types` (green, full check, 97.1 s)
  and `dev lint` (green, `0 issues.`). `ws@8.23.4` loads only under
  vitest's jsdom environment, which no in-lane gate exercises: the
  train's committed-tree check (`dev web test`) is the independent run
  (A9, A17).

## Returned

- `glob@14.0.9`: GHSA-ph72-6qx5-m2gq (MODERATE, 6.3, fixed in 15.0.5) and
  GHSA-w4g8-mp59-hhc3 (LOW, 3.7, fixed in 15.0.14). Its one consumer in
  the lockfile, `js-beautify@2.0.3` (via `@vue/test-utils`), declares an
  older major (`^13.0.6`) and the override `^14.0.6` decides; 14.0.9 is
  the newest 14.x. The fix is the override moved to `^15.0.14`: a
  `package.json` range change with its own ruling and review, on
  development-only chains (js-beautify via `@vue/test-utils`). QUEUE
  LINE: "move the `glob` override to `^15.0.14`".
- OBSERVED, not an advisory, pre-existing at the base and the tip alike:
  `eslint-plugin-vue@10.13.0` declares the peer `vue-eslint-parser@^10.4.2`
  and the lockfile holds 10.4.1 (a frozen install does not re-report
  peers; `pnpm update` surfaced the warning). `vue-eslint-parser@10.4.2`
  exists. A queue line for the next lockfile change; outside this
  change's cure (no advisory, no gate).
- OBSERVED: the report-only `go.sum` leg prints `could not determine
  extractor suitable to this file` (osv-scanner v2.7.0, `-L go.sum`; the
  same with `--lockfile ./go.sum`) at the base and the tip alike. No
  outcome changes — the line is `|| true` and govulncheck is the Go
  authority — but the report-only scan scans nothing. A queue line for
  the gates' owner.
- OBSERVED, already queued as F2 (`fix-micro-2026-12-15`: which number
  moves is the owner's ruling, not a doc fold here): the standing
  `openspec/specs/security/spec.md`, "Supply-chain hardening for installs",
  says `minimumReleaseAge` "of at least 3 days"; `web/pnpm-workspace.yaml`
  carries the ruling "48h is good" (2880). The spec line (2026-11-05)
  predates the ruling (2026-11-06); this change touches neither.
