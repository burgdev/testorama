# Proposal: fix-cold-read-503

<change type="fix" scope="lot 1: internal/server (the error writer, the manual delete's two looks, the OpenAPI text), the docs' troubleshooting row, the web's pins; lot 2: the comment file's and the run file's reads">A request that needs the cold storage while it is away answers a 503 of its own, `storage-cold-unavailable`, which says so in plain words. Today it answers the opaque 500 and writes one ERROR line per read; two routes answer "pruned or missing" instead. Nothing is flagged and nothing is changed, as today. A slow cold S3 keeps its 503 `storage-slow`. No client code changes.</change>

## Why

The owner's ruling 12 of Dec 25 (`_work/briefs/owner-decisions-opus-1225.md`,
"A clear error when cold storage is away"), verbatim:

> **Decision:** when an old file cannot be read because the cold disk is offline, should the user get a "temporarily unavailable" answer (503) instead of a general error (500)?

> **Recommendation: queue it as the first change after alpha.8.** Only those who enable cold storage can meet it, and an unreachable cold disk does not mark files as lost.

The review of `add-cold-storage-tier` (its D2), verbatim:

> **The status of a cold read with the root away is the opaque 500** and one ERROR line per read. That follows the read-failure law on `main` ("any other error"), and the docs row says 500. A cold S3 that times out keeps its 503 with Retry-After: the `SlowError` stays wrapped (read, not run). A 503 of its own would be kinder; a separate change.

The master's brief, verbatim:

> the defect (a cold read: a read of an object whose place is `cold` while the cold root is unset, unmounted or wrong; it answers the opaque 500 today, with one ERROR line per read; the cure is a 503 of its own that says the cold storage is away, flags nothing and loses nothing; a slow cold S3 keeps its 503 `storage-slow`)

Measured on `main` `f09a18f2` with a throwaway probe (design, section 1): the
report's attachment, the API's attachment stream, `/files` and the manual
storage delete answer the 500. **A run file and a comment's file answer 404
"pruned or missing from storage"**, which is false: the bytes are served again
once the disk is back.

## What Changes

- **Lot 1, the answer.** The one error writer gives
  `storage.ErrColdUnavailable` its own 503. The per-read ERROR line becomes one
  line a minute, and a caller who leaves is not logged as an outage. The manual
  delete gives the same answer when the cold root refuses the look at its marker
  or its listing. The API reference and the troubleshooting row name it.
- **Lot 2, the two routes that never reach the writer.** The comment file's
  read and the run file's read answer by cause, by the law the report's
  attachment read has had since `fix-attachment-read-failure-distinction`.

Lot 2 goes beyond the brief's words ("it answers the opaque 500 today"). It is
here because ruling 12 speaks of "an old file", and these are old files. The
spec review kept it (round 1). Its letter is a requirement of its own.

## Impact

- **Specs**: `storage` (two requirements added, one per lot),
  `web-ui-reports`, `api-platform` and `docs` (one modified each, lot 1).
- **The client's contract: MODIFIED on the wire, in one answer.** Status 500
  `internal` becomes 503 `storage-cold-unavailable`, without a correlation id
  and without `Retry-After`. Lot 2 changes the 404 of a file that is not gone
  into a 503. **No client code changes**: the app, the TUI and the CLI show the
  server's own message.
- **UI review**: the diff under `web/src` is empty, but the line a reader sees
  changes, so each lot owes the cheap form (A18).
- No migration, no route, no setting.
