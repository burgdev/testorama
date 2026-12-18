# Design: add-trace-blocked-notice

All facts below were measured for this spec in headless Chromium
160.0.8195.19 (Playwright 1.66.0) on the vendored Awesome mount (3.34.1)
served by a build of `main` `cb1906d0` on the private port 8962, the
candidate swapped into the SAME boot slot by response rewriting (its style
after the loader's style element, its closed dialog and its script right
after the guard's, under the shell's own nonce), the document's order
untouched; re-measured after round 1's fix pass (the focus rule reversed,
the no-download state, the command named in the description:
`60-fixpass-probe.out`) and after round 2's (the backdrop read by the
pointer's position: `70-backdrop-probe.out`). Evidence:
`/home/tobias/.tmp-ci/trace-notice-spec-logs/`
(`30-vendored-modal-probe.out`, `41-notice-probe.out`, `44-misc-probe.out`,
`45-page-events-probe.out`, `46-pair-diff.out`, `47-idle-views.out`,
`48-contrast-probe.out`, `50-mutants-probe.out`, `51-token-sync.out`,
`60-fixpass-probe.out`, `70-backdrop-probe.out`); the candidate itself:
`40-notice-candidate.css.txt` (md5 `449dbb24…`),
`40-notice-candidate.dialog.html` (`9ec8e41a…`),
`40-notice-candidate.js` (`b8a0a66e…`), the three under
`40-candidate.md5`; round 1's and its fix pass's bytes are kept beside
them under `round1-candidate/` and `fixpass2-candidate/`. Nothing left the
box: every request was routed, the host stubbed. Firefox and Safari were
not measured (their engines are not installed on this box).

## 1. The vendored modal as it is today (3.34.1)

The viewer's trace action (`Nl`) calls the opener (`kl`):
`window.open("", "_blank")` first; under the guard it returns null at
once, the opener returns false, and the action opens the viewer's modal
(`ya`) with the title `Playwright Trace Viewer | <name><ext>` and one
component (`Al`), a `div[data-testid="pw-trace-popup-blocked"]`: a
paragraph and a flat button, "Retries". Measured on the mount:

| what | as measured |
|---|---|
| the overlay | `div[data-testid="attachment-modal"].styles_modal-overlay__xdM2o`: `position: fixed; inset: 0; z-index: 1000; display: flex`, its background the mount's own `--color-bg-overlay` (light `rgb(251, 254, 254)`, dark `rgb(33, 44, 44)`): OPAQUE, the whole viewer under it; it sits INSIDE the viewer's tree (`div#app > div > the overlay`), never at the body |
| the panel | `div.styles_modal-content__2yYdb`: 1296 by 720 at 1440 by 900 (a 90vw by 80vh box), 351 by 675 at 390 by 844; no border, no radius, no fill of its own |
| the header | `div.styles_modal-header__IcCg9`, 64px tall (80 at 390): the title (`headings-head-s`) and two 32 by 32 ghost icon buttons — a fullscreen toggle and the close cross |
| the body | `div.styles_modal-data__tEK64 > div.styles_modal-data-component__3HBgz > [data-testid="pw-trace-popup-blocked"]`: "Browser blocked opening Playwright Trace Viewer." then "Allow popups and retry." and the 52 by 24 "Retries" button |
| behaviour | Retry: the same modal again, 0 popups, 0 requests (measured twice); Escape closes it (a keydown listener on the document) and so does a click on the overlay (its own click handler); while it shows `document.body.style.overflow` is `hidden`, restored at its close |
| focus | none moved, none trapped, none returned: the click leaves the focus on the action, and Tab from there walks the page BEHIND the overlay (measured) |
| the mount's root | `data-theme="light"` or `"dark"` on `<html>`; the `--color-*` and `--font-*` slots resolve to the brand binding's values; NO `--tor-*` token is defined in the mount (all read empty) |

Screenshots, both themes at 1440 and 390: `30-vendored-modal-*.png` and
`41-p-before-modal-*.png`.

## 2. The way out, as read

WHAT THE ACTION DOES WITH THE ATTACHMENT. `kl` is handed a blob it does not
have yet: `async () => (await fetchAttachment(link)).blob()` — the same
helper the viewer's downloads use, `GET data/attachments/<id><ext>?attachment`
on the mount — and would `postMessage({method: "load", params: {trace:
blob}})` to `trace.playwright.dev` 1750 ms after navigating the popup
there. So the bytes the hosted viewer would receive are exactly the
attachment's stored bytes, fetched from the instance.

WHAT THE ROW OFFERS. The trace row carries a second action beside the
trace one: `button[data-testid="attachment-download-button"]`, "Download
attachment" — the viewer's download (`iQ`): the SAME fetch, a blob URL, an
anchor with `download="<id><ext>"`, clicked. P11 already pins that the
download starts; measured here it does, and the saved file is named by
the attachment's id, the content hash in our mount (`2f230c00….zip`).

WHAT PLAYWRIGHT'S DOCS SAY (`playwright.dev/docs/trace-viewer`, read for
this spec): a saved trace opens with the Playwright CLI, `npx playwright
show-trace path/to/trace.zip` ("Make sure to add the full path to where
your `trace.zip` file is located"), or in the browser at
trace.playwright.dev, where a trace file is uploaded by drag and drop.

THE RULING. The truthful alternative is download-then-open-locally: the
notice names it and carries the row's download as its primary button. The
hosted viewer's drop zone is a road the READER may take in a tab of their
own; the notice does not name the third-party host (the law binds the
embedded report's actions). The command's argument is `<file>`, since the
downloaded file's name is the vendored handler's, not ours.

THE COPY (the dialog's text, verbatim; the wording law P19 reads it on
the served shell):

- the title: "This trace stays on the instance"
- the text: "Testorama keeps attachments on this instance and does not
  open the hosted Playwright trace viewer. To view the trace, download
  the file, then open it with Playwright's trace viewer:"
- the command: `npx playwright show-trace <file>`
- the buttons: "Download trace" (primary), "Close"

Sentence case, no em dash, "Testorama" with its capital; it never reads
popup, retry, blocked, allow or the host's name (a case-insensitive search
in the Go pin, over the `<dialog>` element's markup alone — never the whole
shell, where the script's selector and the style's comment contain
"blocked"). Named by its title, described by its text AND its command
(`aria-describedby` names both). THE NO-DOWNLOAD STATE has its own copy.

## 3. The placement: D7, three parts of ours in the shell

`ShellHTML` writes, and nothing else moves:

1. THE STYLE, a `<style>` element of ours in the head, after the loader's
   (D5's block lives inside the loader's; ours is its own element, so the
   mirror strips it whole).
2. THE DIALOG, a closed `<dialog>` written in the body after the guard's
   script; closed, it renders nothing (the UA sheet: `dialog:not([open])`
   is `display: none`) — the idle mount is pixel-identical (measured, 0
   px over sixteen pairs).
3. THE SCRIPT, in the boot slot immediately after the dialog: after the
   guard's script, before the bundle's `<script src>`, nonce'd where the
   shell carries a nonce (D3: five inline scripts), bare in the export's
   `index.html`. The D7 script contains neither `window.open` nor the
   host's name, so the mirror's D6 predicate still finds the guard alone;
   the mirror strips D7's script by its own marker (`tor-trace-notice`),
   REQUIRED PRESENT.

The mount's CSP admits all three as it stands: `style-src 'self'
'unsafe-inline'` (the loader's inline style relies on the same source) and
`script-src 'self' 'nonce-…'`. The export has no CSP and carries the three
parts by construction.

THE VEHICLE (the brand binding's own law, reused). The notice's style
READS the binding's `--color-*` and `--font-*` slots through `var()`,
following the viewer's theme with no theme rule of its own, and carries,
scoped to its root, the `--tor-*` tokens the binding does not, each a
byte-identical copy of its declaration in `web/src/styles/tokens.css` (the
sync law's shape; `51-token-sync.out`: 23 lines, 0 missing; the Go pin
re-reads it). The mask — Naive UI 2.45.3's `rgba(0, 0, 0, .4)`, which
`App.vue` does not override — is no token and carries a notice-local name.

## 4. The trigger, the hide and the close

THE TRIGGER IS THE VENDORED DIALOG'S APPEARANCE. A `MutationObserver` on
the document runs `querySelector('[data-testid="pw-trace-popup-blocked"]')`
at each mutation batch and shows the notice when the element is there and
the notice is closed. Ruled so because the viewer renders that element
for one action only, the refused opener: the notice answers exactly that
action — never a script's refused `window.open` (M16b), never another modal.
The hooks are the package's own TEST IDS, not its CSS-module class names:
`styles_modal-overlay__xdM2o` carries a content hash that churns between
builds — the brand binding's own comment says so and selects
`[class*='styles_…']` for that reason — while a test id is the package's
contract with its own tests and with the standing cell, which already
pins `pw-trace-popup-blocked`. The four hooks the notice reads
(`attachment-modal`, `pw-trace-popup-blocked`, `attachment-download-button`,
`test-result-attachment` — the row the download is found in) are in the
vendored entry bundle, EACH AS ITS OWN ATTRIBUTE (`"data-testid":"<id>"`,
never a substring: `attachment-modal-preview-toggle` and
`test-result-attachment-header` would satisfy one) and pinned against the
vendored bytes (P19): a re-vendor that drops one reds there, never
silently. IF THE DIALOG DISAPPEARS at a re-vendor, the notice never shows
and the vendored dialog shows as today — the safe degradation.

THE HIDE, BEFORE THE FIRST PAINT. In the same observer callback the
overlay the blocked dialog sits in (`blocked.closest('[data-testid=
"attachment-modal"]')`) gets an inline `display: none`. The callback is a
microtask of the task that inserted the overlay, so no frame ever shows
it (measured: at the first animation frame after the insertion the
overlay reads `display: none`; by a compositor screencast, light and dark:
0 of 13 post-click frames carry the overlay, where a hide two frames late
shows it for one frame (`trace-notice-review1-logs/30-classify.out`)).
Out of the paint, it is out of the accessibility tree too (measured: the
CDP tree carries neither node), and the viewer never writes that
element's `style`. "OURS ABOVE THEIRS, BOTH SHOWN" is ruled out: the
advice would stay readable through the scrim, the Retry loop one click away.

THE CLOSE, THROUGH THE VIEWER'S OWN PATH. When ours closes, the script
clicks the hidden overlay — the viewer's own backdrop-tap handler
(`onClick: closeModal` on the overlay at 3.34.1), measured to unmount the
modal and release its scroll lock — so the viewer's state stays its own.
Were the overlay still mounted then, it is un-hidden: today's dialog,
never a hidden modal over a locked page (M15 reds P15 by that un-hide,
M15b, with it gone, by the held lock). On Escape the vendored modal
closes by ITS OWN key listener before our exit begins; both engines, one key.

## 5. The dialog: markup, role, focus, keyboard, the download

```html
<dialog class="tor-trace-notice" id="tor-trace-notice" role="alertdialog" aria-modal="true"
        aria-labelledby="tor-trace-notice-title" aria-describedby="tor-trace-notice-text tor-trace-notice-cmd"
        data-testid="tor-trace-notice">
  <h2 class="tor-trace-notice-title" id="tor-trace-notice-title"><span data-notice-copy="title">This trace stays on the instance</span><span data-notice-copy="missed-title">This trace is no longer on the instance</span></h2>
  <div class="tor-trace-notice-body">
    <p class="tor-trace-notice-text" id="tor-trace-notice-text"><span data-notice-copy="text">…the text of §2…</span><span data-notice-copy="missed-text">The attachment was pruned from this instance by retention, so there is no file to download or open.</span></p>
    <code class="tor-trace-notice-cmd" id="tor-trace-notice-cmd">npx playwright show-trace &lt;file&gt;</code>
  </div>
  <div class="tor-trace-notice-actions">
    <button type="button" class="tor-trace-notice-btn tor-trace-notice-btn-download" data-notice="download">Download trace</button>
    <button type="button" class="tor-trace-notice-btn tor-trace-notice-btn-close" data-notice="close">Close</button>
  </div>
</dialog>
```

Both copies live in the markup (the Go wording law reads both); the
script's `is-missed` class hides the one that does not apply, and the command.

THE ROLE IS `alertdialog`, ruled. The notice interrupts (the reader's
action produced no result), carries a control that takes the focus, is
described by its text and its command (the text alone in the no-download
state), and replaces a modal the viewer itself made: `role="status"`
suits a live region that neither blocks nor takes focus, a toast's
grammar — the house has no toast pattern, and the action's response is a
dialog in the oracle (parity kept: the grammar unchanged, the message replaced).

FOCUS. `showModal()` runs the platform's dialog focusing steps: the first
focusable control in tree order — the primary, or the Close button where
no download is offered (the primary is `hidden` then, so the steps skip
it). The footer's order IS the focus order (M13, reversed, reds P14). On
close the platform's own steps return the focus to the element focused
when the dialog opened; the script also returns it explicitly to the
trigger — the last pressed button, remembered by the capture-phase click
record, which the raising press has always set (the observer's callback
runs in that press's own task), else the element focused at the show —
because a browser that focuses no button on a click leaves the focus where
it was: on the document, or on another control (a field, a tab), and that
stale element is not the action. (Round 1's draft preferred the focused
element; the review reproduced the focus landing on the tab:
`trace-notice-review1-logs/32-focus-and-cost-probe.out`, A3 and A4.) A
synthetic click stands for that browser in the cell, once with the
document focused and once with another control focused; M14 reds those
legs and survives a real click's, where the platform returns the focus
alone. Tab stays in the notice (the rest of the document is inert under a
modal dialog); past the last control the focus passes to the browser's
own UI and comes back (measured: Download, Close, the browser UI,
Download) — the house's own containment, inert without a trap.

THE NO-DOWNLOAD STATE. A missed trace attachment reaches the notice like
any other; there the title reads "This trace is no longer on the
instance", the text "The attachment was pruned from this instance by
retention, so there is no file to download or open.", the command and the
primary are hidden, Close alone holds the focus, and the description names
the text alone. The vendored row tells the state (its download action
disabled: `isDisabled: link.missed`); the script sets `is-missed`, whose
rules hide the standing copy and the command and drop the command's id
(M12b: the standing copy for a missed row reds P13).

THE THREE CLOSES. Escape (the dialog's native `cancel`), the Close button
and a tap on the backdrop run one exit: the vendored overlay is clicked
(§4), the notice fades over `--tor-motion-fast`, then `close()`; on the
`close` event the
un-hide fallback runs, the focus returns, and a download the reader asked
for by the primary button is started — the row's own download button is
clicked then, after the dialog has closed (nothing is inert by then). By
that button ALONE: the candidate's first draft armed the download at
every close and an Escape downloaded the trace (measured,
`45-page-events-probe.out`); the fix is one flag set in the button's own
handler, and M17 pins it.

A TAP ON THE BACKDROP IS READ BY THE POINTER'S POSITION at the release,
outside the notice's box, never by the click's target: the platform sends
a backdrop tap as a click whose target is the dialog, and so does a drag
across two of its parts (their common ancestor). Read by the target, the
first candidate closed on a drag from the title to the text — a fourth
close the oracle has not, its overlay and its content being two elements;
read by the position it stays open, the three closes unchanged
(`trace-notice-review2-logs/34-backdrop-probe.out`,
`36-backdrop-fix-probe.out`); M22 pins it. The handler reads the click's
`clientX`/`clientY` against the dialog's box (the implementer's mechanics
stay theirs); re-measured (`70-backdrop-probe.out`,
`trace-notice-review3-logs/30-backdrop-probe.out`): the drag, a plain
click on the text or the title stay open; a drag out to the backdrop
closes, in the oracle too; a drag in from the backdrop stays open where
the oracle CLOSES — a recorded difference: the release alone is the law,
a press on the backdrop that ends inside the notice being no tap; the
keyboard's clicks act as before.

## 6. The style: tokens, both themes, motion, the floor

| part | the value | from |
|---|---|---|
| the surface | `--color-bg-overlay`, 1px `--color-border-default`, radius `--tor-radius-card` (10, as TorDialog's panel), `--tor-shadow-overlay` (its light and dark lines) | the binding; tokens.css |
| the type | `--font-family` (IBM Plex Sans); body `--tor-text-base` (15) on `--tor-lh-body` (1.45); title `--tor-text-sm` (14) at 600, a 44px bar; the command `--font-family-mono` at 14 | the binding; tokens.css |
| the colours | text `--color-text-primary`; hairlines `--color-border-subtle`; the command's well `--color-bg-primary`; the primary `--color-intent-primary-bg` with `--color-intent-primary-on-bg` (hover `-hover`); the ghost `--color-control-bg` with `--color-text-secondary` | the binding |
| the mask | `rgba(0, 0, 0, .4)`, both themes | Naive UI's `modal-mask` (§3) |
| the ring | 1px `--color-focus-ring` at a 2px offset, `:focus-visible` only; the forced-colors fallback `2px Highlight` | the binding; tokens.css; base.css's law |
| motion | entrance: opacity with `scale(--tor-scale-pop) translateY(--tor-shift)` to rest over `--tor-motion-base` on `--tor-ease-out`, the backdrop a fade; exit: opacity over `--tor-motion-fast` on `--tor-ease-in` | tokens.css |
| reduced motion | the token block re-stepped on the notice's root: 80ms, the scale 1, the shift 0 — an opacity-only fade (measured: `80ms`, identity transform) | tokens.css's reduced-motion wall |
| the hit floor | the house inset on `::before`: 24 on a fine pointer, 44 on a coarse one, the painted box 28 on both (measured at 390 with `hasTouch`: 7.5px beyond each vertical edge still hits, 8 does not) | STYLEGUIDE, A11y floors |

Measured through a canvas, composited over the surfaces each sits on
(`48-contrast-probe.out`), at rest and hovered:

| the pair | light | dark |
|---|---|---|
| the title, the text, on the surface | 16.46:1 | 12.24:1 |
| the command, on its well | 15.66:1 | 14.87:1 |
| the primary's label | 5.89:1 (hovered 7.48) | 5.40:1 (hovered 6.24) |
| the Close label, on its fill over the surface | 6.92:1 (hovered 12.93) | 5.20:1 (hovered 7.09) |

The width is `calc(100vw - 48px)` capped at 480 (342 by 269 at 390, 480
by 226 at 1440), centred by the UA's fixed positioning; no width media
query exists in the style (L8), and the pointer query is not one. THE BAR
CARRIES NO ×, a recorded difference from the oracle's dialog (its header
carries the close cross beside a fullscreen toggle): one exit, one control,
the footer's "Close" — the house's word for that verb
(`DetectorActivateDialog`); no house precedent is claimed, since `TorDialog`
always keeps its bar's ×. Nothing else of the panel's treatment changes.

## 7. The laws: met in the mount, or waived with the reason

The design-system ratchet reads `web/src`; the notice lives in Go bytes
and the mount's document, where no `ui/` primitive exists. By their
letter, met: L6 (no em dash in the copy), L8 (no width line), L10 (every
duration and curve from a token), L11 (transform and opacity only), L13
(weights 400 to 600, no letter-spacing), L17's containment (inert by the
modal dialog; no trap), L18 (no native confirm), L19 (nothing in the
URL), L21 to L23 (secondary text at 6.92:1 on its fill, no text opacity,
no hex fallback in a `var()`). Waived, with the reason: L1 to L5, L7, L9 and
L20 (the id, clipboard, tier, popover-engine, inventory and chrome laws
bind `.vue` files and the SPA's chrome; the mount has neither); L12 (the
one keyframe set lives in `base.css`, which the mount does not load — the
notice's two keyframes are its own, named `tor-trace-notice-*`); L14 (the
mount loads no `base.css`; the notice carries the global rule's own two
declarations — `outline: var(--tor-focus-width) solid
var(--color-focus-ring); outline-offset: var(--tor-focus-offset)` and the
forced-colors `2px Highlight` fallback — copied, inventing none); L15 and
L16 (one key owner, one modal engine: the mount has no layer stack and no
Naive; the notice adds no keydown listener at all — the platform's
`cancel` is its Escape — and the platform's modal `<dialog>` is its
engine, the same containment the stack builds with `inert`); the
capture-phase click record, which is a memo and not an outside-click
engine (L4). The copy laws, the a11y floors and the motion chapter bind
by hard rule 8 and are met (§5, §6).

## 8. The pins and their mutants, measured

Each mutant ALONE in the candidate on the vendored mount
(`50-mutants-probe.out`; PASS = the pin holds, RED = caught; the wording
leg reads the dialog's whole text; the missed legs run on a real missed
attachment). `R` is RED; a row of several closes reads R when any does:

| the leg | cand. | M10 | M11 | M12 | M12b | M13 | M13b | M14 | M15 | M15b | M16 | M16b | M17 | M18a | M18b | M18c | M22 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| P13 the notice open, the vendored overlay hidden | pass | R | R | pass | pass | pass | pass | pass | pass | pass | pass | R | pass | pass | pass | pass | pass |
| P14 a click inside the notice (a plain click on the text, a drag from the title to the text) | pass | R | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | R |
| P13 the wording | pass | pass | pass | R | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass |
| P13 a MISSED trace: the no-download copy, the command and the primary hidden, Close focused, the text alone | pass | R | pass | pass | R | pass | R | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass |
| P14 the primary focused at open | pass | R | pass | pass | pass | R | R | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass |
| P14 Escape closes, the focus back (a real click) | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass |
| P15 after Escape: no vendored overlay, unlocked (the viewer's key path) | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass |
| P15 after the Close button: the same (our close path) | pass | R | pass | pass | pass | pass | pass | pass | R | R | R | pass | pass | pass | pass | pass | pass |
| P14 a click that moves no focus, the DOCUMENT focused: shown, the primary focused, Escape returns the focus | pass | R | pass | pass | pass | R | R | R | pass | pass | pass | pass | pass | pass | pass | pass | pass |
| P14 ... ANOTHER CONTROL focused: shown, the primary focused, Escape and Close return the focus, never to that control | pass | R | pass | pass | pass | R | R | R | pass | pass | pass | pass | pass | pass | pass | pass | pass |
| P16 another attachment's vendored modal untouched, no notice | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | R | pass | pass | pass | pass | pass | pass |
| P16 a script's refused opens raise no notice | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | R | pass | pass | pass | pass | pass |
| P17 "Download trace" offered, and it starts the download | pass | R | pass | pass | pass | pass | R | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass |
| P17 Escape, Close and the backdrop start no download | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | R | pass | pass | pass | pass |
| P18a the keyboard ring | pass | R | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | R | pass | pass | pass |
| P18b reduced motion: 80ms, no scale, no shift | pass | R | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | R | pass | pass |
| P18c dark: the surface and the primary read the binding | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | pass | R | pass |

Every mutant is caught by the pin the proposal names for it — M22 by the
second row; M14 and M15 survive only the legs the platform or the
viewer's own key path answer and are caught by the rows that exist for
them; M13b by five rows, M12b by the missed row; a mutant that reds
elsewhere harms nothing. A RESIDUAL: the focus fallback's tab-focused leg (no
raising press, a dialog injected by a probe) is confounded — the viewer's
own Escape shortcut leaves the result while ITS modal is not open — and
is unreachable at 3.34.1, where the press is the only raising path; a
re-vendor that raised the dialog with no click event would fall back to
the element focused at the show, and no pin would red
(`trace-notice-review2-logs/31-fallback-debug.out`).

## 9. The zone

`internal/reports/shell.go` (D7's three constants, `ShellHTML`'s three
writes, the shell comment's seventh deviation); `internal/reports/
shell_mirror_test.go` (D7's three strips, REQUIRED PRESENT) and the new
Go pins beside `shell_open_guard_test.go`; `internal/server/
it_reports_test.go` and `internal/offline/export_test.go` (the nonce and
script counts, the export's three parts); `internal/server/
routes_reports.go` (`serveShell`'s one comment line, "four of them"
becoming five — the comment alone, the header byte-identical); `web/tests/journey/
awesome-trace-opener.e2e.ts` (the standing cell's moved block, the new
cell `trace-blocked-notice`, the fixture's two attachments, the header's
mutant list); `internal/reports/vendor/awesome/VENDORED.md` (D7, D3's
count, the re-vendor recipe's "seven deviations"); `docs-site/docs/guides/
testruns.md` (the one sentence). OUT OF THE ZONE: `openGuardBody` and its
comment (byte for byte), the CSP itself, the vendored bytes, `web/src`
(an empty diff), `brand.css` (read, never added to), `tokens.css` (a mask
token is queued), the two other standing cells' bodies.

## 10. The evidence the UI review reads

- `41-p-{before,after}-idle-*.png` and `47-v-*-*.png`: sixteen idle pairs,
  0 px (`46-pair-diff.out`, `47-idle-views.out`).
- `41-p-before-modal-{light,dark}-{1440,390}.png` and
  `41-p-after-notice-{light,dark}-{1440,390}.png`: the refused action's
  pairs (the vendored dialog, then ours).
- `41-a-kb-open-light-1440.png` (opened by keyboard, the ring on the
  primary), `41-e2-text-modal-light-1440.png` and
  `41-e3-image-modal-light-1440.png` (the viewer's own modal for a text
  and an image attachment, untouched), `41-rm-notice-dark-1440.png` (under
  `prefers-reduced-motion: reduce`), `44-coarse-hastouch-390.png` (a coarse
  pointer).
- The fix passes' reads: `60-fixpass-probe.out` (the focus return from a
  click that moves no focus; the description naming the command; the
  no-download state: `60-missed-notice-*.png`, `60-missed-row-*.png`),
  `70-backdrop-probe.out` (the backdrop rule, three handlers), and the
  reviews' own (`trace-notice-review1-logs/`, `trace-notice-review2-logs/`).
- The computed reads: `41-notice-probe.out` (the surfaces, the ring, the
  Tab walk, the tree, axe, the durations), `48-contrast-probe.out` (the
  pairs of §6), `44-misc-probe.out` (the first frame, the hit sweeps).
