# Design: fix-notice-state-keyboard-shield

Measured on the live mount: the landed shell's binary, a run of three failed
results, headless Chromium 1259 through Playwright 1.66.0, the candidates put
in by rewriting the served `index.html`. The refused state was raised by its
own event. Evidence: `/home/tobias/.tmp-ci/shield-spec-logs/probe/`
(`matrix.cjs`, `fast.cjs`, `ff.py` and their outputs).

## 1. Who hears a key today

THE VIEWER'S LISTENER is one function on `document`, capture phase,
registered when the app mounts. It returns at once unless its `getEnabled`
holds: the viewer's own attachment modal is closed and the section is the
report. So the shield the standing notice enjoys is the mounted modal's, for
every shortcut, and it ends when the modal is dismissed.

| the notice, as landed | what a key does |
|---|---|
| refused, over a result | `?` opens the panel; `n`, `Shift+N`, the vertical arrows, `j`, `k` change the result; `1` the tab; `Shift+L` and `Ctrl+\` the layout; `[` the active pane. Escape, Enter, Space: the notice's, correct |
| refused, over the tree (single and split layout) | the arrows, `h j k l`, `p`, `-`, `Home`, `End` move or fold the tree; `o` opens a result; ENTER ON CLOSE OPENS A RESULT, the notice stays; SPACE ON CLOSE DOES NOTHING |
| refused, over the viewer's modal | nothing acts; Escape closes the notice and the modal together |
| standing, open | nothing acts |
| standing, in the 120ms fade | a second Escape goes back to the results; `n` loads the next result |

Enter and Space fail over the tree because the viewer binds both there and
prevents their default, which is the button's activation.

## 2. The viewer's keys (the entry bundle's bindings, by id)

- **Global**: `toggle-help` (`?`), `focus-search` (`s`), `toggle-layout`
  (`Shift+L`), `toggle-layout-ctrl` (`Ctrl` or `Meta` with `\`),
  `focus-tree-pane` (`[`), `focus-test-result-pane` (`]`), `report-tab-<n>`
  (the digits), `escape` and `blur-search` (Escape).
- **Tree**: the four arrows and `k j h l`; `tree-parent` (`p`, `u`);
  `tree-open` (`o`); `tree-collapse` (`-`), `tree-expand` (`+`, `=`);
  `V`, `M`; `C`, `A` with and without Shift; `f`; `>`; `Home`, `End`, `z`,
  `t`, `g`, `G`; `tree-toggle` (Space); `tree-open-enter` (Enter).
- **Result**: `n`, `Shift+N`; `1` to `6`; the vertical arrows, `j`, `k`;
  `l`, `p`, `i`.

Beside these, the viewer's modal, menus and tooltips each hear Escape on
`document` in the bubble phase. All of them are `keydown`; no vendored file
adds a `keyup` or `keypress` listener by `addEventListener`.

## 3. The shield

One listener in the notice's script, on `window`, capture phase: while the
dialog is open it stops the keydown's immediate propagation; it reads no key
and prevents no default. It replaces the `keepsEscape` flag, its two writes
and its listener with the overlay exemption.

| the candidate | the viewer's shortcuts | the notice's own keys |
|---|---|---|
| as landed | act (§1) | broken over the tree |
| `window`, immediate stop (THE CHOICE) | none heard | Escape, Enter, Space, Tab right on every surface tried; the fade safe |
| `document`, plain stop | act as landed, Escape too | broken over the tree |
| `document`, immediate stop | none heard | right, but only while ours registers first |
| `window`, stop and prevent the default | none heard | DEAD: no key closes the notice |

THE KEYS UNDER A NOTICE, all platform defaults:

| the key | the effect |
|---|---|
| Escape | the dialog's `cancel`, then the standing close and focus return |
| Tab, Shift+Tab | the dialog's controls, then the browser's own UI, and back; never the page |
| Enter, Space | the focused button: Download trace or Close |
| any browser key (reload, copy) | the browser's |
| everything else | nothing |

THE FADE. The dialog stays open until the exit ends, so its open state covers
the fade. A cell cannot rely on landing a key inside 120ms: a late key is
lawfully the viewer's and the cell would red at random. P29 therefore holds
the fade open (the script reads its length from the dialog's computed
`--tor-motion-fast`) and witnesses the dialog open at the second press.

OVER THE VIEWER'S MODAL, measured with the choice: Escape closes the notice,
the modal stays, the focus is on the trigger; the next Escape closes the modal
and the result stays. The standing notice still dismisses its hidden modal
itself, through the overlay's click, so M15 (that click removed) no longer
survives Escape's leg: the file's mutant note is corrected with the change.

FIREFOX 162.0.2, headless. On a page of the shield's shape: with the keydown
stopped, Escape still fires `cancel` and closes, Enter and Space still press
the button; with the default prevented none does; a marked rejection's
`unhandledrejection` default is prevented. On the landed mount: `n` under the
refused notice loads another result (the harm is there too), and Escape, under
the landed `window` stop, closes the notice and keeps the result.

## 4. The zone

`internal/reports/shell.go` (the notice's script and its comments),
`internal/reports/shell_trace_notice_test.go`,
`internal/reports/vendor/awesome/VENDORED.md` (D7's entry; the vendored bytes
untouched), `web/tests/journey/awesome-trace-opener.e2e.ts`, this change's
folder. No fixture is added: `journey-trace#1` with a routed 500 on an
attachment's URL raises the notice over a result and, the answer held back
until the reader is at the tree, over the tree. That run has ONE result: `n`
and a result's vertical arrows load nothing there even without the shield, so
the legs that read the screen press `1`, which changes the tab.
