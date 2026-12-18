# Proposal: add-trace-blocked-notice

## Why

THE FINDING (measured on `main` at `cb1906d0`, on the vendored Awesome
viewer 3.34.1 it ships, in headless Chromium 160.0.8195.19 with Playwright
1.66.0, on the mount a build of that commit served on a private port):
since PR #19 the report's trace action is refused by the start-up guard,
and the vendored viewer answers the refusal with a modal of ITS OWN whose
advice can never succeed here. As it is today
(`30-vendored-modal-probe.out`, both themes at 1440 and 390): an OPAQUE
full-screen overlay in the mount's own overlay surface; inside it a
near-full-screen panel titled "Playwright Trace Viewer | trace.zip.zip"
with two icon buttons (a fullscreen toggle and a close cross), the text
"Browser blocked opening Playwright Trace Viewer. Allow popups and
retry." and one flat button, "Retries"; Retry opens the same modal again
and nothing leaves; Escape and a click on the overlay close it; it moves
no focus, traps none (Tab walks the page behind it) and returns none; it
locks the page's scroll while it shows.

A reader who follows its advice allows popups for the instance, weakens
the browser for nothing and reads the same modal again. The guard, not a
popup blocker, returned null, and the viewer has no way to know.

THE SOURCE: the third train's confirmation
(`_work/briefs/train-confirmation-1217c-opus.md`, its R7: "The viewer's
"Allow popups and retry" modal misleads readers", its cure column naming
this change); the popup spec's round 2 (its F6: "Its advice cannot
succeed: the guard, not a popup blocker, returned null, and Retry shows
the same modal again"); the re-vendor's UI review
(`ui-review-update-vendored-allure-report.prereview-glm53.md`, §2, the
dialog read live on 3.34.1).

On Dec 17 the owner said, verbatim, "Do next what Opus recommends .." —
read as the two changes before this one read it, against Opus's own list:
R7 is the next item on it that carries a name.

What Opus recommends, from its record: R7's cure is
`add-trace-blocked-notice`. Its reading here: a notice of OUR OWN in the
viewer's modal's place, from the shell we serve, telling the truth and
the way out.

## What changes

- **THE NOTICE (D7, THE SHELL'S SEVENTH RECORDED DEVIATION).** `ShellHTML`
  writes three parts of ours beside the guard: a style element in the
  head, after the loader's; a closed `<dialog>` and a script in the boot
  slot, right after the guard's script and before the bundle's
  `<script src>`. The script carries the nonce where the shell carries one
  (D3: five inline scripts where there were four) and is bare in the
  offline export's `index.html`, as the guard is. A modal `<dialog>` with
  `role="alertdialog"`, named by its title and described by its text and
  its command: in the top layer, above whatever the viewer stacks (design
  §3, §5).
- **THE TRIGGER IS THE VIEWER'S OWN DIALOG.** The notice shows exactly when
  the vendored `pw-trace-popup-blocked` dialog enters the mount's DOM (a
  `MutationObserver`; hidden before the first paint, measured). The viewer
  shows that dialog for ONE action only — the trace opener, after the
  guard returned null — so its appearance IS the refused action, and
  nothing else raises the notice. Not the guard's refusal itself: a
  script's refused `window.open` must never raise a dialog (design §4).
- **THE HIDE AND THE CLOSE.** While ours shows, the vendored dialog's
  overlay (`attachment-modal`, the element the blocked dialog sits in) is
  hidden by an inline style — out of the paint and out of the
  accessibility tree (measured: not in the tree). When ours closes, the
  vendored modal is closed through the viewer's OWN backdrop-tap handler,
  which releases its scroll lock; were it still mounted then, it is
  un-hidden: today's state, never a hidden modal over a locked page.
  Escape closes both, each by its own engine (design §4).
- **THE COPY.** The title "This trace stays on the instance"; the text
  "Testorama keeps attachments on this instance and does not open the
  hosted Playwright trace viewer. To view the trace, download the file,
  then open it with Playwright's trace viewer:"; the command
  `npx playwright show-trace <file>`; two buttons, "Download trace" (the
  row's own download action, the one P11 pins) and "Close". For a MISSED
  trace attachment (its blob pruned) the vendored row keeps the action and
  disables its download, and the notice carries its own copy: the title
  "This trace is no longer on the instance", the text "The attachment was
  pruned from this instance by retention, so there is no file to download
  or open.", the command and the primary hidden, Close alone holding the
  focus (design §5). THE WAY OUT, AS READ (design §2): the action fetches
  the attachment from the mount as a blob and would post that blob to the
  hosted viewer; the row's download
  action fetches the SAME bytes and saves the file; Playwright's own
  documentation opens a saved trace with `npx playwright show-trace
  path/to/trace.zip`. The notice names the local road alone, never the
  third-party host (design §2).
- **THE MOVED PIN.** In `awesome-trace-opener.e2e.ts` the standing cell
  `trace-opener-never-leaves` asserts today that the viewer's own dialog
  shows (P10's block). That assertion MOVES to the notice: the notice
  shows with its text, and the vendored dialog is not visible; the cell's
  Escape leg reads the notice closing and the vendored dialog gone. The
  zero-read, the explicit-host and blank-window legs, the positive leg and
  P11 stand as they are. The delta's scenario `The trace action opens no
  popup` carries the same move in its THEN.
- **THE DOCS LINE.** The sentence of `docs-site/docs/guides/testruns.md`
  that names the viewer's dialog names the notice instead (tasks 4.1).
- **THE RECORDS.** `VENDORED.md` carries D7 beside D1 to D6 and D3's count
  of five; `shell.go`'s shell comment says seven deviations.
- **THE UI REVIEW IS OWED.** Pixels move inside the mount when the notice
  shows (A18: a change that moves a pixel owes the UI review). The diff
  under `web/src` is empty; the mount's own pairs are the evidence: the
  idle mount is pixel-identical (measured: 0 px over sixteen pairs) and
  the refused action's pair is the change.

## What does NOT change

- **THE LAW'S FIRST SENTENCE** stands as landed: the embedded report SHALL
  NOT, by an action of its own, hand an attachment's bytes to a page
  outside the instance's origin. The trace action is refused exactly as
  before, by the same bytes: `openGuardBody` is untouched (P1's pins
  unchanged).
- **THE CSP** stays byte-identical. `style-src 'self' 'unsafe-inline'`
  already admits the loader's inline style; the notice's is another such
  element. The script is nonce'd like the guard's.
- **THE VENDORED BYTES**, the mount's routes and auth order, the compare
  page's iframe, the per-result mount.
- **THE REST OF THE REPORT.** Measured: 0 differing pixels over sixteen
  idle pairs (the landing page, the tree expanded, a result's overview,
  the Attachments tab; light and dark; 1440 and 390) between the pristine
  mount and the candidate's (`46-pair-diff.out`, `47-idle-views.out`).
- **EVERY OTHER ACTION** of the viewer: the row's download, another
  attachment's own vendored modal (at 3.34.1 a text row's and an image
  row's expand open it: visible and untouched), the issue link, a script's
  refused opens — no notice (`41-notice-probe.out`, E1 to E6).
- **THE OFFLINE EXPORT** carries D7 by construction: the served mount and
  the export's `index.html` are the two outputs of the one `ShellHTML`. It
  ingests no attachment today, so the action does not render there: stated
  from the code, not measured.

## The acceptance (A4: behavior, never mechanics)

The pins P13 to P19 join the standing P1 to P12; the mutants M10 to M22
join the standing ones.

| # | the pin | where | reds when |
|---|---|---|---|
| P13 | the notice on the refused action: the action clicked, the notice (`tor-trace-notice`) open and visible — a modal alert dialog named by its title and described by its text and its command — with its title, its text and its command; for a missed trace attachment (its file pruned; the fixture's third shape) the notice reads its no-download copy: the title "This trace is no longer on the instance", the text "The attachment was pruned from this instance by retention, so there is no file to download or open.", the command and the primary hidden, Close alone holding the focus, the description naming the text alone; the vendored overlay in the DOM and not visible (an empty box), its advice readable nowhere; the zero-read as the standing cell reads it (no popup, no page, no request off the instance's origin) | the standing cell's moved block, the new cell `trace-blocked-notice` | no notice; the vendored overlay visible; a popup or a request; the standing copy for a missed row |
| P14 | focus moved and returned: on show the PRIMARY control holds focus ("Download trace"; "Close" where none is offered); Escape, the Close button and a backdrop tap close the notice and the focus is back on the action, the same element; after a click that moves no focus — a synthetic click, once with the document focused and once with another control focused — focus still lands in the notice and returns to the action, never to the control that held it; Tab never leaves the notice; a click inside the notice that is not one of its buttons closes nothing — a plain click on its text, a drag from its title to its text | the new cell | focus on the Close button at open; focus behind the open notice; focus on the document, or on the control that held it, after the close; Tab reaching the page; the notice closed by a click inside it |
| P15 | the vendored modal closed with ours, the page unlocked: after the Close button and after the backdrop tap (our close path) no `attachment-modal` is in the mount and the scroll lock is released; after Escape the same (the viewer's own key path); the action refused again shows the notice again | the new cell | the vendored dialog back on the page after our close, or its lock held |
| P16 | never on another action: the row's own download (P11), a text row's and an image row's own vendored modal (visible, untouched, closed by Escape as before), the issue link, a script's refused `window.open` (the empty destination and the host) and an Escape on the document raise no notice | the new cell (the fixture gains a text and an image attachment beside the trace) | a notice where no trace action was pressed |
| P17 | the download by its button alone: "Download trace" starts the row's download (the event P11 reads) and returns focus; Escape, Close and the backdrop start none | the new cell | a download at a close that did not ask for one; no download offered where the row has one |
| P18 | the house laws in the mount: opened from the keyboard, the focused control wears the ring (1px of `--color-focus-ring` at a 2px offset); under `prefers-reduced-motion: reduce` the entrance is 80ms and moves nothing (200ms, a 0.98 scale and a 4px rise otherwise); in the dark theme the surface and the primary read the binding's slots (`#212c2c`, `#1fa96c`) and the type is the binding's stack; every text pair at 4.5:1 or better; on a coarse pointer each button hits 44 tall; axe: zero violations on the notice; the accessibility tree carries ONE alert dialog, named and described, and no node of the vendored dialog | the new cell (Chromium; the coarse-pointer leg by `hasTouch`) | a missing ring; a moving entrance under the preference; a raw surface; a 28px hit; a second dialog in the tree |
| P19 | the shell carries D7: `ShellHTML` writes the style, the closed dialog and the script — nonce'd where the shell carries a nonce, after the guard's script and before the bundle's tag, in the served mounts and in the export's `index.html`; the mirror comparison strips all three (REQUIRED PRESENT); the four hooks the notice reads (`attachment-modal`, `pw-trace-popup-blocked`, `attachment-download-button`, `test-result-attachment` — the row the download is found in) are in the vendored entry bundle, each as its own attribute (`"data-testid":"<id>"`, never a substring: `attachment-modal-preview-toggle` and `test-result-attachment-header` would satisfy one); every `--tor-*` line of the notice's style is a declaration of `web/src/styles/tokens.css`; THE WORDING LAW on the `<dialog>` element's markup alone (its text names the instance, the hosted viewer, the download and `show-trace`; a case-insensitive search for popup, retry, blocked, allow and `trace.playwright.dev` finds nothing in it — never the whole shell) | Go: `internal/reports` (the mirror, the sync, the wording, the hooks; names the implementer's), `internal/server`, `internal/offline` (the nonce count moves from four to five, the script tags from five to six) | a part missing, late or unnonce'd; a hook gone from a re-vendored bundle or left a substring of another; a token line drifted; the advice written into the dialog's text |
| the pairs | the idle mount pixel-identical (sixteen pairs, four views, both themes, 1440 and 390); the refused action before (the vendored dialog) and after (ours), both themes, 1440 and 390; the reduced-motion read | the lane's captures, read by the UI review | a pixel outside the notice |
| P1, P2, P7 to P12 | standing; P10's dialog block moved as above; the two compare-page cells | the journey battery | as before |

Each mutant below was applied ALONE to the candidate on the vendored
mount (`50-mutants-probe.out`; RED = its pin catches it); the Go-side
mutants are read from the pins' letters.

| # | the mutant | reds |
|---|---|---|
| M10 | the notice's script removed | P13, P14, P15, P17, P18: no notice, the vendored dialog visible |
| M11 | the hide removed | P13: the vendored overlay visible behind the notice |
| M12 | the vendored advice written as the notice's text | P13's wording leg and P19's wording law |
| M12b | the standing copy shown for a missed row | P13: the no-download copy is not read |
| M13 | the footer reversed (Close first) | P14: focus lands on the Close button |
| M13b | the trigger memo removed (no capture-phase click record) | P14's synthetic-click legs (the click that moves no focus returns the focus nowhere) and P17 (no download offered) |
| M14 | the explicit focus return removed | P14's synthetic-click legs (the focus is not returned on them); it SURVIVES a real click's leg in Chromium, where the platform's own close steps return the focus — those legs exist for that reason |
| M15 | the vendored close removed (our close path no longer clicks the overlay) | P15's Close-button and backdrop legs; it survives Escape's, where the viewer's own key listener closes its modal |
| M15b | the close and the un-hide removed | P15: the overlay hidden under a locked page |
| M16 | the notice keyed on the viewer's modal, not on its blocked dialog | P16: a text attachment's own modal is answered by the notice |
| M16b | the notice wired to the guard's refusal | P16: a script's refused open raises it |
| M17 | the download armed at every close | P17: Escape, Close and the backdrop start a download (the candidate's own first draft, measured: `45-page-events-probe.out`) |
| M18a | the ring dropped | P18 |
| M18b | the reduced-motion re-step dropped | P18: a moving entrance under the preference |
| M18c | a raw surface (`#ffffff` for the overlay slot) | P18: the dark surface is not the binding's |
| M19 | a part of D7 dropped from the shell | P19: the mirror's REQUIRED PRESENT |
| M20 | a token line edited in the notice's style | P19's sync |
| M21 | "Allow popups" written into the dialog's text | P19's wording law and P13 |
| M22 | the backdrop read as any click on the dialog (the pointer's position never read) | P14: a plain click on the text, or a drag from the title to the text, closes the notice; it SURVIVES every other leg of P14 and P17 (measured: `trace-notice-review2-logs/35-m22-mutant-probe.out`) |

The standing mutants M1 to M9c red where they red today. M22's legs were
re-measured on the fix pass's candidate (`70-backdrop-probe.out`: the
title-to-text drag, a plain click on the text or the title and a drag
from the backdrop into the text stay open; the backdrop tap closes).

## Queued (returned to the master, not absorbed)

- A MASK TOKEN: the app's dialog mask is Naive UI's hard-coded
  `rgba(0, 0, 0, .4)`, not a token; the notice copies that value with its
  citation under a notice-local name. A `--tor-*` mask token is the design
  system's to add, in `tokens.css`, and both consumers to move.
- THE WRAPPED MOUNTS: the report view's iframe and the compare page's
  iframe carry the same shell, so the notice lives in the iframe's own
  document and its top layer is the iframe's. Not measured here (the SPA
  is not built in a spec lane): the two compare-page cells and the
  landing's click-through read it.
- FIREFOX AND SAFARI: not measured (Playwright's engines for them are not
  installed on this box). The trigger memo is designed for the browser
  that focuses no button on a click; `::backdrop` animation is progressive
  (without it the notice appears at once). A re-check reads both where an
  engine is.
- THE DOWNLOADED FILE'S NAME: the vendored handler names the file
  `<id><ext>`, the content hash in our mount (measured:
  `2f230c00….zip`), so the notice's command says `<file>`, never a name.
  A friendlier name is the vendored download's and the synthesizer's ids'
  question.
- THE VIEWER'S OWN MODAL has no focus management (Allure's): recorded, not
  this change's.
- THE OVERSHOOTING SELECTION DRAG: a selection drag that starts inside the
  notice and releases on the backdrop closes it, as it closes the oracle
  (design §5; B7 and O7 of `trace-notice-review3-logs/30-backdrop-probe.out`);
  the house's own `TorDialog` stays open there, its mask being an element
  of its own, read by the target. A recorded `pointerdown` position would
  keep the notice open, one condition with its pin and mutant beside it:
  queued, not this change's.
- OPTION B (the operator's opt-in for the hosted viewer): the owner's
  (O1 of the same confirmation), untouched here.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/trace-notice-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate add-trace-blocked-notice --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md` and the lane's `HANDOFF-spec.txt`.
