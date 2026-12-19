## 1. The workflow

- [x] 1.1 The step "Open or update the one refresh pull request": open-only lookup, edit/create, the refused-create branch (named line, exit 0), any other failure fails
- [x] 1.2 The verdict step and the red annotation read open pull requests only

## 2. Pins

- [x] 2.1 `TestDocsShotsPullRequestLookupsOpenOnly` (static), red at baseline, green
- [x] 2.2 `TestDocsShotsPullRequestStepBranches` (stub `gh`), red at baseline, green
- [x] 2.3 Mutants M13–M17 each red, restored by sha256

## 3. Docs and spec

- [x] 3.1 DEVELOPMENT.md: one sentence on the cycle
- [x] 3.2 The `docs` delta, assembled (`--check --root` rc 0, 0 lost words)

## 4. Gates

- [x] 4.1 actionlint, zizmor, check-vocabulary, typos, `openspec validate --strict`, gofmt
