# Tasks: fix-repo-layout

- [x] 0. THE OPUS SPEC REVIEW (two rounds at most, A5): round 1 opus
      FIX-FIRST; round 2 fallback APPROVED-WITH-FOLDS, F1 to F8 folded
      (`_work/briefs/spec-review-repo-layout.round2.md`); opus's
      re-confirmation owed after 01:40.
- [x] 1. THE LAYOUT (zones: the root, the root `.gitignore`,
      `docs-site/.gitignore`, the justfile, `.github/dependabot.yml`,
      the workflows, the docs, `cmd/gendocs-cli`,
      `web/tests/journey/defects-surfaces-capture.mjs`,
      `docker/Dockerfile.ui.dockerignore`,
      `internal/db/migrations_complete_test.go`, `internal/server/`'s
      three `it_*_test.go`, `scripts/check-layout.sh`, `scripts/test-heavy.txt`,
      the two archived `tasks.md` of `2026-11-16-fix-defects-surfaces` and
      `2026-11-18-fix-dashboards-grouping`): R-RL1 to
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
      fix-repo-layout --strict`. DONE (the lane's report:
      `_work/briefs/impl-repo-layout.report.md`; logs under
      `$HOME/.tmp-ci/layout-logs/`): the pin RED FIRST on fed40bd9 with
      the seven violations named (`.captures/`, `.lane-screenshots/`,
      `.serena/`, `docs/`, `plugins/examples/`, `sdk/`, the six), GREEN
      after (4324 files of the index, 4325 of the extract); its mutants
      red and reverted green: the `git mv` before the `git rm` (the
      ELF), `sdk/go/go.mod` re-added, one PNG under `.captures/`
      tracked, a `.captures/x.png` planted in a copy of the extract,
      and a machine-local ignore rule refused; three guards hold (a
      misplaced copy, a broken repository, an empty tree). Every moved
      path's old references grepped to zero outside historical records
      (the sweep in the report). Gates green: `dev build`, `just vet`,
      gofmt, the risky leg (`ok internal/server 179 s`), the six (4
      `ok`, 2 without tests), `./cmd/gendocs-cli` (`ok`; its carrier
      check followed the docs-site-relative snippet line — the one fix
      the first run asked for), the docs build (`SUCCESS`; the built CLI
      and config pages byte-identical to a HEAD build's, the A/B in the
      report), `dev lint` (405 findings in 46 keys, none above the
      baseline), the vocabulary gate (3038 files), `openspec validate
      --strict`. PRE-EXISTING, attributed to HEAD's own build: the
      config page's table renders as pipe paragraphs (the snippets
      plugin re-parses included markdown as CommonMark).
- [x] 2. THE GLM REVIEW (routine, ruling 1): every reference followed,
      the pin both ways (R-RL7's mutants). DONE
      (`_work/briefs/code-review-repo-layout.round1.md`: APPROVED on
      d937ffe7 over fed40bd9): every oracle of the pin and every mutant
      re-derived, red then green, the references read as git facts; I1
      (the `core.quotePath=false` token in the pin and its twin in the
      vocabulary gate) and VT1 to VT3 carried by the fix round
      95c68bb8; the landing train read each one carried in the merged
      tree (`layout-land-logs/06-review-items-carried.txt`).
- [x] 3. THE MASTER LANDS (strict pathspec) WITH R-RL6's baseline step;
      the `_work/shots` move and the on-disk `docs/_docs-cli/`
      deletion run in the main checkout BEFORE the landing (R-RL1,
      R-RL3); the licence wording is the owner's answer,
      asked before the landing (R-RL5; answered, task 4); archived.
      The landing train assembled the tree (the lane's two commits
      cherry-picked onto the tip, the licence lines applied) and read
      the gates (`_work/briefs/impl-repo-layout-landing.report.md`);
      the push, the committed-tree battery and the archive are the
      master's.
- [x] 4. THE LICENCE LINES (R-RL5's owed wording). THE OWNER'S RULING
      (2026-12-04, verbatim, on the three suggestions put to him: "Do
      the 3 points as u suggested"), his approved suggestion carried
      verbatim: `NOTICE` lines 10 to 13 drop only "and the Apache-2.0
      SDK (sdk/go)" (the plugin exception stays whole: separate
      process, defined contract); `README.md:91` becomes `AGPL-3.0 core
      (plugin exception). "Allure" is qameta's` on the line as it
      continues; `PRODUCT.md:91` becomes `AGPL-3.0 core + plugin-API
      exception (SaaS must contribute core changes;` / `internal use
      and closed plugins unburdened). "Allure" is qameta's trademark,
      we are` (its last sentence, citing
      `docs/explanation/specitecture.md`, dropped with the path);
      `SECURITY.md:49` drops "the SDK,". Applied by the landing train;
      each line read after: `NOTICE:12`, `README.md:91`,
      `PRODUCT.md:91` to `93`, `SECURITY.md:49`; `sdk` and `SDK` read
      zero in the four files.

## THE MASTER'S LANDING NOTE (2026-12-05)

Task 3 DONE: landed at 8c12dc74 (the layout: 81 files, 33 renames),
a8d37d04 (the pin's fix) and bb692d40 (the owner's licence wording,
verbatim his approved suggestion: the SDK leaves NOTICE, README,
PRODUCT and SECURITY, the plugin exception whole); the landing train's
three commits cherry-picked clean (each auto-merge an exact union;
`gendocs-cli`'s two reasons following the move); R-RL6's baseline step:
no lint baseline key named a moved path at the landing (the train's
grep read zero) and the baseline file is since deleted (abf9114d: the
plain guarded gate); the layout pin green on the committed tree
(4347 indexed files); the strict docs build green with the dated OpenAPI
copy in lockstep (2026-12-05's quiet leg); the vocabulary gate walks
3052 files. Archived.
