# The Block 3 matrix-gap sweep (B3R2-05..07)

## Why

The Block 3 round-2/3 reviews left three recorded findings in the query
zone (block-3-fable.md): B3R2-05 (the three success_ratio REAL casts +
the missing boundary test), B3R2-06 (the injected-busy restart test
missing; the plugins comment overclaims), B3R2-07 (the conformance
matrix's gaps — its biggest: it runs on an EMPTY dataset so row-level
cast/overflow errors cannot surface; untyped keys never get numeric or
date-shaped literals; two of five field resolvers missing; the operator
list a hand copy; the PG half skips silently).

## What Changes

The matrix gains real data rows (the row-level error class surfaces),
the literal shapes for untyped keys, the missing resolvers, the
grammar-derived operator list, a loud PG skip; the success_ratio casts
read the projection with a boundary test; the busy-restart test lands
and the comment tells the truth.

## Capabilities

### query-api

- The conformance matrix runs against populated data on both dialects;
  derived success_ratio avoids text casts.
