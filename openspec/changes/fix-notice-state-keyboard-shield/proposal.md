# Proposal: fix-notice-state-keyboard-shield

## Why

THE HARM. The embedded report's viewer hears its global shortcuts on
`document` in the capture phase. Testorama's notice (`tor-trace-notice`, a
modal alertdialog) makes the page inert for the pointer and for the focus,
but not for those shortcuts: a key pressed while the REFUSED notice is open
acts on the viewer behind it. The change `fix-embedded-report-download-window`
shielded Escape alone; its UI review (Q4) queued the rest.

MEASURED on the live mount (headless Chromium 1259, the landed shell;
design §1 has the table):

- **The refused notice over a result**: `?` opens the shortcuts panel,
  `n` and the arrows load another result, `1` changes the tab, `Shift+L`
  changes the layout. The notice stays open above a screen it is not about.
- **The refused notice over the tree**: the arrows move the tree, and THE
  NOTICE'S OWN CLOSE BUTTON IS BROKEN FOR THE KEYBOARD: Enter on the focused
  Close opens a result and leaves the notice open; Space does nothing.
- **The standing notice** (the refused trace action) is shielded while it is
  open: the viewer switches its shortcuts off while its own attachment modal
  is mounted. THE SHIELD ENDS EARLY: the close dismisses that modal at once
  and our dialog fades for 120ms more. A second Escape in the fade throws the
  reader out of the result; an `n` loads the next one.

THE BRIEF'S PREMISE, CORRECTED: the shortcuts are not heard under ANY notice
state. They are heard under the refused state (its failed copy included)
when no vendored modal is mounted, and in the standing notice's fade.

## What changes

- **ONE LAW**: while a shell notice is open, its fade included, the keyboard
  is the notice's: no keydown reaches the viewer.
- **ONE SHIELD** in the notice's own script, replacing the Escape-only
  listener and its `keepsEscape` flag: a capture-phase keydown listener on
  `window` that stops every keydown while the dialog is open and prevents no
  default. Escape, Tab, Enter and Space keep working because they are the
  platform's defaults, not handlers.
- **ONE ESCAPE, ONE LAYER**: over the viewer's own attachment modal, Escape
  now closes the notice alone; a second Escape closes the modal. Today one
  press closes both. This moves a landed scenario (ruling 4).
- **THE RECORD**: D7 in `VENDORED.md` names the shield; there is no ninth
  deviation.

## What does NOT change

- The dialog's markup, copy, style, focus steps and three closes; the open
  guard (D6); the fetch guard (D8) and its `unhandledrejection` listener; the
  vendored bytes; every server byte; `web/src`.
- The viewer's shortcuts with no notice open, and under its own modal.

## The acceptance (A4: behaviour, never mechanics)

The pins P27 to P32 join the standing P1 to P26. P27 to P29 and P32 are one
new cell, `notice-keeps-the-keyboard`, in `awesome-trace-opener.e2e.ts`.

| # | the pin | where | reds under |
|---|---|---|---|
| P27 | the refused notice open, over a result and over the tree: every key of design §2's table is pressed; a keydown counter on `document` (capture phase) stays at 0; the route, the tab, the layout, the tree's current row and the shortcuts panel do not move | the new cell | MK1, MK2, MK4 |
| P28 | the notice's own keys, over a result and over the tree: Escape closes; Enter closes from Close, and so does Space; Tab and Shift+Tab reach no element of the page; after each close the focus is on the trigger while the trigger is still on the page | the new cell | MK3; MK1 on the tree's Enter and Space |
| P29 | the standing notice: Enter on "Download trace" starts the one download; with the fade held open by the cell, a second Escape and a `1` each leave the reader on the same result and tab | the new cell | MK1, MK3, MK6, MK7 |
| P30 | the refused notice over the viewer's own modal: Escape closes the notice alone, the modal open and the focus on its download button; the next Escape closes the modal, the scroll lock released, THE RESULT STAYS | the cell `attachment-refused-in-modal`, its third step re-cut | MK5 |
| P31 | the notice's script carries exactly one keydown listener, on `window`, in the capture phase, reading the dialog's own open state, stopping immediate propagation; the vendored files register no `keyup` or `keypress` listener by `addEventListener` | Go, `internal/reports` | MK1, MK4, MK9 |
| P32 | the shield ends with the notice: after the close `?` opens the shortcuts panel; the same key is the cell's WITNESS before the first notice | the new cell | MK8 |

THE MUTANTS:

| # | the mutant |
|---|---|
| MK1 | the shield removed |
| MK2 | the landed shape restored (Escape alone, the refused state alone) |
| MK3 | the shield also prevents the default: the notice cannot be closed by Escape, Enter or Space |
| MK4 | the listener on `document` with a plain `stopPropagation` |
| MK5 | the exemption kept while the viewer's modal is mounted |
| MK6 | the shield lifted when the close begins, not when the dialog closes |
| MK7 | the shield kept to the refused state |
| MK8 | the shield never lifted |
| MK9 | a second keydown listener added to the notice's script |

## Rulings (numbered; each with its why)

1. **The law reads the dialog's own open state, not a flag per state.** Why:
   one dialog serves all four copies (standing, missed, refused, failed); the
   open state covers a future copy and the fade by construction, and
   `keepsEscape` (the code review's Q2) goes.
2. **The listener stays on `window`, capture phase, and stops IMMEDIATE
   propagation.** The brief asked for `document` ahead of the viewer's
   listener with propagation stopped. Why not: listeners on the same node all
   run after a plain `stopPropagation`; measured, the viewer still acts
   (MK4). On `document` it would hold only by registration order; on `window`
   it runs before every `document` listener whatever the order.
3. **Every key is stopped, with no exception list, and no default is
   prevented.** Why: the notice has no key handler of its own, so there is
   nothing to exempt; its keys are platform defaults, which propagation does
   not touch (measured in Chromium and Firefox). Preventing defaults would
   break the close, and the browser's own keys (reload, copying the command).
4. **Over the viewer's modal, Escape closes one layer.** Why: "no key reaches
   the viewer" and "one Escape closes both" cannot both hold; Close already
   leaves the modal open; the landed letter says the notice never closes the
   modal; `web/STYLEGUIDE.md`'s Esc law closes a layer at a time. THE MASTER'S
   TO CONFIRM: it reverses a landed scenario's last leg.
5. **The key table is read by a counter; what acts is read on screen.** Why:
   the brief's "press the search key: no search opens" cannot red. Measured,
   `s` moves nothing even without the shield, because the search field is
   inert under a modal dialog. The counter catches it; the visible legs use
   keys that do act (`?`, `1`, `Shift+L`, the arrows, Enter).
6. **The behaviour is pinned in the browser, not in a test double.** Why: a
   double has no default actions, so it passes MK3, the mutant that locks the
   reader in. The Go pin reads the listener's shape (P31), the house's form.
7. **No focus trap is added.** Why: the platform's modal dialog keeps the
   focus off the page already; Tab past the last control goes to the browser's
   own UI and comes back (the landed P14's reading).
8. **The shield is part of D7, not a ninth deviation.** Why: it lives in D7's
   script; the count of deviations, scripts and nonces does not move.
9. **It follows the oracle's own rule.** The vendored viewer turns its
   shortcuts off while its own attachment modal is open. It cannot know our
   dialog; the shield applies its rule there. The one difference is Escape
   (ruling 4): the vendored modal hears its own.
10. **The two unmeasured legs are closed for Firefox** (162.0.2, design §3):
    `cancel` fires after the stopped keydown, and `preventDefault` on
    `unhandledrejection` takes. The second leg needs no change here: the
    shield touches keydown alone. Safari stays unmeasured (no engine here).
11. **The UI review is owed in the CHEAP form** (A18). Why: no markup, style
    or control moves, but the screen a reader settles on after a key does.
    The pair is the new cell's shots, taken before its assertions (the base's
    cell reds): the refused notice over a result after `?`, after `1`; over
    the tree after Enter on Close.
12. **No `journey-battery` delta.** Why: the new cell follows its letters as
    they stand; no law of the battery moves.

## Queued (returned to the master, not absorbed)

- SAFARI: the shield's `cancel` leg and the `unhandledrejection` leg.
- A HELD ESCAPE: the key's auto-repeat outlives the notice, and a repeat that
  arrives after the close is the viewer's; it can leave the result. Not
  measured; true of any dialog here, the viewer's own included.
- THE SPA AROUND THE FRAME: a wrapped mount shields its own document only.

## Impact

- Spec deltas, `web-ui-reports`: ADDED "A shell notice owns the keyboard
  while it is open"; MODIFIED "Embedded Allure viewer" (the deviations list
  names the shield) and "The embedded report never saves an error answer as an
  attachment's file" (the modal scenario's Escape leg).
- Files: `internal/reports/shell.go`, `shell_trace_notice_test.go`,
  `VENDORED.md`, `web/tests/journey/awesome-trace-opener.e2e.ts`.
- The landing touches `web/` (a journey file): the token lint and the law
  specs by file; the CHANGELOG line is the master's.
