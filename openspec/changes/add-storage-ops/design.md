## Context

Split from add-core-data-plane (change-set review: one sitting per change). Spec 03 owns
all semantics incl. the rebuild-exclusion list; architecture §12 put full GC post-M0
(disk cap shipped earlier) — this change is that follow-up.

## Goals / Non-Goals

**Goals:** spec-03 GC + retention + snapshots + rebuild with parity golden test.
**Non-Goals:** cold tiering, encryption, per-project backends (spec 03 open questions).

## Decisions

- Retention = the spec-03 ladder; the purge driver walks results (status-aware) to their raw
  and blob refs; monotonicity validated at config load. Attachment pattern rules (per project,
  first-match-wins: `keep` = exempt until its result row expires; `purge_after` shortens) are
  evaluated before ladder TTLs; globs on names, `type:` prefixes on declared mime.
- Compression at the Storage interface boundary (both backends), content-addressed by
  uncompressed sha256. **Default-on at write time** (level 3) with a type-aware skip-list —
  zstd decompress speed is level-independent, so tiered/cold recompression buys only ~20–30%
  more on aged data at the cost of rewrite machinery; deferred (possible future knob).

Single maintenance job under DB lock; dry-run mode; rebuild = deterministic-first replay
(consume derived/ when chain hash matches).
