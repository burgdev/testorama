# Tasks: fix-micro-2026-12-16

THE LAWS: private clone at `~/.tmp-ci/micro-1216` on branch
`fix-micro-2026-12-16` from `5b706c7d4d6e9e866ea8f5c542f916ae6c0e8a78`
(that commit is `main`'s tip at the dispatch; its parent is `372103c4`, the
train's merge; the change contains only its own files on top of it); the
worktree READ-ONLY; logs under `~/.tmp-ci/micro-1216-logs/`;
`TMPDIR=~/.tmp-ci`; no design; zero `web/src`; zero product code; tests only
through the devtool (the recipe's own command line by hand where the devtool
has no single-file entry: a focused vitest file with `--maxWorkers=2`, the
one journey file against the recipe's private server). The owner's words are
spec content, carried verbatim in the proposal.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Both confirmation records read first, in full:
  `_work/briefs/train-confirmation-1216-opus.md` (CONFIRMED; D3; the two
  nits; risks 3 and 4) and `train-confirmation-1216-sonnet.md` (CONFIRMED;
  §3's optional positive control).
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).
  The private install in the clone's own `web/node_modules` (a directory,
  never a symlink): `pnpm install --frozen-lockfile --prefer-offline`, exit 0,
  pid 4102028 (`01-pnpm-install.log`).
- [x] 1.3 Baselines on the unmodified tree: the unit spec
  `tests/thirdPartyNotices.spec.ts` 11 passed (`02-baseline-unit-notices.log`);
  `just _sec-licenses` rc 0 (`03-baseline-sec-licenses.log`).
- [x] 1.4 The facts read, not assumed: `@allurereport/web-components` →
  `mermaid@12.4.1` → `elkjs@0.12.2` (`pnpm-lock.yaml`); the production tree
  is 282 package versions under 12 licence ids, two of them choice-ids —
  `elkjs` (`EPL-2.0 OR GPL-3.0-or-later`) and `dompurify@3.5.1`
  (`(MPL-2.0 OR Apache-2.0)`, no GPL arm, no ruling); no `patchedDependencies`
  nor override touches either package (installed unmodified).
- [x] 1.5 Item 5's fact from GitHub, read-only:
  `gh api repos/burgdev/testorama/code-scanning/alerts?state=dismissed` — six
  `go/request-forgery` alerts, #48–#53, `dismissed_reason` "false positive",
  by `TBxy`, 2026-12-16 02:35:17–02:35:48Z, their lines inside the six
  functions `DEVELOPMENT.md` names (`archive.go`, `estimate.go` ×3,
  `listing.go` ×2); `state=open`: 0.

## 2. The items

- [x] 2.1 Item 1 — the preamble (`renderNotices`): nine rendered lines of 80
  columns or fewer; the install tree, the package that reaches no asset, the
  bundler's helpers bundled unlisted, ONE admitted package. The Go pin's four
  strings stay in the file; ONE unit pin moved with its string in this commit
  (`uses it under its non-GPL arm: …` → the four new statements, both old
  sentences refused), named in the proposal. Unit spec 11 passed
  (`04-after-unit-notices.log`).
- [x] 2.2 Item 2 — `DEVELOPMENT.md`'s notice paragraph and the gate's reason
  (`PKG_EXCEPTIONS` in `just _sec-licenses`): installed through `mermaid`,
  reaching no built asset as measured, the notice naming it regardless; the
  doc adds the converse gap and the re-measure.
- [x] 2.3 Item 3 — SEVEN call-site comments (the brief's five plus
  `attachmentBack` and `settings-filter-group-membership`, which the brief's
  own grep names; the proposal's "silent on" section records it):
  `nav`, `listsMobile`, `audit-cells`, `mobileDefectsComments` ×2 → "the
  designed probes and every cancellation (`isDesignedAbort`, by failure
  kind) exempt, the rest counted"; `attachmentBack` → "every cancellation
  (`isDesignedAbort`, by failure kind)"; `settings-filter-group-membership` →
  "network failures except a cancellation (`isDesignedAbort`, by failure
  kind)". `grep -rn "designed client-close" web/tests/`: 0 after.
- [x] 2.4 Item 4 — the delta, through the rooted assembler (task 6.3).
- [x] 2.5 Item 5 — the CodeQL paragraph: "were dismissed by the owner in the
  Code scanning UI as **False positive** on 2026-12-16 (alerts 48–53)".
- [x] 2.6 Item 6 — the positive control (`fetchGuard.e2e.ts`, third cell): a
  witness listener, the positive line, the exactness line through a captured
  listener; `vue-tsc -b` rc 0 and eslint clean on every touched file
  (`05-fast-vue-tsc.log`, `06-fast-eslint-touched.log`). One example of the
  exactness line changed after the spelling gate flagged it (6.6): a suffix
  glued to the text tokenizes as a misspelling; the
  parenthesised suffix and the prefixed text stay, and defeat a `startsWith`
  and an `includes` exemption alike.

## 3. The measurement the new text rests on (the built tree)

- [x] 3.1 `dev web build` exit 0 (`07-dev-web-build.log`), its notice line:
  `[plugin testorama-third-party-notices] third-party-notices: wrote
  third-party-notices.txt (282 package versions, 597639 bytes); bannered 202
  asset(s)`.
- [x] 3.2 elkjs and mermaid in `web/dist/assets` (212 files, 6,146,554
  bytes; the notice file is not under it): `elkjs` 0 files, `ELK` 0,
  `MermaidPreview` 0, `elk.` 0, `kieler` 0, `org.eclipse` 0; `mermaid`
  (any case) 3 hits, all the library's CSS class in `index-eb6cZjAx.css`.
  Installed: `elkjs` 8,253,421 bytes, `mermaid` 130,896,238 bytes.
- [x] 3.3 Vite's runtime helpers in the same assets: the modulepreload
  polyfill (`(function(){const t=document.createElement("link").relList;if(t&&t.supports&&t.supports("modulepreload"))return;…`)
  in `index-D2HI7XE_.js` (140,818 bytes); `__vite__mapDeps` in 5 files, 52
  hits. `vite@7.3.8` is MIT, a devDependency (`web/package.json`), absent
  from the notice.

## 4. The pins and the mutants (each red, then restored)

- [x] 4.1 The Go pin through the devtool: `./devtool test
  TestUIThirdPartyNotices ./internal/server` — `ok
  github.com/burgdev/testorama/internal/server 5.872s`, compile slot 1 of 2
  (`09-gopin-test.log`); `-count=1 -v`: `--- PASS: TestUIThirdPartyNotices
  (0.23s)` — run, not skipped, on the notice with the new preamble.
- [x] 4.2 Generator mutants on the unit spec (md5 `8d0f3cf2…` before and
  after; the kept copy diffed identical): N1 "bundles the third-party
  packages" restored — 1 failed | 10 passed, at `:141`; N2 the every-dual-
  licence election restored — 1 failed, at `:146`; N3 "installed through
  mermaid" dropped — 1 failed, at `:142`; N4 the Vite clause dropped — 1
  failed, at `:143` (`mutant-N{1,2,3,4}-*.log`).
- [x] 4.3 The guard's mutants on the live controls (md5 `3bb8b51f…` before and
  after; the kept copy diffed identical), run on the first pass (5.2) and
  again on the final file (5.3): **M-A** `isDesignedAbort` → `return false`
  — 1 failed | 2 passed: the two older controls GREEN, the third red at its
  positive line (`:84`, "a cancelled request is exempt by its kind: the guard
  records none of it"); **M-B** the exemption widened to
  `startsWith('net::ERR_ABORTED')` — 1 failed | 2 passed: the two older
  controls GREEN, the third red at its exactness line (`:90`, "the exemption
  matches the full text and nothing else") (`mutant-M-{A,B}-*.log`,
  `17-mutant-M-{A,B}-*.log`). The gap risk 3 named, shown by the first two
  cells staying green under both.
- [x] 4.4 The gate's keying (a reason-only edit): the exception's key renamed
  `elkjs-x` → `just _sec-licenses` rc 1, `elkjs@?: EPL-2.0 OR
  GPL-3.0-or-later` (`14-sec-licenses-mutant-key-renamed.log`); the justfile
  restored byte-identical (md5 `d0aec6be…`, the pre-mutator record).

## 5. The journey (a private server; never 8670, never 8694)

- [x] 5.1 `JOURNEY_PORT=8961 just _journey-serve` (`GOFLAGS=-p=4
  GOMAXPROCS=4`), twice — the first pass, and again after 6.6's edit to the
  cell: the binary built from this tree (the new dist embedded), pids
  4157855 and 8434, cwd and exe under the clone, `healthz` 200, the served
  `/third-party-notices.txt` read back with the new preamble
  (`10-journey-serve.log`, `15-journey-serve-2.log`, the `.pid` files).
- [x] 5.2 `fetchGuard.e2e.ts` run FIVE times against it, Playwright 1.66.0,
  Chromium 160.0.8195.19: 3 passed each run (1.4 s, 1.5 s, 2.3 s, 2.0 s,
  1.9 s) — 15 of 15 (`11-fetchGuard-run{1..5}.log`); the file before 6.6's
  edit.
- [x] 5.3 The FINAL file, the same five runs on the second server: 3 passed
  each (1.4 s, 1.9 s, 1.9 s, 1.9 s, 1.9 s) — 15 of 15
  (`16-fetchGuard-final-run{1..5}.log`); the mutants of 4.3 there (✓ ✓ ✘ both,
  `17-*.log`); the restored tree green again: 3 passed
  (`18-fetchGuard-restored.log`).
- [x] 5.4 `JOURNEY_PORT=8961 just journey-clean`, after each pass: "pid
  4157855 … TERM sent, ended 0.1s later" and "pid 8434 … TERM sent, ended 0.1s
  later" (each `…/micro-1216/.journey/testorama`, argv 'serve'); both pids
  gone, port 8961 free, `.journey/` removed; the demo's 8670 listener
  untouched (`12-journey-clean.log`, `19-journey-clean-2.log`). No server of
  this lane is left: the three `node` processes under the clone's `web/` are
  this session's pi-lens `typescript-language-server` children (their parent
  `~/.pi-lens/tools/…/typescript-language-server --stdio`), not servers.

## 6. The gates

- [x] 6.1 `dev web test` exit 0: token-lint OK (121 `var()` refs + 14
  quoted); `vocab: OK — 3169 files walked`; quarantine OK (326 spec files);
  `vue-tsc -b`; Test Files 326 passed (326); Tests 5406 passed | 1 skipped
  (5407); eslint 0 errors (108 warnings, none in a touched file)
  (`13-dev-web-test.log`).
- [x] 6.2 `just _sec-licenses`: `security: web dependency licenses within
  the allowlist`, exit 0, with the new reason (`14-sec-licenses.log`).
- [x] 6.3 The rooted assembler (`micro-1216-logs/build-deltas.py`, not
  committed; adapted from the deps lane's): `--check --root` rc 0 —
  `main 263 words -> delta 444 words as the lane built it, 355 after the
  review's fold; declared replaced 1 span(s), 62 words;
  lost runs 0, lost words 0`, the replaced sentence printed verbatim
  (`08-deltas-check.log`). A word diff of the two blocks: every `replace`
  inside the declared sentence; two `insert`s, the pure additions.
- [x] 6.4 `openspec validate fix-micro-2026-12-16 --strict`: "Change
  'fix-micro-2026-12-16' is valid" (`--all --strict`: 30 passed, 0 failed,
  30 items) (`gate-validate.log`, `gate-validate-all.log`).
- [x] 6.5 `bash scripts/check-vocabulary.sh` with the change staged: "vocab:
  OK — 3172 files walked, no stray L-word outside the 41 allowlisted
  legitimate uses" (`gate-vocab.log`); the staged diff itself: 0.
- [x] 6.6 `./devtool typos`: the first run RED on this lane's own file —
  `fetchGuard.e2e.ts:89` and `:92`, the stump of `ABORTED` before a glued
  letter (2.6), 4
  over the recorded count 2; fixed in its file, never in the dictionary, and
  the cell re-run (5.3); the final run: "typos: OK — 2 at or under the
  dictionary's recorded count 2" (both pre-existing: `TestRunReportView.vue`,
  `navRailRound3.spec.ts`) (`gate-typos.log`, overwritten by the final run).
- [x] 6.7 `./devtool lint` ONCE, at the end: rc 0 — "lint-directives: green:
  1258 Go file(s) walked, no void //nolint directive", compile slot 1 of 2,
  "0 issues." (`gate-lint.log`).
- [x] 6.8 A18: `git diff --cached --stat -- web/src` empty; zero product
  code, zero migration; the notice generator, one unit spec, eight journey
  files, the justfile's one reason, `DEVELOPMENT.md`, and the change folder.

## 7. The clone's commit

- [x] 7.1 One commit by strict pathspec on `fix-micro-2026-12-16` as
  `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`,
  parent `5b706c7d`; no other branch touched; the worktree untouched.
- [ ] 7.2 Park for the one GLM review (A13) and the master's landing.

## A conduct note

- Two steps by hand outside the devtool's letter, both light, both capped
  (`-p=4`, `GOMAXPROCS=4`) and both read-only confirmations beside a devtool
  gate that stands on its own: one `go test -run '^TestUIThirdPartyNotices$'
  -v` for the PASS line (4.1), and the restore of the justfile's gate mutant
  (4.4) by `git checkout --`, which also undid this lane's own uncommitted
  reason; the edit was re-applied at once and the file verified byte-identical
  to the pre-mutator md5. No other file was touched by it (`git status`
  read after).
