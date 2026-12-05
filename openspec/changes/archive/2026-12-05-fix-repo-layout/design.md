# Design: fix-repo-layout

## 1. The readings (2026-12-03)

- `.captures/` 6 tracked files (fix-defects-surfaces' evidence),
  which `web/tests/journey/defects-surfaces-capture.mjs` (`outDir`)
  writes; `.lane-screenshots/` 8 (fix-dashboards-grouping's); both
  otherwise cited only by their archived `tasks.md`.
- `.serena/project.yml` 1 file; Serena is a disabled MCP server.
- `.semgrep/` 4 rule files; `.github/workflows/security.yml` reads them.
- `docs/reference/{cli,config}.md`: INERT legacy `{% include %}`
  wrappers that `cmd/gendocs-cli`'s `writeWrapper` writes (pinned by
  `TestCommittedWrappersExact`; nothing reads them); `docs/_docs-cli/`:
  the machine-local output of `cmd/gendocs-cli` `run()`. The real
  wrappers `docs-site/docs/reference/{cli,config}.md` are HAND-WRITTEN,
  have front matter, and embed `docs/_docs-cli/*.md` through
  `docs-site/remark/snippets.mjs`, which resolves against the page dir,
  `docs-site/`, and the repo root. The `_docs-cli` recipe's `mkdir
  docs/reference` exists only for `writeWrapper`.
- `plugins/`: `conformance`, `wire` (the kit), `cucumberjson`, `junit`,
  `otr`, `xcresult` (shipped), `examples/{ci-feedback,defect-automation,
  email,txt-report}`; `examples/plugins/{ai-verdict,hello}`. The
  examples are packages of the root module (no go.mod of their own); no
  recipe, workflow or script names `plugins/examples`; three server
  tests build `./plugins/examples/<name>` by path:
  `internal/server/it_notify_test.go`, `it_defectauto_test.go` and
  `it_cifeedback_test.go`; no Go import path names them.
  `plugins/examples/defect-automation/defect-automation` is a 9.6 MB
  ELF, committed by mistake.
- `sdk/README.md`; `sdk/go/`: `go.mod` and a two-line `doc.go`;
  imported by nothing, with live users: `_test-tier2` and `_test-full`
  (`cd sdk/go && go test`), `_sec-go` (`run_govulncheck sdk/go`),
  `_sec-deps` (`cd sdk/go && osv-scanner`), `_sec-semgrep`'s root `sdk`,
  `_sec-licenses` (`cd sdk/go`; greps `sdk/go/go.mod`), `fmt`'s find
  roots, `.github/dependabot.yml`'s gomod entry for `directory: /sdk/go`,
  the security spec's two requirements ("Single local security entry
  point", "Automated dependency updates"), `docker/Dockerfile.ui.dockerignore`
  (`sdk`), `internal/db/migrations_complete_test.go`'s `roots`, and
  `docs-site/docs/developers/test-strategy.md` ("the sdk module").
- `scripts/lint-baseline.txt` (last written at d707912c): NO `plugins/`
  or `examples/` key.
- The four lint classes' `design.md`: Z6 is `examples/**` and
  `plugins/**` (the union is unchanged); all four Z6 halves have landed.

## 2. Rulings

R-RL1. THE SCREENSHOT DIRECTORIES. `git rm --cached` both; both added to
`.gitignore` beside `_work/`; their files moved to
`_work/shots/archived/<change>/` (untracked). The move runs in the
main checkout BEFORE the landing: `git rm --cached` makes other
checkouts DELETE the PNGs on pull. `web/tests/journey/defects-surfaces-capture.mjs`'s
`outDir` follows to `_work/shots/fix-defects-surfaces`. The two
archived `tasks.md` lines gain one sentence: "evidence under
`_work/shots/`, untracked since fix-repo-layout".

R-RL2. `.serena/` deleted; `.semgrep/` kept where it is (the workflow
reads `.semgrep`; a move would be churn without a reason).

R-RL3. ONE DOCS HOME. `cmd/gendocs-cli` stages into
`docs-site/.generated/docs-cli/` (`docs-site/.gitignore` gains
`/.generated/`); `writeWrapper` and `TestCommittedWrappersExact` are
deleted (nothing reads the legacy wrappers); the two docs-site
wrappers' snippet line becomes `--8<-- ".generated/docs-cli/<page>.md"`
(resolved against `docs-site/`) and their comment follows;
`docs_mdx_test.go`'s `generatedPages` and `generateInto` follow; the
`_docs-cli` recipe drops `mkdir docs/reference`; `docs-site/README.md`'s
table and the `snippets.mjs` example follow; the root `.gitignore`'s
`/docs/` block is removed; the tracked `docs/reference/*` are `git
rm`'d. `docs/` deleted; `docs/_docs-cli/` is regenerated nowhere after
this, so the landing deletes it on disk in the main checkout (task 3),
and a copy left in any other checkout shows untracked until deleted (the
pin reads the index and stays green). Gate: `dev test '.'
./cmd/gendocs-cli` plus
the strict docs build. Acceptance: the built CLI and config pages keep
their titles and content. The docs site's URL prefix is unchanged.

R-RL4. ONE HOME FOR EXAMPLES. `git mv plugins/examples/*
examples/plugins/`: the six examples together. Living references
follow: the plugin docs (`docs-site/docs/developers/write-a-plugin.md`,
`docs-site/docs/guides/quality-gates.md`'s plugin README GitHub URL),
`examples/README.md`, the justfile recipes and the workflows that build
or test them, the three READMEs' `cd` lines, and the three server tests
that build `./plugins/examples/<name>` by path:
`internal/server/it_notify_test.go`, `it_defectauto_test.go` and
`it_cifeedback_test.go`. There are NO Go import paths to change: the
examples are imported by nothing and only built by path. The depth
stays 3, so relative paths survive. The move is worth it. `fmt`'s roots
become `cmd internal plugins examples`; `_sec-semgrep`'s roots become
`cmd internal plugins examples/plugins web/src`. The JS and Python demo
suites under `examples/demo` stay out of Semgrep, so no new p/typescript
findings; `examples/synthetic` (Go) is outside today's roots as well and
stays out: no regression, and a separate ruling if it should join.
`plugins/examples/defect-automation/defect-automation`
(9.6 MB, committed by mistake) is `git rm`'d rather than moved.
`plugins/examples/defect-automation/README.md`, `email/README.md` and
`ci-feedback/README.md` are the three READMEs. The four lint classes'
records are not edited: Z6 covers both trees. Historical records
(archived changes, DONE notes, the ledger) keep their old paths: they
were true when written. (`docs/explanation/plugins.md` does not exist,
`plugins/README.md` names no example, and no "demo's seed" references
them: none is cited.) Gate: `dev test
'Test(Notify|DefectAutomation|CIFeedback)' ./internal/server`, the
risky leg.

R-RL5. THE SDK. `sdk/go/` deleted, `sdk/README.md` with it (R-RL7's
pin reads `sdk/` absent); every justfile recipe, the dependabot entry,
and the files above drop `sdk/go` (listed by symbol): `_test-tier2`
and `_test-full` drop their `cd sdk/go && go test` leg (the recipe
order text in `test-strategy.md` follows), `_sec-go` its
`run_govulncheck sdk/go`, `_sec-deps` its `cd sdk/go && osv-scanner`,
`_sec-licenses` its `cd sdk/go` and its `sdk/go/go.mod` grep,
`_sec-semgrep`'s root `sdk` (R-RL4), `fmt`'s root `sdk` (R-RL4),
`.github/dependabot.yml`'s gomod entry for `directory: /sdk/go`,
`docker/Dockerfile.ui.dockerignore`'s `sdk`,
`internal/db/migrations_complete_test.go`'s `roots`, and
`docs-site/docs/developers/test-strategy.md`'s "the sdk module", and
`scripts/test-heavy.txt`'s "the sdk module, which" comment; each
justfile recipe's comments go with its legs. The
security capability's two requirements are MODIFIED, each dropping
"and `sdk/go`": "Single local security entry point" and "Automated
dependency updates". The docs that name the SDK say it is not shipped
and point at `internal/plugin/protocol.go` as the contract. THE
LICENCE WORDING IS A RULING OWED: `NOTICE`'s plugin exception names
"and the Apache-2.0 SDK (sdk/go)". That is licence text, so the master
asks the owner for the wording before landing. The proposed text is
"and the Apache-2.0 SDK, when published,". `README.md`'s "Apache-2.0
SDK" and `SECURITY.md`'s Scope line "the SDK" follow the same answer.

R-RL6. THE BASELINE KEYS. The master confirms at landing that `grep -E
'^(plugins/examples|examples/plugins)/' scripts/lint-baseline.txt`
reads zero; if a key has appeared since, its rename runs the born mode
on a copy, kept only if the diff is exactly the renamed keys at the
same counts. Otherwise the file is untouched.

R-RL7. THE PINS. A repo-layout test (`scripts/check-layout.sh`), run
in `_ci` beside `check-skill-links.sh` and in `_check-committed-full`
beside `check-vocabulary.sh` (`just check fmt` is `gofmt -w`, not a
check leg): the two directories absent from the index and ignored;
`.serena` absent; `docs/` absent; no `plugins/examples`;
`examples/plugins/` holding the six; `sdk/` absent; no tracked ELF
under `examples/plugins/` (`txt-report/txt-report` is a shell script
and stays); each violation named with its path. It reads the INDEX,
never a checkout's disk (the machine-local `docs/_docs-cli/` and
`.captures/` stay on disk in existing checkouts, and a disk check would
red every one), in two listings, as `scripts/check-vocabulary.sh` does:
in a repository (`_ci`, the RED FIRST) `git ls-files` is the tracked set
and `git check-ignore` the rules; in `_check-committed-full`'s `git
archive` extract there is no `.git` (both commands exit 128 there), so
the tree walk is the tracked set at the sha (`.gitattributes` has no
`export-ignore`) and a throwaway `git init -q` lets `git check-ignore
--no-index` read the extract's own `.gitignore` files; an empty list is
a broken gate, never a clean one. It stays beside `check-vocabulary.sh`
INSIDE the archive subshell: that is the committed tree, and outside it
the pin would read the working tree's index. RED FIRST on today's tree
(seven violations: the ELF check alone reads green today, the ELF
sitting under `plugins/examples/`; its mutant is the `git mv` before the
`git rm`), GREEN after. Mutants: re-adding `sdk/go/go.mod` to the index
reds, tracking one PNG under `.captures/` reds, and in the extract mode
a `.captures/x.png` planted in a copy reds.

## 3. Out of scope

The docs site's content, the plugins' code, the lint classes' findings.
