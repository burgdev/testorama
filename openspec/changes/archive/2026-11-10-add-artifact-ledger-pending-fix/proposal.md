# Add artifact ledger PENDING-rewrite fix (the hash='' over-hold)

## Why

The analytics-foundations change ledgered a verified-real storage bug
(archived record: `openspec/changes/archive/2026-11-09-add-analytics-foundations/`
— proposal.md delivery summary, "the ledgered follow-ups", and the
tasks.md S6 tick). This change is that carried-forward fix, with the
recorded evidence verbatim:

> **the hash='' over-hold** — BLOCKED in this change, carried forward
> with evidence: the blobs-ledger refcount over-holds when a
> run_artifacts attachment row is rewritten with hash='' (the
> real-hash → PENDING transition skips the superseded ref handback —
> internal/ingest/globals.go:358-367, the guard
> `hash != "" && prevHash != hash`; reachable via a globals-file
> replace whose attachment bytes are not in the same batch; the
> existing ledger exactness test covers only identical and changed
> bytes, not this transition). One guard restructure fixes it — in
> internal/ingest, outside this change's zone. It rides the next
> ingest/storage lane with this wording, never silently dropped.

And from the tasks.md S6 tick:

> hash='' over-hold: VERIFIED REAL, BLOCKED in this change — the
> blobs-ledger refcount over-holds when a run_artifacts attachment
> row is rewritten with hash='' (real-hash -> PENDING transition;
> the guard `hash != "" && prevHash != hash` skips the superseded
> ref handback — internal/ingest/globals.go:358-367,
> writeRunArtifactRow; reachable via a globals-file replace whose
> attachment bytes are not in the same batch; unpinned by
> TestAddRunArtifactLedgerExactness which covers only identical and
> changed bytes). The fix is one guard restructure in
> internal/ingest — OUTSIDE this change's zone; carried forward with
> this evidence, never silently dropped

## The bug (mechanics)

`writeRunArtifactRow` (internal/ingest/globals.go) reads the row's
previous hash BEFORE the identity upsert and reconciles the blobs
ledger only under the guard
`kind == attachment && hash != "" && prevHash != hash`:

- new ref (prevHash = "") → +1 on the new hash
- changed bytes (both real, different) → +1 new, −1 superseded
- identical bytes → no move (exact)

A re-uploaded CHANGED `*-globals.json` that re-declares an attachment
whose bytes are NOT in the same batch rewrites the row with hash=''
(PENDING — the late-attachment discipline). The `hash != ""` clause
makes the whole guard false, so the superseded real hash's +1 is
never handed back — the row no longer references those bytes, but
the ledger still counts a ref: the blob is never GC-able. Even when
the post-commit resolve heals the row (registry or later batch —
which bumps the healed hash), the leaked ref persists, so the count
sits at refs+1 forever.

## The fix

Restructure the guard to fire on ANY hash-state change of the ref
row (`prevHash != hash`), with the two ledger moves split:

- bump only when `hash != ""` (the new state names bytes)
- hand the superseded ref back whenever `prevHash != ""` — including
  the real-hash → PENDING rewrite. PENDING is 'unknown bytes', NOT
  'no bytes': the row no longer references the old hash, so its ref
  must come back; the post-commit resolve then bumps whatever hash
  it later heals to (same hash → count returns to exact 1; different
  or never-arriving bytes → old hash drains to 0, honestly GC-able).

Unchanged semantics: identical bytes (prevHash == hash) never move
the count; a PENDING → PENDING rewrite (both "") moves nothing; a
PENDING → real rewrite bumps once. The API/CLI lane
(`AddRunArtifact`) always carries real bytes (400 otherwise), so the
hash='' rewrite is reachable only through the batch ingest lane.

## Zone (strict)

internal/ingest/globals.go + its tests
(internal/ingest/globals_test.go) + this change dir. NEVER touches:
internal/orgs, internal/server routes (the orgs lane runs there
NOW), internal/db migrations, web/**, examples/**.

## Pin

The PENDING-rewrite ledger-exactness case, end-to-end on the batch
lane: a resolved attachment row rewritten PENDING by a changed
globals file (bytes not in the batch) hands the superseded ref back
immediately (count 0, row honestly pending when the bytes never
existed), and when the post-commit resolve heals the row from the
earlier batch's registry the count returns to EXACT 1 — not 2 (the
pre-fix over-hold), not 0.

## Gates

`go test ./internal/ingest/ -count=1 -race`,
`go test ./internal/server/ -run 'Artifact|Upload' -count=1`,
`go build ./...` (TMPDIR on /home per the lane law).
