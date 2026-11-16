# The round-2 review shoulds: six hardening fixes with gates that fail closed

## Why

The round-2 verdicts left a trail of small, proven holes — each with a
live red, each a gate or honesty fix rather than a feature:

- **B2R2-01** (block-2 round 2): the status contrast gate failed OPEN
  on non-hex values — `rgb()`/`color-mix()`/`oklch()` parsed to NaN
  channels and `NaN < 4.5` is false, so a drifted token silently
  counted as passing (live red: an injected oklch ink left the gate
  10/10 green). An 8-digit alpha fill was also mis-measured (the alpha
  silently dropped).
- **The package gate blind spots** (same round): a status-fill rule
  with NO color declaration passed (the numeral inherits whatever the
  parent sets); a fill and its ink split across two selectors were
  never seen together. The hard-coded-white regex also carried a `\f`
  (form-feed) typo that made it match nothing.
- **B1BR2-03** (block-1b round 2): the button law was pinned per file,
  not per pattern — UnassignedRunsLane shipped an unstyled
  `ghost small` button past the gate, and PropertyTypeRegistry still
  carries the same miss today (the lane's walker caught it live).
- **The spaces review shoulds**: `load()` is re-entrant and a stale
  in-flight load can overwrite a newer commit; a failed per-space
  detail fetch degrades silently — the row shows its count with the
  LYING "No member projects" copy under it.
- **B1AR2-01** (block-1a round 2): the last-runs strip's count line
  counted the FITTED window, not the history — "LAST 9 RUNS · 9 runs
  so far" two lines above "History 12".
- **B1AR2-02** (same round): at compact, three of four strip labels
  truncated to an identical "Nov 9, 21:…" — B1A-03's useless-label
  finding back at the 390 tier.

## What Changes

- `web/tests/statusContrast.spec.ts`: a fail-closed color resolver
  (hex 3/4/6/8-digit + `rgb()`/`rgba()` shapes; alpha composites over
  the canvas), an explicit `UNMEASURABLE_ALLOWLIST` with count
  assertions (zero silent passes), and same-rule fill/ink pairing for
  the package css and the seam files alike.
- `web/tests/buttonLaw.spec.ts`: the vocabulary law walks every
  `web/src/**/*.vue` — any `<button>` using primary/ghost/small must
  carry `tor-btn` or style the class in its own sheet. The named
  four-file check stays.
- `web/src/components/settings/SpacesSection.vue`: a monotonic
  sequence guard on `load()` (a stale commit cannot overwrite a newer
  one) and a per-row "Members did not load." line when a detail fetch
  fails (never the silent count-without-list).
- `web/src/lib/lastRuns.ts` + `LastRunsStrip.vue`: the count line names
  the TRUE collapsed total ("9 of 12 runs" when clipped; "so far" only
  when the whole history is thinner than the limit), and labels drop
  the redundant day on same-day neighbours (the day rides only the
  day-change cell; same-minute runs disambiguate by the run-identity
  tail — no two visible labels read identical).
- `web/src/components/settings/PropertyTypeRegistry.vue`: the
  label-kinds Retry button gains the `tor-btn` carrier (the walker's
  live catch).

## Capabilities

### design-system

- The contrast and capsule-grammar gates fail closed; the button
  vocabulary law reaches every file.

### ui-shell

- Spaces loads commit monotonically and degrade honestly; the
  last-runs strip counts and labels its history truthfully.
