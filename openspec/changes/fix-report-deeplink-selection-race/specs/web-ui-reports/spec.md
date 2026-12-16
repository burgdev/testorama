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
same-document navigation right after the page's first load — on either
URL form of the report — SHALL select exactly as a typed URL does: that
result is the selection once the report has opened, a later hash change
reapplies it, and no navigation that lands before the report has opened
SHALL lose the hash.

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
  preserved and that result selected (its detail and tabs visible), with
  no further navigation or reload
