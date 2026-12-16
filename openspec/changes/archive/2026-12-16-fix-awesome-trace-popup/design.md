# Design: fix-awesome-trace-popup

## 1. Where the guard lives — one enforcement point, two outputs

`ShellHTML` (`internal/reports/shell.go`) is the ONE renderer of the
Awesome shell, and it already writes nonce'd inline scripts BEFORE the
bundle: the options, the base-href pinner, the data-ready flag. The guard
takes the pinner's slot — one more nonce'd inline `<script>`, emitted before
the bundle's `<script src>` — so it replaces `window.open` before any of the
viewer's code runs. Two documents come out of that one function: the shell
`serveShell` serves (`internal/server/routes_reports.go` — the standalone
mount, the per-result mount, and the compare page's iframe, the SPA's one
iframe of the mount) and the export's `index.html`
(`internal/offline/export.go` calls the same `ShellHTML`, without a nonce;
the guard needs none). The guard rides into the export for free, where no
header could: a static folder carries no response header, and `<meta>`
cannot carry `sandbox`.

The mount's Content-Security-Policy stays byte-identical — the cure is not
a directive. The app shell's policy (`uiBaseCSP`/`uiCSPWith`,
`internal/server/routes_ui.go`) and the nginx confs are untouched: they
govern the SPA's document, none of them emits a policy or a script on the
mount (`docker/nginx-proxy.conf`'s `location ~ ^/(api|testruns|files)/` adds
nothing; `nginx-default.conf` mirrors `uiBaseCSP` on the SPA's locations;
`api-edge.conf` is a plain proxy). P3 keeps it so: the mount block stays
policy-free AND carries no second guard (no injected script) — the Go
header and the shell's guard are the mount's one policy and one guard. One
sentence in the proxy conf's server-owned-planes block names the owner.

## 2. The guard's rule

An open whose destination is empty — `""`, absent, or an `about:` URL
(`about:blank`, `about:blank?…`, `about:srcdoc`: each an empty document the
opener can write into) — or whose destination names the host
`trace.playwright.dev` returns null, so the viewer shows its own
popup-blocked dialog — a modal with one button, "Browser blocked opening
Playwright Trace Viewer. Allow popups and retry.": advice that cannot
succeed here (the guard, not a popup blocker, returned null; Retry shows
the modal again). THE MATCH IS BY HOSTNAME, exactly: the destination is
parsed against the document's URL and refused when its hostname is
`trace.playwright.dev`, whatever the scheme, the port or the credentials
in front of it (`https://user:pw@trace.playwright.dev/` is the host;
`https://trace.playwright.dev@evil.example/`, a subdomain and a look-alike
are not); a destination that does not parse is refused; a destination
that redirects to the host is outside the rule — the rule reads what the
call names, and no shipped open names a redirecting URL. Any other open — a
same-origin, hash or `blob:` destination, a prior report's URL on another
origin — calls the browser's own `window.open`; every `<a target="_blank">`
is untouched, for the guard wraps `window.open` alone.

Why the empty destination: the shipped opener's first step is
`window.open("", "_blank")` — the window is written into, then navigated to
the host, then handed the blob. Why the host by name: a later build may
pass the URL directly. Why `about:blank` counts as empty: a later build may
write into a blank window the same way. Why nothing else: the bundle's
other three opens are a reader's legitimate actions (design §3).

## 3. What the guard touches — the shipped bundle's opens, measured

| site in the shipped 3.16.0 bundle | the guard | measured |
|---|---|---|
| the trace opener — `window.open("", "_blank")` | REFUSED → null | the viewer's own dialog, zero popups, zero requests (`fixpass/guard-probe.out` G1) |
| the Environments tab's new-tab button — `window.open("#id", "_blank")` | the browser's own | a window (`probe-f.out`) |
| the history-trend bar — `window.open(url, "_blank", "noopener,noreferrer")`, a prior report's URL | the browser's own, whatever its origin | a popup to a loopback URL, its request counted (G1) — the reviewer's broader rule refused this; the master's keeps it |
| the image attachment modal's new tab — `globalThis.open(blob:…, "_blank")` | the browser's own | a popup (`probe-f.out`) |
| the eight `<a target="_blank">` sites — the result's issue, TMS and plain links (`test-result-meta-link`), a linkified URL, the footer's credit, the "goto filter" link | untouched (anchors are not `window.open`) | the issue link and the footer open (`probe-f.out`) |
| a later `window.open("https://trace.playwright.dev/")`; `window.open("about:blank")` | REFUSED → null | G1 |
| downloads | untouched | a download starts (`probe-f.out`) |

THE COST, then: the hosted trace viewer's opener is unavailable; nothing
else. A changed opener that obtained a window by another road — a fresh
`iframe`'s `contentWindow.open`, the app shell's `window.parent.open` from
inside the compare page's iframe, a same-origin window the guard allows and
the opener then navigates, an anchor or a form with a blank target (no
handle) — is not prevented; P10 catches it by behaviour where P10 reads,
the standalone mount, and the compare page's iframe is read by its two
cells and the landing click-through (all measured on this base by the
review: `probe-c3.out`, `probe-c.out`). None of the shipped bundle's four
opens takes another road today (measured: each reads `window.open` or
`globalThis.open` at the call — no alias, no capture at load, no
`contentWindow.open`, no `parent.open`).

## 4. THE REJECTED OPTION — the CSP `sandbox` directive

Measured by the review on this base (`probe-b*.out`, `probe-cd.out`,
`probe-h.out`, `probe-e.out`): appended to the mount's header, `; sandbox
allow-scripts allow-same-origin allow-forms allow-downloads allow-modals
allow-top-navigation-by-user-activation` refuses the trace opener exactly as
the guard does — `window.open` null, the viewer's own dialog, zero
requests, the result opens, a download starts. It also refuses, by the
directive's nature, EVERY other popup in the document:

| surface in the shipped 3.16.0 bundle | under the directive | the reader sees |
|---|---|---|
| the trace opener | refused | the viewer's own dialog, "Allow popups and retry" |
| the result's links — `test-result-meta-link`, `<a target="_blank" rel="noopener noreferrer">`: the issue, TMS and plain links | refused | a click does nothing: no tab, no dialog, one console line |
| a linkified URL in a message, a description, a text (the same anchor component) | refused | nothing happens |
| the image attachment modal's "Open in new tab" — `globalThis.open(blob:…, "_blank")` | refused | nothing happens |
| the footer's credit link | refused | nothing happens |
| the History tab's retry link, the Environments tab's new-tab button, the history-trend bar, the CI/PR badge, the owner, "goto filter" and metadata links | would be refused; not rendered on synthesized data today | unchanged |
| the router's result navigation (`history.pushState`), the Retries tab's "open" | untouched — with AND without the top-navigation flag | works |
| `<a download>` and the download button | allowed only with `allow-downloads` | the download starts; without the flag none starts |
| the search box, native modals | no `<form>`, no `alert`/`confirm`/`prompt`/`print` in the bundle | `allow-forms`, `allow-modals` are inert |
| the text/markdown preview's `srcdoc` iframe (`sandbox="allow-same-origin"` by attribute) | inherits the flags; its own attribute already restricts more | unchanged |

The MINIMAL directive — `; sandbox allow-scripts allow-same-origin
allow-downloads` — runs every probed surface (`probe-h.out`: boot, the
tree, a result, the attachments tab, the download, the refused trace
action); `allow-same-origin` dropped kills the viewer (the stylesheet
fails CORS from origin `null`, `localStorage` throws). The top-navigation
flag is unneeded (the viewer routes by `history.pushState`, which no
sandbox flag governs; measured with and without it, on the standalone
mount and in the compare page's iframe) and grants the viewer-in-iframe a
power 3.16.0 never uses — navigating the app's tab on a click, which the
compare page's own law forbids. A header cannot reach the export, and
`<meta>` cannot carry `sandbox` (Chromium: "The Content Security Policy
directive 'sandbox' is ignored when delivered via a <meta> element";
measured: `window.open` still returns a window). With `allow-scripts` and
`allow-same-origin` the document keeps its origin, so the sandbox is a
behaviour guard on the viewer's own code paths, not a security boundary
(Chromium warns as much on every load).

NOT TAKEN because it cannot refuse one popup and allow another — the
result's issue link, the one link a test report exists to carry, goes with
the trace opener — and because it cannot follow the export. The guard does
both at one enforcement point, at the cost of being a script: the owner is
shown both, and the master's default is the guard.

## 5. The pin and its witness (P10)

The journey cell `trace-opener-never-leaves` (the fetch guard's controls
are the precedent):

- THE COUNTER is context-wide and counts at initiation: `context.on
  ('request')`, every request whose origin is not the mount's, whatever its
  fate. A popup is a new page: a page-scoped listener reads 0 of its 15
  (measured, W2).
- THE STANDING WITNESS runs first, every run: a control document with no
  guard opens a popup to a loopback port that refuses (nothing leaves the
  box); the counter must count it, and is reset before the cell reads the
  mount.
- THE CELL: the seeded result's attachment typed
  `application/vnd.allure.playwright-trace` is opened in the Awesome mount;
  the trace action is located by its tooltip text ("Open Playwright
  Trace", read on hover — the button carries no test id and no accessible
  name), never by its position in the row; clicked; no
  `popup` event, the context's page count unchanged, the counter still zero
  AFTER the opener's own delays (750 + 1750 ms), and the viewer's blocked
  dialog visible (`[data-testid=pw-trace-popup-blocked]`). THE EXPLICIT-HOST
  CASE: an open naming `trace.playwright.dev`, evaluated in the mount's own
  document, returns null with no popup (M6). THE POSITIVE LEG (M3): a
  same-origin open (`window.open("#…", "_blank")`), evaluated in the
  mount's own document, returns a window and a popup opens — the links
  cell cannot see M3, for its issue link is an anchor, which the guard
  never touches. THE DOWNLOAD (P11): the
  attachment row's download starts.
- THE TIP'S RED, once, in the handoff: the same click on the base counted
  the host's requests (fifteen, G3).
- THE ORDER (M5): the guard must precede the bundle in the document — P1
  pins that, structurally, in the served shell and in the export. P10 does
  NOT see a late guard on 3.16.0: measured (G2), a guard installed after
  the bundle still refuses the trace action, because every one of the
  bundle's four open sites reads `window.open` at the call. The order is law
  for a build that captures the reference at load (none today), so it is
  the document's to pin, not the behaviour's.

## 6. The links cell and its witness (P2)

`awesome-links-still-open`: a seeded result carries links (an issue link
whose URL is a loopback port that refuses — nothing leaves the box); the
result is opened in the Awesome mount and its issue link clicked; a popup
OPENS to it, and the context-wide counter counts its request (≥ 1) — the
positive leg of P10's counter, so a blind counter (M4) reds it too; M3 is
P10's positive leg's, for an anchor is not `window.open`. The two compare-page
cells keep the mount's iframe alive. The click-through of every surface,
both themes, under the guard, is recorded once in the handoff — landing
evidence, not a pin; the refusals are design §3's list and no other.

## 7. Risks and their bounds

- A SCRIPT, NOT A POLICY: an opener that takes another road is not
  prevented — on the standalone mount P10 catches it by behaviour; inside
  the compare page's iframe the app shell's own window is outside the guard
  (design §3). Bounded: the shipped bundle's four opens are known (design
  §3), and the re-vendor re-reads them.
- THE HOST BY NAME: a later hosted viewer on another host would pass — P10
  reads the shipped opener's behaviour, and a re-vendor's P10 reds on a
  changed opener before anything ships.
- THE TIP'S COUNT (fourteen or fifteen) is the host's asset count, not a
  law: the pin counts ZERO and proves the counter live first.
- THE EXPORT: no attachment is ingested there today, so its trace action
  never renders; the guard is in its shell regardless, and P1 reads it.

## 8. The zone

`internal/reports/shell.go` (the guard in `ShellHTML`'s boot slot, its
comment); `internal/server/it_reports_test.go` and
`internal/offline/export_test.go` (P1: the served shell, the export's
`index.html`, the header byte-identical); `docker/nginx-proxy.conf` (the
one sentence) and a Go test reading it (P3); `web/tests/journey/` (the two
cells, the control document, the seed's new result and its links in
`seed-journey.sh`); `docs-site/docs/guides/testruns.md` (one line). OUT OF
THE ZONE: `internal/server/routes_reports.go` (the header is untouched),
`uiBaseCSP`/`uiCSPWith` and `routes_ui.go`, `docker/nginx-default.conf`
and `api-edge.conf`, the vendored bytes, `internal/reports/synthesize.go`.
