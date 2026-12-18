# Tasks: fix-popup-guard-hardening

THE LAWS: a private self-contained clone on a lane branch from `main` (this
spec was written at `c9f19c48`); the worktree READ-ONLY; logs under
`~/.tmp-ci/<lane>-logs/`; `TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules`
(a real directory, never a symlink); every test through the devtool
(`dev test <Focus> <pkg>` focused, `dev build`, `dev check`, `dev web …`),
`dev lint` ONCE at the end; private ports, never 8670 or 8694; every server
started in the background with its pid recorded and stopped at the end. A4:
the specs state what a test pins and which mutants red; the mechanics are
the implementer's. The owner's standing word is in the proposal, verbatim.
The design is `design.md` (eight sections).

## 1. The guard (the same script, the same slot)

- [x] 1.1 `internal/reports/shell.go` (`openGuardBody`): the three cures of
  design §2 to §4 — the host compared after normalization (the hostname
  lower-cased, its trailing dots and percent-encoded dots stripped); the
  destination converted to a string ONCE, outside the try that guards the
  parse, the empty test on the value, `undefined` and `null` kept as the
  absent destination; `document.open` read by the same rule with three or
  more arguments, the native with fewer. The slot does not move (design
  §5): after the base-URL pinner, before the bundle's `<script src>`.
- [x] 1.2 The guard's comment states the new rule and retires the two
  sentences the micro of Dec 17 wrote into it ("compared exactly … not
  refused"; "a native road the guard does not cover"); the shell's D6
  comment names the hardening.
- [x] 1.3 P1 in lockstep: the law strings in
  `internal/reports/shell_open_guard_test.go`,
  `internal/server/it_reports_test.go` and
  `internal/offline/export_test.go` move with the body — the normalized
  host compare and the `document.open` wrap REQUIRED PRESENT in the guard's
  body; presence, order and nonce unchanged; `serveShell`'s
  Content-Security-Policy byte-identical.
- [x] 1.4 Nothing else moves: `routes_reports.go`'s header,
  `uiBaseCSP`/`uiCSPWith`, both nginx confs, the vendored bytes, `web/src`
  (an empty diff — A18, no UI review owed).

## 2. The pins (the journey cell)

- [x] 2.1 A new cell, `guard-reads-what-the-call-names`, in
  `web/tests/journey/awesome-trace-opener.e2e.ts`, beside the two standing
  cells whose bodies do not change (the file's fixture and helpers are the
  cell's): the witness first, as the standing cells run it, and the host
  stubbed by the context's route; then, from the mount's own document, THE
  LIVE OPEN FIRST — a same-origin `window.open` and a three-argument
  `document.open` to a same-origin URL each return a window and open a
  popup (the nulls after them are the guard's, never a blocked popup's) —
  then P7, P8 and P9 — each open read as `=== null` with the context's page
  count unchanged and the counter at zero, the throwing conversion read as
  a throw.
- [x] 2.2 P12 in the same cell: a same-origin window the cell opens FROM the
  mount TO THE MOUNT'S OWN DOCUMENT (never the mount itself — the classic
  form replaces the document), the guard witnessed there first (a
  three-argument `document.open` to the host returns null in that window);
  in it `document.open()` hands the document back and a write lands.
- [x] 2.3 The two standing cells `trace-opener-never-leaves` and
  `awesome-links-still-open` unchanged and green; the two compare-page
  cells green; the file's header comment gains M7 to M9c.

## 3. The doc that names the body

- [x] 3.1 `internal/reports/vendor/awesome/VENDORED.md`: D6 names the
  `window.open` and `document.open` wrapper and the hardening; the
  re-vendor recipe's "its body is …'s" names this change's.

## 4. The mutants (each reds its named pin; the red lines recorded in the handoff — A9)

- [x] 4.1 M7 the normalization removed → P7; M7b the lower-casing removed →
  P7's opaque-host leg; M8 the empty test back on the raw value → P8; M8b
  the conversion inside the try (the throw swallowed) → P8's throw leg; M8c
  the absent test dropped (`undefined` and `null` converted like any value)
  → P8's absent legs; M9 the `document.open` wrap removed → P9; M9b the
  wrap keyed on every call → P12; M9c the wrap keyed on three exactly →
  P9's four-argument leg. The standing M1 to M6 and M2b red where they red
  today.

## 5. The landing line

- [ ] 5.1 The landing's title is the changelog line (no tag, imperative,
  pasteable verbatim): **Close the three open roads of the Awesome report's
  popup guard**.

## 6. The gates (this spec's own, evidence under the spec lane's logs)

- [x] 6.1 `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL lost words: 0` (`gate-deltas-build.log`, `gate-deltas-check.log`).
- [x] 6.2 `openspec validate fix-popup-guard-hardening --strict`
  (`gate-validate.log`) and `--all --strict` (`gate-validate-all.log`).
- [x] 6.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`).
- [x] 6.4 `./devtool typos` (`gate-typos.log`).
- [x] 6.5 The design at 400 lines or fewer; no line-number citation in the
  change's files.
- [ ] 6.6 At the landing (it touches `web/`): `bash scripts/token-lint.sh`
  and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`) in the committed-tree check; its focused
  cells: the three cells of `awesome-trace-opener.e2e.ts` and the two
  compare-page cells.
