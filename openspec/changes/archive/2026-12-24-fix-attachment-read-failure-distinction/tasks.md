# Tasks: fix-attachment-read-failure-distinction

THE LAWS: a private clone on branch
`fix-attachment-read-failure-distinction` at the base the master names
(`main` at `cd7bd285` when the spec was written; the trunk's head at the
implementation's opening: the master clones it there); the shared
worktree untouched; logs under the logs dir the brief names (the
implementation lane's own); never commit (the master lands by pathspec);
`/usr/lib/go-1.27/bin` first on the PATH and `TMPDIR=$HOME/.tmp-ci` in
every shell; Go tests ONLY through the devtool (`./devtool test
'<Focus>' './internal/server'`, focused; the recipe takes the compile
slot and runs at `-race` itself; the full log to a file), never a raw
`go test`; `dev lint` ONCE, at the very end; `dev check` is the Tier-2
battery, the master's quiet-window and committed-tree run (A17); the
journey battery runs in the quiet window, the one journey cell alone in
the lane (`dev web journey -- <the cell file>`, the recipe's own cap).
Test mechanics are the implementer's (A4); the pins and the mutants are
the law's (the proposal's "The acceptance"). A read of the shared
worktree or another lane's clone takes no lock (`git --no-optional-locks`
or `GIT_OPTIONAL_LOCKS=0`). An item that outgrows this brief RETURNS to
the master (the proposal's "like items" are NOT this lane's: the comment
attachment route, the run artifact's body, the space icon, the chip's
retry word, the handbook's row).

## 1. The reads

- [x] 1.1 Read, whole: the proposal and both deltas; AGENTS.md; the
  lane-worker skill; `internal/reports/` (the synthesizer's attachment
  liveness: `Synthesizer.AttachmentLive`, `store.attachmentByHash`, and
  the error kinds today); `internal/blobstore/reader.go` (the reader's
  verdicts: the not-found that flags; the transport errors it leaves
  unflagged; the tagged stream `verifyingStream`) and
  `internal/blobstore/packreader.go` (`readPackMember`: the typed answers
  of a packed member's read); `internal/storage` (the error kinds:
  `ErrNotFound`, `ErrCorrupt`, `ErrPackVersion`, the busy and slow kinds
  of the backpressure change: `ErrBusy`, `ErrSlow`, `SlowError`,
  `IsVerdict`, `WriteVerdict`, `Classify`, `(*S3).verdict`); the standing
  letters (`web-ui-reports`: "Missing attachments follow the registry",
  "Embedded Allure viewer"; `storage`: "A registered-but-absent blob is
  flagged, never probed for", "A packed member is read by range and a
  failed read flags the pack", "Storage requests time out and retry with
  jitter", "Concurrent storage writes are bounded at the wire";
  `ingest`: "A slow object storage answers 429 storage-slow, never 500";
  `api-platform`: the reference's scenarios); the server's one error
  writer (`writeErr`, `storageSlowAnswer`, `writeJSON`); the app's
  attachment views' copy on a failed read (`web/src/components/report/AttachmentChip.vue`,
  `web/src/views/BareAttachmentView.vue`,
  `web/src/components/report/compare/attachmentLoaders.ts`; the standing
  `useErrorCopy` law: `web/src/composables/useErrorCopy.ts` and
  `web/src/lib/errorText.ts`); `web/src/api/client.ts` (`apiBlob`'s
  `ApiError`); the TUI's `downloadAttachment` and the apiclient's
  `Retryable`/`RetryAfterSeconds`; `internal/server/openapi.go` (the
  attachment stream entries), `internal/server/openapi_test.go`; the
  shell's notice, landed with the window change
  (`fix-embedded-report-download-window`: its clone is READ: the
  guard's two copies and what `unavailable` keys on).
  Record every read under the logs (`reads.md`, the symbols met).
- [x] 1.2 THE BASE, READ: is the window change's fetch guard on this
  lane's base? Grep the shell's source (`internal/reports/shell.go`) for
  the guard's event name, `tor:attachment-refused` (absent on `main`
  `cd7bd285` when this spec was written). ON: the mount's
  arrival shot is owed (task 7.4); OFF: it is not (the vendored download
  saves any error body as the file before the guard: the window's own
  item), and the handoff says so by name. Record the grep.
- [x] 1.3 THE SHARED FILES, READ: `internal/server/routes_reports.go`
  is the window lane's too (its hunk: `serveShell`'s comment; this
  lane's: `serveAttachment` and `serveAttachmentRow`, below it). At the
  handoff the diff of that file names this change's hunks alone. The
  cells go in their OWN new files
  (`internal/server/it_reports_attachment_read_test.go`; the leg on
  `newBackpressureEnv`, package `server`, in
  `internal/server/it_reports_attachment_read_internal_test.go`); the standing
  prune leg in `TestReportViewerAttachments` is read, not moved.

## 2. The hole, on record, BEFORE the cure

- [x] 2.1 Write C2's cell first (the staging of task 6.2, the assertion
  of the proposal's table) and run it on the base, the cure absent:
  `./devtool test <C2> ./internal/server` REDS on the status: the route
  answered 404 `report-attachment-unavailable` to a storage that did not
  answer. Keep the full answer's bytes in the log (the envelope is the
  evidence pair's BEFORE). EVIDENCE: `hole-on-base.log`.

## 3. The synthesizer's contract (`internal/reports`)

- [x] 3.1 The sentinel: `reports.ErrAttachmentNotFound` ("reports: no
  attachment of this hash in the testrun"), beside `ErrResultNotFound`
  and `ErrNoArtifact`'s spellings.
- [x] 3.2 `(*Synthesizer).AttachmentLive` answers the store's error
  WHOLE (wrapped with `%w`, so `errors.Is` and `errors.As` see
  `storage.ErrNotFound`, `storage.ErrCorrupt`, a `*storage.SlowError`,
  `storage.ErrPackVersion`, the caller's context error) and
  `reports.ErrAttachmentNotFound` when `attachmentByHash` finds no row;
  the `blobs == nil` leg answers `ErrAttachmentNotFound` too. No error
  is folded into a not-found. The signature is the implementer's (a
  `(rc, row, err)` shape or a sibling function); its doc comment states
  the contract and the route's table.
- [x] 3.3 The call sites follow the signature: the fifteen test sites
  (fourteen under `internal/reports`, one under
  `internal/importfmt/synthesize_roundtrip_test.go`), each assertion
  that read `ok` reading the typed answer (a not-found becomes
  `errors.Is(err, storage.ErrNotFound)` or
  `reports.ErrAttachmentNotFound`; a tampered object still opens: no
  error); none weakens; AND the route's two (`serveAttachment` and
  `serveAttachmentRow`) adapted MECHANICALLY in the same step, so the
  tree compiles with the fold intact (every error still answers the
  placeholder until task 4.1 classifies: the hole stays on record; a
  sibling function leaves them compiling until 4.1 removes or converts
  the old one there).
- [x] 3.4 C6 (the contract's cell, `internal/reports`): through
  `AttachmentLive`, the store's not-found, a verdict, a corrupt frame and
  an unknown hash are answered as themselves (`errors.Is`/`errors.As`);
  a row that exists is never answered not-found for a failing store.
  GREEN on the tree; the `ok` fold restored reds it.

## 4. The route (`internal/server/routes_reports.go`)

- [x] 4.1 `serveAttachment` and `serveAttachmentRow` classify by the
  typed errors, in this order: `reports.ErrAttachmentNotFound`,
  `storage.ErrNotFound`, `storage.ErrCorrupt` answer
  `serveAttachmentMissing` (the placeholder, byte-identical: its four
  keys, its message and guidance, `Cache-Control: no-store`); a request
  whose context is done (`r.Context().Err() != nil`) writes nothing and
  logs nothing above Debug; every other error goes to `writeErr` (the
  writer classifies the storage's verdict: 503 `storage-slow` with
  `Retry-After`; else the opaque 500 with one ERROR line). No status
  string, no message matching, no route-side verdict test.
- [x] 4.2 The doc comments of both entries and of `serveAttachmentMissing`
  say the table (the placeholder is for an absent object, a corrupt
  frame at the open and an unknown hash; the storage's verdict is the
  writer's; "pruned/missing blob" alone is no longer the whole truth of
  the 404). The placeholder's BYTES do not move (ruling 1 and the
  window's queued copy item).
- [x] 4.3 `handleResultDocumentAttachment`'s own 404s and
  `serveAttachment`'s content-plane decision are untouched: on the
  user-content plane the same table answers through the same two
  functions.

## 5. The OpenAPI

- [x] 5.1 `internal/server/openapi.go`: the result-scoped attachment
  stream's description ("Stream an attachment") names the answers: the
  bytes; the placeholder 404 `report-attachment-unavailable` for an
  object the storage does not have; 503 `storage-slow` with
  `Retry-After` for a storage that did not answer (never a 500 for a
  slow storage). The globals artifact stream's and the comment
  attachment's entries do NOT move (returned items).
- [x] 5.2 `./devtool openapi` regenerates `api/openapi-v1.json`; copy
  it over the dated docs copy
  (`docs-site/static/openapi-specs/2026-11-09.json`: the standing pin
  `TestDeleteGroupOpenAPIDeclaresFilterCascadeAndDocsMatch` holds the
  two equal). The diff of the artifact names this change's description
  lines alone.
- [x] 5.3 The description pin (`internal/server/openapi_test.go`, the
  house shape of the standing one): the generated artifact's description
  of the attachment stream carries the placeholder's code and
  `storage-slow` with `Retry-After`. GREEN; the sentence dropped reds it.

## 6. The cells and their mutants (`internal/server/it_reports_attachment_read_test.go` and its internal twin)

- [x] 6.1 C1, the absent object: the prune through the store, the
  placeholder's four keys byte-identical to the base's (compare with
  the bytes recorded in task 2.1's log and the standing
  `TestReportViewerAttachments`), `no-store`; `blobs.missing_at` set by
  the read, a second read writes nothing.
- [x] 6.2 C2, the storage did not answer: the env's store wrapped BELOW
  the verifying reader (the store `blobstore.NewReader` wraps:
  `TestReaderOtherErrorsFlagNothing`'s `erroringStorage` pattern, so the
  reader's own switch meets the verdict and M2 can red), so the
  attachment's ref answers `&storage.SlowError{Op: "get", Class:
  storage.ClassServer, Err: ...}` (a read's verdict), and a second leg
  for a packed member (`Op: "get range"`); one leg through the REAL
  verdict path: the fake S3 (`internal/testutil/fakes3`) answering 503 to
  every GET of the object behind the real S3 backend, the SDK's retries
  ending in the verdict (the storage package's own cells prove that
  path; this leg proves the route's). `newBackpressureEnv` (package
  `server`, the internal tests) already stands the server on it;
  `newEnv`/`seedEmbedded` are `server_test`'s: the legs' packages and
  envs are the implementer's.
  Pins: 503; `error` = `storage-slow`; `Retry-After` the gate's wait
  rounded up (at least 1); `Cache-Control: no-store`; no ETag;
  `blobs.missing_at` stays 0; no ERROR line (the env's log capture); the
  report status and the result's attachments list say present. Both
  planes: the mount, the API's result-scoped stream and the
  user-content plane's signed URL.
- [x] 6.3 C3, a corrupt object at the open: a stored frame the decoder
  rejects at the open (the lazy law's stagings), the placeholder
  byte-identical to C1's, the row flagged.
- [x] 6.4 C4, another error: the store answers `storage.ErrPackVersion`
  (or an fs open error): 500 `internal`, the correlation sentence, one
  ERROR line, no flag.
- [x] 6.5 C5, the caller left: a request whose context is cancelled
  while the store answers its context error: nothing written, no line at
  WARN or ERROR (the env's log capture).
- [x] 6.6 THE MUTANTS, each a byte-recorded edit (the patch under the
  logs, the sha256 of the site before and verified after the restore, or
  a scratch copy), each red by the CELL's own message:
  - M1 the kinds collapsed back into the placeholder (the classification
    removed in both entries): C2 and C4 red on the status.
  - M2 a 503 that flags (`blobstore.Reader.Get`'s switch made to flag on
    `storage.IsVerdict`: a site OUTSIDE the zone, restored by sha256):
    C2 reds on `missing_at` (C2 is the pin: no standing reader cell
    stages a verdict; `TestReaderOtherErrorsFlagNothing` stages a
    cancellation and a closed pipe and stays green under M2).
  - M3 the corrupt kind moved to the 503 or the 500: C3 reds.
  - M4 a departure answered through the error writer (the context test
    removed): C5 reds on the ERROR line.
  - M5 the envelope re-worded or the header dropped (a route-side 503
    written by hand): C2 reds on the header or the code.
  - M6 the `ok` fold restored in `AttachmentLive`: C6 reds.
  EVIDENCE: `mutants/<name>.patch`, the sha256 pairs, one log per run.
- [x] 6.7 The standing pins GREEN on the tree: `TestReportViewerAttachments`,
  `TestTheErrorWriterClassifiesTheStorageVerdicts` (the writer untouched),
  `TestOpenAPIGolden`, `TestDeleteGroupOpenAPIDeclaresFilterCascadeAndDocsMatch`,
  the reports package's cells (`TestP10LiveReadFlagsOnceAndTheNextBuildMisses`
  and its file), `internal/importfmt`'s round trip.

## 7. The web pins and the evidence pair (no `web/src` change)

- [x] 7.1 W1 (vitest): the chip's line by kind, a 503 `storage-slow` and
  the placeholder thrown as `ApiError`s: "Failed to load attachment: "
  over each message; a literal reds. A new file
  (`web/tests/attachmentReadCopy.spec.ts`) or a leg of
  `web/tests/attachmentHtmlRender.spec.ts`.
  EVIDENCE (ticked 2026-12-30, fix-micro-2026-12-30-docs):
  `web/tests/attachmentReadCopy.spec.ts`; `7-1-w1-green.log` (2 passed),
  `mutants/W1.red`; the review's section 8.
- [x] 7.2 W2 (journey, `web/tests/journey/attachmentReadFailure.e2e.ts`):
  the arrival INSIDE the condition on the composed report: an
  attachment's read staged to a routed answer the cell chooses by
  `TOR_JOURNEY_ATTACHMENT_ANSWER` (`slow`: the 503's bytes C2 records;
  `placeholder`: the placeholder's four keys, the bytes the hole's run
  records on the base; unset: `slow`), each carried verbatim as
  `error-copy-by-kind.e2e.ts` carries the 500, so ONE committed cell
  shoots both sides of the pair), the chip expanded, its line read on arrival; the guard's live
  list read by name (`fetchFailures` carries the 503; `clean` never used
  for it) and the staged answer retired after the read; an existing
  fixture (no seed change: `journey-charts#1` or `journey-html#2`'s
  attachment). The lane runs this one cell alone (`dev web journey --
  attachmentReadFailure`); the battery is the quiet window's.
  EVIDENCE: `web/tests/journey/attachmentReadFailure.e2e.ts`; the review's
  section 6 (`journey-slow.run1.log` and `journey-placeholder.run1.log`,
  2 passed each).
- [x] 7.3 THE PAIR (a), A18's cheap form: the lane's capture script
  drives W2's cell on both builds and takes the chip's shot at arrival:
  the BEFORE at the base `cd7bd285` with
  `TOR_JOURNEY_ATTACHMENT_ANSWER=placeholder` (the base's own answer to
  the slow read: the placeholder's bytes, task 2.1's record: the line
  reads "pruned or missing"); the AFTER at the tip with
  `TOR_JOURNEY_ATTACHMENT_ANSWER=slow` (the 503's bytes, C2's record:
  the line names the storage that did not answer). Each side's log
  names the variable's value and the sha256 of the bytes it staged.
  Each side's
  log names its commit and every shot's sha256. Both servers are started
  in the background with their pids recorded, their standard streams
  closed, and stopped at the stop (exe-checked). EVIDENCE:
  `pair/a-before-<sha>.png`, `pair/a-after-<sha>.png`, `pair/a.log`.
  EVIDENCE: the lane's `pair/a.log` (before `b4d9ada2`, the merged base,
  not `cd7bd285`; after `02eeb92e`, a stale tree) and, at the tip
  `1c176e83`, the review's section 6: the chip's shot under both answers
  (sha256 `012bce78…` slow, `842f83cf…` placeholder), one build, the
  `web/src` diff being empty.
- [x] 7.4 THE PAIR (a), the mount: ONLY where task 1.2 found the guard on
  the base: the Awesome mount's notice shot at arrival under the same
  routed 503 (its FAILED copy) and under the placeholder (its refused
  copy: the before), the same recipe; else "not owed: the guard is not on
  the base; it rides the queued fold", by name in the handoff.
  EVIDENCE: owed (`01-base-guard-grep.md`: the guard is on the base); the
  lane's `pair/mount-before-92d5c96981b4.png` and
  `pair/mount-after-40aed5ed30f2.png` (the stale tree of 7.3); at the tip
  the mount's notice under both answers
  (`review-read-failure-logs/journey-shots-*`, sha256 `02d71ebe…` slow,
  `27244bfc…` placeholder).
- [x] 7.5 THE PAIR (b), the API reference: the docs site built at the
  base and at the tip (`./devtool docs build`, the recipe's own steps; no
  install through the symlinked `web/node_modules`), the attachment
  stream operation's page shot (the description block) by ONE docs
  recipe: `./devtool docs mobile-check -- --pages <the operation's
  page> --widths 1280 --shots <dir> --themes light` (the release-pins
  micro's recipe), the commits and the sha256s in `pair/b.log`.
  EVIDENCE: the review's section 7: both sides built and shot, before
  `b4d9ada2`, after `1c176e83` (the after byte-identical to the lane's).
- [x] 7.6 The handoff names the web surfaces (the composed report's
  attachment chip; the Awesome mount's notice where owed; the API
  reference page) so the master's committed-tree check reads them:
  `bash scripts/token-lint.sh` and the LAW specs by file
  (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`) are the landing's, never skipped because
  `web/src` is empty.
  EVIDENCE: the lane died before a handoff; the surfaces are named in the
  review's sections 6 and 7; CI's `web` job green on `f1873dd8` (run
  51582862391).

## 8. The gates and the handoff

- [x] 8.1 The focused cells, GREEN, through the devtool: C1 to C5
  (`./devtool test '<Focus>' ./internal/server`), C6 and the reports
  package's attachment cells (`./internal/server` and
  `./internal/reports`), `internal/importfmt`'s round trip, the OpenAPI
  pins; W1 (`./devtool web vitest -- <the spec file>`); W2 alone
  (`./devtool web journey -- attachmentReadFailure`). The full log of
  each under the logs.
  EVIDENCE: the review's sections 2, 6 and 8 (`c1-c5-cells.run1.log`,
  `reports-families.run1.log`, `importfmt-roundtrip.run1.log`, the two
  journey logs, `w1-vitest.run1.log`); the OpenAPI pins in the lane's
  `5-3-openapi-pins-green.log`.
- [x] 8.2 `./devtool lint` ONCE, at the very end.
  EVIDENCE: the lane died before its lint and `./devtool lint` was not run
  by it. In its place: the review's section 3 (`golangci-lint` on the three
  touched packages, 0 issues with F1, folded as `1868255d`), the gofmt fold
  `0a1abb8f`, and CI's `ci checks` job (lint) green on `f1873dd8` (run
  51582862391).
- [ ] 8.3 THE HANDOFF: per task, what landed with evidence (test tails,
  the sha256 pairs, the logs' names); the files-touched list COMPLETE
  (the master's pathspec: the synthesizer and its tests, the route, the
  new cell files, the OpenAPI source, the artifact and its dated docs
  copy, the description pin, the two web test files, the change folder);
  zone conflicts flagged (`routes_reports.go` shared with the window
  lane: this change's hunks named); pre-existing failings attributed with
  proof; what the spec was silent on and the decision; the evidence
  pair's logs; the like items NOT touched, by name; the grep of
  `web/tests/journey/` for any cell naming the old grammar (none is
  expected: no name moved).
  NOT DONE: the lane died before its handoff, and no document carries
  its whole list (the journey grep for the old grammar, the like items
  not touched); left unticked. The landing read, in its place:
  `_work/briefs/code-review-fix-attachment-read-failure-distinction.prereview-glm53.md`
  and the landing's ledger entry (`openspec/FOLLOWUPS.md`, the beat of
  13:14, Dec 24: the archive commit `f1873dd8`, after the merge
  `81484612`, which touched no ledger).
