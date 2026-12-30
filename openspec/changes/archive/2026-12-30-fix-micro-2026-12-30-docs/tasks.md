# Tasks: fix-micro-2026-12-30-docs

Clone `~/.tmp-ci/docsmicro-impl` at `622dffc8`; logs
`~/.tmp-ci/docsmicro-impl-logs/` (HANDOFF.md); the lane never commits.

- [x] 1. `.gitleaks.toml`'s header and template. (gitleaks-dir.log; the parsed TOML equal)
- [x] 2. `apply_seed`'s four comment lines. (seed-apply.log; devtool-test.log)
- [x] 3. `enterProject`'s comment: done on `main` at `365427f9`; nothing owed. (`git grep settingsProject -- web`: no file)
- [x] 4. `filterAtRest`: the comment and the message. (web-types.log; law-specs.log)
- [x] 5. The four workflows' comments. (actionlint-continuation.log; the parsed YAML equal)
- [x] 6. The archived tasks' ticks; 8.3 left unticked with its reason. (the EVIDENCE lines; the read-failure review record and logs)
- [x] 7. `lane-master` (three sentences), `AGENTS.md`'s A9, `lane-code-reviewer` (its section and its server bullet). (skill-links-continuation.log)
- [x] 8. `STYLEGUIDE.md` and `DEVELOPMENT.md`: nothing owed. (HANDOFF.md)
- [x] 9. The gates: `dev lint`, `openspec validate --all --strict`, vocabulary, typos, skill links, gitleaks, the build, the devtool tests, the type check, the law specs, the token lint. (dev-lint-continuation.log, openspec-continuation.log, vocabulary-continuation.log, typos-continuation.log, skill-links-continuation.log, gitleaks-continuation.log, dev-build.log, devtool-test-all.log, web-types.log, law-specs.log, token-lint.log)
