# Tasks: add-trace-blocked-notice

THE LAWS: a private self-contained clone on a lane branch from `main` (this
spec was written at `cb1906d0`); the worktree READ-ONLY; logs under
`~/.tmp-ci/<lane>-logs/`; `TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules`
(a real directory, never a symlink); every test through the devtool
(`dev test <Focus> <pkg>` focused, `dev build`, `dev check`, `dev web …`),
`dev lint` ONCE at the end; private ports, never 8670 or 8694; every server
started in the background with its pid recorded and stopped at the end. A4:
the specs state what a test pins and which mutants red; the mechanics are
the implementer's. The owner's standing word is in the proposal, verbatim.
The design is `design.md` (ten sections); the candidate as measured, with
its exact bytes, is under the spec lane's logs
(`40-notice-candidate.css.txt`, `40-notice-candidate.dialog.html`,
`40-notice-candidate.js`).

## 1. The shell (D7: three parts of ours beside the guard)

- [x] 1.1 `internal/reports/shell.go`: three constants of ours — the
  notice's style, its closed dialog's markup, its script's body (design §3,
  §5, §6) — and `ShellHTML` writing them: the style element after the
  loader's style element in the head; the dialog and the script in the
  boot slot, right after `openGuardScript`'s output and before the bundle's
  tags; the nonce attribute on the script and on nothing else of D7. The
  script contains neither `window.open` nor the host's name (the mirror's
  D6 predicate keeps finding the guard alone). `openGuardBody` and its
  comment stay byte for byte.
- [x] 1.2 The shell's deviation comment (the `D1 … D6` list) gains D7:
  the trace notice, its three parts, ours and never the release's.
  `ShellOptions.Nonce`'s doc comment names the fifth script.
- [x] 1.3 P19 in Go, the names the implementer's: the mirror comparison
  strips D7's three parts (each REQUIRED PRESENT exactly once: the style
  element and the dialog by their own opening lines, the script by its
  `tor-trace-notice` marker), then the byte-equality holds as before; the
  token sync (every `--tor-*` declaration of the notice's style is a
  declaration of `web/src/styles/tokens.css`, both sides of the colon
  byte-identical; `51-token-sync.py` is the law's shape); the wording law
  on the `<dialog>` element's markup alone (its text names the instance,
  the hosted viewer, the download and `show-trace`; a case-insensitive
  search for popup, retry, blocked, allow and `trace.playwright.dev` finds
  nothing in it — never the whole shell); the four hooks the notice reads
  (`attachment-modal`, `pw-trace-popup-blocked`,
  `attachment-download-button`, `test-result-attachment` — the row the
  download is found in) in the vendored entry bundle, each as its own
  attribute (`"data-testid":"<id>"`, never a substring:
  `attachment-modal-preview-toggle` and `test-result-attachment-header`
  would satisfy one); the order (after the guard's script, before the
  bundle's tag) in `ShellHTML` with and without a nonce.
- [x] 1.4 The counts in lockstep: `internal/server/it_reports_test.go`
  (the nonce count four to five, the script tags five to six),
  `internal/server/routes_reports.go` (`serveShell`'s comment line alone:
  "four of them" becomes five; the CSP byte-identical), and
  `internal/offline/export_test.go` (the export's `index.html` carries the
  three parts, the script bare); the served CSP byte-identical.

## 2. The pins (the journey cells)

- [x] 2.1 The standing cell `trace-opener-never-leaves` in
  `web/tests/journey/awesome-trace-opener.e2e.ts`: its DIALOG block MOVES
  to the notice — the notice (`tor-trace-notice`) open and visible with
  its title, text and command, described by its text and its command;
  the vendored dialog's overlay present and not visible; the cell's Escape
  leg reads the notice closing and the vendored dialog gone. The
  zero-read, the explicit-host and blank-window legs, the positive leg and
  P11 keep their bodies.
- [x] 2.2 A new cell, `trace-blocked-notice`, in the same file, on the
  same fixture recipe: P13 (the notice, the vendored overlay hidden, the
  wording; the no-download state: for a missed trace attachment the title
  "This trace is no longer on the instance", the text "The attachment was
  pruned from this instance by retention, so there is no file to download
  or open.", the command and the primary hidden, Close alone focused, the
  description naming the text alone), P14 (the primary focused at open;
  Escape, Close and the backdrop return the focus to the action, the same
  element; a synthetic click on the action — the shape of a browser that
  focuses no button on a click — once with the document focused and once
  with another control focused (the Attachments tab), still lands the
  focus in the notice and returns it to the action, never to the control
  that held it; Tab never leaves the notice; a plain click on the text and
  a drag from the title to the text close nothing), P15 (after the Close button
  and the backdrop no `attachment-modal` remains and the scroll lock is
  released; after
  Escape the same; a second refusal shows the notice again), P16 (the
  row's download, a text row's and an image row's own vendored modal,
  the issue link, a script's two refused opens, an Escape on the document:
  no notice), P17 ("Download trace" starts the download and returns the
  focus; Escape, Close and the backdrop start none), P18 (the ring opened
  from the keyboard; reduced motion; the dark surfaces and type; the
  contrast pairs; the coarse-pointer hit floor with `hasTouch`; the
  accessibility tree through CDP; axe on the notice). The fixture gains a
  text and an image attachment beside the trace, and a third shape: a
  result whose trace attachment is MISSED (a new external ref, or the
  cell's own further fixtures, by the file's idempotent-by-ref recipe —
  the recipe that makes a blob absent at the snapshot's build time is the
  implementer's to find; the spec lane moved the stored blob away). THE LANE'S
  RECIPE: the cell moves the blob away under `.journey/` right after the finish,
  before the mount's first read, and reads the state back before the pin.
- [x] 2.3 The file's header comment gains the mutant list M10 to M22 and
  names the moved block.

## 3. The records

- [x] 3.1 `internal/reports/vendor/awesome/VENDORED.md`: D7 beside D1 to
  D6; D3's "four of them" becomes five; the re-vendor recipe's "Keep the
  six deviations" becomes seven and names D7's three parts.

## 4. The docs

- [x] 4.1 `docs-site/docs/guides/testruns.md`: the sentence that names the
  viewer's "Allow popups and retry" dialog names the notice instead — the
  report shows Testorama's own notice, the trace never leaves the
  instance, download it (the notice's button, or the row's download) and
  open the file locally with `npx playwright show-trace <file>`.

## 5. The mutants (each reds its named pin; the red lines recorded in the handoff — A9)

- [x] 5.1 M10 the script removed → P13, P14, P15, P17, P18; M11 the hide
  removed → P13; M12 the vendored advice as the text → P13's wording leg
  and P19's wording law; M12b the standing copy shown for a missed row →
  P13; M13 the footer reversed → P14; M13b the trigger memo removed →
  P14's synthetic-click legs and P17; M14 the explicit focus return
  removed → P14's synthetic-click legs (it survives a real click's leg in
  Chromium by design); M15 the vendored close removed →
  P15's Close-button and backdrop legs (it survives Escape's); M15b the
  close and the un-hide removed → P15; M16 keyed on the overlay → P16;
  M16b wired to the guard's refusal → P16; M17 the download armed at every
  close → P17; M18a the ring dropped, M18b the reduced-motion re-step
  dropped, M18c a raw surface → P18; M19 a part of D7 dropped, M20 a token
  line edited, M21 "Allow popups" written into the dialog's text → P19;
  M22 the backdrop read as any click on the dialog → P14. The standing M1
  to M9c red where they red today.

## 6. The evidence (hard rule 8; A18: the UI review is owed)

- [x] 6.1 The pairs under the lane's logs: the idle mount pixel-identical
  (sixteen pairs: the landing page, the tree, a result's overview, the
  Attachments tab; light and dark; 1440 and 390); the refused action
  before (the vendored dialog) and after (the notice), both themes at 1440
  and 390; the keyboard-opened ring; reduced motion; the coarse pointer. (Under
  `~/.tmp-ci/trace-notice-impl-logs/pairs/`: twenty idle pairs at 0 px, the
  refused action's pairs and the no-download state; the handoff is the manifest.)
- [ ] 6.2 **THE UI REVIEW** (the `lane-ui-reviewer` skill; GLM-5.3 by
  A19, a small dialog) reads that manifest: both themes, 390 and 1440,
  the ring, the reduced-motion read, the axe result — and the live mount
  on the lane's private port.

## 7. The landing line

- [ ] 7.1 The landing's title is the changelog line (no tag, imperative,
  pasteable verbatim): **Answer the Awesome report's refused trace action
  with Testorama's own notice**.

## 8. The gates

- [x] 8.1 (this spec, re-run at the fix pass) `python3 build-deltas.py
  --check --root <clone>` rc 0, `TOTAL lost words: 0`, 9 replaced words
  declared (`gate-deltas-build.log`, `gate-deltas-check.log`).
- [x] 8.2 (this spec) `openspec validate add-trace-blocked-notice
  --strict` and `--all --strict` (`gate-validate.log`,
  `gate-validate-all.log`).
- [x] 8.3 (this spec) `bash scripts/check-vocabulary.sh`
  (`gate-vocab.log`).
- [x] 8.4 (this spec) `./devtool typos` (`gate-typos.log`).
- [x] 8.5 (this spec) The design at 400 lines or fewer; no line-number
  citation in the change's files.
- [ ] 8.6 At the landing (it touches `web/`): `bash scripts/token-lint.sh`
  and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`) in the committed-tree check; its focused
  cells: the four cells of `awesome-trace-opener.e2e.ts` and the two
  compare-page cells; the Go pins of `internal/reports`, the server's
  viewer ITs and `internal/offline`.
