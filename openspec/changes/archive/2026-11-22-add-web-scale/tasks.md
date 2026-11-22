# Tasks

- [x] 1. The virtual list util + the case list (fetch-all walk,
      windowed render, no Load more; THE VIRTUALIZATION LAW — the owner,
      2026-11-22, verbatim: "In flat make it a proper infinity list, but
      dont load all into dom. Maybe use something like swiper.js or do
      it properly your self. Same for hierarchy with many tests.." —
      the hierarchy tree windows too, house-built, zero new deps)
- [x] 2. The flat runs list (same treatment)
- [x] 3. True status totals (server-side counts for the match set)
- [x] 4. Icons not letters: the quick-filter row + the steps (the run
      view's icon vocabulary)
- [x] 5. Gates: 10k perf probe (4x throttle, 60fps), the suites, the
      screenshot pairs — all green: the probe passed with the work
      budget at 1x (Δ0.18ms/Δ0.08ms/Δ-1.16ms per frame — solid 60fps)
      plus the 4x jank ceiling; the letters→icons pairs captured
      before (the owner's demo build) vs after (this lane's build) under
      .parity/, vision-verified; the focused suites green

## Fix round (the opus review, 2026-11-22 — fix-first, six must-fixes
+ minors, all reproduced with scratch specs by the reviewer)

- [x] 6. The ancestor-scroller offset: the scroll-corrected content
      offset (`elRect.top − scRect.top + scrollTop − clientTop`) in
      BOTH geometry and scrollToIndex + the 200px-header/row-5000 unit
      repro (red: expected 10000 to be 5000 — the review's verbatim
      numbers — then green)
- [x] 7. Container rebind: a re-created element takes the binding
      over (unbind the dead listener/observer first) + the zero-result
      filter repro; teardown via onScopeDispose (the runs table's
      scroller outlives the page — nothing leaks into main.content)
- [x] 8. Live refetch: the walk builds into a local array and swaps
      once (refreshes keep the walked list, no 10k→1000 clobber);
      arrivals/tab-return fetch PAGE ONE and merge by id
- [x] 9. Cards grid: the measured row pitch is offsetHeight + the
      12px gap (`gap` composable option) — the ~30,000px spacer
      shortfall at 10k runs is gone
- [x] 10. The runs perf leg seeds 2,000 series runs
      (examples-huge-runs) and now CAN fail: mounted<150 + the
      window-tracks-the-scrollbar proof on the case list, the runs
      table (the ancestor path) and the cards grid; the perf bar's
      two-rung revision recorded as a RULING in the proposal (7)
- [x] 11. Minors: stale-height guard on non-tail list changes
      (isTailAppend), the mid-walk failure keeps its partial count in
      the meta line, the resize observer compares the container's own
      clientWidth (no entries[0] flip-flop)
