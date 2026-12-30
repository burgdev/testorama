# Design

- **Seven, not six.** `fullyParallel: false`: Playwright deals whole files, in
  order, by cell count. Minutes of cells from run 52692233454; its 108 unrun
  cells timed by the landing's local whole-file run (CI/local 0.92 on 430).
- Six: the slowest shard holds `touch-floors` and five files, 42.7 min.
  Seven: `touch-floors` alone, 35.0 min; the other six 4.7 to 16.4 min.
  Eight is worse again (about 45): the deal is not monotonic.
- The step adds about 1.2 min of build and seed before the first cell.
- **Next limit.** 35 min is one file's floor at any count. Further growth
  needs that file split, or cell-level sharding; neither is in this change.
- The `tor-hit` band is `inset: calc(50% - 22px) 0`, coarse pointers only: on
  the label's 44 px box that is zero. The journey reader already counts a hit
  on a checkbox's label as the checkbox's.
