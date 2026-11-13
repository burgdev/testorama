# Proposal: fix-upload-dedup (identical re-uploads must not multiply results)

## Why (owner finding, verbatim — 2026-11-13)

> "I dont understand why I have so many retries, there should no be
> any retries, is there an upload bug which makes retires when I
> upload multiple times?"

## The evidence (the owner's run, queried)

- 2698 results from 2698 DISTINCT filenames in one run: every upload
  session of the same report directory landed all files as new rows
- One message_key repeats 2626 times — the boilerplate hash of
  "passed, no message": content-identical re-landings, not retries
- The remote-import path already dedupes (re-import → imported 0,
  deduped) — the direct upload path (CLI / POST batch) never got the
  law
- Symptom surface: same case × same run × many rows → everything
  renders as retries (Retries 8, matrix On/Off/On, history 12)

## The fix

### 1. The ingest law: identical file content within a run is skipped

A result file whose content hash (sha256) already landed in the SAME
testrun is parsed and SKIPPED (counted as deduped, like remote
import): no new result row, no blob re-write (the blob plane already
dedupes). Different content (a real retry or re-run: changed timing,
status, or message) lands normally. The upload response reports the
deduped count honestly.

### 2. The data repair: collapse the existing duplicates

A one-off reconcile (a server command or migration) collapses
content-identical result rows within each run: keep the earliest row
per (run, file-content identity), mark the rest deleted, recompute
the affected runs' aggregates/case reconcile. Idempotent, safe to
re-run; a dry-run mode prints what would collapse.

## Gates

- The repro: upload the same directory twice → second upload
  imports 0, deduped = file count; the run keeps ONE result set
- A real retry (same case, different content) still lands and still
  renders as a retry
- The repair on a copy of the owner's DB: 2698 → the true count;
  history shows 2 entries for the owner's case
