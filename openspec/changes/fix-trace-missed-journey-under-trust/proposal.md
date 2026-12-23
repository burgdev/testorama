# Proposal: fix-trace-missed-journey-under-trust

<change type="fix" scope="web/tests/journey/awesome-trace-opener.e2e.ts, openspec/changes/fix-trace-missed-journey-under-trust">`main` `578e51dc` (the archive commit over the merge `155f60e2` of fix-storage-trust-registered-blobs): the ci run's tier-3 tail is RED on ONE cell of the journey battery, `web/tests/journey/awesome-trace-opener.e2e.ts`'s `trace-blocked-notice-missed` (`journey-trace#2: the API lists the trace attachment as missed`, received false; 559 cells green). The cell stages the OLD law: it deletes the trace attachment's blob file behind the ledger and expects the report's API to answer `missed: true` AT ONCE, the answer of the eager per-attachment probe the landed change removed. The landed law is the client's P0 ("Only verify lazily, e.g. a repair sweep or on read failure"): the report reads the ledger, never the store; a blob whose object vanished behind its row is shown PRESENT until a read answers not-found (and flags the row) or the sweep's verify flags it. This change re-cuts the cell to that law in three phases (the lazy truth, the read's 404 and flag, then missed), adds a second cell for the sweep's flag through the job's own door, and rules the product question the lazy truth raises. No product line moves: the zone is the one journey file and this change's folder.</change>

## Why

THE FACT (the ci's own words, `~/.tmp-ci/trace-missed-logs/the-ci-failure.txt`):
`awesome-trace-opener.e2e.ts` `trace-blocked-notice-missed: a trace
attachment pruned by retention (its blob absent: ...)`, the assertion
`journey-trace#2: the API lists the trace attachment as missed (its blob
absent from the store)`, `expect(trace?.missed).toBe(true)`, received
false. The cell's helper `ensureMissedTraceFixture` makes the run
`journey-trace#2`, moves the stored blob away under `.journey/` behind
the ledger, and reads the flag back "before the mount is first read (the
report snapshot computes `missed` at its build time)". That
parenthetical was the old law.

THE TWO LAWS:

- THE OLD LAW (from `add-trace-blocked-notice`, the cell's birth):
  `reports.Synthesizer.Build` probed every distinct attachment ref with
  one `s.blobs.Exists` per synthesis, so a blob file removed behind the
  ledger was `missed` at the next build. The client's "HEAD storm": HEAD
  ran at up to 20 times the PUT rate, most of it this probe
  (`~/.tmp-ci/trust-blobs-logs/user-report-1222-ingest-s3-churn.md`).
- THE LANDED LAW (`2026-12-23-fix-storage-trust-registered-blobs`):
  "Missing attachments follow the registry" (`web-ui-reports`): report
  synthesis marks an attachment missed from the blobs ledger and issues
  no storage request; "A registered-but-absent blob is flagged, never
  probed for" (`storage`): the ledger carries a per-row missing flag and
  is the only record of absence; a blob read through the server's store
  that answers not-found flags the row (`blobstore.Reader`), the GC sweep
  flags from the listing it already makes with one confirming probe
  (`ops.verifyBlobs`), and a landing clears. The client's words, verbatim:
  "Only verify lazily, e.g. a repair sweep or on read failure, instead of
  'presence is never trusted' on the hot path."

So the cell asserts the negation of the landed law: it asks the ledger
to know what only a probe could tell it. Under the landed tree the
fixture's row stands unflagged, the API answers `missed: false`, and the
cell is red for the right reason: the product did what the client asked.

WHAT THE CODE SAYS (read by the spec lane; every claim by symbol):

- THE API's FLAG: `server.handleResultAttachments` lists
  `reports.AttachmentsFor`, read from the memoized snapshot
  (`Synthesizer.SnapshotFor`); `reports.store.results` computes each
  attachment's `Missing` beside its row by one left join on the ledger
  (the landed design's truth table: a live reference with a flagged row,
  or a tombstoned reference with no row, is missed; a live reference with
  an unflagged row is not). No storage request.
- THE MEMO: `SnapshotFor` re-reads the stamp per fetch, and
  `reports.store.attStamp` folds the run's FLAGGED SET into it (the
  digest over the sorted hash and `missing_at` pairs), so a flag set or
  cleared after a cached build moves the stamp and the next fetch
  rebuilds. A flag set by ANOTHER PROCESS (the CLI's sweep) is seen at
  the server's next read: the stamp is a database read, never an
  in-process cache.
- THE READ THAT FLAGS: the server wraps its store once in
  `blobstore.NewReader` (`server.NewWithOptions`, outside the metered
  store) and builds the synthesizer over that store; `Reader.Get` on a
  blob key (`storage.BlobKeyParts`: `org/blobs/<hash>`) that answers
  `storage.ErrNotFound` runs `blobledger.FlagMissing` when the row is
  unflagged (one write per row between two clears; an unregistered key
  costs none), then lets the error flow on.
- THE PUBLIC DOOR FOR THE BYTES: the API's listing hands each
  attachment its viewer URL, `/testruns/{run}/report/awesome/data/attachments/{hash}`
  (`reports.AttachmentInfo.URL`: "the viewer URL the bytes stream
  from"), the mount's own attachment route (`server.serveAttachment`,
  through `serveAttachmentRow` when no content domain is configured)
  and the API's sibling
  `/api/v1/projects/{p}/testruns/{run}/results/{rid}/attachments/{hash}`
  (`server.handleResultDocumentAttachment`, the pairing checked against
  the listing, then the same `serveAttachment`). Both call
  `reports.Synthesizer.AttachmentLive`, the LIVE read (never the memo):
  `store.attachmentByHash` for the row, then `s.blobs.Get` on the
  attachment's ref, through the Reader. A gone blob answers
  `server.serveAttachmentMissing`: 404, `application/json`,
  `{"status":404,"error":"report-attachment-unavailable","message":"the
  attachment blob is pruned or missing from storage","guidance":"report
  data references it as a placeholder (missed); retention removed the
  underlying object"}`, `Cache-Control: no-store`. The flag is written
  BEFORE that 404 is sent: the read that answers not-found is the read
  that flags.
- THE SWEEP: `ops.RunGC` runs the guard projection, the retention
  ladder (`runRetentionPurge`), the orphan links, `sweepBlobs` (the
  mark-and-sweep delete with the re-check and the sweep's own
  confession) and then `verifyBlobs`: every live ledger row whose
  (org, hash) is absent from the listing the sweep already made, and
  whose `stored_at` predates the listing, is NOMINATED; one `Exists`
  under the delete throttle CONFIRMS; absent flags (`blobledger.FlagMissing`),
  present leaves it; a flag older than the sweep whose probe finds the
  object back is cleared (`blobledger.Landed`); a dry run counts and
  writes nothing. The summary (`ops.GCSummary`) carries
  `blobs_missing_flagged` and `blobs_flag_cleared`.
- THE SWEEP's DOORS: no HTTP route runs the job (the server's admin
  routes are keys, settings, audit, config reload and orgs; the
  `jobs` route under projects is the trackers'). The job is the spec-09
  registry's (`ops.Registry`, the `gc` job registered by
  `ops.DefaultDeps.RegisterDefaults`): the server schedules it daily,
  anchored at 02:00 (`TESTORAMA_GC_INTERVAL`, `TESTORAMA_GC_AT`; the
  journey recipe sets neither, so the journey world ALREADY lives under
  a nightly sweep), and the CLI runs it once:
  `testorama admin job run gc` (the legacy `job run gc` lands in the
  same `commands.full.jobRunExec`): `jobEnv` opens the DB and the store
  from the environment, `Registry.RunOnce` claims the DB lease, runs,
  records the audit row and the `job.finished` event, releases, and the
  process prints the summary as indented JSON on stdout (`job`,
  `outcome` of `ok`, `error`, `busy` or `skipped`, `blobs_missing_flagged`,
  ...). A skipped claim (another holder's live lease) prints
  `{"job":"gc","outcome":"skipped"}` and exits 0: the cell must read the
  JSON, never the exit code alone.
- THE REPAIR: `ingest` "Lone re-send of linked attachment bytes is a
  blob-plane noop": a lone re-send of an attachment whose bytes are
  linked in the testrun and whose ledger row is flagged reports noop,
  writes no raw copy and no registry row, writes the blob ONCE and
  clears the flag (`TestP6LoneResendOfFlaggedBytesRepairs`). The
  results upload accepts a batch on a finished run (`ingest.Service.process`
  refuses only a CLOSED testrun, the 409 `testrun-closed`; the fixture's
  run is finished by its explicit finish, never closed).
- THE JOURNEY WORLD (`justfile` `_journey-serve`): the server is the
  tree's own binary, `.journey/testorama` built from `./cmd/testorama`
  (the same binary that carries `admin job run gc`), run with
  `TESTORAMA_DB=sqlite://.journey/testorama.db`,
  `TESTORAMA_STORAGE=fs://.journey/data`,
  `TESTORAMA_CONFIG_DIR=<root>/.journey/conf`, `TESTORAMA_AUTH=none`;
  `.journey/` is kept across runs by design ("data kept") and
  `just journey-clean` unmakes it. The battery is serial, one worker.
  The fixture's bytes are stable across runs (`storedZip`: a fixed DOS
  stamp keeps the hash), so the fixture's hash is the same on every run.
- THE DATA FILES' FRESHNESS: `server.serveSynthesized` answers a
  FINISHED run's data files `private, max-age=300` (a live run's
  `no-cache`): a reader's reload inside five minutes may read the
  browser's cached `missed: false` after a flag; a hard reload
  revalidates.

## The law that stands (the brief's 1)

The landed one. The cell is re-cut to it; the product is NOT bent back
to eager probing. The letters: `storage` "A registered-but-absent blob
is flagged, never probed for" ("A blob read through the server's store
that answers not-found for a key whose row is unflagged SHALL flag the
row"; "The GC sweep SHALL verify registered rows from the listing it
already made"; "The flag SHALL be cleared only by a landing or a
confirmed return") and `web-ui-reports` "Missing attachments follow the
registry" (its scenario "An object removed behind the ledger's back":
"the data files still list the attachment until a read or the sweep
flags the row, and the live read answers not-streamed from the first
attempt"). The landed design's R1 states the window and its bound: "at
most one GC interval without a reader, the first read with one."

## What changes

### The re-cut cell (the brief's 2): `trace-blocked-notice-missed`

The fixture (`journey-trace#2`) keeps its ref, its bytes and its making
(one failed result, the trace-typed zip of this fixture's own bytes, the
explicit finish). What changes is the STATE it stages and the order the
cell reads it:

- THE STAGING reaches "the blob's file absent from the store, the
  ledger's row unflagged" through the public doors (the grown-scratch
  law, below): the make on a fresh world; on a kept world, when the API
  lists the attachment missed (an earlier run's read or sweep flagged
  it), the lone re-send of the attachment's own bytes to the fixture's
  run repairs it (the file reports noop, the blob is written once, the
  flag cleared), read back (the store holds the file again, the API
  lists it not missed); then the file is moved away under `.journey/`
  as today, read back (the store empty).
- (a) THE LAZY TRUTH, asserted before any flag: `storedBlobPaths(hash)`
  is empty AND the API lists the attachment `missed: false`. This is
  the law's own edge made visible: the ledger says present because
  nothing has told it otherwise.
- (b) THE FIRST LAWFUL FLAG, the read: ONE request for the attachment's
  bytes through the public door, to the viewer URL the API's own
  listing hands out (`AttachmentInfo.URL`), made by the cell's request
  context (`page.request`), never by the page. It answers 404 with the
  `report-attachment-unavailable` envelope (the storage's not-found),
  and the row is flagged by that read.
- (c) The API now lists the attachment `missed: true` (the memo's stamp
  moved), and the cell's notice and disable assertions follow EXACTLY as
  today: the mount's vendored row marks the attachment missed and
  disables its download, the trace action reaches the notice with its
  no-download copy (the missed title and text, the command and the
  primary hidden, Close alone focused, described by the text alone),
  Escape returns the focus, Close closes, no download.

Why the read is the cell's own request and not the page's: the fetch
guard (`collectFetchFailures`) counts every HTTP 400 or more a page
makes, and this 404 is the designed answer (a page-made read reds the
cell at `clean`); and the vendored download does not read the status
(the product question, below): a page-made read would save the 404's
body as a file, the queued item's behaviour, not this cell's to stage.
The mount is opened for the first time in phase (c), so no data file of
the fixture was cached by the page before the flag.

### The second cell: `trace-blocked-notice-sweep`

The same staging (the shared helper; the cell runs alone too), then the
GC's verify through the job's own door: the journey world's binary
(`<root>/.journey/testorama admin job run gc`) run by the cell with the
journey recipe's three variables (`TESTORAMA_DB`,
`TESTORAMA_STORAGE`, `TESTORAMA_CONFIG_DIR`) and the repository root as
its working directory; the cell waits on the process's exit (never a
fixed time), parses stdout as JSON, and asserts: `outcome` is `ok`
(never `skipped`), `blobs_missing_flagged` is at least one, the API
lists the fixture's attachment `missed: true`, and the mount's vendored
row marks it missed with its download disabled. The notice's copy is not
re-walked: one behaviour, one pin (the first cell owns the notice); the
row is the screen's proof that the sweep's flag reaches the reader.

The count is "at least one", not "exactly one": the fixture is the only
blob the battery removes behind the ledger's back (grep of
`web/tests/journey/` for the store: this file alone), so a fresh world
counts exactly one; a kept world may carry rows an operator or an
earlier world flagged, and the API's listing, not the count, names the
fixture's row. The mutant (the sweep's flag removed) reds both legs:
the count falls to none and the API still lists the attachment present.

The sweep's blast radius, stated: `admin job run gc` is the WHOLE job
over the journey world (the ladder, the orphan links, the blob sweep,
the verify). On a fresh CI world it purges nothing (every TTL keys on a
server-written timestamp the API cannot backdate: `testruns.created_at`,
`attachments.stored_at`, a purge intent's `hidden_at`; none is past the
ladder's shortest window, seven days) and deletes no blob (every blob
has a live reference, none is past the grace window).
On a kept world older than a window it prunes exactly what the world's
own 02:00 pass prunes nightly (the server's in-process schedule is on:
the recipe disables it nowhere); the mass-deletion guard refuses, with
the confirm token in the summary, rather than delete more than half the
org's runs. `just journey-clean` is the remedy when a kept world's
fixture dies of it, and the cell's failure message names it.

## The product question (the brief's 3), ruled

THE QUESTION: a blob removed behind the ledger (an S3 lifecycle rule,
an operator) is shown PRESENT until a read or the sweep. Acceptable to
a reader?

THE RULING: yes, as the client ruled for the hot path, with the bounds
below made explicit; the product is not changed by this change.

1. THE WINDOW AND ITS BOUNDS. With a reader: the first read of the
   bytes flags the row, and the next render shows missed. With no
   reader: the sweep flags within one GC interval (daily by default
   where the schedule runs; the operator's cadence where only the CLI
   does). Under the old law a narrower window of the same kind stood
   (the memo's standing PRUNED-BLOB CAVEAT: a prune after a cached
   build stayed present until the stamp next moved); the landed law
   widens it to "until a read or the sweep", by the client's ask.
2. THE HARM FOUND, precisely. In the window the vendored row offers the
   trace action and an ENABLED download (the data files say present).
   The trace action reaches the notice with its STANDING copy ("To view
   the trace, download the file, then open it with Playwright's trace
   viewer") and its "Download trace" button. The download (the vendored
   bundle's own: `fetch("data/attachments/<hash><ext>?attachment")`
   then `blob()` with no status read) receives the server's honest 404,
   makes a blob of its JSON body and saves it as the attachment's file:
   the reader gets a file that is not the trace and NO message. The
   notice's copy ("download the file, then open it") is then false for
   this reader, and nothing on the screen says so. THE COPY IS HONEST
   ON THE SERVER AND UNREACHABLE IN THE MOUNT: the 404's message ("the
   attachment blob is pruned or missing from storage") and guidance are
   true (the guidance's cause is imprecise for a lifecycle rule or an
   operator, the copy item already queued); the SPA's own surfaces read
   it (the API client's `apiBlob` throws the server's message and the
   bare attachment view shows it as an alert); the vendored download
   discards it.
3. THE MITIGATION IN THE LANDED LAW, and its exact bound. The read
   flags the row before the 404 leaves the server; the next render shows
   the missed row (the marker, the DISABLED download) and the notice's
   no-download copy ("This trace is no longer on the instance ... there
   is no file to download or open"). "Next render" is bounded by the
   data files' freshness: a FINISHED run's data files are served
   `private, max-age=300`, so a reload within five minutes may still
   show the present row from the browser's cache (a hard reload
   revalidates; a live run turns at once); after it the row is missed.
   A second click inside the cache window downloads the 404's body
   again and writes nothing more (the flag is set once between clears).
4. WHAT THIS CHANGE DOES ABOUT IT: nothing in the product (the brief's
   ruling: a product change is out of this change). The cell pins the
   law, not the harm: it asserts the lazy truth at the API and the
   store, makes the read by its own request context, and asserts the
   missed render; it does NOT stage the vendored download's silent file
   (a pin of a defect belongs to the change that fixes it, as its red).

NAMED FOR THE QUEUE (product behaviour; each its own change, A16):

- Q1 "A failed attachment download in the mount tells the reader the
  attachment is gone, instead of saving the 404's body as the file":
  the shell's boot slot already wraps the mount (the open guard, the
  notice); a shell-side `fetch` wrapper for `data/attachments/` that
  rejects a non-2xx would stop the vendored download from arming a file
  (its `blob()` never runs), and the notice (or a toast) could carry
  the missed copy after a failed download, re-reading the row the read
  just flagged. It moves a pixel and a control: the full UI review is
  owed. Until it lands, the harm is bounded as in 2 and 3.
- Q2 The copy's cause: the notice's missed text ("pruned from this
  instance by retention") and the 404's guidance ("retention removed the
  underlying object") for a blob removed by a lifecycle rule or an
  operator. ALREADY queued by the landed change ("the copy's precision
  is a micro item"); this change adds the 404 envelope's guidance to
  that item's list (the same class).
- Q3 The operator's door to verify or flag a hash by hand: ALREADY
  queued by the landed change ("An operator command to flag a hash for
  re-store by hand").

A FINDING, not queued: the finished run's five-minute data freshness
delays the "next render" after a flag. It is the serving/caching policy's
standing bound (the review-F6 deviation: a short freshness window for a
frozen run), and narrowing it trades a round trip per data file for a
sooner honest row; the owner may queue it if the client asks.

## The acceptance (the brief's 4)

GREEN ON THE LANDED TREE: the file alone (`awesome-trace-opener.e2e.ts`),
run twice on ONE world: the first run makes the fixture and walks the
read's flag; the second finds the row flagged (the first run's read and
the sweep) and walks the repair, the prune and both flags again. Then
the whole battery is the master's committed-tree check.

RED ON THE PRE-LANDING LAW's TREE: not run, and said so. The journey
world is ONE server binary built from ONE tree by the recipe; the
pre-landing tree would need a second world built from the old commit
(the web build, the server, the seed) for a red that is already known
by construction: phase (a) asserts the negation of the old probe, so
the re-cut cell is red there exactly as the old cell is red on the
landed tree (the CI's own record is the A/B's other half: the old cell
green before the merge, red after). The master may order the second
world; this lane builds none. What stands in its place: the eager probe
restored is mutant MG5 below, whose unit pin `TestP7SynthesisMakesNoStorageCall`
holds it red on the landed tree.

THE MUTANTS, each with the pin that reds (A4). The TS mutants are the
implementer's to run and record (a byte-recorded edit, the red, the
restore); the Go mutants MG1 and MG2 (the brief's two) are the
implementer's against the journey, a scratch edit, `.journey/testorama`
rebuilt from it, the world restarted by its own recipe, the red, the
restore, the clean binary rebuilt and the final green run LAST; MG3 to
MG5 are the reviewers' by mutation (A9) and are held red at the unit
level by the landed change's own pins.

| the mutant | the pin that reds | the unit pin of the law it breaks |
|---|---|---|
| MJ1 the prune skipped (the move not executed) | phase (a), the store's read (the file is still there); phase (b) would answer 200 | none (the fixture's own staging; the store's read is the pin) |
| MJ2 the repair skipped on a flagged world (the re-send not sent) | the staging's read-back: the API still lists the attachment missed; phase (a) reds the same way | `TestP6LoneResendOfFlaggedBytesRepairs` |
| MG1 the reader's not-found flag removed (`blobstore.Reader`: the `ErrNotFound` leg dropped, or `flag` never writing) | phase (b) still answers 404; phase (c): the API lists the attachment present | `TestReaderNotFoundFlagsOnce`, `TestP10LiveReadFlagsOnceAndTheNextBuildMisses` |
| MG2 the sweep's flag removed (`ops.verifyBlobs`: the `FlagMissing` call dropped, or the nomination skipped) | the sweep cell: the summary counts none; the API lists the attachment present | `TestP12VerifyPhase` |
| MG3 the memo's flagged-set input removed (`reports.store.attStamp` answering a constant) | phase (c): the API still lists the attachment present | `TestP9MemoFollowsTheFlag` |
| MG4 the landing's clear removed (`blobledger.Landed` no longer clearing) | the kept-world staging's read-back: the API still lists the attachment missed after the re-send | `TestP6LoneResendOfFlaggedBytesRepairs` |
| MG5 the eager per-attachment probe restored (`reports.Synthesizer.Build` probing the store) | phase (a): the API lists the attachment missed at once (the old law) | `TestP7SynthesisMakesNoStorageCall`, `TestPrunedAttachmentDegrades` |

The brief's "the blob file restored (phase (a) reds)" is MJ1 read from
its other side: the prune undone leaves the file in the store, and
phase (a)'s store read reds; its second red is phase (b)'s status.

## The zone (the brief's 5)

`web/tests/journey/awesome-trace-opener.e2e.ts` alone: its header's
fixture note (the `journey-trace#2` entry and the mutants list),
`resultAttachments` (its comment, and `hash` and `url` read from the
listing), the staging helper (the reworked `ensureMissedTraceFixture`),
the re-cut cell (its title, its doc comment, its phases) and the new
sweep cell; and this change's folder. No Go file, no `web/src`, no
justfile, no script: an empty diff there is the proof. If the
implementer finds a Go change necessary (a CLI flag the cell needs, a
route), the item RETURNS to the queue by name and the cell is re-cut
alone: the Go pins above already hold the law.

## Rulings (numbered; each with its why)

1. The law that stands is the landed one; the cell is re-cut, the
   product is not bent back. Why: the client's P0, landed and archived;
   the cell's assertion was the old probe's.
2. Phase (b) is ONE request by the cell's request context to the URL
   the API hands out. Why: the listing's `url` IS the report's
   attachment download (the vendored row's own door); a page-made read
   reds the fetch guard with the designed 404 and would stage the
   vendored download's silent file, which is Q1's to fix, not this
   cell's to pin.
3. The sweep is a SECOND cell, not a third phase. Why: its mutant is
   another code path (`verifyBlobs`, not `Reader`), its door is another
   process, its failure has its own remedy (`outcome` skipped, the
   guard's refusal, a kept world pruned); one cell per red.
4. The sweep's door is the CLI `admin job run gc`, run by the cell with
   the recipe's own environment. Why: no HTTP route exists for the job;
   the CLI is the spec-09 registry's first-class door and the journey
   world's own binary carries it; the server's own schedule (nightly)
   already sweeps a kept world, so the cell adds no new class of
   mutation.
5. The sweep's count is "at least one" and the API names the row. Why:
   a kept world may carry flagged rows of its own; the fixture's row is
   named precisely by the listing, and the mutant reds both legs.
6. The staging reaches its state through the public doors: repair by
   the lone re-send, prune by the move. Why: the journey law ("A
   journey states its own preconditions": every cell passes on a clean
   seed and on a grown one); the fixture stays idempotent by ref (no run
   accumulates, the listing windows stay put); the repair is itself the
   landed law's third leg ("A landing clears the flag"), seen through
   the ingest; a DB write or a Go hook would break the zone.
7. The notice's copy is not re-walked in the sweep cell. Why: one
   behaviour, one pin; the data flag is one, the render is one.
8. The mount is opened only after the flag. Why: phase (a) is the API's
   and the store's truth; a mount opened before the flag would cache the
   present data file for five minutes and phase (c) would read the
   cache, not the server (the freshness policy's bound, stated above).
9. The pre-landing red is not run. Why: a second world for a red known
   by construction; MG5 and its unit pin stand in its place; the
   master orders the A/B if it is wanted.
10. No design.md is owed. Why: one file's re-cut, two cells, no seam
    and no migration; the code reading by symbol, the pins and their
    mutants and the rulings with their whys are all in this proposal,
    which is what the design would repeat (A4: a design of 400 lines or
    fewer WHEN one is owed). The precedent is the same class of change,
    a journey re-cut after a landing red in the tier-3 tail:
    `2026-12-22-fix-viewer-cookie-journey-world` shipped a proposal,
    tasks and its `journey-battery` delta alone, and was approved.
11. The delta sits under `journey-battery` alone: "A stale journey is
    brought to the product's truth" (the cell is exactly that: the
    `missed` flag's source moved from a probe to the ledger) and "A
    journey states its own preconditions" (the fixture's state is now a
    ledger flag the setup must reach through the public doors). Why not
    `web-ui-reports`: its letter "Missing attachments follow the
    registry" already states the law the cell pins, and the notice's
    missed leg ("its file pruned") is the queued copy item's phrase,
    not this change's to edit. `test-strategy`'s "A gate or a
    security-critical oracle is proven red under a named mutant" is
    honoured by the table, not modified.
12. The cell's title and doc comment say "removed behind the ledger",
    not "pruned by retention". Why: the fixture models the lazy state
    (a live reference, its object gone), which retention produces only
    once the sweep drops the row; a title that names another state is
    the next stale journey.

## Not this change

- The product (the reader's copy on a failed download, the copy's
  cause, the operator's door, the data freshness): Q1 to Q3 and the
  finding, above.
- The true retention path in the journey (a tombstoned reference whose
  row the sweep dropped): it needs a run older than the ladder, which
  the API cannot backdate; the landed change's P8 pins the truth table's
  five rows at the unit level.
- The old fixture's `.journey/moved-blobs/` copies: the repair re-lands
  the blob and the prune moves it over the earlier copy (a rename
  replaces); `just journey-clean` removes the directory with the world.

## Impact

- Spec deltas: `journey-battery` ("A stale journey is brought to the
  product's truth" and "A journey states its own preconditions"
  MODIFIED, one scenario and two appended). No product letter moves.
- Pixels: none; no `web/src` file; the mount's answers are the landed
  tree's. The UI review is the code review alone (A18: the empty diff
  under `web/src`). THE WEB GATES AT THE LANDING: the change touches
  `web/` (a journey file), so the committed-tree check runs
  `bash scripts/token-lint.sh` and the LAW specs by file, and the journey
  battery in the quiet window.
- The journey world after the two cells: the fixture's row flagged, its
  file absent (as the old cell left it, plus the flag); the next run's
  staging repairs it.
