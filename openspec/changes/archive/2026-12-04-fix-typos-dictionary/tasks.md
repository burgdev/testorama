# Tasks: fix-typos-dictionary

- [x] 1. THE DICTIONARY (zones: `_typos.toml`;
      `openspec/changes/fix-typos-dictionary/`; the four files of
      R-TD4: `internal/ops/quota_test.go`, `internal/query/compare.go`,
      `internal/query/dashboards.go`, `openspec/specs/analytics/spec.md`):
      the file as R-TD1 to R-TD5, the four misspellings fixed in their
      files, R-TD6's two records left as they are. ORACLE: the engine's
      count over the tracked tree, pi-lens's own runner on one file,
      the probe set, the vocabulary gate, `openspec validate
      fix-typos-dictionary --strict`.
      DONE (2026-12-04, the lane; one commit on the tip `cb69e149`, in
      the clone): the tree reads 3251 before and 2 after (R-TD6's two);
      `internal/db/plugin_rules_test.go` reads 45 through pi-lens in
      the worktree and 0 in the clone, pi-lens's own log naming the
      file (`mode=project_config configPath=.../_typos.toml`); the
      probe set fires on exactly the lines that must fire; the
      vocabulary gate OK; validate valid, with the one delta R-TD7
      names. `dev lint` and the test gates
      were NOT run: the quiet window (the Go edits are two comments and
      one subtest's name). ORACLE:
      `_work/briefs/impl-typos-dictionary.report.md`.
