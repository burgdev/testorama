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
`update-vendored-allure-report`; that change references it. The design is
`design.md` (eight sections).

## 1. The guard (the one enforcement point)

- [x] 1.1 `internal/reports/shell.go` (`ShellHTML`): one more nonce'd
  inline script in the boot slot, BEFORE the bundle's `<script src>`, that
  replaces `window.open` — an open whose destination is empty (`""`,
  absent, or an `about:` URL) or whose hostname is `trace.playwright.dev`
  (design §2's exact match) returns null; any other open calls the
  browser's own; every `<a
  target="_blank">` is untouched (design §2). The comment states the law
  (the embedded report SHALL NOT, by an action of its own, hand an
  attachment's bytes to a page outside the instance's origin: the Playwright
  trace opener's handoff never starts)
  and why the order is the document's (design §5).
- [x] 1.2 P1: a Go test reads the served shell (the report mount and the
  per-result mount) and the export's `index.html` and asserts the guard's
  script is present, nonce'd where the shell carries a nonce (the export
  carries none), and placed before the bundle's `<script src>`; the same
  test asserts `serveShell`'s Content-Security-Policy is byte-identical to
  the base's.
- [x] 1.3 Nothing else moves: `internal/server/routes_reports.go`'s header,
  `uiBaseCSP`/`uiCSPWith` (`routes_ui.go`) and both nginx confs' policies
  stay as they are — the SPA's own new-tab links keep working.

## 2. The two in step (the nginx confs)

- [x] 2.1 `docker/nginx-proxy.conf`: one sentence in the server-owned-planes
  block (`location ~ ^/(api|testruns|files)/`) — the report mounts carry
  the Go server's own Content-Security-Policy (`routes_reports.go`,
  `serveShell`) and the shell's own `window.open` guard (`shell.go`);
  neither is added here.
- [x] 2.2 P3: a Go test reads `docker/nginx-proxy.conf` and asserts that
  location adds no `Content-Security-Policy` and injects no script (no
  `sub_filter`, no inline script): the Go header and the shell's guard are
  the mount's one policy and one guard. The same test reads
  `docker/nginx-default.conf` and `examples/config/ui-split/api-edge.conf`
  and asserts they emit a policy on the SPA's locations only.

## 3. The pin and its witness (P10, P11)

- [x] 3.1 THE FIXTURE (a recorded decision — the lane's handoff): the
  cell makes `journey-trace#1` itself, idempotent by ref, in a dedicated
  project — never `seed-journey.sh`: a seeded run moves the visual suite's
  committed key views whichever project it lives in (measured: the `runs`
  list in demo, a card on `projects-overview` in a new project). The
  testrun's result carries an attachment typed
  `application/vnd.allure.playwright-trace` (a small zip; the attachment's
  type is what renders the trace action) and, for task 4.1, a result with
  links.
- [x] 3.2 THE COUNTER: context-wide, counting every request to another
  origin at its initiation, whatever its fate (a popup is a new page: a
  page-scoped counter is the blind one — M4).
- [x] 3.3 THE STANDING WITNESS (every run, first): a control document with
  no guard opens a popup to a loopback port that refuses; the counter
  must count it, and is reset before the cell reads the mount.
- [x] 3.4 THE CELL `trace-opener-never-leaves`: the seeded result opened in
  the Awesome mount; the trace action — located by its tooltip text, "Open
  Playwright Trace", read on hover, never by its position in the row —
  clicked; no
  `popup` event, the context's page count unchanged, the counter still
  zero after the opener's own delays (750 ms + 1750 ms), the viewer's
  blocked dialog (`[data-testid=pw-trace-popup-blocked]`) visible.
- [x] 3.5 THE EXPLICIT-HOST CASE, in the same cell: an open naming
  `trace.playwright.dev`, evaluated in the mount's own document, returns
  null and opens no popup (M6). THE POSITIVE LEG, in the same cell: a
  same-origin open (`window.open("#…", "_blank")`), evaluated in the
  mount's own document, returns a window and opens a popup (M3 — the
  links cell cannot see it: its issue link is an anchor).
- [x] 3.6 THE DOWNLOAD (P11), in the same cell: the attachment row's
  download starts (a `download` event).
- [x] 3.7 THE TIP'S RED, once, in the handoff: the same cell on the base
  `8f77fbee` (before 1.1) reads a popup and the host's requests — the
  counter's proof that a request CAN leave (this spec's own run:
  fifteen, `fixpass/guard-probe.out` G3).

## 4. The viewer under the guard (P2)

- [x] 4.1 THE LINKS CELL `awesome-links-still-open`: a seeded result's
  issue link (a loopback URL that refuses) clicked in the Awesome mount —
  a popup OPENS to it and the counter counts its request (the positive
  leg of P10's counter; M3, M4 red here).
- [x] 4.2 The click-through of every surface, both themes, on the
  standalone mount and in the compare page's iframe, under the guard,
  recorded in the handoff; the refusals are design §3's list and no other.

## 5. The docs and the changelog line

- [x] 5.1 `docs-site/docs/guides/testruns.md` gains one line: in
  Testorama's report view the Awesome report's trace action never opens the
  hosted trace viewer — the report's "Allow popups and retry" dialog is the
  viewer's own text, and allowing popups changes nothing — so a trace
  attachment never leaves the instance; download it and open it locally
  with `npx playwright show-trace trace.zip`.
- [x] 5.2 The landing's title is the changelog line (no tag, imperative,
  pasteable verbatim): **Keep the Awesome report's trace attachments inside
  the instance**.

## 6. The mutants (each reds its named pin; the red lines recorded in the handoff — A9)

- [x] 6.1 M1 the guard removed → P1, P10; M2 the guard allowing
  empty-destination opens → P10; M3 the guard refusing every open →
  P10's positive leg; M4 the counter moved to page scope → the witnesses of
  P10 and P2;
  M5 the guard placed after the bundle → P1 (the document's order; P10
  does not see it on 3.16.0 — design §5); M6 the host check dropped →
  P10's explicit-host case.

## 7. The gates (this spec's own, evidence under the spec lane's logs)

- [x] 7.1 `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL lost words: 0` (`gate-deltas-build.log`, `gate-deltas-check.log`).
- [x] 7.2 `openspec validate fix-awesome-trace-popup --strict`
  (`gate-validate.log`) and `--all --strict` (`gate-validate-all.log`).
- [x] 7.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`).
- [x] 7.4 `./devtool typos` (`gate-typos.log`).
- [x] 7.5 The design at 400 lines or fewer; no line-number citation in the
  change's files.
