# The reference report — allure@3.34.1

Every file here is the genuine output of the `allure@3.34.1` CLI
(`allure --version` → `3.34.1`; its `@allurereport/plugin-awesome`,
`core-api`, `core` and `web-commons` all `3.34.1`) over the frozen corpus
`../allure-pytest`, generated on 2026-12-16 into a scratch directory and
copied verbatim:

```sh
npx -y allure@3.34.1 generate internal/reports/testdata/conformance/allure-pytest -o <scratch>
```

Generate it in a directory that is NOT a git repository: the CLI writes a
`git` key into the shell's options when it finds one, and our shell writes
none — `TestShellMirrorsReference` compares the options on keys and order.

What is kept: `index.html` (the CLI's shell — the reference the shell
mirror `ShellHTML` is compared with, byte for byte outside the recorded
deviations D1–D6), the root `summary.json` and `test-results.json`, every
widget under `widgets/`, and `data/` (the result details, the environment
groups, the one attachment the corpus carries). What is not: the webpack
static tree the CLI copies beside them (`app-*.js`, the chunks, the
notice files) — those bytes are the vendored build itself
(`internal/reports/vendor/awesome/`, from `@allurereport/plugin-awesome@3.34.1`'s
`dist/static/report.tar`), not a product of the corpus.

Regenerate on every re-vendor, with the MATCHING CLI (never an older one):
the rule is the release that ships the app's `@allurereport/web-components`
version (`web/package.json`), recorded in `internal/reports/vendor/awesome/VENDORED.md`.
Deterministic given the frozen corpus, except the per-generation values:
the result `id`s are the CLI's (derived from the corpus's uuids — stable),
while `index.html`'s `createdAt`, `cacheKey`, `reportUuid` and `ci.jobRunUid`
and `widgets/charts.json`'s chart ids are minted per run., and so are the step `id`s inside the result details; the ORDER of some arrays (the per-tab nav, the search indexes, the summary's id lists, the charts map) varies from one generation to the next — the conformance test compares them by name or set, so a regenerated reference passes unchanged (measured at the code review: a second generation, green under P3 and P7).

The previous reference was `allure@3.16.0`'s (vendored 2026-10-31); the
differences between the two are the release notes' — recorded in the
conformance test's deviation list (`internal/reports/conformance_test.go`).
