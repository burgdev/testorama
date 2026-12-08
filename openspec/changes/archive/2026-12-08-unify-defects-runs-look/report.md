
## The pre-reviews' rulings (2026-12-07, the fix round)

- **The group treeitems' axe flag (`label-content-name-mismatch`) is a
  FALSE POSITIVE** (the UI pre-review's F-P4, RULED): the landed
  accessible name is correct — "title, space, count, exactly once"
  (verified against Chrome's own accessibility tree over CDP in
  `ds-defects-look`'s P8/F-R2 pin). No code change.

- **F4's corrected record (the code pre-review)**: 9c1e8bd6's message
  said "TorPaneHeader's baselines re-compared unchanged" — FALSE: all
  four changed SIZE (the section gained the two 5.1 cases, taller
  sections). It also attributed projects-overview's movement to the
  break law — FALSE: seed-data drift and C3's landed nav badges. The
  true record and the sixteen diff/pair images:
  `~/.tmp-ci/udl-fur/wave45/diffs/` + `BASELINE-RECORD.md` (adopted
  from the pre-review's gate).

- **The ruled-lawful reach (the code pre-review)**: the host's
  `:deep(.tor-meta-fact:has(...))` reach into TorMetaLine is LAWFUL (no
  law governs a host's selector reach). NAMED FOLLOW-UP for the
  primitive's owner: a per-item `hidden` API on TorMetaLine (an item
  the host marks hidden drops its fact and separator by contract), so
  no host ever needs the `:deep` reach.
- **The perf probe's numbers, named**: the lane's runs read 33.3 and
  the pre-review's read 37 dropped frames at 4x throttle — both while
  compile slots were held by other lanes on this box: box load, not a
  product red. Returned to the quiet window.
