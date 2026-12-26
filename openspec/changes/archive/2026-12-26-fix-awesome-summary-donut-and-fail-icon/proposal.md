# Fix the Allure report's summary donut and its missing failed icon

## Why

The owner's report of 2026-12-25, verbatim:

- "Allure donut is broken (http://home:8670/testruns/run_01M8C4FDB6ERNP2BEAC61BN0JP/report/awesome/#results) see image 1"
- "Allure report does not have a fail icon."

Both reproduce on that run, and both are ours. The vendored viewer is
byte-identical to the published release and is not touched.

**The donut.** The viewer draws the path strings it is served, and our
synthesizer writes them wrong: each slice is two unconnected arcs, so the browser
fills chords instead of a ring. On the owner's run 98.5 of 360 degrees are
painted and the hole is filled. Every testrun with two or more statuses is
affected, in both themes and in the offline export.

**The failed icon.** In the dark theme the failed icon is a bare red disc
without its cross. Our brand stylesheet for the viewer takes the cross's colour
from a token it declares for the light theme only.

**The caches.** Browsers were told to keep that stylesheet for a year, and the
donut's file is confirmed as unchanged after a code-only fix. Without a third
part, a reader who has already opened a report keeps the broken one.

## What Changes

1. `pie_chart.json` carries the release's own ring: the same path strings the
   Allure CLI writes for the same counts, smallest slice first, and the release's
   empty ring when there is nothing to count. The recorded deviation
   `pie-geometry` is retired.
2. The failed icon shows its cross in both themes.
3. The fix reaches a browser that already holds the old files: the stylesheet's
   link carries its content's hash, and the synthesized files' ETag carries a
   revision of the synthesizer.

## Capabilities

Added to `web-ui-reports`: "The embedded report's summary ring is the release's",
"A status icon in the embedded report shows its glyph in both themes" and "A
corrected embedded report reaches a returning reader".

## Impact

- `internal/reports` (the synthesizer, one new file for the arcs, the shell's
  stylesheet link, `assets/brand.css`), their tests, `NOTICE`, and under `web/tests`
  the brand mirror's enumeration spec and one new journey cell. No file under
  `internal/reports/vendor/` changes, so `VENDORED.md` needs no patch record and
  no re-vendor step.
- No migration, route, response field, permission or setting. Each browser
  fetches a report's data files once more after the upgrade.

## Not in this change

- The broken icon's glyph is faint in the dark theme (2.58:1 on its disc). It is
  the recorded divergence `dark --color-status-broken-on-bg`, returned to the
  queue.
- The summary's Failed, Broken, Passed and Skipped stats wear coloured bars, not
  icons. That is the release's own design and stays.
