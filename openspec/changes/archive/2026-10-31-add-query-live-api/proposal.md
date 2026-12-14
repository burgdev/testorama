# Query and live APIs: RSQL filtering, keyset cursors, saved filters, SSE with resume

## Why

Make stored data usable and live (docs/specs/04–05): RSQL query API with filters/grouping/
CSV export, and the multiplexed SSE event stream with finish detection.

## What Changes

RSQL parser→SQL compiler (ported semantics from PoC), list/detail endpoints with paging +
keyset cursor, facets/suggest endpoints, CSV streaming export, SSE /events with outbox
resume, heartbeat/timeout finish detection, live launch delta endpoint.

## Capabilities

### New Capabilities
- `query-api`: RSQL filtering, listing, grouping, exports
- `live-events`: SSE stream, event framing, finish detection
