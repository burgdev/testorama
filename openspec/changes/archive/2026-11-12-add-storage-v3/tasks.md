# Tasks: add-storage-v3

## 1. Registry slimming (the ~190 MiB lever)

- [x] Attachment-class files referenced by a same-batch result SKIP their
      upload_files row (the raw-dedupe classification, exactly: parseFile's
      default branch AND a same-batch declared ref). The blob plane's
      refcount + the attachments table ARE the record. Pins:
      TestAttachmentBytesSingleCopy (no row + blob + attachments row),
      TestRegistrySkipClassification (results/context/globals/orphans/
      late-arrivals/quarantine all KEEP rows), TestBlobPlaneReuploadIdempotent
      (re-upload: ALL files noop — the blob-plane noop anchor probes the
      run's live attachments for the hash; refcount stable; no row ever
      minted).
- [x] Noop anchor (the advisor's "noop/version semantics rework", scoped
      to the blob plane): a registry-skipped file whose bytes the run
      already linked reports noop via attachmentsLinkedTx — the
      idempotent re-upload contract holds for every file (importfmt's
      TestIdempotentDoubleImport suites + it_test idempotency all green).
- [x] Legacy blob-keyed registry rows (pre-v3 DBs, ~43k/report at the owner
      shape) keep serving: identical re-uploads over them are noops that
      mint no shadow row; cross-batch registry reads resolve their blob
      keys. Pin: TestAttachmentRegistryReadServesBlob (upgrade path).
- [x] Known corner documented (design decision): a result in a LATER batch
      re-declaring a source whose file landed (linked) with an earlier
      batch's result no longer resolves bytes through upload_files (no
      row) — its declared ref stays inert. Real adapters emit unique
      per-attach sources (the tus lane has always lived in this shape).
      Recorded follow-up if it ever matters: re-key the cross-batch linker
      on a attachments.source_file column (the advisor's note).

## 2. tus-side declared-ref retirement

- [x] tus-uploaded attachments that link to results retire their declared
      refs from attachments_json via the SAME bounded chunk pass the batch
      lane runs (ingest.RetireAttachmentRefs exported; tus finish collects
      per-link names post-promote). Pin: TestTusRetiresDeclaredRefs (both
      lanes in one test — tus and batch parity).

## 3. Verification

- [x] GC: the raw ladder + blob sweep green over the no-row world —
      TestGCV3BlobPlaneAttachmentNoRegistryRow (real ingest → young GC
      keeps the referenced blob → aged GC tombstones the ref, sweeps the
      blob by refcount, finds NO residue for the row-less file, result
      file's raw purges with its row). Full ops suite green.
- [x] dbstat at owner shape: BEFORE (specimen + the seeded
      /dev/shm/owner-shape-v2, read-only) vs AFTER (fresh seed through
      the new writer) — numbers in the lane report; seeder evidence now
      prints the upload_files row split (owner_shape_seed_test.go).
- [x] The upload resume journal: client-side (importfmt journal.json) and
      unaffected by server rows; the e2e/tus IT suites that cover it are
      green (cmd/testorama e2e rides the committed-full battery at
      orchestrator commit time — not run in this worktree lane).
- [x] Full ingest suite + full tus ITs + ops GC suite + `just check fast`.
