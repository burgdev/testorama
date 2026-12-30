# Tasks: fix-notice-state-keyboard-shield

The implementer's map (A4: the mechanics are yours). Work in your clone; logs
under the lane's logs dir; never commit; `dev lint` once, at the end. The zone
is the design's §4; an item that needs another file returns to the master.

## 1. Read before the first edit

- [x] 1.1 This change whole; the landed letters "Embedded Allure viewer" and
  "The embedded report never saves an error answer as an attachment's file"
  (`web-ui-reports`).
  DONE: Read whole, with the two landed letters.
- [x] 1.2 By symbol: `traceNoticeBody`, `TestShellTraceNoticeParts`,
  `TestShellTraceNoticeHooks`; the cells `trace-blocked-notice`,
  `attachment-download-refused` (its routed 500) and
  `attachment-refused-in-modal`.
  DONE: Read by symbol.

## 2. The cells first, red at the base

- [x] 2.1 The new cell `notice-keeps-the-keyboard` (P27, P28, P29, P32): the
  witness key first, then the notice over a result, over the tree, and the
  standing one with its fade held open. Shots are taken before the asserts
  (ruling 11). Evidence: red at the base on P27, P28's tree legs and P29.
  DONE: red-base-cells.log (P27, P28's tree legs, P29).
- [x] 2.2 `attachment-refused-in-modal`, its third step and its header re-cut
  to P30. Evidence: red at the base.
  DONE: red-base-cells.log (P30).
- [x] 2.3 The Go pin P31. Evidence: red at the base.
  DONE: red-base-go.log.

## 3. The shield

- [x] 3.1 `traceNoticeBody`: the one listener of design §3; `keepsEscape`, its
  writes and the overlay exemption removed; the comments say the one law.
  Evidence: 2.1 to 2.3 green; the diff of `shell.go` moves no markup, no style
  and no other script.
  DONE: journey-tip-fresh.log, green-go-shell.log; the diff of shell.go is the listener, the flag and comments.
- [x] 3.2 `VENDORED.md`: D7's entry names the shield and its why (ruling 9);
  the count of eight stands.
  DONE: VENDORED.md, D7 and the re-vendor step.
- [x] 3.3 The journey file's header: the new pins and mutants; M15's note
  corrected (it now reds on Escape's leg too, design §3).
  DONE: The header; mutants/M15.log (P14's Escape leg reds).

## 4. The proofs

- [x] 4.1 MK1 to MK9, each red by its named pin and restored after.
  DONE: mutants/MK1.log to MK9.log, mutants/revendor-keyup.log.
- [x] 4.2 The whole file `awesome-trace-opener.e2e.ts` green on a fresh world
  and on a kept one; the `internal/reports` shell pins green.
  DONE: journey-tip-fresh.log (12 passed), journey-tip-kept-2.log (12 passed), reports-package.log. The house-laws timing read flaked on other runs (also at the base: journey-base-file.log).
- [x] 4.3 The evidence pair (ruling 11): the before at the change's base, the
  after at the tip, one recipe; each log names its commit and every shot's
  sha256.
  DONE: evidence/manifest.md.
- [x] 4.4 `dev build`, `dev check`, the token lint, the vocabulary gate,
  `dev typos`, `openspec validate --strict`; `dev lint` once.
  RUN: dev-build.log, web-build.log, token-lint.log, vocabulary.log, typos.log,
  openspec-validate.log, law-specs.log, dev-lint.log (0 issues). NOT RUN: `dev
  check`, which is the whole Tier 2 battery (A11: the master's).
  GATE EVIDENCE (ticked 2026-12-30, fix-micro-2026-12-30-docs): `dev check`'s
  parts ran sharded on the landed commit `a6d3a33f`, `ci.yaml` run
  51699446538: `ci checks`, every `go race` leg, `web` and `web-security`
  success. That run is red in `journeys (1/4)` and `ci` (one journey cell,
  Tier 3, not part of `dev check`; cured at `d0b00b51`).
- [x] 4.5 The handoff: the files, the mutants' logs, the pair, what the spec
  was silent on.
  DONE: /home/tobias/.tmp-ci/master/records/handoff-impl-fix-notice-state-keyboard-shield.md.
