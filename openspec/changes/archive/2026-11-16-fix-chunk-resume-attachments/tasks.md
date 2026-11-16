# Tasks: fix-chunk-resume-attachments

- [x] 1. Red tests (internal/ingest/resume_attachment_test.go):
      TestLandedHashesAnswersBlobPlaneAttachments (the probe answers a
      blob-plane-landed attachment hash; tombstoned rows do not count)
      and TestLoneAttachmentResendIsBlobPlaneNoop (a lone re-send of
      linked bytes: noop outcome, no upload_files row, no raw object;
      pending declared refs still heal; orphans keep raw)
      — both red on the unfixed tree (probe answered []; lone re-send
      stored a v1 raw row + raw object), green after the fix
- [x] 2. Pre-fix live probe: throwaway server + counting proxy, kill
      mid-chunk (SIGKILL during chunk 3's held POST, exit 137), resume
      — probe answered 4 of 16; resume re-POSTed 67,584 attachment
      bytes (4 × 16,896: case-1..4 screenshots, alone per chunk); 4
      upload_files mirror rows for attachment names
- [x] 3. Implement the probe union (LandedHashes unions live
      attachments.hash, bounded IN-lists of 500, tombstones excluded)
- [x] 4. Implement the mirror-row guard (staging: lone re-send of
      linked attachment-class bytes → blob-plane noop, no raw copy,
      no registry row; late-arrival heal stays reachable; parse
      classification stays the discriminator)
- [x] 5. Gates: just testf the new tests + TestLandedHashes*
      (internal/ingest) + TestUploadDir* (internal/commands) + the
      full internal/ingest suite — all green; go build/vet/gofmt
      clean in-zone; just lint clean for every touched file; full
      just check blocked mid-lane by a PARALLEL lane's in-flight
      internal/server edits (space icons) and an unrelated
      internal/version race flake under tier-2 load (passes in
      isolation, unmodified by this lane) — flagged, not mine
- [x] 6. Post-fix live probe: same kill-mid-chunk resume — probe
      answers 8 of 16 (results + landed attachments); ZERO landed
      attachment bytes re-POSTed (resume POSTs contain only the
      killed chunk's own files); ZERO upload_files mirror rows;
      attachments rows 8 (no dupes), results 8, refcount honest
