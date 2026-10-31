## Context

Split from add-core-data-plane (change-set review: one sitting per change). Spec 03 owns
all semantics incl. the rebuild-exclusion list; architecture §12 put full GC post-M0
(disk cap shipped earlier) — this change is that follow-up.

## Goals / Non-Goals

**Goals:** spec-03 GC + retention + snapshots + rebuild with parity golden test.
**Non-Goals:** cold tiering, encryption, per-project backends (spec 03 open questions).

## Decisions

Single maintenance job under DB lock; dry-run mode; rebuild = deterministic-first replay
(consume derived/ when chain hash matches).
