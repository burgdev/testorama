# Design: fix-cold-read-503

Basis: ruling 12 of Dec 25; `add-cold-storage-tier` (its C5, C18 and C19);
`fix-attachment-read-failure-distinction` (the read's answer by cause). Copy:
DESIGN.md, "Style laws" (errors say what happened and what to do next; no em
dashes). Allure parity does not reach this: a generated report has no storage
behind it.

## 1. The defect, measured

A throwaway probe over `newColdIT`'s two roots, `main` `f09a18f2` (log
`/home/tobias/.tmp-ci/coldread-spec-logs/probe-base.out`; the probe is deleted).
A run's pack, its blob and a comment's file were moved to the cold root, then
each road was read with the root unset, unmounted (an empty directory) and
refusing (every request answers "permission denied"). The three gave the same
answers:

| Road | Root away | Cold root slow |
|---|---|---|
| the report mount's attachment, pack member and blob | 500 `internal`, 1 ERROR line | 503 `storage-slow`, `Retry-After: 2` |
| the API's result-scoped attachment stream | 500, 1 ERROR line | 503 `storage-slow` |
| `/files/{ref}`, pack member and blob | 500, 1 ERROR line | 503 `storage-slow` |
| the manual storage delete | 500, 1 ERROR line | 503 `storage-slow` |
| **a run file** (`artifacts/{id}`), pack member and blob | **404 `run-artifact-unavailable`**, no line | **404, the same** |
| **a comment's file** | **404 `comment-attachment-unavailable`**, no line | **404, the same** |

No row was flagged in any condition, and every read answered 200 again on the
healthy pair. So nothing is lost today either: only the answer is wrong.

## 2. The mechanism

- `readNamed` and `absent` (`internal/blobstore`) answer
  `storage.ErrColdUnavailable` when an object is in no root that could be asked
  and the cold root could not answer for it. `(*Reader).Get` and
  `readPackMember` flag on `storage.ErrNotFound` and `storage.ErrCorrupt` only,
  so nothing is flagged. This part is right and stays.
- When the cold root failed with an error of its own, `ErrColdUnavailable`
  wraps that error beside it. A slow cold S3 is therefore both
  `ErrColdUnavailable` and a `*storage.SlowError`.
- `(*Server).writeErr` knows the ingest's `APIError` and the storage's verdicts
  (`storage.IsVerdict`). `ErrColdUnavailable` is neither, so it falls to the
  default: the opaque 500, a correlation id, one ERROR line.
- `openAttachment` and `serveFileBytes` hand every error that is not a miss to
  that writer, so they need no change. `openAttachment` stops at a request
  that ended; `serveFileBytes` and `handleStorageDelete` do not, so there a
  caller who leaves reaches the writer (R2).
- `handleStorageDelete` asks the cold root twice: `coldPacksReachable` looks at
  the marker, only for a run with a cold pack, and then the root is listed, for
  every run. It hands either failure to the writer bare (R6). The probe measured
  a run with a cold pack; the listing's failure is read from the code.
- `handleCommentAttachment` and `(*ingest.Service).RunArtifactBody` answer their
  own 404 on **any** error of the open, so the writer never sees it. These are
  the like items that `fix-attachment-read-failure-distinction` returned to the
  master; no landed change took them.

## 3. The rulings, lot 1

**R1. One place classifies: the error writer.** `writeErr` gains one case for
`storage.ErrColdUnavailable`. Why: every road above already ends there, and a
later one gets the answer for free. No route tests for the cold root itself.

**R2. The order is: an `APIError`, the storage's verdicts, the cold root, the
500.** The verdicts come first because a slow cold S3 carries both kinds
(section 2) and must keep 503 `storage-slow` with its `Retry-After`: waiting
does cure it. A cause that is the caller's own ended request
(`context.Canceled`, `context.DeadlineExceeded`) is not the cold root's answer:
the case does not take it, it keeps today's default, and it does not use the
minute of R5. The storage never shows its own timeout as a context error, so
nothing else is let through.

**R3. The envelope.**

| Field | Value |
|---|---|
| status | 503 |
| `error` | `storage-cold-unavailable` |
| `message` | the cold storage that holds older files is not available right now; the request was not served |
| `guidance` | try again once it is back; if this lasts, tell whoever runs this Testorama: the cold storage is unset, not mounted or wrong |
| `Retry-After` | none |
| `Cache-Control` | `no-store`, no `ETag` (the writer's law for every error) |

- The message carries the whole fact because the app's attachment line shows
  the message alone, never the guidance. "That holds older files" explains the
  term to a reader who never heard it.
- It does not say "this file is safe". When the cold root is away, a read of
  an object that is in neither root gets the same answer (`absent` cannot tell
  the two apart), so the promise could be false. The docs row, which speaks of
  the outage and not of one file, keeps "Nothing is lost".
- "The request was not served" fits a read and the manual delete alike, as in
  the `storage-slow` message.
- The cause (a path, a bucket, the storage's own text) never reaches the
  answer. It goes to the log (R5).

**R4. No `Retry-After`.** Someone has to mount a disk or repair a setting. A
number of seconds would be invented, and a client that obeys it would knock
every two seconds for hours. The `storage-slow` answer keeps its header.

**R5. One ERROR line a minute, not one per read and not none.** A script
that reads 40 old files writes 40 lines today. But the boot and the nightly sweep log
the condition only at their own time, so a disk that drops out at noon would be
silent until the night. The writer therefore logs at ERROR, at most once a
minute per process, with the wrapped cause. ERROR because the boot's and the
sweep's lines for the same condition are ERROR. A caller who left is not this
condition (R2). The precedent for the minute is the ingest's `slowWarnState`.
The answer carries no correlation id: there is nothing to look up that this line
does not say.

**R6. The manual delete gives one answer for one condition.**
`coldPacksReachable` returns `ErrColdUnavailable` for an unset root and an
absent marker, but the bare error when the marker's look fails;
`handleStorageDelete` hands on the bare error when the cold root's listing
fails. Both wrap that error in `ErrColdUnavailable`, as `absent` does, so a
refusing root answers the 503 for a run with or without a cold pack, and a slow
one stays `storage-slow`. A failed listing of the hot root keeps its own answer.
Both roots are listed before anything is deleted, so nothing is deleted. A run
without a cold pack on an unset or unmounted root is deleted as today.

**R7. A miss stays a miss.** With the cold root there and its marker standing,
an object absent from both roots is still the 404 placeholder and is still
flagged. An error of the hot root is still the opaque 500.

**R8. No client code changes.** The attachment view (`AttachmentChip`) shows
"Failed to load attachment: " over the server's message, and offers Retry for
every status but 404 (the chip's `retryable`, handed to the preview as a prop);
its line stands in two templates, the inline preview's (`AttachmentPreview`,
the one the cells W1 and W2 read) and the chip's own for a download. So the
reader sees the line below and a Retry that works once the disk is back:

> Failed to load attachment: the cold storage that holds older files is not
> available right now; the request was not served

The embedded Allure report's notice shows its standing failed copy for any 503.

## 4. The rulings, lot 2

**R9. The two routes answer by cause**, by `openAttachment`'s table:

| The open's failure | The answer |
|---|---|
| `storage.ErrNotFound`, `storage.ErrCorrupt` | the route's own 404, byte-identical to today's |
| the request ended (the caller left) | nothing written, nothing logged at WARN or ERROR |
| anything else | the error writer: 503 `storage-cold-unavailable`, 503 `storage-slow`, or the opaque 500 |

This also ends the 404 for a slow storage on these routes, which the `ingest`
letter forbids already ("a read answers 503 `storage-slow`", on every route).

**R10. The run file's error reaches the server's writer whole.** Two traps for
the implementer. `(*ingest.Service).internalErr` answers a slow storage with
the **429** of a write, so the read's error must not pass through it. And a nil
`*APIError` returned as an `error` is not nil. The shape of the signature is
the implementer's.

**R11. What the reader sees.** A run file's row says the 503's words and offers
Retry, where today it says "pruned or missing" and offers none. A comment's
inline file still reads "(attachment missing)": `TorMarkdown` writes that for
every failure. That is a web copy change with its own UI review, returned in
section 7.

## 5. The acceptance

A4: what each cell pins and which mutant reds it. "Away" is each of unset,
unmounted and refusing. "Unchanged" means: no `missing_at` set on a blob or a
pack, every `place` as before, and the same bytes served with 200 once the root
is back.

### Lot 1

| Cell | Pins | Mutants that red it |
|---|---|---|
| S1, the reads | with the root away, the report mount, the API stream and `/files`, a pack member and a blob each, answer R3's envelope exactly: no `Retry-After`, `no-store`, no `ETag`; the ledger is unchanged | M1 the writer's case removed (500). M2 `absent` answering `ErrNotFound` for an unavailable root (404 and a flag) |
| S2, slow | a cold root answering `*storage.SlowError` keeps 503 `storage-slow` with `Retry-After` on S1's roads and on the manual delete | M3 the cold case placed before the verdicts |
| S3, the manual delete | with the root away, a run with a cold pack answers R3's envelope; with the marker standing and only the cold listing refused, a run with a cold pack and a run without one answer it too; no object leaves either root | M4 the wrap of the marker's look removed (500 when refusing). M4b the wrap of the cold listing removed (500) |
| S4, the log | three reads inside a minute write one ERROR line that carries the cause; a read after the minute writes one more | M5 a line per read. M6 no line. M7 one line for the life of the process |
| S5, no leak | the body holds neither the cold root's path nor the storage's own error text | M8 the cause appended to the message |
| S6, what is not cold | an object in neither root with the marker standing answers the placeholder 404 and is flagged; an error of the hot root answers the 500 with a correlation id | M9 the writer's default turned into the 503. M10 `absent` answering `ErrColdUnavailable` while the marker stands |
| S7, the caller left | a `/files` read and a manual delete whose request ends during the look at a healthy cold root write no cold storage line, and a real outage right after writes its line | M19 the exclusion removed |
| A1, the reference | the attachment stream's description names `storage-cold-unavailable` beside the placeholder and `storage-slow` | M11 the sentence dropped |
| W1, the app's line (unit) | the chip's line is exact under the 503's envelope, and Retry asks again and shows the file | M12 the line made a literal. M13 Retry hidden for a 503 |
| W2, the app's line (journey) | on the composed report, with the 503 staged: the line on arrival, exact, as an alert, and Retry visible; the answer withdrawn, Retry shows the file; the cell stages this 503 itself, whatever TOR_JOURNEY_ATTACHMENT_ANSWER says | M12, M13 |

`TestColdUnavailableIT` accepts any status but 200 and 404 today. S1 replaces
that assertion; its boot-line half stays.

### Lot 2

| Cell | Pins | Mutants that red it |
|---|---|---|
| L1, away | a run file (pack member and blob) and a comment's file answer R3's envelope; the ledger is unchanged | M14 either route's fold restored (404) |
| L2, slow | both answer 503 `storage-slow` with `Retry-After` | M14. M15 the run file's error passed through `internalErr` (429) |
| L3, gone or corrupt | both keep their own 404, byte-identical to today's | M16 the placeholder arm removed |
| L4, the caller left | the request ends during the open: nothing is written and nothing is logged at WARN or ERROR | M17 the departure sent to the writer |
| A2, the reference | both routes' descriptions name their 404 and the two 503s | M18 either sentence dropped |
| W3, the run file's row | under the 503 the row shows the line and Retry; under its 404 it shows the 404's words and no Retry | M12, M13. M20 Retry offered for a 404 |

### The evidence pair (A18, the cheap form, one per lot)

One committed recipe per lot shoots both sides on arrival, before it asserts.
The client is the same on both trees, so the staged answer differs, not the
build: the before is the base's recorded answer, the after is the tip's.

- Lot 1: `attachmentReadFailure.e2e.ts` with two more values of
  `TOR_JOURNEY_ATTACHMENT_ANSWER`, one for the base's 500 and one for the 503.
- Lot 2: the run file's row (W3), the 404 before and the 503 after.

Each lot also shoots the API reference entries it changes, before and after;
lot 1 adds the troubleshooting row.

## 6. The lots and their zones

The brief allows one lot if it fits ten files. Both parts together are thirteen
or fourteen, so there are two.

**Lot 1, ten files**: `internal/server/server.go` (`writeErr`, the envelope, the
minute), `internal/server/handlers.go` (`handleStorageDelete`,
`coldPacksReachable`), `internal/server/it_cold_test.go`,
`internal/server/openapi.go`,
`internal/server/openapi_test.go`, `api/openapi-v1.json` and
`docs-site/static/openapi-specs/2026-11-09.json` (both generated),
`docs-site/docs/self-hosting/troubleshooting.md`,
`web/tests/attachmentReadCopy.spec.ts`,
`web/tests/journey/attachmentReadFailure.e2e.ts`.

**Lot 2, nine files**, after lot 1 lands: `internal/server/routes_comments.go`
(`handleCommentAttachment`), `internal/ingest/globals.go` (`RunArtifactBody`),
`internal/server/routes_artifacts.go` (`handleRunArtifactBody`),
`internal/server/it_cold_test.go`, `internal/server/openapi.go`,
`internal/server/openapi_test.go`, the two generated files, and the journey
cell.

Read, never edited but for a mutant that is restored: `internal/blobstore`,
`internal/storage`, `web/src`. Neither change in flight
(`fix-touch-floors-rest`, `lane-workspaces-workz`) names these files.

## 7. Returned to the master

1. **`TorMarkdown` says "(attachment missing)" for every failed read** of a
   comment's file, an outage included. Web copy and perhaps a control: the full
   UI review.
2. **The offline export skips a file it cannot read** (`internal/offline`). An
   export made while the cold root is away lacks files and says nothing.
3. **`attachmentFromRegistry` (`internal/ingest`) treats any failed read-back as
   "no such file"**, so a result that arrives after its file links nothing if
   that file cannot be read. Hard to meet with cold storage (the file must be
   14 days older than its result).
4. **The docs' cold storage page** says such reads "answer an error". That stays
   true, so it is not in the zone; naming the 503 there is a micro.
5. **The space icon's read answers 404 "no such icon" for every failure**, a
   slow storage included, against the `ingest` letter. The tier never moves an
   icon, so it is not in lot 2.
