## Context

Specs: docs/specs/04 (query) incl. inner-join negation semantics, cursor contract; 05
(live) incl. canonical event names, outbox resume, T2 constraint, view-only events.

## Goals / Non-Goals

**Goals:** full spec-04 endpoint set + RSQL semantics incl. property joins and type
coercion; SSE per spec 05 with Last-Event-ID resume from event_outbox; live delta fallback.
**Non-Goals:** the browser UI (its own change), auth beyond key lookup middleware hook
(auth change), webhook delivery to plugins (plugins change).

## Decisions

- RSQL: port the PoC grammar (FIQL ops, grouping, quotes); compile to parameterized SQL via
  squirrel; type coercion rules from property_config + discovery.
- Cursor: keyset (order_key, id); CSV export bypasses paging, 100k cap then async job stub.
- SSE: single multiplexed stream, topics in query, ids from event_outbox, resume:reset on
  window overflow; X-Accel-Buffering: no.

## Risks / Trade-offs

- RSQL port must keep PoC parser error semantics (token/position 400s) — covered by tests.
