# FS sharding: 2-hex blob fanout (Docker-registry style); S3 stays flat

## Why

Flat blobs/{sha256} breaks tooling at scale: 1000 runs/day ≈ 18M blobs/year in ONE
directory — rsync/tar/backups/file-managers crawl, ls is pathological. Git and the
Docker registry solve this with 2-hex fanout; 256 leaf dirs hold ~71k each at that
scale (comfortable).

## What Changes

- fs backend layout: blobs/{sha256[:2]}/{sha256} (Docker-registry style). The
  attachments.ref column already stores the full relative path, so the change is
  contained to the fs backend's put/get/list + the GC sweep (walk 256 subdirs).
- s3 backend STAYS flat — object stores have no directory penalty; prefixes add
  nothing (modern S3 needs no shard-avoidance prefixes).
- Alpha: no migration tool — dev data regenerates (delete storage root).
- storage.go doc-comment layout diagram + docs/how-to updates (backup/rsync
  guidance now trivial).

## Capabilities

### New Capabilities
- `fs-sharding`: 2-hex fanout for the filesystem blob store

## Why 256 leaf dirs (the math)

2 hex chars = 16^2 = 256 shards. Leaf size at scale: 18M blobs -> ~71k/leaf;
100M blobs -> ~390k/leaf (still fine — Docker registry runs petabytes this way;
git runs billions of loose objects with the same single-level fanout). Deeper
fanout (ab/cd/) adds 65k directories to save nothing that matters and complicates
the walk. Fixed 256 is the sweet spot: bounded leaves, 256-entry top listing,
one-level GC walk. Positioning: fs comfortably handles tens of millions of
blobs; beyond that S3 is the designed answer (flat keys, no dir physics).
storage.blob_leaf_max gauge lands with observability follow-ups so operators
see growth before it matters.
