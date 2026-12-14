-- +goose Up
-- optimize-db-schema: ix_upload_files_latest indexes the same
-- (testrun_id, filename, version) triple as the partial unique
-- uq_upload_files_version (WHERE status != 'noop') — the planner already
-- prefers the unique index for every status-filtered consumer (the dedup
-- probe, the landed-hashes scan, the attachment read-back, the hash
-- IN-list: EXPLAIN pins in internal/db). The four consumers that read
-- rows WITHOUT a status filter (the GC raw sweep's scan and per-name
-- delete, the report artifact ownership probe, the remote-import version
-- allocation) are reshaped onto the noop-anchor invariant: every
-- status='noop' shadow row carries its anchor row's version and storage
-- key (stagedFile.registryVersion/registryKey — the only noop writers),
-- so their non-noop answers are identical and the partial unique index
-- serves them. The noop rows themselves (GC must still find and delete
-- them) get this TINY partial index — noop shadows are the minority of
-- rows by construction (one shadow per content-dedupe hit, and
-- registry-skip/blob-plane files write no row at all), so the partial
-- stays far smaller than the full index it replaces (−21 MB at the
-- owner shape of ~300k rows; one fewer index write per non-noop row).
CREATE INDEX ix_upload_files_noop
    ON upload_files(testrun_id, filename, version) WHERE status = 'noop';
DROP INDEX ix_upload_files_latest;

-- +goose Down
CREATE INDEX ix_upload_files_latest ON upload_files(testrun_id, filename, version);
DROP INDEX ix_upload_files_noop;
