# Proposal: fix-awesome-trace-popup

## Why

THE FINDING (measured on `main` at `8f77fbee`, on the vendored
`@allurereport/web-awesome` 3.16.0 it ships): the Awesome report carries a
Playwright trace action on any attachment typed
`application/vnd.allure.playwright-trace`. On a click the viewer calls
`window.open("", "_blank")`, writes a loader page into the popup, navigates
that popup to `https://trace.playwright.dev/` and, 1750 ms later, hands it
the attachment's blob by `postMessage` — one `window.open` and one
`postMessage` in the bundle, both to that host. The shipped bytes name three
other hosts: `www.w3.org` (102 namespace URIs, never fetched), `localhost`
(twice: the no-`<base>` fallback) and `allurereport.org` (once: the footer's
credit link, `target="_blank"`). None is fetched but the last two on a
reader's click.

THE EXPOSURE: today's policy on the mount does not reach the opener.
`serveShell`'s Content-Security-Policy (`default-src 'self'; img-src 'self'
data: blob:; font-src 'self'; style-src 'self' 'unsafe-inline'; script-src
'self' 'nonce-…'; connect-src 'self'`) governs fetches, frames and scripts;
a popup navigation and a `postMessage` are neither's. MEASURED
(`pin-probe.out`, `fixpass/guard-probe.out` G3 — the base's own build, a
seeded testrun carrying one such attachment, driven headless): the click
opened ONE popup and FIFTEEN requests left the browser for
`trace.playwright.dev` — its document, the JS and CSS bundles, a font, the
logo (the oracle lane's run of the same probe counted fourteen; the number
is the host's asset count, not a law). WHAT LEAVES TODAY is that
popup's PAGE LOAD of the host, and NOT the attachment's bytes: the shell
carries `Cross-Origin-Opener-Policy: same-origin` (`securityHeaders`, on
every response), which severs the opener's handle the moment the popup
navigates to the host — by the 1750 ms step `t.closed` reads true and
`t.postMessage(…)` short-circuits. MEASURED with the host stubbed (the
review's `probe-a.out`, on this base): the page loaded and the stub
received nothing; with that ONE header stripped from the shell's response
the same click delivered the trace's bytes. That header was set for another
reason (`middleware_headers.go`: an ingested link's window keeps no handle
to the app's tab), is no choice of this product's, and cannot follow the
export. What is proven is enough: a click in a self-hosted results platform
loads a third-party page in the reader's browser and starts the handoff,
and nothing in the policy says no. THE GUARD's CHANGE: no popup opens at
all — no page load, and no hand-off left to stop — on every document that
carries the shell. `VENDORED.md`'s
first recorded deviation exists because "a self-hosted viewer must not
phone home".

The owner's standing word, carried verbatim: "Fix the open issues first .."
Its reading here: the exposure is true of what `main` ships TODAY, so it
closes now, in its own change, on `main` as it is — not behind the vendored
report's move to 3.34.1 (`update-vendored-allure-report`, which references
this change instead of ordering it).

## What changes

- THE CURE: the shell's own `window.open` guard, in `ShellHTML`'s nonce'd
  boot slot — the base-href pinner's slot, written by the shell itself, so
  it runs before the viewer's code. It returns null for the trace opener's
  empty-destination popup (`window.open("", "_blank")`, `about:blank`
  included) and for any open naming `trace.playwright.dev` (by host, now
  and later); every other open is the browser's own. One enforcement point;
  no CSP directive is added.
- WHAT THE READER SEES: the trace action is refused and the viewer shows
  its OWN dialog — a modal with one button, "Browser blocked opening
  Playwright Trace Viewer. Allow popups and retry." (measured: the review's
  `probe-e.out`). Its advice cannot succeed: the guard, not a popup blocker,
  returned null, and Retry shows the same modal again; a reader who allows
  popups for the instance has weakened the browser for nothing. The modal
  is the vendored viewer's own text; this change ships no pixel of its own
  (an empty diff under `web/src` — A18), the docs line carries the way out
  (task 5.1), and a notice of our own in its place is a queued change
  (`add-trace-blocked-notice`). Every result link (the issue, TMS and plain
  links), every linkified URL, the image tab and a download keep working
  (measured: `fixpass/guard-probe.out` G1 on this base; the review's
  `probe-f.out` and `probe-e.out` on the links, the footer, the image tab
  and the download).
- THE COST: the hosted trace viewer's opener is unavailable in the Awesome
  report; nothing else (design §3 lists the shipped bundle's four
  programmatic opens and eight anchors, and what the guard does to each).
- THE EXPORT: the guard rides into the offline export with the shell —
  `ShellHTML` is the one renderer of both (design §1).
- THE DOCS: one line in `docs-site/docs/guides/testruns.md`.
- THE PINS: the journey cell `trace-opener-never-leaves` (P10) with a
  witness that keeps it honest, and the cell `awesome-links-still-open`
  (P2) that proves the guard refuses only what it must.

## What does NOT change

- The offline export (`testorama report --export`) is INSIDE this law: a
  static folder carries no response header — which is why a header could
  never have been the cure — but it carries the shell, and `ShellHTML`
  writes the guard into the export's `index.html` as it does into the
  served one (`internal/offline/export.go` calls the same `ShellHTML`,
  without a nonce; the guard needs none there). Today's export ingests no
  attachment, so no trace action renders there; the law holds there anyway,
  and P1 pins the guard's script in the export's `index.html`.
- The mount's Content-Security-Policy: `serveShell`'s header stays
  byte-identical — no `sandbox` directive, no widening.
- The app shell's policy (`uiBaseCSP`, routes_ui.go) and the nginx confs:
  they govern the SPA's document, and none of them emits a policy or a
  script on the mount (design §1). The confs and `uiBaseCSP` stay in step
  with each other exactly as `main` keeps them.
- The vendored bytes (no fork), the mount's routes and auth order, the
  compare page's iframe (the SPA's one iframe of the mount), the per-result
  mount (the same shell).
- The trace action itself: it stays in the viewer's UI and is refused at
  the call.

## THE RULING THIS SPEC ASKS THE OWNER TO CONFIRM (the master's default taken)

DEFAULT: the guard. The hosted trace viewer is unavailable in Testorama's
report view — a deliberate difference with its reason: a self-hosted
results platform, where test attachments may carry secrets. Its trade,
stated: a script guard, not a browser policy — an opener that obtained a
window by another road is not prevented, and is caught by the pin where the
pin reads (P10: the standalone mount, by behaviour; the roads and the bound
are design §3's); none of the shipped bundle's four programmatic opens
takes another road today.

OPTION B (the owner's): a configuration that disables the guard for a
deployment — the hosted viewer allowed by the operator's choice. What it
re-enables: the trace opener's popup and the host's PAGE LOAD — the
reader's browser fetches `trace.playwright.dev` on a click. What it does
NOT re-enable by itself: the attachment's bytes — the shell's
`Cross-Origin-Opener-Policy: same-origin` severs the hand-off; the bytes
would reach the host only if that header were relaxed too, which this
spec does not propose. Off by default; the docs state both.

THE REJECTED OPTION: the CSP `sandbox` directive (design §4) — it refuses
the result's issue links with the trace opener, and it cannot follow the
export.

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | the shell document carries the guard script, nonce'd, BEFORE the bundle's `<script src>` — on the served mount AND in the export's `index.html`; `serveShell`'s Content-Security-Policy is byte-identical to the base's | Go (the served shell; the export's file) | the guard is missing, after the bundle, unnonce'd, or the header moved |
| P2 | the viewer under the guard is the viewer: the cell `awesome-links-still-open` opens a result's issue link in the Awesome mount and a popup OPENS to it; the two compare-page cells (the overflow cell of `audit-cells.e2e.ts`, the nav-column cell of `ds-report-zen.e2e.ts`) keep the iframe alive; the click-through of every surface, both themes, is recorded once in the handoff — landing evidence, not a pin | the journey battery; the handoff | the issue link's popup does not open; a boot that stays on the loader; a refused surface outside design §3's list |
| P3 | the nginx proxy conf's mount block stays policy-free AND carries no second guard: no `add_header Content-Security-Policy`, no injected script (the Go header and the shell's guard are the mount's one policy and one guard) | Go, reading `docker/nginx-proxy.conf` | a policy or an injected script appears on that location |
| P10 | `trace-opener-never-leaves`: the trace action clicked, no popup opens, no request leaves the instance's origin (counted over the browser context as they are initiated, whatever their fate), the viewer's own blocked dialog shows; AND the explicit-host case: an open naming `trace.playwright.dev` from the mount returns null with no popup; AND the positive leg: a same-origin open from the mount's own document (`window.open("#…", "_blank")`) returns a window and a popup opens; AND the counter is proven live first | the journey battery | a popup, a request off the origin, the dialog absent, the host open allowed, a same-origin open refused, a blind counter |
| P11 | an attachment's download starts from the Awesome mount's attachment row | the cell `trace-opener-never-leaves` | no `download` event |

P10's WITNESS, the non-vacuous leg (the fetch guard's controls are the
precedent): the same context-wide counter must first see a request leave —
(a) ON THE TIP BEFORE THE CHANGE, once, recorded in the handoff: the same
click counted the host's requests (fifteen on this base); (b) ON EVERY RUN,
the standing control: a control document with no guard (`page.setContent`,
a link to `http://127.0.0.1:1/` with `target="_blank"` — a loopback port
that refuses, so nothing leaves the box) opens a popup, and the counter
must count it. A page-scoped listener is the blind counter this guards
against: a popup is a new page (measured: 0 against 15). P2's witness is
the positive leg of the same counter: the issue link's popup (to a loopback
URL the seed gives it) is counted.

| # | the mutant | reds | how it reads |
|---|---|---|---|
| M1 | the guard removed | P1, P10 | a popup opens and the counter counts the host's requests |
| M2 | the guard allowing empty-destination opens | P10 | the opener's `window.open("", "_blank")` returns a window; a popup opens |
| M3 | the guard refusing EVERY open | P10's positive leg | `window.open("#…", "_blank")` from the mount returns null and no popup opens — the links cell cannot see it: its issue link is an anchor, which the guard never touches |
| M4 | the counter moved to page scope | P10's and P2's witnesses | the controls' popups go uncounted — the cells red on the witness before they read the mount |
| M5 | the guard placed after the viewer's bundle | P1 | the document's order: the guard's `<script>` follows the bundle's `<script src>` — P10 would NOT see it on 3.16.0 (measured: every open site reads `window.open` at the call; design §5), so the order is P1's, structural, in the served shell and the export |
| M6 | the host check dropped from the guard | P10's explicit-host case | `window.open("https://trace.playwright.dev/")` returns a window; a popup opens |

A mutant that survives its pin is a finding against the pin (A9).

## Queued (returned to the master, not absorbed)

- `update-vendored-allure-report` references this change for the trace
  opener (its design §8 stays until its round 2 names the sentence).
- No journey cell drove the vendored Awesome viewer before this change
  (the review's q1): this change adds two; a battery of its own remains a
  coverage change (`add-awesome-viewer-cells`).
- The image attachment modal frames a `blob:` URL that today's policy
  refuses (the review's q2; the same class as the video `media-src` gap).
- The offline export ingests no attachment (the review's q3).
- The viewer's blocked modal advises "Allow popups and retry", which
  cannot succeed under the guard: a notice of our own when the guard
  refuses (non-modal; the attachment stays inside the instance; open it
  locally) in its place — a pixel-moving change with its own design pass
  and UI review (`add-trace-blocked-notice`).

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/trace-popup-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate fix-awesome-trace-popup --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md` and the lane's `HANDOFF-spec.txt`; re-run at the fix pass
(`fixpass/gate-*.log`).
