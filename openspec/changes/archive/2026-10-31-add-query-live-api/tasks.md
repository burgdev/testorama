# add-query-live-api — implementation tasks

## 1. Query API

- [x] 1.1 RSQL tokenizer/parser/SQL compiler (property joins, types, dates, in/out lists)
- [x] 1.2 Endpoints: launches/results/cases/properties/facets/suggest + saved filters CRUD
- [x] 1.3 Paging (limit/offset + keyset cursor), group_by/top-N, CSV streaming export

## 2. Live events

- [x] 2.1 SSE handler: multiplexed topics, outbox replay, resume:reset, proxy headers
- [x] 2.2 Finish detection loop (heartbeat timeout, implicit batch finish wiring)
- [x] 2.3 Live delta endpoint (?since= ETag polling fallback)

## 3. Tests & commit

- [x] 3.1 Integration: RSQL semantics matrix (incl. negation/absent), CSV export size,
      SSE resume across reconnect, finish reasons end-to-end with real uploads
- [x] 3.2 Dual review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
