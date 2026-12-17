# Proposal: fix-popup-guard-hardening

## Why

THE FINDING (measured on `main` at `c9f19c48`, on the vendored Awesome
viewer 3.34.1 it ships, in Node 24.13.0 and in headless Chromium
160.0.8195.19, on the mount a build of that commit served): the popup guard
`fix-awesome-trace-popup` landed (`openGuardBody` in
`internal/reports/shell.go`, PR #19) is a script, not a policy — its own
design says so — and three roads stay open past it: the first two read the
shipped guard's own rule wrongly, the third is a method it never wrapped.
None is reachable for the trace attachment's hand-off today: the vendored
trace action opens `window.open("", "_blank")` FIRST, which the guard
refuses, and it needs that returned window to write its loader into and
post the blob to; the host is a constant in the entry bundle; the only
data-driven open is the history bar's, with `noopener,noreferrer`, which
cannot be written into or posted to. Each is still a road a later build
can take.

- **ROAD 1 — THE TRAILING DOT.**
  `new URL("https://trace.playwright.dev./").hostname` KEEPS the dot, so
  the exact compare does not refuse the host. Measured on the mount under
  the shipped guard,
  `window.open("https://trace.playwright.dev./", "_blank")`
  returns a window and a popup's request leaves for that URL — the same
  for a percent-encoded dot (`trace.playwright.dev%2e`, which the
  parser decodes to the dot), for the upper-case host, for the ideographic
  stops the parser maps to the dot and for two trailing dots
  (`30-browser-probe.out`, B, R1a to R1e).
- **ROAD 2 — THE BOXED EMPTY STRING.** `new String("") === ""` is false, so
  it passes the empty test; the guard then parses `""` against the document
  and reads the MOUNT's own host, and the native opens `about:blank`.
  Measured: a window and a page (B, R2a); `[]` is the same road
  (`String([])` is `""`; R2b). A destination whose conversion throws is
  swallowed to null where the native throws.
- **ROAD 3 — `document.open(url, name, features)`.** The three-argument
  form runs the window-open steps natively, past the guard. Measured in
  Chromium with a control document (A3): with ZERO, one or two arguments —
  every shape, `(host, "_blank")` included — `document.open` opens the
  DOCUMENT for writing and never a window; with three or four it opens a
  WINDOW (a `Window` comes back, the host's request leaves;
  `("", "_blank", "")` opens `about:blank`). On the mount under the shipped
  guard (B, R3a to R3c),
  `document.open("https://trace.playwright.dev/", "_blank", "")`
  returns a window and a request leaves for the host. The
  shipped viewer never calls it: zero `document.open` sites in the 117
  files of the vendored tree (the one other `.open(` is an
  `XMLHttpRequest`'s); the trace opener writes its loader with
  `document.write` into the window the refused open never hands it.

On Dec 17 the owner's standing word, carried verbatim: "Do next what Opus
recommends .." — read against the ledger's beat of that morning, which
ranks the guard's roads as its risk R4 and names the popup micro.

What Opus recommends, from its record
(`_work/briefs/train-confirmation-1217c-opus.md`, R4 and its reading of
the guard): "the queued popup micro (add `document.open`); a re-vendor's
P10", and "It should join the trailing-dot micro item as one more named
road." Its reading here: the three roads close NOW, in one change, each
with the smallest cure that is true in the browser — not behind a
re-vendor; a re-vendor's P10 stays the standing watch.

## What changes

- **CURE 1 — THE HOST AFTER NORMALIZATION.** The guard compares the URL
  parser's `hostname` lower-cased and stripped of its trailing dots and
  percent-encoded dots (design §2): `trace.playwright.dev.`,
  `trace.playwright.dev%2e` and the case-folded spellings are the host.
  What the parser keeps, measured (Node and Chromium; `10-url-probe.out`,
  `30-browser-probe.out` A1): one, two and three trailing dots; a
  percent-encoded dot DECODED under every scheme that reaches a host (http,
  https, ws, wss, ftp, file — `dev%2e` reads `dev.`, an inner one reads a
  dot) and KEPT under an opaque host (`foo://trace.playwright.dev%2e`);
  the case folded under a special scheme and kept under an opaque one; the
  ideographic stops mapped to dots. The strip takes both shapes, so the
  rule does not depend on the scheme. Not the host, as before: a subdomain,
  a look-alike, the host in a path, a fragment or the userinfo.
- **CURE 2 — THE STRING VALUE, ONCE.** The destination is converted to a
  string once, BEFORE the try that guards the parse; the empty test reads
  the VALUE (`""`), so a boxed empty string, an empty array and an empty
  result of `toString` are the empty destination; `undefined` and `null`
  stay the absent destination (design §3). A conversion that throws throws
  to the caller as the browser's own open would — nothing opens either way
  (measured: the native throws the `RangeError`; the shipped guard returns
  null).
- **CURE 3 — `document.open`, BY ARGUMENT COUNT.** The same `refused` reads
  `document.open` when it is called with three or more arguments — the
  window-open form — and with fewer the call is the browser's own, never
  read (design §4). The wrap is an own property of the document that boots
  the viewer (in Chromium `document.open` lives on `Document.prototype`);
  it survives the classic form, which keeps the same document object, and
  a same-origin window the mount opens TO THE MOUNT'S OWN DOCUMENT carries
  it too, the guard booting there as it boots in the mount (measured,
  `31-own-prop-probe.out`); a same-origin window opened to any other
  document carries neither wrap (measured in the spec review,
  `popup-hardening-review1-logs/20-chromium-replay.out`, F) — the queued
  class below.
- **THE ORDER IN THE BOOT SLOT IS UNCHANGED:** one script, after the
  base-URL pinner and before the bundle's `<script src>`, nonce'd on the
  served mount and bare in the export's `index.html` — both outputs of the
  one `ShellHTML` (design §5).
- **P1 MOVES IN LOCKSTEP:** the Go pins that read the guard's body by its
  law strings (`shell_open_guard_test.go`, `it_reports_test.go`,
  `export_test.go`) name the host compare's normalized text — the literal
  `parsed.hostname === "trace.playwright.dev"` moves in those three files —
  and the `document.open` wrap; the order, the nonce and the presence they
  pin are unchanged, and no pin reads the guard's size.
  `shell_mirror_test.go`'s D6 predicate (`window.open` and
  `"trace.playwright.dev"`, both still in the body) matches unchanged:
  rightly out of the zone.
- **THE DOC THAT NAMES THE BODY:** `VENDORED.md`'s D6 names the wrapper for
  both methods and the body as this change's.
- **THE PINS:** one new journey cell on the vendored mount,
  `guard-reads-what-the-call-names` (P7, P8, P9, P12 and the live open
below), beside the
  two standing cells, whose bodies do not change.

## What does NOT change

- **THE LAW.** Its first sentence stands as landed: the embedded report
  SHALL NOT, by an action of its own, hand an attachment's bytes to a page
  outside the instance's origin. The trace action is refused exactly as
  before, the viewer shows its own popup-blocked dialog, the app shell
  keeps its own policy. No reader sees a difference: no pixel moves (an
  empty diff under `web/src` — A18: no UI review owed) and the docs line in
  `docs-site/docs/guides/testruns.md` stands.
- **THE CSP.** `serveShell`'s Content-Security-Policy stays byte-identical
  on both mounts (P1 pins it); `uiBaseCSP`/`uiCSPWith`, both nginx confs
  and the proxy conf's mount block stay as they are — its sentence names
  the shell's own `window.open` guard and is still true.
- **THE ANCHORS.** The delta's three anchors are sentences of the standing
  letter, each carried whole (pure insertions: 0 replaced, 0 lost words).
  The standing cells `trace-opener-never-leaves` and
  `awesome-links-still-open` keep their bodies and stay green; the bundle's
  four programmatic opens and eight anchors behave as the first design's §3
  lists them (measured again under the candidate: a `#id` new tab, a
  `blob:` tab, the history bar's noopener popup, the issue link, the
  download — `30-browser-probe.out`, C).
- **THE VENDORED BYTES, the mount's routes and auth order, the compare
  page's iframe, the per-result mount.**

## The acceptance (A4: behavior, never mechanics)

| # | the pin | where | reds when |
|---|---|---|---|
| P7 | the host after normalization: from the mount's own document `window.open("https://trace.playwright.dev./", "_blank")` and `window.open("https://trace.playwright.dev%2e/", "_blank")` each return null and open no window, no request leaving the origin; and the case folded: `window.open("foo://TRACE.PLAYWRIGHT.DEV./", "_blank")` — an opaque host the parser leaves in its case — returns null | the journey cell `guard-reads-what-the-call-names` | a window returns, a popup opens or a request leaves; on the third input a window returns |
| P8 | the string value, once: `window.open(new String(""), "_blank")` and `window.open([], "_blank")` return null and open no window; an absent destination likewise — `window.open(undefined, "_blank")` (the native's own default: a blank window the opener can write into) and `window.open(null, "_blank")` return null and open no window; a destination whose `toString` throws throws to the caller and opens nothing | the same cell | the boxed string, the array or an absent destination opens; the throw comes back as null |
| P9 | `document.open` by argument count: `document.open("https://trace.playwright.dev/", "_blank", "")` and `document.open("", "_blank", "")` return null and open no window, and so does `document.open("", "_blank", "", "x")` with a fourth argument | the same cell | a window returns or a page opens |
| P12 | the classic form untouched: in a same-origin window the cell opens FROM the mount TO THE MOUNT'S OWN DOCUMENT — the guard witnessed there first: a three-argument `document.open` to the host returns null in that window (never the mount itself, which the classic form replaces) — `document.open()` hands the document back and a write lands | the same cell | null comes back where the document should; a window whose three-argument call returns a window is no witness and reds first |
| the live open (the nulls' proof) | from the mount's own document, BEFORE the refusals, a same-origin `window.open` (the standing cell's M3 leg) and a three-argument `document.open` to a same-origin URL each return a window and open a popup | the same cell | a null where a window should come back — a context that blocks popups would make every `=== null` the browser's, not the guard's |
| P1 | the guard script present exactly once, nonce'd where the shell carries a nonce, BEFORE the bundle's `<script src>`, on the served mounts and in the export's `index.html`; its law strings moved with the body (the normalized host compare, `document.open`); the header byte-identical | Go: `internal/reports`, `internal/server`, `internal/offline` | the guard missing, late, unnonce'd, a law string gone, the header moved |
| P2, P10, P11 | the two standing cells, unchanged and green; the compare-page cells green | the journey battery | as before |

A mutant that survives its pin is a finding against the pin (A9). Each row
below was measured with that one cure reverted in the candidate — on the
vendored mount (`40-mutants-probe.out`), M7b and M8c on a control document
in the spec review (`popup-hardening-review1-logs/21-chromium-mutants-odds.out`).

| # | the mutant | reds |
|---|---|---|
| M7 | the normalization removed (the exact hostname compare back) | P7: the dotted host and the percent dot open a window and a page; the upper-case opaque host returns a window |
| M7b | the lower-casing removed (the strip kept) | P7's third input: the upper-case opaque host returns a window; null nowhere else |
| M8 | the empty test back on the raw value (the conversion back inside the try) | P8: the boxed string and the empty array open, and the throw comes back as null |
| M8b | the conversion inside the try (the throw swallowed to null) | P8's throw leg |
| M8c | the absent test dropped (`undefined` and `null` converted like any value: `"undefined"` and `"null"` parse as relative URLs) | P8's absent legs: a blank window and a same-origin page open |
| M9 | the `document.open` wrapper removed | P9 |
| M9b | the wrapper keyed on EVERY call (the classic form read by the rule) | P12 |
| M9c | the wrapper keyed on three exactly (a fourth argument passes) | P9's four-argument leg |

The standing mutants M1 to M6 and M2b red where they red today.

## Queued (returned to the master, not absorbed)

- A REALM BEYOND A DOCUMENT THAT BOOTS THE SHELL — a same-origin window
  the viewer opens to any other document (its `document.open` and its
  `window.open` are the natives), a fresh same-origin iframe's
  `contentWindow.open` or `contentDocument.open`, the compare page's
  `window.parent.open` from inside the mount's iframe — carries neither
  wrap: the class the first design's §3 and §7 name ("a same-origin window
  the guard allows and the opener then navigates"), bounded by P10 and the
  re-vendor's re-read of the bundle's open sites.
- The export's single layer (R5: the queued export-attachments item carries
  it); the viewer's misleading "Allow popups and retry" modal (R7:
  `add-trace-blocked-notice`); the trace default (R8, O1: the owner's).
- The letter's word for `about:` and for a destination that does not parse
  (the design's reading, never the letter's): not this change's.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/popup-hardening-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate fix-popup-guard-hardening --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md` and the lane's `HANDOFF-spec.txt`.
