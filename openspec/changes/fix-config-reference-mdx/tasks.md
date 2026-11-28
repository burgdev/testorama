# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) before implementation; a fresh-context code review follows. The
implementer never commits; the master lands and re-checks the committed
tree. Commands go through `just`.

- [ ] 1. THE GENERATOR'S ESCAPING, and the oracle with it (zone:
      `cmd/gendocs-cli`). `mdxProse` backslash-escapes `<`, `{` and `}`
      outside code spans, applied to every description, type and the
      intro the generator renders; the intro reworded. The compile
      oracle of `add-test-strategy` task 7.2 lands in the same commit:
      `cmd/gendocs-cli/docs_mdx_test.go`, and the `TestMain` that
      builds the fat binary once into a directory removed on every
      exit path. ORACLE (law L4 of the test strategy): the oracle is
      RED at HEAD on `config.md` (the scanner names six lines; the
      compiler stops at line 84) and GREEN after; a bare `<slug>`
      planted in a scratch copy fails the scan and, where the toolchain
      is installed, the compile (both recorded); where it is not
      installed the compile leg skips with its message and the scan
      still runs (recorded in a bare archive copy); the rendered page
      shows `<key>` and `{KEY}` as text under the site's compiler.
- [ ] 2. A sonnet code review of the committed diff; the master lands
      by strict pathspec; `just build`, `go vet`, the package under
      `-race`, gofmt, the vocabulary gate and
      `node scripts/docs-versions-check.mjs` on the committed tree;
      `add-test-strategy` task 7.2 is ticked in the same record.
