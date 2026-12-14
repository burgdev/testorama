# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) before implementation; a fresh-context code review follows. The
implementer never commits; the master lands and re-checks the committed
tree. Commands go through `just`.

- [x] 1. THE GENERATOR'S ESCAPING, and the oracle with it (LANDED d1aebf6e, with
      the fix round 74d63777, the type-column pin a6447cfd and the
      scanner's ground pin 8c66a317; two reviews by mutation, one cut
      short by a quota, found four items, all closed) (zone:
      `cmd/gendocs-cli`). `mdxProse` backslash-escapes `<`, `{` and `}`
      outside code spans, applied to every description and type the
      generator renders; the intro reworded, guarded by the scanner
      (the proposal's patch rewords it and does not escape it); the
      `mdxProse` comment says the site renders better after the change,
      without the stray paragraphs, not exactly as before. A
      table-driven unit test of `mdxProse`: a code span holding
      `<x>{y}` stays unchanged; bare markers outside it are escaped;
      an unmatched backtick escapes the rest of the line (CommonMark
      reads an unmatched backtick as a literal character), so the
      escaper's backtick rule is pinned; the scanner keeps its simple
      toggle. The compile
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
- [x] 2. A code review of the committed diff (two fresh-context reviews by
      mutation on the fallback reviewer while the Claude quota was out:
      FIX-FIRST on one item, then APPROVED to archive); the master lands
      by strict pathspec; `just build`, `go vet`, the package under
      `-race`, gofmt, the vocabulary gate and
      `node scripts/docs-versions-check.mjs` on the committed tree;
      `add-test-strategy` task 7.2 is ticked in the same record; the
      two follow-ups of the proposal, the published page's tables and
      the editor hook, are in `openspec/FOLLOWUPS.md` (they were
      written with this spec's fold).
