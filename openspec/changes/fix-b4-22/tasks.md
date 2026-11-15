# Tasks

- [ ] 1. Red: TestLoginKnownGoodPairOutlivesIdleSession — the success
      pair from A, clock +8h (past the old 30min TTL), account drained
      from B, login from A → 200 (the round-2 doc's named test)
- [ ] 2. Red: the whole-map wipe — 8,192 pairs with nothing stale must
      evict oldest-first, not wipe (the B4-20 eviction seam stays
      lossless)
- [ ] 3. Fix: TTL = 30 days; the oldest-first eviction path; the IP /64
      bound on the exempted address unchanged
- [ ] 4. Green: the whole login-limiter family stays green (the B4-01/
      B4-20 tests); gates
