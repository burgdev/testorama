# Tasks

- [x] Reproduce the defect on the repository: the alpha.6 section at `v0.1.0-alpha.6` against `main` (the notes paragraph and five lines gone, `[#76]` alone kept)
- [x] Rule the cure: RULE one, the recipe keeps every existing pre-release section as it stands at its tag (`scripts/changelog-prerelease.py restore`, after the fold, before the commit, at a pre-release cut alone)
- [x] The step (`restore` in `scripts/changelog-prerelease.py`) and the recipe's call (`justfile`, `_release-cut`)
- [x] The cells (`cmd/devtool/changelog_restore_test.go`, `cmd/devtool/release_checklist_test.go`): green at the tip; each red at the base by the one-line revert, restored
- [x] The release checklist's quiet-box step (`DEVELOPMENT.md`, the lane-master skill) and the handbook's word on the step
- [x] `dev build`, `dev web types` (once), `dev lint` (once, at the end), `openspec validate --strict`, the vocabulary, `dev typos`
