# Tasks: fix-repo-layout

- [ ] 0. THE OPUS SPEC REVIEW (two rounds at most, A5).
- [ ] 1. THE LAYOUT (zones: the root, the root `.gitignore`,
      `docs-site/.gitignore`, the justfile, `.github/dependabot.yml`,
      the workflows, the docs, `cmd/gendocs-cli`,
      `web/tests/journey/defects-surfaces-capture.mjs`,
      `docker/Dockerfile.ui.dockerignore`,
      `internal/db/migrations_complete_test.go`, `internal/server/`'s
      three `it_*_test.go`, `scripts/check-layout.sh`): R-RL1 to
      R-RL5 and R-RL7's pin RED FIRST, wired into `_ci` and
      `_check-committed-full`, then applied; every moved path's
      references updated (`grep -rn` each old path across the living
      tree: zero left outside historical records; the four lint
      classes' records are not edited). Gates: `just build`, `just
      vet`, `just dev test '.' ./examples/plugins/...` (the six),
      `dev test '.' ./cmd/gendocs-cli`, `dev test
      'Test(Notify|DefectAutomation|CIFeedback)' ./internal/server`
      (the risky leg), the docs build (`just dev docs build`),
      `dev lint` once, the vocabulary gate, `openspec validate
      fix-repo-layout --strict`.
- [ ] 2. THE GLM REVIEW (routine, ruling 1): every reference followed,
      the pin both ways (R-RL7's mutants).
- [ ] 3. THE MASTER LANDS (strict pathspec) WITH R-RL6's baseline step;
      the `_work/shots` move runs in the main checkout BEFORE the
      landing (R-RL1); the licence wording is the owner's answer,
      asked before the landing (R-RL5); archived.
