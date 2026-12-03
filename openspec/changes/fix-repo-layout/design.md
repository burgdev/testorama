# Design: fix-repo-layout

## 1. The readings (2026-12-03)

- `.captures/` 6 tracked files (fix-defects-surfaces' evidence);
  `.lane-screenshots/` 8 (fix-dashboards-grouping's); both cited only by
  their archived `tasks.md`.
- `.serena/project.yml` 1 file; Serena is a disabled MCP server.
- `.semgrep/` 4 rule files; `.github/workflows/security.yml` reads them.
- `docs/reference/{cli,config}.md` wrappers; `docs/_docs-cli/` the
  machine-local output of the justfile's `_docs-cli` recipe, which
  writes `docs/reference` (its comment: "the committed docs-site
  wrappers embed it").
- `plugins/`: `conformance`, `wire` (the kit), `cucumberjson`, `junit`,
  `otr`, `xcresult` (shipped), `examples/{ci-feedback,defect-automation,
  email,txt-report}`; `examples/plugins/{ai-verdict,hello}`. The
  examples are packages of the root module (no go.mod of their own); no
  recipe, workflow or script names `plugins/examples`.
- `sdk/go/`: `go.mod` and a two-line `doc.go`; imported by nothing; the
  security spec's scan list names it as a gomod root.

## 2. Rulings

R-RL1. THE SCREENSHOT DIRECTORIES. `git rm --cached` both; both added to
`.gitignore` beside `_work/`; their files moved to
`_work/shots/archived/<change>/` (untracked). The two archived
`tasks.md` lines gain one sentence: "evidence under `_work/shots/`,
untracked since fix-repo-layout".

R-RL2. `.serena/` deleted; `.semgrep/` kept where it is (the workflow
reads `.semgrep`; a move would be churn without a reason).

R-RL3. ONE DOCS HOME. The `_docs-cli` recipe writes its machine-local
output to `docs-site/.generated/docs-cli/` (ignored) and the wrapper
files to `docs-site/docs/reference/` (tracked, as before: the docs site
embeds them); every recipe that referenced `docs/` follows; `docs/`
deleted. The docs site's URL prefix is unchanged.

R-RL4. ONE HOME FOR EXAMPLES. `git mv plugins/examples/*
examples/plugins/`: the six examples together. Living references
follow: the plugin docs (`docs-site/docs/developers/write-a-plugin.md`,
`docs/explanation/plugins.md`), `plugins/README.md`, `examples/README.md`,
the justfile recipes and the workflows that build or test them, the
demo's seed, the lint zone maps (the four classes' `design.md`: Z6 is
`examples/**` and `plugins/**`, the union unchanged; a map that spells
`plugins/examples` by name is corrected). Historical records (archived
changes, DONE notes, the ledger) keep their old paths: they were true
when written.

R-RL5. THE SDK. `sdk/go/` deleted; the security capability's scan list
MODIFIED to drop it; the justfile's two comments drop the mention; the
docs that name the SDK say it is not shipped and point at
`internal/plugin/protocol.go` as the contract.

R-RL6. THE BASELINE KEYS. The lint baseline keys are package
directories: the four moved packages' keys change name with their
counts unchanged. `write` refuses new keys, so the master lands this
change's baseline in the born mode on a copy, keeping the result only if
the diff against the committed file is exactly the renamed keys (same
counts, old name gone, new name present) and the header.

R-RL7. THE PINS. A repo-layout test (`scripts/check-layout.sh`, run by
`just check`'s fmt leg): the two directories absent from the index and
ignored; `.serena` absent; `docs/` absent; no `plugins/examples`;
`examples/plugins/` holding the six; `sdk/` absent; each violation
named with its path. RED FIRST on today's tree (seven violations),
GREEN after.

## 3. Out of scope

The docs site's content, the plugins' code, the lint classes' findings.
