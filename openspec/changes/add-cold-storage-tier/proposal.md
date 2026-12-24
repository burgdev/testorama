# Proposal: add-cold-storage-tier

<change type="add" scope="internal/storage (the pair of roots), internal/blobstore (the place-aware reader, the door), internal/blobledger (the place), internal/ops (the tier pass, the sweeps over two roots, cold_after_days), internal/config (cold_url, cold_after_days), internal/db (00070), internal/server and internal/obs (wiring, the manual delete, the settings guard, the metrics label), the serve, job and doctor commands of both binaries, the docs">An optional second storage root, `TESTORAMA_STORAGE_COLD`. The nightly sweep moves a blob or a pack that nobody read for 14 days (`cold_after_days`) to it: copy, verify, record the place in the ledger, delete the hot copy. Readers find the object through the ledger; reports and downloads work as before, slower on a cold object. Deletion keeps its own ages. Without the setting nothing changes. Built on the access stamp of `add-access-aware-retention`.</change>

## Why

The owner's words (Dec 24, verbatim, the record
`_work/briefs/ruling-1224-speed-and-pr-flow.md`):

> is it possible to use a different bucket (cold storage) for older data? Can
> this be done automatically, like 3 steps, hot, cold, delete. Maybe also tag
> runs which should never be removed (e.g. releases)

The owner: "Only not accesed data should move to cold. E.g. blob not accessed
for 2 weeks .."

> Any cost/disadvantages in moving?

The tag of the first question is the pin; it landed with
`add-pin-to-cli-and-ui`. The third question is answered in design §7.

What the tree does today:

- One storage, one step: every retention layer ends in a delete (`RunGC`,
  `sweepBlobs`, `sweepPacks`), and failed raw stays on the fast disk for 180
  days whether or not anyone opens it.
- `blobs.stored_as` says whether a hash is a blob or a pack member, not which
  storage holds it. `raw_packs` has no such column.
- Every byte read goes through one seam, `internal/blobstore` (`Reader.Get`,
  `OpenRef`), so readers can be taught the second root in one place.
- `add-access-aware-retention` (approved, in implementation) records the last
  read of each blob and pack and states this change's contract in its §6.

## What Changes

- **The cold root** (design §2): `[storage] cold_url` /
  `TESTORAMA_STORAGE_COLD`, `fs://` or `s3://`, unset by default. It must be
  disjoint from the hot root. A marker object tells an empty or unmounted root
  from a lost object.
- **The cold rung** (design §3): `cold_after_days`, default 14, `0` = off, one
  global age for blobs and packs. The object's own last read decides. Pinned
  runs move too. Database rows, standalone raw files and space icons do not.
- **The move** (design §4): copy, verify by reading back, record, delete. The
  record comes before the delete; the brief had them the other way round, which
  leaves a moment with no readable copy.
- **The place** (design §5): `place` and `placed_at` on `blobs` and
  `raw_packs`, migration 00070. New writes go hot, also for content that is
  cold. A miss looks in the other root before it counts as a miss.
- **The sweep** (design §6): a tier pass of at most an hour before the object
  sweeps; the sweeps cover both roots, remove leftover copies and correct wrong
  places; the dry run reports what would move.
- **The docs** (design §9): the storage page's cold section with the bucket's
  own lifecycle rules as the operator's alternative, the configuration keys, a
  troubleshooting row.

## Impact

- **Order**: implemented after `add-access-aware-retention` lands. Both changes
  touch the ladder, sweep and pack letters of the storage spec. This one adds
  requirements beside them and does not restate them, so either may be archived
  first without erasing the other's text.
- **Specs**: storage, config, server-ops, docs.
- **API**: no new route and no changed shape. The gc job's summary gains keys.
- **Web**: nothing. The hot and cold split on the storage page is returned to
  the queue (`add-cold-usage-view`).
- **Migrations**: 00070, both engines, no data rewritten.
- **Risk**: this is the first code that deletes a hot object that is still in
  use. The guards are the order, the read-back, the second look, the disjoint
  check and the rule that a copy is deleted only while the other one is known
  to stand (cells K7 to K19).
- **Downgrade**: once objects have moved, an older binary cannot read them. The
  docs' "Leaving the tier" steps come first.
