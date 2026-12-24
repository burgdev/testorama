# Tasks: fix-notice-state-keyboard-shield

The implementer's map (A4: the mechanics are yours). Work in your clone; logs
under the lane's logs dir; never commit; `dev lint` once, at the end. The zone
is the design's §4; an item that needs another file returns to the master.

## 1. Read before the first edit

- [ ] 1.1 This change whole; the landed letters "Embedded Allure viewer" and
  "The embedded report never saves an error answer as an attachment's file"
  (`web-ui-reports`).
- [ ] 1.2 By symbol: `traceNoticeBody`, `TestShellTraceNoticeParts`,
  `TestShellTraceNoticeHooks`; the cells `trace-blocked-notice`,
  `attachment-download-refused` (its routed 500) and
  `attachment-refused-in-modal`.

## 2. The cells first, red at the base

- [ ] 2.1 The new cell `notice-keeps-the-keyboard` (P27, P28, P29, P32): the
  witness key first, then the notice over a result, over the tree, and the
  standing one with its fade held open. Shots are taken before the asserts
  (ruling 11). Evidence: red at the base on P27, P28's tree legs and P29.
- [ ] 2.2 `attachment-refused-in-modal`, its third step and its header re-cut
  to P30. Evidence: red at the base.
- [ ] 2.3 The Go pin P31. Evidence: red at the base.

## 3. The shield

- [ ] 3.1 `traceNoticeBody`: the one listener of design §3; `keepsEscape`, its
  writes and the overlay exemption removed; the comments say the one law.
  Evidence: 2.1 to 2.3 green; the diff of `shell.go` moves no markup, no style
  and no other script.
- [ ] 3.2 `VENDORED.md`: D7's entry names the shield and its why (ruling 9);
  the count of eight stands.
- [ ] 3.3 The journey file's header: the new pins and mutants; M15's note
  corrected (it now reds on Escape's leg too, design §3).

## 4. The proofs

- [ ] 4.1 MK1 to MK9, each red by its named pin and restored after.
- [ ] 4.2 The whole file `awesome-trace-opener.e2e.ts` green on a fresh world
  and on a kept one; the `internal/reports` shell pins green.
- [ ] 4.3 The evidence pair (ruling 11): the before at the change's base, the
  after at the tip, one recipe; each log names its commit and every shot's
  sha256.
- [ ] 4.4 `dev build`, `dev check`, the token lint, the vocabulary gate,
  `dev typos`, `openspec validate --strict`; `dev lint` once.
- [ ] 4.5 The handoff: the files, the mutants' logs, the pair, what the spec
  was silent on.
