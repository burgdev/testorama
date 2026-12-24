# Tasks: fix-embedded-report-download-window

The implementer's map (A4: the spec states the behaviour and names the
pins and the mutants; the mechanics are yours). Work in your clone on the
lane's branch; logs under the lane's logs dir; never commit (the master
lands by pathspec); `dev lint` ONCE, at the end; never a raw `go test`;
never a full suite (the whole battery is the master's committed-tree
check and quiet-window job). The zone is the design's §9: the shell and
its pins in `internal/reports`, the two count pins (`internal/server`,
`internal/offline`), `serveShell`'s one comment, the journey file,
`VENDORED.md`, the docs guide's one sentence, and this change's folder.
An item that needs another file RETURNS to the master by name.

## 1. Read before the first edit

- [x] 1.1 The proposal, the design and the two deltas of this change;
  the landed letters they cite, by name: `web-ui-reports` "Embedded
  Allure viewer" and "Missing attachments follow the registry"; `storage`
  "A registered-but-absent blob is flagged, never probed for"; `ingest`
  "Lone re-send of linked attachment bytes is a blob-plane noop";
  `journey-battery` "The fetch guard judges a failure by its kind" and "A
  journey states its own preconditions"; the two archived notices
  (`add-trace-blocked-notice`, `fix-trace-missed-journey-under-trust`).
  Evidence: the letters read in the root specs; the change read whole
  before the first edit.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): the letters located in the root specs (`01-read-letters-and-bundle-roads.log`); the change read whole before the first edit
- [x] 1.2 The code by symbol (read, never edit beyond the zone):
  `reports.ShellHTML`, `openGuardScript`, `openGuardBody`,
  `traceNoticeStyle`, `traceNoticeDialog`, `traceNoticeBody`,
  `traceNoticeScript`, `ShellOptions.Nonce`; `TestShellMirrorsReference`
  and `stripOursDeviations`; `assertOpenGuardBeforeBundle`;
  `TestShellTraceNoticeParts`, `TestShellTraceNoticeHooks`,
  `TestShellNoticeTokensSync`, `TestShellTraceNoticeWording`;
  `assertScriptsNonceTagged` and the counts in `it_reports_test.go` and
  `export_test.go`; `server.serveShell`, `handleReportViewer`'s
  attachment branch, `serveAttachment`, `serveAttachmentMissing`,
  `serveAttachmentRow`, `serveSynthesized`;
  `reports.Synthesizer.AttachmentLive`; `blobstore.Reader` (the
  not-found flag); `reports.store.attStamp`.
  Evidence: read; the vendored bundle's roads re-read by module and
  function as the design's §1 names them (the fetch shape, the download,
  the three button sites, the preview loader's `ok` read, the trace
  opener's early return).
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): the bundle's roads re-read by module and function (`01b-read-bundle-roads.log`); the Go symbols read

## 2. The shell: D8 and the refused state

- [x] 2.1 D8's script: a constant beside `openGuardBody` and
  `traceNoticeBody`, written by `ShellHTML` after `traceNoticeScript`
  and before the bundle's tags, nonce'd where the shell carries one (D3:
  six inline scripts) and bare in the export. The body wraps
  `window.fetch` (the native kept in the closure): the scope by the
  request's URL (the protocol, the document's origin, the pathname ending
  in `/data/attachments/<segment>`; the query never read); an ok answer
  returned untouched; a not-ok answer on the scoped path read for its
  envelope, told to the document by `tor:attachment-refused`
  (`unavailable`, true for the storage's envelope alone; the status, the
  file name), and rejected with a marked error; an
  `unhandledrejection` listener preventing the default for the mark
  alone. The body carries the marker `tor-attachment-fetch-guard` and
  neither `window.open` with the host, nor `tor-trace-notice`, nor a
  script's closing tag.
  Evidence: the unit pins of 2.3 green; the standing pins untouched.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): RED at the base `10-RED-base-reports-shell-pins.log`; GREEN `23-GREEN-cure-p24a-coupling-tightened.log`, `22-GREEN-cure-reports-shell-pins-v2.log`; the rendered guard probed in Node (`20-probe-guard-node.log`)
- [x] 2.2 The notice's refused state: four spans in `traceNoticeDialog`
  (`refused-title`, `refused-text`, `failed-title`, `failed-text`, the
  copy verbatim as the design's §4), the `is-refused` and
  `is-refused-failed` rules in `traceNoticeStyle` (selectors over the
  standing declarations; no new `--tor-*` token), and the entry in
  `traceNoticeBody`: the listener for `tor:attachment-refused`, opening
  through the standing machinery (the trigger memo, the focus return, the
  three closes, the exit), hiding and closing no vendored overlay, the
  `aria-describedby` naming the text alone, the primary hidden, a
  refusal while open or closing shown again never.
  Evidence: the wording pin's four strings; the cells green (§4).
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): GREEN `22-GREEN-cure-reports-shell-pins-v2.log`; the cells `72-final-fresh-whole-file.log`, `73-final-kept-whole-file.log`. DECISION RETURNED BY NAME: the refused state keeps Escape to itself (a window-capture stop) when the viewer has no dialog of its own mounted — the vendored viewer's global Escape shortcut else leaves the result (measured: `51-debug-escape-probe.log`); the handoff names it
- [x] 2.3 The records: `ShellHTML`'s shell comment says eight deviations
  (D8 after D7); `ShellOptions.Nonce`'s comment counts six;
  `serveShell`'s comment counts six (the comment alone; the header
  byte-identical); `VENDORED.md` carries D8 beside D1 to D7, D3's count
  of six and the re-vendor recipe's "eight deviations" (D8's marker and
  the event's name as the recipe's keep-list); the docs guide's sentence
  (`testruns.md`, the Open-in-Allure bullet) names the refusal.
  Evidence: the diff of each; no byte moved in the CSP header
  (`TestReportViewerOpenGuard`'s standing read).
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): the diffs of `shell.go`, `routes_reports.go`, `VENDORED.md`, `testruns.md`; the CSP header byte-identical (`22-GREEN-cure-server-offline-pins-v2.log`: TestReportViewerOpenGuard green); the docs build cold green `91-docs-build-cold.log`

## 3. The unit pins (Go; the implementer names the tests)

- [x] 3.1 P24a, the guard's script in the shell: both shapes
  (`ShellHTML` with and without a nonce); present exactly once by its
  marker; after the notice's script and before the bundle's `<script
  src>`; nonce'd where the shell carries one, none where it has none; the
  law strings (`window.fetch`, `data/attachments/`, `.ok`,
  `report-attachment-unavailable`, `tor:attachment-refused`,
  `unhandledrejection`, `preventDefault`, `location.origin`); neither
  `window.open` with the host, nor `tor-trace-notice`, nor `</script>`;
  the notice's script carries the event's name too (the coupling leg).
  Evidence: the test green; red under MF1 (the script dropped), MF7
  (placed after the bundle), MF9 (the name drifted in one script).
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): RED at the base `10-RED-base-reports-shell-pins.log`; GREEN `23-GREEN-cure-p24a-coupling-tightened.log`; red under MF1 `mutants/MF1.log`, MF7 `mutants/MF7.log`, MF9 `mutants/MF9.log` (the coupling leg reads the quoted literal: the first MF9 run showed the bare name passes vacuously)
- [x] 3.2 P24b, the mirror: `stripOursDeviations` strips the guard's
  script by its marker, REQUIRED PRESENT; D3's nonce count equals the
  inline scripts (six).
  Evidence: `TestShellMirrorsReference` green; red under MF1.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): RED at the base `10-RED-base-reports-shell-pins.log` (D8 REQUIRED PRESENT); GREEN `22-GREEN-cure-reports-shell-pins-v2.log`; red under MF1 `mutants/MF1.log`
- [x] 3.3 P24c, the wording law: the four new strings verbatim in the
  `<dialog>`'s markup, the standing four unchanged, the banned list
  finding nothing in the markup alone.
  Evidence: `TestShellTraceNoticeWording` green; red under MF3 and MF10's
  copy leg (a failed string dropped).
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): RED at the base `10-RED-base-reports-shell-pins.log` (the four strings); GREEN `22-GREEN-cure-reports-shell-pins-v2.log`; red under MF3 `mutants/MF3.log` and MF10's copy leg `mutants/MF10c.log`
- [x] 3.4 P24d, the counts: the served shell's nonce on six inline
  scripts and seven script tags (`it_reports_test.go`); the export's
  script order (the guard after the notice's, before the bundle's) and
  count (`export_test.go`); the notice's parts pin and the hooks pin
  untouched and green (the guard's body adds no test id).
  Evidence: the three files green; red under MF1 and MF7.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): RED at the base `10-RED-base-server-offline-pins.log`, `10-RED-base-offline-pins.log`; GREEN `21-GREEN-cure-server-pins.log`, `21-GREEN-cure-offline-pins.log`; red under MF1 `mutants/MF1.log`, MF7 `mutants/MF7.log`; a third count pin the zone did not name moved with them: `internal/reports/metrics_slice2_test.go` (the handoff names it)
- [x] 3.5 P23's diff read: `git diff --stat` over `internal/server`
  names `routes_reports.go`'s one comment line and the count pin alone;
  no envelope, route, flag or CSP byte moved.
  Evidence: the diff in the handoff.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): `git diff --stat -- internal/server`: `routes_reports.go` its comment alone (five lines re-wrapped to six), `it_reports_test.go` the counts and D8's leg; no envelope, route, flag or CSP byte moved

## 4. The journey: the fixture, the staging, the cells

- [x] 4.1 The fixture `journey-trace#4` (the window's; idempotent by
  ref; the file's project): ONE failed result (`trace/window`) carrying
  the padded trace-typed zip and a padded `text/plain` (`console.log`),
  each of the fixture's OWN bytes and at or above the pack ceiling (the
  size pinned against the knob as the missed fixture's is). The staging
  helper, a sibling of `stageRemovedTraceFixture` (which stays as it
  is): the make and the prune of BOTH blobs before the listing's first
  read; on a kept world the lone re-send of each flagged attachment (the
  file reports noop, the store holds it again, the API lists it not
  missed) and the prune of each stored one; the staged state read back
  for both (the store holds no file, the API lists each not missed);
  every message names the ref and the state it reads. Returns the run id;
  the cells read the hashes and the viewer URLs from the listing.
  Evidence: the helper's log lines on a fresh and on a kept world (the
  twice-run law of the missed cells).
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): the helper's staging lines on a fresh world `72-final-fresh-whole-file.log` (made: true) and on the kept one `73-final-kept-whole-file.log` (repaired, pruned again)
- [x] 4.2 The cell `attachment-download-refused` (P20, P21, P23, P25;
  the design's §7, cell 1): the witness and the counter reset; the
  staging; the mount opened BEFORE any flag, both rows read present with
  their downloads enabled, the before-flag clips (the standing
  `clipRowBeforeTheFlag`'s shape over both rows); the text row's download
  pressed with a `download` listener armed and every recorded download
  logged with its sha256 BEFORE the assertion (the base's run leaves the
  harm's record in its log); the notice's refused state read whole (the
  role, the class, the name, the description, the four copies, the
  command and the primary hidden, Close focused, the CDP tree's one
  alertdialog, axe, the arrival clips); a settle, then no download;
  `fetchFailures` equals exactly the one 404 line; Close returns the
  focus to the same download button; the API lists the text attachment
  missed and the trace not; the trace road through the notice's own
  primary (the standing copy shown first, "Download trace", no file, the
  refused notice again, Escape, the focus on the row's download button,
  the API lists the trace missed, the second 404 line); the failed copy
  by a routed 500 on the text attachment's URL (the failed title and
  text, the refused copy hidden, Close, unroute, the 500 line); the
  counter's `left` empty; the final list equals the three designed
  lines; `clean` never called.
  Evidence: the cell green on a fresh and on a kept world; red under
  MF1, MF2, MF3, MF4, MF5, MF9, MF10 (each a byte-recorded edit, run,
  logged red, restored byte for byte; the final green LAST).
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): GREEN fresh and kept (`72-`, `73-final-…`); red under MF1, MF2, MF3, MF4, MF5, MF9, MF10 (`mutants/MF*.log`), each restored byte for byte; the base's run with the harm's record `84-before-base-cell1.log`
- [x] 4.3 The cell `attachment-refused-in-modal` (P22, P25): the witness;
  the staging; the mount opened in the window; the text row's expand (the
  viewer's own modal, `attachment-modal`, visible; the overlay with no
  inline style; the preview's read refused: the notice above it, the
  refused title); Close: the modal still open with its own "Failed to
  load attachment" state, the focus on the expand button; the modal's own
  download pressed: the notice again; Close: the modal still open, the
  focus on that download button; the third refusal and Escape: the notice
  and the vendored modal both closed, the scroll lock released; three 404
  lines by name, no download; the API lists the text attachment missed;
  the counter empty; `clean` never called.
  Evidence: the cell green on both worlds; red under MF5 and MF6.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): GREEN fresh and kept; red under MF5 and MF6 (`mutants/MF5.log`, `mutants/MF6.log`)
- [x] 4.4 The cell `attachment-guard-scope` (P26, P25): the witness; the
  staging; the mount opened in the window; script-made calls through the
  page's `window.fetch`, each caught inside the page (no unhandled
  rejection of the cell's own): the removed text attachment's URL WITHOUT
  the query (the notice in its refused state, a 404 line by name; Close);
  a `data:` URL (out of scope; the mount's CSP refuses it, a rejected
  promise caught in the page; no notice, no line); the mount's
  `data/no-such-file.json` (its own 404 passes, no notice, a 404 line by
  name); `data/attachments/<hash>/more` (the same); the counter empty;
  `clean` never called.
  Evidence: the cell green on both worlds; red under MF11 (the scope
  keyed on the query: the first call passes; keyed on a substring: the
  last is refused).
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): GREEN fresh and kept; red under MF11 in both forms (`mutants/MF11a.log`, `mutants/MF11b.log`)
- [x] 4.5 The header of the journey file: the `journey-trace#4` entry
  (the window's fixture; its own bytes; the three cells) and the mutants
  list gains MF1 to MF11 with their pins; the standing entries untouched.
  Evidence: the diff.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): the file's header: the `journey-trace#4` entry and the MF1 to MF11 list (the diff)
- [x] 4.6 The before side of the pair: the base's tree (alpha.7,
  `80774641`) in a second clone or a stash of the shell change, the SAME
  cell run once, its log carrying the harm's record (the saved file's
  name and sha256 equal to the envelope's) and its clips of the row
  before the flag; the after side: the tip's run with `TRACE_NOTICE_PAIRS_DIR`
  set (1440 light, 390 light; the dark 1440 shot and the axe read by the
  house-laws cell's `noticeWorld` shape over the refused state; the modal
  under the notice from cell 2). Each side's log names its commit and
  every shot's sha256.
  Evidence: the two logs and the shots under the lane's logs dir (never
  committed); the idle pairs byte-identical.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): before `84-before-base-cell1.log` (the harm's record; the cell reds at its first assertion), after `72-final-fresh-whole-file.log` and `73-final-kept-whole-file.log`; the manifest `_work/shots/fix-embedded-report-download-window/MANIFEST.md` (untracked); the idle pair byte-identical in its two row clips, the page clip differing in the footer's generation time alone

## 5. The gates (the lane's; logs under the lane's logs dir)

- [x] 5.1 The focused Go pins through the devtool (`dev test <Focus>
  internal/reports`, `internal/server`, `internal/offline`); `dev build`;
  the journey file twice on ONE world (the fresh and the kept run), by
  the recipe's own config from `web/` (`TOR_JOURNEY_BASE=... pnpm exec
  playwright test -c tests/journey/playwright.config.ts
  tests/journey/awesome-trace-opener.e2e.ts`), ONE worker.
  Evidence: the logs; the world's facts (port, pid, cwd, exe, fresh or
  kept).
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): the focused Go pins (`21-`, `22-`, `23-…`); the whole packages of the zone once at the end (`98-whole-pkg-reports-once.log`, `98-whole-pkg-offline-once.log`, `98-whole-pkg-server-once.log`); `dev build` `90-dev-build.log`; the journey file twice on one world (`72-`, `73-…`; the world's facts `71-final-world-facts-fresh.txt`)
- [x] 5.2 The mutants MF1 to MF11 each alone: the shell's by a
  byte-recorded edit and the pin that reds (3.1 to 3.4, the cells); the
  journey's (MF2's byte edit is the shell's too: the scope keyed on
  `.zip`) with the world rebuilt from the scratch edit and the final
  green on the clean binary LAST; MF8 is the reviewers' by mutation (A9).
  Evidence: each edit's diff and sha256s, the red, the restore, the
  green after.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): MF1 to MF7, MF9 to MF11 each alone, every edit's diff and sha256s, the red, the restore (`mutants/MF*.log`); the final green on the clean binary LAST (`72-`, `73-…`); MF8 the reviewers'
- [x] 5.3 `bash scripts/token-lint.sh` (the change touches `web/`; the
  master's landing check runs it too) and the LAW specs by file are the
  master's; `dev lint` ONCE at the end; `openspec validate
  fix-embedded-report-download-window --strict` if a record line moved.
  Evidence: the logs.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): `dev lint` once `92-dev-lint-once.log` (0 issues); `openspec validate --strict` `93-openspec-validate.log`; the assembler `94-assembler-check.log` (rc 0, 0 lost words); the docs build cold `91-docs-build-cold.log`; the vocabulary `95-check-vocabulary.log`; `devtool typos` `95-devtool-typos.log`; `token-lint.sh` `95-token-lint.log`
- [x] 5.4 Stop the world you started: the recipe's own exe-checked stop;
  confirm no process of yours remains under the clone (the second clone's
  server too).
  Evidence: the stop log.
  Evidence (the lane, logs under `/home/tobias/.tmp-ci/window-impl-logs/`): `96-world-stop.log`

## 6. The handoff (the lane-worker skill's report)

- [x] 6.1 The files touched, COMPLETE (the master's pathspec), with the
  gates' logs, the mutants' reds, the two final green runs and the
  before/after pair's logs.
- [x] 6.2 What the spec was silent on and your decision (the pin's names,
  the class names' exact form, the settle times, the routed leg's
  envelope), recorded for the review; any pre-existing failing attributed
  with proof (an A/B at HEAD, never vibes); the measured readings that
  differ from the design's expectations (the focus target on the primary
  road; the vendored modal's Escape) RETURN to the master by name.
- [x] 6.3 The web surfaces named for the master's landing check: the
  journey battery (the file's three cells), `bash scripts/token-lint.sh`
  and the LAW specs by file (`designSystemLaw.spec.ts`,
  `glyphLaw.spec.ts`, `reportTypeFloor.spec.ts`); the UI review is owed
  in the full form (A18: a new notice state) and reads the pair.
