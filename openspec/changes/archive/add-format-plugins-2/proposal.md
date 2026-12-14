# Add format plugins wave 2: cucumberjson + xcresult

## Why

Allure-parity check against allure3's packages/reader (2026-11-06):
Testorama matches every mainstream reader (allure2 native, junit
core→plugin, OTR in add-plugin-platform, executor/environment
metadata verbatim). Three readers remain unported — two are real
gaps, one legacy:

- **cucumberjson** — the Cucumber family (Ruby/Rubyist, JVM, JS,
  SpecFlow adapters) emits this natively; the notable missing format
- **xcresult** — Apple's Xcode result bundles (the reader unpacks
  via xcresulttool semantics); niche but standard for iOS teams
- **allure1** — legacy XML from the original Allure (2014 era).
  DEFERRED pending the owner's call: only worth porting if legacy
  result archives need importing.

Both new formats ride the `provider:results.format` plugin seam that
add-plugin-platform builds — this change is the seam's second wave,
proving the platform takes new formats with ZERO core changes.

## What changes

- `plugins/cucumberjson/` — protocol-speaking process (the junit/OTR
  pattern): describe/detect/convert; Cucumber's JSON array of
  elements → Allure results (steps → steps, scenario → testcase,
  tags → tag + feature hierarchy, embeddings → attachments,
  before/after hooks → attachments/steps on the case)
- `plugins/xcresult/` — bundle unpacking (the xcresulttool object
  graph: test-run summaries, activities, attachments); converts to
  Allure results; native attachments extracted
- Both ship in the dist alongside junit/OTR; detection order rides
  the platform's priority + confidence rules
- Parity evidence: fixture pairs vs allure3's reader tests
  (test/resources/cucumberjsondata, xcresultdata — behavioral
  oracle, same as OTR used PR #1117)
- Docs: format-support table rows + the converter guide gains two
  more worked examples

## Out of scope

- allure1 (owner decision pending)
- TRX / xUnit.net / Playwright JSON (future waves, same seam)

## Zone

plugins/cucumberjson/, plugins/xcresult/, docs format table, dist
bundling. ZERO core/internal changes expected — if a core change
seems needed, that is a platform-seam gap to REPORT, not patch.

## Depends on

add-plugin-platform landed (the seam + junit/OTR precedent).
