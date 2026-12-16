# journey-battery Specification (delta)

## MODIFIED Requirements

### Requirement: The fetch guard judges a failure by its kind
Every journey's fetch guard SHALL judge a failure by its kind. The
guard (`collectFetchFailures` in `web/tests/journey/helpers.ts`) SHALL
count as a failed fetch: an HTTP status of 400 or more (except the
designed probes the helper names), a request that failed for a server or
network reason (its own error text — a refused connection, a failed
request, an unresolved name), or a page error. A CANCELLED request —
`net::ERR_ABORTED`, the text Chromium gives a client-side cancellation (by
its construction: a navigation's cancel of what was still in flight, an
`AbortController`, a teardown — any method, any URL) — SHALL NOT count: it
is not a server or network failure. The law is stated by kind on what the
probes measured (fix-deps-npm-web-2026-12-16): under Chromium 1248
(Playwright 1.64) a navigation's cancels never reached `requestfailed` (0 on
the probe's `goto`), and the one cancel the old harness did report — the
events stream's designed close — was exempted by its URL; under Chromium 160
(Playwright 1.66) the navigation's cancels are reported (5 on the same
`goto`). An `AbortController`'s cancellation rests on the text's meaning,
Chromium's construction: this battery's probes measured navigation cancels
and the events stream's designed close, never an `AbortController`'s. The
exemption SHALL match that full text and nothing else, and SHALL be
pinned by negative controls that stage a refused and a failed request and
read the guard's list by name (`fetchGuard.e2e.ts`).
A positive control SHALL stage a cancelled request on an API URL
(`route.abort('aborted')`, witnessed on `requestfailed` as exactly that
text) and read the guard's live list free of it; the same cell SHALL read
the exemption exact: the text with a suffix, or behind one, given to the
collector, is counted.

#### Scenario: A navigation-cancelled request does not fail a cell
- **WHEN** a journey leaves a page by `goto` while that page's requests
  are still in flight, and the harness reports them on `requestfailed`
  as `net::ERR_ABORTED`
- **THEN** the guard records none of them and the cell's `clean` holds

#### Scenario: A refused connection fails a cell
- **WHEN** the events stream's request is refused at the route level
  (`net::ERR_CONNECTION_REFUSED`) or an API request fails
  (`net::ERR_FAILED`)
- **THEN** the guard records it by name with its text, and a cell
  asserting `clean` reds

#### Scenario: A cancelled API request is exempt, and only by its exact text
- **WHEN** an API request is aborted at the route level and the harness
  reports it on `requestfailed` as `net::ERR_ABORTED`
- **THEN** the guard's list does not name it, while the collector, given
  the same text with a suffix or behind one, records it
