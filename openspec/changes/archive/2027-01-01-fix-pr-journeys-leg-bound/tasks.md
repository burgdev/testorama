# Tasks

- [x] 1. Move the pin in `cmd/devtool/pr_plan_test.go` to 25; it reds on
  the step's 12.
- [x] 2. `ci.yaml`: the leg step's `timeout-minutes` from 12 to 25.
- [x] 3. Docs: update a sentence in `DEVELOPMENT.md` or the test strategy
  page where it names the leg's bound. Neither names it: no edit.
- [x] 4. Gates: `./devtool test . ./cmd/devtool`, `actionlint`, `openspec
  validate --strict`, vocabulary, typos, `git diff --check`, `dev lint`.
