# Proposal: fix-attachment-read-failure-distinction

<change type="fix" scope="internal/reports/synthesize.go (Synthesizer.AttachmentLive), internal/server/routes_reports.go (serveAttachment, serveAttachmentRow), internal/server/openapi.go, api/openapi-v1.json, docs-site/static/openapi-specs/2026-11-09.json, the cells under internal/reports, internal/server and web/tests">A SERVER change of one contract: the report's attachment read answers by the CAUSE of a failure. Today `Synthesizer.AttachmentLive` folds every error of the read into its not-found answer and `serveAttachment`/`serveAttachmentRow` answer the placeholder 404 `report-attachment-unavailable` for a vanished object and for a storage that did not answer alike. After the change: the storage's own verdict after its retries (`storage.ErrSlow`, a `get` or a packed member's ranged read) is the one error writer's read answer, 503 `storage-slow` with `Retry-After`, and flags nothing (the lazy law's reader already flags nothing for it); an object the storage does not have, a frame the decoder rejects at the open and an unknown hash keep the placeholder byte-identical; any other error is the error writer's own (the opaque 500); a read whose caller left writes and logs nothing above Debug. No `web/src` change: every reader's copy is exact by kind through the server's own message. The OpenAPI's description of the attachment stream names the answers (regenerated). The `web-ui-reports` letter moves (the live read's requirement, carried whole, two spans) and `api-platform` gains one requirement; `storage` and `ingest` do not move (their letters already rule the answer: the route never reached the writer). The in-flight fetch guard's notice is consistent in either landing order; its refused copy's "or the storage did not answer" narrows in a QUEUED fold. Like items found on the tree are RETURNED by name (A16). No design.md: one route, one contract; the rulings below carry their why.</change>

## Why

The report's attachment read is two calls: `(*Synthesizer).AttachmentLive`
(`internal/reports/synthesize.go`) reads the attachment row by
`(testrun, hash)` through `store.attachmentByHash`, then opens the
object through the server's store (`s.blobs.Get`, the `blobstore.Reader`
the server wraps its store with once: `blobstore.NewReader`), and the
route streams it: `(*Server).serveAttachment` (the app plane's viewer
mount under `serveViewerTree`, and the API's result-scoped stream
`handleResultDocumentAttachment`) and `(*Server).serveAttachmentRow`
(the same, and the user-content plane's own entry in `usercontent.go`).
`AttachmentLive` returns `ok == false` for EVERY failure: no row, a
failed row lookup, the storage's not-found, a frame the decoder
rejected, a transport failure after the retries, a cancelled caller; and
both entries answer `serveAttachmentMissing`: 404,
`report-attachment-unavailable`, "the attachment blob is pruned or
missing from storage". The reader is told an outage removed the file.

THE READER'S COPY today, by surface: the app's attachment chip
(`AttachmentChip.vue`: "Failed to load attachment: " over the thrown
`ApiError`'s message), the bare attachment view (`BareAttachmentView.vue`:
the message in an alert), the compare's side loaders
(`attachmentLoaders.ts`), the TUI's attachment opener (`downloadAttachment`
through the apiclient: the status, the code, the message) and the
embedded Awesome report's own download (the vendored code reads no
status and would save the 404's JSON body as the attachment's file).
None can tell a vanished object from a storage that did not answer.

THE LAW ALREADY RULED, THE ROUTE NEVER REACHED IT. `(*Server).writeErr`
(`internal/server/server.go`) classifies `storage.IsVerdict`: a write's
verdict answers 429 `storage-slow`, a read's 503 `storage-slow` with
`Retry-After` the gate's wait rounded up (`storageSlowAnswer`), never a
500; the `ingest` letter says "on every route" and its scenario "A read
of a slow storage answers 503" names "an attachment download's `Get`".
The backpressure's pin (`TestTheErrorWriterClassifiesTheStorageVerdicts`)
proves the WRITER on an injected verdict; no cell walks the attachment
ROUTE to it, and the route's fold keeps every error from the writer.
`serveFileBytes` (the files plane), the report-snapshot routes
(`ErrArtifactStale` against the rest) and `handleResultDocumentAttachment`'s
own lookups already answer by kind: the house pattern exists three times
over; this change brings the report's attachment read to it.

THE MASTER's BRIEF (at the dispatch; hard rule 5: the instructions ARE
spec content): its preamble, its fact and its five points, verbatim
(its "Read before writing" list is carried whole in task 1.1; its gates
and its sequence in the tasks' head and section 8):

> You are a lane-worker on Testorama (AGENTS.md; the lane-worker skill;
> A4: specs state behaviour, acceptance names what a test pins and which
> mutant reds, code is cited by symbol never by line number; a design
> only if you rule it owed). Work ONLY in your clone
> `/home/tobias/.tmp-ci/read-failure-spec` (branch
> `fix-attachment-read-failure-distinction`, at `main` `cd7bd285`), logs
> under `/home/tobias/.tmp-ci/read-failure-logs/`. Never touch the shared
> worktree; never commit. Write the spec ONLY. PATH:
> `/home/tobias/.nvm/versions/node/v24.13.0/bin:/usr/lib/go-1.27/bin`
> first; `TMPDIR=$HOME/.tmp-ci`.
>
> ## The fact
>
> The report's attachment read (`internal/reports`:
> `Synthesizer.AttachmentLive` and the route that serves
> `data/attachments/`) answers `report-attachment-unavailable` with a 404
> on ANY read error: a vanished object (the lazy law's flag:
> `blobstore.Reader` on a not-found) and a storage that did not answer (a
> timeout, a connection refused, a 5xx from the S3) are indistinguishable
> to the reader. THE CONSEQUENCE (the window spec's round 1, Q3; the
> alpha.7 confirmation's ruling): the shell's new notice for the embedded
> report's download must say "removed, or the storage did not answer"
> because it cannot tell; the app's own attachment views say the same. A
> 503 (with `Retry-After`) for a failed read would let every reader's copy
> be exact, and the client retry.
>
> ## What the spec must state
>
> 1. THE CONTRACT: a read that fails because the object is absent (the
> storage's not-found) answers 404 as today and flags the row (the lazy
> law: untouched); a read that fails because the storage did not answer
> (a transport error, a timeout, a 5xx, the busy or slow kinds) answers
> 503 with `Retry-After` (the backpressure's own hint) and flags NOTHING;
> a corrupt object (the hash mismatch: `ErrCorrupt`) answers... (read the
> landed law: it flags: the reader's verdict: the answer's status: rule:
> 410? 500? keep the standing behaviour unless the letter moves).
> 2. THE ERROR KINDS: how the route tells them apart (the reader's typed
> errors: cite the symbols; no string matching).
> 3. THE COPY: the app's attachment views' copy by kind (a 503: "the
> storage did not answer; retry"; a 404: "removed"): the standing
> `useErrorCopy` law; the shell's notice's copy: a QUEUED fold once this
> lands (not this change).
> 4. THE CLIENT: the embedded report's download (the vendored code) on a
> 503: its own error path (no file saved): the shell's wrapper in flight
> treats a non-ok answer as the failed copy: consistent.
> 5. THE ACCEPTANCE: the route's cells (a not-found: 404 and the flag
> written; a transport error: 503 with `Retry-After` and NO flag; a
> corrupt object: its standing answer) with their mutants (the kinds
> collapsed back into one: red; a 503 that flags: red); the OpenAPI
> artifact's description of the route's answers (regenerated by its
> generator); the docs page if the letter names the answers.

THE WINDOW's ROUND 1, Q3 (`fix-embedded-report-download-window`, its
review record), verbatim: "The proposal's Queued list names, honestly,
that a STORAGE OUTAGE answers the same `report-attachment-unavailable`
404 (`Synthesizer.AttachmentLive` returns not-found on any read error),
so the refused copy would say "gone" through an outage, and that
`blobstore.Reader` flags nothing on a transport failure while the server
still answers the envelope — the envelope's precision is named the
server's item, not this change's. Agreed: out of scope, correctly
queued." Its copy stands as "it was removed, or the storage did not
answer" under the master's call on that question; this change is the
server's item it queued by name.

## What the tree's law says (read before the delta)

- `web-ui-reports`, "Missing attachments follow the registry": "A
  storage error is never a miss" (the synthesis); "The live attachment
  read SHALL stay the honest answer of the moment: it reads the object
  and answers not-streamed when the object is gone." The second sentence
  is true for the gone object and silent on every other failure; the
  code reads it as "not-streamed on ANY error". This change replaces the
  sentence (one span) and appends its scenarios (a second span). The
  window change's deltas touch "Embedded Allure viewer" and ADD a
  requirement; no in-flight change owns this requirement.
- `storage`, "A registered-but-absent blob is flagged, never probed
  for": a read that answers not-found flags the row; a read whose bytes
  do not hash to the key, or whose stream the decoder rejects, flags it
  too; "any other error flags nothing". `(*Reader).Get` and its
  `verifyingStream` are exactly that: the switch flags on
  `storage.ErrNotFound` and `storage.ErrCorrupt`, nothing else. The
  reader is UNTOUCHED here; the 503's "flags nothing" is its standing
  verdict, and the cell reads the row to prove the route preserved it.
- `storage`, "Storage requests time out and retry with jitter": "The
  last failure after the retries SHALL answer `storage.ErrSlow` wrapping
  its cause"; "NEVER RETRIED: a cancelled or expired caller context (the
  caller gets its own context error, never a busy or slow verdict)".
  `(*S3).verdict` is the code: the caller's context error first, then the
  gate's `BusyError`, then `&SlowError{Op, Class: Classify(err), Err}`
  for `slowAfterRetries`, else the error wrapped with its operation.
  Reads take no slot, so `ErrBusy` never meets a read (the `storage`
  letter, "Concurrent storage writes are bounded at the wire": "Reads
  (GET, HEAD) SHALL take no slot and never wait").
- `ingest`, "A slow object storage answers 429 storage-slow, never 500":
  "The server's one error writer SHALL classify `storage.ErrBusy` and
  `storage.ErrSlow` on every route: a write answers the 429, a read
  answers 503 `storage-slow` with the same header; no route answers a
  500 for a slow storage." Its scenario "A read of a slow storage
  answers 503" is this change's contract, already the law.
- The pack read (`blobstore.readPackMember`, the storage letter's "A
  packed member is read by range and a failed read flags the pack"): a
  gone pack, a short range and a frame that fails verification answer
  `storage.ErrNotFound` and flag the PACK; a purged member answers
  `storage.ErrNotFound` and flags nothing; `storage.ErrPackVersion` is
  an error, never a miss; the index read's DB error and the backend's
  own errors flow on. Small attachments ARE pack members, so the live
  read mostly walks this path: its typed answers already exist; only
  the route's fold loses them.
- The house pattern: `serveFileBytes` ("if `errors.Is(err,
  storage.ErrNotFound)` the 404 `not-found`, else `writeErr`"), the
  report-snapshot routes (`ErrArtifactStale` the 404, `ErrNoArtifact` the
  fall-through, the rest `writeErr`), `handleResultDocumentAttachment`'s
  lookups (`ErrResultNotFound`/`ErrTestRunNotFound` the 404, the rest
  `writeErr`).
- The window change (`fix-embedded-report-download-window`, in
  implementation; its clone read, never edited): its fetch guard refuses
  any answer that is not ok on the mount's attachment path and keys its
  two copies on the ENVELOPE (`unavailable` true for `error` =
  `report-attachment-unavailable` alone): that envelope shows the
  refused copy ("it was removed, or the storage did not answer"), any
  other non-ok answer the failed copy ("This attachment could not be
  loaded. Nothing was saved. Try again; if it still fails, ask the test
  run's owner to."). A 503 `storage-slow` is not the envelope: the
  failed copy.

## What Changes

THE CONTRACT, by cause (the `web-ui-reports` delta's words):

| the read's failure | the answer | the row | logged |
|---|---|---|---|
| the storage's not-found (`storage.ErrNotFound`: a blob key's, a gone or short or unverified pack's, a flagged pack's, a purged member's) | the placeholder, 404 `report-attachment-unavailable`, byte-identical to today's (`serveAttachmentMissing`) | flagged by the reader (a blob key's); the pack flagged by the pack read | as today |
| no attachment of that hash in the testrun (`store.attachmentByHash` not found) | the placeholder | nothing | nothing |
| a frame the decoder rejects at the open (`storage.ErrCorrupt`) | the placeholder, as today | flagged by the reader (a blob key's) | as today |
| the storage's slow verdict (`*storage.SlowError`, op `get` or `get range`) | the one error writer's read answer: 503 `storage-slow`, `Retry-After` the gate's wait rounded up, `Cache-Control: no-store`, no ETag | NOTHING | no ERROR line (a verdict is no fault) |
| the request ended before the store answered (the caller left) | nothing written | nothing | nothing at WARN or ERROR |
| any other error (`storage.ErrPackVersion`, a client-class answer of the storage such as 403, a disk error, a failed index read) | the error writer's default: 500 `internal`, the correlation sentence | nothing | one ERROR line |

THE SYNTHESIZER's CONTRACT: `(*Synthesizer).AttachmentLive` SHALL answer
the store's error WHOLE (wrapped so `errors.Is` and `errors.As` see the
store's own error) and SHALL answer a typed verdict of its own for "this
testrun carries no attachment of that hash" (a new sentinel in
`internal/reports`, `reports.ErrAttachmentNotFound`); it SHALL fold no
error into a not-found. Its `blobs == nil` leg (a synthesizer built
without a store: the tests'; the server always wires the reader) keeps
the not-found verdict. `store.attachmentByHash` is untouched: its `found`
folds a failed row lookup into not-found today (RETURNED, below).

THE ROUTE: `serveAttachment` and `serveAttachmentRow` read the typed
errors, in this order: the placeholder for `reports.ErrAttachmentNotFound`,
`storage.ErrNotFound` and `storage.ErrCorrupt`; then a request whose
context is done (`r.Context().Err() != nil`) writes nothing and logs
nothing above Debug; everything else goes to `writeErr` (the writer
classifies `storage.IsVerdict` itself: no route-side verdict test, no
status string, no message matching). Both planes answer by the one
table: `serveAttachment` on the app plane's mount and on the API's
result-scoped stream, `serveAttachmentRow` on the user-content plane
(the files plane's precedent: `serveFileBytes` uses the error writer on
both seams).

THE ENVELOPE IS THE ONE WRITER's, VERBATIM: code `storage-slow`, the
message "the object storage did not answer within its budget (<class>);
the request was not served", the standing guidance, the header stamped
by `writeErr`. Nothing re-words it here (ruling 2).

THE COPY, by reader, with NO client code changed:
- the app's chip: "Failed to load attachment: the object storage did not
  answer within its budget (<class>); the request was not served" on the
  503; "Failed to load attachment: the attachment blob is pruned or
  missing from storage" on the placeholder. The bare view: the message.
  The compare's loaders: their standing "failed to load" notes (they
  never showed the message). The TUI: the apiclient's error text (the
  status, the code, the message, the guidance). Each is the thrown
  value's own message, by kind: the standing law that a failed load's
  copy derives from the thrown `ApiError` KEPT WHOLE (the `useErrorCopy`
  law's kinds: `failureKind` reads a 503 as the server kind and a 404 as
  the client kind; the attachment views are not `loadFailureCopy`'s
  surfaces: they render the thrown message itself, where its server kind
  would read "server error (503)" with the server's guidance and drop
  the words) makes every copy exact the moment
  the server's two answers differ: a 503 is the server kind, a 404 the
  client kind.
- the embedded report: in EITHER landing order no new harm. Before the
  fetch guard lands, the vendored download saves whatever error body it
  gets as the file (today the 404's; after this change the 503's under an
  outage): the window change's own item, unchanged here. After the guard
  lands, the 503 is refused in the failed copy and the placeholder in the
  refused copy. The guard's refusal is the client's "no file saved"; the
  reader's retry is the copy's own word ("Try again").
- the shell's notice's refused copy ("it was removed, or the storage did
  not answer") becomes over-broad once this lands: the placeholder means
  the object is absent. THE FOLD IS QUEUED, not this change's: its
  requirement's parenthetical and the copy narrow to the gone file when
  both changes have landed; the master sequences it.

THE RETRY: `Retry-After` rides the header for every client that honours
it (the apiclient reads it into `RetryAfterSeconds`; a 503 is retryable
to it). No client retries automatically here and none is added: the
chip's line is its standing shape (ruling 6).

THE OPENAPI: the result-scoped attachment stream's description
(`internal/server/openapi.go`: "Stream an attachment") names the
answers; `dev openapi` regenerates `api/openapi-v1.json`; the dated docs
copy beside it (`docs-site/static/openapi-specs/2026-11-09.json`) is
recut with it (`TestDeleteGroupOpenAPIDeclaresFilterCascadeAndDocsMatch`
pins the two equal); a description pin is added beside the standing ones.
The globals artifact stream's entry stays: its route is a returned item.

WHAT STAYS: the placeholder's four keys and bytes (`serveAttachmentMissing`,
`Cache-Control: no-store`); the reader and its flag law; the synthesis
("A storage error is never a miss": no storage call, the memo's stamp);
the stream's headers (ETag, the immutable class, the disposition and CSP
laws); the mid-stream failures (the 200's headers are sent, the body is
cut, the reader's verdict at EOF or on the decoder's rejection, the ERROR
line "serve report attachment": unchanged, no status is left to change);
`handleResultDocumentAttachment`'s own 404s; the user-content plane's
signature and CORS.

## The acceptance (A4: what a cell pins, which mutant reds)

THE HOLE, ON RECORD, FIRST: the route's cell for the slow verdict, run on
the base BEFORE the cure, answers 404 `report-attachment-unavailable`
(the defect; the `fix-repo-no-outbound-pin-counts-connections`
precedent's runs 21 and 23). Its envelope bytes are the evidence pair's
BEFORE.

THE CELLS (Go; the implementer's mechanics, these pins):

| cell | the staging | pins | reds when |
|---|---|---|---|
| C1 the absent object | the standing prune through the store (`TestReportViewerAttachments`'s leg, kept) | 404, the envelope's four keys byte-identical to today's, `no-store`; the row flagged, a second read writes nothing | the placeholder re-worded |
| C2 the storage did not answer | the store answers `*storage.SlowError{Op: "get"}` for the attachment's ref: an injected typed error over the env's store, OR the real verdict path through `newBackpressureEnv`'s fake S3 answering 503 to every GET of the object (the SDK's retries end in the verdict); the same for a packed member (op `get range`) | 503, `error` = `storage-slow`, `Retry-After` the gate's wait rounded up (at least 1), `no-store`, no ETag; `blobs.missing_at` stays 0; no ERROR line; the next report status and attachments list say present | the kinds collapsed back into the placeholder (reds on the status); a 503 that flags (reds on the row); the header dropped or the envelope re-worded |
| C3 a corrupt object at the open | a stored frame the decoder rejects at the open (the lazy law's stagings: `TestReaderDecoderRejectionFlags`, `TestP10LiveReadFlagsOnceAndTheNextBuildMisses`) | the placeholder, byte-identical to C1's; the row flagged | the corrupt kind moved to the 503 or the 500 |
| C4 another error | the store answers `storage.ErrPackVersion` (or an fs open error) | 500 `internal`, the correlation sentence, one ERROR line; no flag | the fold restored (the placeholder) |
| C5 the caller left | a request whose context is cancelled while the store answers its context error | nothing written; no line at WARN or ERROR | a departure answered through the error writer (its ERROR line) |
| C6 the synthesizer's contract (`internal/reports`) | the store's not-found, a verdict, a corrupt frame, an unknown hash | `errors.Is`/`errors.As` see the store's own error through `AttachmentLive`'s answer; the unknown hash answers `reports.ErrAttachmentNotFound`; a row that exists is never answered not-found for a failing store | the `ok` fold restored |

Both planes are walked: C2's answer read on the mount (`/testruns/{id}/report/awesome/data/attachments/{hash}`), the API's result-scoped stream and the user-content plane's signed URL (one leg each, or the shared helper's pin with the two entries named). `TestTheErrorWriterClassifiesTheStorageVerdicts` stays green untouched: the writer changed nowhere.

THE WEB PINS (no `web/src` change; the pins guard the contract):
- W1 (vitest): the chip's line by kind, a 503 `storage-slow` and the
  placeholder thrown as `ApiError`s: the standing line over each
  message; a literal reds.
- W2 (journey): the arrival INSIDE the condition: the chip's line under
  the 503 on the composed report, the guard's live list read by name
  (`fetchFailures` carries the 503; `clean` never used for it), the
  staged answer retired after the read (the window change's in-flight
  `journey-battery` delta, its scenario "A cell's own staged answer is
  read by name, never exempted"; the fixtures on this base are
  `helpers.ts`'s `fetchFailures` and `clean`).

THE EVIDENCE PAIR (A18, the cheap form, twice; the diff under `web/src`
is empty and the server's data moves the cell):
- (a) the chip inside the condition, by ONE committed recipe (W2's cell,
  driven by the lane's capture script on both builds, the
  `error-copy-by-kind` precedent): the before at the base `cd7bd285`
  with the base's own answer to the slow read (the placeholder's bytes,
  recorded by the hole's run), the after at the tip with the 503's bytes
  (recorded by C2), the cell staging each side's recorded bytes by one
  variable (task 7.2: the client is identical on both trees, so the
  routed answer differs, never the build); each side's log names its commit and every shot's
  sha256; the before line reads the placeholder's words, the after the
  503's. The Awesome mount's notice is shot too, in its failed copy under
  the 503, ONLY where the implementation's base carries the window
  change's guard (else it rides the queued fold: before the guard the
  vendored download saves the body and there is no notice to shoot).
- (b) the API reference's page of the attachment stream (the description
  the regenerated artifact carries), before and after, by one docs
  recipe: `dev docs mobile-check -- --pages <the page> --widths 1280
  --shots <dir> --themes light` (the release-pins micro's).

THE OPENAPI: `dev openapi`; `TestOpenAPIGolden` and the docs-copy pin
green; the new description pin reds when the sentence is dropped.

## The like items, RETURNED to the master (A16: the master's call; not absorbed)

The same fold, by the same construction, on other blob-reading routes:
1. `handleCommentAttachment` (`internal/server/routes_comments.go`): any
   error of `s.store.Get` answers the placeholder 404
   `comment-attachment-unavailable`. The fold is C2's table verbatim (the
   placeholder for `ErrNotFound`; `writeErr` for the rest), one pin, the
   same two mutants; its OpenAPI entry ("Stream a comment attachment").
2. `(*ingest.Service).RunArtifactBody` (`internal/ingest/globals.go`):
   any error of `blobstore.OpenRef` answers 404 `run-artifact-unavailable`
   (the run artifact's attachment body, `handleRunArtifactBody`). The
   same fold in another package (an `APIError` in place of the writer's
   call); its OpenAPI entry ("Serve a run artifact").
3. The space icon (`internal/server/spaceicon.go`): any read error
   answers the no-oracle 404 "no such icon". A decoration under another
   law (no existence oracle); whether a 503 there is owed is the
   master's.
Reader-side, not server: 4. the chip's retry word or affordance on a 503
(a web copy and control change: the full UI review); 5. the handbook's
troubleshooting row for a read that answers 503 `storage-slow` and the
storage page's one bullet (A13's micro: `docs-site/docs/self-hosting/`).
Inside the read, below this change's fact: 6. `store.attachmentByHash`
folds a failed row lookup into not-found (a DB error answers the
placeholder today and after: one widened signature in a later item).

## The zone (the implementation's files)

`internal/reports/synthesize.go` (`AttachmentLive`, its new sentinel),
`internal/reports/synthesize_test.go`, `registry_test.go`,
`synthesize_result_test.go` and `internal/importfmt/synthesize_roundtrip_test.go`
(the call sites of the signature, whatever shape the implementer picks);
`internal/server/routes_reports.go` (`serveAttachment`,
`serveAttachmentRow`, their doc comments), NEW cell files
`internal/server/it_reports_attachment_read_test.go` (package
`server_test`) and its internal twin
`internal/server/it_reports_attachment_read_internal_test.go` (package
`server`: the leg on `newBackpressureEnv`, and any leg that injects a
store below the verifying reader), (the cells; the
standing prune leg in `it_reports_test.go`'s `TestReportViewerAttachments`
is kept where it is and read, not moved), `internal/server/openapi.go`,
`api/openapi-v1.json`, `docs-site/static/openapi-specs/2026-11-09.json`,
`internal/server/openapi_test.go` (the description pin);
`web/tests/attachmentReadCopy.spec.ts` (or a leg of
`attachmentHtmlRender.spec.ts`) and `web/tests/journey/attachmentReadFailure.e2e.ts`;
the change's own folder. THE MUTANT's SITE, byte-identical at the
handoff: `internal/blobstore/reader.go` (M2's: a byte-recorded edit
restored to its sha256, or a scratch copy). READ, never edited:
`internal/server/usercontent.go`, the window change's clone. SHARED, one
seam each: `api/openapi-v1.json` and its dated docs
copy (whoever lands last regenerates both; no in-flight change touches
them: the window's zone is the shell and the journey);
`internal/server/routes_reports.go`, shared with the in-flight
`fix-embedded-report-download-window` (its working tree edits
`serveShell`'s comment alone; this change's hunks are `serveAttachment`
and `serveAttachmentRow`, below it: disjoint hunks, one file): the master
sequences the two landings and the later lane re-reads the file (hard
rule 3); this change's cells sit in their own new file for that reason.

## Decisions the brief was silent on (recorded for the review)

1. **A corrupt object at the open keeps the placeholder (404).** The
   letter is silent on the status; the standing behaviour stands. WHY:
   the lazy law's treatment of a bad object IS a missing one (flagged,
   missed by the next synthesis, re-landed by the next write: the
   `storage` letter), so the reader's next step is the pruned object's
   (reload: not found; upload it again); the reader already logs its
   verdict at WARN (both hashes on a mismatch), so no ERROR is owed; a
   410 or a third envelope would
   need every reader's copy (the chip, the guard's two copies, the TUI)
   and is a reader-copy change's; a 500 would send the reader to quote a
   correlation id for a file the next landing restores. The placeholder's
   words for a corrupt frame ("pruned or missing") are the window's
   queued copy item's (its Q2).
2. **The envelope is the one writer's, verbatim.** The brief says "the
   backpressure's own hint": `writeErr` and `storageSlowAnswer` answer
   the read's verdict on every route with one code, the standing message
   and guidance and the standing header. The guidance's upload clause
   ("uploads are idempotent; the testo CLI waits the Retry-After") is the
   standing read answer's everywhere; re-wording it is a micro's.
3. **"Any other error" is the opaque 500.** A pack of a newer format, a
   403 from a misconfigured bucket, a disk error: an operator's fault a
   retry cannot cure; not the placeholder (the object is not known
   absent) and not a 503 (the letter forbids the 500 for a SLOW storage
   alone; `serveFileBytes` answers the same).
4. **The caller's departure is its own kind: nothing written, nothing
   at WARN or ERROR.** Once the kinds are told apart the route meets the
   context error often (a reader closing a preview while a slow GET is in
   flight): the storage letter gives the caller its own context error,
   never a verdict; an ERROR line per departure under a slow storage
   would send an operator chasing ghosts; the ingest letter's "no ERROR
   line: a shutdown is not an internal error" is the precedent. The
   test is the request's own context (`r.Context().Err()`), never a
   string.
5. **The signature is the implementer's; the contract is not.** A
   `(rc, row, err)` shape or a sibling function both satisfy "the error
   whole plus a typed not-found"; the fifteen test call sites follow it,
   and the route's two are its readers.
6. **No `web/src` change.** The standing law keeps the thrown `ApiError`
   whole and the views read it: the chip, the bare view and the loaders
   its message, the TUI its status, code, message and guidance. The
   server's distinction makes every copy exact with no client code. A
   retry word or control on the chip is returned (a full UI review's
   change).
7. **No `storage` and no `ingest` delta.** The reader is untouched and
   its letter already says "any other error flags nothing"; the ingest
   letter already rules the read's 503 on every route and its scenario
   names the attachment download. One law keeps one owner (hard rule 3);
   the letter that moves is the live read's own (`web-ui-reports`) and
   the reference's (`api-platform`).
8. **No design.md.** One route, one contract, no trade-off a design
   would weigh beyond these rulings.
9. **A18's cheap form is owed twice** (the chip inside the condition;
   the API reference's page), and the mount's notice only where the
   guard is on the base. A routed answer carries the SERVER's bytes,
   recorded by the Go cells on each side: the server's answer is proven
   by the cells on both trees, the pixels by one recipe.
10. **The like items are returned, not absorbed** (A16; the lane law: an
    item that outgrows its brief returns). The fold's text for items 1
    and 2 is this change's table verbatim.
11. **The docs letter does not name the read's answers** ("The handbook
    documents slow storage" names the upload's 429 alone): by the
    brief's own condition no docs page moves; the handbook's row is a
    micro's (returned, item 5). The API reference moves through the
    regenerated artifact, which the `api-platform` delta rules.

## Impact

- Spec deltas: `web-ui-reports` (MODIFIED "Missing attachments follow
  the registry": carried whole, two spans, four scenarios appended) and
  `api-platform` (ADDED "The API reference states an attachment read's
  answers"). Assembled from the root's letter at `cd7bd285` by
  `/home/tobias/.tmp-ci/read-failure-logs/build-deltas.py`
  (`--check --root`: rc 0, zero lost words).
- Pixels: the diff under `web/src` is empty; the server's data moves the
  chip's line inside the failure condition and the API reference's
  description: the UI review in the cheap form, two pairs (decision 9).
- THE WEB GATES AT THE LANDING (the zone touches `web/tests`):
  `bash scripts/token-lint.sh` and the LAW specs by file
  (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); the journey battery in the quiet window.
- No migration; no new series (the metered store already counts the
  read's error by class); no client code; one OpenAPI description, its
  artifact and the dated docs copy regenerated.
- THE CHANGELOG line is the landing's (the master's), never the lane's.
