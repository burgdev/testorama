# Tasks: fix-awesome-trace-popup

THE LAWS: a private self-contained clone on a lane branch from `main` (this
spec was written at `8f77fbee`); the worktree READ-ONLY; logs under
`~/.tmp-ci/<lane>-logs/`; `TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules`
(a real directory, never a symlink); every test through the devtool (`dev
test <Focus> <pkg>` focused, `dev build`, `dev check`, `dev web …`), `dev
lint` ONCE at the end; private ports, never 8670 or 8694; every server
started in the background with its pid recorded and stopped at the end. A4:
the specs state what a test pins and which mutants red; the mechanics are
the implementer's. The owner's standing word is in the proposal, verbatim,
with its reading. THE ORDER: this change lands on `main` as it is, BEFORE
`update-vendored-allure-report`; that change references it.

## 1. The header (the one enforcement point)

- [ ] 1.1 `internal/server/routes_reports.go` (`serveShell`): the
  Content-Security-Policy gains, after the existing header,
  `; sandbox allow-scripts allow-same-origin allow-forms allow-downloads
  allow-modals allow-top-navigation-by-user-activation` — never
  `allow-popups`; every prior directive byte-identical (the `cspExtra` of
  the user-content plane included). The comment above the header states the
  law (the embedded report SHALL NOT open a popup: the Playwright trace
  opener's handoff of an attachment to a third-party page never starts) and
  the two measured facts behind the flags (the result's fragment navigation
  needs the user-activation flag; the footer's credit link is the one
  refusal).
- [ ] 1.2 P1: `internal/server/it_reports_test.go` reads the Awesome shell's
  CSP on the report mount AND the per-result mount and asserts the exact
  directive, the absence of `allow-popups`, and every prior directive as
  before (the nonce contract unchanged).
- [ ] 1.3 The app shell's policy is NOT touched: `uiBaseCSP`/`uiCSPWith`
  (`internal/server/routes_ui.go`) and both nginx confs' policies stay as
  they are — the SPA's own new-tab links keep working (a cell of the
  battery that opens one stays green).

## 2. The two in step (the nginx confs)

- [ ] 2.1 `docker/nginx-proxy.conf`: one sentence in the server-owned-planes
  block (`location ~ ^/(api|testruns|files)/`) — the report mounts carry
  the Go server's own Content-Security-Policy (`routes_reports.go`,
  `serveShell`); never add one here.
- [ ] 2.2 P3: a Go test reads `docker/nginx-proxy.conf` and asserts that
  location adds no `Content-Security-Policy` (the Go header is the mount's
  single policy). `docker/nginx-default.conf` and
  `examples/config/ui-split/api-edge.conf` are read by the same test and
  asserted to emit a policy on the SPA's locations only.

## 3. The pin and its witness (P10)

- [ ] 3.1 THE SEED: `web/tests/journey/seed-journey.sh` gains a testrun whose
  result carries an attachment typed
  `application/vnd.allure.playwright-trace` (a small zip; the attachment's
  type is what renders the trace action).
- [ ] 3.2 THE COUNTER: context-wide (`context.on('request')`), counting at
  initiation every request whose origin is not the mount's, whatever its
  fate — in the journey helpers or the cell's own file.
- [ ] 3.3 THE STANDING WITNESS (every run, first): a control document with
  no sandbox (`page.setContent`), a link to `http://127.0.0.1:1/` with
  `target="_blank"`, clicked: a popup opens and the counter must count it;
  the counter is then reset. A counter that read zero there reds the cell
  before it reads the mount.
- [ ] 3.4 THE CELL `trace-opener-never-leaves`
  (`web/tests/journey/traceOpener.e2e.ts` or the battery's own file for it):
  the seeded result opened in the Awesome mount, the trace action clicked;
  `window.open` returned null (no `popup` event, the context's page count
  unchanged), the counter reads zero, the viewer's own blocked dialog shows
  (`[data-testid=pw-trace-popup-blocked]`).
- [ ] 3.5 THE TIP'S RED, once, in the handoff: the same cell on the base
  `8f77fbee` (before 1.1) reads a popup and the host's requests — the
  counter's proof that a request CAN leave (this spec's own run:
  fifteen, `pin-probe.out`, T1).

## 4. The viewer under the sandbox (P2)

- [ ] 4.1 The whole journey battery and the Awesome click-through under the
  sandboxed mount BEFORE the handoff: every surface of the shipped 3.16.0
  viewer (the tree, the tabs, search, graphs, timeline, categories, quality
  gates, globals, attachments of every kind, the per-result mount, the
  wrapped viewer in the report dialog and the compare page); the footer's
  credit link is the one recorded refusal; any other refused surface is a
  finding against the flags, returned to the master.

## 5. The docs and the changelog line

- [ ] 5.1 `docs-site/docs/guides/testruns.md` gains one line: the hosted
  Playwright trace viewer is unavailable in Testorama (the Awesome report
  never opens a popup, so a trace attachment never leaves the instance);
  open a trace locally with `npx playwright show-trace trace.zip`.
- [ ] 5.2 The landing's title is the changelog line (no tag, imperative,
  pasteable verbatim): **Keep the Awesome report from opening popups**.

## 6. The mutants (each reds its named pin)

- [ ] 6.1 M1 the directive removed → P1, P10; M2 `allow-popups` added → P1,
  P10; M3 the user-activation flag dropped → P2 (the result does not open);
  M4 the counter moved to page scope → P10's witness; M5 a policy added on
  the proxy conf's mount location → P3. The red lines recorded in the
  handoff (A9: the reviewer re-runs them).

## 7. The gates (this spec's own, evidence under the spec lane's logs)

- [x] 7.1 `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL lost words: 0` (`gate-deltas-build.log`, `gate-deltas-check.log`).
- [x] 7.2 `openspec validate fix-awesome-trace-popup --strict`
  (`gate-validate.log`).
- [x] 7.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`).
- [x] 7.4 `./devtool typos` (`gate-typos.log`).
