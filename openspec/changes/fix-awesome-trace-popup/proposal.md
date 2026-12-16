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
(`pin-probe.out`, the base's own build, a seeded testrun carrying one such
attachment, driven headless): the click opened ONE popup and FIFTEEN
requests left the browser for `trace.playwright.dev` — its document, the JS
and CSS bundles, a font, the logo (the oracle lane's run of the same probe
counted fourteen; the number is the host's asset count, not a law). The
blob step did not complete under the headless probe: by the viewer's 1750
ms step its popup handle read `closed`, so `t.closed || t.postMessage(…)`
short-circuited. The handoff is the viewer's design, read in its code;
whether a person's browser completes it was not measured, and this spec
claims neither way. What is proven is enough: a click in a self-hosted
results platform opens a third-party page, and nothing in the policy says
no. `VENDORED.md`'s first recorded deviation exists because "a self-hosted
viewer must not phone home".

The owner's standing word, carried verbatim: "Fix the open issues first .."
Its reading here: the exposure is true of what `main` ships TODAY, so it
closes now, in its own change, on `main` as it is — not behind the vendored
report's move to 3.34.1 (`update-vendored-allure-report`, which references
this change instead of ordering it).

## What changes

- THE POLICY: the Awesome mount pages' Content-Security-Policy — the one
  header `serveShell` builds — gains the `sandbox` directive without
  `allow-popups`, with `allow-top-navigation-by-user-activation`:
  `sandbox allow-scripts allow-same-origin allow-forms allow-downloads
  allow-modals allow-top-navigation-by-user-activation`. Every existing
  directive stays as it is, byte for byte.
- WHAT THE READER SEES: the trace action is refused at `window.open` and
  the viewer shows its OWN popup-blocked dialog (its built-in degraded
  path — a hint and a Retry). The result opens, a download starts, and the
  page is otherwise the page (measured on this base with the directive
  applied by response rewriting: `window.open` → null, zero popups, zero
  requests off the origin).
- THE ONE COST: the viewer's footer credit link ("Powered by Allure Report",
  `target="_blank"`) no longer opens a tab — the same refusal, by
  construction: a `sandbox` cannot allow some popups and refuse others.
- THE DOCS: one line in `docs-site/docs/guides/testruns.md`.
- THE PIN: the journey cell `trace-opener-never-leaves`, with a witness
  that keeps it honest for as long as it runs.

## What does NOT change

- THE APP SHELL'S POLICY and the nginx confs: they govern the SPA's
  document, whose own new-tab links must keep working; none of them emits a
  policy on the mount (design §1). The confs and `uiBaseCSP` stay in step
  with each other exactly as `main` keeps them.
- The mount's other directives — `font-src`, the nonce, `script-src`,
  `connect-src` (the `data:` font widening belongs to the 3.34.1 move).
- The vendored bytes (no fork), the mount's routes and auth order, the
  wrapped viewer's iframe, the per-result mount (the same header).
- The trace action itself: it stays in the viewer's UI and is refused at
  the call.

## THE RULING THIS SPEC ASKS THE OWNER TO CONFIRM (the master's default taken)

DEFAULT: the `sandbox` directive as above. The hosted trace viewer is
unavailable in Testorama — a deliberate difference with its reason: a
self-hosted results platform, where test attachments may carry secrets.

OPTION B (the owner's): an opt-in allowance of the host for a deployment,
off by default — a flag that adds `allow-popups` to the mount's sandbox for
that deployment; the docs state what it reopens. Until the owner chooses
it, the default ships.

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | the Awesome shell's CSP carries `sandbox allow-scripts allow-same-origin allow-forms allow-downloads allow-modals allow-top-navigation-by-user-activation` and no `allow-popups`; every prior directive unchanged; the per-result mount's shell carries the same | Go (`it_reports_test.go`, the report and per-result responses) | the directive is missing, altered, or `allow-popups` present |
| P2 | the viewer under the sandbox is the viewer: the journey battery and the Awesome click-through (every surface of the shipped 3.16.0 viewer — the tree, the tabs, search, graphs, timeline, categories, quality gates, globals, attachments of every kind, the per-result mount, the wrapped viewer in the report dialog and the compare page) run green; the footer's credit link is the one recorded refusal | the journey battery, `dev web journey` | any other refused surface |
| P3 | the nginx proxy conf's server-owned-planes location adds no Content-Security-Policy: the Go header is the mount's single policy | Go, reading `docker/nginx-proxy.conf` | a policy appears on that location |
| P10 | `trace-opener-never-leaves`: the trace action clicked, `window.open` returns null, no popup, zero requests leave the origin (counted over the browser CONTEXT as they are initiated, whatever their fate), the viewer's own blocked dialog shows — AND the counter is proven live first | the journey battery | a popup, a request off the origin, a blind counter |

P10's WITNESS, the non-vacuous leg (the fetch guard's controls are the
precedent): the same context-wide counter must first see a request leave —
(a) ON THE TIP BEFORE THE CHANGE, once, recorded in the handoff: the same
click counted the host's requests (fifteen on this base, `pin-probe.out`);
(b) ON EVERY RUN, the standing control: a control document with no sandbox
(`page.setContent`, a link to `http://127.0.0.1:1/` with `target="_blank"`
— a loopback port that refuses, so nothing leaves the box) opens a popup,
and the counter must count it. A counter that saw nothing there is blind,
and the cell reds on the witness before it reads the mount. A page-scoped
listener is the blind counter this guards against: a popup is a new page
(measured: the page-scoped listener misses it, the context's counts it).

| # | the mutant | reds | how it reads |
|---|---|---|---|
| M1 | the `sandbox` directive removed from `serveShell` | P1, P10 | the header lacks it; a popup opens and the counter counts the host's requests |
| M2 | `allow-popups` added to the directive | P1, P10 | the header carries it; a popup opens |
| M3 | `allow-top-navigation-by-user-activation` dropped | P2 | the result does not open under the sandbox (measured: the viewer's fragment navigation is refused) |
| M4 | the counter moved to page scope | P10's witness | the control's popup is not counted — the cell reds on the witness |
| M5 | a policy added on the proxy conf's mount location | P3 | the conf pin reds |

A mutant that survives its pin is a finding against the pin (A9).

## Queued (returned to the master, not absorbed)

- `update-vendored-allure-report` references this change for the trace
  opener (its design §8 stays until its round 2 names the sentence).
- The pre-existing gaps the oracle change's queue already carries (a video
  attachment's `blob:` source refused by `media-src`; a download's filename
  the bare blob hash; `AssetNames` listing `VENDORED.md` into the export).

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/trace-popup-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate fix-awesome-trace-popup --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md` and the lane's `HANDOFF-spec.txt`.
