# Tasks: fix-micro-2026-12-06 (the daily micro)

THE PIPELINE LAW (AGENTS.md rule 2): this spec is reviewed (opus; the
fallback as the box rules) BEFORE any implementation is reviewed; the
code review (GLM, fresh context) follows. The lane works in its clone,
commits AS THE BOT on the branch copy and never pushes; the master
lands by pathspec. Commands through the devtool; `GOFLAGS=-p=4
GOMAXPROCS=4` for anything raw; `dev lint` ONCE, at the end. The web
slice runs by hand, the lane-worker law's form: `cd web && pnpm run
test <spec files> --maxWorkers=2` (`test` is `vitest run`; the devtool's
`dev test` is Go's `testf` and takes a Go package). TWO READINGS serve
the Go items: a fresh clone has no bridge file (`web/distembed_gen.go`),
so its server tests run WITHOUT the bundle: that reading comes FIRST;
`dev build` once; the BUILT reading after.

## 1. The spec

- [x] 1.1 The four artifacts: the proposal (the list of fourteen items,
      sizes and zones), the design (short), this list, the deltas
      (`web-ui-defects`: two MODIFIED and one ADDED; `web-ui-reports`:
      one MODIFIED). ORACLE: `openspec validate fix-micro-2026-12-06
      --strict`; the vocabulary gate (`bash
      scripts/check-vocabulary.sh`) names nothing under the change's
      directory; the MODIFIED blocks diff to the two main specs in the
      phrases the design's appendix A names and nowhere else; the
      design 400 lines or fewer.

## 2. The Go items: items 1, 2 and 3, two readings

- [x] 2.1 ITEM 1, RED FIRST (UNBUILT): `TestUIShell`'s not-built pin
      (`internal/server/it_ui_test.go`) reads `just web build` while
      `serveUINotBuilt`'s page (`internal/server/routes_ui.go`) still
      reads the old remedy. ORACLE: `dev test 'TestUIShell'
      ./internal/server` reds at "not-built shell lacks build
      guidance".
- [x] 2.2 ITEM 1, GREEN: the page's `<code>` reads `just web build`;
      `requireWebBundle`'s `t.Fatal` and `t.Skip`
      (`internal/server/it_analytics_test.go`) read it; the nine
      comment sites of design 1 read it (the generated bridge file's
      header keeps Go's `// Code generated ... DO NOT EDIT.` form).
      ORACLE: the test of 2.1 green on the UNBUILT reading; the gate
      `git grep -n "just web-build" -- . ':(exclude)openspec'` prints nothing once 2.4 has replaced `TestUIShell`'s own skip line (the fifth reader of the old remedy, outside the four and the nine).
- [x] 2.3 ITEM 2: `TestReportStyleRoutingMatrix`
      (`internal/server/it_report_styles_test.go`) loses its
      `web.Built() &&` guard, the `#app` assert with it; that assert is
      a test of its own through `skipWithoutBundle` (the export road of
      design 3: one name in `internal/server/export_test.go`). ORACLE:
      the reading of 2.6. MUTANTS: the style root serving another document while built (the notice, or the vendored app) reds the new test on the BUILT reading; the helper's call as a bare `t.Skip` reads 3 for 4 on the UNBUILT.
- [x] 2.4 ITEM 3: `TestUIShell`'s skip (after its four notice asserts)
      and `TestUIStorageDeepLink`'s skip call the helper through the
      same name; the helper's comment block
      (`internal/server/it_security_usercontent_test.go`) names them as
      riders on the one gate and no longer defers them to a micro
      queue; `requireWebBundle`'s two messages alone, its own local skip kept (Q1 RULED: the letter). ORACLE: the reading of
      2.6.
- [x] 2.5 THE UNBUILT READING FIRST: before any `dev build`, with the
      bridge file absent (`ls web/distembed_gen.go` fails; the report
      says so).
- [x] 2.6 THE TWO READINGS of the four shell-reading tests by name
      (`TestSecurityUserContentCSPExtras`, `TestUIShell`,
      `TestUIStorageDeepLink` and the new test; `-v` rides the package
      argument, as `testf`'s own refusal message has it for `-count=N`):
      `dev test '^(TestSecurityUserContentCSPExtras|TestUIShell|
      TestUIStorageDeepLink|<the new test>)$' './internal/server -v'`,
      UNBUILT, then BUILT after one `dev build`. ORACLE: unbuilt: four
      SKIP lines by the `web-dist-not-embedded` reason, each naming
      `just web build`, and the counts' line reads
      `shell-reading skips 4`; built: four passes, no skip, the counts'
      line carries no shell clause. `gofmt -l internal/server` empty.

## 3. The triage comments and the two specs: items 4 and 7

- [x] 3.1 ITEM 4: `MergeDefects`' head comment and
      `DefectMergeResult`'s two json comments
      (`internal/triage/defect_merge.go`) read the design's appendix A
      (the words may tighten; the law's four facts stay: the
      occurrences pin to the target outright whatever the reason;
      nothing re-enters matching; the registry claim; `pattern-conflict`
      among the reasons). ORACLE: `git diff -- internal/triage/
      defect_merge.go` touches comment lines alone (no statement, no
      string literal); `gofmt -l internal/triage` empty; `dev test
      'TestMerge' ./internal/triage` green (comments alone move
      nothing).
- [x] 3.2 ITEM 7, its two pins cited by name with green logs:
      `TestMergePinsEverySourceOccurrence`'s last leg (the source's
      shape failing again attaches to the survivor; no suggestion
      minted) and `web/tests/defectsSuggestionLifecycle.spec.ts` (the
      dismiss ask). ORACLE: `dev test
      'TestMergePinsEverySourceOccurrence' ./internal/triage` green;
      the by-hand run of that spec file green.

## 4. The docs and config: items 5 and 6

- [x] 4.1 ITEM 5: the eight web oracles of
      `openspec/changes/archive/2026-12-06-fix-web-followups/tasks.md`
      read the by-hand form naming their spec files (design 5's
      mapping); the head note of appendix B; the Go oracle in the file
      stays. ORACLE: a multi-line scan of the file finds no
      `dev test <Focus> web`; every named spec file exists; the same scan over `openspec/changes/**` finds the form nowhere else outside this change's own directory (proposal 5, design appendix B and this task quote the defect, and the archive keeps them).
- [x] 4.2 ITEM 6: `.gitignore`'s "stray runtime artifacts" block gains
      `/devtool` with its reason (the binary `just dev-build` writes
      into the repo root). ORACLE: `git check-ignore -v devtool` names
      the line; in a worktree holding the binary `git status --short`
      is silent for it.

## 5. The web pins and the shim: items 8, 9 and 13

- [x] 5.1 ITEM 8 (P2c): the three legs of design 7 in
      `web/tests/composedResultDetail.spec.ts` (an all-shared Tear
      down; a Set up of one shared nested step and one plain leaf; the
      same shape on Tear down). ORACLE: the by-hand run of the file
      green; RED under each mutant on its leg: Set up's guard on the
      unfiltered list (P2b and leg 2), Tear down's guard on the
      unfiltered list (leg 1), Set up's guard as
      `visibleSetupSteps.length > 0` (leg 2), Tear down's as
      `visibleTeardownSteps.length > 0` (leg 3); both guards as
      `visible*.length > 0` reds on legs 2 and 3; restored, green.
      `ComposedResultDetail.vue` untouched (`git diff --stat` names the
      spec alone).
- [x] 5.2 ITEM 9: the reveal mask's units and region pinned in
      `web/tests/statusDonut.spec.ts` (design 7). ORACLE: RED FIRST on
      the tip under each mutant (the region's height halved; its width
      halved; `maskUnits` removed), green restored; the by-hand run of
      that file and of `donutParity.spec.ts` green. `StatusDonut.vue`
      untouched.
- [x] 5.3 `dev lint` ONCE, at the end; the vocabulary gate (`bash
      scripts/check-vocabulary.sh`) 0; the typos count (`dev typos`)
      not over the dictionary's. `dev check` and `dev visual` are the
      master's, in the quiet window.
- [x] 5.4 ITEM 13 (the master, 2026-12-07): the `*.vue` shim's props type
      (`web/src/shims-vue.d.ts`) reads `Record<string, unknown>`, its
      comment clause naming why (`Record<string, any>` measured and
      refused: the web lint's `no-explicit-any`). ORACLE, BEFORE to AFTER on
      the lane's clone (base `4c003049`): (a) `cd web && pnpm exec vue-tsc
      -b` exit 0 and `pnpm exec vue-tsc -p tsconfig.vitest.json --noEmit`
      exit 0, both sides; (b) `pnpm exec tsc -p tsconfig.vitest.json
      --noEmit`: 73 errors in 15 files to 11 in 4, TS 2353 50 in 9 spec
      files to 0 (`dashboardChartFormSwitch.spec.ts` 12 on lines 210 to
      471, to 0); (c) `lens_diagnostics source=lsp
      paths=[web/tests/dashboardChartFormSwitch.spec.ts]`: 12 findings to
      0. MUTANT (the supporting one): the props type as `{ nope: string }`
      reds the plain server again (658 errors, TS 2353 at 50) and leaves
      vue-tsc at exit 0 on both projects. `pnpm exec eslint
      src/shims-vue.d.ts` 0. The eleven that remain are the proposal's
      list, not fixed; nine of them are item 14's (5.5).
- [x] 5.5 ITEM 14 (the lane, 2026-12-07): the 32 named exports of 21
      SFCs (proposal 14: types, consts, pure helpers) move byte for byte
      into 21 sibling modules (`<name>.types.ts`, `<name>.model.ts`, in
      `ui/` through `@/components/ui/`), the SFCs import what they use
      and re-export the names, the 47 consumer sites import from the
      modules, `useRegistryBulk.ts`'s inline ignore is deleted;
      `TorIcon.vue`'s two stay (listed, with the why at the site).
      ORACLE, BEFORE to AFTER on the lane's clone (base `ee055943`):
      (a) `cd web && pnpm exec vue-tsc -b` exit 0 and `pnpm exec vue-tsc
      -p tsconfig.vitest.json --noEmit` exit 0, both sides; (b) `pnpm
      exec tsc -p tsconfig.vitest.json --noEmit`: 11 errors in 4 files
      to 2 in 2, TS 2614 and TS 7006 to 0 (the two left: item 13's
      props class, proposal 14); `pnpm exec tsc -p tsconfig.app.json
      --noEmit`: 1 to 0; (c) `pnpm exec eslint . --quiet`: 0; (d) `pnpm
      run test tests/testRunsGroupedLevels.spec.ts
      tests/ui/torListRow.spec.ts --maxWorkers=2` green; (e) the lens
      on the 24 touched `.ts` files: TS 2614 0. THE GATES: `rg -U
      --count-matches "import\s+(type\s+)?(\w+\s*,\s*)?\{[^}]*\}\s+from\s+['\"][^'\"]+\.vue['\"]"
      web/src -g '*.ts' -g '*.vue'` summed over its lines reads 50
      before, 5 after (each `torAllureId`'s); the same over `web/tests
      -g '*.ts'` reads 5 before, 3 after (the law spec's fixture
      strings); `rg -n '^\s*export\s' web/src web/tests -g '*.vue'
      | grep -v -E "export default| from '"` prints three lines, 35
      before: `TestRunTable.vue`'s multi-line re-export (pre-existing;
      its `from` sits nine lines below) and `TorIcon.vue`'s two. A
      SUPPORTING MUTANT: one consumer pointed back at the `.vue`
      (`torListRow.spec.ts`): the plain server 3 errors, TS 2614 at 1,
      vue-tsc still exit 0 (it reads the SFC's re-export).

## 6. The landing (the master)

- [x] 6.1 The code review, fresh context (GLM), by mutation on the
      shared caches (A9): the logged gates read; the mutants of 2.3,
      5.1 and 5.2 re-run; a fix round answers its findings.
- [x] 6.2 ITEM 11, THE STYLEGUIDE REFRESH, in the quiet window at the
      composed tree: `dev visual` once. The `TorEntityId` 390 pair's
      diff read against the observed shape (counted pixels from the
      eighth line, `DET- JS7K3Y2`, down and none above; else BLOCKED
      with the diff); the desktop pair refreshed where the run marks
      it; the four `TorEntityIdCard` cells read (the card section, both
      themes, both frames); the six committed in the landing, named in
      its message. ORACLE: the six files (eight where the run marked the desktop pair) under
      `web/tests/visual/__screenshots__/styleguide.vis.ts-snapshots/`
      in the landing's pathspec, each with its diff image in the
      record.
- [x] 6.3 The landing by strict pathspec; the archive
      (`git add -A openspec/changes/fix-micro-2026-12-06`), which folds
      the deltas into `openspec/specs/web-ui-defects/spec.md` (three
      phrases; "The suggestion lifecycle holds" one requirement, its
      two scenarios) and `openspec/specs/web-ui-reports/spec.md` (the
      region clause, one AND). ORACLE, the committed tree: the four
      shell-reading tests by name pass with no skip; the vocabulary
      gate 0; `just lint` 0; `openspec validate --strict` green.
- [x] 6.4 The ledger: item 10's note (design 8) paid in this lane by the
      ruling of 2026-12-06; the proposal's "Not in this
      micro" list routed (the note string; the helper's law as a
      `test-harness` sync; the parity change's styleguide cells; the
      390 frame).
