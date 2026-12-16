# Design: fix-awesome-trace-popup

## 1. Where the mount's policy is built — two readings, one enforcement point

- THE GO SERVER builds the Awesome shell's Content-Security-Policy in ONE
  place: `serveShell` (`internal/server/routes_reports.go`), as one inline
  header — `default-src 'self'; img-src 'self' data: blob:` + `cspExtra` +
  `; font-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'
  'nonce-` + nonce + `'; connect-src 'self'` + `cspExtra` (`cspExtra` is
  the user-content plane's origin, empty when that plane is off). Every
  Awesome document IS this response: the standalone mount
  (`/testruns/{id}/report/awesome/`), the per-result mount
  (`/testruns/{id}/results/{result}/report/`), and the iframe document
  inside the SPA's `ReportViewer.vue` and the compare page. A
  cross-document iframe keeps its own policy: the SPA's never reaches the
  viewer's popups, and the viewer's never reaches the SPA's links.
- THE NGINX CONFS emit no policy on the mount. `docker/nginx-proxy.conf`
  (the proxy-mode image) sets a Content-Security-Policy on `= /index.html`
  and on `/` — the SPA's documents — and NONE on `location ~
  ^/(api|testruns|files)/`, which proxies the mount to the Go server: the
  Go header reaches the browser as the mount's single policy (nginx's
  `add_header` adds; it does not replace, and there is none to add there).
  `docker/nginx-default.conf` (the static/split image) sets the SPA's
  policy on the same two locations — its own comment: "Mirrors the
  embedded server's shell CSP (routes_ui.go) except the API origin is
  unknown at image build time" — and the mount lives on the API origin's
  Go server there. `examples/config/ui-split/api-edge.conf` is a plain
  proxy and adds no header.
- THE SPA'S POLICY is `uiBaseCSP` / `uiCSPWith`
  (`internal/server/routes_ui.go`), pinned byte-equal to its own base
  rendering (`it_security_usercontent_test.go`); the confs mirror it by
  hand. THE TWO IN STEP, as `main` keeps them, are the confs and
  `uiBaseCSP` — the SPA's policy — and this change touches NEITHER: the
  SPA's own `target="_blank"` links must keep opening. What it adds to "in
  step": one sentence in `nginx-proxy.conf`'s server-owned-planes block
  naming the mount's policy owner, and a Go pin that reads that block and
  asserts it adds no policy (P3) — so the Go header stays the mount's one
  policy and a later conf edit can neither duplicate nor mask it.

## 2. The directive's exact value

`serveShell` appends, after the existing header, `; sandbox allow-scripts
allow-same-origin allow-forms allow-downloads allow-modals
allow-top-navigation-by-user-activation`.

| flag | why |
|---|---|
| `allow-scripts` | the viewer is scripts — the nonce'd boot and the bundle |
| `allow-same-origin` | the viewer's same-origin fetches and its stored state |
| `allow-forms` | the viewer's inputs (search, filters) |
| `allow-downloads` | an attachment's download starts (measured) |
| `allow-modals` | `alert`/`confirm`, should a surface call one |
| `allow-top-navigation-by-user-activation` | the viewer's in-app fragment navigation: a result opens on a click (measured); without any top-navigation flag it is refused and the result does not open |
| — not `allow-popups` | the point: `window.open` returns null, the viewer shows its own popup-blocked dialog, zero requests leave (measured) |
| — not `allow-top-navigation` | wider than the viewer needs (script-initiated top-level navigation) |
| — not the rest | `allow-popups-to-escape-sandbox`, `allow-pointer-lock`, `allow-orientation-lock`: unused by the viewer |

Every existing directive is kept byte for byte, the `cspExtra` included.
The `font-src 'self' data:` widening is NOT this change's (it belongs to
the 3.34.1 move, whose fonts are data URIs); the 3.16.0 build ships font
files.

## 3. The pin and its witness

P10, the journey cell `trace-opener-never-leaves` (the fetch guard's
controls are the precedent):

- THE COUNTER is context-wide and counts at initiation: `context.on
  ('request')`, every request whose origin is not the mount's, whatever its
  fate (a refused DNS or connection still counts). A popup is a new page:
  a page-scoped listener does not see its requests (measured,
  `pin-probe.out`, W2).
- THE STANDING WITNESS runs first, every run: a control document with no
  sandbox (`page.setContent`), a link to `http://127.0.0.1:1/` with
  `target="_blank"` (a loopback port that refuses: nothing leaves the
  box); its click opens a popup and the counter must count it. Then the
  counter is reset.
- THE CELL: the seeded testrun's result carrying an attachment typed
  `application/vnd.allure.playwright-trace` is opened in the Awesome
  mount; the trace action is clicked; `window.open` returned null (no
  `popup` event, the context's page count unchanged), the counter reads
  zero, and the viewer's own blocked dialog shows
  (`[data-testid=pw-trace-popup-blocked]`).
- THE TIP'S RED, once, in the handoff: the same click on the base counted
  the host's requests (fifteen, `pin-probe.out`, T1).

The mutants M1–M5 are the proposal's table; M4 (a page-scoped counter) is
the witness's own: the control's popup goes uncounted and the cell reds
before it reads the mount.

## 4. Risks and their bounds

- THE SANDBOX'S REACH is every popup in the viewer: measured on this base,
  the trace opener and the footer's credit link are the two; any other
  refused surface is a finding of the battery (P2), which runs under the
  sandboxed mount before the handoff.
- THE TIP'S COUNT (fourteen or fifteen) is the host's asset count, not a
  law: the pin counts ZERO after the change and proves the counter live
  first; it never pins the host's number.
- A FUTURE VENDORED BUILD that needs a popup: the spec cell reds on the
  battery (P2), and the law is the requirement's — a re-vendor re-reads it.

## 5. The zone

`internal/server/routes_reports.go` (`serveShell`'s header, its comment);
`internal/server/it_reports_test.go` (P1, the per-result response too);
`docker/nginx-proxy.conf` (the one sentence in the server-owned-planes
block) and a Go test reading it (P3); `web/tests/journey/` (the cell
`trace-opener-never-leaves`, the control document, the seed's new result
in `seed-journey.sh`); `docs-site/docs/guides/testruns.md` (one line); the
journey helpers only if the counter takes its place there. OUT OF THE
ZONE: `uiBaseCSP`/`uiCSPWith` and `routes_ui.go`; `docker/nginx-default.conf`
and `api-edge.conf`; the vendored bytes; `internal/reports/*`.
