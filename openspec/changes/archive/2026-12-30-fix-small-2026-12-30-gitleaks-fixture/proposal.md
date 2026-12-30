# fix-small-2026-12-30-gitleaks-fixture

## Why

Main's security gate is red on `bde9e1d4`: CI run 52633235659, job "just
security (all gates)", `_sec-secrets` (gitleaks v8.30.1, `.gitleaks.toml`):
1 leak, rule `generic-api-key`, `web/tests/journey/touch-floors.e2e.ts`, the
token-creation answer in `stagePreferences` (lot 4's fixture, `0f74883e`).

It is a test fixture, not a secret. The cause is its shape: a `tor_` literal
with a random-looking tail under the name `token`.

## What Changes

- Test only: the fixture token is built at run time (`'tor_' +
  'fixture0'.repeat(5)`), the same length as before. No assertion changes.
- `.gitleaks.toml` is unchanged: no allowlist entry.
- One `journey-battery` delta states the rule (strict validation requires a
  delta).
