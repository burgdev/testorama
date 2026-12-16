# web-ui-reports Specification (delta)

## MODIFIED Requirements

### Requirement: Selecting a testrun opens the report directly
The app SHALL route every testrun-open action (runs lists, dashboards,
defect provenance, case history) to the two-panel report at
`/projects/{p}/testruns/{id}/report/`. The `#<result-hash>` SHALL be
the report's selection semantic: selecting a test updates the hash
without history spam, and hash changes (SPA pushes, back/forward,
typed URLs) update the selection. The bare `/testruns/{id}/report/`
SPA route SHALL NOT exist; SPA visits there (and at
`/testruns/{id}/report/testorama/`) SHALL redirect onto the
project-scoped report URL preserving the hash, with the old
`?layout=single#rid` mapping onto the chrome-free external page. The
server's `/testruns/{id}/report/awesome/` viewer and its data files
stay untouched. A `#<result-hash>` that reaches the page by a
same-document navigation right after the page's first load — a fragment
link issued as soon as the app shell shows, on either URL form of the
report — SHALL select exactly as a typed URL does: the selection applies
once the report is the mounted view and its loaded set has answered (the
local hit, else the one-row fetch), a later hash change reapplies it, and
nothing between the page's first load and the report's mount SHALL lose
the hash (the flat URL's redirect carries it, however many navigations
land while that redirect is still resolving).

#### Scenario: Run open
- **WHEN** a user opens a testrun from any list
- **THEN** the two-panel report renders immediately (no overview
  interstitial); the URL is `/projects/{p}/testruns/{id}/report/` with
  `#<result-hash>` when a result is selected

#### Scenario: Same-run hash push
- **WHEN** an in-report link pushes a new hash on the same run (a
  history dot, a same-run history row)
- **THEN** the selection follows the new hash

#### Scenario: Legacy deep link
- **WHEN** `/testruns/{id}/report/` (or `/report/testorama/`) is opened
  in the app shell
- **THEN** it redirects to `/projects/{p}/testruns/{id}/report/`,
  preserving the `#<result-hash>`; `?layout=single#rid` redirects to
  the external page

#### Scenario: A fragment deep link right after the page's first load
- **WHEN** the report's flat URL has just loaded, the app shell is
  visible, and a same-document fragment navigation onto the same URL with
  `#<result-hash>` lands before the page's own redirect onto the
  space-scoped report has settled
- **THEN** the report opens at its space-scoped URL with the hash
  preserved and that result selected (its detail and tabs visible) within
  the journey fixture's bound, on every run under the current journey
  browser; no pending redirect is left standing
