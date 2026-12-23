# journey-battery Specification (delta)

## MODIFIED Requirements

### Requirement: A stale journey is brought to the product's truth

A journey that fails because the product's contract moved SHALL be
rewritten to the product's current truth (a selector, an accessible
name, a storage key, a control's state) and shown green, and the
rewrite SHALL cite the source line that holds the new truth.

#### Scenario: The badge's accessible name changed
- **WHEN** the nav item's aria-label reads `Test runs, 1 new test run`
- **THEN** the journey asserts that spelling, citing the store line
  that builds it

#### Scenario: A width moved from local storage to preferences
- **WHEN** the report's tree width is stored as a preference
- **THEN** the journey asserts the width through the preference or
  through the reload, never through the retired key

#### Scenario: A dialog's markup changed
- **WHEN** the hide confirmation no longer carries the journey's
  selector
- **THEN** the journey locates the dialog by its current contract, and
  still proves the hide and the unhide

#### Scenario: The missed flag's truth is the ledger's, never a probe
- **WHEN** the journey `awesome-trace-opener.e2e.ts` stages its missed
  trace fixture (the run `journey-trace#2`: one failed result carrying
  a trace-typed zip at or above the pack ceiling — a standalone blob under
  the default world (`limits.pack_ceiling_kb`, 64 KiB; below it the zip
  would be a member of its batch's pack, with no file to remove), the
  staging pinning that size against the knob so a later ceiling change
  reds there naming it — and the explicit finish) and the blob's file is
  removed
  from the journey store behind the ledger, an object removed from
  storage without the ledger knowing it, the state the `web-ui-reports`
  requirement "Missing attachments follow the registry" and the
  `storage` requirement "A registered-but-absent blob is flagged, never
  probed for" state (`fix-storage-trust-registered-blobs`: the report
  reads the ledger and the eager per-attachment probe is gone)
- **THEN** the cell `trace-blocked-notice-missed` is re-cut to that truth
  in three phases, each read back before the next: (a) THE LAZY TRUTH,
  the store holds no file for the hash and the API lists the attachment
  not missed (the ledger's row stands unflagged); (b) THE FIRST LAWFUL
  FLAG, the read: one request for the attachment's bytes, to the viewer
  URL the API's own listing hands out, made by the cell's request
  context and never by the page (the fetch guard would count the
  designed 404, and the vendored download saves a 404's body as the
  file), answers 404 `report-attachment-unavailable` (the storage's
  not-found); (c) the API now lists the attachment missed, and the
  mount's vendored row marks it missed and disables its download, the
  notice reads its no-download copy, and every assertion of the
  standing cell holds as before; with the reader's not-found flag
  removed (`blobstore.Reader`) the read still answers 404 and phase (c)
  reds; with the memo's flagged-set input removed (`store.attStamp`)
  phase (c) reds the same way; with the eager per-attachment probe
  restored phase (a) reds (the old law: the CI's red on the landed
  tree); with the prune skipped phase (a) reds on the store's read and
  phase (b) on the status (200, the bytes) (each red)

#### Scenario: The sweep flags the row through its own door
- **WHEN** a second cell of the same file stages the same state (the
  file removed behind the ledger, the row unflagged) and calls the GC's
  verify through the job's own door, the journey world's own binary
  under the journey recipe's environment, `admin job run gc` (the server
  offers no route for it: the job is the registry's, called by the CLI
  or by the server's own daily schedule), reading the run's summary
  from the process's output
- **THEN** the job ran (its outcome is `ok`, never `skipped`: a
  skipped claim is a red, never a pass), the summary counts at least
  one row flagged missing (`blobs_missing_flagged`), the API lists the
  fixture's attachment missed, and the mount's vendored row marks it
  missed and disables its download; the cell waits on the process's
  exit, never a fixed time, and gives itself the sweep's own duration;
  with the sweep's flag removed (`verifyBlobs`) the summary counts none
  and the API still lists the attachment present (red); and the sweep is
  the world's own nightly pass called by name: a kept scratch older
  than the ladder's shortest TTL or grace window is pruned as its own
  02:00 pass prunes it, and `just journey-clean` is the remedy when a
  fixture dies of it

#### Scenario: A packed attachment is missed from its tombstone through the ladder's own door
- **WHEN** a third cell of the same file stages the packed world's own
  truth (openspec add-ingest-batch-packs, ruling 8): a run
  `journey-trace#3` in its own project `journey-trace-pack`, one failed
  result carrying a SMALL trace-typed zip — below the pack ceiling, a
  member of its batch's pack, read back so (no blob file for its hash,
  one pack object under the run's `packs/` prefix carrying the pack's
  magic) — the API's listing read before any tombstone (not missed; the
  read builds the report's memoized snapshot, the reader's common case),
  then the attachment tombstoned through the retention ladder's own
  door: the project's settings file in the journey config dir giving it
  a one-byte ceiling (`storage.quota_bytes`), and `admin job run quota`,
  the journey world's own binary under the recipe's environment, awaited
  on its exit
- **THEN** the job exits zero with its sweep not refused, the listing
  after the door says `missed` with no read of the bytes and no GC run
  between the two listings, and the mount's vendored row marks the
  attachment missed and disables its download; with the tombstone rule
  removed (`reports.store`'s truth table) the listing after the door
  says present (red); with the run's tombstones dropped from the memo's
  stamp (`reports.store.attStamp`) the listing after the door says
  present, the cached snapshot's word (red); on a kept scratch the
  tombstone stands (no door un-tombstones a reference): the cell
  re-asserts it, its fresh-world legs named in its log, and passes all
  the same; every other cell of the file reads its attachments through
  the mount's own doors and never a blob file by path, so the packed
  world moves none of them
