# fix-small-2026-12-30-ci-shard-and-hit

## Why

Main's battery is red on `b89e212c` (the settings floors' train landing):
CI run 52692233454, two jobs.

1. `web`: `auditFixCluster1.spec.ts`, "THE HIT GUARANTEE": one stray, Link
   types' open/closed label (`settings/LinkTypesEditor.vue`,
   `label.statetoggle`), holds a checkbox and does not wear `tor-hit`.
   359 of 360 spec files passed.
2. `journeys (3/4)`: the step timed out at 45 minutes, no cell red. The
   settings floors grew `touch-floors.e2e.ts` to 538 cells.

## What Changes

1. The label wears `tor-hit`. It keeps its 44 px box, so the band reaches
   nothing past the paint; the CSS comment that said "never tor-hit" says so.
2. The `journeys` matrix is seven shards (was four) and the shard step's
   `timeout-minutes` is 60 (was 45). `ci-release` is MODIFIED for the count;
   the `justfile` comment, the test-strategy table and `DEVELOPMENT.md`'s CI row follow.

No behaviour and no pixel changes, so no UI review is owed (A18).
